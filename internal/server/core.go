package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	v1 "github.com/hualinli/leetgo/api/user/v1"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/service"
)

// NewCoreServer is an internal-only endpoint. Its network must be protected.
func NewCoreServer(c *conf.Server, users *service.UserService, problems *service.ProblemService, submissions *service.SubmissionService, agentCore *service.AgentCoreService, authoring *service.AuthoringCoreService) *grpc.Server {
	opts := []grpc.ServerOption{grpc.Middleware(recovery.Recovery())}
	if c.GetGrpc().GetNetwork() != "" {
		opts = append(opts, grpc.Network(c.GetGrpc().GetNetwork()))
	}
	if c.GetGrpc().GetAddr() != "" {
		opts = append(opts, grpc.Address(c.GetGrpc().GetAddr()))
	}
	if c.GetGrpc().GetTimeout() != nil {
		opts = append(opts, grpc.Timeout(c.GetGrpc().GetTimeout().AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	v1.RegisterUserServiceServer(srv, users)
	problemv1.RegisterProblemServiceServer(srv, problems)
	problemv1.RegisterInternalProblemServiceServer(srv, problems)
	submissionv1.RegisterInternalSubmissionServiceServer(srv, submissions)
	if agentCore != nil {
		agentv1.RegisterInternalAgentCoreServiceServer(srv, agentCore)
	}
	if authoring != nil {
		agentv1.RegisterInternalAuthoringServiceServer(srv, authoring)
	}
	return srv
}
