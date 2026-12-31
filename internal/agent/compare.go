package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/protobuf/proto"
)

// Program 抽象单次诊断会话内已准备好的沙箱程序。
type Program interface {
	Run(ctx context.Context, input string, cpu time.Duration, memory int64) (judge.Result, error)
	Close(ctx context.Context)
}

// SandboxRunner 抽象 go-judge 编译接口，便于单元测试替换。
type SandboxRunner interface {
	Compile(ctx context.Context, language, source, driver string) (Program, judge.Result, error)
}

type judgeSandboxAdapter struct {
	runner *judge.Runner
}

// NewJudgeSandboxAdapter 将 *judge.Runner 适配为 SandboxRunner。
func NewJudgeSandboxAdapter(runner *judge.Runner) SandboxRunner {
	return &judgeSandboxAdapter{runner: runner}
}

func (a *judgeSandboxAdapter) Compile(ctx context.Context, language, source, driver string) (Program, judge.Result, error) {
	return a.runner.Compile(ctx, language, source, driver)
}

type compareCaseArgs struct {
	Input string `json:"input" jsonschema_description:"Candidate ACM plain-text stdin input strictly conforming to the problem's input format and constraints."`
}

type compareCaseToolResult struct {
	Ordinal         int32  `json:"ordinal"`
	Valid           bool   `json:"valid"`
	ValidationError string `json:"validation_error,omitempty"`
	BudgetExhausted bool   `json:"budget_exhausted,omitempty"`
	UserVerdict     string `json:"user_verdict,omitempty"`
	RefVerdict      string `json:"ref_verdict,omitempty"`
	Matched         bool   `json:"matched"`
	VerifiedDiff    bool   `json:"verified_diff"`
	Expected        string `json:"expected,omitempty"`
	Actual          string `json:"actual,omitempty"`
	UserStderr      string `json:"user_stderr,omitempty"`
	Truncated       bool   `json:"truncated,omitempty"`
	Message         string `json:"message,omitempty"`
}

// compareSession 维护单次 WA 诊断内复用的用户/标程编译产物、预算计数与已验证反例。
type compareSession struct {
	dc        *agentv1.GetDiagnosisContextResponse
	sandbox   SandboxRunner
	maxCalls  int
	cpuLimit  time.Duration
	memLimit  int64
	onTrial   func(*agentv1.CompareCaseTrial)

	mu              sync.Mutex
	calls           int
	budgetExhausted bool
	compiled        bool
	userProg        Program
	refProg         Program
	bestVerified    *agentv1.VerifiedCounterexample
}

func newCompareSession(
	dc *agentv1.GetDiagnosisContextResponse,
	sandbox SandboxRunner,
	maxCalls int,
	onTrial func(*agentv1.CompareCaseTrial),
) *compareSession {
	if maxCalls <= 0 {
		maxCalls = 6
	}
	cpu, mem := diagnosisLimits(dc)
	return &compareSession{
		dc:       dc,
		sandbox:  sandbox,
		maxCalls: maxCalls,
		cpuLimit: cpu,
		memLimit: mem,
		onTrial:  onTrial,
	}
}

func (s *compareSession) Close(ctx context.Context) {
	s.mu.Lock()
	userProg := s.userProg
	refProg := s.refProg
	s.userProg = nil
	s.refProg = nil
	s.mu.Unlock()

	if userProg != nil {
		userProg.Close(ctx)
	}
	if refProg != nil {
		refProg.Close(ctx)
	}
}

func (s *compareSession) stats() (calls int, budgetExhausted bool, best *agentv1.VerifiedCounterexample) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bestVerified != nil {
		best = proto.CloneOf(s.bestVerified)
	}
	return s.calls, s.budgetExhausted, best
}

func (s *compareSession) CompareJSON(ctx context.Context, args compareCaseArgs) (string, error) {
	res, err := s.Compare(ctx, args.Input)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (s *compareSession) Compare(ctx context.Context, input string) (compareCaseToolResult, error) {
	if err := ctx.Err(); err != nil {
		return compareCaseToolResult{}, err
	}

	s.mu.Lock()
	if s.calls >= s.maxCalls {
		s.budgetExhausted = true
		ordinal := int32(s.calls)
		s.mu.Unlock()
		return compareCaseToolResult{
			Ordinal:         ordinal,
			BudgetExhausted: true,
			Message:         "compare_case budget exhausted; stop experimenting and produce your final JSON diagnosis now.",
		}, nil
	}
	s.calls++
	ordinal := int32(s.calls)
	s.mu.Unlock()

	if err := ValidateProblemInput(s.dc.GetSlug(), input); err != nil {
		trial := &agentv1.CompareCaseTrial{
			Ordinal:         ordinal,
			Input:           truncatePreview(input, judge.DiagnosticLimit),
			Valid:           false,
			ValidationError: err.Error(),
		}
		if s.onTrial != nil {
			s.onTrial(trial)
		}
		return compareCaseToolResult{
			Ordinal:         ordinal,
			Valid:           false,
			ValidationError: err.Error(),
			Message:         "invalid input; fix the format/constraints and try a smaller valid input.",
		}, nil
	}

	if err := s.ensureCompiled(ctx); err != nil {
		return compareCaseToolResult{}, err
	}

	refRes, err := s.refProg.Run(ctx, input, s.cpuLimit, s.memLimit)
	if err != nil {
		return compareCaseToolResult{}, fmt.Errorf("run reference solution: %w", err)
	}
	// 对于未注册专用 Go 校验器的题目（如 AI 自动生成的题目），若标程在候选输入上非正常退出或无输出，
	// 视为候选输入格式不合法，直接拦截而不作为有效试验或反例。
	if !HasStrictValidator(s.dc.GetSlug()) && (refRes.Verdict != "OK" || strings.TrimSpace(refRes.Stdout) == "") {
		valErr := fmt.Sprintf("reference solution rejected candidate input (verdict=%s)", refRes.Verdict)
		if refRes.Verdict == "OK" {
			valErr = "reference solution produced empty output for candidate input"
		}
		trial := &agentv1.CompareCaseTrial{
			Ordinal:         ordinal,
			Input:           truncatePreview(input, judge.DiagnosticLimit),
			Valid:           false,
			ValidationError: valErr,
			RefVerdict:      refRes.Verdict,
		}
		if s.onTrial != nil {
			s.onTrial(trial)
		}
		return compareCaseToolResult{
			Ordinal:         ordinal,
			Valid:           false,
			ValidationError: valErr,
			RefVerdict:      refRes.Verdict,
			Message:         "candidate input appears malformed or violates constraints; strictly follow the problem input format and try a smaller valid input.",
		}, nil
	}
	userRes, err := s.userProg.Run(ctx, input, s.cpuLimit, s.memLimit)
	if err != nil {
		return compareCaseToolResult{}, fmt.Errorf("run user solution: %w", err)
	}

	matched := false
	verifiedDiff := false
	if refRes.Verdict == "OK" && userRes.Verdict == "OK" {
		matched = userRes.MatchesOutput(refRes.Stdout)
		verifiedDiff = !matched
	}

	expected, tExp := truncateDiag(refRes.Stdout, judge.DiagnosticLimit)
	actual, tAct := truncateDiag(userRes.Stdout, judge.DiagnosticLimit)
	stderr, tErr := truncateDiag(userRes.Stderr, judge.DiagnosticLimit)
	inputPreview, tIn := truncateDiag(input, judge.DiagnosticLimit)
	truncated := tExp || tAct || tErr || tIn

	if verifiedDiff {
		candidate := &agentv1.VerifiedCounterexample{
			// 保留完整合法输入（已由校验器限制 ≤ 64 KiB），确保「用此输入重跑」不失真。
			Input:      input,
			Expected:   expected,
			Actual:     actual,
			UserStderr: stderr,
			Truncated:  tExp || tAct || tErr,
		}
		s.mu.Lock()
		if s.bestVerified == nil || len(candidate.Input) < len(s.bestVerified.Input) {
			s.bestVerified = candidate
		}
		s.mu.Unlock()
	}

	trial := &agentv1.CompareCaseTrial{
		Ordinal:      ordinal,
		Input:        inputPreview,
		Valid:        true,
		Matched:      matched,
		VerifiedDiff: verifiedDiff,
		UserVerdict:  userRes.Verdict,
		RefVerdict:   refRes.Verdict,
		Expected:     expected,
		Actual:       actual,
		UserStderr:   stderr,
		Truncated:    truncated,
	}
	if s.onTrial != nil {
		s.onTrial(trial)
	}

	msg := "outputs match on this input; try another case targeting a different edge condition."
	if refRes.Verdict != "OK" {
		msg = fmt.Sprintf("reference solution did not finish cleanly (%s); try a smaller valid input.", refRes.Verdict)
	} else if userRes.Verdict != "OK" {
		msg = fmt.Sprintf("user program exited abnormally (%s) on this input, not a WA output diff.", userRes.Verdict)
	} else if verifiedDiff {
		msg = "verified WA counterexample recorded! You may try an even smaller input or conclude with your final JSON."
	}

	return compareCaseToolResult{
		Ordinal:      ordinal,
		Valid:        true,
		UserVerdict:  userRes.Verdict,
		RefVerdict:   refRes.Verdict,
		Matched:      matched,
		VerifiedDiff: verifiedDiff,
		Expected:     expected,
		Actual:       actual,
		UserStderr:   stderr,
		Truncated:    truncated,
		Message:      msg,
	}, nil
}

func (s *compareSession) ensureCompiled(ctx context.Context) error {
	s.mu.Lock()
	if s.compiled {
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()

	ref := s.dc.GetReferenceSolution()
	if ref == nil || ref.GetSource() == "" {
		return fmt.Errorf("missing approved reference solution")
	}

	refProg, refBuild, err := s.sandbox.Compile(ctx, ref.GetLanguage(), ref.GetSource(), "")
	if err != nil {
		return fmt.Errorf("compile reference solution: %w", err)
	}
	if refBuild.Verdict != "OK" || refProg == nil {
		return fmt.Errorf("reference solution failed to compile: %s", refBuild.Verdict)
	}

	userDriver := ""
	if s.dc.GetMode() == "function" {
		userDriver = s.dc.GetDriver()
	}
	userProg, userBuild, err := s.sandbox.Compile(ctx, s.dc.GetLanguage(), s.dc.GetSource(), userDriver)
	if err != nil {
		refProg.Close(ctx)
		return fmt.Errorf("compile user solution: %w", err)
	}
	if userBuild.Verdict != "OK" || userProg == nil {
		refProg.Close(ctx)
		return fmt.Errorf("user solution failed to compile: %s", userBuild.Verdict)
	}

	s.mu.Lock()
	if s.compiled {
		s.mu.Unlock()
		refProg.Close(ctx)
		userProg.Close(ctx)
		return nil
	}
	s.refProg = refProg
	s.userProg = userProg
	s.compiled = true
	s.mu.Unlock()
	return nil
}

func truncatePreview(s string, maxBytes int) string {
	out, _ := truncateDiag(s, maxBytes)
	return out
}

func truncateDiag(s string, maxBytes int) (string, bool) {
	if maxBytes <= 0 {
		return "", len(s) > 0
	}
	if len(s) <= maxBytes {
		return s, false
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut], true
}

func diagnosisLimits(dc *agentv1.GetDiagnosisContextResponse) (time.Duration, int64) {
	cpu := time.Duration(dc.GetTimeLimitMs()) * time.Millisecond
	if cpu <= 0 {
		cpu = 2 * time.Second
	}
	mem := int64(dc.GetMemoryLimitKb()) * 1024
	if mem <= 0 {
		mem = 64 << 20
	}
	return cpu, mem
}
