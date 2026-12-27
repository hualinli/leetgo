package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	maxDiagnoseStreamDuration = 65 * time.Second
	diagnoseHeartbeatInterval = 5 * time.Second
)

var submissionIDPattern = regexp.MustCompile(`^[A-Z2-7]{26}$`)

type rawRequestContextKey struct{}

// PreserveRequestContext 在 Kratos 默认请求超时（如 25s）包装之前保存原始 HTTP 连接上下文，
// 供长耗时 SSE 诊断流使用：既保留客户端断线即刻取消，又不被普通接口的短超时截断。
func PreserveRequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawCtx := r.Context()
		next.ServeHTTP(w, r.WithContext(context.WithValue(rawCtx, rawRequestContextKey{}, rawCtx)))
	})
}

func rawRequestContext(ctx context.Context) context.Context {
	if raw, ok := ctx.Value(rawRequestContextKey{}).(context.Context); ok && raw != nil {
		return raw
	}
	return ctx
}

// Diagnoser 代理公开 HTTP SSE 诊断请求到内部 agent 服务，并在 agent 不可用时与主链路隔离。
type Diagnoser struct {
	client agentv1.AgentServiceClient
	auth   *authservice.AuthService
}

func NewDiagnoser(client agentv1.AgentServiceClient, auth *authservice.AuthService) *Diagnoser {
	return &Diagnoser{client: client, auth: auth}
}

func (d *Diagnoser) Stream(ctx khttp.Context) error {
	userID, err := d.auth.Subject(ctx)
	if err != nil {
		return err
	}
	submissionID := ctx.Vars().Get("id")
	if !submissionIDPattern.MatchString(submissionID) {
		return kerrors.BadRequest(submissionv1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_ID.String(), "invalid submission ID")
	}
	if d.client == nil {
		return kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "WA diagnosis service unavailable")
	}

	// 使用未受 Kratos 25s 默认超时截断的原始 HTTP 连接上下文，保留浏览器断开即取消语义。
	clientCtx := rawRequestContext(ctx.Request().Context())
	streamCtx, cancel := context.WithTimeout(clientCtx, maxDiagnoseStreamDuration)
	defer cancel()

	stream, err := d.client.DiagnoseWa(streamCtx, &agentv1.DiagnoseWaRequest{
		UserId:       userID,
		SubmissionId: submissionID,
	})
	if err != nil {
		return mapAgentError(err)
	}

	// 先读第一帧再切换 200 text/event-stream，使前置校验错误（400/404/429/503）能以标准 JSON 状态码返回。
	first, err := stream.Recv()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "WA diagnosis stream ended unexpectedly")
		}
		return mapAgentError(err)
	}

	w := ctx.Response()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(w)

	writeRaw := func(frame string) error {
		_ = controller.SetWriteDeadline(time.Now().Add(5 * time.Second))
		defer controller.SetWriteDeadline(time.Time{})
		if _, err := io.WriteString(w, frame); err != nil {
			return err
		}
		return controller.Flush()
	}

	writeFrame := func(eventName string, payload []byte) error {
		return writeRaw(fmt.Sprintf("event: %s\ndata: %s\n\n", eventName, payload))
	}

	writeErrorEvent := func(ke *kerrors.Error) {
		body, _ := json.Marshal(map[string]any{
			"code":    ke.Code,
			"reason":  ke.Reason,
			"message": ke.Message,
		})
		_ = writeFrame("error", body)
	}

	writeEvent := func(ev *agentv1.DiagnoseWaResponse) error {
		switch e := ev.Event.(type) {
		case *agentv1.DiagnoseWaResponse_Progress:
			data, err := protojson.Marshal(e.Progress)
			if err != nil {
				return err
			}
			return writeFrame("progress", data)
		case *agentv1.DiagnoseWaResponse_CaseTrial:
			data, err := protojson.Marshal(e.CaseTrial)
			if err != nil {
				return err
			}
			return writeFrame("case", data)
		case *agentv1.DiagnoseWaResponse_VerifyTrial:
			data, err := protojson.Marshal(e.VerifyTrial)
			if err != nil {
				return err
			}
			return writeFrame("verify", data)
		case *agentv1.DiagnoseWaResponse_Result:
			data, err := protojson.Marshal(e.Result)
			if err != nil {
				return err
			}
			return writeFrame("result", data)
		default:
			return nil
		}
	}

	if err := writeEvent(first); err != nil {
		return nil
	}

	type recvItem struct {
		ev  *agentv1.DiagnoseWaResponse
		err error
	}
	ch := make(chan recvItem, 1)
	go func() {
		defer close(ch)
		for {
			ev, recvErr := stream.Recv()
			select {
			case ch <- recvItem{ev: ev, err: recvErr}:
			case <-streamCtx.Done():
				return
			}
			if recvErr != nil {
				return
			}
		}
	}()

	heartbeat := time.NewTicker(diagnoseHeartbeatInterval)
	defer heartbeat.Stop()

	for {
		select {
		case <-clientCtx.Done():
			return nil
		case <-heartbeat.C:
			if err := writeRaw(": heartbeat\n\n"); err != nil {
				return nil
			}
		case item, ok := <-ch:
			if !ok || errors.Is(item.err, io.EOF) {
				return nil
			}
			if item.err != nil {
				if clientCtx.Err() != nil {
					return nil
				}
				writeErrorEvent(mapAgentError(item.err))
				return nil
			}
			if err := writeEvent(item.ev); err != nil {
				return nil
			}
		}
	}
}

func mapAgentError(err error) *kerrors.Error {
	if ke := kerrors.FromError(err); ke != nil && ke.Reason != "" {
		return ke
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "WA diagnosis timed out")
	}
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.Unavailable, codes.DeadlineExceeded:
			return kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "WA diagnosis service unavailable")
		case codes.InvalidArgument:
			return kerrors.BadRequest(agentv1.ErrorReason_ERROR_REASON_AGENT_INVALID_ARGUMENT.String(), st.Message())
		case codes.NotFound:
			return kerrors.NotFound(submissionv1.ErrorReason_ERROR_REASON_SUBMISSION_NOT_FOUND.String(), st.Message())
		case codes.ResourceExhausted:
			return kerrors.New(429, agentv1.ErrorReason_ERROR_REASON_AGENT_QUOTA_EXCEEDED.String(), st.Message())
		}
	}
	return kerrors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "WA diagnosis service unavailable")
}
