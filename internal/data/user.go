package data

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type userRepo struct{ data *Data }

func NewUserRepo(data *Data) biz.UserRepo { return &userRepo{data: data} }
func userToBiz(po sqlc.User) *biz.User {
	return &biz.User{ID: po.ID, Email: po.Email, Nickname: po.Nickname, AvatarURL: po.AvatarUrl, PasswordHash: po.PasswordHash, CredentialVersion: po.CredentialVersion, Role: po.Role, CreatedAt: po.CreatedAt, UpdatedAt: po.UpdatedAt}
}
func userError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return biz.ErrUserNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return biz.ErrUserEmailExists
	}
	return err
}
func (r *userRepo) CreateUser(ctx context.Context, u *biz.User) (*biz.User, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	po, err := r.data.queries.CreateUser(ctx, sqlc.CreateUserParams{ID: id, Email: u.Email, Nickname: u.Nickname, PasswordHash: u.PasswordHash})
	if err != nil {
		return nil, userError(err)
	}
	return userToBiz(po), nil
}
func (r *userRepo) GetUser(ctx context.Context, id uuid.UUID) (*biz.User, error) {
	po, err := r.data.queries.GetUser(ctx, id)
	if err != nil {
		return nil, userError(err)
	}
	return userToBiz(po), nil
}
func (r *userRepo) GetUserByEmail(ctx context.Context, email string) (*biz.User, error) {
	po, err := r.data.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, userError(err)
	}
	return userToBiz(po), nil
}
func (r *userRepo) UpdateUser(ctx context.Context, id uuid.UUID, u biz.UserUpdate) (*biz.User, error) {
	p := sqlc.UpdateUserParams{ID: id}
	if u.Nickname != nil {
		p.SetNickname = true
		p.Nickname = *u.Nickname
	}
	if u.AvatarURL != nil {
		p.SetAvatar = true
		p.AvatarUrl = *u.AvatarURL
	}
	po, err := r.data.queries.UpdateUser(ctx, p)
	if err != nil {
		return nil, userError(err)
	}
	return userToBiz(po), nil
}
func (r *userRepo) UpdateUserPassword(ctx context.Context, id uuid.UUID, hash string) error {
	n, err := r.data.queries.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{ID: id, PasswordHash: hash})
	if err != nil {
		return userError(err)
	}
	if n == 0 {
		return biz.ErrUserNotFound
	}
	return nil
}
