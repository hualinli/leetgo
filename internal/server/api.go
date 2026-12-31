package server

import (
	nethttp "net/http"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	v1 "github.com/hualinli/leetgo/api/auth/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	agentgateway "github.com/hualinli/leetgo/internal/agent/gateway"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/problem/gateway"
	submissiongateway "github.com/hualinli/leetgo/internal/submission/gateway"
)

func NewAPIGRPCServer(c *conf.Server, auth *authservice.AuthService, problems *gateway.Problems, runs *gateway.Runs, submissions *submissiongateway.Submissions, authoring *agentgateway.Authoring, hints *agentgateway.Hints, hackReviews *agentgateway.HackReviews, hackCandidates *agentgateway.HackCandidates) *grpc.Server {
	opts := []grpc.ServerOption{grpc.Middleware(recovery.Recovery())}
	if c.GetGrpc().GetAddr() != "" {
		opts = append(opts, grpc.Address(c.GetGrpc().GetAddr()))
	}
	if c.GetGrpc().GetTimeout() != nil {
		opts = append(opts, grpc.Timeout(c.GetGrpc().GetTimeout().AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	v1.RegisterAuthServiceServer(srv, auth)
	problemv1.RegisterProblemServiceServer(srv, problems)
	problemv1.RegisterRunServiceServer(srv, runs)
	submissionv1.RegisterSubmissionServiceServer(srv, submissions)
	if authoring != nil {
		agentv1.RegisterAuthoringServiceServer(srv, authoring)
	}
	if hints != nil {
		agentv1.RegisterHintServiceServer(srv, hints)
	}
	if hackReviews != nil {
		agentv1.RegisterHackReviewServiceServer(srv, hackReviews)
	}
	if hackCandidates != nil {
		agentv1.RegisterHackCandidateServiceServer(srv, hackCandidates)
	}
	return srv
}
func NewAPIHTTPServer(c *conf.Server, auth *authservice.AuthService, problems *gateway.Problems, runs *gateway.Runs, submissions *submissiongateway.Submissions, events *submissiongateway.SubmissionEvents, diagnoser *agentgateway.Diagnoser, authoring *agentgateway.Authoring, hints *agentgateway.Hints, hackReviews *agentgateway.HackReviews, hackCandidates *agentgateway.HackCandidates) *http.Server {
	opts := []http.ServerOption{
		http.Middleware(recovery.Recovery()),
		http.Filter(agentgateway.PreserveRequestContext, limitBody(maxRequestBodyBytes)),
	}
	if c.GetHttp().GetAddr() != "" {
		opts = append(opts, http.Address(c.GetHttp().GetAddr()))
	}
	if c.GetHttp().GetTimeout() != nil {
		opts = append(opts, http.Timeout(c.GetHttp().GetTimeout().AsDuration()))
	}
	srv := http.NewServer(opts...)
	srv.HandleFunc("/healthz", func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		w.WriteHeader(nethttp.StatusOK)
	})
	v1.RegisterAuthServiceHTTPServer(srv, auth)
	problemv1.RegisterProblemServiceHTTPServer(srv, problems)
	problemv1.RegisterRunServiceHTTPServer(srv, runs)
	submissionv1.RegisterSubmissionServiceHTTPServer(srv, submissions)
	if authoring != nil {
		agentv1.RegisterAuthoringServiceHTTPServer(srv, authoring)
	}
	if hints != nil {
		agentv1.RegisterHintServiceHTTPServer(srv, hints)
	}
	if hackReviews != nil {
		agentv1.RegisterHackReviewServiceHTTPServer(srv, hackReviews)
	}
	if hackCandidates != nil {
		agentv1.RegisterHackCandidateServiceHTTPServer(srv, hackCandidates)
	}
	if events != nil {
		srv.Route("").GET("/v1/submissions/{id}/events", events.Stream)
	}
	if diagnoser != nil {
		srv.Route("").POST("/v1/submissions/{id}/diagnose", diagnoser.Stream)
	}
	return srv
}
