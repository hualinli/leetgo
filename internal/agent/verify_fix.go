package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
)

const maxPatchedSourceBytes = 64 << 10

// TestCaseLoader 抽象按题目版本拉取全量测试用例的能力（由 core InternalSubmissionService 提供）。
type TestCaseLoader interface {
	ListProblemVersionTestCases(ctx context.Context, in *submissionv1.ListProblemVersionTestCasesRequest, opts ...grpc.CallOption) (*submissionv1.ListProblemVersionTestCasesResponse, error)
}

// FullJudgeExecutor 抽象全量判题执行器（由 *judge.Runner 提供）。
type FullJudgeExecutor interface {
	Judge(ctx context.Context, req judge.Request) (judge.Report, error)
}

type verifyFixArgs struct {
	PatchedSource string `json:"patched_source" jsonschema_description:"A minimal patched version of the user's own solution in the same language and mode, used only for backend verification against the problem's full test suite. Never shown verbatim to the user."`
}

type verifyFixToolResult struct {
	Ordinal         int32  `json:"ordinal"`
	Accepted        bool   `json:"accepted"`
	BudgetExhausted bool   `json:"budget_exhausted,omitempty"`
	Verdict         string `json:"verdict,omitempty"`
	PassedCases     int32  `json:"passed_cases"`
	TotalCases      int32  `json:"total_cases"`
	CompileOutput   string `json:"compile_output,omitempty"`
	FailedSummary   string `json:"failed_summary,omitempty"`
	Message         string `json:"message,omitempty"`
}

// verifyFixSession 在后台使用全量测试用例验证 LLM 的最小修复代码是否 AC，
// 以消除「猜测可能原因」的不确定性；修复源码本身永不暴露给前端。
type verifyFixSession struct {
	dc        *agentv1.GetDiagnosisContextResponse
	cases     TestCaseLoader
	executor  FullJudgeExecutor
	maxCalls  int
	cpuLimit  time.Duration
	memLimit  int64
	onTrial   func(*agentv1.VerifyFixTrial)

	mu              sync.Mutex
	calls           int
	budgetExhausted bool
	verified        bool
	loadedCases     []judge.TestCase
}

func newVerifyFixSession(
	dc *agentv1.GetDiagnosisContextResponse,
	cases TestCaseLoader,
	executor FullJudgeExecutor,
	maxCalls int,
	onTrial func(*agentv1.VerifyFixTrial),
) *verifyFixSession {
	if maxCalls <= 0 {
		maxCalls = 2
	}
	cpu := time.Duration(dc.GetTimeLimitMs()) * time.Millisecond
	if cpu <= 0 || cpu > 3*time.Second {
		cpu = 2 * time.Second
	}
	mem := int64(dc.GetMemoryLimitKb()) * 1024
	if mem <= 0 || mem > 256<<20 {
		mem = 64 << 20
	}
	return &verifyFixSession{
		dc:       dc,
		cases:    cases,
		executor: executor,
		maxCalls: maxCalls,
		cpuLimit: cpu,
		memLimit: mem,
		onTrial:  onTrial,
	}
}

func (s *verifyFixSession) available() bool {
	return s != nil && s.cases != nil && s.executor != nil
}

func (s *verifyFixSession) stats() (calls int, verified bool, budgetExhausted bool) {
	if s == nil {
		return 0, false, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls, s.verified, s.budgetExhausted
}

func (s *verifyFixSession) VerifyJSON(ctx context.Context, args verifyFixArgs) (string, error) {
	res, err := s.Verify(ctx, args.PatchedSource)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (s *verifyFixSession) Verify(ctx context.Context, patchedSource string) (verifyFixToolResult, error) {
	if err := ctx.Err(); err != nil {
		return verifyFixToolResult{}, err
	}
	if !s.available() {
		return verifyFixToolResult{
			Message: "verify_fix is not enabled in this environment; rely on compare_case.",
		}, nil
	}

	s.mu.Lock()
	if s.calls >= s.maxCalls {
		s.budgetExhausted = true
		ordinal := int32(s.calls)
		s.mu.Unlock()
		return verifyFixToolResult{
			Ordinal:         ordinal,
			BudgetExhausted: true,
			Message:         "verify_fix budget exhausted; do not call verify_fix again and produce your final JSON now.",
		}, nil
	}
	s.calls++
	ordinal := int32(s.calls)
	s.mu.Unlock()

	if strings.TrimSpace(patchedSource) == "" || len(patchedSource) > maxPatchedSourceBytes || strings.ContainsRune(patchedSource, '\x00') {
		return verifyFixToolResult{
			Ordinal: ordinal,
			Verdict: "INVALID",
			Message: "patched_source must be non-empty valid source code (<= 64 KiB, no NUL bytes).",
		}, nil
	}

	testCases, err := s.loadTestCases(ctx)
	if err != nil {
		return verifyFixToolResult{}, fmt.Errorf("load problem version test cases: %w", err)
	}
	if len(testCases) == 0 {
		return verifyFixToolResult{
			Ordinal: ordinal,
			Verdict: "NO_CASES",
			Message: "no test cases available for this problem version.",
		}, nil
	}

	driver := ""
	if s.dc.GetMode() == "function" {
		driver = s.dc.GetDriver()
	}
	report, err := s.executor.Judge(ctx, judge.Request{
		Language:    s.dc.GetLanguage(),
		Source:      patchedSource,
		Driver:      driver,
		Cases:       testCases,
		CPULimit:    s.cpuLimit,
		MemoryLimit: s.memLimit,
	})
	if err != nil {
		return verifyFixToolResult{}, fmt.Errorf("judge patched source: %w", err)
	}

	accepted := report.Verdict == "AC"
	if accepted {
		s.mu.Lock()
		s.verified = true
		s.mu.Unlock()
	}

	compileOut := truncatePreview(report.CompileOutput, 1024)
	failedSummary := formatVerifyFailedSummary(report.FailedCase)

	trial := &agentv1.VerifyFixTrial{
		Ordinal:       ordinal,
		Accepted:      accepted,
		Verdict:       report.Verdict,
		PassedCases:   report.PassedCases,
		TotalCases:    report.TotalCases,
		CompileOutput: compileOut,
		FailedSummary: failedSummary,
	}
	if s.onTrial != nil {
		s.onTrial(trial)
	}

	msg := fmt.Sprintf("patched code got %s (%d/%d passed); inspect the failure and refine your understanding of the bug.", report.Verdict, report.PassedCases, report.TotalCases)
	if accepted {
		msg = fmt.Sprintf("AC on all %d test cases! Your diagnosis is now verified against the full test suite. Do NOT paste the patched code to the user; teach them using your minimal diff.", report.TotalCases)
	}
	return verifyFixToolResult{
		Ordinal:       ordinal,
		Accepted:      accepted,
		Verdict:       report.Verdict,
		PassedCases:   report.PassedCases,
		TotalCases:    report.TotalCases,
		CompileOutput: compileOut,
		FailedSummary: failedSummary,
		Message:       msg,
	}, nil
}

func (s *verifyFixSession) loadTestCases(ctx context.Context) ([]judge.TestCase, error) {
	s.mu.Lock()
	if len(s.loadedCases) > 0 {
		out := s.loadedCases
		s.mu.Unlock()
		return out, nil
	}
	s.mu.Unlock()

	resp, err := s.cases.ListProblemVersionTestCases(ctx, &submissionv1.ListProblemVersionTestCasesRequest{
		ProblemVersionId: s.dc.GetProblemVersionId(),
	})
	if err != nil {
		return nil, err
	}
	cases := make([]judge.TestCase, 0, len(resp.GetTestCases()))
	for _, tc := range resp.GetTestCases() {
		cases = append(cases, judge.TestCase{
			Kind:     tc.GetKind(),
			Ordinal:  tc.GetOrdinal(),
			Input:    tc.GetInput(),
			Expected: tc.GetExpected(),
		})
	}

	s.mu.Lock()
	s.loadedCases = cases
	s.mu.Unlock()
	return cases, nil
}

func formatVerifyFailedSummary(fc *judge.FailedCase) string {
	if fc == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s #%d", fc.Kind, fc.Ordinal)
	if fc.Expected != "" || fc.Actual != "" {
		fmt.Fprintf(&b, " | expected=%q actual=%q", truncatePreview(strings.TrimSpace(fc.Expected), 200), truncatePreview(strings.TrimSpace(fc.Actual), 200))
	}
	if fc.Stderr != "" {
		fmt.Fprintf(&b, " | stderr=%q", truncatePreview(strings.TrimSpace(fc.Stderr), 200))
	}
	return b.String()
}
