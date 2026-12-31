package data

import (
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/hualinli/leetgo/db/migrations"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/data/sqlc"
)

func TestAgentMigrationPostgres(t *testing.T) {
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
	if err := m.Migrate(18); err != nil {
		t.Fatal(err)
	}
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	for _, version := range []uint{19, 18, 19} {
		if err := m.Migrate(version); err != nil {
			t.Fatal(err)
		}
		var refExists, callExists bool
		if err := d.pool.QueryRow(t.Context(), "SELECT to_regclass('reference_solution') IS NOT NULL, to_regclass('llm_call') IS NOT NULL").Scan(&refExists, &callExists); err != nil {
			t.Fatal(err)
		}
		want := version == 19
		if refExists != want || callExists != want {
			t.Fatalf("version %d: reference_solution=%t llm_call=%t, want %t", version, refExists, callExists, want)
		}
	}
}

func TestAgentRepoPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()

	users := NewUserRepo(d)
	owner, err := users.CreateUser(ctx, &biz.User{Email: "agent-owner@example.com", Nickname: "owner", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := users.CreateUser(ctx, &biz.User{Email: "agent-other@example.com", Nickname: "other", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}

	problems := NewProblemRepo(d)
	_, err = problems.CreatePublished(ctx, biz.Problem{
		Slug: "range-sum-queries", Title: "区间和查询", Difficulty: 1, StatementMD: "题面",
		Modes: []string{"stdin_stdout", "function"}, TimeLimitMS: 2000, MemoryLimitKB: 65536,
		Drivers: map[string]string{"python": "def run(mod, raw): return '0'\n"},
		Samples: []biz.ProblemSample{{Input: "2 1\n1 2\n0 1", ExpectedOutput: "3"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	submissions := NewSubmissionRepo(d)
	sub, jobID, err := submissions.CreateSubmission(ctx, owner.ID, biz.Submission{
		Slug: "range-sum-queries", Language: "python", Mode: "function", Source: "class Solution:\n    pass\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
		JobID: jobID, State: "judged", Verdict: "WA",
		FailedCase: &biz.SubmissionFailedCase{Kind: "sample", Ordinal: 1, Input: "2 1\n1 2\n0 1", Expected: "3", Actual: "0"},
	}); err != nil {
		t.Fatal(err)
	}

	repo := NewAgentRepo(d)
	uc := biz.NewAgentUsecase(repo)

	// 其他用户不能访问别人的提交。
	if _, err := uc.GetDiagnosisContext(ctx, other.ID, sub.ID); !errors.Is(err, biz.ErrSubmissionNotFound) {
		t.Fatalf("other user: got %v, want ErrSubmissionNotFound", err)
	}
	// 无已审核标程时返回 ErrAgentReferenceNotFound。
	if _, err := uc.GetDiagnosisContext(ctx, owner.ID, sub.ID); !errors.Is(err, biz.ErrAgentReferenceNotFound) {
		t.Fatalf("no ref: got %v, want ErrAgentReferenceNotFound", err)
	}

	// 插入 Python 标程（approved=true）与 Go 标程（approved=true），应优先返回 Go。
	if _, err := d.queries.InsertReferenceSolution(ctx, sqlc.InsertReferenceSolutionParams{
		ID: newRecordID(), ProblemVersionID: sub.ProblemVersionID, Kind: "optimal", Lang: "python", Code: "print(3)", Approved: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.queries.InsertReferenceSolution(ctx, sqlc.InsertReferenceSolutionParams{
		ID: newRecordID(), ProblemVersionID: sub.ProblemVersionID, Kind: "optimal", Lang: "go", Code: "package main\nfunc main(){}\n", Approved: true,
	}); err != nil {
		t.Fatal(err)
	}

	dc, err := uc.GetDiagnosisContext(ctx, owner.ID, sub.ID)
	if err != nil {
		t.Fatalf("GetDiagnosisContext: %v", err)
	}
	if dc.Slug != "range-sum-queries" || dc.Mode != "function" || dc.Driver == "" {
		t.Fatalf("unexpected context: %+v", dc)
	}
	if dc.ReferenceSolution == nil || dc.ReferenceSolution.Language != "go" {
		t.Fatalf("expected approved go reference solution, got %+v", dc.ReferenceSolution)
	}
	if dc.FailedCase == nil || dc.FailedCase.Actual != "0" {
		t.Fatalf("expected failed case, got %+v", dc.FailedCase)
	}

	callID, err := uc.RecordLLMCall(ctx, biz.LLMCall{
		UserID: owner.ID, SubmissionID: sub.ID, ProblemVersionID: sub.ProblemVersionID,
		Purpose: "wa_diagnose", Model: "test-model",
		PromptTokens: 120, CompletionTokens: 45, TotalTokens: 165, LatencyMS: 320,
		Status: "ok", ErrorMessage: "bad\x00byte",
	})
	if err != nil || callID == "" {
		t.Fatalf("RecordLLMCall: id=%q err=%v", callID, err)
	}

	var storedMsg string
	if err := d.pool.QueryRow(ctx, "SELECT error_message FROM llm_call WHERE id = $1", callID).Scan(&storedMsg); err != nil {
		t.Fatal(err)
	}
	if storedMsg != `bad\x00byte` {
		t.Fatalf("stored error_message = %q, want escaped NUL", storedMsg)
	}
}

func TestProblemHintMigrationAndContextPostgres(t *testing.T) {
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
	if err := m.Migrate(21); err != nil {
		t.Fatal(err)
	}
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	// 验证 000022_problem_hints 迁移可正向、回滚再正向幂等执行。
	for _, version := range []uint{22, 21, 22} {
		if err := m.Migrate(version); err != nil {
			t.Fatal(err)
		}
		var exists bool
		if err := d.pool.QueryRow(t.Context(), "SELECT to_regclass('problem_hint') IS NOT NULL").Scan(&exists); err != nil {
			t.Fatal(err)
		}
		want := version == 22
		if exists != want {
			t.Fatalf("version %d: problem_hint exists=%t, want %t", version, exists, want)
		}
	}

	ctx := t.Context()
	users := NewUserRepo(d)
	user, err := users.CreateUser(ctx, &biz.User{Email: "hint-pg@example.com", Nickname: "hinter", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	problems := NewProblemRepo(d)
	_, err = problems.CreatePublished(ctx, biz.Problem{
		Slug: "hint-demo", Title: "提示演示题", Difficulty: 2,
		StatementMD: "求区间和", Modes: []string{"stdin_stdout"}, TimeLimitMS: 1000, MemoryLimitKB: 65536,
		Samples: []biz.ProblemSample{{Input: "1\n2", ExpectedOutput: "2"}},
	}, []string{"prefix-sum", "array"})
	if err != nil {
		t.Fatal(err)
	}
	submissions := NewSubmissionRepo(d)
	sub, jobID, err := submissions.CreateSubmission(ctx, user.ID, biz.Submission{
		Slug: "hint-demo", Language: "python", Mode: "stdin_stdout", Source: "print(0)\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := submissions.ReportJudgeResult(ctx, biz.JudgeResult{
		JobID: jobID, State: "judged", Verdict: "WA",
		FailedCase: &biz.SubmissionFailedCase{Kind: "sample", Ordinal: 1, Input: "1\n2", Expected: "2", Actual: "0"},
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := d.pool.Exec(ctx,
		"INSERT INTO problem_hint (problem_version_id, level, content) VALUES ($1, 1, 'L1 前缀和'), ($1, 2, 'L2 不变量'), ($1, 4, 'L4 骨架')",
		sub.ProblemVersionID,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := d.queries.InsertReferenceSolution(ctx, sqlc.InsertReferenceSolutionParams{
		ID: newRecordID(), ProblemVersionID: sub.ProblemVersionID, Kind: "optimal", Lang: "python", Code: "print(2)\n", Approved: true,
	}); err != nil {
		t.Fatal(err)
	}

	uc := biz.NewAgentUsecase(NewAgentRepo(d))
	if _, err := uc.GetHintContext(ctx, user.ID, "non-existent-slug"); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("missing problem: got %v, want ErrProblemNotFound", err)
	}

	hc, err := uc.GetHintContext(ctx, user.ID, "hint-demo")
	if err != nil {
		t.Fatalf("GetHintContext: %v", err)
	}
	if hc.ProblemVersionID != sub.ProblemVersionID || hc.Title != "提示演示题" || len(hc.Tags) != 2 {
		t.Fatalf("unexpected hint meta: %+v", hc)
	}
	if hc.PresetHints[1] != "L1 前缀和" || hc.PresetHints[2] != "L2 不变量" || hc.PresetHints[4] != "L4 骨架" {
		t.Fatalf("unexpected hints map: %+v", hc.PresetHints)
	}
	if hc.ReferenceLanguage != "python" || hc.ReferenceSource != "print(2)\n" {
		t.Fatalf("unexpected reference solution: lang=%q src=%q", hc.ReferenceLanguage, hc.ReferenceSource)
	}
	if hc.LastFailedVerdict != "WA" || hc.LastFailedSource != "print(0)\n" || hc.LastFailedDetail == "" {
		t.Fatalf("unexpected last failed submission: verdict=%q src=%q detail=%q", hc.LastFailedVerdict, hc.LastFailedSource, hc.LastFailedDetail)
	}
}

func TestHackCandidateLifecyclePostgres(t *testing.T) {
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
	if err := m.Migrate(22); err != nil {
		t.Fatal(err)
	}
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	// 验证 000023_hack_candidates 正反回滚幂等。
	for _, version := range []uint{23, 22, 23} {
		if err := m.Migrate(version); err != nil {
			t.Fatal(err)
		}
		var exists bool
		if err := d.pool.QueryRow(t.Context(), "SELECT to_regclass('hack_candidate') IS NOT NULL").Scan(&exists); err != nil {
			t.Fatal(err)
		}
		want := version == 23
		if exists != want {
			t.Fatalf("version %d: hack_candidate exists=%t, want %t", version, exists, want)
		}
	}

	ctx := t.Context()
	user, err := NewUserRepo(d).CreateUser(ctx, &biz.User{Email: "hack-pg@example.com", Nickname: "hacker", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	problems := NewProblemRepo(d)
	if _, err := problems.CreatePublished(ctx, biz.Problem{
		Slug: "hack-demo", Title: "Hack 演示题", Difficulty: 2,
		StatementMD: "求区间和", Modes: []string{"stdin_stdout"}, TimeLimitMS: 1000, MemoryLimitKB: 65536,
		Samples: []biz.ProblemSample{{Input: "1\n2", ExpectedOutput: "2"}},
	}, []string{"数组"}); err != nil {
		t.Fatal(err)
	}
	subRepo := NewSubmissionRepo(d)
	sub, jobID, err := subRepo.CreateSubmission(ctx, user.ID, biz.Submission{
		Slug: "hack-demo", Language: "python", Mode: "stdin_stdout", Source: "print(2)\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := subRepo.ReportJudgeResult(ctx, biz.JudgeResult{JobID: jobID, State: "judged", Verdict: "AC"}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.queries.InsertReferenceSolution(ctx, sqlc.InsertReferenceSolutionParams{
		ID: newRecordID(), ProblemVersionID: sub.ProblemVersionID, Kind: "optimal", Lang: "python", Code: "print(input())\n", Approved: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := d.queries.UpsertProblemHint(ctx, sqlc.UpsertProblemHintParams{
		ProblemVersionID: sub.ProblemVersionID, Level: 1, Content: "L1 提示",
	}); err != nil {
		t.Fatal(err)
	}

	uc := biz.NewAgentUsecase(NewAgentRepo(d))
	hcCtx, err := uc.GetHackReviewContext(ctx, user.ID, sub.ID)
	if err != nil || hcCtx.Verdict != "AC" {
		t.Fatalf("GetHackReviewContext: ctx=%+v err=%v", hcCtx, err)
	}

	cand1, err := uc.CreateHackCandidate(ctx, biz.CreateHackCandidateInput{
		UserID: user.ID, SubmissionID: sub.ID,
		Input: "1\n99", ExpectedOutput: "99", ActualOutput: "2", UserVerdict: "WA", Analysis: "硬编码输出 2",
	})
	if err != nil || cand1 == "" {
		t.Fatalf("CreateHackCandidate 1: id=%q err=%v", cand1, err)
	}
	cand2, err := uc.CreateHackCandidate(ctx, biz.CreateHackCandidateInput{
		UserID: user.ID, SubmissionID: sub.ID,
		Input: "1\n-5", ExpectedOutput: "-5", ActualOutput: "2", UserVerdict: "WA", Analysis: "负数边界",
	})
	if err != nil || cand2 == "" {
		t.Fatalf("CreateHackCandidate 2: id=%q err=%v", cand2, err)
	}

	pending, err := uc.ListHackCandidates(ctx, "pending", 20)
	if err != nil || len(pending) != 2 {
		t.Fatalf("ListHackCandidates pending: len=%d err=%v", len(pending), err)
	}

	adopted, newVer, err := uc.AdoptHackCandidate(ctx, cand1)
	if err != nil || adopted.Status != "adopted" || newVer != 2 {
		t.Fatalf("AdoptHackCandidate: item=%+v newVer=%d err=%v", adopted, newVer, err)
	}
	// 重复采纳返回状态冲突。
	if _, _, err := uc.AdoptHackCandidate(ctx, cand1); !errors.Is(err, biz.ErrHackCandidateInvalidState) {
		t.Fatalf("re-adopt: got %v, want ErrHackCandidateInvalidState", err)
	}

	// 新版本必须继承参考标程与 L1 提示，且新增了 edge 用例。
	hintCtx, err := uc.GetHintContext(ctx, user.ID, "hack-demo")
	if err != nil || hintCtx.ProblemVersionID == sub.ProblemVersionID || hintCtx.PresetHints[1] != "L1 提示" || hintCtx.ReferenceSource == "" {
		t.Fatalf("new version hint/ref inheritance failed: %+v err=%v", hintCtx, err)
	}
	cases, err := subRepo.ListProblemVersionTestCases(ctx, hintCtx.ProblemVersionID)
	if err != nil || len(cases) != 2 || cases[1].Kind != "edge" || cases[1].Input != "1\n99" {
		t.Fatalf("expected adopted edge case on v2, got %+v err=%v", cases, err)
	}

	dismissed, err := uc.DismissHackCandidate(ctx, cand2)
	if err != nil || dismissed.Status != "dismissed" {
		t.Fatalf("DismissHackCandidate: item=%+v err=%v", dismissed, err)
	}
}
