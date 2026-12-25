package judge

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hualinli/leetgo/internal/judge/judgepb"
)

const DiagnosticLimit = 4 << 10

var (
	ErrUnsupportedLanguage = errors.New("unsupported judge language")
	ErrNoTestCases         = errors.New("at least one test case is required")
	ErrInvalidLimits       = errors.New("cpu and memory limits must be positive")
)

// TestCase 表示正式判题中的单条测试数据。
type TestCase struct {
	Kind     string
	Ordinal  int32
	Input    string
	Expected string
}

// Request 描述一次完整提交的正式判题输入。
type Request struct {
	Language    string
	Source      string
	Driver      string
	Cases       []TestCase
	CPULimit    time.Duration
	MemoryLimit int64
}

// FailedCase 记录首个未通过用例的诊断详情（单字段按 DiagnosticLimit 截断）。
type FailedCase struct {
	Kind      string
	Ordinal   int32
	Input     string
	Expected  string
	Actual    string
	Stderr    string
	Truncated bool
}

// Report 表示一次正式判题的最终业务裁决。
type Report struct {
	Verdict         string
	TimeMS          int32
	MemoryKB        int32
	PassedCases     int32
	TotalCases      int32
	CompileOutput   string
	FailedCase      *FailedCase
	CompileDuration time.Duration
	ExecDuration    time.Duration
}

// Judge 在沙箱中执行全量用例，遇到首个未通过用例即停并返回完整报告。
func (p *Runner) Judge(ctx context.Context, req Request) (Report, error) {
	if req.Language != "go" && req.Language != "python" {
		return Report{}, ErrUnsupportedLanguage
	}
	if len(req.Cases) == 0 {
		return Report{}, ErrNoTestCases
	}
	if req.CPULimit <= 0 || req.MemoryLimit <= 0 {
		return Report{}, ErrInvalidLimits
	}

	if err := p.acquireSlot(ctx); err != nil {
		return Report{}, err
	}
	defer p.releaseSlot()

	if req.Language == "go" {
		return p.judgeGo(ctx, req)
	}
	return p.judgePython(ctx, req)
}

func (p *Runner) judgeGo(ctx context.Context, req Request) (Report, error) {
	total := int32(len(req.Cases))
	build, id, compileElapsed, err := p.compileGo(ctx, req.Source, req.Driver)
	if err != nil {
		return Report{}, err
	}
	if build.Verdict != "OK" {
		return Report{
			Verdict:         build.Verdict,
			TotalCases:      total,
			CompileOutput:   compileDiagnostic(build),
			CompileDuration: compileElapsed,
		}, nil
	}
	defer p.deleteFile(ctx, id)

	execStarted := time.Now()
	var maxTime time.Duration
	var maxMemory int64
	for i, tc := range req.Cases {
		res, err := p.runGoBinary(ctx, id, tc.Input, req.CPULimit, req.MemoryLimit)
		if err != nil {
			return Report{}, err
		}
		maxTime = max(maxTime, res.Time)
		maxMemory = max(maxMemory, res.Memory)

		checked := compareOutput(res, tc.Expected)
		if checked.Verdict != "AC" {
			return Report{
				Verdict:         checked.Verdict,
				TimeMS:          durationToMS(maxTime),
				MemoryKB:        bytesToKB(maxMemory),
				PassedCases:     int32(i),
				TotalCases:      total,
				FailedCase:      buildFailedCase(tc, checked),
				CompileDuration: compileElapsed,
				ExecDuration:    time.Since(execStarted),
			}, nil
		}
	}

	return Report{
		Verdict:         "AC",
		TimeMS:          durationToMS(maxTime),
		MemoryKB:        bytesToKB(maxMemory),
		PassedCases:     total,
		TotalCases:      total,
		CompileDuration: compileElapsed,
		ExecDuration:    time.Since(execStarted),
	}, nil
}

func (p *Runner) judgePython(ctx context.Context, req Request) (Report, error) {
	total := int32(len(req.Cases))
	execStarted := time.Now()
	var maxTime time.Duration
	var maxMemory int64

	for i, tc := range req.Cases {
		res, status, err := p.runPythonOnce(ctx, req.Source, req.Driver, tc.Input, req.CPULimit, req.MemoryLimit)
		if err != nil {
			return Report{}, err
		}
		// 仅首个用例非零退出且 stderr 符合编译器语法错误格式时判定为 CE。
		if i == 0 && status == judgepb.Result_STATUS_NON_ZERO_EXIT && isPythonSyntaxError(res.Stderr) {
			compileOut, _ := truncateUTF8(res.Stderr, DiagnosticLimit)
			return Report{
				Verdict:       "CE",
				TotalCases:    total,
				CompileOutput: compileOut,
				ExecDuration:  time.Since(execStarted),
			}, nil
		}

		maxTime = max(maxTime, res.Time)
		maxMemory = max(maxMemory, res.Memory)

		checked := compareOutput(res, tc.Expected)
		if checked.Verdict != "AC" {
			return Report{
				Verdict:      checked.Verdict,
				TimeMS:       durationToMS(maxTime),
				MemoryKB:     bytesToKB(maxMemory),
				PassedCases:  int32(i),
				TotalCases:   total,
				FailedCase:   buildFailedCase(tc, checked),
				ExecDuration: time.Since(execStarted),
			}, nil
		}
	}

	return Report{
		Verdict:      "AC",
		TimeMS:       durationToMS(maxTime),
		MemoryKB:     bytesToKB(maxMemory),
		PassedCases:  total,
		TotalCases:   total,
		ExecDuration: time.Since(execStarted),
	}, nil
}

func compileDiagnostic(build Result) string {
	msg := build.Stderr
	if msg == "" {
		msg = build.Stdout
	}
	trimmed, _ := truncateUTF8(msg, DiagnosticLimit)
	return trimmed
}

func buildFailedCase(tc TestCase, res Result) *FailedCase {
	input, t1 := truncateUTF8(tc.Input, DiagnosticLimit)
	expected, t2 := truncateUTF8(tc.Expected, DiagnosticLimit)
	actual, t3 := truncateUTF8(res.Stdout, DiagnosticLimit)
	stderr, t4 := truncateUTF8(res.Stderr, DiagnosticLimit)
	return &FailedCase{
		Kind:      tc.Kind,
		Ordinal:   tc.Ordinal,
		Input:     input,
		Expected:  expected,
		Actual:    actual,
		Stderr:    stderr,
		Truncated: t1 || t2 || t3 || t4,
	}
}

func isPythonSyntaxError(stderr string) bool {
	trimmed := strings.TrimSpace(strings.ReplaceAll(stderr, "\r\n", "\n"))
	if trimmed == "" {
		return false
	}
	lines := strings.Split(trimmed, "\n")
	first := lines[0]
	if strings.HasPrefix(first, "Traceback ") || !strings.HasPrefix(first, `File "`) {
		return false
	}
	last := strings.TrimSpace(lines[len(lines)-1])
	for _, kind := range []string{"SyntaxError", "IndentationError", "TabError"} {
		if last == kind || strings.HasPrefix(last, kind+":") {
			return true
		}
	}
	return false
}

func truncateUTF8(s string, maxBytes int) (string, bool) {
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

func durationToMS(d time.Duration) int32 {
	if d <= 0 {
		return 0
	}
	ms := d.Milliseconds()
	if ms > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(ms)
}

func bytesToKB(b int64) int32 {
	if b <= 0 {
		return 0
	}
	kb := (b-1)/1024 + 1
	if kb > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(kb)
}
