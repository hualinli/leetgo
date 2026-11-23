package judgeworker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hualinli/leetgo/internal/submission/queue"
	amqp "github.com/rabbitmq/amqp091-go"
)

const consumerTag = "leetgo-judge-worker"

// ConsumerOptions 控制并发度、瞬断重试间隔与停机宽限窗口。
type ConsumerOptions struct {
	Concurrency   int
	RetryDelay    time.Duration
	ShutdownGrace time.Duration
}

func (o ConsumerOptions) withDefaults() ConsumerOptions {
	if o.Concurrency <= 0 {
		o.Concurrency = 2
	}
	if o.RetryDelay <= 0 {
		o.RetryDelay = time.Second
	}
	if o.ShutdownGrace <= 0 {
		o.ShutdownGrace = 30 * time.Second
	}
	return o
}

// Consume 持续消费 RabbitMQ 判题任务队列，并在断线后指数退避重连。
func Consume(ctx context.Context, url string, proc *Processor, opts ConsumerOptions) error {
	if url == "" || proc == nil {
		return errors.New("judge queue URL and processor required")
	}
	if _, err := amqp.ParseURI(url); err != nil {
		return errors.New("invalid rabbitmq URL")
	}
	opts = opts.withDefaults()

	delay := 250 * time.Millisecond
	for {
		progress, err := consumeConnection(ctx, url, proc, opts)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			return nil
		}
		if progress {
			delay = 250 * time.Millisecond
		}
		slog.Warn("judge worker disconnected; retrying", "err", err, "retry_in", delay)
		if !sleepContext(ctx, delay) {
			return ctx.Err()
		}
		delay = min(delay*2, 10*time.Second)
	}
}

func consumeConnection(ctx context.Context, url string, proc *Processor, opts ConsumerOptions) (bool, error) {
	conn, err := amqp.DialConfig(url, amqp.Config{
		Heartbeat: 10 * time.Second,
		Dial:      amqp.DefaultDial(5 * time.Second),
	})
	if err != nil {
		return false, err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return false, err
	}
	defer ch.Close()

	if err := queue.DeclareSubmitQueue(ch); err != nil {
		return false, err
	}
	if err := ch.Qos(opts.Concurrency, 0, false); err != nil {
		return false, err
	}
	deliveries, err := ch.Consume(queue.SubmitQueue, consumerTag, false, false, false, false, nil)
	if err != nil {
		return false, err
	}

	var (
		ackMu      sync.Mutex
		progressed atomic.Bool
		errMu      sync.Mutex
		firstErr   error
	)
	recordErr := func(e error) {
		errMu.Lock()
		if firstErr == nil {
			firstErr = e
		}
		errMu.Unlock()
	}

	// 收到取消信号时先向 broker 取消订阅以停止新投递，待在飞任务全部落库确认后再关连接。
	stopWatch := make(chan struct{})
	cancelDone := make(chan struct{})
	go func() {
		defer close(cancelDone)
		select {
		case <-ctx.Done():
			ackMu.Lock()
			_ = ch.Cancel(consumerTag, false)
			ackMu.Unlock()
		case <-stopWatch:
		}
	}()
	defer func() {
		close(stopWatch)
		<-cancelDone
	}()

	var wg sync.WaitGroup
	for range opts.Concurrency {
		wg.Go(func() {
			for d := range deliveries {
				if ctx.Err() != nil {
					ackMu.Lock()
					ackErr := d.Nack(false, true)
					ackMu.Unlock()
					if ackErr != nil {
						recordErr(ackErr)
					}
					continue
				}

				inFlightCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), opts.ShutdownGrace)
				outcome := proc.ProcessMessage(inFlightCtx, d.Body)
				cancel()

				var ackErr error
				switch outcome {
				case OutcomeAck:
					ackMu.Lock()
					ackErr = d.Ack(false)
					ackMu.Unlock()
					if ackErr == nil {
						progressed.Store(true)
					}
				case OutcomeReject:
					ackMu.Lock()
					ackErr = d.Reject(false)
					ackMu.Unlock()
					if ackErr == nil {
						progressed.Store(true)
					}
				case OutcomeRetry:
					sleepContext(ctx, opts.RetryDelay)
					ackMu.Lock()
					ackErr = d.Nack(false, true)
					ackMu.Unlock()
				}
				if ackErr != nil {
					recordErr(ackErr)
				}
			}
		})
	}
	wg.Wait()

	if ctx.Err() != nil {
		return progressed.Load(), ctx.Err()
	}
	errMu.Lock()
	err = firstErr
	errMu.Unlock()
	if err != nil {
		return progressed.Load(), err
	}
	return progressed.Load(), errors.New("judge queue connection closed")
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
