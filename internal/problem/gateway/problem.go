package gateway

import (
	"context"
	"errors"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
)

type Problems struct {
	v1.UnimplementedProblemServiceServer
	client v1.ProblemServiceClient
	auth   *authservice.AuthService
	users  authbiz.Users
}

func NewProblems(client v1.ProblemServiceClient, auth *authservice.AuthService, users authbiz.Users) *Problems {
	return &Problems{client: client, auth: auth, users: users}
}

func (g *Problems) GetProblem(ctx context.Context, req *v1.GetProblemRequest) (*v1.Problem, error) {
	return g.client.GetProblem(ctx, req)
}

func (g *Problems) ListProblems(ctx context.Context, req *v1.ListProblemsRequest) (*v1.ListProblemsResponse, error) {
	return g.client.ListProblems(ctx, req)
}

func (g *Problems) CreateProblem(ctx context.Context, req *v1.CreateProblemRequest) (*v1.Problem, error) {
	id, err := g.auth.Subject(ctx)
	if err != nil {
		return nil, err
	}
	user, err := g.users.ByID(ctx, id)
	if errors.Is(err, authbiz.ErrNotFound) {
		return nil, authbiz.ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	if user.Role != "admin" {
		return nil, kerrors.Forbidden(v1.ErrorReason_PROBLEM_ADMIN_REQUIRED.String(), "administrator role required")
	}
	return g.client.CreateProblem(ctx, req)
}
