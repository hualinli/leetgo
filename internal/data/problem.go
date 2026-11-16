package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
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
