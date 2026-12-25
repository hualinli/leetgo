package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/hualinli/leetgo/internal/mail"
)

func main() {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		slog.Error("RABBITMQ_URL required")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var ready atomic.Bool
	if healthAddr := strings.TrimSpace(os.Getenv("HEALTH_ADDR")); healthAddr != "" {
		if err := startHealthServer(ctx, healthAddr, &ready); err != nil {
			slog.Error("start health server", "addr", healthAddr, "err", err)
			os.Exit(1)
		}
	}

	if err := mail.ConsumeWithStatus(ctx, url, mail.SimulatedSender{}, ready.Store); err != nil && ctx.Err() == nil {
		slog.Error("mail worker stopped", "err", err)
		os.Exit(1)
	}
}

func startHealthServer(ctx context.Context, addr string, ready *atomic.Bool) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		if ready.Load() {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok\n"))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("not ready\n"))
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 2 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			slog.Warn("health server stopped", "err", err)
		}
	}()
	return nil
}
