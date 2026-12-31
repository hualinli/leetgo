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
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/agent"
	"github.com/hualinli/leetgo/internal/agent/authoring"
	agentqueue "github.com/hualinli/leetgo/internal/agent/queue"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	os.Exit(run())
}

func run() int {
	listenAddr := envOrDefault("AGENT_LISTEN_ADDR", "127.0.0.1:9002")
	healthAddr := strings.TrimSpace(os.Getenv("HEALTH_ADDR"))
	coreAddr := envOrDefault("CORE_ADDR", "127.0.0.1:9001")
	redisAddr := envOrDefault("REDIS_ADDR", "127.0.0.1:6379")
	goJudgeAddr := envOrDefault("GO_JUDGE_ADDR", "127.0.0.1:5051")
	pythonPath := envOrDefault("GO_JUDGE_PYTHON", "/usr/bin/python3")
	goJudgeToken := os.Getenv("GO_JUDGE_TOKEN")
	rabbitURL := strings.TrimSpace(os.Getenv("RABBITMQ_URL"))

	maxRounds := envIntOrDefault("AGENT_MAX_ROUNDS", 5)
	maxVerifies := envIntOrDefault("AGENT_MAX_VERIFY_CALLS", 2)
	maxCompares := envIntOrDefault("AGENT_MAX_COMPARE_CALLS", 3)
	timeoutSec := envIntOrDefault("AGENT_TIMEOUT_SECONDS", 50)
	dailyQuota := envIntOrDefault("AGENT_DAILY_QUOTA", 20)
	sandboxSlots := envIntOrDefault("AGENT_SANDBOX_SLOTS", 2)
	authoringConcurrency := envIntOrDefault("AUTHORING_CONCURRENCY", 1)
	authoringMaxRepair := envIntOrDefault("AUTHORING_MAX_REPAIR_ROUNDS", 2)
	authoringTimeoutSec := envIntOrDefault("AUTHORING_TIMEOUT_SECONDS", 300)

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

	redisClient := authdata.NewRedis(redisAddr)
	defer redisClient.Close()
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	if err := redisClient.Ping(pingCtx).Err(); err != nil {
		cancelPing()
		slog.Error("ping redis", "redis_addr", redisAddr, "err", err)
		return 1
	}
	cancelPing()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	chatModel, modelName, err := buildChatModel(ctx, "LLM_MODEL", "", 45*time.Second)
	if err != nil {
		slog.Error("configure LLM chat model", "err", err)
		return 1
	}
	authorModel, authorModelName, err := buildChatModel(ctx, "AUTHORING_LLM_MODEL", modelName, 180*time.Second)
	if err != nil {
		slog.Error("configure authoring LLM chat model", "err", err)
		return 1
	}
	blindModel := authorModel
	blindModelName := authorModelName
	if override := strings.TrimSpace(os.Getenv("AUTHORING_BLIND_MODEL")); override != "" && override != authorModelName {
		blindModel, blindModelName, err = buildChatModel(ctx, "AUTHORING_BLIND_MODEL", authorModelName, 180*time.Second)
		if err != nil {
			slog.Error("configure authoring blind LLM chat model", "err", err)
			return 1
		}
	}

	runner := judge.NewRunnerWithSlots(judgeConn, goJudgeToken, pythonPath, sandboxSlots)
	coreAgentClient := agentv1.NewInternalAgentCoreServiceClient(coreConn)
	quota := agent.NewRedisQuota(redisClient, dailyQuota)
	diagnoser := agent.NewDiagnoser(
		coreAgentClient,
		agent.NewJudgeSandboxAdapter(runner),
		quota,
		chatModel,
		agent.Config{
			ModelName:       modelName,
			MaxModelRounds:  maxRounds,
			MaxVerifyCalls:  maxVerifies,
			MaxCompareCalls: maxCompares,
			TotalTimeout:    time.Duration(timeoutSec) * time.Second,
		},
	).WithVerifyFix(
		submissionv1.NewInternalSubmissionServiceClient(coreConn),
		runner,
	).WithMemory(agent.NewRedisMemory(redisClient))

	hinter := agent.NewHinter(
		coreAgentClient,
		agent.NewRedisHintStore(redisClient),
		quota,
		chatModel,
		agent.HintConfig{
			ModelName: modelName,
		},
	)
	hacker := agent.NewHacker(
		coreAgentClient,
		agent.NewJudgeSandboxAdapter(runner),
		agent.NewRedisHackCache(redisClient),
		quota,
		chatModel,
		agent.HackConfig{
			ModelName:    modelName,
			TotalTimeout: time.Duration(timeoutSec) * time.Second,
		},
	)

	var wg sync.WaitGroup
	if rabbitURL != "" {
		coreAuthoringClient := agentv1.NewInternalAuthoringServiceClient(coreConn)
		pipeline, err := authoring.NewPipeline(
			coreAgentClient,
			coreAuthoringClient,
			authoring.NewJudgeSandbox(runner),
			authorModel,
			blindModel,
			authoring.Config{
				ModelName:       authorModelName,
				BlindModelName:  blindModelName,
				MaxRepairRounds: authoringMaxRepair,
				TotalTimeout:    time.Duration(authoringTimeoutSec) * time.Second,
			},
		)
		if err != nil {
			slog.Error("build authoring pipeline", "err", err)
			return 1
		}
		worker := authoring.NewWorker(coreAuthoringClient, pipeline)
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := agentqueue.Consume(ctx, rabbitURL, worker, agentqueue.ConsumerOptions{
				Concurrency: authoringConcurrency,
			}); err != nil && ctx.Err() == nil {
				slog.Error("authoring queue consumer stopped", "err", err)
			}
		}()
	}

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		slog.Error("listen agent gRPC", "addr", listenAddr, "err", err)
		return 1
	}

	grpcServer := grpc.NewServer()
	agentv1.RegisterAgentServiceServer(grpcServer, agent.NewGRPCService(diagnoser).WithHinter(hinter).WithHacker(hacker))
	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthSrv)

	var ready atomic.Bool
	ready.Store(true)
	if healthAddr != "" {
		if err := startHealthServer(ctx, healthAddr, &ready); err != nil {
			slog.Error("start health server", "addr", healthAddr, "err", err)
			return 1
		}
	}

	go func() {
		<-ctx.Done()
		ready.Store(false)
		healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
		done := make(chan struct{})
		go func() {
			grpcServer.GracefulStop()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			grpcServer.Stop()
		}
	}()

	slog.Info("agent service started",
		"listen_addr", listenAddr,
		"core_addr", coreAddr,
		"redis_addr", redisAddr,
		"go_judge_addr", goJudgeAddr,
		"llm_configured", chatModel != nil,
		"llm_model", modelName,
		"authoring_enabled", rabbitURL != "",
		"authoring_model", authorModelName,
		"authoring_blind_model", blindModelName,
		"authoring_concurrency", authoringConcurrency,
		"max_rounds", maxRounds,
		"max_verify_calls", maxVerifies,
		"max_compare_calls", maxCompares,
		"timeout_seconds", timeoutSec,
		"daily_quota", dailyQuota,
	)

	if err := grpcServer.Serve(ln); err != nil && ctx.Err() == nil {
		slog.Error("agent gRPC server exited", "err", err)
		return 1
	}
	wg.Wait()
	slog.Info("agent service stopped")
	return 0
}

func buildChatModel(ctx context.Context, modelEnvKey, fallbackModel string, timeout time.Duration) (model.ToolCallingChatModel, string, error) {
	apiKey := strings.TrimSpace(os.Getenv("LLM_API_KEY"))
	baseURL := strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
	modelName := strings.TrimSpace(os.Getenv(modelEnvKey))
	if modelName == "" {
		modelName = strings.TrimSpace(fallbackModel)
	}
	if apiKey == "" {
		// 允许在未配置密钥时正常拉起服务，实际诊断/出题请求返回未配置错误，保证刷题和判题不受影响。
		return nil, modelName, nil
	}
	if modelName == "" {
		modelName = "gpt-4o-mini"
	}
	cm, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   modelName,
		Timeout: timeout,
	})
	if err != nil {
		return nil, "", err
	}
	return cm, modelName, nil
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

func envIntOrDefault(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		slog.Warn("invalid positive integer env, using default", "key", key, "value", raw, "default", fallback)
		return fallback
	}
	return v
}
