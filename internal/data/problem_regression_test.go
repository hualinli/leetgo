package data

import (
	"errors"
	"os"
	"testing"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
)

func newProblemTestDB(t *testing.T) *Data {
	d, c, e := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: isolatedTestDSN(t), AutoMigrate: true}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(c)
	return d
}

func TestSubmissionRetryAfterArchive(t *testing.T) {
	d := newProblemTestDB(t)
	ctx := t.Context()
	p := NewProblemRepo(d)
	s := NewSubmissionRepo(d)
	u, e := NewUserRepo(d).CreateUser(ctx, &biz.User{Email: "r@example.com", Nickname: "r", PasswordHash: "test"})
	if e != nil {
		t.Fatal(e)
	}
	_, e = p.CreatePublished(ctx, biz.Problem{Slug: "audit", Title: "test", Difficulty: 1, StatementMD: "test", Modes: []string{"stdin_stdout"}, TimeLimitMS: 1000, MemoryLimitKB: 65536, Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}}}, nil)
	if e != nil {
		t.Fatal(e)
	}
	b := biz.Submission{Slug: "audit", Language: "python", Source: "print(1)", RequestID: "same-request"}
	first, _, e := s.CreateSubmission(ctx, u.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	if e = p.ArchiveProblem(ctx, b.Slug); e != nil {
		t.Fatal(e)
	}
	again, job, e := s.CreateSubmission(ctx, u.ID, b)
	if e != nil || again == nil || again.ID != first.ID || job != "" {
		t.Errorf("committed submission not recovered after archive: %v", e)
	}
	b.Source = "print(2)"
	if _, _, err := s.CreateSubmission(ctx, u.ID, b); !errors.Is(err, biz.ErrSubmissionRequestIDConflict) {
		t.Fatalf("changed payload: %v", err)
	}
	b.RequestID = "new-request"
	if _, _, err := s.CreateSubmission(ctx, u.ID, b); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("new request: %v", err)
	}
}

func TestSeedAfterEdit(t *testing.T) {
	d := newProblemTestDB(t)
	ctx := t.Context()
	sql, e := os.ReadFile("../../db/seed/problems.sql")
	if e != nil {
		t.Fatal(e)
	}
	seed := func() error { _, e := d.pool.Exec(ctx, string(sql)); return e }
	if e = seed(); e != nil {
		t.Fatal(e)
	}
	if e = seed(); e != nil {
		t.Fatal("unchanged seed", e)
	}
	text := "edited"
	if _, e = NewProblemRepo(d).UpdatePublished(ctx, "range-sum-queries", biz.ProblemUpdate{StatementMD: &text}); e != nil {
		t.Fatal(e)
	}
	if e = seed(); e != nil {
		t.Errorf("SEED: import after edit failed: %v", e)
	}
}

func TestSeedExistingSlug(t *testing.T) {
	d := newProblemTestDB(t)
	ctx := t.Context()
	_, err := NewProblemRepo(d).CreatePublished(ctx, biz.Problem{
		Slug: "range-sum-queries", Title: "Echo", Difficulty: 1, StatementMD: "Echo the input unchanged.", Modes: []string{"stdin_stdout"}, TimeLimitMS: 1000, MemoryLimitKB: 65536,
		Samples: []biz.ProblemSample{{Input: "42", ExpectedOutput: "42"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	sql, err := os.ReadFile("../../db/seed/problems.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.pool.Exec(ctx, string(sql)); err != nil {
		t.Fatal(err)
	}
	var count int
	err = d.pool.QueryRow(ctx, `SELECT count(*) FROM reference_solution r JOIN problem p ON p.current_version_id=r.problem_version_id WHERE p.slug='range-sum-queries' AND p.title='Echo' AND r.approved`).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("SLUG: unrelated Echo version received %d approved seed solutions", count)
	}
}
