//go:build wireinject

package main

import (
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	agentgateway "github.com/hualinli/leetgo/internal/agent/gateway"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	"github.com/hualinli/leetgo/internal/auth/gateway"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/mail"
	problemgateway "github.com/hualinli/leetgo/internal/problem/gateway"
	"github.com/hualinli/leetgo/internal/server"
	"github.com/hualinli/leetgo/internal/submission/events"
	submissiongateway "github.com/hualinli/leetgo/internal/submission/gateway"
)

// wireApp 是入口函数，用于生成kratos.App实例
// wire库通过这个函数的输入参数和返回值来生成依赖图，然后根据依赖图，从传入的组件中选择需要实例化的组件，并实例化它们。
func wireApp(*conf.Server, *conf.Auth) (*kratos.App, func(), error) {
	panic(wire.Build(newCoreClient, newUserClient, newProblemClient, newInternalProblemClient, newSubmissionClient, newInternalAuthoringClient, newInternalAgentCoreClient, newAgentClient, agentgateway.NewDiagnoser, agentgateway.NewAuthoring, agentgateway.NewHints, agentgateway.NewHackReviews, agentgateway.NewHackCandidates, submissiongateway.NewSubmitLimiter, submissiongateway.NewSubmissions, events.NewRedis, submissiongateway.NewSubmissionEvents, problemgateway.NewProblems, problemgateway.NewRuns, problemgateway.NewRunLimiter, newJudgeRunner, gateway.NewUsers, wire.Bind(new(authbiz.Users), new(*gateway.Users)), newRedis, authdata.NewStore, wire.Bind(new(authbiz.Sessions), new(*authdata.Store)), newPublisher, wire.Bind(new(authbiz.Mailer), new(*mail.Publisher)), newJWT, wire.Bind(new(authbiz.Tokens), new(*authdata.JWT)), newProxyPolicy, authbiz.New, authservice.NewAuthService, server.NewAPIGRPCServer, server.NewAPIHTTPServer, newApp))
}
