package biz

import (
	"context"
	"log/slog"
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
	ErrSubmissionInvalidCursor       = errors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_CURSOR.String(), "invalid submission cursor")
	ErrSubmissionInvalidRequestID    = errors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_REQUEST_ID.String(), "invalid submission request ID")
	ErrSubmissionRequestIDConflict   = errors.Conflict(v1.ErrorReason_ERROR_REASON_SUBMISSION_REQUEST_ID_CONFLICT.String(), "request ID was already used for a different submission")
	ErrSubmissionUnsupportedMode     = errors.BadRequest(v1.ErrorReason_ERROR_REASON_SUBMISSION_UNSUPPORTED_MODE.String(), "unsupported submission mode")
)

type UserProblemStatus struct {
	Slug       string
	No         int32
	Title      string
	Difficulty int16
	Status     string
	FirstACAt  *time.Time
}

type SubmissionCursor struct {
	CreatedAt time.Time
	ID        string
}

type SubmissionSummary struct {
	ID               string
	Slug             string
	ProblemVersionID string
	Language         string
	Mode             string
	State            string
	Verdict          string
	CreatedAt        time.Time
	TimeMS           *int32
	MemoryKB         *int32
	PassedCases      *int32
	TotalCases       *int32
	JudgedAt         *time.Time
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
	Mode             string
	Source           string
	RequestID        string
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
	RequestID        string
	State            string
	Mode             string
	TimeLimitMS      int32
	MemoryLimitKB    int32
	Driver           string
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
	ListOwnedSubmissions(context.Context, uuid.UUID, string, *SubmissionCursor, int32) ([]SubmissionSummary, error)
	ListUserProblemStatuses(context.Context, uuid.UUID, string, []string) ([]UserProblemStatus, error)
	ListRecentPracticedProblems(context.Context, uuid.UUID, int32) ([]RecentPracticedProblem, error)
	GetPracticeStats(context.Context, uuid.UUID, int32, int32) (*PracticeStats, error)
	GetJudgeTask(context.Context, string) (*JudgeTask, error)
	ListProblemVersionTestCases(context.Context, string) ([]JudgeTestCase, error)
	ReportJudgeResult(context.Context, JudgeResult) (string, error)
}

type RecentPracticedProblem struct {
	Slug             string
	No               int32
	Title            string
	Difficulty       int16
	Tags             []string
	LastSubmissionID string
	LastLanguage     string
	LastMode         string
	LastState        string
	LastVerdict      string
	LastPracticedAt  time.Time
}

type DifficultyProgress struct {
	Difficulty int16
	Solved     int32
	Attempted  int32
	Total      int32
}

type DailyActivity struct {
	Date        string
	Submissions int32
	Accepted    int32
}

type TagProgress struct {
	Tag    string
	Solved int32
	Total  int32
}

type LanguageBreakdown struct {
	Language    string
	Submissions int32
	Accepted    int32
}

type VerdictBreakdown struct {
	Verdict     string
	Submissions int32
}

type PracticeStats struct {
	TotalProblems       int32
	SolvedProblems      int32
	AttemptedProblems   int32
	ByDifficulty        []DifficultyProgress
	TotalSubmissions    int32
	AcceptedSubmissions int32
	ActiveDays          int32
	CurrentStreakDays   int32
	LongestStreakDays   int32
	HeatmapDays         int32
	DailyActivity       []DailyActivity
	ByTag               []TagProgress
	ByLanguage          []LanguageBreakdown
	ByVerdict           []VerdictBreakdown
}

type SubmissionJobRepo interface {
	PublishSubmissionJob(context.Context, string, func(context.Context, string) error) error
	PublishNextSubmissionJob(context.Context, func(context.Context, string) error) (bool, error)
}

type StaleQueuedSummary struct {
	UnpublishedCount    int64
	OldestUnpublishedAt *time.Time
	PublishedCount      int64
	OldestPublishedAt   *time.Time
}

type StaleQueuedSubmission struct {
	SubmissionID string
	JobID        string
	CreatedAt    time.Time
	PublishedAt  time.Time
}

type SubmissionReconcileRepo interface {
	SummarizeStaleQueued(context.Context, time.Time) (StaleQueuedSummary, error)
	ListStalePublishedQueued(context.Context, time.Time, int32) ([]StaleQueuedSubmission, error)
}

type SubmissionJobDispatcher interface {
	DispatchSubmissionJob(context.Context, string)
}

type SubmissionTerminalPublisher interface {
	PublishTerminal(context.Context, string) error
}

type SubmissionUsecase struct {
	repo       SubmissionRepo
	dispatcher SubmissionJobDispatcher
	terminal   SubmissionTerminalPublisher
}

func NewSubmissionUsecase(repo SubmissionRepo, dispatcher SubmissionJobDispatcher, terminal SubmissionTerminalPublisher) *SubmissionUsecase {
	return &SubmissionUsecase{repo: repo, dispatcher: dispatcher, terminal: terminal}
}

func (uc *SubmissionUsecase) CreateSubmission(ctx context.Context, userID uuid.UUID, submission Submission) (*Submission, error) {
	created, jobID, err := uc.repo.CreateSubmission(ctx, userID, submission)
	if err != nil {
		return nil, err
	}
	if jobID != "" {
		uc.dispatcher.DispatchSubmissionJob(ctx, jobID)
	}
	return created, nil
}

const submissionPageSize = 20

func (uc *SubmissionUsecase) GetOwnedSubmission(ctx context.Context, userID uuid.UUID, id string) (*Submission, error) {
	return uc.repo.GetOwnedSubmission(ctx, userID, id)
}

func (uc *SubmissionUsecase) ListOwnedSubmissions(ctx context.Context, userID uuid.UUID, slug string, before *SubmissionCursor) ([]SubmissionSummary, *SubmissionCursor, error) {
	items, err := uc.repo.ListOwnedSubmissions(ctx, userID, slug, before, submissionPageSize+1)
	if err != nil {
		return nil, nil, err
	}
	var next *SubmissionCursor
	if len(items) > submissionPageSize {
		items = items[:submissionPageSize]
		last := items[len(items)-1]
		next = &SubmissionCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return items, next, nil
}

func (uc *SubmissionUsecase) ListRecentPracticedProblems(ctx context.Context, userID uuid.UUID, limit int32) ([]RecentPracticedProblem, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return uc.repo.ListRecentPracticedProblems(ctx, userID, limit)
}

const (
	defaultStatsHeatmapDays = 180
	minStatsHeatmapDays     = 7
	maxStatsHeatmapDays     = 365
	minStatsTZOffsetMinutes = -720
	maxStatsTZOffsetMinutes = 840
)

// GetPracticeStats 查询当前用户的个人刷题统计，并对窗口天数与时区偏移做安全归一化。
func (uc *SubmissionUsecase) GetPracticeStats(ctx context.Context, userID uuid.UUID, days, tzOffsetMinutes int32) (*PracticeStats, error) {
	if days == 0 {
		days = defaultStatsHeatmapDays
	} else if days < minStatsHeatmapDays {
		days = minStatsHeatmapDays
	} else if days > maxStatsHeatmapDays {
		days = maxStatsHeatmapDays
	}
	if tzOffsetMinutes < minStatsTZOffsetMinutes {
		tzOffsetMinutes = minStatsTZOffsetMinutes
	} else if tzOffsetMinutes > maxStatsTZOffsetMinutes {
		tzOffsetMinutes = maxStatsTZOffsetMinutes
	}
	return uc.repo.GetPracticeStats(ctx, userID, days, tzOffsetMinutes)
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
	id, err := uc.repo.ReportJudgeResult(ctx, result)
	if err != nil || id == "" {
		return false, err
	}
	if uc.terminal != nil {
		go func() {
			notifyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
			defer cancel()
			if err := uc.terminal.PublishTerminal(notifyCtx, id); err != nil {
				slog.Warn("publish terminal submission notification", "submission_id", id, "err", err)
			}
		}()
	}
	return true, nil
}
