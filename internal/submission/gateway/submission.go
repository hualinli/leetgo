package gateway

import (
	"context"

	"github.com/go-kratos/kratos/v3/transport"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
)

type Submissions struct {
	v1.UnimplementedSubmissionServiceServer
	client v1.InternalSubmissionServiceClient
	auth   *authservice.AuthService
}

func NewSubmissions(client v1.InternalSubmissionServiceClient, auth *authservice.AuthService) *Submissions {
	return &Submissions{client: client, auth: auth}
}

func (g *Submissions) CreateSubmission(ctx context.Context, req *v1.CreateSubmissionRequest) (*v1.Submission, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	return g.client.CreateOwnedSubmission(ctx, &v1.CreateOwnedSubmissionRequest{
		UserId: userID, Slug: req.GetSlug(), Language: req.GetLanguage(), Source: req.GetSource(),
	})
}

func (g *Submissions) GetSubmission(ctx context.Context, req *v1.GetSubmissionRequest) (*v1.Submission, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	return g.client.GetOwnedSubmission(ctx, &v1.GetOwnedSubmissionRequest{UserId: userID, Id: req.GetId()})
}

func (g *Submissions) ListProblemStatuses(ctx context.Context, req *v1.ListProblemStatusesRequest) (*v1.ListProblemStatusesResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.client.ListOwnedProblemStatuses(ctx, &v1.ListOwnedProblemStatusesRequest{
		UserId: userID,
		Status: req.GetStatus(),
		Slugs:  req.GetSlugs(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListProblemStatusesResponse{Statuses: resp.GetStatuses()}, nil
}

func (g *Submissions) ListSubmissions(ctx context.Context, req *v1.ListSubmissionsRequest) (*v1.ListSubmissionsResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.client.ListOwnedSubmissions(ctx, &v1.ListOwnedSubmissionsRequest{
		UserId: userID,
		Slug:   req.GetSlug(),
		Cursor: req.GetCursor(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListSubmissionsResponse{
		Submissions: resp.GetSubmissions(),
		NextCursor:  resp.GetNextCursor(),
	}, nil
}

// subject 用于获取当前用户的 ID。
func (g *Submissions) subject(ctx context.Context) (string, error) {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	return g.auth.Subject(ctx)
}
