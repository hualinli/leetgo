package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type authoringRepo struct {
	data *Data
}

type authoringOutboxRepo struct {
	data *Data
}

func NewAuthoringRepo(data *Data) biz.AuthoringRepo {
	return &authoringRepo{data: data}
}

func NewAuthoringJobOutboxRepo(data *Data) biz.AuthoringJobOutboxRepo {
	return &authoringOutboxRepo{data: data}
}

func (r *authoringRepo) CreateAuthoringJob(ctx context.Context, input biz.CreateAuthoringJobInput) (*biz.AuthoringJob, error) {
	tags := input.Tags
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return nil, err
	}
	row, err := r.data.queries.InsertAuthoringJob(ctx, sqlc.InsertAuthoringJobParams{
		ID:         newRecordID(),
		CreatedBy:  input.CreatedBy,
		Prompt:     input.Prompt,
		Difficulty: input.Difficulty,
		Tags:       tagsJSON,
		ExtraNotes: input.ExtraNotes,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return nil, biz.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return authoringJobToBiz(row)
}

func (r *authoringRepo) GetAuthoringJob(ctx context.Context, id string) (*biz.AuthoringJob, error) {
	row, err := r.data.queries.GetAuthoringJob(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrAuthoringNotFound
	}
	if err != nil {
		return nil, err
	}
	return authoringJobToBiz(row)
}

func (r *authoringRepo) ListAuthoringJobs(ctx context.Context, status string, limit int32) ([]biz.AuthoringJob, error) {
	rows, err := r.data.queries.ListAuthoringJobs(ctx, sqlc.ListAuthoringJobsParams{
		Status:    status,
		PageLimit: limit,
	})
	if err != nil {
		return nil, err
	}
	items := make([]biz.AuthoringJob, 0, len(rows))
	for _, row := range rows {
		item, convErr := authoringJobToBiz(row)
		if convErr != nil {
			return nil, convErr
		}
		items = append(items, *item)
	}
	return items, nil
}

func (r *authoringRepo) ListExistingProblemSlugs(ctx context.Context, slugs []string) (map[string]struct{}, error) {
	out := make(map[string]struct{}, len(slugs))
	if len(slugs) == 0 {
		return out, nil
	}
	found, err := r.data.queries.ListExistingProblemSlugs(ctx, slugs)
	if err != nil {
		return nil, err
	}
	for _, s := range found {
		out[s] = struct{}{}
	}
	return out, nil
}

func (r *authoringRepo) ListLatestPresetJobs(ctx context.Context) (map[string]biz.AuthoringPresetJobRef, error) {
	rows, err := r.data.queries.ListRecentAuthoringJobPresetRefs(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]biz.AuthoringPresetJobRef, len(rows))
	for _, row := range rows {
		slug := extractPresetSlugFromNotes(row.ExtraNotes)
		if slug == "" {
			slug = strings.TrimSpace(row.PublishedSlug)
		}
		if slug == "" {
			slug = strings.TrimSpace(row.DraftSlug)
		}
		if slug == "" {
			continue
		}
		// 查询已按 created_at DESC 排序，首次命中即最新任务。
		if _, exists := out[slug]; exists {
			continue
		}
		out[slug] = biz.AuthoringPresetJobRef{
			JobID:  row.ID,
			Status: row.Status,
		}
	}
	return out, nil
}

func extractPresetSlugFromNotes(notes string) string {
	for _, line := range strings.Split(notes, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(strings.ToLower(line), "preset_slug:"); ok {
			if slug := strings.TrimSpace(rest); slug != "" {
				return slug
			}
		}
	}
	return ""
}

func (r *authoringRepo) ClaimAuthoringJob(ctx context.Context, id string) (*biz.AuthoringJob, bool, error) {
	row, err := r.data.queries.ClaimAuthoringJob(ctx, id)
	if err == nil {
		item, convErr := authoringJobToBiz(row)
		return item, true, convErr
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, err
	}
	existing, getErr := r.data.queries.GetAuthoringJob(ctx, id)
	if errors.Is(getErr, pgx.ErrNoRows) {
		return nil, false, biz.ErrAuthoringNotFound
	}
	if getErr != nil {
		return nil, false, getErr
	}
	item, convErr := authoringJobToBiz(existing)
	return item, false, convErr
}

func (r *authoringRepo) UpdateAuthoringJobProgress(ctx context.Context, id, stage string, repairRounds int32, report *biz.AuthoringReport) (bool, error) {
	var reportJSON []byte
	if report != nil {
		var err error
		reportJSON, err = json.Marshal(report)
		if err != nil {
			return false, err
		}
	}
	affected, err := r.data.queries.UpdateAuthoringJobProgress(ctx, sqlc.UpdateAuthoringJobProgressParams{
		ID:           id,
		CurrentStage: stage,
		RepairRounds: repairRounds,
		ReportJson:   reportJSON,
	})
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

func (r *authoringRepo) CompleteAuthoringJob(ctx context.Context, input biz.CompleteAuthoringJobInput) (*biz.AuthoringJob, bool, error) {
	var draftJSON []byte
	if input.Draft != nil {
		var err error
		draftJSON, err = json.Marshal(input.Draft)
		if err != nil {
			return nil, false, err
		}
	}
	var reportJSON []byte
	if input.Report != nil {
		var err error
		reportJSON, err = json.Marshal(input.Report)
		if err != nil {
			return nil, false, err
		}
	}
	errMsg := strings.ReplaceAll(input.ErrorMessage, "\x00", `\x00`)
	if len(errMsg) > 4096 {
		errMsg = errMsg[:4096]
	}
	row, err := r.data.queries.CompleteAuthoringJob(ctx, sqlc.CompleteAuthoringJobParams{
		ID:           input.ID,
		Status:       input.Status,
		CurrentStage: input.CurrentStage,
		RepairRounds: input.RepairRounds,
		DraftJson:    draftJSON,
		ReportJson:   reportJSON,
		ErrorMessage: errMsg,
	})
	if err == nil {
		item, convErr := authoringJobToBiz(row)
		return item, true, convErr
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, err
	}
	existing, getErr := r.data.queries.GetAuthoringJob(ctx, input.ID)
	if errors.Is(getErr, pgx.ErrNoRows) {
		return nil, false, biz.ErrAuthoringNotFound
	}
	if getErr != nil {
		return nil, false, getErr
	}
	item, convErr := authoringJobToBiz(existing)
	return item, false, convErr
}

// PublishAuthoringJob 在单个数据库事务内将审核草稿发布为正式题目，并写入已审核参考标程。
func (r *authoringRepo) PublishAuthoringJob(ctx context.Context, id, slugOverride string) (*biz.AuthoringJob, *biz.Problem, error) {
	var updatedJob *biz.AuthoringJob
	var publishedProblem *biz.Problem

	err := pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		locked, err := queries.LockAuthoringJobForPublish(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return biz.ErrAuthoringNotFound
		}
		if err != nil {
			return err
		}
		job, err := authoringJobToBiz(locked)
		if err != nil {
			return err
		}
		if job.Status != "ready_for_review" && job.Status != "needs_review" {
			return biz.ErrAuthoringInvalidState
		}
		if job.Draft == nil || len(job.Draft.Samples) == 0 || strings.TrimSpace(job.Draft.Title) == "" || strings.TrimSpace(job.Draft.StatementMD) == "" {
			return biz.ErrAuthoringInvalidInput
		}

		draft := job.Draft
		if err := draft.ValidateOutputs(); err != nil {
			return err
		}
		slug := draft.Slug
		if slugOverride != "" {
			slug = slugOverride
		}
		difficulty := draft.Difficulty
		if difficulty < 1 || difficulty > 3 {
			difficulty = job.Difficulty
		}
		timeLimitMS := draft.TimeLimitMS
		if timeLimitMS <= 0 {
			timeLimitMS = 2000
		}
		memoryLimitKB := draft.MemoryLimitKB
		if memoryLimitKB <= 0 {
			memoryLimitKB = 65536
		}
		tags := draft.Tags
		if len(tags) == 0 {
			tags = job.Tags
		}
		if tags == nil {
			tags = []string{}
		}
		tagsJSON, err := json.Marshal(tags)
		if err != nil {
			return err
		}
		modes := []string{"stdin_stdout"}
		hasDualMode := strings.TrimSpace(draft.Templates["python"]) != "" &&
			strings.TrimSpace(draft.Templates["go"]) != "" &&
			strings.TrimSpace(draft.Drivers["python"]) != "" &&
			strings.TrimSpace(draft.Drivers["go"]) != ""
		if hasDualMode {
			modes = []string{"stdin_stdout", "function"}
		}
		modesJSON, err := encodeProblemModes(modes)
		if err != nil {
			return err
		}
		templatesJSON := []byte("{}")
		driversJSON := []byte("{}")
		if hasDualMode {
			templatesJSON, err = json.Marshal(map[string]string{
				"python": draft.Templates["python"],
				"go":     draft.Templates["go"],
			})
			if err != nil {
				return err
			}
			driversJSON, err = json.Marshal(map[string]string{
				"python": draft.Drivers["python"],
				"go":     draft.Drivers["go"],
			})
			if err != nil {
				return err
			}
		}

		problemID, versionID := newRecordID(), newRecordID()
		if err := queries.InsertProblem(ctx, sqlc.InsertProblemParams{
			ID:         problemID,
			Slug:       slug,
			Title:      draft.Title,
			Difficulty: difficulty,
			Tags:       tagsJSON,
		}); err != nil {
			return err
		}
		if err := queries.InsertFirstProblemVersion(ctx, sqlc.InsertFirstProblemVersionParams{
			ID:            versionID,
			ProblemID:     problemID,
			StatementMd:   draft.StatementMD,
			Modes:         modesJSON,
			TimeLimitMs:   timeLimitMS,
			MemoryLimitKb: memoryLimitKB,
			Templates:     templatesJSON,
			Drivers:       driversJSON,
		}); err != nil {
			return err
		}
		if err := insertProblemTestCases(ctx, queries, versionID, "sample", draft.Samples); err != nil {
			return err
		}
		if err := insertProblemTestCases(ctx, queries, versionID, "hidden", draft.HiddenCases); err != nil {
			return err
		}
		if err := insertProblemTestCases(ctx, queries, versionID, "edge", draft.EdgeCases); err != nil {
			return err
		}
		if err := validateProblemCaseSize(ctx, queries, versionID); err != nil {
			return err
		}
		number, err := queries.PublishProblem(ctx, sqlc.PublishProblemParams{
			ID:               problemID,
			CurrentVersionID: pgtype.Text{String: versionID, Valid: true},
		})
		if err != nil {
			return err
		}

		if strings.TrimSpace(draft.OptimalSource) != "" && (draft.OptimalLanguage == "go" || draft.OptimalLanguage == "python") {
			if _, err := queries.InsertReferenceSolution(ctx, sqlc.InsertReferenceSolutionParams{
				ID:               newRecordID(),
				ProblemVersionID: versionID,
				Kind:             "optimal",
				Lang:             draft.OptimalLanguage,
				Code:             draft.OptimalSource,
				Approved:         true,
			}); err != nil {
				return err
			}
		}
		if strings.TrimSpace(draft.OptimalPythonSource) != "" && draft.OptimalLanguage != "python" {
			if _, err := queries.InsertReferenceSolution(ctx, sqlc.InsertReferenceSolutionParams{
				ID:               newRecordID(),
				ProblemVersionID: versionID,
				Kind:             "optimal",
				Lang:             "python",
				Code:             draft.OptimalPythonSource,
				Approved:         true,
			}); err != nil {
				return err
			}
		}
		if strings.TrimSpace(draft.BruteSource) != "" && (draft.BruteLanguage == "go" || draft.BruteLanguage == "python") {
			if _, err := queries.InsertReferenceSolution(ctx, sqlc.InsertReferenceSolutionParams{
				ID:               newRecordID(),
				ProblemVersionID: versionID,
				Kind:             "brute",
				Lang:             draft.BruteLanguage,
				Code:             draft.BruteSource,
				Approved:         true,
			}); err != nil {
				return err
			}
		}
		for _, level := range []int32{1, 2, 4} {
			if content := strings.TrimSpace(draft.Hints[level]); content != "" {
				if err := queries.UpsertProblemHint(ctx, sqlc.UpsertProblemHintParams{
					ProblemVersionID: versionID,
					Level:            int16(level),
					Content:          content,
				}); err != nil {
					return err
				}
			}
		}

		savedRow, err := queries.MarkAuthoringJobPublishedProblem(ctx, sqlc.MarkAuthoringJobPublishedProblemParams{
			ID:                 id,
			PublishedProblemID: pgtype.Text{String: problemID, Valid: true},
			PublishedSlug:      slug,
		})
		if err != nil {
			return err
		}
		updatedJob, err = authoringJobToBiz(savedRow)
		if err != nil {
			return err
		}
		publishedProblem = &biz.Problem{
			No:            number.Int32,
			Slug:          slug,
			Title:         draft.Title,
			Difficulty:    difficulty,
			StatementMD:   draft.StatementMD,
			Modes:         modes,
			TimeLimitMS:   timeLimitMS,
			MemoryLimitKB: memoryLimitKB,
			Samples:       draft.Samples,
			HiddenCases:   draft.HiddenCases,
			EdgeCases:     draft.EdgeCases,
			Version:       1,
			Status:        "published",
		}
		return nil
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "problem_slug_key" {
		return nil, nil, biz.ErrProblemSlugExists
	}
	if err != nil {
		return nil, nil, err
	}
	return updatedJob, publishedProblem, nil
}

func (r *authoringRepo) DiscardAuthoringJob(ctx context.Context, id string) (*biz.AuthoringJob, error) {
	row, err := r.data.queries.DiscardAuthoringJob(ctx, id)
	if err == nil {
		return authoringJobToBiz(row)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if _, getErr := r.data.queries.GetAuthoringJob(ctx, id); errors.Is(getErr, pgx.ErrNoRows) {
		return nil, biz.ErrAuthoringNotFound
	} else if getErr != nil {
		return nil, getErr
	}
	return nil, biz.ErrAuthoringInvalidState
}

func (r *authoringOutboxRepo) PublishAuthoringJob(ctx context.Context, id string, publish func(context.Context, string) error) error {
	return pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		lockedID, err := queries.LockUnpublishedAuthoringJob(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := publish(ctx, lockedID); err != nil {
			return err
		}
		return queries.MarkAuthoringJobPublished(ctx, lockedID)
	})
}

func (r *authoringOutboxRepo) PublishNextAuthoringJob(ctx context.Context, publish func(context.Context, string) error) (bool, error) {
	published := false
	err := pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		lockedID, err := queries.LockNextUnpublishedAuthoringJob(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := publish(ctx, lockedID); err != nil {
			return err
		}
		if err := queries.MarkAuthoringJobPublished(ctx, lockedID); err != nil {
			return err
		}
		published = true
		return nil
	})
	return published, err
}

func authoringJobToBiz(row sqlc.AuthoringJob) (*biz.AuthoringJob, error) {
	var tags []string
	if len(row.Tags) > 0 {
		if err := json.Unmarshal(row.Tags, &tags); err != nil {
			return nil, fmt.Errorf("decode authoring tags %s: %w", row.ID, err)
		}
	}
	var draft *biz.AuthoringDraft
	if len(row.DraftJson) > 0 {
		var parsed biz.AuthoringDraft
		if err := json.Unmarshal(row.DraftJson, &parsed); err != nil {
			return nil, fmt.Errorf("decode authoring draft %s: %w", row.ID, err)
		}
		draft = &parsed
	}
	var report *biz.AuthoringReport
	if len(row.ReportJson) > 0 {
		var parsed biz.AuthoringReport
		if err := json.Unmarshal(row.ReportJson, &parsed); err != nil {
			return nil, fmt.Errorf("decode authoring report %s: %w", row.ID, err)
		}
		report = &parsed
	}
	return &biz.AuthoringJob{
		ID:                 row.ID,
		CreatedBy:          row.CreatedBy,
		Prompt:             row.Prompt,
		Difficulty:         row.Difficulty,
		Tags:               tags,
		ExtraNotes:         row.ExtraNotes,
		Status:             row.Status,
		CurrentStage:       row.CurrentStage,
		RepairRounds:       row.RepairRounds,
		Draft:              draft,
		Report:             report,
		ErrorMessage:       row.ErrorMessage,
		PublishedProblemID: row.PublishedProblemID.String,
		PublishedSlug:      row.PublishedSlug,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
		FinishedAt:         timePtr(row.FinishedAt),
	}, nil
}
