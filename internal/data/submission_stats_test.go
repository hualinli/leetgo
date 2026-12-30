package data

import (
	"testing"
	"time"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

func makeActivityRow(date string, submissions, accepted int32) sqlc.ListUserDailySubmissionActivityRow {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		panic(err)
	}
	return sqlc.ListUserDailySubmissionActivityRow{
		ActivityDate: pgtype.Date{Time: t, Valid: true},
		Submissions:  submissions,
		Accepted:     accepted,
	}
}

func TestSummarizeDailyActivity(t *testing.T) {
	today := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)

	t.Run("empty", func(t *testing.T) {
		active, current, longest, days := summarizeDailyActivity(nil, today, 30)
		if active != 0 || current != 0 || longest != 0 || len(days) != 0 {
			t.Fatalf("got (%d,%d,%d,%d), want all zero", active, current, longest, len(days))
		}
	})

	t.Run("active streak ending yesterday with longer historical streak and window clipping", func(t *testing.T) {
		rows := []sqlc.ListUserDailySubmissionActivityRow{
			// 窗口外连续 4 天
			makeActivityRow("2026-10-01", 2, 1),
			makeActivityRow("2026-10-02", 1, 1),
			makeActivityRow("2026-10-03", 3, 2),
			makeActivityRow("2026-10-04", 1, 0),
			// 窗口内连续 2 天，截止昨天（今天尚未提交仍算连续）
			makeActivityRow("2026-12-28", 4, 2),
			makeActivityRow("2026-12-29", 1, 1),
		}
		active, current, longest, days := summarizeDailyActivity(rows, today, 30)
		if active != 6 || current != 2 || longest != 4 {
			t.Fatalf("got active=%d current=%d longest=%d, want 6/2/4", active, current, longest)
		}
		if len(days) != 2 || days[0].Date != "2026-12-28" || days[1].Date != "2026-12-29" {
			t.Fatalf("unexpected windowed days: %+v", days)
		}
	})

	t.Run("broken streak when last activity is 2 days ago", func(t *testing.T) {
		rows := []sqlc.ListUserDailySubmissionActivityRow{
			makeActivityRow("2026-12-27", 1, 1),
			makeActivityRow("2026-12-28", 2, 1),
		}
		active, current, longest, days := summarizeDailyActivity(rows, today, 7)
		if active != 2 || current != 0 || longest != 2 || len(days) != 2 {
			t.Fatalf("got active=%d current=%d longest=%d len=%d, want 2/0/2/2", active, current, longest, len(days))
		}
	})
}

func TestPracticeStatsPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()

	users := NewUserRepo(d)
	user, err := users.CreateUser(ctx, &biz.User{Email: "stats@example.com", Nickname: "stats", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}

	problems := NewProblemRepo(d)
	for _, item := range []struct {
		slug string
		diff int16
		tags []string
	}{
		{"easy-arr", 1, []string{"数组", "哈希表"}},
		{"med-dp", 2, []string{"动态规划", "数组"}},
		{"hard-tree", 3, []string{"树"}},
		{"archived-easy", 1, []string{"数组"}},
	} {
		if _, err := problems.CreatePublished(ctx, biz.Problem{
			Slug: item.slug, Title: item.slug, Difficulty: item.diff,
			StatementMD: "题面", Modes: []string{"stdin_stdout"}, TimeLimitMS: 1000, MemoryLimitKB: 65536,
			Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}},
		}, item.tags); err != nil {
			t.Fatal(err)
		}
	}
	// 下架题不应计入已发布题库总数与标签总数。
	if err := problems.ArchiveProblem(ctx, "archived-easy"); err != nil {
		t.Fatal(err)
	}

	subRepo := NewSubmissionRepo(d)
	submitAndJudge := func(slug, lang, state, verdict string, createdAt time.Time) {
		t.Helper()
		sub, jobID, err := subRepo.CreateSubmission(ctx, user.ID, biz.Submission{
			Slug: slug, Language: lang, Mode: "stdin_stdout", Source: "print(1)\n",
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.pool.Exec(ctx, "UPDATE submission SET created_at = $1 WHERE id = $2", createdAt, sub.ID); err != nil {
			t.Fatal(err)
		}
		if state != "" {
			res := biz.JudgeResult{JobID: jobID, State: state, Verdict: verdict}
			if verdict == "WA" {
				res.FailedCase = &biz.SubmissionFailedCase{Kind: "sample", Ordinal: 1, Input: "1", Expected: "1", Actual: "0"}
			}
			if _, err := subRepo.ReportJudgeResult(ctx, res); err != nil {
				t.Fatal(err)
			}
		}
	}

	now := time.Now().UTC().Truncate(time.Second)
	yesterday := now.AddDate(0, 0, -1)

	// 昨天：easy-arr WA (python) -> AC (go)
	submitAndJudge("easy-arr", "python", "judged", "WA", yesterday)
	submitAndJudge("easy-arr", "go", "judged", "AC", yesterday.Add(time.Minute))
	// 今天：med-dp TLE (python) + 一条 SE 失败提交（不计入通过率分母）
	submitAndJudge("med-dp", "python", "judged", "TLE", now)
	submitAndJudge("med-dp", "python", "failed", "SE", now)

	uc := biz.NewSubmissionUsecase(subRepo, nil, nil)
	stats, err := uc.GetPracticeStats(ctx, user.ID, 30, 0)
	if err != nil {
		t.Fatalf("GetPracticeStats: %v", err)
	}
	if stats.TotalProblems != 3 || stats.SolvedProblems != 1 || stats.AttemptedProblems != 1 {
		t.Fatalf("unexpected problem totals: total=%d solved=%d attempted=%d", stats.TotalProblems, stats.SolvedProblems, stats.AttemptedProblems)
	}
	if len(stats.ByDifficulty) != 3 || stats.ByDifficulty[0].Solved != 1 || stats.ByDifficulty[1].Attempted != 1 || stats.ByDifficulty[2].Total != 1 {
		t.Fatalf("unexpected difficulty breakdown: %+v", stats.ByDifficulty)
	}
	if stats.TotalSubmissions != 3 || stats.AcceptedSubmissions != 1 {
		t.Fatalf("unexpected submission counts: total=%d accepted=%d", stats.TotalSubmissions, stats.AcceptedSubmissions)
	}
	if stats.ActiveDays != 2 || stats.CurrentStreakDays != 2 || stats.LongestStreakDays != 2 {
		t.Fatalf("unexpected streak: active=%d current=%d longest=%d", stats.ActiveDays, stats.CurrentStreakDays, stats.LongestStreakDays)
	}
	if len(stats.DailyActivity) != 2 {
		t.Fatalf("expected 2 daily activity entries, got %+v", stats.DailyActivity)
	}
	if len(stats.ByLanguage) != 2 || stats.ByLanguage[0].Language != "python" || stats.ByLanguage[0].Submissions != 2 {
		t.Fatalf("unexpected language breakdown: %+v", stats.ByLanguage)
	}
	if len(stats.ByVerdict) != 3 {
		t.Fatalf("expected 3 verdicts (AC/WA/TLE), got %+v", stats.ByVerdict)
	}
	// 标签：数组(1/2)、哈希表(1/1)、动态规划(0/1)、树(0/1)
	if len(stats.ByTag) != 4 || stats.ByTag[0].Tag != "数组" || stats.ByTag[0].Solved != 1 || stats.ByTag[0].Total != 2 {
		t.Fatalf("unexpected tag mastery: %+v", stats.ByTag)
	}
}
