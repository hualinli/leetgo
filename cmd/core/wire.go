//go:build wireinject

package main

import (
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/data"
	"github.com/hualinli/leetgo/internal/server"
	"github.com/hualinli/leetgo/internal/service"
)

func wireApp(*conf.Server, *conf.Data) (*kratos.App, func(), error) {
	panic(wire.Build(data.NewData, data.NewUserRepo, biz.NewUserUsecase, service.NewUserService, data.NewProblemRepo, biz.NewProblemUsecase, service.NewProblemService, data.NewSubmissionRepo, biz.NewSubmissionUsecase, service.NewSubmissionService, server.NewCoreServer, newApp))
}
