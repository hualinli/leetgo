package gateway

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
)

const maxSubmissionSourceBytes = 64 << 10

var (
	problemSlugPattern         = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	submissionRequestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

type Submissions struct {
	v1.UnimplementedSubmissionServiceServer
	client v1.InternalSubmissionServiceClient
	auth   *authservice.AuthService
	guard  SubmitGuard
}

func NewSubmissions(client v1.InternalSubmissionServiceClient, auth *authservice.AuthService, guard SubmitGuard) *Submissions {
	return &Submissions{client: client, auth: auth, guard: guard}
}

func (g *Submissions) CreateSubmission(ctx context.Context, req *v1.CreateSubmissionRequest) (*v1.Submission, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	mode, err := validateCreateSubmission(req)
	if err != nil {
		return nil, err
	}
	var lease SubmitLease
	if g.guard != nil {
		lease, err = g.guard.Acquire(ctx, userID, req.GetSlug(), mode, req.GetLanguage(), req.GetSource(), req.GetRequestId())
		if err != nil {
			log.Warn("check submission guard", "err", err)
			return nil, kerrors.ServiceUnavailable(v1.ErrorReason_ERROR_REASON_SUBMISSION_LIMIT_UNAVAILABLE.String(), "submission rate limit unavailable")
		}
		switch lease.Rejected {
		case RejectDuplicate:
			setRetryAfter(ctx, lease.RetryAfter)
			return nil, kerrors.New(429, v1.ErrorReason_ERROR_REASON_SUBMISSION_DUPLICATE.String(), "相同代码刚刚已提交，请稍后再试")
		case RejectRateLimited:
			setRetryAfter(ctx, lease.RetryAfter)
			return nil, kerrors.New(429, v1.ErrorReason_ERROR_REASON_SUBMISSION_RATE_LIMITED.String(), "提交过于频繁，请稍后再试")
		}
	}
	created, err := g.client.CreateOwnedSubmission(ctx, &v1.CreateOwnedSubmissionRequest{
		UserId: userID, Slug: req.GetSlug(), Mode: mode, Language: req.GetLanguage(), Source: req.GetSource(), RequestId: req.GetRequestId(),
	})
	if err != nil {
		releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		if releaseErr := lease.ReleaseDebounce(releaseCtx); releaseErr != nil {
			log.Warn("release submission debounce after create failure", "err", releaseErr)
		}
		if ke := kerrors.FromError(err); ke != nil && ke.Code >= 400 && ke.Code < 500 && ke.Code != 409 {
			if releaseErr := lease.ReleaseRequestID(releaseCtx); releaseErr != nil {
				log.Warn("release submission request ID after create rejection", "err", releaseErr)
			}
		}
		return nil, err
	}
	return created, nil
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

func (g *Submissions) ListRecentPracticedProblems(ctx context.Context, req *v1.ListRecentPracticedProblemsRequest) (*v1.ListRecentPracticedProblemsResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.client.ListOwnedRecentPracticedProblems(ctx, &v1.ListOwnedRecentPracticedProblemsRequest{
		UserId: userID,
		Limit:  req.GetLimit(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListRecentPracticedProblemsResponse{Problems: resp.GetProblems()}, nil
}

func (g *Submissions) GetPracticeStats(ctx context.Context, req *v1.GetPracticeStatsRequest) (*v1.GetPracticeStatsResponse, error) {
	userID, err := g.subject(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := g.client.GetOwnedPracticeStats(ctx, &v1.GetOwnedPracticeStatsRequest{
		UserId:          userID,
		Days:            req.GetDays(),
		TzOffsetMinutes: req.GetTzOffsetMinutes(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.GetPracticeStatsResponse{Stats: resp.GetStats()}, nil
}

// subject 用于获取当前用户的 ID。
func (g *Submissions) subject(ctx context.Context) (string, error) {
	if tr, ok := transport.FromServerContext(ctx); ok && tr.Kind() == transport.KindHTTP {
		tr.ReplyHeader().Set("Cache-Control", "no-store")
	}
	return g.auth.Subject(ctx)
}

func validateCreateSubmission(req *v1.CreateSubmissionRequest) (string, error) {
	slug := req.GetSlug()
	if len(slug) > 64 || !problemSlugPattern.MatchString(slug) {
		return "", kerrors.BadRequest(problemv1.ErrorReason_PROBLEM_INVALID_SLUG.String(), "invalid problem slug")
	}
	mode := req.GetMode()
	if mode == "" {
		mode = "stdin_stdout"
	}
	if mode != "stdin_stdout" && mode != "function" {
		return "", kerrors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_UNSUPPORTED_MODE.String(), "unsupported submission mode")
	}
	language := req.GetLanguage()
	if language != "go" && language != "python" {
		return "", kerrors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_UNSUPPORTED_LANGUAGE.String(), "supported languages are python and go")
	}
	source := req.GetSource()
	if len(source) > maxSubmissionSourceBytes || strings.TrimSpace(source) == "" || strings.ContainsRune(source, 0) {
		return "", kerrors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_SOURCE.String(), "invalid submission source")
	}
	if requestID := req.GetRequestId(); requestID != "" && !submissionRequestIDPattern.MatchString(requestID) {
		return "", kerrors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_REQUEST_ID.String(), "invalid submission request ID")
	}
	return mode, nil
}

func setRetryAfter(ctx context.Context, d time.Duration) {
	tr, ok := transport.FromServerContext(ctx)
	if !ok || tr.Kind() != transport.KindHTTP {
		return
	}
	seconds := (d + time.Second - 1) / time.Second
	if seconds < 1 {
		seconds = 1
	}
	tr.ReplyHeader().Set("Retry-After", strconv.FormatInt(int64(seconds), 10))
}
