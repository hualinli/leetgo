package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	problemgateway "github.com/hualinli/leetgo/internal/problem/gateway"
	"github.com/hualinli/leetgo/internal/service"
	submissiongateway "github.com/hualinli/leetgo/internal/submission/gateway"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
	dispatched := make(submissionDispatchProbe, 1)
	core := NewCoreServer(&conf.Server{}, &service.UserService{}, &service.ProblemService{},
		service.NewSubmissionService(biz.NewSubmissionUsecase(submissionStoreProbe{
			owner: owner, record: record, jobID: jobID,
			statuses: []biz.UserProblemStatus{{Slug: "sum", Status: "solved", FirstACAt: &firstACAt}},
		}, dispatched)))
	listener := bufconn.Listen(1 << 20)
	go func() { _ = core.Serve(listener) }()
	t.Cleanup(core.Server.Stop)
	conn, err := grpc.NewClient("passthrough:///submission-core-test", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	gateway := submissiongateway.NewSubmissions(v1.NewInternalSubmissionServiceClient(conn), auth)
	api := NewAPIHTTPServer(&conf.Server{}, auth, &problemgateway.Problems{}, &problemgateway.Runs{}, gateway)
	publicGRPC := NewAPIGRPCServer(&conf.Server{}, auth, &problemgateway.Problems{}, &problemgateway.Runs{}, gateway)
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
				got.GetStatuses()[0].GetStatus() != "solved" || !got.GetStatuses()[0].GetFirstAcAt().AsTime().Equal(firstACAt) {
				t.Fatalf("unexpected statuses response: %v", &got)
			}
		})
	}
}

type submissionStoreProbe struct {
	biz.SubmissionRepo
	owner    uuid.UUID
	record   biz.Submission
	jobID    string
	statuses []biz.UserProblemStatus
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
