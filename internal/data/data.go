package data

import (
	"context"
	"encoding/base32"
	"errors"
	"fmt"
	"time"

	"github.com/hualinli/leetgo/db/migrations"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/data/sqlc"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Data holds the long-lived storage clients shared by repos.
type Data struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func newRecordID() string {
	id := uuid.New()
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(id[:])
}

// queryLogger prints every statement when database.debug is on. It exists so
// the explicit-SQL layer stays observable without a debugger.
type queryLogger struct{}

func (queryLogger) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	log.Debug("sql", "query", data.SQL)
	return ctx
}

func (queryLogger) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func validateDatabase(dc *conf.Data_Database) error {
	if driver := dc.GetDriver(); driver != "postgres" && driver != "pgx" {
		return fmt.Errorf("unsupported database driver %q: only postgres is supported", driver)
	}
	if dc.GetSource() == "" {
		return errors.New("database source required")
	}
	return nil
}

// NewData opens the pool, applies pending migrations when enabled and wires the
// generated queries. PostgreSQL is the only supported driver.
func NewData(c *conf.Data) (*Data, func(), error) {
	dc := c.GetDatabase()
	if err := validateDatabase(dc); err != nil {
		return nil, nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(dc.GetSource())
	if err != nil {
		return nil, nil, fmt.Errorf("parse dsn: %w", err)
	}
	if dc.GetDebug() {
		cfg.ConnConfig.Tracer = queryLogger{}
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, err
	}

	// Auto migration is a convenience for local development. In production,
	// apply schema changes as a separate reviewed step instead.
	if dc.GetAutoMigrate() {
		if err := migrateUp(dc.GetSource()); err != nil {
			pool.Close()
			return nil, nil, err
		}
	}

	cleanup := func() {
		log.Info("closing the data resources")
		pool.Close()
	}
	return &Data{pool: pool, queries: sqlc.New(pool)}, cleanup, nil
}

// MigrateUp 只执行内嵌迁移，不创建业务连接池。
func MigrateUp(dc *conf.Data_Database) error {
	if err := validateDatabase(dc); err != nil {
		return err
	}
	return migrateUp(dc.GetSource())
}

func migrateUp(dsn string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("migrations source: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}
