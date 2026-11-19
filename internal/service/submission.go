package service

import (
	"context"
	"regexp"

	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var submissionIDPattern = regexp.MustCompile(`^[A-Z2-7]{26}$`)

type SubmissionService struct {
	v1.UnimplementedInternalSubmissionServiceServer
	usecase *biz.SubmissionUsecase
}

func NewSubmissionService(usecase *biz.SubmissionUsecase) *SubmissionService {
	return &SubmissionService{usecase: usecase}
}

func (s *SubmissionService) CreateOwnedSubmission(ctx context.Context, req *v1.CreateOwnedSubmissionRequest) (*v1.Submission, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	submission, err := convertSubmission(req)
	if err != nil {
		return nil, err
	}
	created, err := s.usecase.CreateSubmission(ctx, userID, submission)
	if err != nil {
		return nil, err
	}
	return &v1.Submission{
		Id: created.ID, Slug: created.Slug, ProblemVersionId: created.ProblemVersionID, Language: created.Language,
		Source: created.Source, State: created.State, Verdict: created.Verdict, CreatedAt: timestamppb.New(created.CreatedAt),
	}, nil
}

func (s *SubmissionService) GetOwnedSubmission(ctx context.Context, req *v1.GetOwnedSubmissionRequest) (*v1.Submission, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	id := req.GetId()
	if !submissionIDPattern.MatchString(id) {
		return nil, biz.ErrSubmissionInvalidID
	}
	submission, err := s.usecase.GetOwnedSubmission(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return &v1.Submission{
		Id: submission.ID, Slug: submission.Slug, ProblemVersionId: submission.ProblemVersionID, Language: submission.Language,
		Source: submission.Source, State: submission.State, Verdict: submission.Verdict, CreatedAt: timestamppb.New(submission.CreatedAt),
	}, nil
}

func convertSubmission(req *v1.CreateOwnedSubmissionRequest) (biz.Submission, error) {
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return biz.Submission{}, biz.ErrProblemInvalidSlug
	}
	language := req.GetLanguage()
	if language != "go" && language != "python" {
		return biz.Submission{}, biz.ErrSubmissionUnsupportedLanguage
	}
	source := req.GetSource()
	if len(source) > 64<<10 || !validProblemText(source) {
		return biz.Submission{}, biz.ErrSubmissionInvalidSource
	}
	return biz.Submission{Slug: slug, Language: language, Source: source}, nil
}
