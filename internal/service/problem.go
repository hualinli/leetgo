package service

import (
	"context"
	"regexp"
	"strings"

	v1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/biz"
)

var problemSlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type ProblemService struct {
	v1.UnimplementedProblemServiceServer
	usecase *biz.ProblemUsecase
}

func NewProblemService(usecase *biz.ProblemUsecase) *ProblemService {
	return &ProblemService{usecase: usecase}
}

func (s *ProblemService) GetProblem(ctx context.Context, req *v1.GetProblemRequest) (*v1.Problem, error) {
	slug := req.GetSlug()
	if len(slug) > 64 || !problemSlugPattern.MatchString(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	problem, err := s.usecase.GetPublished(ctx, slug)
	if err != nil {
		return nil, err
	}

	samples := make([]*v1.Sample, 0, len(problem.Samples))
	for _, sample := range problem.Samples {
		samples = append(samples, &v1.Sample{Input: sample.Input, ExpectedOutput: sample.ExpectedOutput})
	}
	return &v1.Problem{
		Slug: problem.Slug, Title: problem.Title, Difficulty: v1.Difficulty(problem.Difficulty),
		StatementMd: problem.StatementMD, Mode: problem.Mode, TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
		Samples: samples, Templates: problem.Templates,
	}, nil
}

func (s *ProblemService) ListProblems(ctx context.Context, req *v1.ListProblemsRequest) (*v1.ListProblemsResponse, error) {
	after := req.GetAfter()
	if after != "" && (len(after) > 64 || !problemSlugPattern.MatchString(after)) {
		return nil, biz.ErrProblemInvalidSlug
	}
	problems, next, err := s.usecase.ListPublished(ctx, after, strings.TrimSpace(req.GetTag()))
	if err != nil {
		return nil, err
	}
	response := &v1.ListProblemsResponse{NextAfter: next}
	for _, problem := range problems {
		response.Problems = append(response.Problems, &v1.ProblemSummary{
			Slug: problem.Slug, Title: problem.Title, Difficulty: v1.Difficulty(problem.Difficulty), Tags: problem.Tags,
		})
	}
	return response, nil
}
