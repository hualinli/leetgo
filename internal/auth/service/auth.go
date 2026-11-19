package service

import (
	"context"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/grpc/peer"
	"net"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/go-kratos/kratos/v3/transport"
	v1 "github.com/hualinli/leetgo/api/auth/v1"
	"github.com/hualinli/leetgo/internal/auth/biz"
	"go.einride.tech/aip/fieldmask"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ProxyPolicy describes how X-Forwarded-For may be read. Trusted lists the
// proxies allowed to report the client; Hops is how many of them append an
// entry (0 ignores the header entirely).
type ProxyPolicy struct {
	Trusted []*net.IPNet
	Hops    int
}

type AuthService struct {
	v1.UnimplementedAuthServiceServer
	uc      *biz.Usecase
	proxies ProxyPolicy
}

func NewAuthService(uc *biz.Usecase, proxies ProxyPolicy) *AuthService {
	return &AuthService{uc: uc, proxies: proxies}
}
func (s *AuthService) SendVerificationCode(ctx context.Context, r *v1.SendVerificationCodeRequest) (*v1.SendVerificationCodeResponse, error) {
	purpose := ""
	switch r.GetPurpose() {
	case v1.VerificationPurpose_VERIFICATION_PURPOSE_REGISTER:
		purpose = "register"
	case v1.VerificationPurpose_VERIFICATION_PURPOSE_RESET_PASSWORD:
		purpose = "reset"
	default:
		return nil, biz.ErrInvalid
	}
	if err := s.uc.SendCode(biz.WithLoginSource(ctx, s.loginPeer(ctx)), r.GetEmail(), purpose); err != nil {
		return nil, err
	}
	return &v1.SendVerificationCodeResponse{}, nil
}
func (s *AuthService) Register(ctx context.Context, r *v1.RegisterRequest) (*v1.TokenPair, error) {
	if !validNickname(r.GetNickname()) {
		return nil, biz.ErrInvalid
	}
	p, err := s.uc.Register(ctx, r.GetEmail(), r.GetPassword(), r.GetCode(), r.GetNickname())
	if err != nil {
		return nil, err
	}
	return &v1.TokenPair{AccessToken: p.AccessToken, RefreshToken: p.RefreshToken, AccessExpiresAt: timestamppb.New(p.AccessExpiresAt)}, nil
}
func (s *AuthService) Login(ctx context.Context, r *v1.LoginRequest) (*v1.TokenPair, error) {
	result, err := s.uc.Login(biz.WithLoginSource(ctx, s.loginPeer(ctx)), r.GetEmail(), r.GetPassword())
	if err != nil {
		return nil, err
	}
	p := result.Tokens
	response := &v1.TokenPair{AccessToken: p.AccessToken, RefreshToken: p.RefreshToken, AccessExpiresAt: timestamppb.New(p.AccessExpiresAt)}
	if result.IsAdmin {
		response.RedirectTo = proto.String("/admin")
	}
	return response, nil
}
func (s *AuthService) Refresh(ctx context.Context, r *v1.RefreshRequest) (*v1.TokenPair, error) {
	p, err := s.uc.Refresh(ctx, r.GetRefreshToken(), r.GetNextSecret())
	if err != nil {
		return nil, err
	}
	return &v1.TokenPair{AccessToken: p.AccessToken, RefreshToken: p.RefreshToken, AccessExpiresAt: timestamppb.New(p.AccessExpiresAt)}, nil
}
func (s *AuthService) Logout(ctx context.Context, r *v1.LogoutRequest) (*emptypb.Empty, error) {
	if err := s.uc.Logout(ctx, r.GetRefreshToken()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
func (s *AuthService) ResetPassword(ctx context.Context, r *v1.ResetPasswordRequest) (*emptypb.Empty, error) {
	source := biz.WithLoginSource(ctx, s.loginPeer(ctx))
	if err := s.uc.ResetPassword(source, r.GetEmail(), r.GetCode(), r.GetNewPassword()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
func (s *AuthService) ChangePassword(ctx context.Context, r *v1.ChangePasswordRequest) (*emptypb.Empty, error) {
	id, err := s.Subject(ctx)
	if err != nil {
		return nil, err
	}
	if err = s.uc.ChangePassword(ctx, id, r.GetOldPassword(), r.GetNewPassword()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
func (s *AuthService) GetMe(ctx context.Context, _ *emptypb.Empty) (*v1.UserProfile, error) {
	id, err := s.Subject(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.uc.Me(ctx, id)
	if err != nil {
		return nil, err
	}
	return &v1.UserProfile{Id: u.ID, Email: u.Email, Nickname: u.Nickname, AvatarUrl: u.AvatarURL, CreatedAt: timestamppb.New(u.CreatedAt), UpdatedAt: timestamppb.New(u.UpdatedAt)}, nil
}
func (s *AuthService) UpdateMe(ctx context.Context, r *v1.UpdateMeRequest) (*v1.UserProfile, error) {
	id, err := s.Subject(ctx)
	if err != nil {
		return nil, err
	}
	if r.GetUpdateMask() == nil || len(r.GetUpdateMask().GetPaths()) == 0 {
		return nil, biz.ErrInvalid
	}
	for _, path := range r.GetUpdateMask().GetPaths() {
		if path != "nickname" && path != "avatar_url" {
			return nil, biz.ErrInvalid
		}
	}
	patch := &v1.UpdateMeRequest{}
	fieldmask.Update(r.GetUpdateMask(), patch, r)
	update := biz.UserUpdate{}
	for _, p := range r.GetUpdateMask().GetPaths() {
		switch p {
		case "nickname":
			n := patch.GetNickname()
			if !validNickname(n) {
				return nil, biz.ErrInvalid
			}
			update.Nickname = &n
		case "avatar_url":
			a := patch.GetAvatarUrl()
			if !validAvatar(a) {
				return nil, biz.ErrInvalid
			}
			update.AvatarURL = &a
		default:
			return nil, biz.ErrInvalid
		}
	}
	u, err := s.uc.UpdateMe(ctx, id, update)
	if err != nil {
		return nil, err
	}
	return &v1.UserProfile{Id: u.ID, Email: u.Email, Nickname: u.Nickname, AvatarUrl: u.AvatarURL, CreatedAt: timestamppb.New(u.CreatedAt), UpdatedAt: timestamppb.New(u.UpdatedAt)}, nil
}

func (s *AuthService) CheckAdminAccess(ctx context.Context, _ *v1.CheckAdminAccessRequest) (*v1.CheckAdminAccessResponse, error) {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	if err := s.RequireAdmin(ctx); err != nil {
		return nil, err
	}
	return &v1.CheckAdminAccessResponse{}, nil
}

func (s *AuthService) RequireAdmin(ctx context.Context) error {
	id, err := s.Subject(ctx)
	if err != nil {
		return err
	}
	return s.uc.RequireAdmin(ctx, id)
}

// Subject verifies the bearer token on the current request.
func (s *AuthService) Subject(ctx context.Context) (string, error) {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return "", biz.ErrUnauthorized
	}
	header := tr.RequestHeader().Get("Authorization")
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", biz.ErrUnauthorized
	}
	return s.uc.Verify(parts[1])
}

func validNickname(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && utf8.RuneCountInString(s) <= 100
}
func validAvatar(s string) bool {
	if s == "" {
		return true
	}
	if len(s) > 2048 {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}

// loginPeer resolves the address the login rate limit is scoped to. When the
// connection comes from a configured reverse proxy, the client address it
// forwards is used; otherwise the peer itself is the client.
func (s *AuthService) loginPeer(ctx context.Context) string {
	var addr string
	var forwarded []string
	if req, ok := khttp.RequestFromServerContext(ctx); ok {
		addr = req.RemoteAddr
		forwarded = req.Header.Values("X-Forwarded-For")
	} else if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		// gRPC clients are internal peers; forwarded headers are not trusted.
		addr = p.Addr.String()
	}
	return clientIP(addr, forwarded, s.proxies)
}

// clientIP returns the caller's IP as a string, or "unknown". Forwarded hops are
// honoured only when the direct peer is a configured proxy, and then only the
// entry the last proxy appended: everything left of it arrived with the
// request and is caller-controlled.
func clientIP(remoteAddr string, forwarded []string, policy ProxyPolicy) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return "unknown"
	}
	peer := parseIP(host)
	if peer == nil {
		return "unknown"
	}
	hops, ok := parseHops(forwarded)
	if !ok || policy.Hops <= 0 || len(hops) < policy.Hops || !containsIP(policy.Trusted, peer) {
		return peer.String()
	}
	return hops[len(hops)-policy.Hops].String()
}

// parseHops parses X-Forwarded-For entries in order. It reports false when any
// entry is malformed: silently dropping one would shift the trusted position
// and let the caller pick which entry becomes the rate-limit key.
func parseHops(values []string) ([]net.IP, bool) {
	var hops []net.IP
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			ip := parseHop(part)
			if ip == nil {
				return nil, false
			}
			hops = append(hops, ip)
		}
	}
	return hops, true
}

// parseHop accepts the bare address proxies usually append and the ip:port
// form some write; anything else makes the arc untrustworthy.
func parseHop(raw string) net.IP {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if ip := parseIP(raw); ip != nil {
		return ip
	}
	if host, _, err := net.SplitHostPort(raw); err == nil {
		return parseIP(host)
	}
	return nil
}

// parseIP normalises mapped IPv6 forms (::ffff:127.0.0.1) so CIDR checks and
// string keys agree on one representation.
func parseIP(raw string) net.IP {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil {
		return nil
	}
	if v4 := ip.To4(); v4 != nil {
		return v4
	}
	return ip
}

func containsIP(networks []*net.IPNet, ip net.IP) bool {
	for _, network := range networks {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}
