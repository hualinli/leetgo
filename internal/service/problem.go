package service

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	v1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"go.einride.tech/aip/fieldmask"
	"google.golang.org/protobuf/types/known/emptypb"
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

	return &v1.Problem{
		Slug: problem.Slug, Title: problem.Title, Difficulty: v1.Difficulty(problem.Difficulty),
		StatementMd: problem.StatementMD, Mode: problem.Mode, TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
		Samples: problemSamplesToProto(problem.Samples), Templates: problem.Templates, No: problem.No,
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

func (s *ProblemService) UpdateProblem(ctx context.Context, req *v1.UpdateProblemRequest) (*v1.Problem, error) {
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	update, err := convertProblemUpdate(req)
	if err != nil {
		return nil, err
	}
	problem, err := s.usecase.UpdatePublished(ctx, slug, update)
	if err != nil {
		return nil, err
	}
	return &v1.Problem{
		Slug: problem.Slug, Title: problem.Title, Difficulty: v1.Difficulty(problem.Difficulty),
		StatementMd: problem.StatementMD, Mode: problem.Mode, TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
		Samples: problemSamplesToProto(problem.Samples), Templates: problem.Templates, No: problem.No,
	}, nil
}

func (s *ProblemService) DeleteProblem(ctx context.Context, req *v1.DeleteProblemRequest) (*emptypb.Empty, error) {
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	if err := s.usecase.ArchiveProblem(ctx, slug); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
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
	samples, err := convertProblemSamples(req.GetSamples())
	if err != nil {
		return biz.Problem{}, nil, err
	}
	return biz.Problem{
		Slug: req.GetSlug(), Title: title, Difficulty: int16(difficulty), StatementMD: req.GetStatementMd(),
		Mode: "stdin_stdout", TimeLimitMS: req.GetTimeLimitMs(), MemoryLimitKB: req.GetMemoryLimitKb(),
		Samples: samples, Templates: templates,
	}, tags, nil
}

func convertProblemUpdate(req *v1.UpdateProblemRequest) (biz.ProblemUpdate, error) {
	mask := req.GetUpdateMask()
	paths := mask.GetPaths()
	if len(paths) == 0 {
		return biz.ProblemUpdate{}, biz.ErrProblemInvalidContent("update mask is required")
	}
	for _, path := range paths {
		if path != "statement_md" && path != "samples" {
			return biz.ProblemUpdate{}, biz.ErrProblemInvalidContent("only statement_md and samples can be updated")
		}
	}
	patch := &v1.UpdateProblemRequest{}
	fieldmask.Update(mask, patch, req)
	var update biz.ProblemUpdate
	if slices.Contains(paths, "statement_md") {
		if !validProblemText(patch.GetStatementMd()) {
			return biz.ProblemUpdate{}, biz.ErrProblemInvalidContent("invalid problem statement")
		}
		update.StatementMD = &patch.StatementMd
	}
	if slices.Contains(paths, "samples") {
		samples, err := convertProblemSamples(patch.GetSamples())
		if err != nil {
			return biz.ProblemUpdate{}, err
		}
		update.Samples = samples
	}
	return update, nil
}

func convertProblemSamples(samples []*v1.Sample) ([]biz.ProblemSample, error) {
	if len(samples) == 0 {
		return nil, biz.ErrProblemInvalidContent("at least one sample is required")
	}
	converted := make([]biz.ProblemSample, 0, len(samples))
	for _, sample := range samples {
		if sample == nil || strings.ContainsRune(sample.GetInput(), 0) || strings.ContainsRune(sample.GetExpectedOutput(), 0) {
			return nil, biz.ErrProblemInvalidContent("invalid sample")
		}
		converted = append(converted, biz.ProblemSample{Input: sample.GetInput(), ExpectedOutput: sample.GetExpectedOutput()})
	}
	return converted, nil
}

func problemSamplesToProto(samples []biz.ProblemSample) []*v1.Sample {
	converted := make([]*v1.Sample, 0, len(samples))
	for _, sample := range samples {
		converted = append(converted, &v1.Sample{Input: sample.Input, ExpectedOutput: sample.ExpectedOutput})
	}
	return converted
}

func validProblemSlug(slug string) bool {
	return len(slug) <= 64 && problemSlugPattern.MatchString(slug)
}

func validProblemText(text string) bool {
	return strings.TrimSpace(text) != "" && !strings.ContainsRune(text, 0)
}
