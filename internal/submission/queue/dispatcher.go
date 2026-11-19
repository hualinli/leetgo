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
}

func NewDispatcher(jobs biz.SubmissionJobRepo, publisher *Publisher) *Dispatcher {
	return &Dispatcher{jobs: jobs, publisher: publisher}
}

func (d *Dispatcher) Run(ctx context.Context) {
	defer d.publisher.disconnect()
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
		published, err := d.jobs.PublishNextSubmissionJob(attempt, d.publisher.publish)
		cancel()
		if published {
			continue
		}
		if ctx.Err() != nil {
			return
		}
		delay := 500 * time.Millisecond
		if err != nil {
			slog.Warn("publish submission job", "err", err)
			delay = 3 * time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
