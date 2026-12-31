package gateway

import (
	"context"
	"errors"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
)

// HackReviews 暴露公开的 AC 后一键 LLM Hack 复核接口，经鉴权后转发至内部 agent 服务。
type HackReviews struct {
	agentv1.UnimplementedHackReviewServiceServer
	client agentv1.AgentServiceClient
	auth   *authservice.AuthService
}

func NewHackReviews(client agentv1.AgentServiceClient, auth *authservice.AuthService) *HackReviews {
	return &HackReviews{client: client, auth: auth}
}

func (g *HackReviews) ReviewAcceptedSubmission(ctx context.Context, req *agentv1.ReviewAcceptedSubmissionRequest) (*agentv1.ReviewAcceptedSubmissionResponse, error) {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	userID, err := g.auth.Subject(ctx)
	if err != nil {
		return nil, err
	}
	if !submissionIDPattern.MatchString(req.GetSubmissionId()) {
		return nil, kerrors.BadRequest(submissionv1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_ID.String(), "invalid submission ID")
	}
	if g.client == nil {
		return nil, kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "hack review service unavailable")
	}
	resp, err := g.client.HackReviewSubmission(ctx, &agentv1.HackReviewSubmissionRequest{
		UserId:       userID,
		SubmissionId: req.GetSubmissionId(),
	})
	if err != nil {
		return nil, mapAgentError(err)
	}
	return &agentv1.ReviewAcceptedSubmissionResponse{Result: resp.GetResult()}, nil
}

// HackCandidates 暴露管理员 Hack 候选用例池接口，校验 admin 权限后转发至 core 内部契约。
type HackCandidates struct {
	agentv1.UnimplementedHackCandidateServiceServer
	core agentv1.InternalAgentCoreServiceClient
	auth *authservice.AuthService
}

func NewHackCandidates(core agentv1.InternalAgentCoreServiceClient, auth *authservice.AuthService) *HackCandidates {
	return &HackCandidates{core: core, auth: auth}
}

func (g *HackCandidates) ListHackCandidates(ctx context.Context, req *agentv1.ListHackCandidatesRequest) (*agentv1.ListHackCandidatesResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	resp, err := g.core.ListAdminHackCandidates(ctx, &agentv1.ListAdminHackCandidatesRequest{
		Status: req.GetStatus(),
		Limit:  req.GetLimit(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.ListHackCandidatesResponse{Candidates: resp.GetCandidates()}, nil
}

func (g *HackCandidates) AdoptHackCandidate(ctx context.Context, req *agentv1.AdoptHackCandidateRequest) (*agentv1.AdoptHackCandidateResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	resp, err := g.core.AdoptAdminHackCandidate(ctx, &agentv1.AdoptAdminHackCandidateRequest{
		Id: req.GetId(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.AdoptHackCandidateResponse{
		Candidate:         resp.GetCandidate(),
		NewProblemVersion: resp.GetNewProblemVersion(),
	}, nil
}

func (g *HackCandidates) DismissHackCandidate(ctx context.Context, req *agentv1.DismissHackCandidateRequest) (*agentv1.DismissHackCandidateResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	resp, err := g.core.DismissAdminHackCandidate(ctx, &agentv1.DismissAdminHackCandidateRequest{
		Id: req.GetId(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.DismissHackCandidateResponse{Candidate: resp.GetCandidate()}, nil
}

func (g *HackCandidates) requireAdmin(ctx context.Context) error {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	err := g.auth.RequireAdmin(ctx)
	if errors.Is(err, authbiz.ErrAdminRequired) {
		return kerrors.Forbidden(agentv1.ErrorReason_ERROR_REASON_AGENT_ADMIN_REQUIRED.String(), "administrator role required")
	}
	return err
}
