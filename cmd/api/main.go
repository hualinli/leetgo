package main

import (
	"flag"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/env"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/hualinli/leetgo/internal/conf"
	"log/slog"
	"os"
	"strings"
)

func newApp(gs *grpc.Server, hs *http.Server) *kratos.App {
	return kratos.New(kratos.Name("leetgo.api"), kratos.Server(gs, hs))
}
func main() {
	path := flag.String("conf", "configs/api/config.yaml", "config file")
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
	if cfg.Auth == nil {
		slog.Error("auth config required")
		os.Exit(1)
	}
	for name, target := range map[string]*string{"CORE_ADDR": &cfg.Auth.CoreAddr, "REDIS_ADDR": &cfg.Auth.RedisAddr, "RABBITMQ_URL": &cfg.Auth.RabbitmqUrl, "JWT_SECRET": &cfg.Auth.JwtSecret} {
		if value, ok := os.LookupEnv(name); ok {
			*target = value
		}
	}
	if raw := strings.TrimSpace(os.Getenv("TRUSTED_PROXIES")); raw != "" && cfg.Server != nil && cfg.Server.Http != nil {
		var proxies []string
		for _, entry := range strings.Split(raw, ",") {
			if p := strings.TrimSpace(entry); p != "" {
				proxies = append(proxies, p)
			}
		}
		if len(proxies) > 0 {
			cfg.Server.Http.TrustedProxies = proxies
		}
	}
	app, cleanup, err := wireApp(cfg.Server, cfg.Auth)
	if err != nil {
		slog.Error("initialize api", "err", err)
		os.Exit(1)
	}
	defer cleanup()
	if err = app.Run(); err != nil {
		slog.Error("run api", "err", err)
		os.Exit(1)
	}
}
