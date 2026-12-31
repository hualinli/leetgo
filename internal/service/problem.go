package service

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"go.einride.tech/aip/fieldmask"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const maxProblemDriverBytes = 64 << 10

var problemSlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type ProblemService struct {
	v1.UnimplementedProblemServiceServer
	v1.UnimplementedInternalProblemServiceServer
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
		StatementMd: problem.StatementMD, Modes: problem.Modes, TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
		Samples: problemSamplesToProto(problem.Samples), Templates: problem.Templates, No: problem.No,
		PrevSlug: problem.PrevSlug, NextSlug: problem.NextSlug,
	}, nil
}

func (s *ProblemService) GetProblemRunConfig(ctx context.Context, req *v1.GetProblemRunConfigRequest) (*v1.GetProblemRunConfigResponse, error) {
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	cfg, err := s.usecase.GetPublishedRunConfig(ctx, slug)
	if err != nil {
		return nil, err
	}
	return &v1.GetProblemRunConfigResponse{
		Modes:         cfg.Modes,
		TimeLimitMs:   cfg.TimeLimitMS,
		MemoryLimitKb: cfg.MemoryLimitKB,
		Samples:       problemSamplesToProto(cfg.Samples),
		Drivers:       cfg.Drivers,
	}, nil
}

func (s *ProblemService) GetAdminProblem(ctx context.Context, req *v1.GetAdminProblemRequest) (*v1.AdminProblem, error) {
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	problem, err := s.usecase.GetAdmin(ctx, slug)
	if err != nil {
		return nil, err
	}

	return &v1.AdminProblem{
		Slug: problem.Slug, Title: problem.Title, Difficulty: v1.Difficulty(problem.Difficulty),
		StatementMd: problem.StatementMD, Modes: problem.Modes, TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
		Samples: problemSamplesToProto(problem.Samples), Templates: problem.Templates, No: problem.No,
		HiddenCases: problemSamplesToProto(problem.HiddenCases),
		EdgeCases:   problemSamplesToProto(problem.EdgeCases),
		Version:     problem.Version,
		Status:      problemStatusToProto(problem.Status),
		Drivers:     problem.Drivers,
	}, nil
}

func (s *ProblemService) ListAdminProblems(ctx context.Context, req *v1.ListAdminProblemsRequest) (*v1.ListAdminProblemsResponse, error) {
	afterNo := req.GetAfterNo()
	if afterNo < 0 {
		return nil, biz.ErrProblemInvalidCursor
	}
	statusFilter, err := adminProblemStatusFilter(req.GetStatus())
	if err != nil {
		return nil, err
	}
	problems, next, err := s.usecase.ListAdmin(ctx, afterNo, statusFilter)
	if err != nil {
		return nil, err
	}
	response := &v1.ListAdminProblemsResponse{NextAfterNo: next}
	for _, problem := range problems {
		response.Problems = append(response.Problems, &v1.AdminProblemSummary{
			Slug: problem.Slug, Title: problem.Title, Difficulty: v1.Difficulty(problem.Difficulty),
			Tags: problem.Tags, No: problem.No, Status: problemStatusToProto(problem.Status),
		})
	}
	return response, nil
}

func (s *ProblemService) ListProblems(ctx context.Context, req *v1.ListProblemsRequest) (*v1.ListProblemsResponse, error) {
	afterNo := req.GetAfterNo()
	if afterNo < 0 {
		return nil, biz.ErrProblemInvalidCursor
	}
	query := strings.TrimSpace(req.GetQuery())
	if utf8.RuneCountInString(query) > 100 {
		return nil, biz.ErrProblemInvalidContent("search query must be at most 100 characters")
	}
	difficulty, err := difficultyFilterValue(req.GetDifficulty())
	if err != nil {
		return nil, err
	}
	problems, next, err := s.usecase.ListPublished(ctx, afterNo, strings.TrimSpace(req.GetTag()), query, difficulty)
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

func (s *ProblemService) ListHot100Problems(ctx context.Context, _ *v1.ListHot100ProblemsRequest) (*v1.ListHot100ProblemsResponse, error) {
	items, err := s.usecase.ListHot100(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.Hot100ProblemItem, 0, len(items))
	for _, item := range items {
		out = append(out, &v1.Hot100ProblemItem{
			Rank:       item.Rank,
			Category:   item.Category,
			Slug:       item.Slug,
			Title:      item.Title,
			Difficulty: v1.Difficulty(item.Difficulty),
			Tags:       item.Tags,
			No:         item.No,
			Available:  item.Available,
		})
	}
	return &v1.ListHot100ProblemsResponse{Problems: out}, nil
}

func (s *ProblemService) PickOwnedRandomProblem(ctx context.Context, req *v1.PickOwnedRandomProblemRequest) (*v1.PickOwnedRandomProblemResponse, error) {
	difficulty, err := difficultyFilterValue(req.GetDifficulty())
	if err != nil {
		return nil, err
	}
	excludeSlug := strings.TrimSpace(req.GetExcludeSlug())
	if excludeSlug != "" && !validProblemSlug(excludeSlug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	filter := biz.RandomProblemFilter{
		Difficulty:    difficulty,
		Tag:           strings.TrimSpace(req.GetTag()),
		ExcludeSolved: req.GetExcludeSolved(),
		ExcludeSlug:   excludeSlug,
	}
	if rawUID := strings.TrimSpace(req.GetUserId()); rawUID != "" {
		uid, err := uuid.Parse(rawUID)
		if err != nil {
			return nil, biz.ErrUserInvalidArgument
		}
		filter.UserID = uid
		filter.HasUser = true
	}
	pick, err := s.usecase.PickRandom(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &v1.PickOwnedRandomProblemResponse{
		Slug:              pick.Slug,
		Title:             pick.Title,
		Difficulty:        v1.Difficulty(pick.Difficulty),
		No:                pick.No,
		AllSolvedFallback: pick.AllSolvedFallback,
	}, nil
}

func (s *ProblemService) GetOwnedProblemNote(ctx context.Context, req *v1.GetOwnedProblemNoteRequest) (*v1.GetOwnedProblemNoteResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	note, err := s.usecase.GetNote(ctx, userID, slug)
	if err != nil {
		return nil, err
	}
	return &v1.GetOwnedProblemNoteResponse{Note: problemNoteToProto(note)}, nil
}

func (s *ProblemService) UpsertOwnedProblemNote(ctx context.Context, req *v1.UpsertOwnedProblemNoteRequest) (*v1.UpsertOwnedProblemNoteResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	content := req.GetContent()
	if len(content) > biz.MaxProblemNoteBytes {
		return nil, biz.ErrProblemInvalidContent(fmt.Sprintf("note content must be at most %d bytes", biz.MaxProblemNoteBytes))
	}
	if !utf8.ValidString(content) || strings.ContainsRune(content, 0) {
		return nil, biz.ErrProblemInvalidContent("note content must be valid UTF-8 without NUL bytes")
	}
	note, err := s.usecase.UpsertNote(ctx, userID, slug, content)
	if err != nil {
		return nil, err
	}
	return &v1.UpsertOwnedProblemNoteResponse{Note: problemNoteToProto(note)}, nil
}

func difficultyFilterValue(d v1.Difficulty) (int16, error) {
	switch d {
	case v1.Difficulty_DIFFICULTY_UNSPECIFIED:
		return 0, nil
	case v1.Difficulty_DIFFICULTY_EASY, v1.Difficulty_DIFFICULTY_MEDIUM, v1.Difficulty_DIFFICULTY_HARD:
		return int16(d), nil
	default:
		return 0, biz.ErrProblemInvalidContent("invalid difficulty filter")
	}
}

func problemNoteToProto(note *biz.ProblemNote) *v1.ProblemNote {
	out := &v1.ProblemNote{
		Slug:    note.Slug,
		Content: note.Content,
	}
	if note.UpdatedAt != nil {
		out.UpdatedAt = timestamppb.New(*note.UpdatedAt)
	}
	return out
}

func (s *ProblemService) ListOwnedFavoriteProblems(ctx context.Context, req *v1.ListOwnedFavoriteProblemsRequest) (*v1.ListOwnedFavoriteProblemsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	items, err := s.usecase.ListFavorites(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]*v1.FavoriteProblemSummary, 0, len(items))
	for _, item := range items {
		out = append(out, &v1.FavoriteProblemSummary{
			Slug:        item.Slug,
			Title:       item.Title,
			Difficulty:  v1.Difficulty(item.Difficulty),
			Tags:        item.Tags,
			No:          item.No,
			FavoritedAt: timestamppb.New(item.FavoritedAt),
		})
	}
	return &v1.ListOwnedFavoriteProblemsResponse{Problems: out}, nil
}

func (s *ProblemService) AddOwnedFavoriteProblem(ctx context.Context, req *v1.AddOwnedFavoriteProblemRequest) (*emptypb.Empty, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	if err := s.usecase.AddFavorite(ctx, userID, slug); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *ProblemService) RemoveOwnedFavoriteProblem(ctx context.Context, req *v1.RemoveOwnedFavoriteProblemRequest) (*emptypb.Empty, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	if err := s.usecase.RemoveFavorite(ctx, userID, slug); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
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
		StatementMd: problem.StatementMD, Modes: problem.Modes, TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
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
		StatementMd: problem.StatementMD, Modes: problem.Modes, TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
		Samples: problemSamplesToProto(problem.Samples), Templates: problem.Templates, No: problem.No,
		PrevSlug: problem.PrevSlug, NextSlug: problem.NextSlug,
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

func (s *ProblemService) RestoreProblem(ctx context.Context, req *v1.RestoreProblemRequest) (*emptypb.Empty, error) {
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	if err := s.usecase.RestoreProblem(ctx, slug); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func adminProblemStatusFilter(status v1.ProblemStatus) (string, error) {
	switch status {
	case v1.ProblemStatus_PROBLEM_STATUS_UNSPECIFIED:
		return "", nil
	case v1.ProblemStatus_PROBLEM_STATUS_PUBLISHED:
		return "published", nil
	case v1.ProblemStatus_PROBLEM_STATUS_ARCHIVED:
		return "archived", nil
	default:
		return "", biz.ErrProblemInvalidContent("invalid problem status")
	}
}

func problemStatusToProto(status string) v1.ProblemStatus {
	switch status {
	case "published":
		return v1.ProblemStatus_PROBLEM_STATUS_PUBLISHED
	case "archived":
		return v1.ProblemStatus_PROBLEM_STATUS_ARCHIVED
	default:
		return v1.ProblemStatus_PROBLEM_STATUS_UNSPECIFIED
	}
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
	enableFunction := req.GetEnableFunctionMode()
	modes := []string{"stdin_stdout"}
	templates, err := convertProblemCodeMap(req.GetTemplates(), "templates", 0)
	if err != nil {
		return biz.Problem{}, nil, err
	}
	drivers, err := convertProblemCodeMap(req.GetDrivers(), "drivers", maxProblemDriverBytes)
	if err != nil {
		return biz.Problem{}, nil, err
	}
	if !enableFunction && len(drivers) > 0 {
		return biz.Problem{}, nil, biz.ErrProblemInvalidContent("drivers are only supported when function mode is enabled")
	}
	if enableFunction {
		if templates["python"] == "" || templates["go"] == "" {
			return biz.Problem{}, nil, biz.ErrProblemInvalidContent("function mode problems require python and go templates")
		}
		if drivers["python"] == "" || drivers["go"] == "" {
			return biz.Problem{}, nil, biz.ErrProblemInvalidContent("function mode problems require python and go drivers")
		}
		modes = append(modes, "function")
	}
	samples, err := convertProblemCases("samples", req.GetSamples())
	if err != nil {
		return biz.Problem{}, nil, err
	}
	hiddenCases, err := convertProblemCases("hidden_cases", req.GetHiddenCases())
	if err != nil {
		return biz.Problem{}, nil, err
	}
	edgeCases, err := convertProblemCases("edge_cases", req.GetEdgeCases())
	if err != nil {
		return biz.Problem{}, nil, err
	}
	return biz.Problem{
		Slug: req.GetSlug(), Title: title, Difficulty: int16(difficulty), StatementMD: req.GetStatementMd(),
		Modes: modes, TimeLimitMS: req.GetTimeLimitMs(), MemoryLimitKB: req.GetMemoryLimitKb(),
		Samples: samples, Templates: templates, Drivers: drivers, HiddenCases: hiddenCases, EdgeCases: edgeCases,
	}, tags, nil
}

func convertProblemUpdate(req *v1.UpdateProblemRequest) (biz.ProblemUpdate, error) {
	mask := req.GetUpdateMask()
	paths := mask.GetPaths()
	if len(paths) == 0 {
		return biz.ProblemUpdate{}, biz.ErrProblemInvalidContent("update mask is required")
	}
	for _, path := range paths {
		switch path {
		case "statement_md", "samples", "hidden_cases", "edge_cases", "templates", "drivers", "enable_function_mode":
		default:
			return biz.ProblemUpdate{}, biz.ErrProblemInvalidContent("only statement_md, samples, hidden_cases, edge_cases, templates, drivers and enable_function_mode can be updated")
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
		samples, err := convertProblemCases("samples", patch.GetSamples())
		if err != nil {
			return biz.ProblemUpdate{}, err
		}
		update.Samples = samples
	}
	if slices.Contains(paths, "hidden_cases") {
		hiddenCases, err := convertProblemCases("hidden_cases", patch.GetHiddenCases())
		if err != nil {
			return biz.ProblemUpdate{}, err
		}
		update.HiddenCases = &hiddenCases
	}
	if slices.Contains(paths, "edge_cases") {
		edgeCases, err := convertProblemCases("edge_cases", patch.GetEdgeCases())
		if err != nil {
			return biz.ProblemUpdate{}, err
		}
		update.EdgeCases = &edgeCases
	}
	if slices.Contains(paths, "templates") {
		templates, err := convertProblemCodeMap(patch.GetTemplates(), "templates", 0)
		if err != nil {
			return biz.ProblemUpdate{}, err
		}
		update.Templates = templates
	}
	if slices.Contains(paths, "drivers") {
		drivers, err := convertProblemCodeMap(patch.GetDrivers(), "drivers", maxProblemDriverBytes)
		if err != nil {
			return biz.ProblemUpdate{}, err
		}
		update.Drivers = drivers
	}
	if slices.Contains(paths, "enable_function_mode") {
		enabled := patch.GetEnableFunctionMode()
		update.EnableFunctionMode = &enabled
	}
	return update, nil
}

func convertProblemCodeMap(raw map[string]string, field string, maxBytes int) (map[string]string, error) {
	result := make(map[string]string, len(raw))
	for language, code := range raw {
		if (language != "go" && language != "python") || !validProblemText(code) {
			return nil, biz.ErrProblemInvalidContent(field + " must contain code in Go or Python")
		}
		if maxBytes > 0 && len(code) > maxBytes {
			return nil, biz.ErrProblemInvalidContent(field + " entry must not exceed 65536 bytes")
		}
		result[language] = code
	}
	return result, nil
}

func convertProblemCases(field string, cases []*v1.Sample) ([]biz.ProblemSample, error) {
	if field == "samples" && len(cases) == 0 {
		return nil, biz.ErrProblemInvalidContent("at least one sample is required")
	}
	converted := make([]biz.ProblemSample, 0, len(cases))
	for i, tc := range cases {
		if tc == nil || strings.ContainsRune(tc.GetInput(), 0) || strings.ContainsRune(tc.GetExpectedOutput(), 0) {
			return nil, biz.ErrProblemInvalidContent("invalid sample")
		}
		if len(tc.GetExpectedOutput()) > biz.MaxExpectedOutputBytes {
			return nil, biz.ErrProblemInvalidContent(fmt.Sprintf("%s[%d].expected_output must not exceed %d bytes", field, i, biz.MaxExpectedOutputBytes))
		}
		converted = append(converted, biz.ProblemSample{Input: tc.GetInput(), ExpectedOutput: tc.GetExpectedOutput()})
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
