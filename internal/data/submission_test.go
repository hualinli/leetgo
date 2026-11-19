package data

import (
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
	first, err := submissions.CreateSubmission(ctx, owner.ID, input)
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
	second, err := submissions.CreateSubmission(ctx, owner.ID, input)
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
	if _, err := submissions.CreateSubmission(ctx, owner.ID, input); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("submit archived problem = %v, want problem not found", err)
	}
	got, err := submissions.GetOwnedSubmission(ctx, owner.ID, first.ID)
	if err != nil || *got != *first {
		t.Fatalf("read archived problem's submission = %+v, %v, want %+v", got, err, first)
	}
}
