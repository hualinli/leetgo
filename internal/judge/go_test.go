package judge

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hualinli/leetgo/internal/judge/judgepb"
	"google.golang.org/grpc"
)

type fakeExecutor func(context.Context, string, any, any) error

func (f fakeExecutor) Invoke(ctx context.Context, method string, req, reply any, _ ...grpc.CallOption) error {
	return f(ctx, method, req, reply)
}

func (fakeExecutor) NewStream(context.Context, *grpc.StreamDesc, string, ...grpc.CallOption) (grpc.ClientStream, error) {
	return nil, errors.New("unexpected streaming RPC")
}

func TestRunGoCompilesOnceAndReusesArtifact(t *testing.T) {
	var compiles, executions, deletions int
	runner := NewRunner(fakeExecutor(func(ctx context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			deletions++
			if req.(*judgepb.FileID).GetFileId() != "compiled-id" || ctx.Err() != nil {
				t.Errorf("unexpected cleanup request: %v, %v", req, ctx.Err())
			}
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		var result judgepb.Result
		result.Status = judgepb.Result_STATUS_ACCEPTED
		if len(cmd.GetCopyOutCached()) > 0 {
			compiles++
			if cmd.GetCopyOutCached()[0].GetName() != "main" ||
				!cmd.GetCopyOutCached()[0].GetOptional() ||
				string(cmd.GetCopyIn()["main.go"].GetMemory().GetContent()) != "package main" {
				t.Errorf("unexpected compiler request: %v", cmd)
			}
			result.FileIds = map[string]string{"main": "compiled-id"}
		} else {
			executions++
			if got := cmd.GetCopyIn()["main"].GetCached().GetFileId(); got != "compiled-id" {
				t.Errorf("executable ID = %q", got)
			}
			result.Files = map[string][]byte{"stdout": cmd.GetFiles()[0].GetMemory().GetContent()}
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{&result}
		return nil
	}), "", "/usr/bin/python3")

	build, results, _, err := runner.RunGo(t.Context(), "package main", []Sample{
		{Input: "1\n", Expected: "1"},
		{Input: "2\n", Expected: "3"},
	}, time.Second, 64<<20)
	if err != nil || build.Verdict != "OK" || len(results) != 2 || results[0].Verdict != "AC" || results[1].Verdict != "WA" {
		t.Fatalf("build = %+v, samples = %+v, error = %v", build, results, err)
	}
	if compiles != 1 || executions != 2 || deletions != 1 {
		t.Fatalf("compiled %d, ran %d, deleted %d", compiles, executions, deletions)
	}
}

func TestRunGoReturnsCompileDiagnostic(t *testing.T) {
	runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
		if method != execMethod || len(req.(*judgepb.Request).GetCmd()[0].GetCopyOutCached()) != 1 {
			t.Fatalf("unexpected RPC after compile error: %s %v", method, req)
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_NON_ZERO_EXIT, Files: map[string][]byte{"stderr": []byte("syntax error")},
		}}
		return nil
	}), "", "/usr/bin/python3")

	build, results, _, err := runner.RunGo(t.Context(), "broken", []Sample{{Expected: "1"}}, time.Second, 64<<20)
	if err != nil || build.Verdict != "CE" || build.Stderr != "syntax error" || len(results) != 0 {
		t.Fatalf("build = %+v, samples = %+v, error = %v", build, results, err)
	}
}

func TestCanceledGoRunKeepsSlotUntilCleanup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var runner *Runner
	executions := 0
	cleaned := false
	runner = NewRunner(fakeExecutor(func(ctx context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			cleaned = true
			if ctx.Err() != nil || req.(*judgepb.FileID).GetFileId() != "compiled-id" {
				t.Errorf("unexpected cleanup: %v, %v", req, ctx.Err())
			}
			if _, err := runner.Execute(context.Background(), "print(1)", "", time.Second, 64<<20); !errors.Is(err, ErrBusy) {
				t.Errorf("expected slot to remain occupied during cleanup, got %v", err)
			}
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if len(cmd.GetCopyOutCached()) != 0 {
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status: judgepb.Result_STATUS_ACCEPTED, FileIds: map[string]string{"main": "compiled-id"},
			}}
			return nil
		}
		executions++
		if _, err := runner.Execute(ctx, "print(1)", "", time.Second, 64<<20); !errors.Is(err, ErrBusy) {
			t.Errorf("expected slot to remain occupied during execution, got %v", err)
		}
		cancel()
		<-ctx.Done()
		return ctx.Err()
	}), "", "/usr/bin/python3")

	// One slot is occupied by another request. The Go run must hold the other
	// until artifact cleanup returns.
	runner.slots <- struct{}{}
	defer func() { <-runner.slots }()
	_, _, _, err := runner.RunGo(ctx, "package main", []Sample{{}, {}}, time.Second, 64<<20)
	if !errors.Is(err, context.Canceled) || executions != 1 || !cleaned || len(runner.slots) != 1 {
		t.Fatalf("err = %v, executions = %d, cleaned = %t, slots held = %d", err, executions, cleaned, len(runner.slots))
	}
}

func TestCompileVerdictPreservesSandboxLimits(t *testing.T) {
	for _, verdict := range []string{"TLE", "MLE", "OLE"} {
		if got := compileVerdict(verdict); got != verdict {
			t.Fatalf("compileVerdict(%q) = %q", verdict, got)
		}
	}
	if got := compileVerdict("RE"); got != "CE" {
		t.Fatalf("compileVerdict(RE) = %q, want CE", got)
	}
}

func TestRunGoKeepsFinishedSamplesWhenExecutionFails(t *testing.T) {
	executions := 0
	runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if len(cmd.GetCopyOutCached()) > 0 {
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status: judgepb.Result_STATUS_ACCEPTED, FileIds: map[string]string{"main": "compiled-id"},
			}}
			return nil
		}
		executions++
		if executions == 2 {
			return errors.New("executor went away")
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{Status: judgepb.Result_STATUS_ACCEPTED}}
		return nil
	}), "", "/usr/bin/python3")

	build, results, _, err := runner.RunGo(t.Context(), "package main", []Sample{{}, {}}, time.Second, 64<<20)
	if err == nil || build.Verdict != "OK" || len(results) != 1 || results[0].Verdict != "AC" {
		t.Fatalf("build = %+v, samples = %+v, error = %v", build, results, err)
	}
}

func TestPrepareGoFunctionSource(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "missing package prepends main and line directive",
			src:  "func solve() int {\n\treturn 1\n}\n",
			want: "package main\n//line solution.go:1\nfunc solve() int {\n\treturn 1\n}\n",
		},
		{
			name: "existing package kept unchanged",
			src:  "package main\n\nfunc solve() int { return 1 }\n",
			want: "package main\n\nfunc solve() int { return 1 }\n",
		},
		{
			name: "leading comments before package kept unchanged",
			src:  "// comment\n/* block\ncomment */\npackage main\nfunc solve() {}\n",
			want: "// comment\n/* block\ncomment */\npackage main\nfunc solve() {}\n",
		},
		{
			name: "identifier starting with package still gets header",
			src:  "var packageName = 1\n",
			want: "package main\n//line solution.go:1\nvar packageName = 1\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := prepareGoFunctionSource(tc.src); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunGoWithDriverUsesMultiFileCopyIn(t *testing.T) {
	var seen map[string][]byte
	runner := NewRunner(fakeExecutor(func(_ context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if len(cmd.GetCopyOutCached()) > 0 {
			seen = make(map[string][]byte, len(cmd.GetCopyIn()))
			for k, f := range cmd.GetCopyIn() {
				seen[k] = f.GetMemory().GetContent()
			}
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status: judgepb.Result_STATUS_ACCEPTED, FileIds: map[string]string{"main": "fn-id"},
			}}
			return nil
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED, Files: map[string][]byte{"stdout": []byte("42")},
		}}
		return nil
	}), "", "/usr/bin/python3")

	build, results, _, err := runner.RunGoWithDriver(t.Context(), "func ans() int { return 42 }", "package main\nfunc leetgoRun(string) (string, error) { return \"42\", nil }", []Sample{{Expected: "42"}}, time.Second, 64<<20)
	if err != nil || build.Verdict != "OK" || len(results) != 1 || results[0].Verdict != "AC" {
		t.Fatalf("build = %+v, results = %+v, err = %v", build, results, err)
	}
	if _, ok := seen["main.go"]; ok {
		t.Fatalf("function mode should not include main.go: %v", seen)
	}
	for _, name := range []string{"leetgo_main.go", "driver.go", "solution.go"} {
		if len(seen[name]) == 0 {
			t.Fatalf("missing %s in copyIn", name)
		}
	}
}
