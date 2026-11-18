# LeetGo

LeetGo 是一个基于 Kratos v3 构建的在线判题项目。当前已实现邮箱验证码注册、登录与会话管理、账户资料和密码管理、已发布题库浏览，以及基于 go-judge 沙箱的 Python / Go 代码试跑。正式提交评测、隐藏用例判题、排行榜和比赛尚未实现。

产品与服务体系设计的更完整说明见 [`docs/architecture.md`](docs/architecture.md)，前端说明见 [`web/README.md`](web/README.md)。

## 功能概览

- **账号**：邮箱验证码注册、登录、刷新与登出、忘记 / 重置密码、修改密码、昵称与头像 URL 编辑。
- **题库**：已发布题目列表（按题号游标分页、标签筛选）、题目详情（题面、难度、时间 / 内存限制、公开样例）。
- **代码试跑**：登录后使用 Python 或 Go 运行样例，或通过空 stdin 自由运行，由 go-judge 沙箱返回 AC / WA / CE / TLE 等结果。
- **未实现**：正式提交与评测记录、隐藏用例判题、提交历史、排行榜、比赛、题目管理后台。

```mermaid
flowchart LR
    Web["浏览器 / React 前端"]
    API["api 服务<br/>鉴权 / 题库 / 试跑"]
    Core["core 服务<br/>用户与题目数据"]
    Worker["mail-worker<br/>处理邮件任务"]
    Judge["go-judge<br/>代码试跑沙箱"]
    PG[("PostgreSQL<br/>用户、题目")]
    Redis[("Redis<br/>验证码、会话、限流")]
    MQ[("RabbitMQ<br/>邮件任务队列")]

    Web -->|"HTTP"| API
    API -->|"内部 gRPC"| Core
    API -->|"gRPC"| Judge
    API --> Redis
    API -->|"放入邮件任务"| MQ
    MQ -->|"取出任务"| Worker
    Core --> PG
```

## 服务

后端以三个 Go 进程运行；代码试跑另需一个 go-judge 执行器：

- `cmd/api` —— 公开 HTTP/gRPC API，负责鉴权、限流、题库读取与代码试跑。HTTP 默认 `:8000`，gRPC 默认 `:9000`。
- `cmd/core` —— 基于 gRPC 的内部用户与题目服务。默认 `127.0.0.1:9001`，必须保持在可信网络中；它会暴露密码哈希。
- `cmd/mail-worker` —— 从 RabbitMQ 消费验证邮件任务。

公开端点定义在 `api/auth/v1/auth.proto` 与 `api/problem/v1/problem.proto`；内部用户契约在 `api/user/v1`。公开 HTTP 载荷使用 protobuf JSON 映射（protojson）：字段名为 lowerCamelCase、时间戳为 RFC3339、枚举使用枚举名。`openapi.yaml` 描述该契约。`application/json` 与 `application/protojson` 均受支持。

启动 PostgreSQL、Redis 和 RabbitMQ：

```bash
docker compose up -d
```

代码试跑还需要启动 go-judge，见下文《代码试跑》。按需在每个 shell 中设置这些变量：

```bash
export DATABASE_SOURCE='postgres://postgres:postgres@127.0.0.1:5432/leetgo?sslmode=disable'
export REDIS_ADDR='127.0.0.1:6379'
export RABBITMQ_URL='amqp://leetgo:leetgo@127.0.0.1:5672/'
export JWT_SECRET="$(openssl rand -hex 32)"
```

实际部署应使用独立生成并持久保存的密钥。迁移需单独执行，或为本地实验显式开启动时迁移。请在各自的 shell 中启动各进程：

```bash
CORE_AUTO_MIGRATE=true go run ./cmd/core -conf configs/core/config.yaml
go run ./cmd/api -conf configs/api/config.yaml
go run ./cmd/mail-worker
```

Core 没有任何认证或传输加密，部署前必须先加以保护。若要跨主机使用，请先为内部 gRPC 连接加上安全措施。

### 鉴权行为

API 使用安全随机数生成 6 位验证码，并将其校验信息存入 Redis（有效期 10 分钟）；验证码仅通过邮件任务发送，不在 API 响应中返回。邮件任务经由持久化的 RabbitMQ quorum 队列传递。当前 `mail-worker` 使用模拟发送器：等待 10 秒后，将一条包含收件人、用途和验证码的模拟邮件输出到 **mail-worker 的标准输出**，方便本地查看；它不会发送真实邮件。运行 `go run ./cmd/mail-worker` 时请查看该终端，容器中运行时请查看对应 worker 的日志。模拟输出格式示例：

```json
{"event":"simulated_email_delivered","email":"user@example.com","purpose":"register","code":"<6 位验证码>"}
```

验证码在 API 保存后开始生效并计时，worker 输出只模拟异步送达；队列积压时实际到达可能超过 10 秒。模拟日志会包含验证码，只用于受信任的本地开发，不能证明用户拥有邮箱。接入真实邮件时实现 `mail.Sender` 并替换 worker 的发送器即可，API 生成、存储、验证和邮件任务契约无需改变；真实发送器不应把验证码写入日志。

登录会签发 15 分钟的 JWT 访问令牌和一个不透明的 30 天刷新令牌。刷新令牌以哈希形式存储于 Redis，使用后轮换，重放时吊销。刷新会先校验会话与凭证版本、签发访问令牌，最后才轮换刷新令牌，因此用户服务的临时故障不会消耗掉客户端的令牌。轮换的下一个 secret 由客户端生成并随请求提交：同一个 `(旧令牌, 新 secret)` 重复提交被视为幂等重试（响应丢失、或另一标签页抢跑都不会丢会话），因为消费标记里记录了该旧令牌轮换到的 secret，只有这一对才算重试；伪造的旧令牌配上当前 secret 会被直接拒绝，不会签发访问令牌，用别的 secret 重放已消费的令牌仍然会吊销会话。登出按会话 id 撤销，只要出示的 secret 是该会话签发过的（当前或已被轮换掉的）即可，因此另一标签页抢先轮换不会留下有效会话，而仅知道会话 id 也无法吊销别人的会话。失败登录有两层计数：按连接对端（15 分钟窗口内 20 次）和按对端+目标账号（5 次）。额度在校验密码之前原子扣除，成功登录只退还本次尝试与该账号的额度，因此并发请求无法穿透，用一个自己的账号也无法重置猜测预算。对端地址只信任 `server.http.trusted_proxies` 中配置的反向代理所转发的 `X-Forwarded-For`，并且只取 `trusted_proxy_hops`（默认 1）指定的、由代理自己追加的最右侧一跳——更左侧的条目随请求而来，视为客户端可控。不在列表中的连接一律使用连接地址。客户端会把「要轮换到的下一个 secret」记录在 IndexedDB 里（其读写事务在标签页之间是原子的，localStorage 无法做比较交换）：同一 `(令牌, secret)` 的并发请求在服务端是幂等重试，因此多标签页抢跑不会吊销会话；没有 Web Locks 时也能保证这一点，Web Locks 只用于把并发刷新合并成一次。而用不同的 secret 复用同一令牌仍会吊销会话。登出和改密会吊销刷新会话；已签发的访问令牌在过期前仍然有效。刷新时会校验的凭证版本号，也使得改密后旧令牌失效。

账户接口还支持获取与部分更新资料（昵称、头像 URL）以及修改密码。修改密码需要当前密码，成功后吊销该账号的全部刷新会话；旧密码错误返回 400 `AUTH_PASSWORD_MISMATCH`，与 401 会话失效区分，客户端因此不会误刷新令牌或重试。忘记密码通过邮箱验证码重置。

邮件发布者在连接断开后，会在下一次请求时重连；消费者则以退避策略重连。投递语义为至少一次，因此真实的发送器必须处理可能重复的消息。

HTTP API 目前会在 JSON 响应中返回刷新令牌；浏览器 cookie 处理与 CSRF 防护尚未实现。应用方必须安全地处理令牌，当前实现属于开发原型，而非完整的生产级鉴权部署。在将服务暴露到可信环境之外以前，必须配置 Redis 与 RabbitMQ 的连接认证/TLS，以及内部服务间认证。

### 测试

用 `go test ./...` 运行全部单元测试。PostgreSQL 集成测试会创建并删除一个独立 schema，需要创建 schema 的权限。可选的集成测试需要一次性服务（API 测试会创建用户和邮件消息）：

```bash
LEETGO_TEST_REDIS=127.0.0.1:6379 go test -race ./internal/auth/data
# 启动独立的模拟 worker，将其标准输出重定向到一个测试日志文件，
# 并把该文件的绝对路径传给以下命令；不要与其他 worker 共用测试队列。
LEETGO_TEST_API_HTTP=http://127.0.0.1:8000 LEETGO_TEST_API_GRPC=127.0.0.1:9000 \
  LEETGO_TEST_MAIL_LOG=/path/to/simulated-mail.log \
  go test -race ./internal/auth/service -run TestHTTPAndGRPCAuthFlow
```

前端检查：

```bash
cd web
pnpm typecheck
pnpm test
pnpm lint
```

## 前端（开发环境）

React 前端位于 `web/`，已实现注册、登录、忘记 / 重置密码、会话刷新、登出、账户资料与密码管理，以及题库列表、题目详情和登录后的代码试跑。

```bash
cd web
pnpm install
pnpm dev
```

在 Go API 监听 `http://127.0.0.1:8000` 期间打开 <http://localhost:5173>；Vite 会把 `/v1` 代理到该地址。获取验证码后，请等待模拟邮件出现在 mail-worker 终端，再输入其中的随机验证码。技术栈、脚本与鉴权设计说明见 [`web/README.md`](web/README.md)。

## 题库

网页 `/problems` 和公开接口 `GET /v1/problems` 仅列出已发布的题目。接口按题号
分页，下一页传上一个响应的 `nextAfterNo` 作为 `afterNo` 参数。点击题库标签可筛选，
接口用 `tag` 指定单个标签，翻页时保留该参数。

应用数据库迁移后，可选导入三道入门 ACM 题及公开样例：

```bash
psql "${DATABASE_SOURCE:-postgres://postgres:postgres@127.0.0.1:5432/leetgo?sslmode=disable}" \
  -v ON_ERROR_STOP=1 -f db/seed/problems.sql
```

种子数据可以重复导入，也可以连同已有题目一起使用。

## 代码试跑

本地 Docker 启动带 Python 3 和 Go 工具链的 go-judge。gRPC 端口默认绑定本机 `127.0.0.1:5051`。

```bash
docker compose up -d --build go-judge
GO_JUDGE_ADDR=127.0.0.1:5051 go run ./cmd/api -conf configs/api/config.yaml
```

保留平时启动 API 所用的鉴权等环境配置。如果执行器设置了 `-auth-token`，通过
`GO_JUDGE_TOKEN` 提供相同令牌。沙箱里的 Python 路径默认是 `/usr/bin/python3`，
可通过 `GO_JUDGE_PYTHON` 指定。

登录后打开题目页。含样例的 ACM 题默认选择样例 1，运行 Python 后会显示判定、
实际输出和期望输出。选择「自由运行」后，可以输入 `print(123)` 验证 stdout。
`POST /v1/runs` 只传 `source` 时以空 stdin 执行，默认限制为 1 秒 CPU 时间和 64 MiB 内存。
成功通过鉴权及基础参数校验的请求按用户计数，每 60 秒最多 10 次，由 Redis 在 API 实例间共享。

在有样例的 ACM 题目页切换到 Go，可以一次运行全部样例。API 使用 `language: "go"`
和题目 `slug`，编译一次，再用同一执行器返回的文件 ID 运行各样例，最后清理产物。
页面展示编译耗时、每条样例的实际和期望输出，以及编译诊断。

镜像构建时预热常用 Go 标准库。编译脚本从镜像的只读缓存复制一份到本次沙箱的
`GOCACHE`，使不同请求共享同一份预热成果。各请求产生的新缓存条目随沙箱工作目录清理。

试跑结果不会写入数据库；正式提交、隐藏用例判题与排行榜尚未实现。

## 项目结构

```text
api/                  Protobuf API 与生成的绑定代码（auth / user / problem）
cmd/api/              公开 HTTP/gRPC API
cmd/core/             内部用户与题目 gRPC 服务
cmd/mail-worker/      RabbitMQ 验证邮件消费者
configs/              api 与 core 的本地配置
db/                   迁移脚本、sqlc 查询与题库种子数据
docs/                 产品与服务架构文档
internal/auth/        鉴权用例、会话、gRPC 网关
internal/problem/     题目查询与试跑网关、试跑限流
internal/judge/       go-judge 沙箱执行器（Python / Go）
internal/conf/        配置 proto；由 `make config` 生成
internal/server/      HTTP/gRPC 服务端构造与 JSON 编解码器
internal/service/     内部 gRPC 服务方法（用户、题目）
internal/biz/         用户与题目用例、仓储接口
internal/data/        PostgreSQL 仓储与存储客户端
web/                  React 前端（鉴权、账户、题库、试跑）
openapi.yaml          生成的 OpenAPI 文档
```

## API 约定

- 公开 HTTP 端点位于 `/v1` 下，使用 protobuf JSON 映射。Kratos v3 在 `internal/server/officialjson.go` 中配置了官方 `contrib/encoding/json/v3` 编解码器。
- 鉴权使用 `Authorization: Bearer <access-token>`。
- 错误使用 Kratos 信封 `{ code, reason, message }`；错误原因声明在 `api/auth/v1/error_reason.proto` 与 `api/problem/v1/error_reason.proto`。
- 局部更新使用 `google.protobuf.FieldMask`；JSON 字段掩码路径使用 lowerCamelCase，而解码后的路径使用 proto 字段名。
- 内部 `user.v1` gRPC 契约绝不能暴露给客户端；题库由 `api` 通过公开的 `problem.v1` HTTP/gRPC 端点暴露，浏览器不直接访问 `core`。

## 开发命令

使用 Go 1.27.3 或更高版本。`go.mod` 固定了 Wire 版本，Buf 配置固定了 Protobuf 插件版本。用以下命令安装固定版本的 Buf 与 sqlc CLI：

```bash
make init
```

重新生成 API 绑定与 OpenAPI：

```bash
make api
```

重新生成配置 protobuf：

```bash
make config
```

重新生成 Protobuf、sqlc 与 Wire 代码，并整理 Go 模块：

```bash
make all
```

构建：

```bash
make build
```

测试：

```bash
go test ./...
```

## Docker

镜像内包含 `api`、`core` 和 `mail-worker`；默认命令运行 API。运行其他进程时，挂载配置目录并覆盖命令：

```bash
docker build -t leetgo .
docker run --rm -p 8000:8000 -p 9000:9000 \
  -v "$PWD/configs:/data/conf" \
  leetgo
```

用同一个镜像运行 core 或 mail worker：

```bash
docker run --rm -p 9001:9001 -v "$PWD/configs:/data/conf" \
  leetgo ./core -conf /data/conf/core/config.yaml
docker run --rm leetgo ./mail-worker
```
