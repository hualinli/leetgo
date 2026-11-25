package data

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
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
		Slug: slug, Title: "判题求和", Difficulty: 1, StatementMD: "求两数和", Mode: "stdin_stdout",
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
		Slug: "ref-only-problem", Title: "引用用例", Difficulty: 1, StatementMD: "测试", Mode: "stdin_stdout",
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
		Kind: "hidden", Ordinal: 1, Input: "10 20\n", Expected: "30\n", Actual: "0\n", Stderr: "debug", Truncated: true,
	}
	applied, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
		JobID: job1, State: "judged", Verdict: "WA",
		TimeMS: &zero, MemoryKB: &mem, PassedCases: &passed, TotalCases: &total,
		FailedCase: failedCase,
	})
	if err != nil || !applied {
		t.Fatalf("ReportJudgeResult first = %t, %v", applied, err)
	}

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

	// 重复回写尝试改判为 AC，应幂等返回 applied=false 且不覆盖已落库裁决。
	allPassed := int32(4)
	appliedAgain, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
		JobID: job1, State: "judged", Verdict: "AC",
		TimeMS: &zero, MemoryKB: &mem, PassedCases: &allPassed, TotalCases: &total,
	})
	if err != nil || appliedAgain {
		t.Fatalf("duplicate ReportJudgeResult = %t, %v, want false, nil", appliedAgain, err)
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
	if err != nil || !applied2 {
		t.Fatalf("ReportJudgeResult SE = %t, %v", applied2, err)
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

	problems := NewProblemRepo(data)
	for _, item := range []struct {
		slug, title string
	}{
		{"mig-prob-a", "迁移题 A"},
		{"mig-prob-b", "迁移题 B"},
		{"mig-prob-c", "迁移题 C"},
	} {
		if _, err := problems.CreatePublished(ctx, biz.Problem{
			Slug: item.slug, Title: item.title, Difficulty: 1, StatementMD: "题面", Mode: "stdin_stdout",
			TimeLimitMS: 1000, MemoryLimitKB: 65536, Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}},
		}, nil); err != nil {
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
	for _, slug := range []string{"life-a", "life-b", "life-c", "life-archived"} {
		if _, err := problems.CreatePublished(ctx, biz.Problem{
			Slug: slug, Title: slug, Difficulty: 1, StatementMD: "题面", Mode: "stdin_stdout",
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
		return jobID, applied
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
	if applied, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{JobID: jobSE, State: "failed", Verdict: "SE"}); err != nil || !applied {
		t.Fatalf("ReportJudgeResult SE = %t, %v", applied, err)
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
	if appliedDup, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{JobID: jobWA1, State: "judged", Verdict: "AC"}); err != nil || appliedDup {
		t.Fatalf("duplicate AC report on WA1 = %t, %v, want false, nil", appliedDup, err)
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
	if applied, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{JobID: jobAC1, State: "judged", Verdict: "AC"}); err != nil || !applied {
		t.Fatalf("AC1 report = %t, %v", applied, err)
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
		allU1[0].Slug != "life-a" || allU1[0].Status != "solved" || allU1[0].FirstACAt == nil || !allU1[0].FirstACAt.Equal(*firstACAt) ||
		allU1[1].Slug != "life-b" || allU1[1].Status != "attempted" || allU1[1].FirstACAt != nil ||
		allU1[2].Slug != "life-archived" || allU1[2].Status != "solved" || allU1[2].FirstACAt == nil {
		t.Fatalf("allU1 = %+v", allU1)
	}

	solvedU1, err := submissions.ListUserProblemStatuses(ctx, user1.ID, "solved", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(solvedU1) != 2 || solvedU1[0].Slug != "life-a" || solvedU1[1].Slug != "life-archived" {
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
