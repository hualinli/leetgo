package data

import (
	"context"
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
	"github.com/hualinli/leetgo/db/migrations"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestUserRoleMigrationPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.Migrate(7); err != nil {
		t.Fatal(err)
	}

	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := context.Background()
	id := uuid.New()
	if _, err := data.pool.Exec(ctx, "INSERT INTO users (id, email, nickname, password_hash) VALUES ($1, $2, $3, $4)",
		id, "existing@example.com", "existing", "hash"); err != nil {
		t.Fatal(err)
	}
	if err := m.Migrate(8); err != nil {
		t.Fatal(err)
	}
	user, err := NewUserRepo(data).GetUser(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != "user" {
		t.Fatalf("existing user role = %q, want user", user.Role)
	}
}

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
	if created.Role != "user" {
		t.Fatalf("new user role = %q, want user", created.Role)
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
	_, err = data.pool.Exec(ctx, "UPDATE users SET role = $1 WHERE id = $2", "invalid", created.ID)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "users_role_check" {
		t.Fatalf("invalid role: got %v, want users_role_check violation", err)
	}
	if _, err := data.pool.Exec(ctx, "UPDATE users SET role = $1 WHERE id = $2", "admin", created.ID); err != nil {
		t.Fatal(err)
	}
	admin, err := repo.GetUser(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if admin.Role != "admin" {
		t.Fatalf("promoted user role = %q, want admin", admin.Role)
	}
	avatar := "https://example.com/avatar.png"
	updated, err := repo.UpdateUser(ctx, created.ID, biz.UserUpdate{AvatarURL: &avatar})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Nickname != "before" || updated.AvatarURL != avatar || updated.Role != "admin" {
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
