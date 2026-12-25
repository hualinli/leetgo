package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/judge"
	"github.com/hualinli/leetgo/internal/judgeworker"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	os.Exit(run())
}

func run() int {
	rabbitURL := strings.TrimSpace(os.Getenv("RABBITMQ_URL"))
	if rabbitURL == "" {
		slog.Error("RABBITMQ_URL required")
		return 1
	}

	coreAddr := envOrDefault("CORE_ADDR", "127.0.0.1:9001")
	goJudgeAddr := envOrDefault("GO_JUDGE_ADDR", "127.0.0.1:5051")
	pythonPath := envOrDefault("GO_JUDGE_PYTHON", "/usr/bin/python3")
	goJudgeToken := os.Getenv("GO_JUDGE_TOKEN")
	healthAddr := strings.TrimSpace(os.Getenv("HEALTH_ADDR"))

	concurrency := 2
	if raw := strings.TrimSpace(os.Getenv("JUDGE_CONCURRENCY")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			slog.Error("JUDGE_CONCURRENCY must be a positive integer", "value", raw)
			return 1
		}
		concurrency = n
	}

	coreConn, err := grpc.NewClient(coreAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("dial core gRPC", "core_addr", coreAddr, "err", err)
		return 1
	}
	defer coreConn.Close()

	judgeConn, err := grpc.NewClient(goJudgeAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("dial go-judge gRPC", "go_judge_addr", goJudgeAddr, "err", err)
		return 1
	}
	defer judgeConn.Close()

	runner := judge.NewRunnerWithSlots(judgeConn, goJudgeToken, pythonPath, concurrency)
	cache := judgeworker.NewCaseCache(judgeworker.DefaultCacheBytes)
	proc := judgeworker.NewProcessor(v1.NewInternalSubmissionServiceClient(coreConn), runner, cache)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var ready atomic.Bool
	if healthAddr != "" {
		if err := startHealthServer(ctx, healthAddr, &ready); err != nil {
			slog.Error("start health server", "addr", healthAddr, "err", err)
			return 1
		}
	}

	slog.Info("judge worker started",
		"core_addr", coreAddr,
		"go_judge_addr", goJudgeAddr,
		"python_path", pythonPath,
		"concurrency", concurrency,
		"health_addr", healthAddr,
	)

	if err := judgeworker.Consume(ctx, rabbitURL, proc, judgeworker.ConsumerOptions{
		Concurrency: concurrency,
		OnReady:     ready.Store,
	}); err != nil && ctx.Err() == nil {
		slog.Error("judge worker stopped", "err", err)
		return 1
	}
	slog.Info("judge worker stopped")
	return 0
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

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
