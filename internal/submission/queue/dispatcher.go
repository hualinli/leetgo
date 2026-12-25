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

type Dispatcher struct {
	jobs      biz.SubmissionJobRepo // 提交任务的 repo 接口
	available chan func(context.Context, string) error
	retry     chan struct{}  // 重试的信号通道
	inFlight  sync.WaitGroup // 正在执行的提交任务数
}

func NewDispatcher(jobs biz.SubmissionJobRepo, publisher *Publisher) *Dispatcher {
	d := &Dispatcher{
		jobs:      jobs,
		available: make(chan func(context.Context, string) error, len(publisher.sessions)),
		retry:     make(chan struct{}, 1),
	}
	for i := range publisher.sessions {
		d.available <- publisher.sessions[i].publish
	}
	return d
}

// 将提交任务分发到队列中。
func (d *Dispatcher) DispatchSubmissionJob(ctx context.Context, id string) {
	ready := make(chan struct{}, 1)
	d.inFlight.Go(func() {
		defer close(ready)
		if _, err := d.tryPublish(context.WithoutCancel(ctx), id, ready); err != nil {
			slog.Warn("publish submission job", "job_id", id, "err", err)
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

// Wake 非阻塞地唤醒后台补投循环（例如巡检发现未发布任务滞后时调用）。
func (d *Dispatcher) Wake() {
	select {
	case d.retry <- struct{}{}:
	default:
	}
}

// Wait 等待服务停止接收请求前已开始的投递完成。
func (d *Dispatcher) Wait() { d.inFlight.Wait() }

// Run 在启动时扫描遗留任务，平时通过失败信号即时重试，并低频兜底扫描多实例遗留任务。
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
			slog.Warn("retry submission jobs", "err", err)
			if !waitRetryOrIdle(ctx, nil, retryScanInterval) {
				return
			}
			continue
		}
		if !waitRetryOrIdle(ctx, d.retry, idleScanInterval) {
			return
		}
	}
}

func waitRetryOrIdle(ctx context.Context, wake <-chan struct{}, interval time.Duration) bool {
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

func (d *Dispatcher) tryPublish(ctx context.Context, id string, ready chan<- struct{}) (bool, error) {
	attempt, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var publish func(context.Context, string) error
	select {
	case publish = <-d.available:
	case <-attempt.Done():
		return false, attempt.Err()
	}
	defer func() { d.available <- publish }()
	if id == "" {
		return d.jobs.PublishNextSubmissionJob(attempt, publish)
	}
	return false, d.jobs.PublishSubmissionJob(attempt, id, func(ctx context.Context, id string) error {
		if err := publish(ctx, id); err != nil {
			return err
		}
		// 请求在确认后返回，发布连接在事务结束后归还。
		ready <- struct{}{}
		return nil
	})
}
