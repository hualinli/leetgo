package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v3/encoding"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	v1 "github.com/hualinli/leetgo/api/auth/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestJSONCodecUsesProtoJSON(t *testing.T) {
	codec := encoding.GetCodec("json")
	if codec == nil {
		t.Fatal("json codec is not registered")
	}

	body, err := codec.Marshal(probeTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, want := range []string{
		`"accessToken":"access"`,
		`"refreshToken":"refresh"`,
		`"accessExpiresAt":"2026-01-02T03:04:05Z"`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("json codec output %s does not contain %s", text, want)
		}
	}
	if strings.Contains(text, "access_token") {
		t.Fatalf("stdlib JSON codec won the registration order: %s", text)
	}
	if strings.Contains(text, "redirectTo") {
		t.Fatalf("token pair without a login destination included redirectTo: %s", text)
	}
	pair := probeTokenPair()
	pair.RedirectTo = proto.String("/admin")
	body, err = codec.Marshal(pair)
	if err != nil || !strings.Contains(string(body), `"redirectTo":"/admin"`) {
		t.Fatalf("token pair with admin destination encoded as %s, %v", body, err)
	}

	for _, input := range []string{
		`{"refreshToken":"refresh"}`,
		`{"refresh_token":"refresh"}`,
	} {
		var req v1.RefreshRequest
		if err = codec.Unmarshal([]byte(input), &req); err != nil {
			t.Fatalf("unmarshal %s: %v", input, err)
		}
		if req.GetRefreshToken() != "refresh" {
			t.Fatalf("unmarshal %s = %q", input, req.GetRefreshToken())
		}
	}
}

func TestHTTPJSONContentNegotiation(t *testing.T) {
	srv := khttp.NewServer()
	v1.RegisterAuthServiceHTTPServer(srv, authHTTPProbe{})

	for _, tc := range []struct {
		mediaType       string
		wantContentType string
	}{
		{mediaType: "application/json", wantContentType: "application/json"},
		{mediaType: "application/protojson", wantContentType: "application/protojson"},
	} {
		req := httptest.NewRequest(
			http.MethodPost,
			"/v1/auth/login",
			strings.NewReader(`{"email":"ada@example.com","password":"secret"}`),
		)
		req.Header.Set("Content-Type", tc.mediaType)
		req.Header.Set("Accept", tc.mediaType)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, body = %s", tc.mediaType, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Content-Type"); got != tc.wantContentType {
			t.Fatalf("%s: content type = %q, want %q", tc.mediaType, got, tc.wantContentType)
		}
		text := rec.Body.String()
		if !strings.Contains(text, `"accessToken":"access"`) {
			t.Fatalf("%s: response = %s", tc.mediaType, text)
		}
		if !strings.Contains(text, `"accessExpiresAt":"2026-01-02T03:04:05Z"`) {
			t.Fatalf("%s: response = %s", tc.mediaType, text)
		}
		if strings.Contains(text, "access_token") {
			t.Fatalf("%s: stdlib JSON response = %s", tc.mediaType, text)
		}
	}
}

func TestJSONCodecDecodesFieldMask(t *testing.T) {
	var in v1.UpdateMeRequest
	err := encoding.GetCodec("json").Unmarshal(
		[]byte(`{"nickname":"Updated","updateMask":"nickname,avatarUrl"}`),
		&in,
	)
	if err != nil {
		t.Fatal(err)
	}
	paths := in.GetUpdateMask().GetPaths()
	if len(paths) != 2 || paths[0] != "nickname" || paths[1] != "avatar_url" {
		t.Fatalf("paths = %v, want [nickname avatar_url]", paths)
	}
}

func TestKratosGeneratedHTTPClientRoundTrip(t *testing.T) {
	srv := khttp.NewServer()
	v1.RegisterAuthServiceHTTPServer(srv, authHTTPProbe{})
	ts := httptest.NewServer(srv)
	defer ts.Close()

	client, err := khttp.NewClient(context.Background(), khttp.WithEndpoint(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	pair, err := v1.NewAuthServiceHTTPClient(client).Login(
		context.Background(),
		&v1.LoginRequest{Email: "ada@example.com", Password: "secret"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if pair.GetAccessToken() != "access" || pair.GetRefreshToken() != "refresh" {
		t.Fatalf("unexpected token pair: %v", pair)
	}
	if got := pair.GetAccessExpiresAt().AsTime().UTC().Format(time.RFC3339); got != "2026-01-02T03:04:05Z" {
		t.Fatalf("unexpected expiry: %s", got)
	}
}

func TestHTTPRejectsMalformedJSON(t *testing.T) {
	srv := khttp.NewServer()
	v1.RegisterAuthServiceHTTPServer(srv, authHTTPProbe{})

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "CODEC") {
		t.Fatalf("error body = %s", rec.Body.String())
	}
}

type authHTTPProbe struct {
	v1.UnimplementedAuthServiceServer
}

func (authHTTPProbe) ChangePassword(context.Context, *v1.ChangePasswordRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (authHTTPProbe) GetMe(context.Context, *emptypb.Empty) (*v1.UserProfile, error) {
	return &v1.UserProfile{}, nil
}
func (authHTTPProbe) Login(context.Context, *v1.LoginRequest) (*v1.TokenPair, error) {
	return probeTokenPair(), nil
}
func (authHTTPProbe) Logout(context.Context, *v1.LogoutRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (authHTTPProbe) Refresh(context.Context, *v1.RefreshRequest) (*v1.TokenPair, error) {
	return probeTokenPair(), nil
}
func (authHTTPProbe) Register(context.Context, *v1.RegisterRequest) (*v1.TokenPair, error) {
	return probeTokenPair(), nil
}
func (authHTTPProbe) ResetPassword(context.Context, *v1.ResetPasswordRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (authHTTPProbe) SendVerificationCode(context.Context, *v1.SendVerificationCodeRequest) (*v1.SendVerificationCodeResponse, error) {
	return &v1.SendVerificationCodeResponse{}, nil
}
func (authHTTPProbe) UpdateMe(context.Context, *v1.UpdateMeRequest) (*v1.UserProfile, error) {
	return &v1.UserProfile{}, nil
}

func probeTokenPair() *v1.TokenPair {
	return &v1.TokenPair{
		AccessToken:     "access",
		RefreshToken:    "refresh",
		AccessExpiresAt: timestamppb.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
	}
}
