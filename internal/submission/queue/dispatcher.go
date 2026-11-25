package queue

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/hualinli/leetgo/internal/biz"
)

type Dispatcher struct {
	jobs     biz.SubmissionJobRepo               // 提交任务的 repo 接口
	publish  func(context.Context, string) error // 发布提交任务的函数
	inUse    chan struct{}                       // 正在使用的信号通道
	retry    chan struct{}                       // 重试的信号通道
	inFlight sync.WaitGroup                      // 正在执行的提交任务数
}

func NewDispatcher(jobs biz.SubmissionJobRepo, publisher *Publisher) *Dispatcher {
	return &Dispatcher{jobs: jobs, publish: publisher.publish, inUse: make(chan struct{}, 1), retry: make(chan struct{}, 1)}
}

// 将提交任务分发到队列中。
func (d *Dispatcher) DispatchSubmissionJob(ctx context.Context, id string) {
	ready := make(chan struct{}, 1)
	d.inFlight.Go(func() {
		defer close(ready)
		// 请求在 broker 确认后就能返回，事务继续完成发布记账。
		publish := func(ctx context.Context, id string) error {
			if err := d.publish(ctx, id); err != nil {
				return err
			}
			ready <- struct{}{}
			return nil
		}
		if _, err := d.tryPublish(context.WithoutCancel(ctx), id, publish); err != nil {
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

// Wait 等待服务停止接收请求前已开始的投递完成。
func (d *Dispatcher) Wait() { d.inFlight.Wait() }

// 启动时恢复遗留任务，处理完后等待失败通知。
func (d *Dispatcher) Run(ctx context.Context) {
	for ctx.Err() == nil {
		published, err := d.tryPublish(ctx, "", d.publish)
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

func (d *Dispatcher) tryPublish(ctx context.Context, id string, publish func(context.Context, string) error) (bool, error) {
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
		return false, d.jobs.PublishSubmissionJob(attempt, id, publish)
	}
	return d.jobs.PublishNextSubmissionJob(attempt, publish)
}
