package gateway

import (
	"context"
	"errors"
	"strings"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Problems struct {
	v1.UnimplementedProblemServiceServer
	client   v1.ProblemServiceClient
	internal v1.InternalProblemServiceClient
	auth     *authservice.AuthService
}

func NewProblems(client v1.ProblemServiceClient, internal v1.InternalProblemServiceClient, auth *authservice.AuthService) *Problems {
	return &Problems{client: client, internal: internal, auth: auth}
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

func (g *Problems) ListFavoriteProblems(ctx context.Context, _ *v1.ListFavoriteProblemsRequest) (*v1.ListFavoriteProblemsResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.internal.ListOwnedFavoriteProblems(ctx, &v1.ListOwnedFavoriteProblemsRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	return &v1.ListFavoriteProblemsResponse{Problems: resp.GetProblems()}, nil
}

func (g *Problems) FavoriteProblem(ctx context.Context, req *v1.FavoriteProblemRequest) (*emptypb.Empty, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	return g.internal.AddOwnedFavoriteProblem(ctx, &v1.AddOwnedFavoriteProblemRequest{
		UserId: userID,
		Slug:   req.GetSlug(),
	})
}

func (g *Problems) UnfavoriteProblem(ctx context.Context, req *v1.UnfavoriteProblemRequest) (*emptypb.Empty, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	return g.internal.RemoveOwnedFavoriteProblem(ctx, &v1.RemoveOwnedFavoriteProblemRequest{
		UserId: userID,
		Slug:   req.GetSlug(),
	})
}

func (g *Problems) ListHot100Problems(ctx context.Context, req *v1.ListHot100ProblemsRequest) (*v1.ListHot100ProblemsResponse, error) {
	return g.client.ListHot100Problems(ctx, req)
}

func (g *Problems) PickRandomProblem(ctx context.Context, req *v1.PickRandomProblemRequest) (*v1.PickRandomProblemResponse, error) {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	var userID string
	if hasAuthHeader(ctx) {
		uid, err := g.auth.Subject(ctx)
		if err != nil {
			return nil, err
		}
		userID = uid
	}
	resp, err := g.internal.PickOwnedRandomProblem(ctx, &v1.PickOwnedRandomProblemRequest{
		UserId:        userID,
		Difficulty:    req.GetDifficulty(),
		Tag:           req.GetTag(),
		ExcludeSolved: req.GetExcludeSolved(),
		ExcludeSlug:   req.GetExcludeSlug(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.PickRandomProblemResponse{
		Slug:              resp.GetSlug(),
		Title:             resp.GetTitle(),
		Difficulty:        resp.GetDifficulty(),
		No:                resp.GetNo(),
		AllSolvedFallback: resp.GetAllSolvedFallback(),
	}, nil
}

func (g *Problems) GetProblemNote(ctx context.Context, req *v1.GetProblemNoteRequest) (*v1.GetProblemNoteResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.internal.GetOwnedProblemNote(ctx, &v1.GetOwnedProblemNoteRequest{
		UserId: userID,
		Slug:   req.GetSlug(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.GetProblemNoteResponse{Note: resp.GetNote()}, nil
}

func (g *Problems) UpsertProblemNote(ctx context.Context, req *v1.UpsertProblemNoteRequest) (*v1.UpsertProblemNoteResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.internal.UpsertOwnedProblemNote(ctx, &v1.UpsertOwnedProblemNoteRequest{
		UserId:  userID,
		Slug:    req.GetSlug(),
		Content: req.GetContent(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.UpsertProblemNoteResponse{Note: resp.GetNote()}, nil
}

func hasAuthHeader(ctx context.Context) bool {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return false
	}
	return strings.TrimSpace(tr.RequestHeader().Get("Authorization")) != ""
}

func (g *Problems) subject(ctx context.Context) (string, error) {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	return g.auth.Subject(ctx)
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
