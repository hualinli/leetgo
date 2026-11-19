package data

import (
	"context"
	"errors"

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
