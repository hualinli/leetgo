package judgeworker

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hualinli/leetgo/internal/submission/queue"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	consumerTag     = "leetgo-judge-worker"
	deadConsumerTag = "leetgo-judge-dead-worker"
)

// ConsumerOptions 控制并发度、重试退避窗口、就绪回调与停机宽限时间。
type ConsumerOptions struct {
	Concurrency   int
	RetryDelay    time.Duration
	MaxRetryDelay time.Duration
	ShutdownGrace time.Duration
	OnReady       func(bool)
}

func (o ConsumerOptions) withDefaults() ConsumerOptions {
	if o.Concurrency <= 0 {
		o.Concurrency = 2
	}
	if o.RetryDelay <= 0 {
		o.RetryDelay = 2 * time.Second
	}
	if o.MaxRetryDelay <= 0 {
		o.MaxRetryDelay = max(15*time.Second, o.RetryDelay)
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

	dlqCh, err := conn.Channel()
	if err != nil {
		return false, err
	}
	defer dlqCh.Close()
	if err := dlqCh.Qos(1, 0, false); err != nil {
		return false, err
	}
	dlqDeliveries, err := dlqCh.Consume(queue.DeadLetterQueue, deadConsumerTag, false, false, false, false, nil)
	if err != nil {
		return false, err
	}

	setReady := func(ready bool) {
		if opts.OnReady != nil {
			opts.OnReady(ready)
		}
	}
	setReady(true)
	defer setReady(false)

	connCtx, connCancel := context.WithCancel(ctx)
	defer connCancel()

	var (
		ackMu      sync.Mutex
		dlqAckMu   sync.Mutex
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
		connCancel()
	}

	// 收到取消信号时向 broker 同时取消主队列与死信队列订阅，待在飞任务确认后再关连接。
	stopWatch := make(chan struct{})
	cancelDone := make(chan struct{})
	go func() {
		defer close(cancelDone)
		select {
		case <-connCtx.Done():
			ackMu.Lock()
			_ = ch.Cancel(consumerTag, false)
			ackMu.Unlock()
			dlqAckMu.Lock()
			_ = dlqCh.Cancel(deadConsumerTag, false)
			dlqAckMu.Unlock()
		case <-stopWatch:
		}
	}()
	defer func() {
		close(stopWatch)
		<-cancelDone
	}()

	var wg sync.WaitGroup
	wg.Go(func() {
		defer connCancel()
		var mainWg sync.WaitGroup
		for range opts.Concurrency {
			mainWg.Go(func() {
				for d := range deliveries {
					handleDelivery(connCtx, opts, d, &ackMu, &progressed, recordErr, proc.ProcessMessage, func() error {
						delay := retryBackoff(opts.RetryDelay, opts.MaxRetryDelay, deliveryCount(d.Headers), queue.SubmitDeliveryLimit)
						sleepContext(connCtx, delay)
						// RabbitMQ 4.3+ 中只有 basic.reject(requeue=true) 计入 quorum 队列投递上限并触发死信。
						ackMu.Lock()
						defer ackMu.Unlock()
						return d.Reject(true)
					})
				}
			})
		}
		mainWg.Wait()
	})
	wg.Go(func() {
		defer connCancel()
		var retryAttempt int64
		for d := range dlqDeliveries {
			outcome := handleDelivery(connCtx, opts, d, &dlqAckMu, &progressed, recordErr, proc.ProcessDeadLetter, func() error {
				delay := retryBackoff(opts.RetryDelay, opts.MaxRetryDelay, retryAttempt, 0)
				retryAttempt++
				sleepContext(connCtx, delay)
				dlqAckMu.Lock()
				defer dlqAckMu.Unlock()
				return d.Nack(false, true)
			})
			if outcome != OutcomeRetry {
				retryAttempt = 0
			}
		}
	})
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

func handleDelivery(
	connCtx context.Context,
	opts ConsumerOptions,
	d amqp.Delivery,
	ackMu *sync.Mutex,
	progressed *atomic.Bool,
	recordErr func(error),
	process func(context.Context, []byte) Outcome,
	onRetry func() error,
) Outcome {
	if connCtx.Err() != nil {
		ackMu.Lock()
		ackErr := d.Nack(false, true)
		ackMu.Unlock()
		if ackErr != nil {
			recordErr(ackErr)
		}
		return OutcomeRetry
	}

	inFlightCtx, cancel := context.WithCancel(context.WithoutCancel(connCtx))
	// 连接开始关闭时才给在飞任务启动停机倒计时。
	stopGrace := context.AfterFunc(connCtx, func() {
		timer := time.NewTimer(opts.ShutdownGrace)
		defer timer.Stop()
		select {
		case <-timer.C:
			cancel()
		case <-inFlightCtx.Done():
		}
	})
	outcome := process(inFlightCtx, d.Body)
	stopGrace()
	cancel()

	var ackErr error
	switch outcome {
	case OutcomeAck, OutcomeReject:
		ackMu.Lock()
		if outcome == OutcomeAck {
			ackErr = d.Ack(false)
		} else {
			ackErr = d.Reject(false)
		}
		ackMu.Unlock()
		if ackErr == nil {
			progressed.Store(true)
		}
	case OutcomeRetry:
		ackErr = onRetry()
	}
	if ackErr != nil {
		recordErr(ackErr)
	}
	return outcome
}

func deliveryCount(headers amqp.Table) int64 {
	if len(headers) == 0 {
		return 0
	}
	raw, ok := headers["x-delivery-count"]
	if !ok || raw == nil {
		return 0
	}
	switch v := raw.(type) {
	case int64:
		return max(v, 0)
	case int32:
		return max(int64(v), 0)
	case int16:
		return max(int64(v), 0)
	case int8:
		return max(int64(v), 0)
	case int:
		return max(int64(v), 0)
	case uint64:
		if v > math.MaxInt64 {
			return math.MaxInt64
		}
		return int64(v)
	case uint32:
		return int64(v)
	default:
		return 0
	}
}

func retryBackoff(base, maxDelay time.Duration, attempt, limit int64) time.Duration {
	if base <= 0 {
		return 0
	}
	if limit > 0 && attempt >= limit {
		return 0
	}
	if attempt < 0 {
		attempt = 0
	}
	if maxDelay > 0 && base > maxDelay {
		return maxDelay
	}
	delay := base
	for i := int64(0); i < attempt && i < 30; i++ {
		if maxDelay > 0 && delay > maxDelay/2 {
			return maxDelay
		}
		if delay > math.MaxInt64/2 {
			return time.Duration(math.MaxInt64)
		}
		delay *= 2
	}
	if maxDelay > 0 && delay > maxDelay {
		return maxDelay
	}
	return delay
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
