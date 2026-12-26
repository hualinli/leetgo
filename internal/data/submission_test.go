package data

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
	"github.com/hualinli/leetgo/db/migrations"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/jackc/pgx/v5"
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
		Slug: slug, Title: "求和", Difficulty: 1, StatementMD: "原题面", Modes: []string{"stdin_stdout"},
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
	if err := m.Up(); err != nil {
		t.Fatalf("migrate to latest before running seed SQL: %v", err)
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
	// 构造题面不同、少一条用例的旧版本，重导后应保留原快照。
	if _, err := data.pool.Exec(ctx, `UPDATE problem_version SET statement_md = '旧题面'
		WHERE id = (SELECT current_version_id FROM problem WHERE slug = 'range-sum-queries');
		DELETE FROM test_case WHERE kind = 'hidden' AND ordinal = 1
		AND problem_version_id = (SELECT current_version_id FROM problem WHERE slug = 'range-sum-queries')`); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, string(seedSQL)); err != nil {
		t.Fatal(err)
	}
	var unchanged bool
	if err := data.pool.QueryRow(ctx, `SELECT v.statement_md = '旧题面'
		AND NOT EXISTS (SELECT 1 FROM test_case WHERE problem_version_id = v.id AND kind = 'hidden' AND ordinal = 1)
		FROM problem_version v JOIN problem p ON p.current_version_id = v.id
		WHERE p.slug = 'range-sum-queries'`).Scan(&unchanged); err != nil || !unchanged {
		t.Fatalf("seed modified published version: unchanged=%t err=%v", unchanged, err)
	}
}

func TestSubmissionJudgeLifecyclePostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()

	user, err := NewUserRepo(data).CreateUser(ctx, &biz.User{
		Email: "judge@example.com", Nickname: "judge", PasswordHash: "hash",
	})
	if err != nil {
		t.Fatal(err)
	}
	problems := NewProblemRepo(data)
	const slug = "judge-sum"
	if _, err := problems.CreatePublished(ctx, biz.Problem{
		Slug: slug, Title: "判题求和", Difficulty: 1, StatementMD: "求两数和", Modes: []string{"stdin_stdout"},
		TimeLimitMS: 1500, MemoryLimitKB: 65536,
		Samples: []biz.ProblemSample{
			{Input: "1 2\n", ExpectedOutput: "3\n"},
			{Input: "0 0\n", ExpectedOutput: "0\n"},
		},
	}, nil); err != nil {
		t.Fatal(err)
	}
	var versionID string
	if err := data.pool.QueryRow(ctx, `SELECT current_version_id FROM problem WHERE slug = $1`, slug).Scan(&versionID); err != nil {
		t.Fatal(err)
	}
	// 插入一条 edge 与一条 hidden，故意不按展示顺序插入以验证服务端排序逻辑（sample -> hidden -> edge）。
	if _, err := data.pool.Exec(ctx, `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected)
		VALUES ($1, $3, 'edge', 1, E'-1 1\n', E'0\n'), ($2, $3, 'hidden', 1, E'10 20\n', E'30\n')`,
		newRecordID(), newRecordID(), versionID); err != nil {
		t.Fatal(err)
	}

	submissions := NewSubmissionRepo(data)
	sub1, job1, err := submissions.CreateSubmission(ctx, user.ID, biz.Submission{
		Slug: slug, Language: "go", Source: "package main\nfunc main(){}\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	sub2, job2, err := submissions.CreateSubmission(ctx, user.ID, biz.Submission{
		Slug: slug, Language: "python", Source: "print(1)\n",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 验证 GetJudgeTask。
	task, err := submissions.GetJudgeTask(ctx, job1)
	if err != nil {
		t.Fatal(err)
	}
	wantTask := &biz.JudgeTask{
		JobID: job1, SubmissionID: sub1.ID, ProblemVersionID: versionID,
		Language: "go", Source: "package main\nfunc main(){}\n",
		State: "queued", Mode: "stdin_stdout", TimeLimitMS: 1500, MemoryLimitKB: 65536,
	}
	if !reflect.DeepEqual(task, wantTask) {
		t.Fatalf("GetJudgeTask = %+v, want %+v", task, wantTask)
	}
	if _, err := submissions.GetJudgeTask(ctx, newRecordID()); !errors.Is(err, biz.ErrSubmissionNotFound) {
		t.Fatalf("GetJudgeTask missing = %v, want not found", err)
	}

	// 验证 ListProblemVersionTestCases 顺序与异常兜底。
	cases, err := submissions.ListProblemVersionTestCases(ctx, versionID)
	if err != nil {
		t.Fatal(err)
	}
	wantCases := []biz.JudgeTestCase{
		{Kind: "sample", Ordinal: 1, Input: "1 2\n", Expected: "3\n"},
		{Kind: "sample", Ordinal: 2, Input: "0 0\n", Expected: "0\n"},
		{Kind: "hidden", Ordinal: 1, Input: "10 20\n", Expected: "30\n"},
		{Kind: "edge", Ordinal: 1, Input: "-1 1\n", Expected: "0\n"},
	}
	if !reflect.DeepEqual(cases, wantCases) {
		t.Fatalf("ListProblemVersionTestCases = %+v, want %+v", cases, wantCases)
	}
	if _, err := submissions.ListProblemVersionTestCases(ctx, newRecordID()); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("ListProblemVersionTestCases missing = %v, want problem not found", err)
	}

	// 另建一个含外部 ref 的题目版本，验证不会静默返回空字符串。
	if _, err := problems.CreatePublished(ctx, biz.Problem{
		Slug: "ref-only-problem", Title: "引用用例", Difficulty: 1, StatementMD: "测试", Modes: []string{"stdin_stdout"},
		TimeLimitMS: 1000, MemoryLimitKB: 65536, Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}},
	}, nil); err != nil {
		t.Fatal(err)
	}
	var refVersionID string
	if err := data.pool.QueryRow(ctx, `SELECT current_version_id FROM problem WHERE slug = 'ref-only-problem'`).Scan(&refVersionID); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input_ref, expected_ref)
		VALUES ($1, $2, 'hidden', 1, 's3://bucket/in', 's3://bucket/out')`, newRecordID(), refVersionID); err != nil {
		t.Fatal(err)
	}
	if _, err := submissions.ListProblemVersionTestCases(ctx, refVersionID); err == nil {
		t.Fatal("expected error when test case lacks inline content")
	}

	// 验证 ReportJudgeResult（含 0ms、失败详情回读与幂等重投不覆盖）。
	zero := int32(0)
	mem := int32(1024)
	passed := int32(1)
	total := int32(4)
	failedCase := &biz.SubmissionFailedCase{
		Kind: "hidden", Ordinal: 1, Input: "10 20\n", Expected: "30\n", Actual: "0\x00\n", Stderr: "debug\x00", Truncated: true,
	}
	applied, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
		JobID: job1, State: "judged", Verdict: "WA",
		TimeMS: &zero, MemoryKB: &mem, PassedCases: &passed, TotalCases: &total,
		FailedCase: failedCase,
	})
	if err != nil || applied != sub1.ID {
		t.Fatalf("ReportJudgeResult first = %q, %v", applied, err)
	}

	failedCase.Actual = "0\\x00\n"
	failedCase.Stderr = "debug\\x00"
	got1, err := submissions.GetOwnedSubmission(ctx, user.ID, sub1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got1.State != "judged" || got1.Verdict != "WA" || got1.JudgedAt == nil ||
		got1.TimeMS == nil || *got1.TimeMS != 0 ||
		got1.MemoryKB == nil || *got1.MemoryKB != 1024 ||
		got1.PassedCases == nil || *got1.PassedCases != 1 ||
		got1.TotalCases == nil || *got1.TotalCases != 4 ||
		!reflect.DeepEqual(got1.FailedCase, failedCase) {
		t.Fatalf("unexpected GetOwnedSubmission after report: %+v", got1)
	}
	taskAfter, err := submissions.GetJudgeTask(ctx, job1)
	if err != nil || taskAfter.State != "judged" {
		t.Fatalf("GetJudgeTask after report = %+v, %v", taskAfter, err)
	}

	// 重复回写尝试改判为 AC，应幂等返回空提交 ID 且不覆盖已落库裁决。
	allPassed := int32(4)
	appliedAgain, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
		JobID: job1, State: "judged", Verdict: "AC",
		TimeMS: &zero, MemoryKB: &mem, PassedCases: &allPassed, TotalCases: &total,
	})
	if err != nil || appliedAgain != "" {
		t.Fatalf("duplicate ReportJudgeResult = %q, %v, want empty ID, nil", appliedAgain, err)
	}
	got1After, err := submissions.GetOwnedSubmission(ctx, user.ID, sub1.ID)
	if err != nil || got1After.Verdict != "WA" || !reflect.DeepEqual(got1After.FailedCase, failedCase) {
		t.Fatalf("duplicate report mutated submission: %+v, %v", got1After, err)
	}

	// 未知 jobID 返回 not found。
	if _, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
		JobID: newRecordID(), State: "failed", Verdict: "SE",
	}); !errors.Is(err, biz.ErrSubmissionNotFound) {
		t.Fatalf("ReportJudgeResult missing job = %v, want not found", err)
	}

	// 验证 failed / SE 且可选指标为 nil。
	applied2, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
		JobID: job2, State: "failed", Verdict: "SE",
	})
	if err != nil || applied2 != sub2.ID {
		t.Fatalf("ReportJudgeResult SE = %q, %v", applied2, err)
	}
	got2, err := submissions.GetOwnedSubmission(ctx, user.ID, sub2.ID)
	if err != nil || got2.State != "failed" || got2.Verdict != "SE" || got2.JudgedAt == nil ||
		got2.TimeMS != nil || got2.MemoryKB != nil || got2.PassedCases != nil || got2.TotalCases != nil || got2.FailedCase != nil {
		t.Fatalf("unexpected failed/SE submission: %+v, %v", got2, err)
	}
}

func TestUserProblemStatusMigrationPostgres(t *testing.T) {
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
	if err := m.Migrate(13); err != nil {
		t.Fatal(err)
	}
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	ctx := t.Context()
	users := NewUserRepo(data)
	user1, err := users.CreateUser(ctx, &biz.User{Email: "status-u1@example.com", Nickname: "u1", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	user2, err := users.CreateUser(ctx, &biz.User{Email: "status-u2@example.com", Nickname: "u2", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}

	for _, item := range []struct {
		slug, title string
	}{
		{"mig-prob-a", "迁移题 A"},
		{"mig-prob-b", "迁移题 B"},
		{"mig-prob-c", "迁移题 C"},
	} {
		// 使用 v13 表结构直接写入历史测试题（此时尚未新增 drivers 列）。
		pid, vid := newRecordID(), newRecordID()
		if _, err := data.pool.Exec(ctx, `INSERT INTO problem (id, slug, title, difficulty, tags, status) VALUES ($1, $2, $3, 1, '[]'::jsonb, 'staging')`, pid, item.slug, item.title); err != nil {
			t.Fatal(err)
		}
		if _, err := data.pool.Exec(ctx, `INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb, templates) VALUES ($1, $2, 1, '题面', '{"mode":"stdin_stdout"}'::jsonb, 1000, 65536, '{}'::jsonb)`, vid, pid); err != nil {
			t.Fatal(err)
		}
		if _, err := data.pool.Exec(ctx, `UPDATE problem SET current_version_id = $2, status = 'published' WHERE id = $1`, pid, vid); err != nil {
			t.Fatal(err)
		}
	}

	problemIDs := map[string]string{}
	versionIDs := map[string]string{}
	for _, slug := range []string{"mig-prob-a", "mig-prob-b", "mig-prob-c"} {
		var pid, vid string
		if err := data.pool.QueryRow(ctx, `SELECT id, current_version_id FROM problem WHERE slug = $1`, slug).Scan(&pid, &vid); err != nil {
			t.Fatal(err)
		}
		problemIDs[slug] = pid
		versionIDs[slug] = vid
	}

	tWA := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	tAC1 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	tAC2 := time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC)
	insertSub := func(uid uuid.UUID, slug, state string, verdict *string, judgedAt *time.Time) {
		if _, err := data.pool.Exec(ctx, `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, verdict, judged_at)
			VALUES ($1, $2, $3, $4, 'python', 'print(1)', $5, $6, $7)`,
			newRecordID(), uid, problemIDs[slug], versionIDs[slug], state, verdict, judgedAt); err != nil {
			t.Fatalf("insert historical submission (%s, %s): %v", slug, state, err)
		}
	}
	strPtr := func(s string) *string { return &s }

	// user1: prob-a 有 WA + 两笔不同时间的 AC；prob-b 仅 WA + SE；prob-c 仅 SE + queued。
	insertSub(user1.ID, "mig-prob-a", "judged", strPtr("WA"), &tWA)
	insertSub(user1.ID, "mig-prob-a", "judged", strPtr("AC"), &tAC1)
	insertSub(user1.ID, "mig-prob-a", "judged", strPtr("AC"), &tAC2)
	insertSub(user1.ID, "mig-prob-b", "judged", strPtr("WA"), &tWA)
	insertSub(user1.ID, "mig-prob-b", "failed", strPtr("SE"), &tAC1)
	insertSub(user1.ID, "mig-prob-c", "failed", strPtr("SE"), &tAC1)
	insertSub(user1.ID, "mig-prob-c", "queued", nil, nil)
	// user2: prob-a 仅 WA。
	insertSub(user2.ID, "mig-prob-a", "judged", strPtr("WA"), &tWA)

	verifyBackfill := func() {
		var exists bool
		if err := data.pool.QueryRow(ctx, `SELECT to_regclass('user_problem_status') IS NOT NULL`).Scan(&exists); err != nil || !exists {
			t.Fatalf("user_problem_status exists = %t, err = %v", exists, err)
		}

		type rowKey struct {
			uid  uuid.UUID
			slug string
		}
		got := map[rowKey]biz.UserProblemStatus{}
		rows, err := data.pool.Query(ctx, `SELECT ups.user_id, p.slug, ups.status, ups.first_ac_at
			FROM user_problem_status ups JOIN problem p ON p.id = ups.problem_id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var uid uuid.UUID
			var slug, status string
			var firstAC *time.Time
			if err := rows.Scan(&uid, &slug, &status, &firstAC); err != nil {
				t.Fatal(err)
			}
			got[rowKey{uid: uid, slug: slug}] = biz.UserProblemStatus{Slug: slug, Status: status, FirstACAt: firstAC}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}

		if len(got) != 3 {
			t.Fatalf("backfilled row count = %d, want 3: %+v", len(got), got)
		}
		u1a, ok := got[rowKey{uid: user1.ID, slug: "mig-prob-a"}]
		if !ok || u1a.Status != "solved" || u1a.FirstACAt == nil || !u1a.FirstACAt.Equal(tAC1) {
			t.Fatalf("user1 prob-a = %+v, ok=%t, want solved at %v", u1a, ok, tAC1)
		}
		u1b, ok := got[rowKey{uid: user1.ID, slug: "mig-prob-b"}]
		if !ok || u1b.Status != "attempted" || u1b.FirstACAt != nil {
			t.Fatalf("user1 prob-b = %+v, ok=%t, want attempted with nil first_ac_at", u1b, ok)
		}
		u2a, ok := got[rowKey{uid: user2.ID, slug: "mig-prob-a"}]
		if !ok || u2a.Status != "attempted" || u2a.FirstACAt != nil {
			t.Fatalf("user2 prob-a = %+v, ok=%t, want attempted with nil first_ac_at", u2a, ok)
		}
	}

	if err := m.Migrate(14); err != nil {
		t.Fatalf("upgrade 13 -> 14: %v", err)
	}
	verifyBackfill()

	// 验证 CHECK 约束拦截非法状态与时间戳组合。
	invalidStatuses := []struct {
		name      string
		status    string
		firstACAt *time.Time
	}{
		{"attempted with first_ac_at", "attempted", &tAC1},
		{"solved without first_ac_at", "solved", nil},
		{"unknown status", "unknown", nil},
	}
	for _, tc := range invalidStatuses {
		if _, err := data.pool.Exec(ctx, `INSERT INTO user_problem_status (user_id, problem_id, status, first_ac_at)
			VALUES ($1, $2, $3, $4)`, user1.ID, problemIDs["mig-prob-c"], tc.status, tc.firstACAt); err == nil {
			t.Fatalf("%s unexpectedly succeeded", tc.name)
		}
	}

	// 验证 14 -> 13 -> 14 往返回滚与再回填。
	if err := m.Migrate(13); err != nil {
		t.Fatalf("downgrade 14 -> 13: %v", err)
	}
	var stillExists bool
	if err := data.pool.QueryRow(ctx, `SELECT to_regclass('user_problem_status') IS NOT NULL`).Scan(&stillExists); err != nil || stillExists {
		t.Fatalf("table still exists after downgrade = %t, err = %v", stillExists, err)
	}
	if err := m.Migrate(14); err != nil {
		t.Fatalf("re-upgrade 13 -> 14: %v", err)
	}
	verifyBackfill()
}

func TestUserProblemStatusLifecyclePostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()

	users := NewUserRepo(data)
	user1, err := users.CreateUser(ctx, &biz.User{Email: "life-u1@example.com", Nickname: "u1", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	user2, err := users.CreateUser(ctx, &biz.User{Email: "life-u2@example.com", Nickname: "u2", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}

	problems := NewProblemRepo(data)
	for i, slug := range []string{"life-a", "life-b", "life-c", "life-archived"} {
		diff := int16(i%3 + 1)
		if slug == "life-archived" {
			diff = 2
		}
		if _, err := problems.CreatePublished(ctx, biz.Problem{
			Slug: slug, Title: "标题-" + slug, Difficulty: diff, StatementMD: "题面", Modes: []string{"stdin_stdout"},
			TimeLimitMS: 1000, MemoryLimitKB: 65536, Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}},
		}, nil); err != nil {
			t.Fatal(err)
		}
	}

	submissions := NewSubmissionRepo(data)
	submitAndReport := func(uid uuid.UUID, slug, state, verdict string) (string, bool) {
		sub, jobID, err := submissions.CreateSubmission(ctx, uid, biz.Submission{
			Slug: slug, Language: "python", Source: "print(1)\n",
		})
		if err != nil {
			t.Fatalf("CreateSubmission(%s): %v", slug, err)
		}
		if state == "" {
			return jobID, false
		}
		applied, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
			JobID: jobID, State: state, Verdict: verdict,
		})
		if err != nil {
			t.Fatalf("ReportJudgeResult(%s, %s/%s): %v", sub.ID, state, verdict, err)
		}
		return jobID, applied != ""
	}
	lookupStatus := func(uid uuid.UUID, slug string) (string, *time.Time, bool) {
		var status string
		var firstAC *time.Time
		err := data.pool.QueryRow(ctx, `SELECT ups.status, ups.first_ac_at
			FROM user_problem_status ups
			JOIN problem p ON p.id = ups.problem_id
			WHERE ups.user_id = $1 AND p.slug = $2`, uid, slug).Scan(&status, &firstAC)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, false
		}
		if err != nil {
			t.Fatal(err)
		}
		return status, firstAC, true
	}

	// 1. queued 与 failed/SE 均不写 user_problem_status。
	jobSE, _ := submitAndReport(user1.ID, "life-a", "", "")
	if _, _, ok := lookupStatus(user1.ID, "life-a"); ok {
		t.Fatal("queued submission unexpectedly wrote user_problem_status")
	}
	if applied, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{JobID: jobSE, State: "failed", Verdict: "SE"}); err != nil || applied == "" {
		t.Fatalf("ReportJudgeResult SE = %q, %v", applied, err)
	}
	if _, _, ok := lookupStatus(user1.ID, "life-a"); ok {
		t.Fatal("failed/SE submission unexpectedly wrote user_problem_status")
	}

	// 2. 首次 WA 写入 attempted，重复投递同 job 的 AC 不覆盖且不升级 status。
	jobWA1, applied := submitAndReport(user1.ID, "life-a", "judged", "WA")
	if !applied {
		t.Fatal("WA1 was not applied")
	}
	if status, firstAC, ok := lookupStatus(user1.ID, "life-a"); !ok || status != "attempted" || firstAC != nil {
		t.Fatalf("after WA1: ok=%t status=%q firstAC=%v", ok, status, firstAC)
	}
	if appliedDup, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{JobID: jobWA1, State: "judged", Verdict: "AC"}); err != nil || appliedDup != "" {
		t.Fatalf("duplicate AC report on WA1 = %q, %v, want empty ID, nil", appliedDup, err)
	}
	if status, firstAC, ok := lookupStatus(user1.ID, "life-a"); !ok || status != "attempted" || firstAC != nil {
		t.Fatalf("after duplicate AC on WA1: ok=%t status=%q firstAC=%v", ok, status, firstAC)
	}

	// 3. 再次 TLE 保持 attempted。
	if _, applied := submitAndReport(user1.ID, "life-a", "judged", "TLE"); !applied {
		t.Fatal("TLE was not applied")
	}
	if status, firstAC, ok := lookupStatus(user1.ID, "life-a"); !ok || status != "attempted" || firstAC != nil {
		t.Fatalf("after TLE: ok=%t status=%q firstAC=%v", ok, status, firstAC)
	}

	// 4. 首次 AC 升级为 solved，first_ac_at 与该笔提交 judged_at 对齐。
	subAC1, jobAC1, err := submissions.CreateSubmission(ctx, user1.ID, biz.Submission{
		Slug: "life-a", Language: "python", Source: "print(1)\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if applied, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{JobID: jobAC1, State: "judged", Verdict: "AC"}); err != nil || applied == "" {
		t.Fatalf("AC1 report = %q, %v", applied, err)
	}
	ownedAC1, err := submissions.GetOwnedSubmission(ctx, user1.ID, subAC1.ID)
	if err != nil || ownedAC1.JudgedAt == nil {
		t.Fatalf("GetOwnedSubmission AC1 = %+v, %v", ownedAC1, err)
	}
	statusAfterAC1, firstACAt, ok := lookupStatus(user1.ID, "life-a")
	if !ok || statusAfterAC1 != "solved" || firstACAt == nil || !firstACAt.Equal(*ownedAC1.JudgedAt) {
		t.Fatalf("after AC1: ok=%t status=%q firstAC=%v want=%v", ok, statusAfterAC1, firstACAt, ownedAC1.JudgedAt)
	}

	// 5. solved 之后再提交 WA 或 AC，不改写 status 也不覆盖 first_ac_at。
	submitAndReport(user1.ID, "life-a", "judged", "WA")
	submitAndReport(user1.ID, "life-a", "judged", "AC")
	statusFinal, firstACFinal, ok := lookupStatus(user1.ID, "life-a")
	if !ok || statusFinal != "solved" || firstACFinal == nil || !firstACFinal.Equal(*firstACAt) {
		t.Fatalf("after subsequent WA/AC: ok=%t status=%q firstAC=%v want=%v", ok, statusFinal, firstACFinal, firstACAt)
	}

	// 6. 验证 ListUserProblemStatuses（含筛选、slugs 批量、跨用户隔离、已下架题保留、排序）。
	submitAndReport(user1.ID, "life-b", "judged", "WA")
	submitAndReport(user1.ID, "life-archived", "judged", "AC")
	if err := problems.ArchiveProblem(ctx, "life-archived"); err != nil {
		t.Fatal(err)
	}
	submitAndReport(user2.ID, "life-b", "judged", "AC")

	allU1, err := submissions.ListUserProblemStatuses(ctx, user1.ID, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(allU1) != 3 ||
		allU1[0].Slug != "life-archived" || allU1[0].No != 4 || allU1[0].Title != "标题-life-archived" || allU1[0].Difficulty != 2 || allU1[0].Status != "solved" || allU1[0].FirstACAt == nil ||
		allU1[1].Slug != "life-a" || allU1[1].No != 1 || allU1[1].Title != "标题-life-a" || allU1[1].Difficulty != 1 || allU1[1].Status != "solved" || allU1[1].FirstACAt == nil || !allU1[1].FirstACAt.Equal(*firstACAt) ||
		allU1[2].Slug != "life-b" || allU1[2].No != 2 || allU1[2].Title != "标题-life-b" || allU1[2].Difficulty != 2 || allU1[2].Status != "attempted" || allU1[2].FirstACAt != nil {
		t.Fatalf("allU1 = %+v", allU1)
	}

	solvedU1, err := submissions.ListUserProblemStatuses(ctx, user1.ID, "solved", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(solvedU1) != 2 || solvedU1[0].Slug != "life-archived" || solvedU1[1].Slug != "life-a" {
		t.Fatalf("solvedU1 = %+v", solvedU1)
	}

	attemptedU1, err := submissions.ListUserProblemStatuses(ctx, user1.ID, "attempted", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(attemptedU1) != 1 || attemptedU1[0].Slug != "life-b" {
		t.Fatalf("attemptedU1 = %+v", attemptedU1)
	}

	filteredSlugs, err := submissions.ListUserProblemStatuses(ctx, user1.ID, "", []string{"life-c", "life-b", "life-a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(filteredSlugs) != 2 || filteredSlugs[0].Slug != "life-a" || filteredSlugs[1].Slug != "life-b" {
		t.Fatalf("filteredSlugs = %+v", filteredSlugs)
	}

	emptyFilter, err := submissions.ListUserProblemStatuses(ctx, user1.ID, "solved", []string{"life-b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(emptyFilter) != 0 {
		t.Fatalf("emptyFilter = %+v, want empty", emptyFilter)
	}
}

func TestSubmissionListPaginationPostgres(t *testing.T) {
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
	if err := m.Migrate(14); err != nil {
		t.Fatal(err)
	}
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	ctx := t.Context()
	// 验证 v15 索引迁移 14 -> 15 -> 14 -> 15 往返。
	for _, version := range []uint{15, 14, 15} {
		if err := m.Migrate(version); err != nil {
			t.Fatalf("migrate to v%d: %v", version, err)
		}
		var exists bool
		if err := data.pool.QueryRow(ctx, `SELECT to_regclass('submission_user_problem_created_idx') IS NOT NULL`).Scan(&exists); err != nil || exists != (version == 15) {
			t.Fatalf("v%d index exists = %t, err = %v", version, exists, err)
		}
	}
	if err := m.Up(); err != nil {
		t.Fatalf("migrate to latest before creating problems: %v", err)
	}

	users := NewUserRepo(data)
	user1, err := users.CreateUser(ctx, &biz.User{Email: "list-u1@example.com", Nickname: "u1", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	user2, err := users.CreateUser(ctx, &biz.User{Email: "list-u2@example.com", Nickname: "u2", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}

	problems := NewProblemRepo(data)
	for _, slug := range []string{"page-a", "page-b"} {
		if _, err := problems.CreatePublished(ctx, biz.Problem{
			Slug: slug, Title: slug, Difficulty: 1, StatementMD: "题面", Modes: []string{"stdin_stdout"},
			TimeLimitMS: 1000, MemoryLimitKB: 65536, Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}},
		}, nil); err != nil {
			t.Fatal(err)
		}
	}
	ids := map[string][2]string{}
	for _, slug := range []string{"page-a", "page-b"} {
		var pid, vid string
		if err := data.pool.QueryRow(ctx, `SELECT id, current_version_id FROM problem WHERE slug = $1`, slug).Scan(&pid, &vid); err != nil {
			t.Fatal(err)
		}
		ids[slug] = [2]string{pid, vid}
	}

	baseTime := time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)
	// 在 page-a 插入 22 条记录：其中第 19~22 条（按倒序接近页边界）故意共享相同时间戳，检验 (created_at, id) 组合游标。
	type insertedRow struct {
		id        string
		createdAt time.Time
		state     string
		verdict   string
	}
	var expectedA []insertedRow
	tieTime := baseTime.Add(3 * time.Second)
	for i := range 22 {
		id := newRecordID()
		createdAt := baseTime.Add(time.Duration(i+1) * time.Second)
		if i >= 1 && i <= 4 {
			createdAt = tieTime
		}
		state, verdict := "judged", "AC"
		var verdictArg, timeMS, memKB, passed, total any
		var judgedAt any
		if i == 0 {
			state, verdict = "queued", ""
		} else if i == 1 {
			state, verdict = "failed", "SE"
			verdictArg = verdict
			judgedAt = createdAt.Add(time.Second)
		} else if i%2 == 0 {
			verdict = "WA"
			verdictArg = verdict
			timeMS, memKB, passed, total = 0, 512, 1, 3
			judgedAt = createdAt.Add(time.Second)
		} else {
			verdictArg = verdict
			timeMS, memKB, passed, total = 15, 1024, 3, 3
			judgedAt = createdAt.Add(time.Second)
		}
		if _, err := data.pool.Exec(ctx, `INSERT INTO submission
			(id, user_id, problem_id, problem_version_id, lang, code, state, verdict, created_at, time_ms, memory_kb, passed_cases, total_cases, judged_at)
			VALUES ($1, $2, $3, $4, 'python', 'secret-code', $5, $6, $7, $8, $9, $10, $11, $12)`,
			id, user1.ID, ids["page-a"][0], ids["page-a"][1], state, verdictArg, createdAt, timeMS, memKB, passed, total, judgedAt); err != nil {
			t.Fatalf("insert user1 page-a row %d: %v", i, err)
		}
		expectedA = append(expectedA, insertedRow{id: id, createdAt: createdAt, state: state, verdict: verdict})
	}
	sort.Slice(expectedA, func(i, j int) bool {
		if !expectedA[i].createdAt.Equal(expectedA[j].createdAt) {
			return expectedA[i].createdAt.After(expectedA[j].createdAt)
		}
		return expectedA[i].id > expectedA[j].id
	})

	// 插入其他题目与其他用户的提交，验证隔离。
	for _, extra := range []struct {
		uid  uuid.UUID
		slug string
		ts   time.Time
	}{
		{user1.ID, "page-b", baseTime.Add(5 * time.Second)},
		{user1.ID, "page-b", baseTime.Add(25 * time.Second)},
		{user2.ID, "page-a", baseTime.Add(26 * time.Second)},
		{user2.ID, "page-a", baseTime.Add(4 * time.Second)},
	} {
		if _, err := data.pool.Exec(ctx, `INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code, state, created_at)
			VALUES ($1, $2, $3, $4, 'go', 'package main', 'queued', $5)`,
			newRecordID(), extra.uid, ids[extra.slug][0], ids[extra.slug][1], extra.ts); err != nil {
			t.Fatal(err)
		}
	}

	uc := biz.NewSubmissionUsecase(NewSubmissionRepo(data), nil, nil)
	page1, next1, err := uc.ListOwnedSubmissions(ctx, user1.ID, "page-a", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != 20 || next1 == nil {
		t.Fatalf("page1 len = %d, next1 = %v", len(page1), next1)
	}
	page2, next2, err := uc.ListOwnedSubmissions(ctx, user1.ID, "page-a", next1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 2 || next2 != nil {
		t.Fatalf("page2 len = %d, next2 = %v", len(page2), next2)
	}

	combined := append(page1, page2...)
	if len(combined) != len(expectedA) {
		t.Fatalf("combined len = %d, want %d", len(combined), len(expectedA))
	}
	for i, got := range combined {
		want := expectedA[i]
		if got.ID != want.id || got.Slug != "page-a" || got.State != want.state || got.Verdict != want.verdict || !got.CreatedAt.Equal(want.createdAt) {
			t.Fatalf("row %d = %+v, want id=%s created=%v state=%s verdict=%s", i, got, want.id, want.createdAt, want.state, want.verdict)
		}
	}

	// 不传 slug 应返回 user1 的全部 24 条提交，不含 user2。
	allP1, allNext, err := uc.ListOwnedSubmissions(ctx, user1.ID, "", nil)
	if err != nil || len(allP1) != 20 || allNext == nil {
		t.Fatalf("allP1 len=%d next=%v err=%v", len(allP1), allNext, err)
	}
	allP2, allNext2, err := uc.ListOwnedSubmissions(ctx, user1.ID, "", allNext)
	if err != nil || len(allP2) != 4 || allNext2 != nil {
		t.Fatalf("allP2 len=%d next=%v err=%v", len(allP2), allNext2, err)
	}
	for _, item := range append(allP1, allP2...) {
		if item.Slug != "page-a" && item.Slug != "page-b" {
			t.Fatalf("unexpected slug in all user1 list: %+v", item)
		}
	}
}

func TestSubmissionIdempotencyAndStaleReconcilePostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	m, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.Migrate(16); err != nil {
		t.Fatal(err)
	}
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	ctx := t.Context()

	// 验证 v17 迁移 16 -> 17 -> 16 -> 17 往返。
	for _, version := range []uint{17, 16, 17} {
		if err := m.Migrate(version); err != nil {
			t.Fatalf("migrate to v%d: %v", version, err)
		}
		var hasCol, hasUnique, hasQueuedIdx bool
		if err := data.pool.QueryRow(ctx, `SELECT
			EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'submission' AND column_name = 'request_id'),
			to_regclass('submission_user_request_id_key') IS NOT NULL,
			to_regclass('submission_queued_created_at_idx') IS NOT NULL`).Scan(&hasCol, &hasUnique, &hasQueuedIdx); err != nil {
			t.Fatal(err)
		}
		want := version == 17
		if hasCol != want || hasUnique != want || hasQueuedIdx != want {
			t.Fatalf("v%d schema state = (%t, %t, %t), want %t", version, hasCol, hasUnique, hasQueuedIdx, want)
		}
	}

	// 验证 v18 迁移 17 -> 18 -> 17 -> 18 往返（contract_json mode->modes 与 submission.mode）。
	pid, vid := newRecordID(), newRecordID()
	if _, err := data.pool.Exec(ctx, `INSERT INTO problem (id, slug, title, difficulty, tags, status) VALUES ($1, 'mig-dual', '双模迁移', 1, '[]'::jsonb, 'staging')`, pid); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, `INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb, templates, drivers)
		VALUES ($1, $2, 1, '题面', '{"mode":"function"}'::jsonb, 1000, 65536, '{"python":"pass","go":"func f(){}"}'::jsonb, '{"python":"d","go":"d"}'::jsonb)`, vid, pid); err != nil {
		t.Fatal(err)
	}
	if err := m.Migrate(18); err != nil {
		t.Fatalf("migrate 17 -> 18: %v", err)
	}
	var modesJSON string
	if err := data.pool.QueryRow(ctx, `SELECT contract_json::text FROM problem_version WHERE id = $1`, vid).Scan(&modesJSON); err != nil || modesJSON != `{"modes": ["stdin_stdout", "function"]}` {
		t.Fatalf("v18 contract_json = %q, err = %v", modesJSON, err)
	}
	if err := m.Migrate(17); err != nil {
		t.Fatalf("downgrade 18 -> 17: %v", err)
	}
	var modeJSON string
	if err := data.pool.QueryRow(ctx, `SELECT contract_json::text FROM problem_version WHERE id = $1`, vid).Scan(&modeJSON); err != nil || modeJSON != `{"mode": "function"}` {
		t.Fatalf("v17 contract_json after downgrade = %q, err = %v", modeJSON, err)
	}
	if err := m.Up(); err != nil {
		t.Fatalf("migrate to latest: %v", err)
	}

	users := NewUserRepo(data)
	u1, err := users.CreateUser(ctx, &biz.User{Email: "idem-u1@example.com", Nickname: "u1", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	u2, err := users.CreateUser(ctx, &biz.User{Email: "idem-u2@example.com", Nickname: "u2", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	problems := NewProblemRepo(data)
	if _, err := problems.CreatePublished(ctx, biz.Problem{
		Slug: "idem-sum", Title: "幂等测试", Difficulty: 1, StatementMD: "题面", Modes: []string{"stdin_stdout"},
		TimeLimitMS: 1000, MemoryLimitKB: 65536, Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}},
	}, nil); err != nil {
		t.Fatal(err)
	}

	subRepo := NewSubmissionRepo(data)
	base := biz.Submission{Slug: "idem-sum", Language: "python", Source: "print(1)", RequestID: "req-idem-001"}

	// 并发提交同一 (user_id, request_id)：均成功返回同一 submission_id，且仅创建一个 judge_job。
	const workers = 6
	type res struct {
		sub   *biz.Submission
		jobID string
		err   error
	}
	out := make(chan res, workers)
	start := make(chan struct{})
	for range workers {
		go func() {
			<-start
			sub, jobID, err := subRepo.CreateSubmission(ctx, u1.ID, base)
			out <- res{sub: sub, jobID: jobID, err: err}
		}()
	}
	close(start)

	var firstID string
	newJobs := 0
	for range workers {
		r := <-out
		if r.err != nil {
			t.Fatalf("concurrent idempotent create err = %v", r.err)
		}
		if firstID == "" {
			firstID = r.sub.ID
		} else if r.sub.ID != firstID {
			t.Fatalf("got different submission id %q, want %q", r.sub.ID, firstID)
		}
		if r.jobID != "" {
			newJobs++
		}
	}
	if newJobs != 1 {
		t.Fatalf("new judge jobs dispatched = %d, want 1", newJobs)
	}
	var dbSubs, dbJobs int
	if err := data.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM submission WHERE user_id = $1), (SELECT count(*) FROM judge_job)`, u1.ID).Scan(&dbSubs, &dbJobs); err != nil || dbSubs != 1 || dbJobs != 1 {
		t.Fatalf("db rows = (%d subs, %d jobs), err = %v", dbSubs, dbJobs, err)
	}

	// 同 request_id 不同源码应返回 409 Conflict。
	diff := base
	diff.Source = "print(2)"
	if _, _, err := subRepo.CreateSubmission(ctx, u1.ID, diff); !errors.Is(err, biz.ErrSubmissionRequestIDConflict) {
		t.Fatalf("conflict create err = %v, want ErrSubmissionRequestIDConflict", err)
	}

	// 不同用户使用相同 request_id 应独立创建。
	u2Sub, u2Job, err := subRepo.CreateSubmission(ctx, u2.ID, base)
	if err != nil || u2Sub.ID == firstID || u2Job == "" {
		t.Fatalf("u2 same request_id = (%+v, %q, %v)", u2Sub, u2Job, err)
	}

	// 验证长时间 queued 巡检统计与样本排序。
	recRepo := NewSubmissionReconcileRepo(data)
	now := time.Now().UTC()
	cutoff := now.Add(-2 * time.Minute)
	// 空（未超阈值）时不应报错且返回 0。
	empty, err := recRepo.SummarizeStaleQueued(ctx, cutoff)
	if err != nil || empty.UnpublishedCount != 0 || empty.PublishedCount != 0 || empty.OldestUnpublishedAt != nil || empty.OldestPublishedAt != nil {
		t.Fatalf("empty reconcile summary = %+v, %v", empty, err)
	}

	// u1: 未发布且超 5 分钟；u2: 已发布且超 10 分钟。
	if _, err := data.pool.Exec(ctx, `UPDATE submission SET created_at = $2 WHERE id = $1`, firstID, now.Add(-5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, `UPDATE judge_job SET published_at = $2 WHERE id = $1`, u2Job, now.Add(-10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	summary, err := recRepo.SummarizeStaleQueued(ctx, cutoff)
	if err != nil || summary.UnpublishedCount != 1 || summary.PublishedCount != 1 || summary.OldestUnpublishedAt == nil || summary.OldestPublishedAt == nil {
		t.Fatalf("reconcile summary = %+v, %v", summary, err)
	}
	samples, err := recRepo.ListStalePublishedQueued(ctx, cutoff, 10)
	if err != nil || len(samples) != 1 || samples[0].SubmissionID != u2Sub.ID || samples[0].JobID != u2Job {
		t.Fatalf("stale published samples = %+v, %v", samples, err)
	}
}
