package data

import (
	"context"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type problemRepo struct {
	data *Data
}

func NewProblemRepo(data *Data) biz.ProblemRepo {
	return &problemRepo{data: data}
}

type problemSample struct {
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output"`
}

func (r *problemRepo) CreatePublished(ctx context.Context, problem biz.Problem, tags []string) (int32, error) {
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return 0, err
	}
	templatesJSON, err := json.Marshal(problem.Templates)
	if err != nil {
		return 0, err
	}

	problemID, versionID := newProblemID(), newProblemID()
	var no int32
	err = pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		// 先建立题目和版本的外键关系，再发布。事务提交前外部不可见。
		if err := queries.InsertProblem(ctx, sqlc.InsertProblemParams{
			ID: problemID, Slug: problem.Slug, Title: problem.Title, Difficulty: problem.Difficulty, Tags: tagsJSON,
		}); err != nil {
			return err
		}
		if err := queries.InsertFirstProblemVersion(ctx, sqlc.InsertFirstProblemVersionParams{
			ID: versionID, ProblemID: problemID, StatementMd: problem.StatementMD, RunMode: problem.Mode,
			TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB, Templates: templatesJSON,
		}); err != nil {
			return err
		}
		for i, sample := range problem.Samples {
			if err := queries.InsertProblemSample(ctx, sqlc.InsertProblemSampleParams{
				ID: newProblemID(), ProblemVersionID: versionID, Ordinal: int32(i + 1),
				SampleInput:    pgtype.Text{String: sample.Input, Valid: true},
				SampleExpected: pgtype.Text{String: sample.ExpectedOutput, Valid: true},
			}); err != nil {
				return err
			}
		}
		number, err := queries.PublishProblem(ctx, sqlc.PublishProblemParams{
			ID: problemID, CurrentVersionID: pgtype.Text{String: versionID, Valid: true},
		})
		no = number.Int32
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "problem_slug_key" {
		return 0, biz.ErrProblemSlugExists
	}
	if err != nil {
		return 0, err
	}
	return no, nil
}

func newProblemID() string {
	id := uuid.New()
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(id[:])
}

func (r *problemRepo) GetPublished(ctx context.Context, slug string) (*biz.Problem, error) {
	row, err := r.data.queries.GetPublishedProblem(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	return problemToBiz(row)
}

func problemToBiz(row sqlc.GetPublishedProblemRow) (*biz.Problem, error) {
	var samples []problemSample
	if err := json.Unmarshal(row.Samples, &samples); err != nil {
		return nil, fmt.Errorf("decode problem samples: %w", err)
	}
	var templates map[string]string
	if err := json.Unmarshal(row.Templates, &templates); err != nil {
		return nil, fmt.Errorf("decode problem templates: %w", err)
	}

	problem := &biz.Problem{
		Slug: row.Slug, Title: row.Title, Difficulty: row.Difficulty,
		StatementMD: row.StatementMd, Mode: row.Mode, TimeLimitMS: row.TimeLimitMs, MemoryLimitKB: row.MemoryLimitKb,
		Samples: make([]biz.ProblemSample, 0, len(samples)), Templates: templates, No: row.No.Int32,
	}
	for _, sample := range samples {
		problem.Samples = append(problem.Samples, biz.ProblemSample{
			Input: sample.Input, ExpectedOutput: sample.ExpectedOutput,
		})
	}
	return problem, nil
}

func (r *problemRepo) ListPublished(ctx context.Context, afterNo int32, tag string, limit int32) ([]biz.ProblemSummary, error) {
	rows, err := r.data.queries.ListPublishedProblems(ctx, sqlc.ListPublishedProblemsParams{
		AfterNo: afterNo, Tag: tag, PageLimit: limit,
	})
	if err != nil {
		return nil, err
	}
	problems := make([]biz.ProblemSummary, 0, len(rows))
	for _, row := range rows {
		var tags []string
		if err := json.Unmarshal(row.Tags, &tags); err != nil {
			return nil, fmt.Errorf("decode tags for problem %s: %w", row.Slug, err)
		}
		problems = append(problems, biz.ProblemSummary{
			// Published rows always carry a display number (see problem_published_no).
			Slug: row.Slug, Title: row.Title, Difficulty: row.Difficulty, Tags: tags, No: row.No.Int32,
		})
	}
	return problems, nil
}
