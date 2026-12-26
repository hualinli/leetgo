package gateway

import (
	"context"
	"errors"
	"slices"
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
	maxRunSourceBytes  = 64 << 10
	maxRunStdinBytes   = 64 << 10
	// goRunTimeout bounds compile plus every sample for one request. It stays
	// below the 25s transport timeout; when it expires mid-run the gateway
	// returns the samples that already finished instead of a 503.
	goRunTimeout = 22 * time.Second
)

type Runs struct {
	v1.UnimplementedRunServiceServer
	client v1.InternalProblemServiceClient
	auth   *authservice.AuthService
	runner *judge.Runner
	limit  *RunLimiter
}

func NewRuns(client v1.InternalProblemServiceClient, auth *authservice.AuthService, runner *judge.Runner, limit *RunLimiter) *Runs {
	return &Runs{client: client, auth: auth, runner: runner, limit: limit}
}

func (g *Runs) RunSample(ctx context.Context, req *v1.RunSampleRequest) (*v1.RunSampleResult, error) {
	userID, err := g.auth.Subject(ctx)
	if err != nil {
		return nil, err
	}
	source, language, mode, stdin, err := validateRunRequest(req)
	if err != nil {
		return nil, err
	}
	allowed, err := g.limit.allow(ctx, userID)
	if err != nil {
		log.Warn("check trial run rate limit", "err", err)
		return nil, kerrors.ServiceUnavailable(v1.ErrorReason_RUN_LIMIT_UNAVAILABLE.String(), "trial run rate limit unavailable")
	}
	if !allowed {
		return nil, kerrors.New(429, v1.ErrorReason_RUN_RATE_LIMITED.String(), "运行次数过多，请稍后再试")
	}
	if req.GetSlug() == "" && req.GetSampleNumber() == 0 {
		if mode == "function" {
			return nil, kerrors.BadRequest(v1.ErrorReason_RUN_UNSUPPORTED_RUN_MODE.String(), "free run does not support function mode")
		}
		if language == "go" {
			return g.runGoOnceWithDriver(ctx, source, "", stdin, freeRunCPUTime, freeRunMemoryBytes)
		}
		result, err := g.runner.Execute(ctx, source, stdin, freeRunCPUTime, freeRunMemoryBytes)
		return runResponse(result, "", err)
	}
	cfg, err := g.client.GetProblemRunConfig(ctx, &v1.GetProblemRunConfigRequest{Slug: req.GetSlug()})
	if err != nil {
		return nil, err
	}
	if !slices.Contains(cfg.GetModes(), mode) {
		return nil, kerrors.BadRequest(v1.ErrorReason_RUN_UNSUPPORTED_RUN_MODE.String(), "this problem does not support the requested run mode")
	}
	effectiveLang := language
	if effectiveLang == "" {
		effectiveLang = "python"
	}
	var driver string
	if mode == "function" {
		driver = cfg.GetDrivers()[effectiveLang]
		if strings.TrimSpace(driver) == "" {
			return nil, kerrors.BadRequest(v1.ErrorReason_RUN_UNSUPPORTED_RUN_MODE.String(), "problem driver is missing for this language")
		}
	}
	number := int(req.GetSampleNumber())
	cpu := min(time.Duration(cfg.GetTimeLimitMs())*time.Millisecond, 2*time.Second)
	memory := min(int64(cfg.GetMemoryLimitKb())*1024, 256<<20)
	if req.GetCustomInput() {
		if language == "go" {
			return g.runGoOnceWithDriver(ctx, source, driver, stdin, cpu, memory)
		}
		result, err := g.runner.ExecuteWithDriver(ctx, source, driver, stdin, cpu, memory)
		return runResponse(result, "", err)
	}
	if language == "go" {
		return g.runGo(ctx, source, driver, cfg.GetSamples(), number, cpu, memory)
	}
	if number < 1 || number > len(cfg.GetSamples()) {
		return nil, kerrors.BadRequest(v1.ErrorReason_RUN_INVALID_SAMPLE.String(), "sample number is out of range")
	}
	sample := cfg.GetSamples()[number-1]
	result, err := g.runner.RunWithDriver(ctx, source, driver, sample.GetInput(), sample.GetExpectedOutput(), cpu, memory)
	return runResponse(result, sample.GetExpectedOutput(), err)
}

func validateRunRequest(req *v1.RunSampleRequest) (source, language, mode, stdin string, err error) {
	source = req.GetSource()
	if len(source) > maxRunSourceBytes || strings.TrimSpace(source) == "" {
		return "", "", "", "", kerrors.BadRequest(v1.ErrorReason_RUN_INVALID_SOURCE.String(), "code must contain between 1 and 65536 bytes")
	}
	language = req.GetLanguage()
	if language != "" && language != "python" && language != "go" {
		return "", "", "", "", kerrors.BadRequest(v1.ErrorReason_RUN_UNSUPPORTED_LANGUAGE.String(), "supported languages are python and go")
	}
	mode = req.GetMode()
	if mode == "" {
		mode = "stdin_stdout"
	}
	if mode != "stdin_stdout" && mode != "function" {
		return "", "", "", "", kerrors.BadRequest(v1.ErrorReason_RUN_UNSUPPORTED_RUN_MODE.String(), "mode must be stdin_stdout or function")
	}
	stdin = req.GetStdin()
	if len(stdin) > maxRunStdinBytes || strings.ContainsRune(stdin, 0) {
		return "", "", "", "", kerrors.BadRequest(v1.ErrorReason_RUN_INVALID_SAMPLE.String(), "stdin must not exceed 65536 bytes or contain NUL")
	}
	if req.GetCustomInput() {
		if req.GetSlug() == "" || req.GetSampleNumber() != 0 {
			return "", "", "", "", kerrors.BadRequest(v1.ErrorReason_RUN_INVALID_SAMPLE.String(), "custom input requires slug and sample_number=0")
		}
		return source, language, mode, stdin, nil
	}
	if stdin != "" && (req.GetSlug() != "" || req.GetSampleNumber() != 0) {
		return "", "", "", "", kerrors.BadRequest(v1.ErrorReason_RUN_INVALID_SAMPLE.String(), "stdin is only supported for free runs")
	}
	return source, language, mode, stdin, nil
}

// runGoOnceWithDriver compiles source (optionally with a problem driver) and executes it once with stdin.
func (g *Runs) runGoOnceWithDriver(ctx context.Context, source, driver, stdin string, cpu time.Duration, memory int64) (*v1.RunSampleResult, error) {
	ctx, cancel := context.WithTimeout(ctx, goRunTimeout)
	defer cancel()
	build, elapsed, err := g.runner.RunGoOnceWithDriver(ctx, source, driver, stdin, cpu, memory)
	response, err := runResponse(build, "", err)
	if err != nil {
		return nil, err
	}
	response.CompileMs = int32(elapsed.Milliseconds())
	return response, nil
}

func (g *Runs) runGo(ctx context.Context, source, driver string, available []*v1.Sample, number int, cpu time.Duration, memory int64) (*v1.RunSampleResult, error) {
	if len(available) == 0 || number < 0 || number > len(available) {
		return nil, kerrors.BadRequest(v1.ErrorReason_RUN_INVALID_SAMPLE.String(), "sample number is out of range")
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
	ctx, cancel := context.WithTimeout(ctx, goRunTimeout)
	defer cancel()
	build, results, elapsed, err := g.runner.RunGoWithDriver(ctx, source, driver, samples, cpu, memory)
	if err != nil {
		// The shared budget expired between samples: report what ran instead of
		// turning completed work into a 503.
		if build.Verdict == "OK" && len(results) > 0 && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return partialGoResponse(results, samples, first, elapsed), nil
		}
		return runResponse(build, "", err)
	}
	response, err := runResponse(build, "", nil)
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

// partialGoResponse keeps the results of the samples that finished before the
// run budget expired. The sample that was still running is reported as TLE and
// the call succeeds, so the client can show progress instead of an outage.
func partialGoResponse(results []judge.Result, samples []judge.Sample, first int, elapsed time.Duration) *v1.RunSampleResult {
	response := &v1.RunSampleResult{
		Verdict:   "TLE",
		Stderr:    "运行全部样例超时，仅返回已完成的样例",
		CompileMs: int32(elapsed.Milliseconds()),
	}
	for i, result := range results {
		response.Cases = append(response.Cases, &v1.RunCaseResult{
			SampleNumber: int32(first + i), Verdict: result.Verdict, Stdout: result.Stdout,
			Stderr: result.Stderr, ExpectedOutput: samples[i].Expected,
		})
		if response.Verdict == "TLE" && result.Verdict != "AC" {
			response.Verdict = result.Verdict
		}
	}
	if len(results) < len(samples) {
		response.Cases = append(response.Cases, &v1.RunCaseResult{
			SampleNumber: int32(first + len(results)),
			Verdict:      "TLE",
			Stderr:       "time limit exceeded",
		})
	}
	return response
}

func runResponse(result judge.Result, expected string, err error) (*v1.RunSampleResult, error) {
	if errors.Is(err, judge.ErrBusy) {
		return nil, kerrors.New(429, v1.ErrorReason_RUN_BUSY.String(), "trial runner is busy")
	}
	if errors.Is(err, judge.ErrExecutorFile) {
		log.Warn("prepare trial run files", "err", err)
		return nil, kerrors.InternalServer(v1.ErrorReason_RUN_FILE_ERROR.String(), "判题器准备运行文件失败")
	}
	if err != nil {
		log.Warn("sample run failed", "err", err)
		return nil, kerrors.ServiceUnavailable(v1.ErrorReason_RUN_UNAVAILABLE.String(), "trial runner unavailable")
	}
	return &v1.RunSampleResult{
		Verdict: result.Verdict, Stdout: result.Stdout, Stderr: result.Stderr,
		ExpectedOutput: expected,
	}, nil
}
