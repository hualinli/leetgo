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
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			source, lang, stdin, err := validateRunRequest(tc.req)
			if err != nil || source != tc.req.GetSource() || lang != tc.req.GetLanguage() || stdin != tc.req.GetStdin() {
				t.Fatalf("validateRunRequest = (%q, %q, %q, %v)", source, lang, stdin, err)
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
		{name: "oversized stdin", req: &v1.RunSampleRequest{Source: "print(1)", Stdin: strings.Repeat("x", maxRunStdinBytes+1)}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
		{name: "nul stdin", req: &v1.RunSampleRequest{Source: "print(1)", Stdin: "1\x002"}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
		{name: "stdin with slug", req: &v1.RunSampleRequest{Source: "print(1)", Slug: "two-sum", Stdin: "1 2"}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
		{name: "stdin with sample number", req: &v1.RunSampleRequest{Source: "print(1)", SampleNumber: 1, Stdin: "1 2"}, reason: v1.ErrorReason_RUN_INVALID_SAMPLE},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := validateRunRequest(tc.req)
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
	goRes, err := runs.runGoFree(t.Context(), "package main\n", "go-custom\n")
	if err != nil || goRes.GetVerdict() != "OK" || goRes.GetStdout() != "ok\n" {
		t.Fatalf("go custom stdin = %+v, %v", goRes, err)
	}
	if len(stdins) != 2 || stdins[0] != "py-custom\n" || stdins[1] != "go-custom\n" {
		t.Fatalf("forwarded stdins = %q", stdins)
	}
}
