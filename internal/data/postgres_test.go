package data

import (
	"context"
	"testing"

	"github.com/hualinli/leetgo/internal/conf"
)

// TestNewDataPostgres exercises the production wiring end to end: driver
// validation, the pgx pool, and the embedded migrations. It is skipped unless
// LEETGO_TEST_PG holds a DSN, so `go test ./...` stays dependency-free.
//
//	docker compose up -d postgres
//	LEETGO_TEST_PG='postgres://postgres:postgres@127.0.0.1:5432/leetgo?sslmode=disable' \
//	  go test ./internal/data -run TestNewDataPostgres -v
func TestNewDataPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)

	d, cleanup, err := NewData(&conf.Data{
		Database: &conf.Data_Database{
			Driver:      "postgres",
			Source:      dsn,
			AutoMigrate: true,
		},
	})
	if err != nil {
		t.Fatalf("NewData: %v", err)
	}
	t.Cleanup(cleanup)

	// Migrations must have created the users table; a missing one means the
	// embedded FS path or the golang-migrate wiring is broken.
	var n int
	if err := d.pool.QueryRow(context.Background(), "SELECT count(*) FROM users").Scan(&n); err != nil {
		t.Fatalf("query users: %v", err)
	}
}

// Only PostgreSQL is a supported target; anything else must fail at startup
// rather than at the first query.
func TestNewDataRejectsUnknownDriver(t *testing.T) {
	_, _, err := NewData(&conf.Data{
		Database: &conf.Data_Database{Driver: "mysql", Source: "root@tcp(127.0.0.1:3306)/test"},
	})
	if err == nil {
		t.Fatal("NewData(mysql) = nil error, want rejection")
	}
}

func TestMigrateUpPostgres(t *testing.T) {
	db := &conf.Data_Database{Driver: "postgres", Source: isolatedTestDSN(t)}
	for range 2 {
		if err := MigrateUp(db); err != nil {
			t.Fatal(err)
		}
	}
	d, cleanup, err := NewData(&conf.Data{Database: db})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if _, err := d.pool.Exec(t.Context(), "SELECT 1 FROM users LIMIT 0"); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateUpInvalidConfig(t *testing.T) {
	for _, db := range []*conf.Data_Database{nil, {Driver: "postgres"}, {Driver: "mysql", Source: "invalid"}} {
		if err := MigrateUp(db); err == nil {
			t.Fatalf("unexpected success for %v", db)
		}
	}
}
