package queue

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/hualinli/leetgo/internal/biz"
)

const (
	retryScanInterval = 3 * time.Second
	idleScanInterval  = 15 * time.Second
)

// Dispatcher 负责将 authoring_job Outbox 记录可靠发布至 RabbitMQ，并在空闲时兜底补投。
type Dispatcher struct {
	jobs      biz.AuthoringJobOutboxRepo
	publisher *Publisher
	retry     chan struct{}
	inFlight  sync.WaitGroup
}

func NewDispatcher(jobs biz.AuthoringJobOutboxRepo, publisher *Publisher) *Dispatcher {
	return &Dispatcher{
		jobs:      jobs,
		publisher: publisher,
		retry:     make(chan struct{}, 1),
	}
}

func (d *Dispatcher) DispatchAuthoringJob(ctx context.Context, id string) {
	ready := make(chan struct{}, 1)
	d.inFlight.Go(func() {
		defer close(ready)
		if _, err := d.tryPublish(context.WithoutCancel(ctx), id, ready); err != nil {
			slog.Warn("publish authoring job", "job_id", id, "err", err)
			select {
			case d.retry <- struct{}{}:
			default:
			}
		}
	})
	select {
	case <-ready:
	case <-ctx.Done():
	}
}

func (d *Dispatcher) Wait() { d.inFlight.Wait() }

func (d *Dispatcher) Run(ctx context.Context) {
	for ctx.Err() == nil {
		published, err := d.tryPublish(ctx, "", nil)
		if published {
			continue
		}
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("retry authoring jobs", "err", err)
			if !waitInterval(ctx, nil, retryScanInterval) {
				return
			}
			continue
		}
		if !waitInterval(ctx, d.retry, idleScanInterval) {
			return
		}
	}
}

func (d *Dispatcher) tryPublish(ctx context.Context, id string, ready chan<- struct{}) (bool, error) {
	attempt, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if id == "" {
		return d.jobs.PublishNextAuthoringJob(attempt, d.publisher.Publish)
	}
	return false, d.jobs.PublishAuthoringJob(attempt, id, func(ctx context.Context, jobID string) error {
		if err := d.publisher.Publish(ctx, jobID); err != nil {
			return err
		}
		ready <- struct{}{}
		return nil
	})
}

func waitInterval(ctx context.Context, wake <-chan struct{}, interval time.Duration) bool {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-wake:
		return true
	case <-timer.C:
		return true
	}
}
