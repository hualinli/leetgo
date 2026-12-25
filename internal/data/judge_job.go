package data

import (
	"context"
	"errors"
	"time"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
)

type submissionJobRepo struct {
	data *Data
}

func NewSubmissionJobRepo(data *Data) biz.SubmissionJobRepo {
	return &submissionJobRepo{data: data}
}

type submissionReconcileRepo struct {
	data *Data
}

func NewSubmissionReconcileRepo(data *Data) biz.SubmissionReconcileRepo {
	return &submissionReconcileRepo{data: data}
}

func (r *submissionReconcileRepo) SummarizeStaleQueued(ctx context.Context, cutoff time.Time) (biz.StaleQueuedSummary, error) {
	row, err := r.data.queries.SummarizeStaleQueuedSubmissions(ctx, cutoff)
	if err != nil {
		return biz.StaleQueuedSummary{}, err
	}
	summary := biz.StaleQueuedSummary{
		UnpublishedCount: row.UnpublishedCount,
		PublishedCount:   row.PublishedCount,
	}
	if row.UnpublishedCount > 0 {
		t := row.OldestUnpublishedAt
		summary.OldestUnpublishedAt = &t
	}
	if row.PublishedCount > 0 {
		t := row.OldestPublishedAt
		summary.OldestPublishedAt = &t
	}
	return summary, nil
}

func (r *submissionReconcileRepo) ListStalePublishedQueued(ctx context.Context, cutoff time.Time, maxRows int32) ([]biz.StaleQueuedSubmission, error) {
	rows, err := r.data.queries.ListStalePublishedQueuedSubmissions(ctx, sqlc.ListStalePublishedQueuedSubmissionsParams{
		Cutoff:  cutoff,
		MaxRows: maxRows,
	})
	if err != nil {
		return nil, err
	}
	items := make([]biz.StaleQueuedSubmission, 0, len(rows))
	for _, row := range rows {
		items = append(items, biz.StaleQueuedSubmission{
			SubmissionID: row.SubmissionID,
			JobID:        row.JobID,
			CreatedAt:    row.CreatedAt,
			PublishedAt:  row.PublishedAt.Time,
		})
	}
	return items, nil
}

func (r *submissionJobRepo) PublishNextSubmissionJob(ctx context.Context, publish func(context.Context, string) error) (bool, error) {
	return r.publishJob(ctx, "", publish)
}

func (r *submissionJobRepo) PublishSubmissionJob(ctx context.Context, id string, publish func(context.Context, string) error) error {
	_, err := r.publishJob(ctx, id, publish)
	return err
}

func (r *submissionJobRepo) publishJob(ctx context.Context, id string, publish func(context.Context, string) error) (bool, error) {
	var published bool
	err := pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		lockedID, err := lockUnpublishedJudgeJob(ctx, queries, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// 持锁等待 broker 确认，其他 core 实例会跳过这条任务。
		if err := publish(ctx, lockedID); err != nil {
			return err
		}
		if err := queries.MarkJudgeJobPublished(ctx, lockedID); err != nil {
			return err
		}
		published = true
		return nil
	})
	return published && err == nil, err
}

func lockUnpublishedJudgeJob(ctx context.Context, queries *sqlc.Queries, id string) (string, error) {
	if id != "" {
		return queries.LockUnpublishedJudgeJobByID(ctx, id)
	}
	return queries.LockUnpublishedJudgeJob(ctx)
}
