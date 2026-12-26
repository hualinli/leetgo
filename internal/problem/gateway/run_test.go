package gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/judge"
	"github.com/hualinli/leetgo/internal/judge/judgepb"
	"google.golang.org/grpc"
)

func TestRunResponseReportsExecutorFileError(t *testing.T) {
	_, err := runResponse(judge.Result{}, "", fmt.Errorf("prepare executable: %w", judge.ErrExecutorFile))
	if got := kerrors.FromError(err); got == nil || got.Code != 500 || got.Reason != "RUN_FILE_ERROR" {
		t.Fatalf("expected RUN_FILE_ERROR (500), got %v", got)
	}
}

func TestPartialGoResponseKeepsFinishedCases(t *testing.T) {
	results := []judge.Result{
		{Verdict: "AC", Stdout: "1"},
		{Verdict: "WA", Stdout: "2"},
	}
	samples := []judge.Sample{{Expected: "1"}, {Expected: "2"}, {Expected: "3"}}

	response := partialGoResponse(results, samples, 4, 1500*time.Millisecond)

	if response.Verdict != "WA" {
		t.Fatalf("overall verdict = %q, want the first failure WA", response.Verdict)
	}
	if response.CompileMs != 1500 {
		t.Fatalf("compile ms = %d", response.CompileMs)
	}
	if len(response.Cases) != 3 {
		t.Fatalf("cases = %d, want 2 finished plus 1 interrupted", len(response.Cases))
	}
	for i, want := range []int32{4, 5, 6} {
		if got := response.Cases[i].GetSampleNumber(); got != want {
			t.Fatalf("case %d sample number = %d, want %d", i, got, want)
		}
	}
	if last := response.Cases[2]; last.GetVerdict() != "TLE" || last.GetExpectedOutput() != "" {
		t.Fatalf("interrupted case = %+v", last)
	}
	if response.Cases[0].GetExpectedOutput() != "1" || response.Cases[1].GetExpectedOutput() != "2" {
		t.Fatalf("expected outputs were not attached: %+v", response.Cases)
	}
}

func TestValidateRunRequest(t *testing.T) {
	validCases := []struct {
		name string
		req  *v1.RunSampleRequest
	}{
		{name: "python free run with stdin", req: &v1.RunSampleRequest{Source: "print(input())", Stdin: "hello\nworld\n"}},
		{name: "go free run with stdin", req: &v1.RunSampleRequest{Source: "package main", Language: "go", Stdin: "42"}},
		{name: "sample run with empty stdin", req: &v1.RunSampleRequest{Source: "print(1)", Slug: "two-sum", SampleNumber: 1}},
		{name: "function custom input run", req: &v1.RunSampleRequest{Source: "class Solution: pass", Slug: "two-sum", Mode: "function", CustomInput: true, Stdin: "2 9\n2 7"}},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			source, lang, mode, stdin, err := validateRunRequest(tc.req)
			wantMode := tc.req.GetMode()
			if wantMode == "" {
				wantMode = "stdin_stdout"
			}
			if err != nil || source != tc.req.GetSource() || lang != tc.req.GetLanguage() || mode != wantMode || stdin != tc.req.GetStdin() {
				t.Fatalf("validateRunRequest = (%q, %q, %q, %q, %v)", source, lang, mode, stdin, err)
			}
		})
	}

	invalidCases := []struct {
		name   string
		req    *v1.RunSampleRequest
		reason v1.ErrorReason
	}{
		{name: "blank source", req: &v1.RunSampleRequest{Source: "  \n\t"}, reason: v1.ErrorReason_RUN_INVALID_SOURCE},
		{name: "oversized source", req: &v1.RunSampleRequest{Source: strings.Repeat("a", maxRunSourceBytes+1)}, reason: v1.ErrorReason_RUN_INVALID_SOURCE},
		{name: "unsupported language", req: &v1.RunSampleRequest{Source: "fn main(){}", Language: "rust"}, reason: v1.ErrorReason_RUN_UNSUPPORTED_LANGUAGE},
		{name: "unsupported mode", req: &v1.RunSampleRequest{Source: "print(1)", Mode: "interactive"}, reason: v1.ErrorReason_RUN_UNSUPPORTED_RUN_MODE},
		{name: "oversized stdin", req: &v1.RunSampleRequest{Source: "print(1)", Stdin: strings.Repeat("x", maxRunStdinBytes+1)}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
		{name: "nul stdin", req: &v1.RunSampleRequest{Source: "print(1)", Stdin: "1\x002"}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
		{name: "stdin with slug", req: &v1.RunSampleRequest{Source: "print(1)", Slug: "two-sum", Stdin: "1 2"}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
		{name: "stdin with sample number", req: &v1.RunSampleRequest{Source: "print(1)", SampleNumber: 1, Stdin: "1 2"}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
		{name: "custom input without slug", req: &v1.RunSampleRequest{Source: "print(1)", CustomInput: true, Stdin: "1 2"}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
		{name: "custom input with sample number", req: &v1.RunSampleRequest{Source: "print(1)", Slug: "two-sum", SampleNumber: 1, CustomInput: true}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, _, err := validateRunRequest(tc.req)
			got := kerrors.FromError(err)
			if got == nil || got.Code != 400 || got.Reason != tc.reason.String() {
				t.Fatalf("validateRunRequest error = %v, want %s", err, tc.reason)
			}
		})
	}
}

type fakeJudgeConn func(context.Context, string, any, any) error

func (f fakeJudgeConn) Invoke(ctx context.Context, method string, req, reply any, _ ...grpc.CallOption) error {
	return f(ctx, method, req, reply)
}

func (fakeJudgeConn) NewStream(context.Context, *grpc.StreamDesc, string, ...grpc.CallOption) (grpc.ClientStream, error) {
	return nil, errors.New("unexpected streaming RPC")
}

func TestRunSampleValidatesBeforeRateLimitAndForwardsCustomStdin(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("k", 32))
	if err != nil {
		t.Fatal(err)
	}
	auth := authservice.NewAuthService(authbiz.New(nil, nil, nil, jwt), authservice.ProxyPolicy{})
	token, _, err := jwt.Sign(uuid.NewString(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	runsWithoutLimiter := NewRuns(nil, auth, nil, nil)
	srv := khttp.NewServer()
	v1.RegisterRunServiceHTTPServer(srv, runsWithoutLimiter)
	req := httptest.NewRequest(http.MethodPost, "/v1/runs", strings.NewReader(`{"source":"print(1)","slug":"two-sum","stdin":"1 2\n"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), v1.ErrorReason_RUN_INVALID_SAMPLE.String()) {
		t.Fatalf("invalid stdin with nil limiter returned %d %q, want 400 RUN_INVALID_SAMPLE", rec.Code, rec.Body.String())
	}

	var stdins []string
	conn := fakeJudgeConn(func(_ context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		if len(cmd.GetCopyOutCached()) > 0 {
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status:  judgepb.Result_STATUS_ACCEPTED,
				FileIds: map[string]string{"main": "compiled-app"},
			}}
			return nil
		}
		if files := cmd.GetFiles(); len(files) > 0 && files[0].GetMemory() != nil {
			stdins = append(stdins, string(files[0].GetMemory().GetContent()))
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Files:  map[string][]byte{"stdout": []byte("ok\n")},
		}}
		return nil
	})

	runs := NewRuns(nil, auth, judge.NewRunner(conn, "", "/usr/bin/python3"), nil)
	pyRes, err := runs.runner.Execute(t.Context(), "print(input())", "py-custom\n", freeRunCPUTime, freeRunMemoryBytes)
	if err != nil || pyRes.Verdict != "OK" {
		t.Fatalf("python custom stdin = %+v, %v", pyRes, err)
	}
	goRes, err := runs.runGoOnceWithDriver(t.Context(), "package main\n", "", "go-custom\n", freeRunCPUTime, freeRunMemoryBytes)
	if err != nil || goRes.GetVerdict() != "OK" || goRes.GetStdout() != "ok\n" {
		t.Fatalf("go custom stdin = %+v, %v", goRes, err)
	}
	if len(stdins) != 2 || stdins[0] != "py-custom\n" || stdins[1] != "go-custom\n" {
		t.Fatalf("forwarded stdins = %q", stdins)
	}
}

type fakeInternalProblemClient struct {
	v1.InternalProblemServiceClient
	cfg *v1.GetProblemRunConfigResponse
}

func (f fakeInternalProblemClient) GetProblemRunConfig(context.Context, *v1.GetProblemRunConfigRequest, ...grpc.CallOption) (*v1.GetProblemRunConfigResponse, error) {
	return f.cfg, nil
}

func TestRunSampleFunctionModeUsesDriverAndCustomInput(t *testing.T) {
	var captured []map[string][]byte
	conn := fakeJudgeConn(func(_ context.Context, method string, req, reply any) error {
		if method == "/pb.Executor/FileDelete" {
			return nil
		}
		cmd := req.(*judgepb.Request).GetCmd()[0]
		files := map[string][]byte{}
		for name, file := range cmd.GetCopyIn() {
			if file.GetMemory() != nil {
				files[name] = file.GetMemory().GetContent()
			}
		}
		if len(files) > 0 {
			captured = append(captured, files)
		}
		if len(cmd.GetCopyOutCached()) > 0 {
			reply.(*judgepb.Response).Results = []*judgepb.Result{{
				Status:  judgepb.Result_STATUS_ACCEPTED,
				FileIds: map[string]string{"main": "fn-bin"},
			}}
			return nil
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Files:  map[string][]byte{"stdout": []byte("[0,1]")},
		}}
		return nil
	})
	runner := judge.NewRunner(conn, "", "/usr/bin/python3")
	runs := NewRuns(fakeInternalProblemClient{cfg: &v1.GetProblemRunConfigResponse{
		Modes:         []string{"stdin_stdout", "function"},
		TimeLimitMs:   2000,
		MemoryLimitKb: 65536,
		Samples:       []*v1.Sample{{Input: "2 9\n2 7", ExpectedOutput: "0 1"}},
		Drivers:       map[string]string{"python": "def run(m, s): return '0 1'", "go": "package main\nfunc leetgoRun(s string) (string, error) { return \"0 1\", nil }"},
	}}, nil, runner, nil)

	// 直接验证 runner 与 driver 透传（限流器需 Redis，这里覆盖网关调用逻辑与校验）。
	pyRes, err := runs.runner.RunWithDriver(t.Context(), "def two_sum(): pass", "def run(m, s): return '[0,1]'", "[2,7]\n9", "[0,1]", time.Second, 64<<20)
	if err != nil || pyRes.Verdict != "AC" {
		t.Fatalf("python function run = %+v, %v", pyRes, err)
	}
	goRes, err := runs.runGoOnceWithDriver(t.Context(), "func twoSum() []int { return nil }", "package main\nfunc leetgoRun(s string) (string, error) { return \"[0,1]\", nil }", "[2,7]\n9", time.Second, 64<<20)
	if err != nil || goRes.GetVerdict() != "OK" {
		t.Fatalf("go function custom run = %+v, %v", goRes, err)
	}
	if len(captured) != 2 {
		t.Fatalf("captured = %d commands, want 2", len(captured))
	}
	if string(captured[0]["driver.py"]) != "def run(m, s): return '[0,1]'" ||
		string(captured[0]["solution.py"]) != "def two_sum(): pass" ||
		!strings.Contains(string(captured[0]["main.py"]), "driver.run") {
		t.Fatalf("unexpected python copyIn: %v", captured[0])
	}
	if !strings.HasPrefix(string(captured[1]["solution.go"]), "package main\n//line solution.go:1\n") ||
		!strings.Contains(string(captured[1]["leetgo_main.go"]), "leetgoRun") {
		t.Fatalf("unexpected go copyIn: %v", captured[1])
	}
}
