package data

import (
	"context"
	"errors"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/jackc/pgx/v5"
)

type submissionJobRepo struct {
	data *Data
}

func NewSubmissionJobRepo(data *Data) biz.SubmissionJobRepo {
	return &submissionJobRepo{data: data}
}

func (r *submissionJobRepo) PublishNextSubmissionJob(ctx context.Context, publish func(context.Context, string) error) (bool, error) {
	var published bool
	err := pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		id, err := queries.LockUnpublishedJudgeJob(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// 持锁等待 broker 确认，其他 core 实例会跳过这条任务。
		if err := publish(ctx, id); err != nil {
			return err
		}
		if err := queries.MarkJudgeJobPublished(ctx, id); err != nil {
			return err
		}
		published = true
		return nil
	})
	return published && err == nil, err
}
