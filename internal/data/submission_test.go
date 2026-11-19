package data

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/hualinli/leetgo/db/migrations"
	"github.com/hualinli/leetgo/internal/conf"
)

func TestSubmissionMigrationPostgres(t *testing.T) {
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
	if err := m.Migrate(9); err != nil {
		t.Fatal(err)
	}
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	for _, version := range []uint{10, 9, 10} {
		if err := m.Migrate(version); err != nil {
			t.Fatal(err)
		}
		var exists bool
		err := data.pool.QueryRow(t.Context(), "SELECT to_regclass('submission') IS NOT NULL").Scan(&exists)
		if err != nil || exists != (version == 10) {
			t.Fatalf("migration version %d: table exists = %t, error = %v", version, exists, err)
		}
	}
}
