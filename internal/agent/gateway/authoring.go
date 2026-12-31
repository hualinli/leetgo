package gateway

import (
	"context"
	"errors"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
)

// Authoring 是公开的管理员 AI 出题网关：在 api 进程校验 admin 权限后转发至 core 内部契约。
type Authoring struct {
	agentv1.UnimplementedAuthoringServiceServer
	client agentv1.InternalAuthoringServiceClient
	auth   *authservice.AuthService
}

func NewAuthoring(client agentv1.InternalAuthoringServiceClient, auth *authservice.AuthService) *Authoring {
	return &Authoring{client: client, auth: auth}
}

func (g *Authoring) CreateAuthoringJob(ctx context.Context, req *agentv1.CreateAuthoringJobRequest) (*agentv1.CreateAuthoringJobResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	subject, err := g.auth.Subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.client.CreateAdminAuthoringJob(ctx, &agentv1.CreateAdminAuthoringJobRequest{
		CreatedBy:          subject,
		Prompt:             req.GetPrompt(),
		Difficulty:         req.GetDifficulty(),
		Tags:               req.GetTags(),
		ExtraNotes:         req.GetExtraNotes(),
		GenerationMode:     req.GetGenerationMode(),
		DualMode:           req.GetDualMode(),
		EnableMutationTest: req.GetEnableMutationTest(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.CreateAuthoringJobResponse{Job: resp.GetJob()}, nil
}

func (g *Authoring) ListAuthoringJobs(ctx context.Context, req *agentv1.ListAuthoringJobsRequest) (*agentv1.ListAuthoringJobsResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	resp, err := g.client.ListAdminAuthoringJobs(ctx, &agentv1.ListAdminAuthoringJobsRequest{
		Status: req.GetStatus(),
		Limit:  req.GetLimit(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.ListAuthoringJobsResponse{Jobs: resp.GetJobs()}, nil
}

func (g *Authoring) GetAuthoringJob(ctx context.Context, req *agentv1.GetAuthoringJobRequest) (*agentv1.GetAuthoringJobResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	resp, err := g.client.GetAdminAuthoringJob(ctx, &agentv1.GetAdminAuthoringJobRequest{
		Id: req.GetId(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.GetAuthoringJobResponse{Job: resp.GetJob()}, nil
}

func (g *Authoring) PublishAuthoringJob(ctx context.Context, req *agentv1.PublishAuthoringJobRequest) (*agentv1.PublishAuthoringJobResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	resp, err := g.client.PublishAdminAuthoringJob(ctx, &agentv1.PublishAdminAuthoringJobRequest{
		Id:   req.GetId(),
		Slug: req.GetSlug(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.PublishAuthoringJobResponse{
		Job:     resp.GetJob(),
		Problem: resp.GetProblem(),
	}, nil
}

func (g *Authoring) DiscardAuthoringJob(ctx context.Context, req *agentv1.DiscardAuthoringJobRequest) (*agentv1.DiscardAuthoringJobResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	resp, err := g.client.DiscardAdminAuthoringJob(ctx, &agentv1.DiscardAdminAuthoringJobRequest{
		Id: req.GetId(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.DiscardAuthoringJobResponse{Job: resp.GetJob()}, nil
}

func (g *Authoring) ListAuthoringPresets(ctx context.Context, req *agentv1.ListAuthoringPresetsRequest) (*agentv1.ListAuthoringPresetsResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	resp, err := g.client.ListAdminAuthoringPresets(ctx, &agentv1.ListAdminAuthoringPresetsRequest{
		Category: req.GetCategory(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.ListAuthoringPresetsResponse{Presets: resp.GetPresets()}, nil
}

func (g *Authoring) CreateAuthoringPresetBatch(ctx context.Context, req *agentv1.CreateAuthoringPresetBatchRequest) (*agentv1.CreateAuthoringPresetBatchResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	subject, err := g.auth.Subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.client.CreateAdminAuthoringPresetBatch(ctx, &agentv1.CreateAdminAuthoringPresetBatchRequest{
		CreatedBy:          subject,
		Slugs:              req.GetSlugs(),
		Category:           req.GetCategory(),
		All:                req.GetAll(),
		IncludeExisting:    req.GetIncludeExisting(),
		RetryFailedOnly:    req.GetRetryFailedOnly(),
		GenerationMode:     req.GetGenerationMode(),
		DualMode:           req.GetDualMode(),
		EnableMutationTest: req.GetEnableMutationTest(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.CreateAuthoringPresetBatchResponse{
		CreatedJobs:  resp.GetCreatedJobs(),
		SkippedSlugs: resp.GetSkippedSlugs(),
	}, nil
}

func (g *Authoring) requireAdmin(ctx context.Context) error {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	err := g.auth.RequireAdmin(ctx)
	if errors.Is(err, authbiz.ErrAdminRequired) {
		return kerrors.Forbidden(agentv1.ErrorReason_ERROR_REASON_AGENT_ADMIN_REQUIRED.String(), "administrator role required")
	}
	return err
}
