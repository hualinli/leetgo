package data

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/hualinli/leetgo/db/migrations"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
)

func TestAuthoringMigrationPostgres(t *testing.T) {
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
	if err := m.Migrate(19); err != nil {
		t.Fatal(err)
	}
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	for _, version := range []uint{20, 19, 20} {
		if err := m.Migrate(version); err != nil {
			t.Fatal(err)
		}
		var exists bool
		if err := d.pool.QueryRow(t.Context(), "SELECT to_regclass('authoring_job') IS NOT NULL").Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists != (version == 20) {
			t.Fatalf("version %d: authoring_job exists=%t, want %t", version, exists, version == 20)
		}
	}
}

func TestAuthoringRepoLifecycleAndPublishPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()

	users := NewUserRepo(d)
	admin, err := users.CreateUser(ctx, &biz.User{Email: "authoring-admin@example.com", Nickname: "admin", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}

	repo := NewAuthoringRepo(d)
	outbox := NewAuthoringJobOutboxRepo(d)
	uc := biz.NewAuthoringUsecase(repo, nil)

	job, err := uc.CreateJob(ctx, biz.CreateAuthoringJobInput{
		CreatedBy:  admin.ID,
		Prompt:     "滑动窗口最大值",
		Difficulty: 2,
		Tags:       []string{"数组", "单调队列", "数组"},
		ExtraNotes: "数组长度上限 10^5",
	})
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}
	if job.Status != "queued" || len(job.Tags) != 2 {
		t.Fatalf("unexpected job: %+v", job)
	}

	var publishedID string
	ok, err := outbox.PublishNextAuthoringJob(ctx, func(_ context.Context, id string) error {
		publishedID = id
		return nil
	})
	if err != nil || !ok || publishedID != job.ID {
		t.Fatalf("PublishNextAuthoringJob -> ok=%t id=%q err=%v", ok, publishedID, err)
	}

	claimedJob, claimed, err := uc.ClaimJob(ctx, job.ID)
	if err != nil || !claimed || claimedJob.Status != "running" {
		t.Fatalf("ClaimJob -> claimed=%t job=%+v err=%v", claimed, claimedJob, err)
	}

	applied, err := uc.UpdateProgress(ctx, job.ID, "s4_verify", 0, &biz.AuthoringReport{S4Passed: true, SmallCasesMatched: 5})
	if err != nil || !applied {
		t.Fatalf("UpdateProgress -> applied=%t err=%v", applied, err)
	}

	draft := &biz.AuthoringDraft{
		Slug:            "sliding-window-maximum-ai",
		Title:           "滑动窗口最大值",
		Difficulty:      2,
		Tags:            []string{"数组", "单调队列"},
		StatementMD:     "## 题目描述\n求每个长度为 k 的窗口最大值。",
		TimeLimitMS:     2000,
		MemoryLimitKB:   65536,
		Samples:         []biz.ProblemSample{{Input: "3 2\n1 3 2\n", ExpectedOutput: "3 3\n"}},
		HiddenCases:     []biz.ProblemSample{{Input: "4 2\n5 1 2 4\n", ExpectedOutput: "5 2 4\n"}},
		EdgeCases:       []biz.ProblemSample{{Input: "1 1\n-1000000000\n", ExpectedOutput: "-1000000000\n"}},
		OptimalLanguage: "go",
		OptimalSource:   "package main\nfunc main(){}\n",
		BruteLanguage:   "python",
		BruteSource:     "print(0)\n",
	}
	for _, group := range [][]biz.ProblemSample{draft.Samples, draft.HiddenCases, draft.EdgeCases} {
		original := group[0].ExpectedOutput
		group[0].ExpectedOutput = strings.Repeat("界", 21846)
		if _, applied, err := uc.CompleteJob(ctx, biz.CompleteAuthoringJobInput{ID: job.ID, Status: "ready_for_review", Draft: draft}); applied || !errors.Is(err, biz.ErrAuthoringInvalidInput) {
			t.Fatalf("oversized draft accepted: %v", err)
		}
		group[0].ExpectedOutput = original
	}
	completed, applied, err := uc.CompleteJob(ctx, biz.CompleteAuthoringJobInput{
		ID:           job.ID,
		Status:       "ready_for_review",
		CurrentStage: "done",
		RepairRounds: 1,
		Draft:        draft,
		Report:       &biz.AuthoringReport{S4Passed: true, S6BlindPassed: true, SmallCasesMatched: 5, LargeCasesPassed: 2},
	})
	if err != nil || !applied || completed.Status != "ready_for_review" {
		t.Fatalf("CompleteJob -> applied=%t job=%+v err=%v", applied, completed, err)
	}

	// 模拟升级前已落库的超限草稿，拒绝后仍应允许修正并发布。
	setOutput := func(value string) {
		t.Helper()
		if _, err := d.pool.Exec(ctx, `UPDATE authoring_job SET draft_json=jsonb_set(draft_json,'{hidden_cases,0,ExpectedOutput}',to_jsonb($1::text)) WHERE id=$2`, value, job.ID); err != nil {
			t.Fatal(err)
		}
	}
	setOutput(strings.Repeat("a", 65537))
	if _, _, err := uc.PublishJob(ctx, job.ID, ""); !errors.Is(err, biz.ErrAuthoringInvalidInput) {
		t.Fatalf("publish oversized draft: %v", err)
	}
	setOutput(draft.HiddenCases[0].ExpectedOutput)
	pubJob, pubProb, err := uc.PublishJob(ctx, job.ID, "")
	if err != nil {
		t.Fatalf("PublishJob: %v", err)
	}
	if pubJob.Status != "published" || pubJob.PublishedSlug != "sliding-window-maximum-ai" || pubProb.No <= 0 {
		t.Fatalf("unexpected published result: job=%+v prob=%+v", pubJob, pubProb)
	}

	// 验证同时写入了两条 approved reference_solution（optimal + brute）。
	var refCount int
	if err := d.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM reference_solution rs
		JOIN problem p ON p.current_version_id = rs.problem_version_id
		WHERE p.slug = 'sliding-window-maximum-ai' AND rs.approved = true
	`).Scan(&refCount); err != nil || refCount != 2 {
		t.Fatalf("approved reference_solution count = %d, err = %v, want 2", refCount, err)
	}

	// 已发布的任务不能重复发布或废弃。
	if _, _, err := uc.PublishJob(ctx, job.ID, ""); !errors.Is(err, biz.ErrAuthoringInvalidState) {
		t.Fatalf("re-publish: got %v, want ErrAuthoringInvalidState", err)
	}
	if _, err := uc.DiscardJob(ctx, job.ID); !errors.Is(err, biz.ErrAuthoringInvalidState) {
		t.Fatalf("discard published: got %v, want ErrAuthoringInvalidState", err)
	}
}
