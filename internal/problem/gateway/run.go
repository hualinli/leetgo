package gateway

import (
	"context"
	"errors"
	"strings"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/log"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/judge"
)

// Free execution has no associated problem limits.
const (
	freeRunCPUTime     = time.Second
	freeRunMemoryBytes = 64 << 20
)

type Runs struct {
	v1.UnimplementedRunServiceServer
	client v1.ProblemServiceClient
	auth   *authservice.AuthService
	runner *judge.Runner
	limit  *RunLimiter
}

func NewRuns(client v1.ProblemServiceClient, auth *authservice.AuthService, runner *judge.Runner, limit *RunLimiter) *Runs {
	return &Runs{client: client, auth: auth, runner: runner, limit: limit}
}

func (g *Runs) RunSample(ctx context.Context, req *v1.RunSampleRequest) (*v1.RunSampleResult, error) {
	userID, err := g.auth.Subject(ctx)
	if err != nil {
		return nil, err
	}
	source := req.GetSource()
	if len(source) > 64<<10 || strings.TrimSpace(source) == "" {
		return nil, kerrors.BadRequest("INVALID_SOURCE", "code must contain between 1 and 65536 bytes")
	}
	language := req.GetLanguage()
	if language != "" && language != "python" && language != "go" {
		return nil, kerrors.BadRequest("UNSUPPORTED_LANGUAGE", "supported languages are python and go")
	}
	allowed, err := g.limit.allow(ctx, userID)
	if err != nil {
		log.Warn("check trial run rate limit", "err", err)
		return nil, kerrors.ServiceUnavailable("RUN_LIMIT_UNAVAILABLE", "trial run rate limit unavailable")
	}
	if !allowed {
		return nil, kerrors.New(429, "RUN_RATE_LIMITED", "运行次数过多，请稍后再试")
	}
	if req.GetSlug() == "" && req.GetSampleNumber() == 0 {
		if language == "go" {
			return g.runGoFree(ctx, source)
		}
		result, err := g.runner.Execute(ctx, source, "", freeRunCPUTime, freeRunMemoryBytes)
		return runResponse(result, "", err)
	}
	problem, err := g.client.GetProblem(ctx, &v1.GetProblemRequest{Slug: req.GetSlug()})
	if err != nil {
		return nil, err
	}
	if problem.GetMode() != "stdin_stdout" {
		return nil, kerrors.BadRequest("UNSUPPORTED_RUN_MODE", "this problem does not support ACM sample runs")
	}
	number := int(req.GetSampleNumber())
	cpu := min(time.Duration(problem.GetTimeLimitMs())*time.Millisecond, 2*time.Second)
	memory := min(int64(problem.GetMemoryLimitKb())*1024, 256<<20)
	if language == "go" {
		return g.runGo(ctx, source, problem.GetSamples(), number, cpu, memory)
	}
	if number < 1 || number > len(problem.GetSamples()) {
		return nil, kerrors.BadRequest("INVALID_SAMPLE", "sample number is out of range")
	}
	sample := problem.GetSamples()[number-1]
	result, err := g.runner.Run(ctx, source, sample.GetInput(), sample.GetExpectedOutput(), cpu, memory)
	return runResponse(result, sample.GetExpectedOutput(), err)
}

// runGoFree compiles source and executes it once with empty stdin.
func (g *Runs) runGoFree(ctx context.Context, source string) (*v1.RunSampleResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	build, elapsed, err := g.runner.RunGoOnce(ctx, source, "", freeRunCPUTime, freeRunMemoryBytes)
	response, err := runResponse(build, "", err)
	if err != nil {
		return nil, err
	}
	response.CompileMs = int32(elapsed.Milliseconds())
	return response, nil
}

func (g *Runs) runGo(ctx context.Context, source string, available []*v1.Sample, number int, cpu time.Duration, memory int64) (*v1.RunSampleResult, error) {
	if len(available) == 0 || number < 0 || number > len(available) {
		return nil, kerrors.BadRequest("INVALID_SAMPLE", "sample number is out of range")
	}
	first := 1
	if number > 0 {
		available = available[number-1 : number]
		first = number
	}

	samples := make([]judge.Sample, 0, len(available))
	for _, sample := range available {
		samples = append(samples, judge.Sample{Input: sample.GetInput(), Expected: sample.GetExpectedOutput()})
	}
	ctx, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	build, results, elapsed, err := g.runner.RunGo(ctx, source, samples, cpu, memory)
	response, err := runResponse(build, "", err)
	if err != nil {
		return nil, err
	}
	response.CompileMs = int32(elapsed.Milliseconds())
	if build.Verdict != "OK" {
		return response, nil
	}
	response.Verdict = "AC"
	for i, result := range results {
		response.Cases = append(response.Cases, &v1.RunCaseResult{
			SampleNumber: int32(first + i), Verdict: result.Verdict, Stdout: result.Stdout,
			Stderr: result.Stderr, ExpectedOutput: samples[i].Expected,
		})
		if response.Verdict == "AC" && result.Verdict != "AC" {
			response.Verdict = result.Verdict
		}
	}
	return response, nil
}

func runResponse(result judge.Result, expected string, err error) (*v1.RunSampleResult, error) {
	if errors.Is(err, judge.ErrBusy) {
		return nil, kerrors.New(429, "RUN_BUSY", "trial runner is busy")
	}
	if errors.Is(err, judge.ErrExecutorFile) {
		log.Warn("prepare trial run files", "err", err)
		return nil, kerrors.InternalServer("RUN_FILE_ERROR", "判题器准备运行文件失败")
	}
	if err != nil {
		log.Warn("sample run failed", "err", err)
		return nil, kerrors.ServiceUnavailable("RUN_UNAVAILABLE", "trial runner unavailable")
	}
	return &v1.RunSampleResult{
		Verdict: result.Verdict, Stdout: result.Stdout, Stderr: result.Stderr,
		ExpectedOutput: expected,
	}, nil
}
