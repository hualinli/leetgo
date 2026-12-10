package judge

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/hualinli/leetgo/internal/judge/judgepb"
)

func TestJudgeValidation(t *testing.T) {
	runner := NewRunner(fakeExecutor(func(context.Context, string, any, any) error {
		t.Fatal("executor should not be called on invalid request")
		return nil
	}), "", "/usr/bin/python3")

	cases := []TestCase{{Kind: "sample", Ordinal: 1, Input: "1", Expected: "1"}}
	tests := []struct {
		name string
		req  Request
		want error
	}{
		{"unsupported language", Request{Language: "rust", Cases: cases, CPULimit: time.Second, MemoryLimit: 64 << 20}, ErrUnsupportedLanguage},
		{"no cases", Request{Language: "go", CPULimit: time.Second, MemoryLimit: 64 << 20}, ErrNoTestCases},
		{"zero cpu", Request{Language: "go", Cases: cases, MemoryLimit: 64 << 20}, ErrInvalidLimits},
		{"zero memory", Request{Language: "python", Cases: cases, CPULimit: time.Second}, ErrInvalidLimits},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := runner.Judge(t.Context(), tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("Judge err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestJudgeGoAllAC(t *testing.T) {
	var compiles, runs, deletions int
	caseTimes := []uint64{uint64(12 * time.Millisecond), uint64(37 * time.Millisecond), uint64(19 * time.Millisecond)}
	caseMems := []uint64{1024*1024 + 1, 2048*1024 + 512, 1500 * 1024} // peak ceil(2048*1024+512) = 2049 KB

	runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			deletions++
			if req.(*judgepb.FileID).GetFileId() != "bin-1" {
				t.Errorf("unexpected file delete id: %q", req.(*judgepb.FileID).GetFileId())
			}
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if len(cmd.GetCopyOutCached()) > 0 {
			compiles++
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status:  judgepb.Result_STATUS_ACCEPTED,
				FileIds: map[string]string{"main": "bin-1"},
			}}
			return nil
		}
		idx := runs
		runs++
		if cmd.GetCpuTimeLimit() != uint64(2*time.Second) || cmd.GetClockTimeLimit() != uint64(4*time.Second) {
			t.Errorf("unexpected limits: cpu=%d clock=%d", cmd.GetCpuTimeLimit(), cmd.GetClockTimeLimit())
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Time:   caseTimes[idx],
			Memory: caseMems[idx],
			Files:  map[string][]byte{"stdout": []byte("out-" + string(cmd.GetFiles()[0].GetMemory().GetContent()))},
		}}
		return nil
	}), "", "/usr/bin/python3")

	report, err := runner.Judge(t.Context(), Request{
		Language: "go",
		Source:   "package main",
		Cases: []TestCase{
			{Kind: "sample", Ordinal: 1, Input: "1", Expected: "out-1\n"},
			{Kind: "hidden", Ordinal: 1, Input: "2", Expected: "out-2"},
			{Kind: "edge", Ordinal: 1, Input: "3", Expected: "out-3"},
		},
		CPULimit:    2 * time.Second,
		MemoryLimit: 64 << 20,
	})
	if err != nil {
		t.Fatalf("Judge err = %v", err)
	}
	if compiles != 1 || runs != 3 || deletions != 1 {
		t.Fatalf("compiles=%d runs=%d deletions=%d", compiles, runs, deletions)
	}
	if report.Verdict != "AC" || report.TimeMS != 37 || report.MemoryKB != 2049 ||
		report.PassedCases != 3 || report.TotalCases != 3 || report.FailedCase != nil {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestJudgeGoFailFast(t *testing.T) {
	cases := []struct {
		name    string
		status  judgepb.Result_Status
		stdout  string
		stderr  string
		verdict string
	}{
		{"WA", judgepb.Result_STATUS_ACCEPTED, "wrong\n", "", "WA"},
		{"TLE", judgepb.Result_STATUS_TIME_LIMIT_EXCEEDED, "", "", "TLE"},
		{"MLE", judgepb.Result_STATUS_MEMORY_LIMIT_EXCEEDED, "", "", "MLE"},
		{"OLE", judgepb.Result_STATUS_OUTPUT_LIMIT_EXCEEDED, "", "", "OLE"},
		{"RE", judgepb.Result_STATUS_NON_ZERO_EXIT, "", "panic: nil", "RE"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var runs, deletions int
			runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
				if method == "/pb.Executor/FileDelete" {
					deletions++
					return nil
				}
				cmd := req.(*judgepb.Request).GetCmd()[0]
				if len(cmd.GetCopyOutCached()) > 0 {
					reply.(*judgepb.Response).Results = []*judgepb.Result{{
						Status: judgepb.Result_STATUS_ACCEPTED, FileIds: map[string]string{"main": "bin-1"},
					}}
					return nil
				}
				runs++
				if runs == 1 {
					reply.(*judgepb.Response).Results = []*judgepb.Result{{
						Status: judgepb.Result_STATUS_ACCEPTED,
						Time:   uint64(10 * time.Millisecond),
						Memory: 512 * 1024,
						Files:  map[string][]byte{"stdout": []byte("ok")},
					}}
					return nil
				}
				if runs > 2 {
					t.Fatalf("executed case %d after failure on case 2", runs)
				}
				reply.(*judgepb.Response).Results = []*judgepb.Result{{
					Status: tc.status,
					Time:   uint64(55 * time.Millisecond),
					Memory: 2048 * 1024,
					Files:  map[string][]byte{"stdout": []byte(tc.stdout), "stderr": []byte(tc.stderr)},
				}}
				return nil
			}), "", "/usr/bin/python3")

			report, err := runner.Judge(t.Context(), Request{
				Language: "go",
				Source:   "package main",
				Cases: []TestCase{
					{Kind: "sample", Ordinal: 1, Input: "a", Expected: "ok"},
					{Kind: "hidden", Ordinal: 2, Input: "b", Expected: "ok"},
					{Kind: "edge", Ordinal: 1, Input: "c", Expected: "ok"},
				},
				CPULimit:    time.Second,
				MemoryLimit: 64 << 20,
			})
			if err != nil {
				t.Fatalf("Judge err = %v", err)
			}
			if runs != 2 || deletions != 1 {
				t.Fatalf("runs=%d deletions=%d", runs, deletions)
			}
			if report.Verdict != tc.verdict || report.PassedCases != 1 || report.TotalCases != 3 ||
				report.TimeMS != 55 || report.MemoryKB != 2048 || report.FailedCase == nil {
				t.Fatalf("unexpected report: %+v", report)
			}
			if report.FailedCase.Kind != "hidden" || report.FailedCase.Ordinal != 2 ||
				report.FailedCase.Input != "b" || report.FailedCase.Expected != "ok" ||
				report.FailedCase.Actual != tc.stdout || report.FailedCase.Stderr != tc.stderr || report.FailedCase.Truncated {
				t.Fatalf("unexpected failed case: %+v", report.FailedCase)
			}
		})
	}
}

func TestJudgeGoCompileFailures(t *testing.T) {
	tests := []struct {
		name    string
		status  judgepb.Result_Status
		verdict string
	}{
		{"syntax", judgepb.Result_STATUS_NON_ZERO_EXIT, "CE"},
		{"compiler TLE", judgepb.Result_STATUS_TIME_LIMIT_EXCEEDED, "TLE"},
		{"compiler MLE", judgepb.Result_STATUS_MEMORY_LIMIT_EXCEEDED, "MLE"},
		{"compiler OLE", judgepb.Result_STATUS_OUTPUT_LIMIT_EXCEEDED, "OLE"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
				calls++
				if method != execMethod || len(req.(*judgepb.Request).GetCmd()[0].GetCopyOutCached()) != 1 {
					t.Fatalf("unexpected call %d after compile failure: %s", calls, method)
				}
				reply.(*judgepb.Response).Results = []*judgepb.Result{{
					Status: tc.status,
					Files:  map[string][]byte{"stderr": []byte("compile failed")},
				}}
				return nil
			}), "", "/usr/bin/python3")

			report, err := runner.Judge(t.Context(), Request{
				Language:    "go",
				Source:      "broken",
				Cases:       []TestCase{{Kind: "sample", Ordinal: 1, Input: "1", Expected: "1"}, {Kind: "hidden", Ordinal: 1, Input: "2", Expected: "2"}},
				CPULimit:    time.Second,
				MemoryLimit: 64 << 20,
			})
			if err != nil {
				t.Fatalf("Judge err = %v", err)
			}
			if calls != 1 || report.Verdict != tc.verdict || report.CompileOutput != "compile failed" ||
				report.PassedCases != 0 || report.TotalCases != 2 || report.FailedCase != nil {
				t.Fatalf("unexpected report: %+v, calls=%d", report, calls)
			}
		})
	}
}

func TestJudgePythonACAndLimits(t *testing.T) {
	var runs int
	runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
		if method != execMethod {
			t.Fatalf("unexpected method %s", method)
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if cmd.GetCpuTimeLimit() != uint64(2*time.Second) || cmd.GetClockTimeLimit() != uint64(4*time.Second) {
			t.Errorf("python limits: cpu=%d clock=%d, want 2s / 4s", cmd.GetCpuTimeLimit(), cmd.GetClockTimeLimit())
		}
		runs++
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Time:   uint64(time.Duration(runs*15) * time.Millisecond),
			Memory: uint64(runs) * 1024 * 1024,
			Files:  map[string][]byte{"stdout": []byte("42\n")},
		}}
		return nil
	}), "", "/usr/bin/python3")

	report, err := runner.Judge(t.Context(), Request{
		Language: "python",
		Source:   "print(42)",
		Cases: []TestCase{
			{Kind: "sample", Ordinal: 1, Input: "1", Expected: "42"},
			{Kind: "hidden", Ordinal: 1, Input: "2", Expected: "42"},
		},
		CPULimit:    2 * time.Second,
		MemoryLimit: 64 << 20,
	})
	if err != nil {
		t.Fatalf("Judge err = %v", err)
	}
	if runs != 2 || report.Verdict != "AC" || report.TimeMS != 30 || report.MemoryKB != 2048 ||
		report.PassedCases != 2 || report.TotalCases != 2 || report.FailedCase != nil {
		t.Fatalf("unexpected report: %+v, runs=%d", report, runs)
	}
}

func TestJudgePythonCompileErrorsVsRuntimeErrors(t *testing.T) {
	ceTests := []struct {
		name   string
		stderr string
	}{
		{"SyntaxError", "  File \"main.py\", line 1\n    def f(:\n          ^\nSyntaxError: invalid syntax\n"},
		{"IndentationError", "  File \"main.py\", line 2\n    print(1)\n    ^\nIndentationError: expected an indented block\n"},
		{"TabError", "  File \"main.py\", line 3\n    pass\n        ^\nTabError: inconsistent use of tabs and spaces in indentation\n"},
	}
	for _, tc := range ceTests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			runner := NewRunner(fakeExecutor(func(_ context.Context, _ string, _ any, reply any) error {
				calls++
				reply.(*judgepb.Response).Results = []*judgepb.Result{{
					Status: judgepb.Result_STATUS_NON_ZERO_EXIT,
					Time:   uint64(5 * time.Millisecond),
					Memory: 8 << 20,
					Files:  map[string][]byte{"stderr": []byte(tc.stderr)},
				}}
				return nil
			}), "", "/usr/bin/python3")

			report, err := runner.Judge(t.Context(), Request{
				Language: "python",
				Source:   "bad",
				Cases: []TestCase{
					{Kind: "sample", Ordinal: 1, Input: "1", Expected: "1"},
					{Kind: "hidden", Ordinal: 1, Input: "2", Expected: "2"},
				},
				CPULimit:    time.Second,
				MemoryLimit: 64 << 20,
			})
			if err != nil {
				t.Fatalf("Judge err = %v", err)
			}
			if calls != 1 || report.Verdict != "CE" || report.CompileOutput != tc.stderr ||
				report.TimeMS != 0 || report.MemoryKB != 0 || report.PassedCases != 0 || report.FailedCase != nil {
				t.Fatalf("unexpected report: %+v, calls=%d", report, calls)
			}
		})
	}

	reTests := []struct {
		name     string
		onCase   int
		status   judgepb.Result_Status
		stderr   string
		expected string
	}{
		{
			name:   "runtime eval SyntaxError",
			onCase: 1,
			status: judgepb.Result_STATUS_NON_ZERO_EXIT,
			stderr: "Traceback (most recent call last):\n  File \"main.py\", line 1, in <module>\n  File \"<string>\", line 1\n    def\n    ^\nSyntaxError: unexpected EOF while parsing\n",
		},
		{
			name:   "fake SyntaxError on second case",
			onCase: 2,
			status: judgepb.Result_STATUS_NON_ZERO_EXIT,
			stderr: "  File \"main.py\", line 1\nSyntaxError: spoofed\n",
		},
		{
			name:     "MLE",
			onCase:   2,
			status:   judgepb.Result_STATUS_MEMORY_LIMIT_EXCEEDED,
			stderr:   "",
			expected: "MLE",
		},
		{
			name:     "OLE",
			onCase:   2,
			status:   judgepb.Result_STATUS_OUTPUT_LIMIT_EXCEEDED,
			stderr:   "",
			expected: "OLE",
		},
		{
			name:     "TLE",
			onCase:   2,
			status:   judgepb.Result_STATUS_TIME_LIMIT_EXCEEDED,
			stderr:   "",
			expected: "TLE",
		},
	}
	for _, tc := range reTests {
		t.Run(tc.name, func(t *testing.T) {
			wantVerdict := tc.expected
			if wantVerdict == "" {
				wantVerdict = "RE"
			}
			calls := 0
			runner := NewRunner(fakeExecutor(func(_ context.Context, _ string, _ any, reply any) error {
				calls++
				if calls < tc.onCase {
					reply.(*judgepb.Response).Results = []*judgepb.Result{{
						Status: judgepb.Result_STATUS_ACCEPTED,
						Files:  map[string][]byte{"stdout": []byte("ok")},
					}}
					return nil
				}
				reply.(*judgepb.Response).Results = []*judgepb.Result{{
					Status: tc.status,
					Files:  map[string][]byte{"stderr": []byte(tc.stderr)},
				}}
				return nil
			}), "", "/usr/bin/python3")

			report, err := runner.Judge(t.Context(), Request{
				Language: "python",
				Source:   "code",
				Cases: []TestCase{
					{Kind: "sample", Ordinal: 1, Input: "1", Expected: "ok"},
					{Kind: "hidden", Ordinal: 1, Input: "2", Expected: "ok"},
					{Kind: "edge", Ordinal: 1, Input: "3", Expected: "ok"},
				},
				CPULimit:    time.Second,
				MemoryLimit: 64 << 20,
			})
			if err != nil {
				t.Fatalf("Judge err = %v", err)
			}
			if calls != tc.onCase || report.Verdict != wantVerdict || report.FailedCase == nil ||
				int(report.PassedCases) != tc.onCase-1 || report.CompileOutput != "" {
				t.Fatalf("unexpected report: %+v, calls=%d", report, calls)
			}
		})
	}
}

func TestJudgeTruncatesDiagnosticsUTF8Safely(t *testing.T) {
	// 构造越过 4096 字节边界的多字节中文字符串，确保截断不会拆断 UTF-8 字符。
	longCN := strings.Repeat("测", 1500) // 4500 bytes (3 bytes/rune)
	runner := NewRunner(fakeExecutor(func(_ context.Context, _ string, _ any, reply any) error {
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Files: map[string][]byte{
				"stdout": []byte(longCN),
				"stderr": []byte("错误" + longCN),
			},
		}}
		return nil
	}), "", "/usr/bin/python3")

	report, err := runner.Judge(t.Context(), Request{
		Language: "python",
		Source:   "print(1)",
		Cases: []TestCase{{
			Kind: "hidden", Ordinal: 1, Input: longCN, Expected: longCN + "x",
		}},
		CPULimit:    time.Second,
		MemoryLimit: 64 << 20,
	})
	if err != nil {
		t.Fatalf("Judge err = %v", err)
	}
	fc := report.FailedCase
	if fc == nil || !fc.Truncated {
		t.Fatalf("expected truncated failed case, got %+v", fc)
	}
	for name, val := range map[string]string{
		"input":    fc.Input,
		"expected": fc.Expected,
		"actual":   fc.Actual,
		"stderr":   fc.Stderr,
	} {
		if len(val) > DiagnosticLimit || !utf8.ValidString(val) {
			t.Fatalf("%s invalid after truncation: len=%d valid=%t", name, len(val), utf8.ValidString(val))
		}
	}

	// 验证编译报错同样按 UTF-8 安全截断。
	compileRunner := NewRunner(fakeExecutor(func(_ context.Context, _ string, _ any, reply any) error {
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_NON_ZERO_EXIT,
			Files:  map[string][]byte{"stderr": []byte(longCN)},
		}}
		return nil
	}), "", "/usr/bin/python3")
	ceReport, err := compileRunner.Judge(t.Context(), Request{
		Language:    "go",
		Source:      "broken",
		Cases:       []TestCase{{Kind: "sample", Ordinal: 1, Input: "1", Expected: "1"}},
		CPULimit:    time.Second,
		MemoryLimit: 64 << 20,
	})
	if err != nil {
		t.Fatalf("CE Judge err = %v", err)
	}
	if len(ceReport.CompileOutput) > DiagnosticLimit || !utf8.ValidString(ceReport.CompileOutput) {
		t.Fatalf("compile output invalid: len=%d valid=%t", len(ceReport.CompileOutput), utf8.ValidString(ceReport.CompileOutput))
	}
}

func TestJudgeInfrastructureErrorsAndGoCleanup(t *testing.T) {
	tests := []struct {
		name string
		err  error
		res  *judgepb.Result
		want error
	}{
		{"internal error", nil, &judgepb.Result{Status: judgepb.Result_STATUS_INTERNAL_ERROR}, nil},
		{"file error", nil, &judgepb.Result{Status: judgepb.Result_STATUS_FILE_ERROR}, ErrExecutorFile},
		{"rpc error", errors.New("dial failed"), nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			deleted := false
			runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
				if method == "/pb.Executor/FileDelete" {
					deleted = true
					return nil
				}
				cmd := req.(*judgepb.Request).GetCmd()[0]
				if len(cmd.GetCopyOutCached()) > 0 {
					reply.(*judgepb.Response).Results = []*judgepb.Result{{
						Status: judgepb.Result_STATUS_ACCEPTED, FileIds: map[string]string{"main": "bin-1"},
					}}
					return nil
				}
				if tc.err != nil {
					return tc.err
				}
				reply.(*judgepb.Response).Results = []*judgepb.Result{tc.res}
				return nil
			}), "", "/usr/bin/python3")

			_, err := runner.Judge(t.Context(), Request{
				Language:    "go",
				Source:      "package main",
				Cases:       []TestCase{{Kind: "sample", Ordinal: 1, Input: "1", Expected: "1"}},
				CPULimit:    time.Second,
				MemoryLimit: 64 << 20,
			})
			if err == nil {
				t.Fatal("expected infrastructure error, got nil")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if !deleted {
				t.Fatal("expected compiled binary to be deleted after infrastructure error")
			}
		})
	}
}

func TestJudgeBlockingSlotAcquisitionAndCancellation(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	deleted := make(chan struct{})
	var runner *Runner
	runner = NewRunnerWithSlots(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			// FileDelete 时并发槽仍应处于占用状态。
			if _, err := runner.Execute(context.Background(), "print(1)", "", time.Second, 64<<20); !errors.Is(err, ErrBusy) {
				t.Errorf("expected slot occupied during FileDelete, got %v", err)
			}
			close(deleted)
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if len(cmd.GetCopyOutCached()) > 0 {
			started <- struct{}{}
			<-release
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status: judgepb.Result_STATUS_ACCEPTED, FileIds: map[string]string{"main": "bin-slot"},
			}}
			return nil
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Files:  map[string][]byte{"stdout": []byte("ok")},
		}}
		return nil
	}), "", "/usr/bin/python3", 1)

	firstDone := make(chan error, 1)
	go func() {
		_, err := runner.Judge(t.Context(), Request{
			Language:    "go",
			Source:      "package main",
			Cases:       []TestCase{{Kind: "sample", Ordinal: 1, Input: "", Expected: "ok"}},
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		firstDone <- err
	}()
	<-started

	// 被占满时，可取消 context 应提前退出阻塞等待。
	waitCtx, cancelWait := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancelWait()
	if _, err := runner.Judge(waitCtx, Request{
		Language:    "python",
		Source:      "print('ok')",
		Cases:       []TestCase{{Kind: "sample", Ordinal: 1, Input: "", Expected: "ok"}},
		CPULimit:    time.Second,
		MemoryLimit: 64 << 20,
	}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("canceled wait err = %v, want DeadlineExceeded", err)
	}

	// 第二个阻塞式 Judge 应在首个 Judge 释放槽位后顺利执行。
	secondDone := make(chan error, 1)
	go func() {
		_, err := runner.Judge(t.Context(), Request{
			Language:    "python",
			Source:      "print('ok')",
			Cases:       []TestCase{{Kind: "sample", Ordinal: 1, Input: "", Expected: "ok"}},
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		secondDone <- err
	}()

	close(release)
	<-deleted
	if err := <-firstDone; err != nil {
		t.Fatalf("first Judge err = %v", err)
	}
	if err := <-secondDone; err != nil {
		t.Fatalf("second Judge err = %v", err)
	}
}

func TestJudgePhaseDurations(t *testing.T) {
	runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if len(cmd.GetCopyOutCached()) > 0 {
			time.Sleep(5 * time.Millisecond)
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status:  judgepb.Result_STATUS_ACCEPTED,
				FileIds: map[string]string{"main": "bin-timing"},
			}}
			return nil
		}
		time.Sleep(5 * time.Millisecond)
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Time:   uint64(time.Millisecond),
			Memory: 1024 * 1024,
			Files:  map[string][]byte{"stdout": []byte("ok\n")},
		}}
		return nil
	}), "", "/usr/bin/python3")

	goReport, err := runner.Judge(t.Context(), Request{
		Language:    "go",
		Source:      "package main\nfunc main(){}",
		Cases:       []TestCase{{Kind: "sample", Ordinal: 1, Input: "", Expected: "ok"}},
		CPULimit:    time.Second,
		MemoryLimit: 64 << 20,
	})
	if err != nil {
		t.Fatalf("go Judge err = %v", err)
	}
	if goReport.CompileDuration < 4*time.Millisecond || goReport.ExecDuration < 4*time.Millisecond {
		t.Fatalf("expected non-zero Go phase durations, got compile=%v exec=%v", goReport.CompileDuration, goReport.ExecDuration)
	}

	pyReport, err := runner.Judge(t.Context(), Request{
		Language:    "python",
		Source:      "print('ok')",
		Cases:       []TestCase{{Kind: "sample", Ordinal: 1, Input: "", Expected: "ok"}},
		CPULimit:    time.Second,
		MemoryLimit: 64 << 20,
	})
	if err != nil {
		t.Fatalf("python Judge err = %v", err)
	}
	if pyReport.CompileDuration != 0 || pyReport.ExecDuration < 4*time.Millisecond {
		t.Fatalf("unexpected Python phase durations: compile=%v exec=%v", pyReport.CompileDuration, pyReport.ExecDuration)
	}
}
