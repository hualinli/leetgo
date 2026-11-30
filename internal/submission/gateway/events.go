package gateway

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	khttp "github.com/go-kratos/kratos/v3/transport/http"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/submission/events"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/encoding/protojson"
)

type SubmissionEvents struct {
	submissions *Submissions
	subscribe   func(context.Context, string) (<-chan *redis.Message, func(), error)
}

func NewSubmissionEvents(submissions *Submissions, notifications *events.Redis) *SubmissionEvents {
	return &SubmissionEvents{submissions: submissions, subscribe: notifications.SubscribeTerminal}
}

func (s *SubmissionEvents) Stream(ctx khttp.Context) error {
	id := ctx.Vars().Get("id")
	request := &v1.GetSubmissionRequest{Id: id}
	load := func() (*v1.Submission, error) {
		return s.submissions.GetSubmission(ctx, request)
	}
	submission, err := load()
	if err != nil {
		return err
	}

	var notices <-chan *redis.Message
	if !terminalSubmission(submission) {
		stream, closeSubscription, subscribeErr := s.subscribe(ctx, id)
		if subscribeErr != nil {
			// 结束本次流，客户端会立即读取提交详情。
			slog.Warn("subscribe terminal submission notification", "submission_id", id, "err", subscribeErr)
			return ctx.Blob(http.StatusOK, "text/event-stream", nil)
		}
		defer closeSubscription()
		notices = stream
		submission, err = load()
		if err != nil {
			return err
		}
	}

	w := ctx.Response()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(w)
	write := func(frame string) error {
		_ = controller.SetWriteDeadline(time.Now().Add(3 * time.Second))
		defer controller.SetWriteDeadline(time.Time{})
		if _, err := io.WriteString(w, frame); err != nil {
			return err
		}
		return controller.Flush()
	}
	sendTerminal := func(result *v1.Submission) {
		data, err := protojson.Marshal(result)
		if err == nil {
			_ = write(fmt.Sprintf("event: terminal\ndata: %s\n\n", data))
		}
	}
	if terminalSubmission(submission) {
		sendTerminal(submission)
		return nil
	}

	// 在 HTTP 截止前留出一次查库时间，覆盖 Redis 通知丢失。
	wait := 20 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		wait = min(wait, time.Until(deadline)-3*time.Second)
	}
	if wait <= 0 || write(": connected\n\n") != nil {
		return nil
	}
	timeout := time.NewTimer(wait)
	defer timeout.Stop()
	heartbeat := time.NewTicker(10 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-heartbeat.C:
			if err := write(": heartbeat\n\n"); err != nil {
				return nil
			}
		case <-timeout.C:
			if result, err := load(); err == nil && terminalSubmission(result) {
				sendTerminal(result)
			}
			return nil
		case _, open := <-notices:
			if result, err := load(); err == nil && terminalSubmission(result) {
				sendTerminal(result)
				return nil
			}
			if !open {
				return nil
			}
		}
	}
}

func terminalSubmission(s *v1.Submission) bool {
	return s.GetState() == "judged" || s.GetState() == "failed"
}
