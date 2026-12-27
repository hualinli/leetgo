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
