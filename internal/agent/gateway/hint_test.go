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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeHintAgentClient struct {
	agentv1.AgentServiceClient
	lastGet    *agentv1.GetUserHintStateRequest
	lastUnlock *agentv1.UnlockUserHintRequest
	err        error
}

func (f *fakeHintAgentClient) GetUserHintState(_ context.Context, req *agentv1.GetUserHintStateRequest, _ ...grpc.CallOption) (*agentv1.GetUserHintStateResponse, error) {
	f.lastGet = req
	if f.err != nil {
		return nil, f.err
	}
	return &agentv1.GetUserHintStateResponse{State: &agentv1.ProblemHintState{Slug: req.GetSlug(), UnlockedLevel: 1}}, nil
}

func (f *fakeHintAgentClient) UnlockUserHint(_ context.Context, req *agentv1.UnlockUserHintRequest, _ ...grpc.CallOption) (*agentv1.UnlockUserHintResponse, error) {
	f.lastUnlock = req
	if f.err != nil {
		return nil, f.err
	}
	return &agentv1.UnlockUserHintResponse{State: &agentv1.ProblemHintState{Slug: req.GetSlug(), UnlockedLevel: req.GetLevel()}}, nil
}

func TestHintsGatewayAuthIsolationAndForwarding(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("h", 32))
	if err != nil {
		t.Fatal(err)
	}
	auth := authservice.NewAuthService(authbiz.New(nil, nil, nil, jwt), authservice.ProxyPolicy{})
	withAuth := func(sub string) (context.Context, mapHeader) {
		tok, _, err := jwt.Sign(sub, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		reply := mapHeader{}
		return transport.NewServerContext(context.Background(), stubTransporter{
			req:   mapHeader{"Authorization": {"Bearer " + tok}},
			reply: reply,
		}), reply
	}

	// 1. 匿名拒绝
	gwNil := NewHints(nil, auth)
	if _, err := gwNil.GetProblemHints(context.Background(), &agentv1.GetProblemHintsRequest{Slug: "two-sum"}); err == nil {
		t.Fatal("expected unauthenticated error")
	}

	// 2. agent 未配置返回 503 AGENT_UNAVAILABLE
	userCtx, reply := withAuth("user-1")
	if _, err := gwNil.GetProblemHints(userCtx, &agentv1.GetProblemHintsRequest{Slug: "two-sum"}); err == nil {
		t.Fatal("expected 503 when agent client is nil")
	} else if ke := kerrors.FromError(err); ke.Code != 503 || ke.Reason != agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String() {
		t.Fatalf("unexpected error: %+v", ke)
	}
	if reply.Get("Cache-Control") != "no-store" {
		t.Fatalf("expected Cache-Control: no-store, got %q", reply.Get("Cache-Control"))
	}

	// 3. agent 瞬断映射为 503
	downClient := &fakeHintAgentClient{err: status.Error(codes.Unavailable, "dial failed")}
	if _, err := NewHints(downClient, auth).UnlockProblemHint(userCtx, &agentv1.UnlockProblemHintRequest{Slug: "two-sum", Level: 1}); err == nil {
		t.Fatal("expected 503 on upstream unavailable")
	} else if ke := kerrors.FromError(err); ke.Code != 503 {
		t.Fatalf("expected 503, got %+v", ke)
	}

	// 4. 正常转发并注入 JWT user_id
	okClient := &fakeHintAgentClient{}
	gw := NewHints(okClient, auth)
	got, err := gw.UnlockProblemHint(userCtx, &agentv1.UnlockProblemHintRequest{Slug: "two-sum", Level: 2})
	if err != nil || got.GetState().GetUnlockedLevel() != 2 || okClient.lastUnlock.GetUserId() != "user-1" {
		t.Fatalf("unexpected unlock response: %+v, err=%v", got, err)
	}
}
