package service

import (
	"context"
	"net/mail"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/user/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"go.einride.tech/aip/fieldmask"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserService struct {
	v1.UnimplementedUserServiceServer
	uc *biz.UserUsecase
}

func NewUserService(uc *biz.UserUsecase) *UserService { return &UserService{uc: uc} }
func convertUser(u *v1.User) *biz.User {
	return &biz.User{Email: u.GetEmail(), Nickname: u.GetNickname(), AvatarURL: u.GetAvatarUrl(), PasswordHash: u.GetPasswordHash()}
}
func (s *UserService) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.User, error) {
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email || len(email) > 254 || !validNickname(req.GetNickname()) || req.GetPasswordHash() == "" {
		return nil, biz.ErrUserInvalidArgument
	}
	u, err := s.uc.CreateUser(ctx, &biz.User{Email: email, Nickname: strings.TrimSpace(req.GetNickname()), PasswordHash: req.GetPasswordHash()})
	if err != nil {
		return nil, err
	}
	return &v1.User{Id: u.ID.String(), Email: u.Email, Nickname: u.Nickname, AvatarUrl: u.AvatarURL, PasswordHash: u.PasswordHash, CredentialVersion: u.CredentialVersion, Role: u.Role, CreatedAt: timestamppb.New(u.CreatedAt), UpdatedAt: timestamppb.New(u.UpdatedAt)}, nil
}
func (s *UserService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.User, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	u, err := s.uc.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}
	return &v1.User{Id: u.ID.String(), Email: u.Email, Nickname: u.Nickname, AvatarUrl: u.AvatarURL, PasswordHash: u.PasswordHash, CredentialVersion: u.CredentialVersion, Role: u.Role, CreatedAt: timestamppb.New(u.CreatedAt), UpdatedAt: timestamppb.New(u.UpdatedAt)}, nil
}
func (s *UserService) GetUserByEmail(ctx context.Context, req *v1.GetUserByEmailRequest) (*v1.User, error) {
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	if email == "" {
		return nil, biz.ErrUserInvalidArgument
	}
	u, err := s.uc.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return &v1.User{Id: u.ID.String(), Email: u.Email, Nickname: u.Nickname, AvatarUrl: u.AvatarURL, PasswordHash: u.PasswordHash, CredentialVersion: u.CredentialVersion, Role: u.Role, CreatedAt: timestamppb.New(u.CreatedAt), UpdatedAt: timestamppb.New(u.UpdatedAt)}, nil
}
func (s *UserService) UpdateUser(ctx context.Context, req *v1.UpdateUserRequest) (*v1.User, error) {
	if req.GetUser() == nil || req.GetUpdateMask() == nil || len(req.GetUpdateMask().GetPaths()) == 0 {
		return nil, biz.ErrUserInvalidArgument
	}
	id, err := uuid.Parse(req.GetUser().GetId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	for _, path := range req.GetUpdateMask().GetPaths() {
		if path != "nickname" && path != "avatar_url" {
			return nil, biz.ErrUserInvalidArgument
		}
	}
	patch := &v1.User{}
	fieldmask.Update(req.GetUpdateMask(), patch, req.GetUser())
	u := convertUser(patch)
	update := biz.UserUpdate{}
	for _, p := range req.GetUpdateMask().GetPaths() {
		switch p {
		case "nickname":
			if !validNickname(u.Nickname) {
				return nil, biz.ErrUserInvalidArgument
			}
			n := strings.TrimSpace(u.Nickname)
			update.Nickname = &n
		case "avatar_url":
			if !validAvatar(u.AvatarURL) {
				return nil, biz.ErrUserInvalidArgument
			}
			update.AvatarURL = &u.AvatarURL
		default:
			return nil, biz.ErrUserInvalidArgument
		}
	}
	updated, err := s.uc.UpdateUser(ctx, id, update)
	if err != nil {
		return nil, err
	}
	return &v1.User{Id: updated.ID.String(), Email: updated.Email, Nickname: updated.Nickname, AvatarUrl: updated.AvatarURL, PasswordHash: updated.PasswordHash, CredentialVersion: updated.CredentialVersion, Role: updated.Role, CreatedAt: timestamppb.New(updated.CreatedAt), UpdatedAt: timestamppb.New(updated.UpdatedAt)}, nil
}
func (s *UserService) UpdatePassword(ctx context.Context, req *v1.UpdatePasswordRequest) (*emptypb.Empty, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil || req.GetPasswordHash() == "" {
		return nil, biz.ErrUserInvalidArgument
	}
	if err = s.uc.UpdateUserPassword(ctx, id, req.GetPasswordHash()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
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
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil
}
