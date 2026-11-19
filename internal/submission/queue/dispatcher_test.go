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

type submissionJobsProbe struct {
	scans     int
	attempted string
}

func (p *submissionJobsProbe) PublishSubmissionJob(_ context.Context, id string, _ func(context.Context, string) error) error {
	p.attempted = id
	if id == "failed" {
		return errors.New("broker unavailable")
	}
	return nil
}

func (p *submissionJobsProbe) PublishNextSubmissionJob(context.Context, func(context.Context, string) error) (bool, error) {
	p.scans++
	return false, nil
}
