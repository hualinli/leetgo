package gateway

import (
	"context"
	"errors"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Problems struct {
	v1.UnimplementedProblemServiceServer
	client v1.ProblemServiceClient
	auth   *authservice.AuthService
}

func NewProblems(client v1.ProblemServiceClient, auth *authservice.AuthService) *Problems {
	return &Problems{client: client, auth: auth}
}

func (g *Problems) GetProblem(ctx context.Context, req *v1.GetProblemRequest) (*v1.Problem, error) {
	return g.client.GetProblem(ctx, req)
}

func (g *Problems) GetAdminProblem(ctx context.Context, req *v1.GetAdminProblemRequest) (*v1.AdminProblem, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	return g.client.GetAdminProblem(ctx, req)
}

func (g *Problems) ListProblems(ctx context.Context, req *v1.ListProblemsRequest) (*v1.ListProblemsResponse, error) {
	return g.client.ListProblems(ctx, req)
}

func (g *Problems) ListAdminProblems(ctx context.Context, req *v1.ListAdminProblemsRequest) (*v1.ListAdminProblemsResponse, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	return g.client.ListAdminProblems(ctx, req)
}

func (g *Problems) CreateProblem(ctx context.Context, req *v1.CreateProblemRequest) (*v1.Problem, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	return g.client.CreateProblem(ctx, req)
}

func (g *Problems) UpdateProblem(ctx context.Context, req *v1.UpdateProblemRequest) (*v1.Problem, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	return g.client.UpdateProblem(ctx, req)
}

func (g *Problems) DeleteProblem(ctx context.Context, req *v1.DeleteProblemRequest) (*emptypb.Empty, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	return g.client.DeleteProblem(ctx, req)
}

func (g *Problems) RestoreProblem(ctx context.Context, req *v1.RestoreProblemRequest) (*emptypb.Empty, error) {
	if err := g.requireAdmin(ctx); err != nil {
		return nil, err
	}
	return g.client.RestoreProblem(ctx, req)
}

func (g *Problems) requireAdmin(ctx context.Context) error {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	err := g.auth.RequireAdmin(ctx)
	if errors.Is(err, authbiz.ErrAdminRequired) {
		return kerrors.Forbidden(v1.ErrorReason_PROBLEM_ADMIN_REQUIRED.String(), "administrator role required")
	}
	return err
}
