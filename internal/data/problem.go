package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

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

	problemID, versionID := newRecordID(), newRecordID()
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
		if err := insertProblemTestCases(ctx, queries, versionID, "sample", problem.Samples); err != nil {
			return err
		}
		if err := insertProblemTestCases(ctx, queries, versionID, "hidden", problem.HiddenCases); err != nil {
			return err
		}
		if err := insertProblemTestCases(ctx, queries, versionID, "edge", problem.EdgeCases); err != nil {
			return err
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

func (r *problemRepo) UpdatePublished(ctx context.Context, slug string, update biz.ProblemUpdate) (*biz.Problem, error) {
	var updated *biz.Problem
	err := pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		current, err := queries.LockPublishedProblem(ctx, slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return biz.ErrProblemNotFound
		}
		if err != nil {
			return err
		}

		previousID, versionID := current.CurrentVersionID.String, newRecordID()
		var statement pgtype.Text
		if update.StatementMD != nil {
			statement = pgtype.Text{String: *update.StatementMD, Valid: true}
		}
		if err := queries.InsertNextProblemVersion(ctx, sqlc.InsertNextProblemVersionParams{
			ID: versionID, PreviousID: previousID, StatementMd: statement,
		}); err != nil {
			return err
		}
		if err := copyProblemVersionCases(
			ctx, queries, previousID, versionID,
			update.Samples == nil, update.HiddenCases == nil, update.EdgeCases == nil,
		); err != nil {
			return err
		}
		if update.Samples != nil {
			if err := insertProblemTestCases(ctx, queries, versionID, "sample", update.Samples); err != nil {
				return err
			}
		}
		if update.HiddenCases != nil {
			if err := insertProblemTestCases(ctx, queries, versionID, "hidden", *update.HiddenCases); err != nil {
				return err
			}
		}
		if update.EdgeCases != nil {
			if err := insertProblemTestCases(ctx, queries, versionID, "edge", *update.EdgeCases); err != nil {
				return err
			}
		}
		if err := queries.SetCurrentProblemVersion(ctx, sqlc.SetCurrentProblemVersionParams{
			ID: current.ID, CurrentVersionID: pgtype.Text{String: versionID, Valid: true},
		}); err != nil {
			return err
		}

		updated, err = getPublishedProblem(ctx, queries, slug)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *problemRepo) ArchiveProblem(ctx context.Context, slug string) error {
	count, err := r.data.queries.ArchiveProblem(ctx, slug)
	if err != nil {
		return err
	}
	if count == 0 {
		return biz.ErrProblemNotFound
	}
	return nil
}

func copyProblemVersionCases(
	ctx context.Context,
	queries *sqlc.Queries,
	previousID, versionID string,
	copySamples, copyHidden, copyEdge bool,
) error {
	sourceIDs, err := queries.ListProblemVersionCaseIDs(ctx, sqlc.ListProblemVersionCaseIDsParams{
		ProblemVersionID: previousID,
		CopySamples:      copySamples,
		CopyHidden:       copyHidden,
		CopyEdge:         copyEdge,
	})
	if err != nil || len(sourceIDs) == 0 {
		return err
	}
	targetIDs := make([]string, len(sourceIDs))
	for i := range targetIDs {
		targetIDs[i] = newRecordID()
	}
	return queries.CopyProblemVersionCases(ctx, sqlc.CopyProblemVersionCasesParams{
		VersionID: versionID, SourceIds: sourceIDs, TargetIds: targetIDs,
	})
}

func insertProblemTestCases(ctx context.Context, queries *sqlc.Queries, versionID, kind string, cases []biz.ProblemSample) error {
	for i, tc := range cases {
		if err := queries.InsertProblemTestCase(ctx, sqlc.InsertProblemTestCaseParams{
			ID: newRecordID(), ProblemVersionID: versionID, Kind: kind, Ordinal: int32(i + 1),
			Input:    pgtype.Text{String: tc.Input, Valid: true},
			Expected: pgtype.Text{String: tc.ExpectedOutput, Valid: true},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *problemRepo) GetPublished(ctx context.Context, slug string) (*biz.Problem, error) {
	return getPublishedProblem(ctx, r.data.queries, slug)
}

func (r *problemRepo) GetPublishedAdmin(ctx context.Context, slug string) (*biz.Problem, error) {
	row, err := r.data.queries.GetPublishedAdminProblem(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	return adminProblemToBiz(row)
}

func getPublishedProblem(ctx context.Context, queries *sqlc.Queries, slug string) (*biz.Problem, error) {
	row, err := queries.GetPublishedProblem(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	return problemToBiz(row)
}

func decodeProblemCases(raw []byte, kind string) ([]biz.ProblemSample, error) {
	var cases []problemSample
	if err := json.Unmarshal(raw, &cases); err != nil {
		return nil, fmt.Errorf("decode problem %s: %w", kind, err)
	}
	converted := make([]biz.ProblemSample, 0, len(cases))
	for _, tc := range cases {
		converted = append(converted, biz.ProblemSample{
			Input: tc.Input, ExpectedOutput: tc.ExpectedOutput,
		})
	}
	return converted, nil
}

func problemToBiz(row sqlc.GetPublishedProblemRow) (*biz.Problem, error) {
	samples, err := decodeProblemCases(row.Samples, "samples")
	if err != nil {
		return nil, err
	}
	var templates map[string]string
	if err := json.Unmarshal(row.Templates, &templates); err != nil {
		return nil, fmt.Errorf("decode problem templates: %w", err)
	}

	return &biz.Problem{
		Slug: row.Slug, Title: row.Title, Difficulty: row.Difficulty,
		StatementMD: row.StatementMd, Mode: row.Mode, TimeLimitMS: row.TimeLimitMs, MemoryLimitKB: row.MemoryLimitKb,
		Samples: samples, Templates: templates, No: row.No.Int32,
	}, nil
}

func adminProblemToBiz(row sqlc.GetPublishedAdminProblemRow) (*biz.Problem, error) {
	samples, err := decodeProblemCases(row.Samples, "samples")
	if err != nil {
		return nil, err
	}
	hiddenCases, err := decodeProblemCases(row.HiddenCases, "hidden cases")
	if err != nil {
		return nil, err
	}
	edgeCases, err := decodeProblemCases(row.EdgeCases, "edge cases")
	if err != nil {
		return nil, err
	}
	var templates map[string]string
	if err := json.Unmarshal(row.Templates, &templates); err != nil {
		return nil, fmt.Errorf("decode problem templates: %w", err)
	}

	return &biz.Problem{
		Slug: row.Slug, Title: row.Title, Difficulty: row.Difficulty,
		StatementMD: row.StatementMd, Mode: row.Mode, TimeLimitMS: row.TimeLimitMs, MemoryLimitKB: row.MemoryLimitKb,
		Samples: samples, Templates: templates, No: row.No.Int32,
		HiddenCases: hiddenCases, EdgeCases: edgeCases, Version: row.Ver,
	}, nil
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
