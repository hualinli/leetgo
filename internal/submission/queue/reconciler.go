package queue

import (
	"context"
	"log/slog"
	"time"

	"github.com/hualinli/leetgo/internal/biz"
)

const (
	defaultReconcileInterval  = 30 * time.Second
	defaultStaleQueuedAfter   = 2 * time.Minute
	defaultReconcileSampleMax = 20
)

// QueueInspector 被动检查 RabbitMQ 队列深度与消费者数量，便于测试注入。
type QueueInspector interface {
	InspectQueues(context.Context) (QueueSnapshot, error)
}

// ReconcileReport 记录单次长期 queued 巡检的汇总与诊断结果。
type ReconcileReport struct {
	Summary         biz.StaleQueuedSummary
	BrokerReachable bool
	Queue           QueueSnapshot
	Diagnosis       string
	WokeOutbox      bool
	Samples         []biz.StaleQueuedSubmission
}

// Reconciler 周期性对账 PostgreSQL 中长期处于 queued 的提交与 RabbitMQ 状态。
// 未发布任务仅唤醒 Outbox 补投；已发布但长期无终态的任务仅分级告警，不凭等待时间自动重投。
type Reconciler struct {
	repo       biz.SubmissionReconcileRepo
	inspector  QueueInspector
	wakeOutbox func()
	interval   time.Duration
	staleAfter time.Duration
	sampleMax  int32
	now        func() time.Time
}

func NewReconciler(repo biz.SubmissionReconcileRepo, inspector QueueInspector, wakeOutbox func()) *Reconciler {
	return &Reconciler{
		repo:       repo,
		inspector:  inspector,
		wakeOutbox: wakeOutbox,
		interval:   defaultReconcileInterval,
		staleAfter: defaultStaleQueuedAfter,
		sampleMax:  defaultReconcileSampleMax,
		now:        time.Now,
	}
}

// Run 按固定周期执行巡检，直到 ctx 取消。
func (r *Reconciler) Run(ctx context.Context) {
	timer := time.NewTimer(r.interval)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			r.CheckOnce(ctx)
			timer.Reset(r.interval)
		}
	}
}

// CheckOnce 执行一次只读对账与告警输出。
func (r *Reconciler) CheckOnce(ctx context.Context) ReconcileReport {
	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	now := r.now().UTC()
	cutoff := now.Add(-r.staleAfter)
	summary, err := r.repo.SummarizeStaleQueued(checkCtx, cutoff)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("reconcile summarize stale queued submissions failed", "err", err)
		}
		return ReconcileReport{Diagnosis: "db_error"}
	}
	if summary.UnpublishedCount == 0 && summary.PublishedCount == 0 {
		return ReconcileReport{Summary: summary, Diagnosis: "ok"}
	}

	report := ReconcileReport{Summary: summary}
	if r.inspector != nil {
		snap, inspectErr := r.inspector.InspectQueues(checkCtx)
		if inspectErr != nil {
			slog.Warn("reconcile inspect rabbitmq queues failed", "err", inspectErr)
		} else {
			report.BrokerReachable = true
			report.Queue = snap
		}
	}

	if summary.UnpublishedCount > 0 {
		if r.wakeOutbox != nil {
			r.wakeOutbox()
			report.WokeOutbox = true
		}
		slog.Warn("stale unpublished judge jobs detected",
			"unpublished_count", summary.UnpublishedCount,
			"oldest_unpublished_age_ms", ageMS(now, summary.OldestUnpublishedAt),
			"broker_reachable", report.BrokerReachable,
			"submit_messages", report.Queue.SubmitMessages,
			"submit_consumers", report.Queue.SubmitConsumers,
			"dead_messages", report.Queue.DeadMessages,
			"woke_outbox", report.WokeOutbox,
		)
	}

	if summary.PublishedCount > 0 {
		diagnosis := classifyStalePublished(report.BrokerReachable, report.Queue)
		report.Diagnosis = diagnosis
		samples, listErr := r.repo.ListStalePublishedQueued(checkCtx, cutoff, r.sampleMax)
		if listErr != nil {
			slog.Warn("reconcile list stale published queued submissions failed", "err", listErr)
		} else {
			report.Samples = samples
		}
		attrs := []any{
			"diagnosis", diagnosis,
			"published_count", summary.PublishedCount,
			"oldest_published_age_ms", ageMS(now, summary.OldestPublishedAt),
			"broker_reachable", report.BrokerReachable,
			"submit_messages", report.Queue.SubmitMessages,
			"submit_consumers", report.Queue.SubmitConsumers,
			"dead_messages", report.Queue.DeadMessages,
			"sample_submission_ids", sampleIDs(report.Samples),
		}
		if diagnosis == "suspected_lost_or_stuck" {
			slog.Error("stale published queued submissions suspected lost or stuck", attrs...)
		} else {
			slog.Warn("stale published queued submissions detected", attrs...)
		}
	}
	return report
}

func classifyStalePublished(brokerReachable bool, q QueueSnapshot) string {
	switch {
	case !brokerReachable:
		return "broker_unreachable"
	case q.SubmitConsumers == 0:
		return "no_consumers"
	case q.SubmitMessages > 0:
		return "queue_backlog"
	default:
		return "suspected_lost_or_stuck"
	}
}

func ageMS(now time.Time, oldest *time.Time) int64 {
	if oldest == nil {
		return 0
	}
	return max(now.Sub(*oldest).Milliseconds(), 0)
}

func sampleIDs(items []biz.StaleQueuedSubmission) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.SubmissionID)
	}
	return ids
}
