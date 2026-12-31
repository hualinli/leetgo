package gateway

import (
	"context"
	"strings"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"google.golang.org/grpc"
)

type stubHackAgentClient struct {
	agentv1.AgentServiceClient
	lastReq *agentv1.HackReviewSubmissionRequest
	resp    *agentv1.HackReviewSubmissionResponse
	err     error
}

func (c *stubHackAgentClient) HackReviewSubmission(_ context.Context, in *agentv1.HackReviewSubmissionRequest, _ ...grpc.CallOption) (*agentv1.HackReviewSubmissionResponse, error) {
	c.lastReq = in
	return c.resp, c.err
}

func TestHackReviewsGateway(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("k", 32))
	if err != nil {
		t.Fatal(err)
	}
	auth := authservice.NewAuthService(authbiz.New(nil, nil, nil, jwt), authservice.ProxyPolicy{})
	tok, _, err := jwt.Sign("user-hack", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	reply := mapHeader{}
	ctx := transport.NewServerContext(context.Background(), stubTransporter{
		req:   mapHeader{"Authorization": {"Bearer " + tok}},
		reply: reply,
	})

	const validSubID = "ABCDEFGHIJKLMNOPQRSTUVWX23"
	// agent 未配置时映射为 503，不阻塞主链路。
	gwDown := NewHackReviews(nil, auth)
	if _, err := gwDown.ReviewAcceptedSubmission(ctx, &agentv1.ReviewAcceptedSubmissionRequest{
		SubmissionId: validSubID,
	}); !kerrors.IsServiceUnavailable(err) {
		t.Fatalf("nil agent client -> %v, want 503", err)
	}
	if reply.Get("Cache-Control") != "no-store" {
		t.Fatalf("expected Cache-Control: no-store, got %q", reply.Get("Cache-Control"))
	}

	client := &stubHackAgentClient{
		resp: &agentv1.HackReviewSubmissionResponse{
			Result: &agentv1.HackReviewResult{
				SubmissionId: validSubID,
				Hacked:       true,
				Verdict:      "WA",
			},
		},
	}
	gw := NewHackReviews(client, auth)
	got, err := gw.ReviewAcceptedSubmission(ctx, &agentv1.ReviewAcceptedSubmissionRequest{
		SubmissionId: validSubID,
	})
	if err != nil {
		t.Fatalf("ReviewAcceptedSubmission: %v", err)
	}
	if !got.GetResult().GetHacked() || client.lastReq.GetUserId() != "user-hack" {
		t.Fatalf("unexpected response/request: res=%+v req=%+v", got, client.lastReq)
	}
}
