package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
)

var (
	ErrSubmissionNotFound            = errors.NotFound(v1.ErrorReason_ERROR_REASON_SUBMISSION_NOT_FOUND.String(), "submission not found")
	ErrSubmissionInvalidID           = errors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_ID.String(), "invalid submission ID")
	ErrSubmissionInvalidSource       = errors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_SOURCE.String(), "invalid submission source")
	ErrSubmissionUnsupportedLanguage = errors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_UNSUPPORTED_LANGUAGE.String(), "supported languages are python and go")
)

type Submission struct {
	ID               string
	Slug             string
	ProblemVersionID string
	Language         string
	Source           string
	State            string
	Verdict          string
	CreatedAt        time.Time
}

type SubmissionRepo interface {
	CreateSubmission(context.Context, uuid.UUID, Submission) (*Submission, error)
	GetOwnedSubmission(context.Context, uuid.UUID, string) (*Submission, error)
}

type SubmissionJobRepo interface {
	PublishNextSubmissionJob(context.Context, func(context.Context, string) error) (bool, error)
}

type SubmissionUsecase struct {
	repo SubmissionRepo
}

func NewSubmissionUsecase(repo SubmissionRepo) *SubmissionUsecase {
	return &SubmissionUsecase{repo: repo}
}

func (uc *SubmissionUsecase) CreateSubmission(ctx context.Context, userID uuid.UUID, submission Submission) (*Submission, error) {
	return uc.repo.CreateSubmission(ctx, userID, submission)
}

func (uc *SubmissionUsecase) GetOwnedSubmission(ctx context.Context, userID uuid.UUID, id string) (*Submission, error) {
	return uc.repo.GetOwnedSubmission(ctx, userID, id)
}
