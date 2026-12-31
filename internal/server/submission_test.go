package server

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	problemgateway "github.com/hualinli/leetgo/internal/problem/gateway"
	"github.com/hualinli/leetgo/internal/service"
	"github.com/hualinli/leetgo/internal/submission/events"
	submissiongateway "github.com/hualinli/leetgo/internal/submission/gateway"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	health "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestSubmissionAPI(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("a", 32))
	if err != nil {
		t.Fatal(err)
	}
	auth := authservice.NewAuthService(authbiz.New(nil, nil, nil, jwt), authservice.ProxyPolicy{})
	owner, other := uuid.New(), uuid.New()
	record := biz.Submission{
		ID: strings.Repeat("A", 26), Slug: "sum", ProblemVersionID: strings.Repeat("B", 26),
		Language: "python", Source: "print(3)\n", State: "queued", CreatedAt: time.Now().UTC(),
	}
	const jobID = "job-for-sum"
	firstACAt := record.CreatedAt.Add(-time.Minute)
	cursorTime := record.CreatedAt.Truncate(time.Microsecond)
	validCursor := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%d:%s", cursorTime.UnixMicro(), record.ID)))
	timeMS := int32(12)
	memKB := int32(2048)
	passedCases := int32(3)
	totalCases := int32(3)
	summaryTime := cursorTime.Add(-time.Second)
	dispatched := make(submissionDispatchProbe, 1)
	core := NewCoreServer(&conf.Server{}, &service.UserService{}, &service.ProblemService{},
		service.NewSubmissionService(biz.NewSubmissionUsecase(submissionStoreProbe{
			owner: owner, record: record, jobID: jobID,
			statuses: []biz.UserProblemStatus{{
				Slug: "sum", No: 1, Title: "求和", Difficulty: 1, Status: "solved", FirstACAt: &firstACAt,
			}},
			expectedCursor: &biz.SubmissionCursor{CreatedAt: cursorTime, ID: record.ID},
			summaries: []biz.SubmissionSummary{{
				ID: record.ID, Slug: "sum", ProblemVersionID: record.ProblemVersionID,
				Language: "python", State: "judged", Verdict: "AC", CreatedAt: summaryTime,
				TimeMS: &timeMS, MemoryKB: &memKB, PassedCases: &passedCases, TotalCases: &totalCases, JudgedAt: &cursorTime,
			}},
		}, dispatched, nil)), nil, nil)
	listener := bufconn.Listen(1 << 20)
	go func() { _ = core.Serve(listener) }()
	t.Cleanup(core.Server.Stop)
	conn, err := grpc.NewClient("passthrough:///submission-core-test", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	guard := &stubSubmissionGuard{}
	gateway := submissiongateway.NewSubmissions(v1.NewInternalSubmissionServiceClient(conn), auth, guard)
	submissionEvents := submissiongateway.NewSubmissionEvents(gateway, &events.Redis{})
	api := NewAPIHTTPServer(&conf.Server{}, auth, &problemgateway.Problems{}, &problemgateway.Runs{}, gateway, submissionEvents, nil, nil, nil, nil, nil)
	publicGRPC := NewAPIGRPCServer(&conf.Server{}, auth, &problemgateway.Problems{}, &problemgateway.Runs{}, gateway, nil, nil, nil, nil)
	t.Run("health", func(t *testing.T) {
		rec := httptest.NewRecorder()
		api.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("healthz status = %d", rec.Code)
		}
		if _, ok := publicGRPC.GetServiceInfo()[health.Health_ServiceDesc.ServiceName]; !ok {
			t.Fatal("API gRPC health service missing")
		}
		resp, err := health.NewHealthClient(conn).Check(t.Context(), &health.HealthCheckRequest{})
		if err != nil || resp.GetStatus() != health.HealthCheckResponse_SERVING {
			t.Fatalf("core health = %v, err = %v", resp, err)
		}
	})
	services := publicGRPC.GetServiceInfo()
	if _, ok := services[v1.SubmissionService_ServiceDesc.ServiceName]; !ok {
		t.Fatal("public gRPC server is missing SubmissionService")
	}
	if _, ok := services[v1.InternalSubmissionService_ServiceDesc.ServiceName]; ok {
		t.Fatal("public gRPC server registered InternalSubmissionService")
	}

	const listPath = "/v1/submissions"
	path := listPath + "/" + record.ID
	const body = `{"slug":"sum","language":"python","source":"print(3)\n"}`
	for _, tc := range []struct {
		name, method, path, body string
		user                     uuid.UUID
		want                     int
	}{
		{"anonymous create", http.MethodPost, listPath, body, uuid.Nil, http.StatusUnauthorized},
		{"anonymous query", http.MethodGet, path, "", uuid.Nil, http.StatusUnauthorized},
		{"anonymous event stream", http.MethodGet, path + "/events", "", uuid.Nil, http.StatusUnauthorized},
		{"event stream as another user", http.MethodGet, path + "/events", "", other, http.StatusNotFound},
		{"create as owner", http.MethodPost, listPath, body, owner, http.StatusOK},
		{"query as owner", http.MethodGet, path, "", owner, http.StatusOK},
		{"query as another user", http.MethodGet, path, "", other, http.StatusNotFound},
		{"invalid source", http.MethodPost, listPath, `{"slug":"sum","language":"python","source":"\u0000"}`, owner, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-User-Id", owner.String())
			if tc.user != uuid.Nil {
				token, _, err := jwt.Sign(tc.user.String(), time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			if rec.Code != tc.want || rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status = %d, want %d; headers = %v; body = %s", rec.Code, tc.want, rec.Header(), rec.Body.String())
			}
			if tc.want != http.StatusOK {
				return
			}
			if tc.method == http.MethodPost {
				select {
				case id := <-dispatched:
					if id != jobID {
						t.Fatalf("dispatched job = %q, want %q", id, jobID)
					}
				default:
					t.Fatal("create response returned before dispatcher ran")
				}
			}
			var got v1.Submission
			if err := protojson.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.GetId() != record.ID || got.GetProblemVersionId() != record.ProblemVersionID || got.GetSource() != record.Source ||
				got.GetState() != record.State || !got.GetCreatedAt().AsTime().Equal(record.CreatedAt) {
				t.Fatalf("unexpected submission: %v", &got)
			}
		})
	}

	const statusesPath = "/v1/users/me/problem-statuses"
	for _, tc := range []struct {
		name, query string
		user        uuid.UUID
		want        int
	}{
		{"anonymous statuses", "", uuid.Nil, http.StatusUnauthorized},
		{"invalid status filter", "?status=invalid", owner, http.StatusBadRequest},
		{"owner statuses with query filters", "?status=solved&slugs=sum&slugs=two-sum", owner, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, statusesPath+tc.query, nil)
			req.Header.Set("X-User-Id", owner.String())
			if tc.user != uuid.Nil {
				token, _, err := jwt.Sign(tc.user.String(), time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			if rec.Code != tc.want || rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status = %d, want %d; headers = %v; body = %s", rec.Code, tc.want, rec.Header(), rec.Body.String())
			}
			if tc.want != http.StatusOK {
				return
			}
			var got v1.ListProblemStatusesResponse
			if err := protojson.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if len(got.GetStatuses()) != 1 || got.GetStatuses()[0].GetSlug() != "sum" ||
				got.GetStatuses()[0].GetNo() != 1 || got.GetStatuses()[0].GetTitle() != "求和" ||
				got.GetStatuses()[0].GetDifficulty() != problemv1.Difficulty_DIFFICULTY_EASY ||
				got.GetStatuses()[0].GetStatus() != "solved" || !got.GetStatuses()[0].GetFirstAcAt().AsTime().Equal(firstACAt) {
				t.Fatalf("unexpected statuses response: %v", &got)
			}
		})
	}

	for _, tc := range []struct {
		name, query string
		user        uuid.UUID
		want        int
	}{
		{"anonymous list submissions", "?slug=sum", uuid.Nil, http.StatusUnauthorized},
		{"invalid submission cursor", "?slug=sum&cursor=bad", owner, http.StatusBadRequest},
		{"owner list submissions with cursor", "?slug=sum&cursor=" + validCursor, owner, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, listPath+tc.query, nil)
			req.Header.Set("X-User-Id", owner.String())
			if tc.user != uuid.Nil {
				token, _, err := jwt.Sign(tc.user.String(), time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			if rec.Code != tc.want || rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status = %d, want %d; headers = %v; body = %s", rec.Code, tc.want, rec.Header(), rec.Body.String())
			}
			if tc.want != http.StatusOK {
				return
			}
			var got v1.ListSubmissionsResponse
			if err := protojson.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if len(got.GetSubmissions()) != 1 || got.GetSubmissions()[0].GetId() != record.ID ||
				got.GetSubmissions()[0].GetSlug() != "sum" || got.GetSubmissions()[0].GetVerdict() != "AC" ||
				got.GetSubmissions()[0].GetTimeMs() != 12 || !got.GetSubmissions()[0].GetCreatedAt().AsTime().Equal(summaryTime) ||
				got.GetNextCursor() != "" {
				t.Fatalf("unexpected list submissions response: %v", &got)
			}
		})
	}

	token, _, err := jwt.Sign(owner.String(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, reason, retryAfter string
		lease                    submissiongateway.SubmitLease
	}{
		{
			name:       "duplicate debounce 429",
			reason:     v1.ErrorReason_ERROR_REASON_SUBMISSION_DUPLICATE.String(),
			retryAfter: "2",
			lease:      submissiongateway.SubmitLease{Rejected: submissiongateway.RejectDuplicate, RetryAfter: 1500 * time.Millisecond},
		},
		{
			name:       "rate limited 429",
			reason:     v1.ErrorReason_ERROR_REASON_SUBMISSION_RATE_LIMITED.String(),
			retryAfter: "42",
			lease:      submissiongateway.SubmitLease{Rejected: submissiongateway.RejectRateLimited, RetryAfter: 42 * time.Second},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			guard.lease = tc.lease
			t.Cleanup(func() { guard.lease = submissiongateway.SubmitLease{} })

			req := httptest.NewRequest(http.MethodPost, listPath, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			if rec.Code != http.StatusTooManyRequests ||
				rec.Header().Get("Cache-Control") != "no-store" ||
				rec.Header().Get("Retry-After") != tc.retryAfter ||
				!strings.Contains(rec.Body.String(), tc.reason) {
				t.Fatalf("status=%d headers=%v body=%s, want 429 retry=%q reason=%q",
					rec.Code, rec.Header(), rec.Body.String(), tc.retryAfter, tc.reason)
			}
		})
	}
}

type stubSubmissionGuard struct {
	lease submissiongateway.SubmitLease
}

func (g *stubSubmissionGuard) Acquire(context.Context, string, string, string, string, string, string) (submissiongateway.SubmitLease, error) {
	return g.lease, nil
}

type submissionStoreProbe struct {
	biz.SubmissionRepo
	owner          uuid.UUID
	record         biz.Submission
	jobID          string
	statuses       []biz.UserProblemStatus
	expectedCursor *biz.SubmissionCursor
	summaries      []biz.SubmissionSummary
}

func (p submissionStoreProbe) ListOwnedSubmissions(_ context.Context, user uuid.UUID, slug string, before *biz.SubmissionCursor, _ int32) ([]biz.SubmissionSummary, error) {
	if user != p.owner {
		return nil, nil
	}
	if slug != "sum" || before == nil || before.ID != p.expectedCursor.ID || !before.CreatedAt.Equal(p.expectedCursor.CreatedAt) {
		return nil, biz.ErrSubmissionInvalidCursor
	}
	return p.summaries, nil
}

func (p submissionStoreProbe) ListUserProblemStatuses(_ context.Context, user uuid.UUID, status string, slugs []string) ([]biz.UserProblemStatus, error) {
	if user != p.owner {
		return nil, nil
	}
	if status != "solved" || !slices.Equal(slugs, []string{"sum", "two-sum"}) {
		return nil, biz.ErrSubmissionInvalidStatus
	}
	return p.statuses, nil
}

func (p submissionStoreProbe) CreateSubmission(_ context.Context, user uuid.UUID, input biz.Submission) (*biz.Submission, string, error) {
	if user != p.owner || input.Slug != p.record.Slug || input.Language != p.record.Language || input.Source != p.record.Source {
		return nil, "", biz.ErrSubmissionInvalidSource
	}
	return &p.record, p.jobID, nil
}

func (p submissionStoreProbe) GetOwnedSubmission(_ context.Context, user uuid.UUID, id string) (*biz.Submission, error) {
	if user != p.owner || id != p.record.ID {
		return nil, biz.ErrSubmissionNotFound
	}
	return &p.record, nil
}

type submissionDispatchProbe chan string

func (p submissionDispatchProbe) DispatchSubmissionJob(_ context.Context, id string) {
	p <- id
}
