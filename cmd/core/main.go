package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"strconv"
	"sync"

	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/env"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	agentqueue "github.com/hualinli/leetgo/internal/agent/queue"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/data"
	"github.com/hualinli/leetgo/internal/submission/queue"
)

func newApp(gs *grpc.Server, dispatcher *queue.Dispatcher, reconciler *queue.Reconciler, authoringDispatcher *agentqueue.Dispatcher) (*kratos.App, func()) {
	var stop context.CancelFunc
	var wg sync.WaitGroup
	app := kratos.New(kratos.Name("leetgo.core"), kratos.Server(gs), kratos.BeforeStart(func(ctx context.Context) error {
		ctx, stop = context.WithCancel(ctx)
		wg.Go(func() { dispatcher.Run(ctx) })
		wg.Go(func() { reconciler.Run(ctx) })
		wg.Go(func() { authoringDispatcher.Run(ctx) })
		return nil
	}))
	return app, func() {
		if stop != nil {
			stop()
			wg.Wait()
		}
		dispatcher.Wait()
		authoringDispatcher.Wait()
	}
}
func main() {
	path := flag.String("conf", "configs/core/config.yaml", "config file")
	migrateOnly := flag.Bool("migrate-only", false, "apply database migrations and exit")
	flag.Parse()
	c := config.New(config.WithSource(file.NewSource(*path), env.NewSource("KRATOS")))
	defer c.Close()
	if err := c.Load(); err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}
	var cfg conf.Bootstrap
	if err := c.Scan(&cfg); err != nil {
		slog.Error("scan config", "err", err)
		os.Exit(1)
	}
	if cfg.Data == nil {
		slog.Error("data config required")
		os.Exit(1)
	}
	if value, ok := os.LookupEnv("RABBITMQ_URL"); ok {
		cfg.Data.RabbitmqUrl = value
	}
	if source, ok := os.LookupEnv("DATABASE_SOURCE"); ok {
		if cfg.Data.Database == nil {
			slog.Error("database config required")
			os.Exit(1)
		}
		cfg.Data.Database.Source = source
	}
	if *migrateOnly {
		if err := data.MigrateUp(cfg.Data.GetDatabase()); err != nil {
			slog.Error("migrate database", "err", err)
			os.Exit(1)
		}
		slog.Info("database migrations up to date")
		return
	}
	if addr := os.Getenv("CORE_LISTEN_ADDR"); addr != "" {
		if cfg.GetServer().GetGrpc() == nil {
			slog.Error("core grpc config required")
			os.Exit(1)
		}
		cfg.Server.Grpc.Addr = addr
	}
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		if cfg.Data.Redis == nil {
			cfg.Data.Redis = &conf.Data_Redis{}
		}
		cfg.Data.Redis.Addr = addr
	}
	if value, ok := os.LookupEnv("CORE_AUTO_MIGRATE"); ok {
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			slog.Error("invalid CORE_AUTO_MIGRATE")
			os.Exit(1)
		}
		if cfg.Data.Database == nil {
			slog.Error("database config required")
			os.Exit(1)
		}
		cfg.Data.Database.AutoMigrate = enabled
	}
	app, cleanup, err := wireApp(cfg.Server, cfg.Data)
	if err != nil {
		slog.Error("initialize core", "err", err)
		os.Exit(1)
	}
	defer cleanup()
	if err = app.Run(); err != nil {
		slog.Error("run core", "err", err)
		os.Exit(1)
	}
}
