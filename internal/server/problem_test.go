package server

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	authv1 "github.com/hualinli/leetgo/api/auth/v1"
	v1 "github.com/hualinli/leetgo/api/problem/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/problem/gateway"
	submissiongateway "github.com/hualinli/leetgo/internal/submission/gateway"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func TestProblemAdminAccessOnHTTPAndGRPC(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("a", 32))
	if err != nil {
		t.Fatal(err)
	}
	users := publishUsers{roles: map[string]string{"member": "user", "owner": "admin"}}
	auth := authservice.NewAuthService(authbiz.New(users, nil, nil, jwt), authservice.ProxyPolicy{})
	problems := gateway.NewProblems(publishClient{}, auth)
	config := &conf.Server{}
	runs := &gateway.Runs{}
	submissions := &submissiongateway.Submissions{}
	httpServer := NewAPIHTTPServer(config, auth, problems, runs, submissions)
	grpcServer := NewAPIGRPCServer(config, auth, problems, runs, submissions)
	listener := bufconn.Listen(1 << 20)
	go func() { _ = grpcServer.Serve(listener) }()
	t.Cleanup(grpcServer.Server.Stop)
	conn, err := grpc.NewClient("passthrough:///problem-test", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	client := v1.NewProblemServiceClient(conn)
	authClient := authv1.NewAuthServiceClient(conn)

	problem := &v1.CreateProblemRequest{Slug: "new-problem"}
	body, err := protojson.Marshal(problem)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, subject string
		httpCode      int
		grpcCode      codes.Code
	}{
		{"anonymous", "", http.StatusUnauthorized, codes.Unauthenticated},
		{"removed user", "removed", http.StatusUnauthorized, codes.Unauthenticated},
		{"regular user", "member", http.StatusForbidden, codes.PermissionDenied},
		{"admin", "owner", http.StatusOK, codes.OK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access := httptest.NewRequest(http.MethodGet, "/v1/admin/access", nil)
			req := httptest.NewRequest(http.MethodPost, "/v1/admin/problems", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			if tc.subject != "" {
				token, _, err := jwt.Sign(tc.subject, time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				access.Header.Set("Authorization", "Bearer "+token)
				req.Header.Set("Authorization", "Bearer "+token)
				ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
			}

			accessRec := httptest.NewRecorder()
			httpServer.ServeHTTP(accessRec, access)
			if accessRec.Code != tc.httpCode || accessRec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("admin access HTTP status = %d, headers = %v, body = %s", accessRec.Code, accessRec.Header(), accessRec.Body.String())
			}
			if tc.httpCode == http.StatusOK && strings.TrimSpace(accessRec.Body.String()) != "{}" {
				t.Errorf("admin access response = %s, want {}", accessRec.Body.String())
			}
			_, accessErr := authClient.CheckAdminAccess(ctx, &authv1.CheckAdminAccessRequest{})
			if status.Code(accessErr) != tc.grpcCode {
				t.Errorf("admin access gRPC status = %v, want %v", accessErr, tc.grpcCode)
			}

			rec := httptest.NewRecorder()
			httpServer.ServeHTTP(rec, req)
			if rec.Code != tc.httpCode {
				t.Errorf("HTTP status = %d, want %d: %s", rec.Code, tc.httpCode, rec.Body.String())
			}
			got, err := client.CreateProblem(ctx, problem)
			if status.Code(err) != tc.grpcCode {
				t.Errorf("gRPC status = %v, want %v", err, tc.grpcCode)
			}
			if tc.grpcCode == codes.PermissionDenied {
				if kerrors.FromError(accessErr).Reason != authv1.ErrorReason_AUTH_ADMIN_REQUIRED.String() {
					t.Errorf("admin access error = %v, want AUTH_ADMIN_REQUIRED", accessErr)
				}
				if kerrors.FromError(err).Reason != v1.ErrorReason_PROBLEM_ADMIN_REQUIRED.String() {
					t.Errorf("create problem error = %v, want PROBLEM_ADMIN_REQUIRED", err)
				}
			}
			if tc.grpcCode == codes.OK {
				var httpProblem v1.Problem
				if err := protojson.Unmarshal(rec.Body.Bytes(), &httpProblem); err != nil {
					t.Fatal(err)
				}
				if got.GetSlug() != problem.Slug || httpProblem.GetSlug() != problem.Slug || got.GetNo() != 42 || httpProblem.GetNo() != 42 {
					t.Errorf("unexpected created problem: HTTP %v, gRPC %v", &httpProblem, got)
				}
			}

			const problemPath = "/v1/admin/problems/new-problem"
			patch := httptest.NewRequest(http.MethodPatch, problemPath, strings.NewReader(`{"statementMd":"updated","updateMask":"statementMd"}`))
			patch.Header.Set("Content-Type", "application/json")
			remove := httptest.NewRequest(http.MethodDelete, problemPath, nil)
			for _, request := range []*http.Request{patch, remove} {
				request.Header.Set("Authorization", req.Header.Get("Authorization"))
				rec := httptest.NewRecorder()
				httpServer.ServeHTTP(rec, request)
				if rec.Code != tc.httpCode {
					t.Errorf("%s HTTP status = %d, want %d: %s", request.Method, rec.Code, tc.httpCode, rec.Body.String())
				}
			}
			_, err = client.UpdateProblem(ctx, &v1.UpdateProblemRequest{
				Slug: "new-problem", StatementMd: "updated", UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"statement_md"}},
			})
			if status.Code(err) != tc.grpcCode {
				t.Errorf("update gRPC status = %v, want %v", err, tc.grpcCode)
			}
			_, err = client.DeleteProblem(ctx, &v1.DeleteProblemRequest{Slug: "new-problem"})
			if status.Code(err) != tc.grpcCode {
				t.Errorf("delete gRPC status = %v, want %v", err, tc.grpcCode)
			}
		})
	}
}

type publishUsers struct {
	authbiz.Users
	roles map[string]string
}

func (u publishUsers) ByID(_ context.Context, id string) (*authbiz.User, error) {
	role, ok := u.roles[id]
	if !ok {
		return nil, authbiz.ErrNotFound
	}
	return &authbiz.User{ID: id, Role: role}, nil
}

type publishClient struct{ v1.ProblemServiceClient }

func (publishClient) CreateProblem(_ context.Context, req *v1.CreateProblemRequest, _ ...grpc.CallOption) (*v1.Problem, error) {
	return &v1.Problem{Slug: req.GetSlug(), No: 42}, nil
}

func (publishClient) UpdateProblem(_ context.Context, req *v1.UpdateProblemRequest, _ ...grpc.CallOption) (*v1.Problem, error) {
	paths := req.GetUpdateMask().GetPaths()
	if req.GetSlug() != "new-problem" || req.GetStatementMd() != "updated" || len(paths) != 1 || paths[0] != "statement_md" {
		return nil, status.Errorf(codes.InvalidArgument, "unexpected update request: %v", req)
	}
	return &v1.Problem{Slug: req.GetSlug(), StatementMd: req.GetStatementMd(), No: 42}, nil
}

func (publishClient) DeleteProblem(_ context.Context, req *v1.DeleteProblemRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	if req.GetSlug() != "new-problem" {
		return nil, status.Errorf(codes.InvalidArgument, "unexpected delete request: %v", req)
	}
	return &emptypb.Empty{}, nil
}
