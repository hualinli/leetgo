GOHOSTOS:=$(shell go env GOHOSTOS)
GOPATH:=$(shell go env GOPATH)
VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo dev)

.PHONY: init
# init env
init:
	go install github.com/bufbuild/buf/cmd/buf@v1.75.0
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

.PHONY: config
# generate internal proto
config:
	buf generate --template buf.gen.config.yaml

.PHONY: api
# generate api proto
api:
	buf generate --template buf.gen.yaml

.PHONY: build
# build
build:
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/ ./...

.PHONY: generate
# generate
generate:
	sqlc generate
	go tool wire ./cmd/core ./cmd/api
	go mod tidy

.PHONY: all
# generate all
all:
	make api
	make config
	make generate

# integration tests against the compose PostgreSQL
test-pg:
	LEETGO_TEST_PG=$${LEETGO_TEST_PG:-postgres://postgres:postgres@127.0.0.1:5432/leetgo?sslmode=disable} \
	  go test ./internal/data -v

# regression tests against the compose go-judge sandbox
test-judge:
	LEETGO_TEST_GO_JUDGE=$${LEETGO_TEST_GO_JUDGE:-127.0.0.1:5051} \
	GO_JUDGE_TOKEN=$${GO_JUDGE_TOKEN:-leetgo-dev-judge-token} \
	  go test ./internal/judge -v -run TestGoJudgeRegression

.PHONY: web-install
# install web dependencies
web-install:
	cd web && pnpm install

.PHONY: web-dev
# run web dev server
web-dev:
	cd web && pnpm dev

.PHONY: web-build
# build web
web-build:
	cd web && pnpm build

.PHONY: web-test
# test web
web-test:
	cd web && pnpm test

# show help
help:
	@echo ''
	@echo 'Usage:'
	@echo ' make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
