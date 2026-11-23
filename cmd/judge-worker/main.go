package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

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

	slog.Info("judge worker started",
		"core_addr", coreAddr,
		"go_judge_addr", goJudgeAddr,
		"python_path", pythonPath,
		"concurrency", concurrency,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := judgeworker.Consume(ctx, rabbitURL, proc, judgeworker.ConsumerOptions{Concurrency: concurrency}); err != nil && ctx.Err() == nil {
		slog.Error("judge worker stopped", "err", err)
		return 1
	}
	slog.Info("judge worker stopped")
	return 0
}

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
