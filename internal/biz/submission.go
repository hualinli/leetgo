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
	ErrSubmissionInvalidResult       = errors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT.String(), "invalid judge result")
	ErrSubmissionInvalidStatus       = errors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_STATUS.String(), "status must be attempted or solved")
)

type UserProblemStatus struct {
	Slug      string
	Status    string
	FirstACAt *time.Time
}

type SubmissionFailedCase struct {
	Kind      string
	Ordinal   int32
	Input     string
	Expected  string
	Actual    string
	Stderr    string
	Truncated bool
}

type Submission struct {
	ID               string
	Slug             string
	ProblemVersionID string
	Language         string
	Source           string
	State            string
	Verdict          string
	CreatedAt        time.Time
	TimeMS           *int32
	MemoryKB         *int32
	PassedCases      *int32
	TotalCases       *int32
	CompileOutput    string
	FailedCase       *SubmissionFailedCase
	JudgedAt         *time.Time
}

type JudgeTask struct {
	JobID            string
	SubmissionID     string
	ProblemVersionID string
	Language         string
	Source           string
	State            string
	Mode             string
	TimeLimitMS      int32
	MemoryLimitKB    int32
}

type JudgeTestCase struct {
	Kind     string
	Ordinal  int32
	Input    string
	Expected string
}

type JudgeResult struct {
	JobID         string
	State         string
	Verdict       string
	TimeMS        *int32
	MemoryKB      *int32
	PassedCases   *int32
	TotalCases    *int32
	CompileOutput string
	FailedCase    *SubmissionFailedCase
}

type SubmissionRepo interface {
	CreateSubmission(context.Context, uuid.UUID, Submission) (*Submission, string, error)
	GetOwnedSubmission(context.Context, uuid.UUID, string) (*Submission, error)
	ListUserProblemStatuses(context.Context, uuid.UUID, string, []string) ([]UserProblemStatus, error)
	GetJudgeTask(context.Context, string) (*JudgeTask, error)
	ListProblemVersionTestCases(context.Context, string) ([]JudgeTestCase, error)
	ReportJudgeResult(context.Context, JudgeResult) (bool, error)
}

type SubmissionJobRepo interface {
	PublishSubmissionJob(context.Context, string, func(context.Context, string) error) error
	PublishNextSubmissionJob(context.Context, func(context.Context, string) error) (bool, error)
}

type SubmissionJobDispatcher interface {
	DispatchSubmissionJob(context.Context, string)
}

type SubmissionUsecase struct {
	repo       SubmissionRepo
	dispatcher SubmissionJobDispatcher
}

func NewSubmissionUsecase(repo SubmissionRepo, dispatcher SubmissionJobDispatcher) *SubmissionUsecase {
	return &SubmissionUsecase{repo: repo, dispatcher: dispatcher}
}

func (uc *SubmissionUsecase) CreateSubmission(ctx context.Context, userID uuid.UUID, submission Submission) (*Submission, error) {
	created, jobID, err := uc.repo.CreateSubmission(ctx, userID, submission)
	if err != nil {
		return nil, err
	}
	uc.dispatcher.DispatchSubmissionJob(ctx, jobID)
	return created, nil
}

func (uc *SubmissionUsecase) GetOwnedSubmission(ctx context.Context, userID uuid.UUID, id string) (*Submission, error) {
	return uc.repo.GetOwnedSubmission(ctx, userID, id)
}

func (uc *SubmissionUsecase) ListUserProblemStatuses(ctx context.Context, userID uuid.UUID, status string, slugs []string) ([]UserProblemStatus, error) {
	return uc.repo.ListUserProblemStatuses(ctx, userID, status, slugs)
}

func (uc *SubmissionUsecase) GetJudgeTask(ctx context.Context, jobID string) (*JudgeTask, error) {
	return uc.repo.GetJudgeTask(ctx, jobID)
}

func (uc *SubmissionUsecase) ListProblemVersionTestCases(ctx context.Context, versionID string) ([]JudgeTestCase, error) {
	return uc.repo.ListProblemVersionTestCases(ctx, versionID)
}

func (uc *SubmissionUsecase) ReportJudgeResult(ctx context.Context, result JudgeResult) (bool, error) {
	return uc.repo.ReportJudgeResult(ctx, result)
}
