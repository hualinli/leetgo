package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
)

var (
	ErrProblemNotFound      = errors.NotFound(v1.ErrorReason_PROBLEM_NOT_FOUND.String(), "problem not found")
	ErrProblemInvalidSlug   = errors.BadRequest(v1.ErrorReason_PROBLEM_INVALID_SLUG.String(), "invalid problem slug")
	ErrProblemInvalidCursor = errors.BadRequest(v1.ErrorReason_PROBLEM_INVALID_CURSOR.String(), "invalid problem cursor")
	ErrProblemSlugExists    = errors.Conflict(v1.ErrorReason_PROBLEM_SLUG_EXISTS.String(), "problem slug already exists")
)

func ErrProblemInvalidContent(message string) error {
	return errors.BadRequest(v1.ErrorReason_PROBLEM_INVALID_CONTENT.String(), message)
}

type Problem struct {
	Slug          string
	Title         string
	Difficulty    int16
	StatementMD   string
	Modes         []string
	TimeLimitMS   int32
	MemoryLimitKB int32
	Samples       []ProblemSample
	Templates     map[string]string
	Drivers       map[string]string
	No            int32
	HiddenCases   []ProblemSample
	EdgeCases     []ProblemSample
	Version       int32
	Status        string
}

// MaxExpectedOutputBytes 限制单个用例的标准输出，与执行器采集上限一致。
const MaxExpectedOutputBytes = 64 << 10

type ProblemSample struct {
	Input          string
	ExpectedOutput string
}

type ProblemRunConfig struct {
	Modes         []string
	TimeLimitMS   int32
	MemoryLimitKB int32
	Samples       []ProblemSample
	Drivers       map[string]string
}

type ProblemUpdate struct {
	StatementMD        *string
	Samples            []ProblemSample   // nil 表示沿用当前公开样例。
	HiddenCases        *[]ProblemSample  // nil 表示沿用当前隐藏用例；指向空切片表示清空。
	EdgeCases          *[]ProblemSample  // nil 表示沿用当前边界用例；指向空切片表示清空。
	Templates          map[string]string // nil 表示沿用当前模板。
	Drivers            map[string]string // nil 表示沿用当前服务端驱动。
	EnableFunctionMode *bool             // nil 表示保持当前模式开关不变。
}

type ProblemSummary struct {
	Slug       string
	Title      string
	Difficulty int16
	Tags       []string
	No         int32
	Status     string
}

type FavoriteProblemSummary struct {
	Slug        string
	Title       string
	Difficulty  int16
	Tags        []string
	No          int32
	FavoritedAt time.Time
}

type ProblemRepo interface {
	ListPublished(context.Context, int32, string, string, int32) ([]ProblemSummary, error)
	ListAdmin(context.Context, int32, string, int32) ([]ProblemSummary, error)
	GetPublished(context.Context, string) (*Problem, error)
	GetPublishedRunConfig(context.Context, string) (*ProblemRunConfig, error)
	GetAdmin(context.Context, string) (*Problem, error)
	CreatePublished(context.Context, Problem, []string) (int32, error)
	UpdatePublished(context.Context, string, ProblemUpdate) (*Problem, error)
	ArchiveProblem(context.Context, string) error
	RestoreProblem(context.Context, string) error
	ListFavorites(context.Context, uuid.UUID) ([]FavoriteProblemSummary, error)
	AddFavorite(context.Context, uuid.UUID, string) error
	RemoveFavorite(context.Context, uuid.UUID, string) error
}

type ProblemUsecase struct {
	repo ProblemRepo
}

func NewProblemUsecase(repo ProblemRepo) *ProblemUsecase {
	return &ProblemUsecase{repo: repo}
}

func (uc *ProblemUsecase) GetPublished(ctx context.Context, slug string) (*Problem, error) {
	return uc.repo.GetPublished(ctx, slug)
}

func (uc *ProblemUsecase) GetPublishedRunConfig(ctx context.Context, slug string) (*ProblemRunConfig, error) {
	return uc.repo.GetPublishedRunConfig(ctx, slug)
}

func (uc *ProblemUsecase) GetAdmin(ctx context.Context, slug string) (*Problem, error) {
	return uc.repo.GetAdmin(ctx, slug)
}

func (uc *ProblemUsecase) CreatePublished(ctx context.Context, problem Problem, tags []string) (int32, error) {
	return uc.repo.CreatePublished(ctx, problem, tags)
}

func (uc *ProblemUsecase) UpdatePublished(ctx context.Context, slug string, update ProblemUpdate) (*Problem, error) {
	return uc.repo.UpdatePublished(ctx, slug, update)
}

func (uc *ProblemUsecase) ArchiveProblem(ctx context.Context, slug string) error {
	return uc.repo.ArchiveProblem(ctx, slug)
}

func (uc *ProblemUsecase) RestoreProblem(ctx context.Context, slug string) error {
	return uc.repo.RestoreProblem(ctx, slug)
}

const problemPageSize = 30

func (uc *ProblemUsecase) ListPublished(ctx context.Context, afterNo int32, tag, query string) ([]ProblemSummary, int32, error) {
	problems, err := uc.repo.ListPublished(ctx, afterNo, tag, query, problemPageSize+1)
	if err != nil {
		return nil, 0, err
	}
	page, next := paginateProblemSummaries(problems)
	return page, next, nil
}

func (uc *ProblemUsecase) ListFavorites(ctx context.Context, userID uuid.UUID) ([]FavoriteProblemSummary, error) {
	return uc.repo.ListFavorites(ctx, userID)
}

func (uc *ProblemUsecase) AddFavorite(ctx context.Context, userID uuid.UUID, slug string) error {
	return uc.repo.AddFavorite(ctx, userID, slug)
}

func (uc *ProblemUsecase) RemoveFavorite(ctx context.Context, userID uuid.UUID, slug string) error {
	return uc.repo.RemoveFavorite(ctx, userID, slug)
}

func (uc *ProblemUsecase) ListAdmin(ctx context.Context, afterNo int32, status string) ([]ProblemSummary, int32, error) {
	problems, err := uc.repo.ListAdmin(ctx, afterNo, status, problemPageSize+1)
	if err != nil {
		return nil, 0, err
	}
	page, next := paginateProblemSummaries(problems)
	return page, next, nil
}

func paginateProblemSummaries(problems []ProblemSummary) ([]ProblemSummary, int32) {
	var next int32
	if len(problems) > problemPageSize {
		problems = problems[:problemPageSize]
		next = problems[len(problems)-1].No
	}
	return problems, next
}
