package biz

import (
	"context"

	"github.com/go-kratos/kratos/v3/errors"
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
	Mode          string
	TimeLimitMS   int32
	MemoryLimitKB int32
	Samples       []ProblemSample
	Templates     map[string]string
	No            int32
	HiddenCases   []ProblemSample
	EdgeCases     []ProblemSample
	Version       int32
}

type ProblemSample struct {
	Input          string
	ExpectedOutput string
}

type ProblemUpdate struct {
	StatementMD *string
	Samples     []ProblemSample  // nil 表示沿用当前公开样例。
	HiddenCases *[]ProblemSample // nil 表示沿用当前隐藏用例；指向空切片表示清空。
	EdgeCases   *[]ProblemSample // nil 表示沿用当前边界用例；指向空切片表示清空。
}

type ProblemSummary struct {
	Slug       string
	Title      string
	Difficulty int16
	Tags       []string
	No         int32
}

type ProblemRepo interface {
	ListPublished(context.Context, int32, string, int32) ([]ProblemSummary, error)
	GetPublished(context.Context, string) (*Problem, error)
	GetPublishedAdmin(context.Context, string) (*Problem, error)
	CreatePublished(context.Context, Problem, []string) (int32, error)
	UpdatePublished(context.Context, string, ProblemUpdate) (*Problem, error)
	ArchiveProblem(context.Context, string) error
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

func (uc *ProblemUsecase) GetPublishedAdmin(ctx context.Context, slug string) (*Problem, error) {
	return uc.repo.GetPublishedAdmin(ctx, slug)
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

const problemPageSize = 30

func (uc *ProblemUsecase) ListPublished(ctx context.Context, afterNo int32, tag string) ([]ProblemSummary, int32, error) {
	problems, err := uc.repo.ListPublished(ctx, afterNo, tag, problemPageSize+1)
	if err != nil {
		return nil, 0, err
	}
	var next int32
	if len(problems) > problemPageSize {
		problems = problems[:problemPageSize]
		next = problems[len(problems)-1].No
	}
	return problems, next, nil
}
