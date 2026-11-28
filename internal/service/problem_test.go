package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v3/errors"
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
	got, err := svc.CreateProblem(t.Context(), valid)
	if err != nil || got.GetNo() != 42 || got.GetMode() != "stdin_stdout" || got.GetTitle() != "两数相加" || repo.calls != 1 {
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
		Mode: "stdin_stdout", TimeLimitMS: 1000, MemoryLimitKB: 65536, No: 7, Version: 3,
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
		len(got.GetSamples()) != 1 || len(got.GetHiddenCases()) != 1 || len(got.GetEdgeCases()) != 1 ||
		got.GetHiddenCases()[0].GetExpectedOutput() != "30\n" || got.GetEdgeCases()[0].GetInput() != "0 0\n" {
		t.Fatalf("unexpected admin problem = %+v", got)
	}
}

type adminProblemRepo struct {
	biz.ProblemRepo
	calls   int
	problem *biz.Problem
}

func (r *adminProblemRepo) GetPublishedAdmin(_ context.Context, slug string) (*biz.Problem, error) {
	r.calls++
	if r.problem == nil || r.problem.Slug != slug {
		return nil, biz.ErrProblemNotFound
	}
	return r.problem, nil
}

type updateProblemRepo struct {
	biz.ProblemRepo
	updates []biz.ProblemUpdate
}

func (r *updateProblemRepo) UpdatePublished(_ context.Context, slug string, update biz.ProblemUpdate) (*biz.Problem, error) {
	r.updates = append(r.updates, update)
	return &biz.Problem{Slug: slug, No: 42}, nil
}
