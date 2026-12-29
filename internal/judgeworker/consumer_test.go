package judgeworker

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/judge"
	"github.com/hualinli/leetgo/internal/server"
	"github.com/hualinli/leetgo/internal/service"
	"github.com/hualinli/leetgo/internal/submission/queue"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestDeliveryShutdownGraceStartsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	const grace = 10 * time.Millisecond
	var progressed atomic.Bool
	handleDelivery(ctx, ConsumerOptions{ShutdownGrace: grace}, amqp.Delivery{}, &sync.Mutex{}, &progressed, func(error) {},
		func(inFlight context.Context, _ []byte) Outcome {
			time.Sleep(2 * grace)
			if inFlight.Err() != nil {
				t.Error("shutdown grace expired while the worker was still running")
			}
			cancel()
			select {
			case <-inFlight.Done():
			case <-time.After(time.Second):
				t.Error("shutdown grace did not cancel the in-flight task")
			}
			return OutcomeRetry
		}, func() error { return nil })
}

func TestDeliveryCount(t *testing.T) {
	cases := []struct {
		name    string
		headers amqp.Table
		want    int64
	}{
		{name: "nil table", headers: nil, want: 0},
		{name: "missing key", headers: amqp.Table{"other": int64(3)}, want: 0},
		{name: "nil value", headers: amqp.Table{"x-delivery-count": nil}, want: 0},
		{name: "int64", headers: amqp.Table{"x-delivery-count": int64(2)}, want: 2},
		{name: "int32", headers: amqp.Table{"x-delivery-count": int32(4)}, want: 4},
		{name: "int16", headers: amqp.Table{"x-delivery-count": int16(5)}, want: 5},
		{name: "int8", headers: amqp.Table{"x-delivery-count": int8(6)}, want: 6},
		{name: "int", headers: amqp.Table{"x-delivery-count": int(7)}, want: 7},
		{name: "negative int64", headers: amqp.Table{"x-delivery-count": int64(-3)}, want: 0},
		{name: "negative int32", headers: amqp.Table{"x-delivery-count": int32(-1)}, want: 0},
		{name: "uint32", headers: amqp.Table{"x-delivery-count": uint32(9)}, want: 9},
		{name: "uint64 within int64", headers: amqp.Table{"x-delivery-count": uint64(11)}, want: 11},
		{name: "uint64 overflow clamped", headers: amqp.Table{"x-delivery-count": uint64(math.MaxUint64)}, want: math.MaxInt64},
		{name: "non integer", headers: amqp.Table{"x-delivery-count": "2"}, want: 0},
	}

	for _, tc := range cases {
		if got := deliveryCount(tc.headers); got != tc.want {
			t.Fatalf("%s: deliveryCount = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestRetryBackoff(t *testing.T) {
	cases := []struct {
		name     string
		base     time.Duration
		maxDelay time.Duration
		attempt  int64
		limit    int64
		want     time.Duration
	}{
		{name: "zero base", base: 0, maxDelay: 15 * time.Second, attempt: 0, limit: 3, want: 0},
		{name: "negative base", base: -time.Second, maxDelay: 15 * time.Second, attempt: 0, limit: 3, want: 0},
		{name: "attempt 0", base: 2 * time.Second, maxDelay: 15 * time.Second, attempt: 0, limit: 3, want: 2 * time.Second},
		{name: "attempt 1", base: 2 * time.Second, maxDelay: 15 * time.Second, attempt: 1, limit: 3, want: 4 * time.Second},
		{name: "attempt 2", base: 2 * time.Second, maxDelay: 15 * time.Second, attempt: 2, limit: 3, want: 8 * time.Second},
		{name: "at limit", base: 2 * time.Second, maxDelay: 15 * time.Second, attempt: 3, limit: 3, want: 0},
		{name: "past limit", base: 2 * time.Second, maxDelay: 15 * time.Second, attempt: 4, limit: 3, want: 0},
		{name: "clamped to maxDelay", base: 2 * time.Second, maxDelay: 15 * time.Second, attempt: 3, limit: 0, want: 15 * time.Second},
		{name: "odd maxDelay preserves doubling below cap", base: 4, maxDelay: 9, attempt: 1, limit: 0, want: 8},
		{name: "odd maxDelay clamps above cap", base: 4, maxDelay: 9, attempt: 2, limit: 0, want: 9},
		{name: "large attempt no overflow", base: 2 * time.Second, maxDelay: 15 * time.Second, attempt: 1000, limit: 0, want: 15 * time.Second},
		{name: "unbounded large attempt no overflow", base: time.Second, maxDelay: 0, attempt: 60, limit: 0, want: time.Second << 30},
	}

	for _, tc := range cases {
		if got := retryBackoff(tc.base, tc.maxDelay, tc.attempt, tc.limit); got != tc.want {
			t.Fatalf("%s: retryBackoff = %v, want %v", tc.name, got, tc.want)
		}
	}
}

type threadSafeCoreRepo struct {
	biz.SubmissionRepo
	mu         sync.Mutex
	task       *biz.JudgeTask
	cases      []biz.JudgeTestCase
	lastReport *biz.JudgeResult
	reported   chan biz.JudgeResult
	notFound   chan string
}

func (r *threadSafeCoreRepo) GetJudgeTask(_ context.Context, jobID string) (*biz.JudgeTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.task == nil || r.task.JobID != jobID {
		return nil, biz.ErrSubmissionNotFound
	}
	copied := *r.task
	return &copied, nil
}

func (r *threadSafeCoreRepo) ListProblemVersionTestCases(_ context.Context, versionID string) ([]biz.JudgeTestCase, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.task == nil || versionID != r.task.ProblemVersionID {
		return nil, biz.ErrProblemNotFound
	}
	return r.cases, nil
}

func (r *threadSafeCoreRepo) ReportJudgeResult(_ context.Context, res biz.JudgeResult) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.task == nil || r.task.JobID != res.JobID {
		if r.notFound != nil {
			select {
			case r.notFound <- res.JobID:
			default:
			}
		}
		return "", biz.ErrSubmissionNotFound
	}
	if r.task.State != "queued" {
		return "", nil
	}
	r.task.State = res.State
	copied := res
	r.lastReport = &copied
	select {
	case r.reported <- copied:
	default:
	}
	return r.task.SubmissionID, nil
}

type failingExecutor struct {
	calls atomic.Int32
}

func (e *failingExecutor) Judge(context.Context, judge.Request) (judge.Report, error) {
	e.calls.Add(1)
	return judge.Report{}, judge.ErrExecutorFile
}

func TestConsumeRetryAndDeadLetterRabbitMQ(t *testing.T) {
	url := os.Getenv("LEETGO_TEST_RABBITMQ")
	if url == "" {
		t.Skip("LEETGO_TEST_RABBITMQ not set; use a disposable vhost")
	}

	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()

	if err := queue.DeclareSubmitQueue(ch); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueuePurge(queue.SubmitQueue, false); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueuePurge(queue.DeadLetterQueue, false); err != nil {
		t.Fatal(err)
	}

	jobID := strings.Repeat("D", 26)
	repo := &threadSafeCoreRepo{
		task: &biz.JudgeTask{
			JobID:            jobID,
			SubmissionID:     strings.Repeat("E", 26),
			ProblemVersionID: "01K00000000000000000000101",
			Language:         "go",
			Source:           "package main\nfunc main(){}\n",
			State:            "queued",
			Mode:             "stdin_stdout",
			TimeLimitMS:      1500,
			MemoryLimitKB:    65536,
		},
		cases:    []biz.JudgeTestCase{{Kind: "sample", Ordinal: 1, Input: "1\n", Expected: "1\n"}},
		reported: make(chan biz.JudgeResult, 1),
		notFound: make(chan string, 1),
	}
	coreSrv := server.NewCoreServer(&conf.Server{}, &service.UserService{}, &service.ProblemService{},
		service.NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil)), nil, nil)
	listener := bufconn.Listen(1 << 20)
	go func() { _ = coreSrv.Serve(listener) }()
	t.Cleanup(coreSrv.Server.Stop)

	grpcConn, err := grpc.NewClient("passthrough:///judge-worker-rmq-test",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = grpcConn.Close() })

	exec := &failingExecutor{}
	proc := NewProcessor(v1.NewInternalSubmissionServiceClient(grpcConn), exec, nil)

	var everReady, currentReady atomic.Bool
	consumeCtx, consumeCancel := context.WithCancel(t.Context())
	defer consumeCancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- Consume(consumeCtx, url, proc, ConsumerOptions{
			Concurrency:   1,
			RetryDelay:    20 * time.Millisecond,
			MaxRetryDelay: 50 * time.Millisecond,
			OnReady: func(ready bool) {
				currentReady.Store(ready)
				if ready {
					everReady.Store(true)
				}
			},
		})
	}()

	body, err := json.Marshal(queue.JobMessage{JobID: jobID})
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.PublishWithContext(t.Context(), queue.SubmitExchange, queue.SubmitQueue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, ContentType: "application/json", MessageId: jobID, Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	select {
	case res := <-repo.reported:
		if res.JobID != jobID || res.State != "failed" || res.Verdict != "SE" {
			t.Fatalf("unexpected DLQ result = %+v", res)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for dead-letter failed/SE report")
	}

	if calls := exec.calls.Load(); calls < 2 || calls > queue.SubmitDeliveryLimit+2 {
		t.Fatalf("executor attempts = %d, want between 2 and %d", calls, queue.SubmitDeliveryLimit+2)
	}

	// 发布畸形消息及随后一条不存在的哨兵任务；单并发 Qos(1) 下哨兵进入死信回写时，前一条畸形消息必已被拒收出队。
	if err := ch.PublishWithContext(t.Context(), queue.SubmitExchange, queue.SubmitQueue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, ContentType: "application/json", Body: []byte("not-json"),
	}); err != nil {
		t.Fatal(err)
	}
	sentinelID := strings.Repeat("F", 26)
	sentinelBody, err := json.Marshal(queue.JobMessage{JobID: sentinelID})
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.PublishWithContext(t.Context(), queue.SubmitExchange, queue.SubmitQueue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, ContentType: "application/json", MessageId: sentinelID, Body: sentinelBody,
	}); err != nil {
		t.Fatal(err)
	}

	select {
	case gotID := <-repo.notFound:
		if gotID != sentinelID {
			t.Fatalf("dead-letter notFound job = %q, want %q", gotID, sentinelID)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for dead-letter consumer to reach sentinel message")
	}
	// 等待哨兵消息自身的 Reject(false) 完成确认。
	time.Sleep(50 * time.Millisecond)

	deadline := time.Now().Add(5 * time.Second)
	for {
		subQ, err1 := ch.QueueDeclarePassive(queue.SubmitQueue, true, false, false, false, nil)
		dlqQ, err2 := ch.QueueDeclarePassive(queue.DeadLetterQueue, true, false, false, false, nil)
		if err1 == nil && err2 == nil && subQ.Messages == 0 && dlqQ.Messages == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("queues did not drain: submit=(%d, %v) dead=(%d, %v)", subQ.Messages, err1, dlqQ.Messages, err2)
		}
		time.Sleep(25 * time.Millisecond)
	}

	consumeCancel()
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Consume returned %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for Consume to exit after cancel")
	}
	if !everReady.Load() || currentReady.Load() {
		t.Fatalf("unexpected ready state: everReady=%v currentReady=%v", everReady.Load(), currentReady.Load())
	}
}
