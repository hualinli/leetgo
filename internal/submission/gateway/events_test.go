package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/submission/events"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type ownedSubmissionReader struct {
	v1.InternalSubmissionServiceClient
	load func(*v1.GetOwnedSubmissionRequest) (*v1.Submission, error)
}

func (r ownedSubmissionReader) GetOwnedSubmission(_ context.Context, req *v1.GetOwnedSubmissionRequest, _ ...grpc.CallOption) (*v1.Submission, error) {
	return r.load(req)
}

type deadlineRecorder struct {
	*httptest.ResponseRecorder
	deadline time.Time
}

func (r *deadlineRecorder) SetWriteDeadline(deadline time.Time) error {
	r.deadline = deadline
	return nil
}

func TestSubmissionEventStream(t *testing.T) {
	for _, tc := range []struct {
		name         string
		stateAt      int
		noToken      bool
		notOwner     bool
		notice       bool
		redisError   bool
		closed       bool
		shortBudget  bool
		wantTerminal bool
		wantCode     int
		wantReads    int
	}{
		{name: "requires a token", noToken: true, wantCode: 401},
		{name: "checks ownership before subscribing", notOwner: true, wantCode: 404, wantReads: 1},
		{name: "already terminal", stateAt: 1, wantTerminal: true, wantCode: 200, wantReads: 1},
		{name: "terminal during subscription", stateAt: 2, wantTerminal: true, wantCode: 200, wantReads: 2},
		{name: "notice reloads from core", stateAt: 3, notice: true, wantTerminal: true, wantCode: 200, wantReads: 3},
		{name: "missing notice reads final snapshot", stateAt: 3, wantTerminal: true, wantCode: 200, wantReads: 3},
		{name: "redis failure ends stream immediately", stateAt: 3, redisError: true, wantCode: 200, wantReads: 1},
		{name: "closed subscription immediately reads terminal", stateAt: 3, closed: true, wantTerminal: true, wantCode: 200, wantReads: 3},
		{name: "closed subscription ends stream if pending", stateAt: 4, closed: true, wantCode: 200, wantReads: 3},
		{name: "insufficient budget skips redundant read", stateAt: 3, shortBudget: true, wantCode: 200, wantReads: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jwt, err := authdata.NewJWT(strings.Repeat("s", 32))
			if err != nil {
				t.Fatal(err)
			}
			owner := uuid.NewString()
			id := uuid.NewString()
			token, _, err := jwt.Sign(owner, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			auth := authservice.NewAuthService(authbiz.New(nil, nil, nil, jwt), authservice.ProxyPolicy{})
			response := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
			reads, subscriptions, closes := 0, 0, 0
			client := ownedSubmissionReader{load: func(req *v1.GetOwnedSubmissionRequest) (*v1.Submission, error) {
				reads++
				if response.Flushed && !response.deadline.IsZero() && tc.notice {
					t.Error("write deadline still set after Flush")
				}
				if req.GetId() != id || req.GetUserId() != owner {
					t.Fatalf("unexpected ownership query: %v", req)
				}
				if tc.notOwner {
					return nil, kerrors.NotFound("ERROR_REASON_SUBMISSION_NOT_FOUND", "submission not found")
				}
				if reads >= tc.stateAt {
					zero := int32(0)
					return &v1.Submission{Id: id, State: "judged", Verdict: "AC", TimeMs: &zero}, nil
				}
				return &v1.Submission{Id: id, State: "queued"}, nil
			}}
			var notifications *events.Redis
			if addr := os.Getenv("LEETGO_TEST_REDIS"); addr != "" && tc.notice {
				redisClient := authdata.NewRedis(addr)
				t.Cleanup(func() { _ = redisClient.Close() })
				notifications = events.NewRedis(redisClient)
			}

			gateway := &SubmissionEvents{
				submissions: NewSubmissions(client, auth, nil),
				subscribe: func(ctx context.Context, subscribedID string) (<-chan *redis.Message, func(), error) {
					subscriptions++
					if reads != 1 || subscribedID != id {
						t.Fatalf("subscribed with %d reads and ID %q", reads, subscribedID)
					}
					if tc.redisError {
						return nil, nil, context.DeadlineExceeded
					}
					if notifications != nil {
						notices, closeSubscription, err := notifications.SubscribeTerminal(ctx, id)
						if err != nil {
							t.Fatal(err)
						}
						if err := notifications.PublishTerminal(ctx, id); err != nil {
							closeSubscription()
							t.Fatal(err)
						}
						return notices, func() { closeSubscription(); closes++ }, nil
					}
					notices := make(chan *redis.Message, 1)
					if tc.closed {
						close(notices)
					} else if tc.notice {
						notices <- &redis.Message{Payload: id}
					}
					return notices, func() { closes++ }, nil
				},
			}
			timeout := 4 * time.Second
			if tc.shortBudget {
				timeout = 3 * time.Second
			}
			srv := khttp.NewServer(khttp.Timeout(timeout))
			srv.Route("").GET("/v1/submissions/{id}/events", gateway.Stream)
			req := httptest.NewRequest(http.MethodGet, "/v1/submissions/"+id+"/events", nil)
			if !tc.noToken {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			started := time.Now()
			srv.ServeHTTP(response, req)
			if (tc.redisError || tc.closed) && time.Since(started) >= 700*time.Millisecond {
				t.Errorf("unusable subscription kept stream open for %v", time.Since(started))
			}
			if response.Code != tc.wantCode || reads != tc.wantReads {
				t.Fatalf("response status=%d reads=%d body=%q", response.Code, reads, response.Body)
			}
			if tc.wantTerminal {
				if response.Header().Get("Content-Type") != "text/event-stream" || !response.Flushed ||
					!strings.Contains(response.Body.String(), "event: terminal\ndata: ") ||
					!strings.Contains(response.Body.String(), "\"timeMs\":0") {
					t.Fatalf("invalid event stream: %v %q", response.Header(), response.Body)
				}
			}
			if (subscriptions == 1) != (tc.redisError || tc.wantReads >= 2) {
				t.Fatalf("unexpected subscription count: %d", subscriptions)
			}
			if subscriptions == 1 && !tc.redisError && closes != 1 {
				t.Fatalf("subscription closed %d times", closes)
			}
		})
	}
}
