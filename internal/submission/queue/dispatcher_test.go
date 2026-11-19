package queue

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestDispatcherScansOnStartupAndFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := &submissionJobsProbe{}
		dispatcher := NewDispatcher(jobs, &Publisher{})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go dispatcher.Run(ctx)
		synctest.Wait()
		time.Sleep(time.Minute)
		synctest.Wait()
		if jobs.scans != 1 {
			t.Fatalf("idle scans = %d, want one startup scan", jobs.scans)
		}

		dispatcher.DispatchSubmissionJob(ctx, "confirmed")
		synctest.Wait()
		if jobs.attempted != "confirmed" || jobs.scans != 1 {
			t.Fatalf("confirmed job: attempted = %q, scans = %d", jobs.attempted, jobs.scans)
		}

		dispatcher.DispatchSubmissionJob(ctx, "failed")
		synctest.Wait()
		time.Sleep(time.Minute)
		synctest.Wait()
		if jobs.attempted != "failed" || jobs.scans != 2 {
			t.Fatalf("failed job: attempted = %q, scans = %d", jobs.attempted, jobs.scans)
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
		dispatcher.publish = func(ctx context.Context, _ string) error {
			select {
			case <-confirm:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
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
	scans     int
	attempted string
	record    func(context.Context) error
}

func (p *submissionJobsProbe) PublishSubmissionJob(ctx context.Context, id string, publish func(context.Context, string) error) error {
	p.attempted = id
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
	p.scans++
	return false, nil
}
