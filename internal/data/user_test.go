package data

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
)

func TestUserRepoPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := context.Background()
	repo := NewUserRepo(data)
	email := uuid.NewString() + "@example.com"
	created, err := repo.CreateUser(ctx, &biz.User{Email: email, Nickname: "before", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := data.pool.Exec(context.Background(), "DELETE FROM users WHERE id=$1", created.ID); err != nil {
			t.Error(err)
		}
	})
	_, err = repo.CreateUser(ctx, &biz.User{Email: email, Nickname: "duplicate", PasswordHash: "hash"})
	if !errors.Is(err, biz.ErrUserEmailExists) {
		t.Fatalf("duplicate email: %v", err)
	}
	avatar := "https://example.com/avatar.png"
	updated, err := repo.UpdateUser(ctx, created.ID, biz.UserUpdate{AvatarURL: &avatar})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Nickname != "before" || updated.AvatarURL != avatar {
		t.Fatalf("partial update: %+v", updated)
	}
	if err = repo.UpdateUserPassword(ctx, created.ID, "newhash"); err != nil {
		t.Fatal(err)
	}
	updated, err = repo.GetUserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if updated.PasswordHash != "newhash" || updated.CredentialVersion != 1 {
		t.Fatalf("password update: %+v", updated)
	}
}
