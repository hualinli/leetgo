package queue

import (
	"context"
	"log/slog"
	"time"

	"github.com/hualinli/leetgo/internal/biz"
)

type Dispatcher struct {
	jobs      biz.SubmissionJobRepo
	publisher *Publisher
	inUse     chan struct{}
	retry     chan struct{}
}

func NewDispatcher(jobs biz.SubmissionJobRepo, publisher *Publisher) *Dispatcher {
	return &Dispatcher{jobs: jobs, publisher: publisher, inUse: make(chan struct{}, 1), retry: make(chan struct{}, 1)}
}

func (d *Dispatcher) DispatchSubmissionJob(ctx context.Context, id string) {
	if _, err := d.tryPublish(ctx, id); err != nil {
		slog.Warn("publish submission job", "job_id", id, "err", err)
		select {
		case d.retry <- struct{}{}:
		default:
		}
	}
}

func (d *Dispatcher) Run(ctx context.Context) {
	// 启动时恢复遗留任务，处理完后等待失败通知。
	for ctx.Err() == nil {
		published, err := d.tryPublish(ctx, "")
		if published {
			continue
		}
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("retry submission jobs", "err", err)
			timer := time.NewTimer(3 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				continue
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-d.retry:
		}
	}
}

func (d *Dispatcher) tryPublish(ctx context.Context, id string) (bool, error) {
	attempt, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	// 共享的 AMQP channel 一次只等待一条消息的确认。
	select {
	case d.inUse <- struct{}{}:
	case <-attempt.Done():
		return false, attempt.Err()
	}
	defer func() { <-d.inUse }()
	if id != "" {
		return false, d.jobs.PublishSubmissionJob(attempt, id, d.publisher.publish)
	}
	return d.jobs.PublishNextSubmissionJob(attempt, d.publisher.publish)
}
