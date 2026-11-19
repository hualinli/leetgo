package data

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type submissionRepo struct {
	data *Data
}

func NewSubmissionRepo(data *Data) biz.SubmissionRepo {
	return &submissionRepo{data: data}
}

func (r *submissionRepo) CreateSubmission(ctx context.Context, userID uuid.UUID, submission biz.Submission) (*biz.Submission, string, error) {
	jobID := newRecordID()
	var row sqlc.Submission
	err := pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		var err error
		row, err = queries.InsertSubmission(ctx, sqlc.InsertSubmissionParams{
			ID: newRecordID(), UserID: userID, Slug: submission.Slug, Lang: submission.Language, Code: submission.Source,
		})
		if err != nil {
			return err
		}
		return queries.InsertJudgeJob(ctx, sqlc.InsertJudgeJobParams{ID: jobID, SubmissionID: row.ID})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", biz.ErrProblemNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "submission_user_id_fkey" {
		return nil, "", biz.ErrUserNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return submissionToBiz(row, submission.Slug), jobID, nil
}

func (r *submissionRepo) GetOwnedSubmission(ctx context.Context, userID uuid.UUID, id string) (*biz.Submission, error) {
	row, err := r.data.queries.GetOwnedSubmission(ctx, sqlc.GetOwnedSubmissionParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrSubmissionNotFound
	}
	if err != nil {
		return nil, err
	}
	return submissionToBiz(row.Submission, row.Slug), nil
}

func submissionToBiz(row sqlc.Submission, slug string) *biz.Submission {
	return &biz.Submission{
		ID: row.ID, Slug: slug, ProblemVersionID: row.ProblemVersionID, Language: row.Lang, Source: row.Code,
		State: row.State, Verdict: row.Verdict.String, CreatedAt: row.CreatedAt,
	}
}
