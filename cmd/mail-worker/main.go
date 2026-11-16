package main

import (
	"context"
	"github.com/hualinli/leetgo/internal/mail"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		slog.Error("RABBITMQ_URL required")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := mail.Consume(ctx, url, mail.SimulatedSender{}); err != nil && ctx.Err() == nil {
		slog.Error("mail worker stopped", "err", err)
		os.Exit(1)
	}
}
