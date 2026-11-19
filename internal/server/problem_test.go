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

	v1 "github.com/hualinli/leetgo/api/problem/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/problem/gateway"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestCreateProblemRequiresAdminOnHTTPAndGRPC(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("a", 32))
	if err != nil {
		t.Fatal(err)
	}
	users := publishUsers{roles: map[string]string{"member": "user", "owner": "admin"}}
	auth := authservice.NewAuthService(authbiz.New(users, nil, nil, jwt), authservice.ProxyPolicy{})
	problems := gateway.NewProblems(publishClient{}, auth, users)
	config := &conf.Server{}
	runs := &gateway.Runs{}
	httpServer := NewAPIHTTPServer(config, auth, problems, runs)
	grpcServer := NewAPIGRPCServer(config, auth, problems, runs)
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
			req := httptest.NewRequest(http.MethodPost, "/v1/admin/problems", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			if tc.subject != "" {
				token, _, err := jwt.Sign(tc.subject, time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer "+token)
				ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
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
			if tc.grpcCode == codes.OK {
				var httpProblem v1.Problem
				if err := protojson.Unmarshal(rec.Body.Bytes(), &httpProblem); err != nil {
					t.Fatal(err)
				}
				if got.GetSlug() != problem.Slug || httpProblem.GetSlug() != problem.Slug || got.GetNo() != 42 || httpProblem.GetNo() != 42 {
					t.Errorf("unexpected created problem: HTTP %v, gRPC %v", &httpProblem, got)
				}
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
