package biz

import (
	"context"

	"github.com/go-kratos/kratos/v3/errors"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
)

var (
	ErrProblemNotFound    = errors.NotFound(v1.ErrorReason_PROBLEM_NOT_FOUND.String(), "problem not found")
	ErrProblemInvalidSlug = errors.BadRequest(v1.ErrorReason_PROBLEM_INVALID_SLUG.String(), "invalid problem slug")
)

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
}

type ProblemSample struct {
	Input          string
	ExpectedOutput string
}

type ProblemSummary struct {
	Slug       string
	Title      string
	Difficulty int16
	Tags       []string
}

type ProblemRepo interface {
	ListPublished(context.Context, string, string, int32) ([]ProblemSummary, error)
	GetPublished(context.Context, string) (*Problem, error)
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

const problemPageSize = 30

func (uc *ProblemUsecase) ListPublished(ctx context.Context, after, tag string) ([]ProblemSummary, string, error) {
	problems, err := uc.repo.ListPublished(ctx, after, tag, problemPageSize+1)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(problems) > problemPageSize {
		problems = problems[:problemPageSize]
		next = problems[len(problems)-1].Slug
	}
	return problems, next, nil
}
