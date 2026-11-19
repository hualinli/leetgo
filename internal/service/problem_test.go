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
		Samples: []*v1.Sample{{Input: "1 2\n", ExpectedOutput: "3\n"}},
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
}

type publishProblemRepo struct {
	biz.ProblemRepo
	calls int
	tags  []string
}

func (r *publishProblemRepo) CreatePublished(_ context.Context, _ biz.Problem, tags []string) (int32, error) {
	r.calls++
	r.tags = tags
	return 42, nil
}

func TestUpdateProblemSelectsOnlyMaskedContent(t *testing.T) {
	repo := &updateProblemRepo{}
	svc := NewProblemService(biz.NewProblemUsecase(repo))
	for _, req := range []*v1.UpdateProblemRequest{
		{Slug: "sum", StatementMd: "题面"},
		{Slug: "sum", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}},
		{Slug: "sum", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"samples.input"}}},
		{Slug: "sum", StatementMd: "  ", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"statement_md"}}},
		{Slug: "sum", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"samples"}}},
		{Slug: "sum", Samples: []*v1.Sample{nil}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"samples"}}},
	} {
		_, err := svc.UpdateProblem(t.Context(), req)
		if !errors.IsBadRequest(err) || errors.Reason(err) != v1.ErrorReason_PROBLEM_INVALID_CONTENT.String() || len(repo.updates) != 0 {
			t.Fatalf("update %v returned %v, repository updates = %d", req, err, len(repo.updates))
		}
	}

	const statement = "新题面\n"
	for _, paths := range [][]string{{"statement_md"}, {"samples"}, {"statement_md", "samples"}} {
		response, err := svc.UpdateProblem(t.Context(), &v1.UpdateProblemRequest{
			Slug: "sum", StatementMd: statement, Samples: []*v1.Sample{{Input: "1 2\n", ExpectedOutput: "3\n"}},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: paths},
		})
		if err != nil || response.GetSlug() != "sum" || response.GetNo() != 42 {
			t.Fatalf("update %v = %v, %v", paths, response, err)
		}
	}
	first, second, third := repo.updates[0], repo.updates[1], repo.updates[2]
	if first.StatementMD == nil || *first.StatementMD != statement || first.Samples != nil ||
		second.StatementMD != nil || len(second.Samples) != 1 || second.Samples[0].Input != "1 2\n" ||
		third.StatementMD == nil || *third.StatementMD != statement || len(third.Samples) != 1 {
		t.Fatalf("unexpected masked updates: %+v", repo.updates)
	}
}

type updateProblemRepo struct {
	biz.ProblemRepo
	updates []biz.ProblemUpdate
}

func (r *updateProblemRepo) UpdatePublished(_ context.Context, slug string, update biz.ProblemUpdate) (*biz.Problem, error) {
	r.updates = append(r.updates, update)
	return &biz.Problem{Slug: slug, No: 42}, nil
}
