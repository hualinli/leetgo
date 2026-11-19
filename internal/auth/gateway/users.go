package gateway

import (
	"context"
	"errors"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	v1 "github.com/hualinli/leetgo/api/user/v1"
	"github.com/hualinli/leetgo/internal/auth/biz"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

type Users struct{ client v1.UserServiceClient }

func NewUsers(client v1.UserServiceClient) *Users { return &Users{client: client} }
func convert(u *v1.User) *biz.User {
	return &biz.User{ID: u.GetId(), Email: u.GetEmail(), Nickname: u.GetNickname(), AvatarURL: u.GetAvatarUrl(), PasswordHash: u.GetPasswordHash(), CredentialVersion: u.GetCredentialVersion(), Role: u.GetRole(), CreatedAt: u.GetCreatedAt().AsTime(), UpdatedAt: u.GetUpdatedAt().AsTime()}
}
func mapError(err error) error {
	if err == nil {
		return nil
	}
	ke := kerrors.FromError(err)
	if ke.Reason == v1.ErrorReason_USER_NOT_FOUND.String() {
		return biz.ErrNotFound
	}
	if ke.Reason == v1.ErrorReason_USER_EMAIL_EXISTS.String() {
		return biz.ErrConflict
	}
	if ke.Reason == v1.ErrorReason_USER_INVALID_ARGUMENT.String() {
		return biz.ErrInvalid
	}
	return err
}
func (g *Users) Create(ctx context.Context, u biz.User) (*biz.User, error) {
	v, err := g.client.CreateUser(ctx, &v1.CreateUserRequest{Email: u.Email, Nickname: u.Nickname, PasswordHash: u.PasswordHash})
	if err != nil {
		return nil, mapError(err)
	}
	return convert(v), nil
}
func (g *Users) ByID(ctx context.Context, id string) (*biz.User, error) {
	v, err := g.client.GetUser(ctx, &v1.GetUserRequest{Id: id})
	if err != nil {
		return nil, mapError(err)
	}
	return convert(v), nil
}
func (g *Users) ByEmail(ctx context.Context, email string) (*biz.User, error) {
	v, err := g.client.GetUserByEmail(ctx, &v1.GetUserByEmailRequest{Email: email})
	if err != nil {
		return nil, mapError(err)
	}
	return convert(v), nil
}
func (g *Users) Update(ctx context.Context, id string, u biz.UserUpdate) (*biz.User, error) {
	req := &v1.UpdateUserRequest{User: &v1.User{Id: id}, UpdateMask: &fieldmaskpb.FieldMask{}}
	if u.Nickname != nil {
		req.User.Nickname = *u.Nickname
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "nickname")
	}
	if u.AvatarURL != nil {
		req.User.AvatarUrl = *u.AvatarURL
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "avatar_url")
	}
	if len(req.UpdateMask.Paths) == 0 {
		return nil, biz.ErrInvalid
	}
	v, err := g.client.UpdateUser(ctx, req)
	if err != nil {
		return nil, mapError(err)
	}
	return convert(v), nil
}
func (g *Users) SetPassword(ctx context.Context, id, hash string) error {
	_, err := g.client.UpdatePassword(ctx, &v1.UpdatePasswordRequest{Id: id, PasswordHash: hash})
	if errors.Is(err, context.Canceled) {
		return err
	}
	return mapError(err)
}
