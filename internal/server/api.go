package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	v1 "github.com/hualinli/leetgo/api/auth/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/problem/gateway"
)

func NewAPIGRPCServer(c *conf.Server, auth *authservice.AuthService, problems *gateway.Problems, runs *gateway.Runs) *grpc.Server {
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
	return srv
}
func NewAPIHTTPServer(c *conf.Server, auth *authservice.AuthService, problems *gateway.Problems, runs *gateway.Runs) *http.Server {
	opts := []http.ServerOption{
		http.Middleware(recovery.Recovery()),
		http.Filter(limitBody(maxRequestBodyBytes)),
	}
	if c.GetHttp().GetAddr() != "" {
		opts = append(opts, http.Address(c.GetHttp().GetAddr()))
	}
	if c.GetHttp().GetTimeout() != nil {
		opts = append(opts, http.Timeout(c.GetHttp().GetTimeout().AsDuration()))
	}
	srv := http.NewServer(opts...)
	v1.RegisterAuthServiceHTTPServer(srv, auth)
	problemv1.RegisterProblemServiceHTTPServer(srv, problems)
	problemv1.RegisterRunServiceHTTPServer(srv, runs)
	return srv
}
