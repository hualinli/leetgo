package data

import (
	"context"
	"errors"
	"os"
	"path/filepath"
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

func TestJudgeSchemaMigrationsPostgres(t *testing.T) {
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
	if err := m.Migrate(11); err != nil {
		t.Fatal(err)
	}
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	ctx := t.Context()
	user, err := NewUserRepo(data).CreateUser(ctx, &biz.User{
		Email: "mig@example.com", Nickname: "mig", PasswordHash: "hash",
	})
	if err != nil {
		t.Fatal(err)
	}
	problemID, versionID := newRecordID(), newRecordID()
	if _, err := data.pool.Exec(ctx, `INSERT INTO problem (id, slug, title, difficulty, status)
		VALUES ($1, 'mig-sum', '迁移测试题', 1, 'staging')`, problemID); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, `INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb)
		VALUES ($1, $2, 1, '题面', '{"mode":"stdin_stdout"}', 1000, 65536)`, versionID, problemID); err != nil {
		t.Fatal(err)
	}

	// 11 -> 12 -> 11 -> 12 往返，含仅内联的 hidden 用例在回滚时被安全清理。
	if err := m.Migrate(12); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected)
		VALUES ($1, $2, 'hidden', 1, '1', '1')`, newRecordID(), versionID); err != nil {
		t.Fatalf("insert inline hidden case at v12: %v", err)
	}
	if err := m.Migrate(11); err != nil {
		t.Fatalf("downgrade 12 -> 11 with inline hidden case: %v", err)
	}
	var oldCols, hiddenCount int
	if err := data.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'test_case' AND column_name IN ('sample_input', 'sample_expected')`).
		Scan(&oldCols); err != nil || oldCols != 2 {
		t.Fatalf("v11 sample columns = %d, err = %v", oldCols, err)
	}
	if err := data.pool.QueryRow(ctx, `SELECT count(*) FROM test_case WHERE problem_version_id = $1 AND kind = 'hidden'`, versionID).
		Scan(&hiddenCount); err != nil || hiddenCount != 0 {
		t.Fatalf("hidden cases after downgrade = %d, err = %v", hiddenCount, err)
	}
	if err := m.Migrate(12); err != nil {
		t.Fatalf("re-upgrade 11 -> 12: %v", err)
	}

	// 验证 v12 test_case 约束。
	validCases := []struct {
		name string
		sql  string
	}{
		{"inline hidden", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected) VALUES ($1, $2, 'hidden', 1, '1', '1')`},
		{"inline edge", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected) VALUES ($1, $2, 'edge', 1, '0', '0')`},
		{"ref hidden", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input_ref, expected_ref) VALUES ($1, $2, 'hidden', 2, 'h2.in', 'h2.out')`},
		{"ref edge", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input_ref, expected_ref) VALUES ($1, $2, 'edge', 2, 'e2.in', 'e2.out')`},
	}
	for _, tc := range validCases {
		if _, err := data.pool.Exec(ctx, tc.sql, newRecordID(), versionID); err != nil {
			t.Fatalf("%s failed: %v", tc.name, err)
		}
	}
	invalidCases := []struct {
		name string
		sql  string
	}{
		{"sample with ref", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input_ref, expected_ref) VALUES ($1, $2, 'sample', 1, 's.in', 's.out')`},
		{"both inline and ref", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected, input_ref, expected_ref) VALUES ($1, $2, 'hidden', 3, '1', '1', 'h3.in', 'h3.out')`},
		{"input without expected", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input) VALUES ($1, $2, 'hidden', 4, '1')`},
		{"expected without input", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, expected) VALUES ($1, $2, 'hidden', 5, '1')`},
		{"input_ref without expected_ref", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input_ref) VALUES ($1, $2, 'hidden', 6, 'h6.in')`},
		{"expected_ref without input_ref", `INSERT INTO test_case (id, problem_version_id, kind, ordinal, expected_ref) VALUES ($1, $2, 'hidden', 7, 'h7.out')`},
		{"all null", `INSERT INTO test_case (id, problem_version_id, kind, ordinal) VALUES ($1, $2, 'hidden', 8)`},
	}
	for _, tc := range invalidCases {
		if _, err := data.pool.Exec(ctx, tc.sql, newRecordID(), versionID); err == nil {
			t.Fatalf("%s unexpectedly succeeded", tc.name)
		}
	}

	// 12 -> 13 -> 12 -> 13 往返，含 OLE 裁决与结果约束检查。
	if err := m.Migrate(13); err != nil {
		t.Fatalf("upgrade 12 -> 13: %v", err)
	}
	oleID := newRecordID()
	if _, err := data.pool.Exec(ctx, `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, verdict, time_ms, memory_kb, passed_cases, total_cases, compile_output, failed_case, judged_at)
		VALUES ($1, $2, $3, $4, 'python', 'print(1)', 'judged', 'OLE', 12, 1024, 1, 3, '', '{"kind":"hidden","ordinal":1}'::jsonb, now())`,
		oleID, user.ID, problemID, versionID); err != nil {
		t.Fatalf("insert judged OLE submission: %v", err)
	}
	if _, err := data.pool.Exec(ctx, `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, verdict, judged_at)
		VALUES ($1, $2, $3, $4, 'go', 'package main', 'failed', 'SE', now())`,
		newRecordID(), user.ID, problemID, versionID); err != nil {
		t.Fatalf("insert failed SE submission: %v", err)
	}
	invalidSubmissions := []struct {
		name string
		sql  string
	}{
		{"passed > total", `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, verdict, passed_cases, total_cases, judged_at) VALUES ($1, $2, $3, $4, 'go', 'x', 'judged', 'AC', 4, 3, now())`},
		{"queued with verdict", `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, verdict) VALUES ($1, $2, $3, $4, 'go', 'x', 'queued', 'AC')`},
		{"queued with judged_at", `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, judged_at) VALUES ($1, $2, $3, $4, 'go', 'x', 'queued', now())`},
		{"judged with SE", `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, verdict, judged_at) VALUES ($1, $2, $3, $4, 'go', 'x', 'judged', 'SE', now())`},
		{"judged without judged_at", `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, verdict) VALUES ($1, $2, $3, $4, 'go', 'x', 'judged', 'AC')`},
		{"failed with AC", `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, verdict, judged_at) VALUES ($1, $2, $3, $4, 'go', 'x', 'failed', 'AC', now())`},
	}
	for _, tc := range invalidSubmissions {
		if _, err := data.pool.Exec(ctx, tc.sql, newRecordID(), user.ID, problemID, versionID); err == nil {
			t.Fatalf("%s unexpectedly succeeded", tc.name)
		}
	}

	if err := m.Migrate(12); err != nil {
		t.Fatalf("downgrade 13 -> 12 with OLE row: %v", err)
	}
	var downgradedVerdict string
	if err := data.pool.QueryRow(ctx, `SELECT verdict FROM submission WHERE id = $1`, oleID).Scan(&downgradedVerdict); err != nil || downgradedVerdict != "RE" {
		t.Fatalf("downgraded OLE verdict = %q, err = %v, want RE", downgradedVerdict, err)
	}
	if err := m.Migrate(13); err != nil {
		t.Fatalf("re-upgrade 12 -> 13: %v", err)
	}

	// 验证 db/seed/problems.sql 重复执行幂等，且包含 6 sample / 3 hidden / 6 edge。
	seedSQL, err := os.ReadFile(filepath.Join("..", "..", "db", "seed", "problems.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for round := 1; round <= 2; round++ {
		if _, err := data.pool.Exec(ctx, string(seedSQL)); err != nil {
			t.Fatalf("execute seed SQL round %d: %v", round, err)
		}
		var problems, samples, hidden, edge int
		err := data.pool.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM problem WHERE slug IN ('range-sum-queries', 'longest-budget-window', 'minimum-grid-route-cost')),
			(SELECT count(*) FROM test_case c JOIN problem p ON p.current_version_id = c.problem_version_id
				WHERE p.slug IN ('range-sum-queries', 'longest-budget-window', 'minimum-grid-route-cost') AND c.kind = 'sample'),
			(SELECT count(*) FROM test_case c JOIN problem p ON p.current_version_id = c.problem_version_id
				WHERE p.slug IN ('range-sum-queries', 'longest-budget-window', 'minimum-grid-route-cost') AND c.kind = 'hidden'),
			(SELECT count(*) FROM test_case c JOIN problem p ON p.current_version_id = c.problem_version_id
				WHERE p.slug IN ('range-sum-queries', 'longest-budget-window', 'minimum-grid-route-cost') AND c.kind = 'edge')`).
			Scan(&problems, &samples, &hidden, &edge)
		if err != nil || problems != 3 || samples != 6 || hidden != 3 || edge != 6 {
			t.Fatalf("seed round %d counts = (%d problems, %d sample, %d hidden, %d edge), %v", round, problems, samples, hidden, edge, err)
		}
	}
}
