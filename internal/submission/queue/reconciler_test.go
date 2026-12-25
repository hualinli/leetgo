package queue

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hualinli/leetgo/internal/biz"
)

type fakeReconcileRepo struct {
	summary biz.StaleQueuedSummary
	samples []biz.StaleQueuedSubmission
	err     error
}

func (r fakeReconcileRepo) SummarizeStaleQueued(context.Context, time.Time) (biz.StaleQueuedSummary, error) {
	return r.summary, r.err
}

func (r fakeReconcileRepo) ListStalePublishedQueued(context.Context, time.Time, int32) ([]biz.StaleQueuedSubmission, error) {
	return r.samples, nil
}

type fakeInspector struct {
	snap QueueSnapshot
	err  error
}

func (i fakeInspector) InspectQueues(context.Context) (QueueSnapshot, error) {
	return i.snap, i.err
}

func TestReconcilerClassifications(t *testing.T) {
	now := time.Now().UTC()
	oldest := now.Add(-5 * time.Minute)
	sample := []biz.StaleQueuedSubmission{{SubmissionID: "SUB1", JobID: "JOB1", CreatedAt: oldest, PublishedAt: oldest}}

	// 1. 无超时记录直接返回 ok，不触发唤醒或告警。
	woke := 0
	r := NewReconciler(fakeReconcileRepo{}, fakeInspector{}, func() { woke++ })
	if rep := r.CheckOnce(t.Context()); rep.Diagnosis != "ok" || rep.WokeOutbox || woke != 0 {
		t.Fatalf("healthy check = %+v, woke = %d", rep, woke)
	}

	// 2. 仅未发布超时：唤醒 Outbox 补投。
	woke = 0
	r = NewReconciler(
		fakeReconcileRepo{summary: biz.StaleQueuedSummary{UnpublishedCount: 2, OldestUnpublishedAt: &oldest}},
		fakeInspector{snap: QueueSnapshot{SubmitMessages: 0, SubmitConsumers: 1}},
		func() { woke++ },
	)
	if rep := r.CheckOnce(t.Context()); !rep.WokeOutbox || woke != 1 || rep.Summary.UnpublishedCount != 2 {
		t.Fatalf("unpublished check = %+v, woke = %d", rep, woke)
	}

	// 3. 已发布超时：覆盖 4 种诊断分类，且绝不唤醒/自动重投 Outbox。
	cases := []struct {
		name      string
		inspector fakeInspector
		wantDiag  string
		wantReach bool
	}{
		{"broker unreachable", fakeInspector{err: errors.New("dial failed")}, "broker_unreachable", false},
		{"no consumers", fakeInspector{snap: QueueSnapshot{SubmitMessages: 3, SubmitConsumers: 0}}, "no_consumers", true},
		{"queue backlog", fakeInspector{snap: QueueSnapshot{SubmitMessages: 12, SubmitConsumers: 2}}, "queue_backlog", true},
		{"suspected lost or stuck", fakeInspector{snap: QueueSnapshot{SubmitMessages: 0, SubmitConsumers: 2}}, "suspected_lost_or_stuck", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			woke = 0
			r := NewReconciler(
				fakeReconcileRepo{
					summary: biz.StaleQueuedSummary{PublishedCount: 1, OldestPublishedAt: &oldest},
					samples: sample,
				},
				tc.inspector,
				func() { woke++ },
			)
			rep := r.CheckOnce(t.Context())
			if rep.Diagnosis != tc.wantDiag || rep.BrokerReachable != tc.wantReach || rep.WokeOutbox || woke != 0 || len(rep.Samples) != 1 {
				t.Fatalf("got %+v (woke=%d), want diag=%q reach=%t", rep, woke, tc.wantDiag, tc.wantReach)
			}
		})
	}
}
