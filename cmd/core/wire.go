//go:build wireinject

package main

import (
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	agentqueue "github.com/hualinli/leetgo/internal/agent/queue"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/data"
	"github.com/hualinli/leetgo/internal/server"
	"github.com/hualinli/leetgo/internal/service"
	"github.com/hualinli/leetgo/internal/submission/events"
	"github.com/hualinli/leetgo/internal/submission/queue"
)

func wireApp(*conf.Server, *conf.Data) (*kratos.App, func(), error) {
	panic(wire.Build(data.NewData, data.NewUserRepo, biz.NewUserUsecase, service.NewUserService, data.NewProblemRepo, biz.NewProblemUsecase, service.NewProblemService, data.NewSubmissionRepo, newRedis, events.NewRedis, wire.Bind(new(biz.SubmissionTerminalPublisher), new(*events.Redis)), biz.NewSubmissionUsecase, service.NewSubmissionService, data.NewAgentRepo, biz.NewAgentUsecase, service.NewAgentCoreService, data.NewAuthoringRepo, data.NewAuthoringJobOutboxRepo, newAuthoringPublisher, agentqueue.NewDispatcher, wire.Bind(new(biz.AuthoringJobDispatcher), new(*agentqueue.Dispatcher)), biz.NewAuthoringUsecase, service.NewAuthoringCoreService, data.NewSubmissionJobRepo, data.NewSubmissionReconcileRepo, newSubmissionPublisher, queue.NewDispatcher, newSubmissionReconciler, wire.Bind(new(biz.SubmissionJobDispatcher), new(*queue.Dispatcher)), server.NewCoreServer, newApp))
}
