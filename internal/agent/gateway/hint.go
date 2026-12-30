package gateway

import (
	"context"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Hints 是公开渐进式提示网关：在 api 校验登录用户 JWT 后代理至内部 agent 服务（I10 故障隔离）。
type Hints struct {
	agentv1.UnimplementedHintServiceServer
	client agentv1.AgentServiceClient
	auth   *authservice.AuthService
}

func NewHints(client agentv1.AgentServiceClient, auth *authservice.AuthService) *Hints {
	return &Hints{client: client, auth: auth}
}

func (g *Hints) GetProblemHints(ctx context.Context, req *agentv1.GetProblemHintsRequest) (*agentv1.GetProblemHintsResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	if g.client == nil {
		return nil, kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "progressive hints service is not configured")
	}
	resp, err := g.client.GetUserHintState(ctx, &agentv1.GetUserHintStateRequest{
		UserId: userID,
		Slug:   req.GetSlug(),
	})
	if err != nil {
		return nil, mapHintUpstreamError(err)
	}
	return &agentv1.GetProblemHintsResponse{State: resp.GetState()}, nil
}

func (g *Hints) UnlockProblemHint(ctx context.Context, req *agentv1.UnlockProblemHintRequest) (*agentv1.UnlockProblemHintResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	if g.client == nil {
		return nil, kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "progressive hints service is not configured")
	}
	resp, err := g.client.UnlockUserHint(ctx, &agentv1.UnlockUserHintRequest{
		UserId:    userID,
		Slug:      req.GetSlug(),
		Level:     req.GetLevel(),
		Language:  req.GetLanguage(),
		Mode:      req.GetMode(),
		Source:    req.GetSource(),
		ConfirmL5: req.GetConfirmL5(),
	})
	if err != nil {
		return nil, mapHintUpstreamError(err)
	}
	return &agentv1.UnlockProblemHintResponse{State: resp.GetState()}, nil
}

func (g *Hints) subject(ctx context.Context) (string, error) {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	return g.auth.Subject(ctx)
}

func mapHintUpstreamError(err error) error {
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.Unavailable, codes.DeadlineExceeded:
			return kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "渐进式提示服务暂时不可用，请稍后再试")
		}
	}
	return err
}
