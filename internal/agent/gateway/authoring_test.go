package gateway

import (
	"context"
	"strings"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"google.golang.org/grpc"
)

type mapHeader map[string][]string

func (h mapHeader) Get(key string) string      { return strings.Join(h[key], ",") }
func (h mapHeader) Set(key, value string)      { h[key] = []string{value} }
func (h mapHeader) Add(key, value string)      { h[key] = append(h[key], value) }
func (h mapHeader) Keys() []string             { return nil }
func (h mapHeader) Values(key string) []string { return h[key] }

type stubTransporter struct {
	req, reply mapHeader
}

func (s stubTransporter) Kind() transport.Kind            { return transport.KindHTTP }
func (s stubTransporter) Endpoint() string                { return "" }
func (s stubTransporter) Operation() string               { return "" }
func (s stubTransporter) RequestHeader() transport.Header { return s.req }
func (s stubTransporter) ReplyHeader() transport.Header   { return s.reply }

type stubAdminUsers struct {
	authbiz.Users
	roles map[string]string
}

func (u stubAdminUsers) ByID(_ context.Context, id string) (*authbiz.User, error) {
	role, ok := u.roles[id]
	if !ok {
		return nil, authbiz.ErrNotFound
	}
	return &authbiz.User{ID: id, Role: role}, nil
}

type fakeInternalAuthoringClient struct {
	agentv1.InternalAuthoringServiceClient
	lastCreate  *agentv1.CreateAdminAuthoringJobRequest
	lastPublish *agentv1.PublishAdminAuthoringJobRequest
	lastDiscard *agentv1.DiscardAdminAuthoringJobRequest
}

func (f *fakeInternalAuthoringClient) CreateAdminAuthoringJob(_ context.Context, in *agentv1.CreateAdminAuthoringJobRequest, _ ...grpc.CallOption) (*agentv1.CreateAdminAuthoringJobResponse, error) {
	f.lastCreate = in
	return &agentv1.CreateAdminAuthoringJobResponse{
		Job: &agentv1.AuthoringJob{Id: "job-1", CreatedBy: in.GetCreatedBy(), Prompt: in.GetPrompt(), Status: "queued"},
	}, nil
}

func (f *fakeInternalAuthoringClient) ListAdminAuthoringJobs(_ context.Context, in *agentv1.ListAdminAuthoringJobsRequest, _ ...grpc.CallOption) (*agentv1.ListAdminAuthoringJobsResponse, error) {
	return &agentv1.ListAdminAuthoringJobsResponse{
		Jobs: []*agentv1.AuthoringJobSummary{{Id: "job-1", Status: in.GetStatus()}},
	}, nil
}

func (f *fakeInternalAuthoringClient) GetAdminAuthoringJob(_ context.Context, in *agentv1.GetAdminAuthoringJobRequest, _ ...grpc.CallOption) (*agentv1.GetAdminAuthoringJobResponse, error) {
	return &agentv1.GetAdminAuthoringJobResponse{Job: &agentv1.AuthoringJob{Id: in.GetId()}}, nil
}

func (f *fakeInternalAuthoringClient) PublishAdminAuthoringJob(_ context.Context, in *agentv1.PublishAdminAuthoringJobRequest, _ ...grpc.CallOption) (*agentv1.PublishAdminAuthoringJobResponse, error) {
	f.lastPublish = in
	return &agentv1.PublishAdminAuthoringJobResponse{
		Job:     &agentv1.AuthoringJob{Id: in.GetId(), Status: "published"},
		Problem: &problemv1.Problem{Slug: in.GetSlug(), Title: "新题"},
	}, nil
}

func (f *fakeInternalAuthoringClient) DiscardAdminAuthoringJob(_ context.Context, in *agentv1.DiscardAdminAuthoringJobRequest, _ ...grpc.CallOption) (*agentv1.DiscardAdminAuthoringJobResponse, error) {
	f.lastDiscard = in
	return &agentv1.DiscardAdminAuthoringJobResponse{Job: &agentv1.AuthoringJob{Id: in.GetId(), Status: "discarded"}}, nil
}

func TestAuthoringGatewayAdminAccessAndForwarding(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("k", 32))
	if err != nil {
		t.Fatal(err)
	}
	auth := authservice.NewAuthService(authbiz.New(stubAdminUsers{
		roles: map[string]string{"member": "user", "admin-1": "admin"},
	}, nil, nil, jwt), authservice.ProxyPolicy{})
	coreClient := &fakeInternalAuthoringClient{}
	gw := NewAuthoring(coreClient, auth)

	withToken := func(subject string) (context.Context, mapHeader) {
		tok, _, err := jwt.Sign(subject, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		reply := mapHeader{}
		tr := stubTransporter{
			req:   mapHeader{"Authorization": {"Bearer " + tok}},
			reply: reply,
		}
		return transport.NewServerContext(context.Background(), tr), reply
	}

	if _, err := gw.CreateAuthoringJob(context.Background(), &agentv1.CreateAuthoringJobRequest{Prompt: "test"}); err == nil {
		t.Fatal("expected unauthenticated error for anonymous caller")
	}

	memberCtx, memberReply := withToken("member")
	if _, err := gw.CreateAuthoringJob(memberCtx, &agentv1.CreateAuthoringJobRequest{Prompt: "test"}); err == nil {
		t.Fatal("expected forbidden error for non-admin caller")
	} else if ke := kerrors.FromError(err); ke.Reason != agentv1.ErrorReason_ERROR_REASON_AGENT_ADMIN_REQUIRED.String() {
		t.Fatalf("unexpected error reason: %v", ke.Reason)
	}
	if memberReply.Get("Cache-Control") != "no-store" {
		t.Fatalf("expected Cache-Control: no-store, got %q", memberReply.Get("Cache-Control"))
	}

	adminCtx, _ := withToken("admin-1")
	created, err := gw.CreateAuthoringJob(adminCtx, &agentv1.CreateAuthoringJobRequest{
		Prompt:     "滑动窗口最大值",
		Difficulty: problemv1.Difficulty_DIFFICULTY_MEDIUM,
		Tags:       []string{"滑动窗口"},
	})
	if err != nil {
		t.Fatalf("CreateAuthoringJob: %v", err)
	}
	if created.GetJob().GetCreatedBy() != "admin-1" || coreClient.lastCreate.GetCreatedBy() != "admin-1" {
		t.Fatalf("expected CreatedBy=admin-1, got %q", created.GetJob().GetCreatedBy())
	}

	pub, err := gw.PublishAuthoringJob(adminCtx, &agentv1.PublishAuthoringJobRequest{Id: "job-1", Slug: "custom-slug"})
	if err != nil {
		t.Fatalf("PublishAuthoringJob: %v", err)
	}
	if pub.GetProblem().GetSlug() != "custom-slug" || coreClient.lastPublish.GetSlug() != "custom-slug" {
		t.Fatalf("unexpected publish result: %+v", pub)
	}

	disc, err := gw.DiscardAuthoringJob(adminCtx, &agentv1.DiscardAuthoringJobRequest{Id: "job-1"})
	if err != nil {
		t.Fatalf("DiscardAuthoringJob: %v", err)
	}
	if disc.GetJob().GetStatus() != "discarded" || coreClient.lastDiscard.GetId() != "job-1" {
		t.Fatalf("unexpected discard result: %+v", disc)
	}
}
