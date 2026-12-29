package authoring

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	agentqueue "github.com/hualinli/leetgo/internal/agent/queue"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Worker 消费 RabbitMQ agent.authoring 与死信队列，驱动 Eino Graph 并将终态幂等写回 core。
type Worker struct {
	authoring agentv1.InternalAuthoringServiceClient
	pipeline  *Pipeline
}

func NewWorker(authoringClient agentv1.InternalAuthoringServiceClient, pipeline *Pipeline) *Worker {
	return &Worker{
		authoring: authoringClient,
		pipeline:  pipeline,
	}
}

func (w *Worker) ProcessMessage(ctx context.Context, body []byte) agentqueue.Outcome {
	var msg agentqueue.JobMessage
	if err := json.Unmarshal(body, &msg); err != nil || strings.TrimSpace(msg.JobID) == "" {
		slog.Warn("reject malformed authoring message", "body", string(body))
		return agentqueue.OutcomeReject
	}

	claimed, err := w.authoring.ClaimAuthoringJob(ctx, &agentv1.ClaimAuthoringJobRequest{Id: msg.JobID})
	if err != nil {
		if st, ok := status.FromError(err); ok && (st.Code() == codes.NotFound || st.Code() == codes.InvalidArgument) {
			return agentqueue.OutcomeReject
		}
		slog.Warn("claim authoring job failed, retrying", "job_id", msg.JobID, "err", err)
		return agentqueue.OutcomeRetry
	}
	if !claimed.GetClaimed() {
		// 已经落终态的重复投递，幂等 ACK。
		return agentqueue.OutcomeAck
	}

	if w.pipeline == nil || w.pipeline.authorLLM == nil {
		return w.completeFailure(ctx, msg.JobID, "LLM 未配置，无法执行自动出题任务", nil)
	}

	state, err := w.pipeline.Run(ctx, claimed.GetJob())
	if err != nil {
		if ctx.Err() != nil {
			// 服务停机取消，重回队列由其他实例或重启后接手。
			return agentqueue.OutcomeRetry
		}
		slog.Warn("authoring pipeline failed with runtime error", "job_id", msg.JobID, "err", err)
		return w.completeFailure(ctx, msg.JobID, err.Error(), state)
	}

	completeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, err = w.authoring.CompleteAuthoringJob(completeCtx, &agentv1.CompleteAuthoringJobRequest{
		Id:           msg.JobID,
		Status:       state.FinalStatus,
		CurrentStage: "done",
		RepairRounds: state.RepairRound,
		Draft:        state.buildDraft(),
		Report:       state.buildReport(),
		ErrorMessage: state.FinalError,
	})
	if err != nil {
		slog.Warn("complete authoring job failed, retrying", "job_id", msg.JobID, "err", err)
		return agentqueue.OutcomeRetry
	}
	return agentqueue.OutcomeAck
}

func (w *Worker) ProcessDeadLetter(ctx context.Context, body []byte) agentqueue.Outcome {
	var msg agentqueue.JobMessage
	if err := json.Unmarshal(body, &msg); err != nil || strings.TrimSpace(msg.JobID) == "" {
		return agentqueue.OutcomeReject
	}
	return w.completeFailure(ctx, msg.JobID, "任务多次投递失败进入死信队列，请检查模型或沙箱日志后重试", nil)
}

func (w *Worker) completeFailure(ctx context.Context, jobID, errMsg string, st *PipelineState) agentqueue.Outcome {
	completeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	req := &agentv1.CompleteAuthoringJobRequest{
		Id:           jobID,
		Status:       "failed",
		CurrentStage: "done",
		ErrorMessage: errMsg,
	}
	if st != nil {
		req.RepairRounds = st.RepairRound
		req.Draft = st.buildDraft()
		req.Report = st.buildReport()
	}
	if _, err := w.authoring.CompleteAuthoringJob(completeCtx, req); err != nil {
		if stErr, ok := status.FromError(err); ok && (stErr.Code() == codes.NotFound || stErr.Code() == codes.InvalidArgument) {
			return agentqueue.OutcomeReject
		}
		return agentqueue.OutcomeRetry
	}
	return agentqueue.OutcomeAck
}
