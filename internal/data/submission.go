package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type submissionRepo struct {
	data *Data
}

func NewSubmissionRepo(data *Data) biz.SubmissionRepo {
	return &submissionRepo{data: data}
}

type storedFailedCase struct {
	Kind      string `json:"kind"`
	Ordinal   int32  `json:"ordinal"`
	Input     string `json:"input"`
	Expected  string `json:"expected"`
	Actual    string `json:"actual"`
	Stderr    string `json:"stderr"`
	Truncated bool   `json:"truncated,omitempty"`
}

func (r *submissionRepo) CreateSubmission(ctx context.Context, userID uuid.UUID, submission biz.Submission) (*biz.Submission, string, error) {
	mode := submission.Mode
	if mode == "" {
		mode = "stdin_stdout"
	}
	jobID := newRecordID()
	var requestID pgtype.Text
	if submission.RequestID != "" {
		requestID = pgtype.Text{String: submission.RequestID, Valid: true}
	}
	var row sqlc.Submission
	err := pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		target, err := queries.GetPublishedProblemVersionForSubmit(ctx, submission.Slug)
		if err != nil {
			return err
		}
		modes, err := decodeProblemModes(target.Modes)
		if err != nil {
			return err
		}
		if !slices.Contains(modes, mode) {
			return biz.ErrSubmissionUnsupportedMode
		}
		row, err = queries.InsertSubmission(ctx, sqlc.InsertSubmissionParams{
			ID: newRecordID(), UserID: userID, ProblemID: target.ProblemID,
			ProblemVersionID: target.CurrentVersionID.String, Lang: submission.Language,
			Mode: mode, Code: submission.Source, RequestID: requestID,
		})
		if err != nil {
			return err
		}
		return queries.InsertJudgeJob(ctx, sqlc.InsertJudgeJobParams{ID: jobID, SubmissionID: row.ID})
	})
	var pgErr *pgconn.PgError
	duplicate := errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "submission_user_request_id_key"
	// 题目下架或模式停用后，仍允许取回同一用户已提交的请求。
	unavailable := errors.Is(err, pgx.ErrNoRows) || errors.Is(err, biz.ErrSubmissionUnsupportedMode)
	if errors.Is(err, pgx.ErrNoRows) {
		err = biz.ErrProblemNotFound
	}
	if requestID.Valid && (duplicate || unavailable) {
		existing, lookupErr := r.data.queries.GetOwnedSubmissionByRequestID(ctx, sqlc.GetOwnedSubmissionByRequestIDParams{
			UserID:    userID,
			RequestID: requestID,
		})
		if unavailable && errors.Is(lookupErr, pgx.ErrNoRows) {
			return nil, "", err
		}
		if lookupErr != nil {
			return nil, "", lookupErr
		}
		if existing.Slug != submission.Slug || existing.Submission.Lang != submission.Language || existing.Submission.Mode != mode || existing.Submission.Code != submission.Source {
			return nil, "", biz.ErrSubmissionRequestIDConflict
		}
		converted, convErr := submissionToBiz(existing.Submission, existing.Slug)
		if convErr != nil {
			return nil, "", convErr
		}
		return converted, "", nil
	}
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "submission_user_id_fkey" {
		return nil, "", biz.ErrUserNotFound
	}
	if err != nil {
		return nil, "", err
	}
	created, err := submissionToBiz(row, submission.Slug)
	if err != nil {
		return nil, "", err
	}
	return created, jobID, nil
}

func (r *submissionRepo) GetOwnedSubmission(ctx context.Context, userID uuid.UUID, id string) (*biz.Submission, error) {
	row, err := r.data.queries.GetOwnedSubmission(ctx, sqlc.GetOwnedSubmissionParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrSubmissionNotFound
	}
	if err != nil {
		return nil, err
	}
	return submissionToBiz(row.Submission, row.Slug)
}

func (r *submissionRepo) ListOwnedSubmissions(ctx context.Context, userID uuid.UUID, slug string, before *biz.SubmissionCursor, limit int32) ([]biz.SubmissionSummary, error) {
	params := sqlc.ListOwnedSubmissionsParams{
		UserID:    userID,
		Slug:      slug,
		PageLimit: limit,
	}
	if before != nil {
		params.BeforeCreatedAt = pgtype.Timestamptz{Time: before.CreatedAt, Valid: true}
		params.BeforeID = pgtype.Text{String: before.ID, Valid: true}
	}
	rows, err := r.data.queries.ListOwnedSubmissions(ctx, params)
	if err != nil {
		return nil, err
	}
	items := make([]biz.SubmissionSummary, 0, len(rows))
	for _, row := range rows {
		items = append(items, biz.SubmissionSummary{
			ID:               row.ID,
			Slug:             row.Slug,
			ProblemVersionID: row.ProblemVersionID,
			Language:         row.Lang,
			Mode:             row.Mode,
			State:            row.State,
			Verdict:          row.Verdict.String,
			CreatedAt:        row.CreatedAt,
			TimeMS:           int4Ptr(row.TimeMs),
			MemoryKB:         int4Ptr(row.MemoryKb),
			PassedCases:      int4Ptr(row.PassedCases),
			TotalCases:       int4Ptr(row.TotalCases),
			JudgedAt:         timePtr(row.JudgedAt),
		})
	}
	return items, nil
}

func (r *submissionRepo) ListUserProblemStatuses(ctx context.Context, userID uuid.UUID, status string, slugs []string) ([]biz.UserProblemStatus, error) {
	if slugs == nil {
		// 确保传给 PostgreSQL text[] 的是空数组而非 NULL。
		slugs = []string{}
	}
	rows, err := r.data.queries.ListUserProblemStatuses(ctx, sqlc.ListUserProblemStatusesParams{
		UserID: userID,
		Status: status,
		Slugs:  slugs,
	})
	if err != nil {
		return nil, err
	}
	items := make([]biz.UserProblemStatus, 0, len(rows))
	for _, row := range rows {
		items = append(items, biz.UserProblemStatus{
			Slug:       row.Slug,
			No:         row.No.Int32,
			Title:      row.Title,
			Difficulty: row.Difficulty,
			Status:     row.Status,
			FirstACAt:  timePtr(row.FirstAcAt),
		})
	}
	return items, nil
}

func (r *submissionRepo) ListRecentPracticedProblems(ctx context.Context, userID uuid.UUID, limit int32) ([]biz.RecentPracticedProblem, error) {
	rows, err := r.data.queries.ListRecentPracticedProblems(ctx, sqlc.ListRecentPracticedProblemsParams{
		UserID:    userID,
		PageLimit: limit,
	})
	if err != nil {
		return nil, err
	}
	items := make([]biz.RecentPracticedProblem, 0, len(rows))
	for _, row := range rows {
		var tags []string
		if len(row.Tags) > 0 {
			if err := json.Unmarshal(row.Tags, &tags); err != nil {
				return nil, fmt.Errorf("decode tags for recent problem %s: %w", row.Slug, err)
			}
		}
		items = append(items, biz.RecentPracticedProblem{
			Slug:             row.Slug,
			No:               row.No.Int32,
			Title:            row.Title,
			Difficulty:       row.Difficulty,
			Tags:             tags,
			LastSubmissionID: row.LastSubmissionID,
			LastLanguage:     row.LastLanguage,
			LastMode:         row.LastMode,
			LastState:        row.LastState,
			LastVerdict:      row.LastVerdict,
			LastPracticedAt:  row.LastPracticedAt,
		})
	}
	return items, nil
}

func (r *submissionRepo) GetJudgeTask(ctx context.Context, jobID string) (*biz.JudgeTask, error) {
	row, err := r.data.queries.GetJudgeTask(ctx, jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrSubmissionNotFound
	}
	if err != nil {
		return nil, err
	}
	return &biz.JudgeTask{
		JobID:            row.JobID,
		SubmissionID:     row.SubmissionID,
		ProblemVersionID: row.ProblemVersionID,
		Language:         row.Lang,
		Source:           row.Code,
		State:            row.State,
		Mode:             row.Mode,
		TimeLimitMS:      row.TimeLimitMs,
		MemoryLimitKB:    row.MemoryLimitKb,
		Driver:           row.Driver,
	}, nil
}

func (r *submissionRepo) ListProblemVersionTestCases(ctx context.Context, versionID string) ([]biz.JudgeTestCase, error) {
	exists, err := r.data.queries.ProblemVersionExists(ctx, versionID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, biz.ErrProblemNotFound
	}
	rows, err := r.data.queries.ListProblemVersionTestCases(ctx, versionID)
	if err != nil {
		return nil, err
	}
	cases := make([]biz.JudgeTestCase, 0, len(rows))
	for _, row := range rows {
		if !row.Input.Valid || !row.Expected.Valid {
			return nil, fmt.Errorf("test case %s has no inline content", row.ID)
		}
		cases = append(cases, biz.JudgeTestCase{
			Kind:     row.Kind,
			Ordinal:  row.Ordinal,
			Input:    row.Input.String,
			Expected: row.Expected.String,
		})
	}
	return cases, nil
}

// PostgreSQL 的 text 和 jsonb 均不接受 NUL，写入诊断时用可见转义保留该信息。
var judgeDiagnosticText = strings.NewReplacer("\x00", `\x00`)

func (r *submissionRepo) ReportJudgeResult(ctx context.Context, result biz.JudgeResult) (string, error) {
	var failedJSON []byte
	if result.FailedCase != nil {
		encoded, err := json.Marshal(storedFailedCase{
			Kind:      result.FailedCase.Kind,
			Ordinal:   result.FailedCase.Ordinal,
			Input:     judgeDiagnosticText.Replace(result.FailedCase.Input),
			Expected:  judgeDiagnosticText.Replace(result.FailedCase.Expected),
			Actual:    judgeDiagnosticText.Replace(result.FailedCase.Actual),
			Stderr:    judgeDiagnosticText.Replace(result.FailedCase.Stderr),
			Truncated: result.FailedCase.Truncated,
		})
		if err != nil {
			return "", fmt.Errorf("encode failed case: %w", err)
		}
		failedJSON = encoded
	}
	var compileOutput pgtype.Text
	if result.CompileOutput != "" {
		compileOutput = pgtype.Text{String: judgeDiagnosticText.Replace(result.CompileOutput), Valid: true}
	}

	ids, err := r.data.queries.CompleteSubmissionByJob(ctx, sqlc.CompleteSubmissionByJobParams{
		JobID:         result.JobID,
		State:         result.State,
		Verdict:       pgtype.Text{String: result.Verdict, Valid: true},
		TimeMs:        toPgInt4(result.TimeMS),
		MemoryKb:      toPgInt4(result.MemoryKB),
		PassedCases:   toPgInt4(result.PassedCases),
		TotalCases:    toPgInt4(result.TotalCases),
		CompileOutput: compileOutput,
		FailedCase:    failedJSON,
	})
	if err != nil {
		return "", err
	}
	if len(ids) > 0 {
		return ids[0], nil
	}

	if _, err := r.data.queries.GetSubmissionStateByJob(ctx, result.JobID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", biz.ErrSubmissionNotFound
		}
		return "", err
	}
	// 仅在仍处于 queued 时覆盖；已终态的重复投递幂等返回空 ID。
	return "", nil
}

func (r *submissionRepo) GetPracticeStats(ctx context.Context, userID uuid.UUID, days, tzOffsetMinutes int32) (*biz.PracticeStats, error) {
	diffRows, err := r.data.queries.GetDifficultyProgressStats(ctx, userID)
	if err != nil {
		return nil, err
	}
	tagRows, err := r.data.queries.GetTagProgressStats(ctx, userID)
	if err != nil {
		return nil, err
	}
	langRows, err := r.data.queries.GetSubmissionLanguageStats(ctx, userID)
	if err != nil {
		return nil, err
	}
	verdictRows, err := r.data.queries.GetSubmissionVerdictStats(ctx, userID)
	if err != nil {
		return nil, err
	}
	dailyRows, err := r.data.queries.ListUserDailySubmissionActivity(ctx, sqlc.ListUserDailySubmissionActivityParams{
		TzOffsetMinutes: tzOffsetMinutes,
		UserID:          userID,
	})
	if err != nil {
		return nil, err
	}

	diffByLevel := make(map[int16]sqlc.GetDifficultyProgressStatsRow, len(diffRows))
	for _, row := range diffRows {
		diffByLevel[row.Difficulty] = row
	}
	stats := &biz.PracticeStats{
		ByDifficulty: make([]biz.DifficultyProgress, 0, 3),
		HeatmapDays:  days,
		ByTag:        make([]biz.TagProgress, 0, len(tagRows)),
		ByLanguage:   make([]biz.LanguageBreakdown, 0, len(langRows)),
		ByVerdict:    make([]biz.VerdictBreakdown, 0, len(verdictRows)),
	}
	for _, level := range []int16{1, 2, 3} {
		row := diffByLevel[level]
		stats.TotalProblems += row.TotalCount
		stats.SolvedProblems += row.SolvedCount
		stats.AttemptedProblems += row.AttemptedCount
		stats.ByDifficulty = append(stats.ByDifficulty, biz.DifficultyProgress{
			Difficulty: level,
			Solved:     row.SolvedCount,
			Attempted:  row.AttemptedCount,
			Total:      row.TotalCount,
		})
	}
	for _, row := range tagRows {
		stats.ByTag = append(stats.ByTag, biz.TagProgress{
			Tag:    row.Tag,
			Solved: row.SolvedCount,
			Total:  row.TotalCount,
		})
	}
	for _, row := range langRows {
		stats.TotalSubmissions += row.Submissions
		stats.AcceptedSubmissions += row.Accepted
		stats.ByLanguage = append(stats.ByLanguage, biz.LanguageBreakdown{
			Language:    row.Lang,
			Submissions: row.Submissions,
			Accepted:    row.Accepted,
		})
	}
	for _, row := range verdictRows {
		stats.ByVerdict = append(stats.ByVerdict, biz.VerdictBreakdown{
			Verdict:     row.Verdict,
			Submissions: row.Submissions,
		})
	}

	nowLocal := time.Now().UTC().Add(time.Duration(tzOffsetMinutes) * time.Minute)
	today := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, time.UTC)
	stats.ActiveDays, stats.CurrentStreakDays, stats.LongestStreakDays, stats.DailyActivity = summarizeDailyActivity(dailyRows, today, days)
	return stats, nil
}

// summarizeDailyActivity 从按日期升序排列的每日记录中计算总活跃天数、当前/最长连续天数以及热力图窗口明细。
func summarizeDailyActivity(rows []sqlc.ListUserDailySubmissionActivityRow, today time.Time, windowDays int32) (activeDays, currentStreak, longestStreak int32, windowed []biz.DailyActivity) {
	if len(rows) == 0 {
		return 0, 0, 0, nil
	}
	cutoff := today.AddDate(0, 0, -int(windowDays)+1)
	var prevDay time.Time
	var run int32
	var lastDay time.Time

	for _, row := range rows {
		if !row.ActivityDate.Valid {
			continue
		}
		d := time.Date(row.ActivityDate.Time.Year(), row.ActivityDate.Time.Month(), row.ActivityDate.Time.Day(), 0, 0, 0, 0, time.UTC)
		activeDays++
		if !prevDay.IsZero() && d.Equal(prevDay.AddDate(0, 0, 1)) {
			run++
		} else {
			run = 1
		}
		if run > longestStreak {
			longestStreak = run
		}
		prevDay = d
		lastDay = d

		if !d.Before(cutoff) && !d.After(today) {
			windowed = append(windowed, biz.DailyActivity{
				Date:        d.Format("2006-01-02"),
				Submissions: row.Submissions,
				Accepted:    row.Accepted,
			})
		}
	}

	// 若最近一次提交落在今天或昨天，则当前连续天数有效；否则说明已断签。
	yesterday := today.AddDate(0, 0, -1)
	if !lastDay.IsZero() && (lastDay.Equal(today) || lastDay.Equal(yesterday)) {
		currentStreak = run
	}
	return activeDays, currentStreak, longestStreak, windowed
}

func submissionToBiz(row sqlc.Submission, slug string) (*biz.Submission, error) {
	var failed *biz.SubmissionFailedCase
	if len(row.FailedCase) > 0 {
		var stored storedFailedCase
		if err := json.Unmarshal(row.FailedCase, &stored); err != nil {
			return nil, fmt.Errorf("decode failed case for submission %s: %w", row.ID, err)
		}
		failed = &biz.SubmissionFailedCase{
			Kind:      stored.Kind,
			Ordinal:   stored.Ordinal,
			Input:     stored.Input,
			Expected:  stored.Expected,
			Actual:    stored.Actual,
			Stderr:    stored.Stderr,
			Truncated: stored.Truncated,
		}
	}
	return &biz.Submission{
		ID:               row.ID,
		Slug:             slug,
		ProblemVersionID: row.ProblemVersionID,
		Language:         row.Lang,
		Mode:             row.Mode,
		Source:           row.Code,
		State:            row.State,
		Verdict:          row.Verdict.String,
		CreatedAt:        row.CreatedAt,
		TimeMS:           int4Ptr(row.TimeMs),
		MemoryKB:         int4Ptr(row.MemoryKb),
		PassedCases:      int4Ptr(row.PassedCases),
		TotalCases:       int4Ptr(row.TotalCases),
		CompileOutput:    row.CompileOutput.String,
		FailedCase:       failed,
		JudgedAt:         timePtr(row.JudgedAt),
	}, nil
}

func int4Ptr(v pgtype.Int4) *int32 {
	if !v.Valid {
		return nil
	}
	n := v.Int32
	return &n
}

func toPgInt4(v *int32) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *v, Valid: true}
}

func timePtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}
