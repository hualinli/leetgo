package data

import (
	"context"
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/hualinli/leetgo/db/migrations"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
)

func TestSubmissionMigrationPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.Migrate(9); err != nil {
		t.Fatal(err)
	}
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	for _, version := range []uint{10, 9, 10} {
		if err := m.Migrate(version); err != nil {
			t.Fatal(err)
		}
		var exists bool
		err := data.pool.QueryRow(t.Context(), "SELECT to_regclass('submission') IS NOT NULL").Scan(&exists)
		if err != nil || exists != (version == 10) {
			t.Fatalf("migration version %d: table exists = %t, error = %v", version, exists, err)
		}
	}
}

func TestSubmissionRepoPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()
	users := NewUserRepo(data)
	owner, err := users.CreateUser(ctx, &biz.User{Email: "owner@example.com", Nickname: "owner", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := users.CreateUser(ctx, &biz.User{Email: "other@example.com", Nickname: "other", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	problems := NewProblemRepo(data)
	const slug = "sum"
	_, err = problems.CreatePublished(ctx, biz.Problem{
		Slug: slug, Title: "求和", Difficulty: 1, StatementMD: "原题面", Mode: "stdin_stdout",
		TimeLimitMS: 1000, MemoryLimitKB: 65536, Samples: []biz.ProblemSample{{Input: "1 2", ExpectedOutput: "3"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	submissions := NewSubmissionRepo(data)
	input := biz.Submission{Slug: slug, Language: "python", Source: "print(3)\n"}
	if _, err := data.pool.Exec(ctx, "ALTER TABLE judge_job ADD CONSTRAINT reject_judge_job CHECK (false)"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := submissions.CreateSubmission(ctx, owner.ID, input); err == nil {
		t.Fatal("submission succeeded with a rejected job")
	}
	var count int
	if err := data.pool.QueryRow(ctx, "SELECT count(*) FROM submission").Scan(&count); err != nil || count != 0 {
		t.Fatalf("submissions after job insert failed = %d, error = %v", count, err)
	}
	if _, err := data.pool.Exec(ctx, "ALTER TABLE judge_job DROP CONSTRAINT reject_judge_job"); err != nil {
		t.Fatal(err)
	}

	first, firstJobID, err := submissions.CreateSubmission(ctx, owner.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if first.State != "queued" || first.Verdict != "" || first.CreatedAt.IsZero() || first.Source != input.Source {
		t.Fatalf("unexpected first submission: %+v", first)
	}
	if _, err := submissions.GetOwnedSubmission(ctx, other.ID, first.ID); !errors.Is(err, biz.ErrSubmissionNotFound) {
		t.Fatalf("get another user's submission = %v, want not found", err)
	}

	statement := "新题面"
	if _, err := problems.UpdatePublished(ctx, slug, biz.ProblemUpdate{StatementMD: &statement}); err != nil {
		t.Fatal(err)
	}
	second, secondJobID, err := submissions.CreateSubmission(ctx, owner.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	var currentVersionID string
	if err := data.pool.QueryRow(ctx, `SELECT current_version_id FROM problem WHERE slug = $1`, slug).Scan(&currentVersionID); err != nil {
		t.Fatal(err)
	}
	if second.ProblemVersionID != currentVersionID || second.ProblemVersionID == first.ProblemVersionID {
		t.Fatalf("second submission version = %s, want current version %s distinct from %s", second.ProblemVersionID, currentVersionID, first.ProblemVersionID)
	}
	if err := problems.ArchiveProblem(ctx, slug); err != nil {
		t.Fatal(err)
	}
	if _, _, err := submissions.CreateSubmission(ctx, owner.ID, input); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("submit archived problem = %v, want problem not found", err)
	}
	got, err := submissions.GetOwnedSubmission(ctx, owner.ID, first.ID)
	if err != nil || *got != *first {
		t.Fatalf("read archived problem's submission = %+v, %v, want %+v", got, err, first)
	}

	jobs := NewSubmissionJobRepo(data)
	unavailable := errors.New("broker unavailable")
	var failedJob string
	err = jobs.PublishSubmissionJob(ctx, secondJobID, func(_ context.Context, id string) error {
		failedJob = id
		return unavailable
	})
	if !errors.Is(err, unavailable) || failedJob != secondJobID || failedJob == "" {
		t.Fatalf("failed publish: job = %q, want %q, error = %v", failedJob, secondJobID, err)
	}
	var retriedJobs []string
	confirm := func(_ context.Context, id string) error {
		retriedJobs = append(retriedJobs, id)
		return nil
	}
	for range 2 {
		if err := jobs.PublishSubmissionJob(ctx, secondJobID, confirm); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []bool{true, false} {
		if published, err := jobs.PublishNextSubmissionJob(ctx, confirm); err != nil || published != want {
			t.Fatalf("dispatch = %t, want %t, error = %v", published, want, err)
		}
	}
	if len(retriedJobs) != 2 || retriedJobs[0] != secondJobID || retriedJobs[1] != firstJobID {
		t.Fatalf("published jobs = %v, want %q followed by %q", retriedJobs, secondJobID, firstJobID)
	}
}
