package judgeworker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/judge"
	"github.com/hualinli/leetgo/internal/submission/queue"
	"golang.org/x/sync/singleflight"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const defaultRPCTimeout = 10 * time.Second

// Executor 抽象沙箱判题执行能力，便于测试替身注入。
type Executor interface {
	Judge(context.Context, judge.Request) (judge.Report, error)
}

// Outcome 表示单条队列消息的确认动作。
type Outcome int

const (
	OutcomeAck Outcome = iota
	OutcomeRetry
	OutcomeReject
)

// Processor 编排单条判题消息的拉取、缓存、沙箱执行与幂等回写。
type Processor struct {
	inFlight   singleflight.Group
	client     v1.InternalSubmissionServiceClient
	executor   Executor
	cache      *CaseCache
	rpcTimeout time.Duration
}

func NewProcessor(client v1.InternalSubmissionServiceClient, executor Executor, cache *CaseCache) *Processor {
	if cache == nil {
		cache = NewCaseCache(DefaultCacheBytes)
	}
	return &Processor{
		client:     client,
		executor:   executor,
		cache:      cache,
		rpcTimeout: defaultRPCTimeout,
	}
}

func (p *Processor) ProcessMessage(ctx context.Context, body []byte) Outcome {
	receivedAt := time.Now().UTC()

	var msg queue.JobMessage
	if err := json.Unmarshal(body, &msg); err != nil || msg.JobID == "" {
		slog.Warn("reject malformed judge message", "err", err)
		return OutcomeReject
	}

	// 同一进程的重复投递共享上报结果，失败后仍可重新消费。
	result, _, _ := p.inFlight.Do(msg.JobID, func() (any, error) {
		return p.processJob(ctx, msg, receivedAt), nil
	})
	return result.(Outcome)
}

func (p *Processor) processJob(ctx context.Context, msg queue.JobMessage, receivedAt time.Time) Outcome {
	taskCtx, cancel := p.rpcContext(ctx)
	task, err := p.client.GetJudgeTask(taskCtx, &v1.GetJudgeTaskRequest{JobId: msg.JobID})
	cancel()
	if err != nil {
		if isClientRejectError(err) {
			slog.Warn("reject invalid or missing judge job", "job_id", msg.JobID, "err", err)
			return OutcomeReject
		}
		slog.Warn("fetch judge task failed; retrying", "job_id", msg.JobID, "err", err)
		return OutcomeRetry
	}

	if task.GetState() != "queued" {
		slog.Info("skip already finished judge job", "job_id", msg.JobID, "state", task.GetState())
		return OutcomeAck
	}

	timing := reportTiming{
		submissionID: task.GetSubmissionId(),
		language:     task.GetLanguage(),
		receivedAt:   receivedAt,
	}
	if !isExecutableTask(task) {
		slog.Warn("judge task has unsupported mode or limits", "job_id", msg.JobID, "mode", task.GetMode(), "language", task.GetLanguage())
		return p.reportSystemError(ctx, msg.JobID, timing)
	}

	cases, cacheHit, outcome, ok := p.loadTestCases(ctx, msg.JobID, task.GetProblemVersionId(), timing)
	if !ok {
		return outcome
	}
	timing.cacheHit = cacheHit

	report, err := p.executor.Judge(ctx, judge.Request{
		Language:    task.GetLanguage(),
		Source:      task.GetSource(),
		Driver:      task.GetDriver(),
		Cases:       cases,
		CPULimit:    time.Duration(task.GetTimeLimitMs()) * time.Millisecond,
		MemoryLimit: int64(task.GetMemoryLimitKb()) * 1024,
	})
	if err != nil {
		if errors.Is(err, judge.ErrUnsupportedLanguage) || errors.Is(err, judge.ErrNoTestCases) || errors.Is(err, judge.ErrInvalidLimits) {
			slog.Warn("judge task rejected by executor validation", "job_id", msg.JobID, "err", err)
			return p.reportSystemError(ctx, msg.JobID, timing)
		}
		slog.Warn("sandbox execution failed; retrying", "job_id", msg.JobID, "err", err)
		return OutcomeRetry
	}
	timing.compileMS = report.CompileDuration.Milliseconds()
	timing.execMS = report.ExecDuration.Milliseconds()

	passed, total := report.PassedCases, report.TotalCases
	req := &v1.ReportJudgeResultRequest{
		JobId:         msg.JobID,
		State:         "judged",
		Verdict:       report.Verdict,
		PassedCases:   &passed,
		TotalCases:    &total,
		CompileOutput: report.CompileOutput,
	}
	// 仅在实际执行过至少一条用例时上报运行耗时与峰值内存，编译阶段失败保持为空。
	if report.Verdict == "AC" || report.FailedCase != nil {
		timeMS, memKB := report.TimeMS, report.MemoryKB
		req.TimeMs = &timeMS
		req.MemoryKb = &memKB
	}
	if report.FailedCase != nil {
		req.FailedCase = &v1.FailedCase{
			Kind:      report.FailedCase.Kind,
			Ordinal:   report.FailedCase.Ordinal,
			Input:     report.FailedCase.Input,
			Expected:  report.FailedCase.Expected,
			Actual:    report.FailedCase.Actual,
			Stderr:    report.FailedCase.Stderr,
			Truncated: report.FailedCase.Truncated,
		}
	}
	return p.reportResult(ctx, req, timing)
}

func (p *Processor) loadTestCases(ctx context.Context, jobID, versionID string, timing reportTiming) ([]judge.TestCase, bool, Outcome, bool) {
	if cached, ok := p.cache.Get(versionID); ok {
		return cached, true, OutcomeAck, true
	}

	rpcCtx, cancel := p.rpcContext(ctx)
	resp, err := p.client.ListProblemVersionTestCases(rpcCtx, &v1.ListProblemVersionTestCasesRequest{ProblemVersionId: versionID})
	cancel()
	if err != nil {
		if isClientRejectError(err) {
			slog.Warn("problem version test cases missing or invalid", "job_id", jobID, "version_id", versionID, "err", err)
			return nil, false, p.reportSystemError(ctx, jobID, timing), false
		}
		slog.Warn("fetch problem version test cases failed; retrying", "job_id", jobID, "version_id", versionID, "err", err)
		return nil, false, OutcomeRetry, false
	}

	raw := resp.GetTestCases()
	if len(raw) == 0 {
		slog.Warn("problem version has no test cases", "job_id", jobID, "version_id", versionID)
		return nil, false, p.reportSystemError(ctx, jobID, timing), false
	}

	cases := make([]judge.TestCase, 0, len(raw))
	for _, tc := range raw {
		cases = append(cases, judge.TestCase{
			Kind:     tc.GetKind(),
			Ordinal:  tc.GetOrdinal(),
			Input:    tc.GetInput(),
			Expected: tc.GetExpected(),
		})
	}
	p.cache.Put(versionID, cases)
	return cases, false, OutcomeAck, true
}

// ProcessDeadLetter 消费死信判题任务，将仍处于 queued 的提交原子收口为 failed/SE。
func (p *Processor) ProcessDeadLetter(ctx context.Context, body []byte) Outcome {
	var msg queue.JobMessage
	if err := json.Unmarshal(body, &msg); err != nil || msg.JobID == "" {
		slog.Error("drop malformed dead-letter judge message", "body_len", len(body), "err", err)
		return OutcomeReject
	}

	rpcCtx, cancel := p.rpcContext(ctx)
	resp, err := p.client.ReportJudgeResult(rpcCtx, &v1.ReportJudgeResultRequest{
		JobId:   msg.JobID,
		State:   "failed",
		Verdict: "SE",
	})
	cancel()
	if err != nil {
		if isClientRejectError(err) {
			slog.Error("drop dead-letter judge job rejected by core", "job_id", msg.JobID, "err", err)
			return OutcomeReject
		}
		slog.Warn("report dead-letter judge job failed; retrying", "job_id", msg.JobID, "err", err)
		return OutcomeRetry
	}
	if resp.GetApplied() {
		slog.Warn("dead-letter judge job marked failed/SE", "job_id", msg.JobID)
	} else {
		slog.Info("dead-letter judge job already terminal", "job_id", msg.JobID)
	}
	return OutcomeAck
}

type reportTiming struct {
	submissionID string
	language     string
	cacheHit     bool
	receivedAt   time.Time
	compileMS    int64
	execMS       int64
}

func (p *Processor) reportSystemError(ctx context.Context, jobID string, timing reportTiming) Outcome {
	return p.reportResult(ctx, &v1.ReportJudgeResultRequest{
		JobId:   jobID,
		State:   "failed",
		Verdict: "SE",
	}, timing)
}

func (p *Processor) reportResult(ctx context.Context, req *v1.ReportJudgeResultRequest, timing reportTiming) Outcome {
	rpcCtx, cancel := p.rpcContext(ctx)
	reportStarted := time.Now()
	resp, err := p.client.ReportJudgeResult(rpcCtx, req)
	cancel()
	if err != nil {
		if isClientRejectError(err) {
			slog.Error("core rejected judge result", "job_id", req.GetJobId(), "submission_id", timing.submissionID, "state", req.GetState(), "verdict", req.GetVerdict(), "err", err)
			return OutcomeReject
		}
		slog.Warn("report judge result failed; retrying", "job_id", req.GetJobId(), "submission_id", timing.submissionID, "err", err)
		return OutcomeRetry
	}
	reportedAt := time.Now().UTC()
	reportMS := max(time.Since(reportStarted).Milliseconds(), 0)
	totalMS := max(reportedAt.Sub(timing.receivedAt).Milliseconds(), 0)
	slog.Info("judge result reported",
		"job_id", req.GetJobId(),
		"submission_id", timing.submissionID,
		"language", timing.language,
		"state", req.GetState(),
		"verdict", req.GetVerdict(),
		"applied", resp.GetApplied(),
		"cache_hit", timing.cacheHit,
		"received_at", timing.receivedAt.Format(time.RFC3339Nano),
		"reported_at", reportedAt.Format(time.RFC3339Nano),
		"compile_ms", timing.compileMS,
		"exec_ms", timing.execMS,
		"report_ms", reportMS,
		"total_ms", totalMS,
	)
	return OutcomeAck
}

func (p *Processor) rpcContext(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := p.rpcTimeout
	if timeout <= 0 {
		timeout = defaultRPCTimeout
	}
	return context.WithTimeout(ctx, timeout)
}

func isExecutableTask(task *v1.GetJudgeTaskResponse) bool {
	switch task.GetMode() {
	case "stdin_stdout":
	case "function":
		if strings.TrimSpace(task.GetDriver()) == "" {
			return false
		}
	default:
		return false
	}
	if lang := task.GetLanguage(); lang != "go" && lang != "python" {
		return false
	}
	return task.GetTimeLimitMs() > 0 && task.GetMemoryLimitKb() > 0
}

func isClientRejectError(err error) bool {
	if err == nil {
		return false
	}
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.InvalidArgument, codes.NotFound:
			return true
		}
	}
	ke := kerrors.FromError(err)
	return ke.Code == http.StatusBadRequest || ke.Code == http.StatusNotFound
}
