package judgeworker_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/judge"
	"github.com/hualinli/leetgo/internal/judge/judgepb"
	"github.com/hualinli/leetgo/internal/judgeworker"
	"github.com/hualinli/leetgo/internal/server"
	"github.com/hualinli/leetgo/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const testJobID = "AAAAAAAAAAAAAAAAAAAAAAAAAA"

type stubSubmissionClient struct {
	v1.InternalSubmissionServiceClient
	getTask     func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error)
	listCases   func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error)
	reportRes   func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error)
	taskCalls   int
	casesCalls  int
	reportCalls int
	lastReport  *v1.ReportJudgeResultRequest
}

func (c *stubSubmissionClient) GetJudgeTask(ctx context.Context, req *v1.GetJudgeTaskRequest, _ ...grpc.CallOption) (*v1.GetJudgeTaskResponse, error) {
	c.taskCalls++
	return c.getTask(ctx, req)
}

func (c *stubSubmissionClient) ListProblemVersionTestCases(ctx context.Context, req *v1.ListProblemVersionTestCasesRequest, _ ...grpc.CallOption) (*v1.ListProblemVersionTestCasesResponse, error) {
	c.casesCalls++
	return c.listCases(ctx, req)
}

func (c *stubSubmissionClient) ReportJudgeResult(ctx context.Context, req *v1.ReportJudgeResultRequest, _ ...grpc.CallOption) (*v1.ReportJudgeResultResponse, error) {
	c.reportCalls++
	c.lastReport = req
	return c.reportRes(ctx, req)
}

type stubExecutor struct {
	calls int
	last  judge.Request
	fn    func(context.Context, judge.Request) (judge.Report, error)
}

func (e *stubExecutor) Judge(ctx context.Context, req judge.Request) (judge.Report, error) {
	e.calls++
	e.last = req
	return e.fn(ctx, req)
}

func defaultQueuedTask(versionID string) *v1.GetJudgeTaskResponse {
	return &v1.GetJudgeTaskResponse{
		JobId:            testJobID,
		SubmissionId:     "BBBBBBBBBBBBBBBBBBBBBBBBBB",
		ProblemVersionId: versionID,
		Language:         "python",
		Source:           "print(1)\n",
		State:            "queued",
		Mode:             "stdin_stdout",
		TimeLimitMs:      2000,
		MemoryLimitKb:    65536,
	}
}

func mustJobBody(t *testing.T, id string) []byte {
	t.Helper()
	b, err := json.Marshal(struct {
		JobID string `json:"job_id"`
	}{JobID: id})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestProcessorRejectsMalformedAndMissingJobs(t *testing.T) {
	exec := &stubExecutor{}
	client := &stubSubmissionClient{}
	proc := judgeworker.NewProcessor(client, exec, nil)

	if got := proc.ProcessMessage(t.Context(), []byte("not-json")); got != judgeworker.OutcomeReject {
		t.Fatalf("malformed JSON = %v, want Reject", got)
	}
	if got := proc.ProcessMessage(t.Context(), []byte(`{"job_id":""}`)); got != judgeworker.OutcomeReject {
		t.Fatalf("empty job_id = %v, want Reject", got)
	}
	if client.taskCalls != 0 || exec.calls != 0 {
		t.Fatalf("unexpected calls before GetJudgeTask: task=%d exec=%d", client.taskCalls, exec.calls)
	}

	for _, err := range []error{
		status.Error(codes.NotFound, "missing"),
		kerrors.BadRequest("INVALID_ID", "bad id"),
	} {
		client.getTask = func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
			return nil, err
		}
		if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeReject {
			t.Fatalf("client reject err %v -> %v, want Reject", err, got)
		}
	}

	client.getTask = func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
		return nil, status.Error(codes.Unavailable, "core restarting")
	}
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeRetry {
		t.Fatalf("transient GetJudgeTask err -> %v, want Retry", got)
	}
}

func TestProcessorFunctionModeTask(t *testing.T) {
	const wantDriver = "def run(m, s): return '1'"
	exec := &stubExecutor{
		fn: func(_ context.Context, req judge.Request) (judge.Report, error) {
			if req.Driver != wantDriver {
				t.Errorf("driver = %q, want %q", req.Driver, wantDriver)
			}
			return judge.Report{Verdict: "AC", PassedCases: 1, TotalCases: 1}, nil
		},
	}
	client := &stubSubmissionClient{
		getTask: func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
			task := defaultQueuedTask("01K00000000000000000000129")
			task.Mode = "function"
			task.Driver = wantDriver
			return task, nil
		},
		listCases: func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
			return &v1.ListProblemVersionTestCasesResponse{
				TestCases: []*v1.JudgeTestCase{{Kind: "sample", Ordinal: 1, Input: "[2,7]\n9", Expected: "[0,1]"}},
			}, nil
		},
		reportRes: func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
			return &v1.ReportJudgeResultResponse{Applied: true}, nil
		},
	}
	proc := judgeworker.NewProcessor(client, exec, nil)
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("function mode task -> %v, want Ack", got)
	}
	if exec.calls != 1 || exec.last.Driver != wantDriver || client.lastReport.GetVerdict() != "AC" {
		t.Fatalf("exec calls=%d driver=%q verdict=%q", exec.calls, exec.last.Driver, client.lastReport.GetVerdict())
	}
}

func TestProcessorSkipsTerminalJobAndSystemErrorsInvalidTasks(t *testing.T) {
	exec := &stubExecutor{}
	client := &stubSubmissionClient{
		getTask: func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
			task := defaultQueuedTask("01K00000000000000000000101")
			task.State = "judged"
			return task, nil
		},
	}
	proc := judgeworker.NewProcessor(client, exec, nil)
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("terminal task -> %v, want Ack", got)
	}
	if client.casesCalls != 0 || exec.calls != 0 || client.reportCalls != 0 {
		t.Fatalf("terminal task should not proceed: cases=%d exec=%d report=%d", client.casesCalls, exec.calls, client.reportCalls)
	}

	// 不支持的模式 / 无效限制应回写 failed/SE 后 Ack；若 SE 回写暂不可用则 Retry。
	badTasks := []*v1.GetJudgeTaskResponse{
		func() *v1.GetJudgeTaskResponse { t := defaultQueuedTask("v1"); t.Mode = "function"; return t }(),
		func() *v1.GetJudgeTaskResponse { t := defaultQueuedTask("v1"); t.Language = "rust"; return t }(),
		func() *v1.GetJudgeTaskResponse { t := defaultQueuedTask("v1"); t.TimeLimitMs = 0; return t }(),
		func() *v1.GetJudgeTaskResponse { t := defaultQueuedTask("v1"); t.MemoryLimitKb = -1; return t }(),
	}
	for _, task := range badTasks {
		client.getTask = func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) { return task, nil }
		client.reportRes = func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
			return &v1.ReportJudgeResultResponse{Applied: true}, nil
		}
		if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
			t.Fatalf("bad task -> %v, want Ack after reporting SE", got)
		}
		if client.lastReport.GetState() != "failed" || client.lastReport.GetVerdict() != "SE" ||
			client.lastReport.TimeMs != nil || client.lastReport.MemoryKb != nil {
			t.Fatalf("unexpected SE report: %+v", client.lastReport)
		}
	}

	client.reportRes = func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
		return nil, status.Error(codes.Unavailable, "core down")
	}
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeRetry {
		t.Fatalf("failed SE report -> %v, want Retry", got)
	}
}

func TestProcessorTestCaseLoadingCacheAndFailures(t *testing.T) {
	versionID := "01K00000000000000000000101"
	exec := &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			return judge.Report{Verdict: "AC", TimeMS: 12, MemoryKB: 2048, PassedCases: 1, TotalCases: 1}, nil
		},
	}
	client := &stubSubmissionClient{
		getTask: func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
			return defaultQueuedTask(versionID), nil
		},
		listCases: func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
			return &v1.ListProblemVersionTestCasesResponse{
				TestCases: []*v1.JudgeTestCase{{Kind: "sample", Ordinal: 1, Input: "1\n", Expected: "1\n"}},
			}, nil
		},
		reportRes: func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
			return &v1.ReportJudgeResultResponse{Applied: true}, nil
		},
	}
	proc := judgeworker.NewProcessor(client, exec, judgeworker.NewCaseCache(judgeworker.DefaultCacheBytes))

	for range 2 {
		if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
			t.Fatalf("ProcessMessage -> %v, want Ack", got)
		}
	}
	if client.casesCalls != 1 || exec.calls != 2 {
		t.Fatalf("casesCalls=%d (want 1 due to cache), execCalls=%d (want 2)", client.casesCalls, exec.calls)
	}

	// 空用例集不进缓存，直接回写 failed/SE。
	emptyProc := judgeworker.NewProcessor(&stubSubmissionClient{
		getTask: func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
			return defaultQueuedTask(versionID), nil
		},
		listCases: func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
			return &v1.ListProblemVersionTestCasesResponse{}, nil
		},
		reportRes: func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
			return &v1.ReportJudgeResultResponse{Applied: true}, nil
		},
	}, exec, judgeworker.NewCaseCache(judgeworker.DefaultCacheBytes))
	if got := emptyProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("empty test cases -> %v, want Ack after SE", got)
	}

	// ListProblemVersionTestCases 找不到版本 -> failed/SE；瞬断 -> Retry。
	missingClient := &stubSubmissionClient{
		getTask: func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
			return defaultQueuedTask(versionID), nil
		},
		listCases: func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
			return nil, status.Error(codes.NotFound, "missing version")
		},
		reportRes: func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
			return &v1.ReportJudgeResultResponse{Applied: true}, nil
		},
	}
	missingProc := judgeworker.NewProcessor(missingClient, exec, nil)
	if got := missingProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck ||
		missingClient.lastReport.GetState() != "failed" || missingClient.lastReport.GetVerdict() != "SE" {
		t.Fatalf("missing version -> report=%+v", missingClient.lastReport)
	}

	missingClient.listCases = func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
		return nil, status.Error(codes.Unavailable, "core down")
	}
	missingClient.reportCalls = 0
	if got := missingProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeRetry || missingClient.reportCalls != 0 {
		t.Fatalf("transient listCases err -> %v, reports=%d", got, missingClient.reportCalls)
	}
}

func TestProcessorVerdictMappingAndInfraRetries(t *testing.T) {
	newClient := func(applied bool, reportErr error) *stubSubmissionClient {
		return &stubSubmissionClient{
			getTask: func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
				return defaultQueuedTask("v1"), nil
			},
			listCases: func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
				return &v1.ListProblemVersionTestCasesResponse{
					TestCases: []*v1.JudgeTestCase{{Kind: "hidden", Ordinal: 1, Input: "1", Expected: "2"}},
				}, nil
			},
			reportRes: func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
				if reportErr != nil {
					return nil, reportErr
				}
				return &v1.ReportJudgeResultResponse{Applied: applied}, nil
			},
		}
	}

	// 1. CE（未执行用例）：TimeMs 和 MemoryKb 必须保持 nil。
	ceClient := newClient(true, nil)
	ceProc := judgeworker.NewProcessor(ceClient, &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			return judge.Report{Verdict: "CE", TotalCases: 1, CompileOutput: "syntax error"}, nil
		},
	}, nil)
	if got := ceProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("CE -> %v, want Ack", got)
	}
	if ceClient.lastReport.GetVerdict() != "CE" || ceClient.lastReport.TimeMs != nil || ceClient.lastReport.MemoryKb != nil ||
		ceClient.lastReport.GetCompileOutput() != "syntax error" || ceClient.lastReport.GetFailedCase() != nil {
		t.Fatalf("unexpected CE report: %+v", ceClient.lastReport)
	}

	// 2. WA 且 0ms：必须保留 0 值指针和 FailedCase。
	waClient := newClient(true, nil)
	waProc := judgeworker.NewProcessor(waClient, &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			return judge.Report{
				Verdict: "WA", TimeMS: 0, MemoryKB: 1024, PassedCases: 0, TotalCases: 1,
				FailedCase: &judge.FailedCase{
					Kind: "hidden", Ordinal: 1, Input: "1", Expected: "2", Actual: "3", Stderr: "dbg", Truncated: true,
				},
			}, nil
		},
	}, nil)
	if got := waProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("WA -> %v, want Ack", got)
	}
	if waClient.lastReport.TimeMs == nil || waClient.lastReport.GetTimeMs() != 0 ||
		waClient.lastReport.GetMemoryKb() != 1024 || waClient.lastReport.PassedCases == nil ||
		waClient.lastReport.GetPassedCases() != 0 || waClient.lastReport.GetFailedCase().GetActual() != "3" {
		t.Fatalf("unexpected WA report: %+v", waClient.lastReport)
	}

	// 3. 沙箱基础设施错误：禁止回写裁决，必须重试。
	infraClient := newClient(true, nil)
	infraProc := judgeworker.NewProcessor(infraClient, &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			return judge.Report{}, judge.ErrExecutorFile
		},
	}, nil)
	if got := infraProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeRetry || infraClient.reportCalls != 0 {
		t.Fatalf("infra err -> %v, reports=%d", got, infraClient.reportCalls)
	}

	// 4. ReportJudgeResult 返回 applied=false（幂等重复投递）仍应 Ack。
	dupClient := newClient(false, nil)
	dupProc := judgeworker.NewProcessor(dupClient, &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			return judge.Report{Verdict: "AC", PassedCases: 1, TotalCases: 1}, nil
		},
	}, nil)
	if got := dupProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("idempotent applied=false -> %v, want Ack", got)
	}

	// 5. ReportJudgeResult 瞬断重试 vs 客户端拒绝 Reject。
	retryClient := newClient(true, status.Error(codes.Unavailable, "db busy"))
	retryProc := judgeworker.NewProcessor(retryClient, &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			return judge.Report{Verdict: "AC", PassedCases: 1, TotalCases: 1}, nil
		},
	}, nil)
	if got := retryProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeRetry {
		t.Fatalf("report Unavailable -> %v, want Retry", got)
	}

	rejectClient := newClient(true, status.Error(codes.InvalidArgument, "bad report"))
	rejectProc := judgeworker.NewProcessor(rejectClient, &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			return judge.Report{Verdict: "AC", PassedCases: 1, TotalCases: 1}, nil
		},
	}, nil)
	if got := rejectProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeReject {
		t.Fatalf("report InvalidArgument -> %v, want Reject", got)
	}
}

type fakeJudgeExecutor func(context.Context, string, any, any) error

func (f fakeJudgeExecutor) Invoke(ctx context.Context, method string, req, reply any, _ ...grpc.CallOption) error {
	return f(ctx, method, req, reply)
}

func (fakeJudgeExecutor) NewStream(context.Context, *grpc.StreamDesc, string, ...grpc.CallOption) (grpc.ClientStream, error) {
	return nil, errors.New("unexpected streaming RPC")
}

type inMemCoreRepo struct {
	biz.SubmissionRepo
	task        *biz.JudgeTask
	cases       []biz.JudgeTestCase
	lastReport  *biz.JudgeResult
	reportCalls int
}

func (r *inMemCoreRepo) GetJudgeTask(_ context.Context, jobID string) (*biz.JudgeTask, error) {
	if r.task == nil || r.task.JobID != jobID {
		return nil, biz.ErrSubmissionNotFound
	}
	copyTask := *r.task
	return &copyTask, nil
}

func (r *inMemCoreRepo) ListProblemVersionTestCases(_ context.Context, versionID string) ([]biz.JudgeTestCase, error) {
	if r.task == nil || versionID != r.task.ProblemVersionID {
		return nil, biz.ErrProblemNotFound
	}
	return r.cases, nil
}

func (r *inMemCoreRepo) ReportJudgeResult(_ context.Context, res biz.JudgeResult) (string, error) {
	r.reportCalls++
	if r.task == nil || r.task.JobID != res.JobID {
		return "", biz.ErrSubmissionNotFound
	}
	if r.task.State != "queued" {
		return "", nil
	}
	r.task.State = res.State
	copied := res
	r.lastReport = &copied
	return r.task.SubmissionID, nil
}

func TestProcessorInProcessCoreGRPCRoundTrip(t *testing.T) {
	repo := &inMemCoreRepo{
		task: &biz.JudgeTask{
			JobID:            testJobID,
			SubmissionID:     strings.Repeat("B", 26),
			ProblemVersionID: "01K00000000000000000000101",
			Language:         "go",
			Source:           "package main\nfunc main(){}\n",
			State:            "queued",
			Mode:             "stdin_stdout",
			TimeLimitMS:      1500,
			MemoryLimitKB:    65536,
		},
		cases: []biz.JudgeTestCase{
			{Kind: "sample", Ordinal: 1, Input: "1 2\n", Expected: "3\n"},
			{Kind: "hidden", Ordinal: 1, Input: "10 20\n", Expected: "30\n"},
		},
	}
	coreSrv := server.NewCoreServer(&conf.Server{}, &service.UserService{}, &service.ProblemService{},
		service.NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil)), nil, nil)
	listener := bufconn.Listen(1 << 20)
	go func() { _ = coreSrv.Serve(listener) }()
	t.Cleanup(coreSrv.Server.Stop)

	conn, err := grpc.NewClient("passthrough:///judge-worker-core-test",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	var execCalls int
	runner := judge.NewRunnerWithSlots(fakeJudgeExecutor(func(_ context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if len(cmd.GetCopyOutCached()) > 0 {
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status: judgepb.Result_STATUS_ACCEPTED, FileIds: map[string]string{"main": "bin-e2e"},
			}}
			return nil
		}
		execCalls++
		in := string(cmd.GetFiles()[0].GetMemory().GetContent())
		out := "3\n"
		if in == "10 20\n" {
			out = "30\n"
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Time:   uint64(18 * time.Millisecond),
			Memory: 2048 * 1024,
			Files:  map[string][]byte{"stdout": []byte(out)},
		}}
		return nil
	}), "", "/usr/bin/python3", 2)

	proc := judgeworker.NewProcessor(v1.NewInternalSubmissionServiceClient(conn), runner, judgeworker.NewCaseCache(judgeworker.DefaultCacheBytes))

	// A. Go 完整判题 AC 闭环。
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("first round-trip -> %v, want Ack", got)
	}
	if execCalls != 2 || repo.reportCalls != 1 || repo.lastReport == nil {
		t.Fatalf("execCalls=%d reportCalls=%d lastReport=%v", execCalls, repo.reportCalls, repo.lastReport)
	}
	wantTime, wantMem, wantPassed, wantTotal := int32(18), int32(2048), int32(2), int32(2)
	wantReport := biz.JudgeResult{
		JobID: testJobID, State: "judged", Verdict: "AC",
		TimeMS: &wantTime, MemoryKB: &wantMem, PassedCases: &wantPassed, TotalCases: &wantTotal,
	}
	if !reflect.DeepEqual(*repo.lastReport, wantReport) {
		t.Fatalf("reported DO = %+v, want %+v", *repo.lastReport, wantReport)
	}

	// B. 重复投递已完成任务，直接跳过沙箱执行并 Ack。
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("redelivered terminal job -> %v, want Ack", got)
	}
	if execCalls != 2 || repo.reportCalls != 1 {
		t.Fatalf("redelivery should skip execution: execCalls=%d reportCalls=%d", execCalls, repo.reportCalls)
	}

	// C. 并发/滞后重复投递：GetJudgeTask 时仍为 queued，但写回时已被先完成，返回 applied=false 后仍应 Ack。
	raceRepo := &inMemCoreRepo{
		task: &biz.JudgeTask{
			JobID: testJobID, SubmissionID: strings.Repeat("B", 26), ProblemVersionID: "01K00000000000000000000101",
			Language: "go", Source: "package main\nfunc main(){}\n", State: "queued",
			Mode: "stdin_stdout", TimeLimitMS: 1500, MemoryLimitKB: 65536,
		},
		cases: repo.cases,
	}
	raceSrv := server.NewCoreServer(&conf.Server{}, &service.UserService{}, &service.ProblemService{},
		service.NewSubmissionService(biz.NewSubmissionUsecase(raceRepo, nil, nil)), nil, nil)
	raceLis := bufconn.Listen(1 << 20)
	go func() { _ = raceSrv.Serve(raceLis) }()
	t.Cleanup(raceSrv.Server.Stop)
	raceConn, err := grpc.NewClient("passthrough:///judge-worker-race-test",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return raceLis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raceConn.Close() })
	raceProc := judgeworker.NewProcessor(v1.NewInternalSubmissionServiceClient(raceConn), &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			raceRepo.task.State = "judged" // 模拟执行期间另一个 Worker 已先落库。
			return judge.Report{Verdict: "WA", PassedCases: 0, TotalCases: 2, FailedCase: &judge.FailedCase{Kind: "sample", Ordinal: 1}}, nil
		},
	}, nil)
	if got := raceProc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck || raceRepo.reportCalls != 1 || raceRepo.lastReport != nil {
		t.Fatalf("late redelivery -> %v, reportCalls=%d lastReport=%v", got, raceRepo.reportCalls, raceRepo.lastReport)
	}

	// D. 不存在的 job_id 经真实 Kratos gRPC 错误还原后判定为 Reject。
	missingJobID := strings.Repeat("C", 26)
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, missingJobID)); got != judgeworker.OutcomeReject {
		t.Fatalf("missing job via core gRPC -> %v, want Reject", got)
	}
}

func TestProcessorDeadLetterHandling(t *testing.T) {
	exec := &stubExecutor{}
	client := &stubSubmissionClient{}
	proc := judgeworker.NewProcessor(client, exec, nil)

	if got := proc.ProcessDeadLetter(t.Context(), []byte("not-json")); got != judgeworker.OutcomeReject {
		t.Fatalf("malformed DLQ JSON -> %v, want Reject", got)
	}
	if got := proc.ProcessDeadLetter(t.Context(), []byte(`{"job_id":""}`)); got != judgeworker.OutcomeReject {
		t.Fatalf("empty DLQ job_id -> %v, want Reject", got)
	}
	if client.reportCalls != 0 || exec.calls != 0 {
		t.Fatalf("unexpected calls for malformed DLQ message: report=%d exec=%d", client.reportCalls, exec.calls)
	}

	client.reportRes = func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
		return &v1.ReportJudgeResultResponse{Applied: true}, nil
	}
	if got := proc.ProcessDeadLetter(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("DLQ applied=true -> %v, want Ack", got)
	}
	if client.lastReport.GetJobId() != testJobID ||
		client.lastReport.GetState() != "failed" ||
		client.lastReport.GetVerdict() != "SE" ||
		client.lastReport.TimeMs != nil ||
		client.lastReport.MemoryKb != nil ||
		client.lastReport.PassedCases != nil ||
		client.lastReport.TotalCases != nil ||
		client.lastReport.GetCompileOutput() != "" ||
		client.lastReport.GetFailedCase() != nil {
		t.Fatalf("unexpected DLQ SE report: %+v", client.lastReport)
	}

	client.reportRes = func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
		return &v1.ReportJudgeResultResponse{Applied: false}, nil
	}
	if got := proc.ProcessDeadLetter(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("DLQ applied=false -> %v, want Ack", got)
	}

	for _, err := range []error{
		status.Error(codes.NotFound, "missing"),
		status.Error(codes.InvalidArgument, "bad id"),
	} {
		client.reportRes = func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
			return nil, err
		}
		if got := proc.ProcessDeadLetter(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeReject {
			t.Fatalf("DLQ client reject err %v -> %v, want Reject", err, got)
		}
	}

	client.reportRes = func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
		return nil, status.Error(codes.Unavailable, "core down")
	}
	if got := proc.ProcessDeadLetter(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeRetry {
		t.Fatalf("DLQ transient err -> %v, want Retry", got)
	}
}

func TestProcessorDeadLetterInProcessCoreGRPC(t *testing.T) {
	repo := &inMemCoreRepo{
		task: &biz.JudgeTask{
			JobID:            testJobID,
			SubmissionID:     strings.Repeat("B", 26),
			ProblemVersionID: "01K00000000000000000000101",
			Language:         "go",
			Source:           "package main\nfunc main(){}\n",
			State:            "queued",
			Mode:             "stdin_stdout",
			TimeLimitMS:      1500,
			MemoryLimitKB:    65536,
		},
	}
	coreSrv := server.NewCoreServer(&conf.Server{}, &service.UserService{}, &service.ProblemService{},
		service.NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil)), nil, nil)
	listener := bufconn.Listen(1 << 20)
	go func() { _ = coreSrv.Serve(listener) }()
	t.Cleanup(coreSrv.Server.Stop)

	conn, err := grpc.NewClient("passthrough:///judge-worker-dlq-test",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	proc := judgeworker.NewProcessor(v1.NewInternalSubmissionServiceClient(conn), &stubExecutor{}, nil)

	// 1. queued 状态的死信任务原子标记为 failed / SE 并返回 Ack。
	if got := proc.ProcessDeadLetter(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("queued DLQ -> %v, want Ack", got)
	}
	if repo.task.State != "failed" || repo.lastReport == nil || repo.lastReport.State != "failed" || repo.lastReport.Verdict != "SE" {
		t.Fatalf("queued DLQ repo state=%q lastReport=%+v", repo.task.State, repo.lastReport)
	}

	// 2. 已终态的任务经死信投递时不覆盖原结果，仍返回 Ack。
	wantTime := int32(10)
	prior := &biz.JudgeResult{JobID: testJobID, State: "judged", Verdict: "AC", TimeMS: &wantTime}
	repo.task.State = "judged"
	repo.lastReport = prior
	if got := proc.ProcessDeadLetter(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("terminal DLQ -> %v, want Ack", got)
	}
	if repo.task.State != "judged" || repo.lastReport != prior {
		t.Fatalf("terminal DLQ overwrote state=%q lastReport=%+v", repo.task.State, repo.lastReport)
	}

	// 3. 不存在的 job_id 经真实 Kratos gRPC 错误返回 Reject。
	if got := proc.ProcessDeadLetter(t.Context(), mustJobBody(t, strings.Repeat("C", 26))); got != judgeworker.OutcomeReject {
		t.Fatalf("missing DLQ job -> %v, want Reject", got)
	}
}

type capturedLog struct {
	msg   string
	attrs map[string]any
}

type captureLogHandler struct {
	mu      sync.Mutex
	records []capturedLog
}

func (h *captureLogHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *captureLogHandler) WithAttrs([]slog.Attr) slog.Handler      { return h }
func (h *captureLogHandler) WithGroup(string) slog.Handler           { return h }
func (h *captureLogHandler) Handle(_ context.Context, r slog.Record) error {
	attrs := make(map[string]any)
	r.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = a.Value.Any()
		return true
	})
	h.mu.Lock()
	h.records = append(h.records, capturedLog{msg: r.Message, attrs: attrs})
	h.mu.Unlock()
	return nil
}

func (h *captureLogHandler) findReported() []capturedLog {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []capturedLog
	for _, rec := range h.records {
		if rec.msg == "judge result reported" {
			out = append(out, rec)
		}
	}
	return out
}

func TestProcessorTimingLogs(t *testing.T) {
	handler := &captureLogHandler{}
	prev := slog.Default()
	slog.SetDefault(slog.New(handler))
	t.Cleanup(func() { slog.SetDefault(prev) })

	const subID = "SUBMISSION0000000000000001"
	const verID = "01K00000000000000000000101"

	client := &stubSubmissionClient{
		getTask: func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
			return &v1.GetJudgeTaskResponse{
				JobId: testJobID, SubmissionId: subID, ProblemVersionId: verID,
				Language: "go", Source: "package main\nfunc main(){}\n", State: "queued",
				Mode: "stdin_stdout", TimeLimitMs: 1500, MemoryLimitKb: 65536,
			}, nil
		},
		listCases: func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
			return &v1.ListProblemVersionTestCasesResponse{
				TestCases: []*v1.JudgeTestCase{{Kind: "sample", Ordinal: 1, Input: "1\n", Expected: "1\n"}},
			}, nil
		},
		reportRes: func(context.Context, *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
			time.Sleep(5 * time.Millisecond)
			return &v1.ReportJudgeResultResponse{Applied: true}, nil
		},
	}
	exec := &stubExecutor{
		fn: func(context.Context, judge.Request) (judge.Report, error) {
			return judge.Report{
				Verdict:         "AC",
				TimeMS:          12,
				MemoryKB:        2048,
				PassedCases:     1,
				TotalCases:      1,
				CompileDuration: 45 * time.Millisecond,
				ExecDuration:    18 * time.Millisecond,
			}, nil
		},
	}

	proc := judgeworker.NewProcessor(client, exec, judgeworker.NewCaseCache(judgeworker.DefaultCacheBytes))

	// 第一次执行：用例未命中缓存。
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("first run -> %v, want Ack", got)
	}
	// 第二次执行：同版本用例命中缓存。
	if got := proc.ProcessMessage(t.Context(), mustJobBody(t, testJobID)); got != judgeworker.OutcomeAck {
		t.Fatalf("second run -> %v, want Ack", got)
	}

	logs := handler.findReported()
	if len(logs) != 2 {
		t.Fatalf("expected 2 reported logs, got %d", len(logs))
	}
	for i, rec := range logs {
		wantCacheHit := i == 1
		if rec.attrs["job_id"] != testJobID ||
			rec.attrs["submission_id"] != subID ||
			rec.attrs["language"] != "go" ||
			rec.attrs["cache_hit"] != wantCacheHit ||
			rec.attrs["compile_ms"] != int64(45) ||
			rec.attrs["exec_ms"] != int64(18) {
			t.Fatalf("log[%d] attrs mismatch: %#v", i, rec.attrs)
		}
		reportMS, ok := rec.attrs["report_ms"].(int64)
		if !ok || reportMS < 4 {
			t.Fatalf("log[%d] report_ms=%v, want >= 4", i, rec.attrs["report_ms"])
		}
		totalMS, ok := rec.attrs["total_ms"].(int64)
		if !ok || totalMS < reportMS {
			t.Fatalf("log[%d] total_ms=%v, want >= report_ms (%d)", i, rec.attrs["total_ms"], reportMS)
		}
		receivedAt, err := time.Parse(time.RFC3339Nano, rec.attrs["received_at"].(string))
		if err != nil {
			t.Fatalf("log[%d] invalid received_at: %v", i, err)
		}
		reportedAt, err := time.Parse(time.RFC3339Nano, rec.attrs["reported_at"].(string))
		if err != nil {
			t.Fatalf("log[%d] invalid reported_at: %v", i, err)
		}
		if reportedAt.Before(receivedAt) {
			t.Fatalf("log[%d] reported_at %v before received_at %v", i, reportedAt, receivedAt)
		}
	}
}

func TestConcurrentDuplicateJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		exec := &stubExecutor{fn: func(context.Context, judge.Request) (judge.Report, error) {
			<-release
			return judge.Report{}, errors.New("sandbox unavailable")
		}}
		client := &stubSubmissionClient{
			getTask: func(context.Context, *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
				return defaultQueuedTask("v1"), nil
			},
			listCases: func(context.Context, *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
				return &v1.ListProblemVersionTestCasesResponse{TestCases: []*v1.JudgeTestCase{{Kind: "sample"}}}, nil
			},
		}
		proc := judgeworker.NewProcessor(client, exec, nil)
		body := mustJobBody(t, testJobID)
		results := make(chan judgeworker.Outcome, 2)
		for range 2 {
			go func() { results <- proc.ProcessMessage(t.Context(), body) }()
			synctest.Wait()
		}
		if exec.calls != 1 {
			t.Errorf("concurrent sandbox calls = %d, want 1", exec.calls)
		}
		if len(results) != 0 {
			t.Error("duplicate returned before execution completed")
		}
		close(release)
		for range 2 {
			if got := <-results; got != judgeworker.OutcomeRetry {
				t.Errorf("got %v, want retry", got)
			}
		}
		if proc.ProcessMessage(t.Context(), body) != judgeworker.OutcomeRetry || exec.calls != 2 {
			t.Error("next delivery must retry execution")
		}
	})
}
