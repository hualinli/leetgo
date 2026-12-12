package queue

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestDispatcherScansOnStartupFailureAndIdleFallback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := &submissionJobsProbe{}
		dispatcher := NewDispatcher(jobs, &Publisher{})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go dispatcher.Run(ctx)
		synctest.Wait()
		if scans, _ := jobs.snapshot(); scans != 1 {
			t.Fatalf("startup scans = %d, want 1", scans)
		}

		// 未满兜底间隔前不应额外扫表。
		time.Sleep(idleScanInterval - time.Second)
		synctest.Wait()
		if scans, _ := jobs.snapshot(); scans != 1 {
			t.Fatalf("scans before idle interval = %d, want 1", scans)
		}

		dispatcher.DispatchSubmissionJob(ctx, "confirmed")
		synctest.Wait()
		if scans, attempted := jobs.snapshot(); attempted != "confirmed" || scans != 1 {
			t.Fatalf("confirmed job: attempted = %q, scans = %d", attempted, scans)
		}

		// 本进程投递失败应立即唤醒扫描，无需等到兜底间隔，同时重置空闲计时器。
		dispatcher.DispatchSubmissionJob(ctx, "failed")
		synctest.Wait()
		if scans, attempted := jobs.snapshot(); attempted != "failed" || scans != 2 {
			t.Fatalf("failed job: attempted = %q, scans = %d", attempted, scans)
		}
		time.Sleep(idleScanInterval - time.Second)
		synctest.Wait()
		if scans, _ := jobs.snapshot(); scans != 2 {
			t.Fatalf("scans before reset idle interval = %d, want 2", scans)
		}

		// 模拟另一 core 实例提交后退出，库里新增 2 条未发布任务且本进程无 retry 信号。
		jobs.addPending(2)
		time.Sleep(time.Second)
		synctest.Wait()
		if scans, pending := jobs.scanAndPending(); pending != 0 || scans != 5 {
			t.Fatalf("after idle fallback: pending = %d, scans = %d, want 0, 5", pending, scans)
		}

		// 排空后再过一个完整空闲间隔，应只执行 1 次低频空扫。
		time.Sleep(idleScanInterval)
		synctest.Wait()
		if scans, _ := jobs.snapshot(); scans != 6 {
			t.Fatalf("scans after idle interval = %d, want 6", scans)
		}
	})
}

func TestDispatchReturnsAfterConfirmWhileRecordingContinues(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		confirm := make(chan struct{})
		record := make(chan struct{})
		recorded := make(chan error, 1)
		jobs := &submissionJobsProbe{record: func(ctx context.Context) error {
			select {
			case <-record:
			case <-ctx.Done():
			}
			recorded <- ctx.Err()
			return ctx.Err()
		}}
		dispatcher := NewDispatcher(jobs, &Publisher{})
		publish := func(ctx context.Context, _ string) error {
			select {
			case <-confirm:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		dispatcher.available = make(chan func(context.Context, string) error, 1)
		dispatcher.available <- publish
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		returned := make(chan struct{})
		go func() {
			dispatcher.DispatchSubmissionJob(ctx, "job")
			cancel()
			close(returned)
		}()
		synctest.Wait()
		select {
		case <-returned:
			t.Fatal("returned before broker confirmation")
		default:
		}
		close(confirm)
		synctest.Wait()
		select {
		case <-returned:
		default:
			t.Fatal("still waiting for database update after broker confirmation")
		}
		close(record)
		dispatcher.Wait()
		if err := <-recorded; err != nil {
			t.Fatalf("recording did not outlive the request: %v", err)
		}
	})
}

type submissionJobsProbe struct {
	mu        sync.Mutex
	scans     int
	pending   int
	attempted string
	record    func(context.Context) error
}

func (p *submissionJobsProbe) snapshot() (int, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.scans, p.attempted
}

func (p *submissionJobsProbe) addPending(n int) {
	p.mu.Lock()
	p.pending += n
	p.mu.Unlock()
}

func (p *submissionJobsProbe) scanAndPending() (int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.scans, p.pending
}

func (p *submissionJobsProbe) PublishSubmissionJob(ctx context.Context, id string, publish func(context.Context, string) error) error {
	p.mu.Lock()
	p.attempted = id
	p.mu.Unlock()
	if id == "failed" {
		return errors.New("broker unavailable")
	}
	if p.record != nil {
		if err := publish(ctx, id); err != nil {
			return err
		}
		return p.record(ctx)
	}
	return nil
}

func (p *submissionJobsProbe) PublishNextSubmissionJob(context.Context, func(context.Context, string) error) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.scans++
	if p.pending > 0 {
		p.pending--
		return true, nil
	}
	return false, nil
}

func TestDispatchIndependentConfirms(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := &submissionJobsProbe{record: func(context.Context) error { return nil }}
		d := NewDispatcher(jobs, &Publisher{})
		release := make(chan struct{})
		publish := func(ctx context.Context, id string) error {
			if id == "slow" {
				<-release
			}
			return nil
		}
		for range cap(d.available) {
			<-d.available
			d.available <- publish
		}
		go d.DispatchSubmissionJob(t.Context(), "slow")
		synctest.Wait()
		done := make(chan struct{})
		go func() {
			d.DispatchSubmissionJob(t.Context(), "fast")
			close(done)
		}()
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Error("fast job blocked by unrelated broker confirm")
		}
		close(release)
		d.Wait()
	})
}
