package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/user/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

type fakeUserRepo struct {
	user   *biz.User
	update biz.UserUpdate
}

func (r *fakeUserRepo) CreateUser(_ context.Context, u *biz.User) (*biz.User, error) {
	r.user = u
	u.ID = uuid.New()
	u.CreatedAt = time.Now()
	u.UpdatedAt = u.CreatedAt
	return u, nil
}
func (r *fakeUserRepo) GetUser(_ context.Context, _ uuid.UUID) (*biz.User, error) { return r.user, nil }
func (r *fakeUserRepo) GetUserByEmail(_ context.Context, _ string) (*biz.User, error) {
	return r.user, nil
}
func (r *fakeUserRepo) UpdateUser(_ context.Context, _ uuid.UUID, u biz.UserUpdate) (*biz.User, error) {
	r.update = u
	return r.user, nil
}
func (r *fakeUserRepo) UpdateUserPassword(context.Context, uuid.UUID, string) error { return nil }
func TestUserServiceValidatesAndNormalizes(t *testing.T) {
	repo := &fakeUserRepo{}
	svc := NewUserService(biz.NewUserUsecase(repo))
	ctx := context.Background()
	_, err := svc.CreateUser(ctx, &v1.CreateUserRequest{Email: " EXAMPLE@Example.com ", Nickname: "  Alice  ", PasswordHash: "hashed"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.user.Email != "example@example.com" || repo.user.Nickname != "Alice" {
		t.Fatalf("unexpected user: %+v", repo.user)
	}
	repo.user.Role = "admin"
	user, err := svc.GetUser(ctx, &v1.GetUserRequest{Id: repo.user.ID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if user.GetRole() != "admin" {
		t.Fatalf("internal user role = %q, want admin", user.GetRole())
	}
	_, err = svc.UpdateUser(ctx, &v1.UpdateUserRequest{User: &v1.User{Id: repo.user.ID.String(), Nickname: " Bob "}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}}})
	if err != nil {
		t.Fatal(err)
	}
	if repo.update.Nickname == nil || *repo.update.Nickname != "Bob" || repo.update.AvatarURL != nil {
		t.Fatalf("unexpected update: %+v", repo.update)
	}
	_, err = svc.UpdateUser(ctx, &v1.UpdateUserRequest{User: &v1.User{Id: repo.user.ID.String(), PasswordHash: "oops"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"password_hash"}}})
	if err == nil {
		t.Fatal("expected forbidden field to be rejected")
	}
	_, err = svc.UpdateUser(ctx, &v1.UpdateUserRequest{User: &v1.User{Id: repo.user.ID.String(), Role: "user"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"role"}}})
	if err == nil {
		t.Fatal("expected role update to be rejected")
	}
	_, err = svc.UpdateUser(ctx, &v1.UpdateUserRequest{User: &v1.User{Id: repo.user.ID.String(), AvatarUrl: "javascript:alert(1)"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"avatar_url"}}})
	if err == nil {
		t.Fatal("expected invalid avatar to be rejected")
	}
}
