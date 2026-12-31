package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func TestCreateProblemValidatesBeforePublishing(t *testing.T) {
	valid := &v1.CreateProblemRequest{
		Slug: "sum", Title: " 两数相加 ", Difficulty: v1.Difficulty_DIFFICULTY_EASY,
		StatementMd: "输出两个数的和。\n", Tags: []string{" 数学 "}, TimeLimitMs: 1000, MemoryLimitKb: 65536,
		Samples:     []*v1.Sample{{Input: "1 2\n", ExpectedOutput: "3\n"}},
		HiddenCases: []*v1.Sample{{Input: "10 20\n", ExpectedOutput: "30\n"}},
		EdgeCases:   []*v1.Sample{{Input: "0 0\n", ExpectedOutput: "0\n"}},
	}
	repo := &publishProblemRepo{}
	svc := NewProblemService(biz.NewProblemUsecase(repo))
	for _, tc := range []struct {
		name   string
		mutate func(*v1.CreateProblemRequest)
		reason v1.ErrorReason
	}{
		{"slug", func(r *v1.CreateProblemRequest) { r.Slug = "Sum" }, v1.ErrorReason_PROBLEM_INVALID_SLUG},
		{"difficulty", func(r *v1.CreateProblemRequest) { r.Difficulty = 0 }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
		{"statement", func(r *v1.CreateProblemRequest) { r.StatementMd = "  " }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
		{"time limit", func(r *v1.CreateProblemRequest) { r.TimeLimitMs = 0 }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
		{"missing samples", func(r *v1.CreateProblemRequest) { r.Samples = nil }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
		{"nil hidden case", func(r *v1.CreateProblemRequest) { r.HiddenCases = []*v1.Sample{nil} }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
		{"nul edge case", func(r *v1.CreateProblemRequest) { r.EdgeCases = []*v1.Sample{{Input: "a\x00b", ExpectedOutput: "c"}} }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
		{"oversized sample", func(r *v1.CreateProblemRequest) { r.Samples[0].ExpectedOutput = strings.Repeat("a", 65537) }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
		{"oversized hidden output", func(r *v1.CreateProblemRequest) { r.HiddenCases[0].ExpectedOutput = strings.Repeat("界", 21846) }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
		{"template language", func(r *v1.CreateProblemRequest) { r.Templates = map[string]string{"rust": "fn main() {}"} }, v1.ErrorReason_PROBLEM_INVALID_CONTENT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := proto.CloneOf(valid)
			tc.mutate(req)
			_, err := svc.CreateProblem(t.Context(), req)
			if !errors.IsBadRequest(err) || errors.Reason(err) != tc.reason.String() || repo.calls != 0 {
				t.Fatalf("create problem = %v, publish calls = %d", err, repo.calls)
			}
		})
	}
	valid.Samples[0].ExpectedOutput = strings.Repeat("a", 65535) + "\n"
	got, err := svc.CreateProblem(t.Context(), valid)
	if err != nil || got.GetNo() != 42 || len(got.GetModes()) != 1 || got.GetModes()[0] != "stdin_stdout" || got.GetTitle() != "两数相加" || repo.calls != 1 {
		t.Fatalf("create problem = %v, %v, publish calls = %d", got, err, repo.calls)
	}
	if len(repo.tags) != 1 || repo.tags[0] != "数学" {
		t.Fatalf("published tags = %v, want [数学]", repo.tags)
	}
	if len(repo.problem.HiddenCases) != 1 || repo.problem.HiddenCases[0].Input != "10 20\n" ||
		len(repo.problem.EdgeCases) != 1 || repo.problem.EdgeCases[0].ExpectedOutput != "0\n" {
		t.Fatalf("published cases = %+v", repo.problem)
	}
}

type publishProblemRepo struct {
	biz.ProblemRepo
	calls   int
	tags    []string
	problem biz.Problem
}

func (r *publishProblemRepo) CreatePublished(_ context.Context, problem biz.Problem, tags []string) (int32, error) {
	r.calls++
	r.tags = tags
	r.problem = problem
	return 42, nil
}

func TestUpdateProblemSelectsOnlyMaskedContent(t *testing.T) {
	repo := &updateProblemRepo{}
	svc := NewProblemService(biz.NewProblemUsecase(repo))
	for _, req := range []*v1.UpdateProblemRequest{
		{Slug: "sum", StatementMd: "题面"},
		{Slug: "sum", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}},
		{Slug: "sum", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"samples.input"}}},
		{Slug: "sum", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"hidden_cases.input"}}},
		{Slug: "sum", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"edge_cases.expected_output"}}},
		{Slug: "sum", StatementMd: "  ", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"statement_md"}}},
		{Slug: "sum", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"samples"}}},
		{Slug: "sum", Samples: []*v1.Sample{nil}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"samples"}}},
		{Slug: "sum", HiddenCases: []*v1.Sample{nil}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"hidden_cases"}}},
		{Slug: "sum", EdgeCases: []*v1.Sample{{ExpectedOutput: strings.Repeat("a", 65537)}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"edge_cases"}}},
		{Slug: "sum", EdgeCases: []*v1.Sample{{Input: "1", ExpectedOutput: "2\x00"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"edge_cases"}}},
	} {
		_, err := svc.UpdateProblem(t.Context(), req)
		if !errors.IsBadRequest(err) || errors.Reason(err) != v1.ErrorReason_PROBLEM_INVALID_CONTENT.String() || len(repo.updates) != 0 {
			t.Fatalf("update %v returned %v, repository updates = %d", req, err, len(repo.updates))
		}
	}

	const statement = "新题面\n"
	for _, paths := range [][]string{{"statement_md"}, {"samples"}, {"hidden_cases"}, {"edge_cases"}, {"statement_md", "samples", "hidden_cases", "edge_cases"}} {
		response, err := svc.UpdateProblem(t.Context(), &v1.UpdateProblemRequest{
			Slug: "sum", StatementMd: statement,
			Samples:     []*v1.Sample{{Input: "1 2\n", ExpectedOutput: "3\n"}},
			HiddenCases: []*v1.Sample{{Input: "5 6\n", ExpectedOutput: "11\n"}},
			EdgeCases:   nil, // 验证选中 edge_cases 且传空列表时可清空。
			UpdateMask:  &fieldmaskpb.FieldMask{Paths: paths},
		})
		if err != nil || response.GetSlug() != "sum" || response.GetNo() != 42 {
			t.Fatalf("update %v = %v, %v", paths, response, err)
		}
	}
	first, second, third, fourth, fifth := repo.updates[0], repo.updates[1], repo.updates[2], repo.updates[3], repo.updates[4]
	if first.StatementMD == nil || *first.StatementMD != statement || first.Samples != nil || first.HiddenCases != nil || first.EdgeCases != nil ||
		second.StatementMD != nil || len(second.Samples) != 1 || second.Samples[0].Input != "1 2\n" || second.HiddenCases != nil || second.EdgeCases != nil ||
		third.StatementMD != nil || third.Samples != nil || third.HiddenCases == nil || len(*third.HiddenCases) != 1 || (*third.HiddenCases)[0].Input != "5 6\n" || third.EdgeCases != nil ||
		fourth.StatementMD != nil || fourth.Samples != nil || fourth.HiddenCases != nil || fourth.EdgeCases == nil || len(*fourth.EdgeCases) != 0 ||
		fifth.StatementMD == nil || *fifth.StatementMD != statement || len(fifth.Samples) != 1 || fifth.HiddenCases == nil || len(*fifth.HiddenCases) != 1 || fifth.EdgeCases == nil || len(*fifth.EdgeCases) != 0 {
		t.Fatalf("unexpected masked updates: %+v", repo.updates)
	}
}

func TestGetAdminProblem(t *testing.T) {
	repo := &adminProblemRepo{problem: &biz.Problem{
		Slug: "sum", Title: "两数相加", Difficulty: 1, StatementMD: "求两数之和",
		Modes: []string{"stdin_stdout"}, TimeLimitMS: 1000, MemoryLimitKB: 65536, No: 7, Version: 3, Status: "archived",
		Templates:   map[string]string{"python": "pass\n"},
		Samples:     []biz.ProblemSample{{Input: "1 2\n", ExpectedOutput: "3\n"}},
		HiddenCases: []biz.ProblemSample{{Input: "10 20\n", ExpectedOutput: "30\n"}},
		EdgeCases:   []biz.ProblemSample{{Input: "0 0\n", ExpectedOutput: "0\n"}},
	}}
	svc := NewProblemService(biz.NewProblemUsecase(repo))

	if _, err := svc.GetAdminProblem(t.Context(), &v1.GetAdminProblemRequest{Slug: "Invalid_Slug"}); !errors.IsBadRequest(err) ||
		errors.Reason(err) != v1.ErrorReason_PROBLEM_INVALID_SLUG.String() || repo.calls != 0 {
		t.Fatalf("invalid slug = %v, repo calls = %d", err, repo.calls)
	}

	got, err := svc.GetAdminProblem(t.Context(), &v1.GetAdminProblemRequest{Slug: "sum"})
	if err != nil {
		t.Fatalf("GetAdminProblem error = %v", err)
	}
	if repo.calls != 1 || got.GetSlug() != "sum" || got.GetVersion() != 3 ||
		got.GetStatus() != v1.ProblemStatus_PROBLEM_STATUS_ARCHIVED ||
		len(got.GetSamples()) != 1 || len(got.GetHiddenCases()) != 1 || len(got.GetEdgeCases()) != 1 ||
		got.GetHiddenCases()[0].GetExpectedOutput() != "30\n" || got.GetEdgeCases()[0].GetInput() != "0 0\n" {
		t.Fatalf("unexpected admin problem = %+v", got)
	}
}

func TestListAdminProblems(t *testing.T) {
	repo := &adminProblemRepo{summaries: []biz.ProblemSummary{
		{Slug: "a-plus-b", Title: "A+B", Difficulty: 1, No: 1, Status: "published"},
		{Slug: "archived-q", Title: "已下架", Difficulty: 2, No: 2, Status: "archived"},
	}}
	svc := NewProblemService(biz.NewProblemUsecase(repo))

	if _, err := svc.ListAdminProblems(t.Context(), &v1.ListAdminProblemsRequest{AfterNo: -1}); !errors.IsBadRequest(err) ||
		errors.Reason(err) != v1.ErrorReason_PROBLEM_INVALID_CURSOR.String() || repo.listCalls != 0 {
		t.Fatalf("negative cursor = %v, calls = %d", err, repo.listCalls)
	}
	if _, err := svc.ListAdminProblems(t.Context(), &v1.ListAdminProblemsRequest{Status: v1.ProblemStatus(99)}); !errors.IsBadRequest(err) ||
		errors.Reason(err) != v1.ErrorReason_PROBLEM_INVALID_CONTENT.String() || repo.listCalls != 0 {
		t.Fatalf("invalid status = %v, calls = %d", err, repo.listCalls)
	}

	resp, err := svc.ListAdminProblems(t.Context(), &v1.ListAdminProblemsRequest{Status: v1.ProblemStatus_PROBLEM_STATUS_ARCHIVED})
	if err != nil {
		t.Fatalf("ListAdminProblems error = %v", err)
	}
	if repo.lastStatus != "archived" || len(resp.GetProblems()) != 2 ||
		resp.GetProblems()[0].GetStatus() != v1.ProblemStatus_PROBLEM_STATUS_PUBLISHED ||
		resp.GetProblems()[1].GetStatus() != v1.ProblemStatus_PROBLEM_STATUS_ARCHIVED {
		t.Fatalf("unexpected admin list response = %+v, status filter = %q", resp, repo.lastStatus)
	}
}

func TestRestoreProblem(t *testing.T) {
	repo := &adminProblemRepo{}
	svc := NewProblemService(biz.NewProblemUsecase(repo))

	if _, err := svc.RestoreProblem(t.Context(), &v1.RestoreProblemRequest{Slug: "Bad_Slug"}); !errors.IsBadRequest(err) ||
		errors.Reason(err) != v1.ErrorReason_PROBLEM_INVALID_SLUG.String() || repo.restoreSlug != "" {
		t.Fatalf("invalid slug = %v, restored = %q", err, repo.restoreSlug)
	}
	if _, err := svc.RestoreProblem(t.Context(), &v1.RestoreProblemRequest{Slug: "archived-q"}); err != nil || repo.restoreSlug != "archived-q" {
		t.Fatalf("restore = %v, slug = %q", err, repo.restoreSlug)
	}
}

type adminProblemRepo struct {
	biz.ProblemRepo
	calls       int
	listCalls   int
	lastStatus  string
	restoreSlug string
	problem     *biz.Problem
	summaries   []biz.ProblemSummary
}

func (r *adminProblemRepo) GetAdmin(_ context.Context, slug string) (*biz.Problem, error) {
	r.calls++
	if r.problem == nil || r.problem.Slug != slug {
		return nil, biz.ErrProblemNotFound
	}
	return r.problem, nil
}

func (r *adminProblemRepo) ListAdmin(_ context.Context, _ int32, status string, _ int32) ([]biz.ProblemSummary, error) {
	r.listCalls++
	r.lastStatus = status
	return r.summaries, nil
}

func (r *adminProblemRepo) RestoreProblem(_ context.Context, slug string) error {
	r.restoreSlug = slug
	return nil
}

type updateProblemRepo struct {
	biz.ProblemRepo
	updates []biz.ProblemUpdate
}

func (r *updateProblemRepo) UpdatePublished(_ context.Context, slug string, update biz.ProblemUpdate) (*biz.Problem, error) {
	r.updates = append(r.updates, update)
	return &biz.Problem{Slug: slug, No: 42}, nil
}

func TestConvertProblemFunctionModeAndPublicIsolation(t *testing.T) {
	base := &v1.CreateProblemRequest{
		Slug:          "lc-add",
		Title:         "相加",
		Difficulty:    v1.Difficulty_DIFFICULTY_EASY,
		StatementMd:   "返回两数之和",
		TimeLimitMs:   2000,
		MemoryLimitKb: 65536,
		Samples:       []*v1.Sample{{Input: "1\n2", ExpectedOutput: "3"}},
	}

	// ACM 模式禁止携带 drivers。
	acmWithDriver := proto.CloneOf(base)
	acmWithDriver.Drivers = map[string]string{"python": "def run(m, s): return '3'"}
	if _, _, err := convertProblem(acmWithDriver); err == nil {
		t.Fatal("expected ACM problem with drivers to fail validation")
	}

	// 开启 function 模式必须同时提供 python/go 的 templates 和 drivers。
	fnMissing := proto.CloneOf(base)
	fnMissing.EnableFunctionMode = true
	fnMissing.Templates = map[string]string{"python": "class Solution: pass"}
	fnMissing.Drivers = map[string]string{"python": "def run(m, s): return '3'", "go": "package main"}
	if _, _, err := convertProblem(fnMissing); err == nil {
		t.Fatal("expected function problem missing go template to fail validation")
	}

	fnValid := proto.CloneOf(base)
	fnValid.EnableFunctionMode = true
	fnValid.Templates = map[string]string{"python": "class Solution: pass", "go": "func add() int { return 0 }"}
	fnValid.Drivers = map[string]string{"python": "def run(m, s): return '3'", "go": "package main\nfunc leetgoRun(s string) (string, error) { return \"3\", nil }"}
	got, _, err := convertProblem(fnValid)
	if err != nil || len(got.Modes) != 2 || got.Modes[0] != "stdin_stdout" || got.Modes[1] != "function" || got.Drivers["python"] == "" || got.Drivers["go"] == "" {
		t.Fatalf("convertProblem(fnValid) = %+v, %v", got, err)
	}
}

type tier1ProblemRepo struct {
	biz.ProblemRepo
	lastDifficulty int16
	lastFilter     biz.RandomProblemFilter
	lastNoteBody   string
}

func (r *tier1ProblemRepo) ListPublished(_ context.Context, _ int32, _, _ string, difficulty int16, _ int32) ([]biz.ProblemSummary, error) {
	r.lastDifficulty = difficulty
	return nil, nil
}

func (r *tier1ProblemRepo) PickRandomPublished(_ context.Context, filter biz.RandomProblemFilter) (*biz.RandomProblemPick, error) {
	r.lastFilter = filter
	return &biz.RandomProblemPick{Slug: "two-sum", Title: "两数之和", Difficulty: 1, No: 1}, nil
}

func (r *tier1ProblemRepo) UpsertNote(_ context.Context, _ uuid.UUID, slug, content string) (*biz.ProblemNote, error) {
	r.lastNoteBody = content
	now := time.Now().UTC()
	return &biz.ProblemNote{Slug: slug, Content: content, UpdatedAt: &now}, nil
}

func TestTier1ProblemServiceValidation(t *testing.T) {
	repo := &tier1ProblemRepo{}
	svc := NewProblemService(biz.NewProblemUsecase(repo))
	uid := uuid.NewString()

	if _, err := svc.ListProblems(t.Context(), &v1.ListProblemsRequest{Difficulty: v1.Difficulty(99)}); !errors.IsBadRequest(err) {
		t.Fatalf("invalid difficulty = %v, want bad request", err)
	}
	if _, err := svc.ListProblems(t.Context(), &v1.ListProblemsRequest{Difficulty: v1.Difficulty_DIFFICULTY_MEDIUM}); err != nil || repo.lastDifficulty != 2 {
		t.Fatalf("medium difficulty = %d, err = %v", repo.lastDifficulty, err)
	}

	if _, err := svc.PickOwnedRandomProblem(t.Context(), &v1.PickOwnedRandomProblemRequest{ExcludeSlug: "INVALID!"}); !errors.IsBadRequest(err) {
		t.Fatalf("invalid exclude slug = %v, want bad request", err)
	}
	if _, err := svc.PickOwnedRandomProblem(t.Context(), &v1.PickOwnedRandomProblemRequest{UserId: "not-a-uuid"}); !errors.IsBadRequest(err) {
		t.Fatalf("invalid user_id = %v, want bad request", err)
	}
	pick, err := svc.PickOwnedRandomProblem(t.Context(), &v1.PickOwnedRandomProblemRequest{
		UserId: uid, Difficulty: v1.Difficulty_DIFFICULTY_HARD, Tag: " dp ", ExcludeSolved: true, ExcludeSlug: "two-sum",
	})
	if err != nil || pick.GetSlug() != "two-sum" || !repo.lastFilter.HasUser || repo.lastFilter.Tag != "dp" || repo.lastFilter.Difficulty != 3 {
		t.Fatalf("pick = %+v, filter = %+v, err = %v", pick, repo.lastFilter, err)
	}

	if _, err := svc.UpsertOwnedProblemNote(t.Context(), &v1.UpsertOwnedProblemNoteRequest{
		UserId: uid, Slug: "two-sum", Content: "abc\x00def",
	}); !errors.IsBadRequest(err) {
		t.Fatalf("nul note = %v, want bad request", err)
	}
	if _, err := svc.UpsertOwnedProblemNote(t.Context(), &v1.UpsertOwnedProblemNoteRequest{
		UserId: uid, Slug: "two-sum", Content: strings.Repeat("a", biz.MaxProblemNoteBytes+1),
	}); !errors.IsBadRequest(err) {
		t.Fatalf("oversized note = %v, want bad request", err)
	}
	noteResp, err := svc.UpsertOwnedProblemNote(t.Context(), &v1.UpsertOwnedProblemNoteRequest{
		UserId: uid, Slug: "two-sum", Content: "## 复盘\n哈希表一次遍历。",
	})
	if err != nil || noteResp.GetNote().GetContent() != "## 复盘\n哈希表一次遍历。" || repo.lastNoteBody != "## 复盘\n哈希表一次遍历。" {
		t.Fatalf("upsert note = %+v, err = %v", noteResp, err)
	}
}
