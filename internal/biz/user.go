package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/user/v1"
)

var (
	ErrUserNotFound        = errors.NotFound(v1.ErrorReason_USER_NOT_FOUND.String(), "user not found")
	ErrUserInvalidArgument = errors.BadRequest(v1.ErrorReason_USER_INVALID_ARGUMENT.String(), "invalid user argument")
	ErrUserEmailExists     = errors.Conflict(v1.ErrorReason_USER_EMAIL_EXISTS.String(), "email already registered")
)

type User struct {
	ID                                       uuid.UUID
	Email, Nickname, AvatarURL, PasswordHash string
	CreatedAt, UpdatedAt                     time.Time
	CredentialVersion                        int64
	Role                                     string
}

type UserUpdate struct{ Nickname, AvatarURL *string }

type UserRepo interface {
	CreateUser(context.Context, *User) (*User, error)
	GetUser(context.Context, uuid.UUID) (*User, error)
	GetUserByEmail(context.Context, string) (*User, error)
	UpdateUser(context.Context, uuid.UUID, UserUpdate) (*User, error)
	UpdateUserPassword(context.Context, uuid.UUID, string) error
}

type UserUsecase struct{ repo UserRepo }

func NewUserUsecase(repo UserRepo) *UserUsecase { return &UserUsecase{repo: repo} }
func (u *UserUsecase) CreateUser(ctx context.Context, user *User) (*User, error) {
	return u.repo.CreateUser(ctx, user)
}
func (u *UserUsecase) GetUser(ctx context.Context, id uuid.UUID) (*User, error) {
	return u.repo.GetUser(ctx, id)
}
func (u *UserUsecase) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return u.repo.GetUserByEmail(ctx, email)
}
func (u *UserUsecase) UpdateUser(ctx context.Context, id uuid.UUID, update UserUpdate) (*User, error) {
	return u.repo.UpdateUser(ctx, id, update)
}
func (u *UserUsecase) UpdateUserPassword(ctx context.Context, id uuid.UUID, hash string) error {
	return u.repo.UpdateUserPassword(ctx, id, hash)
}
