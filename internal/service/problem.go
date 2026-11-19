package service

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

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
	if !validProblemSlug(slug) {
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
		Samples: samples, Templates: problem.Templates, No: problem.No,
	}, nil
}

func (s *ProblemService) ListProblems(ctx context.Context, req *v1.ListProblemsRequest) (*v1.ListProblemsResponse, error) {
	afterNo := req.GetAfterNo()
	if afterNo < 0 {
		return nil, biz.ErrProblemInvalidCursor
	}
	problems, next, err := s.usecase.ListPublished(ctx, afterNo, strings.TrimSpace(req.GetTag()))
	if err != nil {
		return nil, err
	}
	response := &v1.ListProblemsResponse{NextAfterNo: next}
	for _, problem := range problems {
		response.Problems = append(response.Problems, &v1.ProblemSummary{
			Slug: problem.Slug, Title: problem.Title, Difficulty: v1.Difficulty(problem.Difficulty), Tags: problem.Tags, No: problem.No,
		})
	}
	return response, nil
}

func (s *ProblemService) CreateProblem(ctx context.Context, req *v1.CreateProblemRequest) (*v1.Problem, error) {
	problem, tags, err := convertProblem(req)
	if err != nil {
		return nil, err
	}
	no, err := s.usecase.CreatePublished(ctx, problem, tags)
	if err != nil {
		return nil, err
	}
	return &v1.Problem{
		Slug: problem.Slug, Title: problem.Title, Difficulty: v1.Difficulty(problem.Difficulty),
		StatementMd: problem.StatementMD, Mode: problem.Mode, TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
		Samples: req.GetSamples(), Templates: problem.Templates, No: no,
	}, nil
}

func convertProblem(req *v1.CreateProblemRequest) (biz.Problem, []string, error) {
	if !validProblemSlug(req.GetSlug()) {
		return biz.Problem{}, nil, biz.ErrProblemInvalidSlug
	}
	title := strings.TrimSpace(req.GetTitle())
	if !validProblemText(title) || utf8.RuneCountInString(title) > 128 {
		return biz.Problem{}, nil, biz.ErrProblemInvalidContent("title must contain 1 to 128 characters")
	}
	difficulty := req.GetDifficulty()
	if difficulty < v1.Difficulty_DIFFICULTY_EASY || difficulty > v1.Difficulty_DIFFICULTY_HARD {
		return biz.Problem{}, nil, biz.ErrProblemInvalidContent("invalid difficulty")
	}
	if !validProblemText(req.GetStatementMd()) {
		return biz.Problem{}, nil, biz.ErrProblemInvalidContent("invalid problem statement")
	}
	if req.GetTimeLimitMs() <= 0 || req.GetMemoryLimitKb() <= 0 {
		return biz.Problem{}, nil, biz.ErrProblemInvalidContent("time and memory limits must be positive")
	}

	tags := make([]string, 0, len(req.GetTags()))
	for _, tag := range req.GetTags() {
		tag = strings.TrimSpace(tag)
		if !validProblemText(tag) {
			return biz.Problem{}, nil, biz.ErrProblemInvalidContent("invalid problem tag")
		}
		tags = append(tags, tag)
	}
	templates := make(map[string]string, len(req.GetTemplates()))
	for language, template := range req.GetTemplates() {
		if (language != "go" && language != "python") || !validProblemText(template) {
			return biz.Problem{}, nil, biz.ErrProblemInvalidContent("templates must contain code in Go or Python")
		}
		templates[language] = template
	}
	if len(req.GetSamples()) == 0 {
		return biz.Problem{}, nil, biz.ErrProblemInvalidContent("at least one sample is required")
	}
	samples := make([]biz.ProblemSample, 0, len(req.GetSamples()))
	for _, sample := range req.GetSamples() {
		if sample == nil || strings.ContainsRune(sample.GetInput(), 0) || strings.ContainsRune(sample.GetExpectedOutput(), 0) {
			return biz.Problem{}, nil, biz.ErrProblemInvalidContent("invalid sample")
		}
		samples = append(samples, biz.ProblemSample{Input: sample.GetInput(), ExpectedOutput: sample.GetExpectedOutput()})
	}
	return biz.Problem{
		Slug: req.GetSlug(), Title: title, Difficulty: int16(difficulty), StatementMD: req.GetStatementMd(),
		Mode: "stdin_stdout", TimeLimitMS: req.GetTimeLimitMs(), MemoryLimitKB: req.GetMemoryLimitKb(),
		Samples: samples, Templates: templates,
	}, tags, nil
}

func validProblemSlug(slug string) bool {
	return len(slug) <= 64 && problemSlugPattern.MatchString(slug)
}

func validProblemText(text string) bool {
	return strings.TrimSpace(text) != "" && !strings.ContainsRune(text, 0)
}
