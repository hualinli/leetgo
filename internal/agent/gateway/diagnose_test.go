package gateway

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type fakeDiagnoseStream struct {
	ctx    context.Context
	events []*agentv1.DiagnoseWaResponse
	err    error
	index  int
}

func (s *fakeDiagnoseStream) Recv() (*agentv1.DiagnoseWaResponse, error) {
	if s.index < len(s.events) {
		ev := s.events[s.index]
		s.index++
		return ev, nil
	}
	if s.err != nil {
		err := s.err
		s.err = nil
		return nil, err
	}
	return nil, io.EOF
}

func (s *fakeDiagnoseStream) Header() (metadata.MD, error) { return nil, nil }
func (s *fakeDiagnoseStream) Trailer() metadata.MD         { return nil }
func (s *fakeDiagnoseStream) CloseSend() error             { return nil }
func (s *fakeDiagnoseStream) Context() context.Context     { return s.ctx }
func (s *fakeDiagnoseStream) SendMsg(any) error            { return nil }
func (s *fakeDiagnoseStream) RecvMsg(any) error            { return nil }

type fakeAgentClient struct {
	agentv1.AgentServiceClient
	fn func(ctx context.Context, req *agentv1.DiagnoseWaRequest) (grpc.ServerStreamingClient[agentv1.DiagnoseWaResponse], error)
}

func (c *fakeAgentClient) DiagnoseWa(ctx context.Context, req *agentv1.DiagnoseWaRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[agentv1.DiagnoseWaResponse], error) {
	return c.fn(ctx, req)
}

type deadlineRecorder struct {
	*httptest.ResponseRecorder
}

func (r *deadlineRecorder) SetWriteDeadline(time.Time) error { return nil }

func TestDiagnoserStream(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("k", 32))
	if err != nil {
		t.Fatal(err)
	}
	owner := uuid.NewString()
	token, _, err := jwt.Sign(owner, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	auth := authservice.NewAuthService(authbiz.New(nil, nil, nil, jwt), authservice.ProxyPolicy{})
	subID := strings.Repeat("A", 26)

	serve := func(t *testing.T, client agentv1.AgentServiceClient, withAuth bool, pathID string) *httptest.ResponseRecorder {
		t.Helper()
		srv := khttp.NewServer()
		diag := NewDiagnoser(client, auth)
		srv.Route("").POST("/v1/submissions/{id}/diagnose", diag.Stream)

		req := httptest.NewRequest(http.MethodPost, "/v1/submissions/"+pathID+"/diagnose", nil)
		if withAuth {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
		srv.ServeHTTP(rec, req)
		return rec.ResponseRecorder
	}

	t.Run("requires auth token", func(t *testing.T) {
		rec := serve(t, nil, false, subID)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("returns 503 when agent client is nil", func(t *testing.T) {
		rec := serve(t, nil, true, subID)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})

	t.Run("maps preflight quota exceeded to HTTP 429 JSON", func(t *testing.T) {
		client := &fakeAgentClient{
			fn: func(ctx context.Context, _ *agentv1.DiagnoseWaRequest) (grpc.ServerStreamingClient[agentv1.DiagnoseWaResponse], error) {
				return &fakeDiagnoseStream{
					ctx: ctx,
					err: kerrors.New(429, agentv1.ErrorReason_ERROR_REASON_AGENT_QUOTA_EXCEEDED.String(), "quota exceeded"),
				}, nil
			},
		}
		rec := serve(t, client, true, subID)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("status = %d body=%s, want 429", rec.Code, rec.Body.String())
		}
	})

	t.Run("maps agent unavailable to HTTP 503", func(t *testing.T) {
		client := &fakeAgentClient{
			fn: func(context.Context, *agentv1.DiagnoseWaRequest) (grpc.ServerStreamingClient[agentv1.DiagnoseWaResponse], error) {
				return nil, status.Error(codes.Unavailable, "connection refused")
			},
		}
		rec := serve(t, client, true, subID)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})

	t.Run("streams progress, case, and result SSE frames", func(t *testing.T) {
		var gotUser, gotSub string
		client := &fakeAgentClient{
			fn: func(ctx context.Context, req *agentv1.DiagnoseWaRequest) (grpc.ServerStreamingClient[agentv1.DiagnoseWaResponse], error) {
				gotUser = req.GetUserId()
				gotSub = req.GetSubmissionId()
				return &fakeDiagnoseStream{
					ctx: ctx,
					events: []*agentv1.DiagnoseWaResponse{
						{Event: &agentv1.DiagnoseWaResponse_Progress{Progress: &agentv1.DiagnoseProgress{Stage: "loading", Message: "开始分析"}}},
						{Event: &agentv1.DiagnoseWaResponse_CaseTrial{CaseTrial: &agentv1.CompareCaseTrial{Ordinal: 1, Valid: true, VerifiedDiff: true, Input: "2 1\n1 2\n0 1"}}},
						{Event: &agentv1.DiagnoseWaResponse_Result{Result: &agentv1.DiagnoseResult{
							SubmissionId:        subID,
							FoundCounterexample: true,
							Summary:             "右端点少算一位",
							LineStart:           10,
							LineEnd:             12,
							VerifiedCounterexample: &agentv1.VerifiedCounterexample{
								Input: "2 1\n1 2\n0 1", Expected: "3\n", Actual: "1\n",
							},
						}}},
					},
				}, nil
			},
		}
		rec := serve(t, client, true, subID)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s, want 200", rec.Code, rec.Body.String())
		}
		if gotUser != owner || gotSub != subID {
			t.Fatalf("forwarded user=%q sub=%q, want %q / %q", gotUser, gotSub, owner, subID)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
			t.Fatalf("Content-Type = %q, want text/event-stream", ct)
		}
		body := rec.Body.String()
		for _, needle := range []string{"event: progress\n", "event: case\n", "event: result\n", `"foundCounterexample":true`, `"lineStart":10`} {
			if !strings.Contains(body, needle) {
				t.Fatalf("SSE body missing %q:\n%s", needle, body)
			}
		}
	})

	t.Run("is not truncated by short Kratos HTTP server timeout", func(t *testing.T) {
		srv := khttp.NewServer(
			khttp.Timeout(50*time.Millisecond),
			khttp.Filter(PreserveRequestContext),
		)
		client := &fakeAgentClient{
			fn: func(ctx context.Context, _ *agentv1.DiagnoseWaRequest) (grpc.ServerStreamingClient[agentv1.DiagnoseWaResponse], error) {
				return &delayedDiagnoseStream{
					ctx:   ctx,
					delay: 120 * time.Millisecond,
					events: []*agentv1.DiagnoseWaResponse{
						{Event: &agentv1.DiagnoseWaResponse_Progress{Progress: &agentv1.DiagnoseProgress{Stage: "loading"}}},
						{Event: &agentv1.DiagnoseWaResponse_Result{Result: &agentv1.DiagnoseResult{SubmissionId: subID, Summary: "ok"}}},
					},
				}, nil
			},
		}
		diag := NewDiagnoser(client, auth)
		srv.Route("").POST("/v1/submissions/{id}/diagnose", diag.Stream)

		req := httptest.NewRequest(http.MethodPost, "/v1/submissions/"+subID+"/diagnose", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "event: result\n") {
			t.Fatalf("status=%d body=%s, want 200 with final result past 50ms Kratos timeout", rec.Code, rec.Body.String())
		}
	})
}

type delayedDiagnoseStream struct {
	fakeDiagnoseStream
	ctx    context.Context
	delay  time.Duration
	events []*agentv1.DiagnoseWaResponse
	index  int
}

func (s *delayedDiagnoseStream) Recv() (*agentv1.DiagnoseWaResponse, error) {
	if s.index >= len(s.events) {
		return nil, io.EOF
	}
	if s.index > 0 {
		select {
		case <-time.After(s.delay):
		case <-s.ctx.Done():
			return nil, s.ctx.Err()
		}
	}
	ev := s.events[s.index]
	s.index++
	return ev, nil
}
