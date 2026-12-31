# 运行、测试与部署指南

> 本文统一维护项目的**本地启动、开发构建、测试命令、Docker 运行与生产隔离原则**；架构设计见 [`architecture.md`](../architecture.md)，项目概览见根目录 [`README.md`](../../README.md)。

---

## 1. 本地开发快速启动

### 用 Compose 启动完整全栈

在仓库根目录运行。只需 Docker Compose 和用于首次生成密钥的 OpenSSL。

```bash
# 首次运行。已有 .env 时保留原文件，确保 JWT_SECRET 至少 32 字节。
test -f .env || (umask 077 && openssl rand -hex 32 | sed 's/^/JWT_SECRET=/' > .env)
docker compose --profile app up -d --build --wait
docker compose --profile app ps -a
curl -fsS -i http://127.0.0.1:5173/healthz

# 可选：向本地数据库导入 29 道基础种子题，或导入 100 道 Hot 100 双模式预置题库（含标程与 L1/L2/L4 提示，可共存且幂等）
docker compose exec -T postgres psql -U postgres -d leetgo -v ON_ERROR_STOP=1 < db/seed/problems.sql
docker compose exec -T postgres psql -U postgres -d leetgo -v ON_ERROR_STOP=1 < db/seed/hot100.sql

# 打开前端页面
open http://localhost:5173

# 查看模拟邮件验证码
docker compose --profile app logs -f mail-worker
```

* 默认 profile 启动 PostgreSQL、Redis、RabbitMQ（均仅绑定 `127.0.0.1`）。`--profile judge` 加入执行器。`--profile app` 包含上述四项、一次性迁移、五个后端进程（含 `agent`）及 Nginx 前端容器 `web`。只在可信本地环境运行，go-judge 使用特权容器。
* `migrate` 等待 PostgreSQL 就绪，成功后退出（`Exited (0)` 属正常情况）。Core 等待迁移完成、Redis 和 RabbitMQ 就绪。API 和 judge-worker 等待 Core 与 go-judge 就绪，agent 等待 Core、Redis、RabbitMQ 与 go-judge 就绪，mail-worker 只依赖 RabbitMQ，web 等待 API 健康就绪。排查迁移失败用 `docker compose --profile app logs migrate`。
* Nginx 前端监听宿主机 `127.0.0.1:5173`（可用 `WEB_PORT` 调整），将 `/v1/` 反代至 `api:8000` 并为 `/v1/submissions/{id}/(events|diagnose)` 关闭响应缓冲与缓存。API 同时在宿主机回环地址提供 HTTP 8000、gRPC 9000。Core、Agent 和两个 Worker 不发布宿主机端口。API 与 Core 共享 `REDIS_ADDR=redis:6379`。
* API 探针检查 HTTP `/healthz` 和 gRPC Health，Core 检查 gRPC Health，`agent` 检查 gRPC `127.0.0.1:9002` 与 HTTP `127.0.0.1:8083/healthz`。`judge-worker` 与 `mail-worker` 通过容器内回环端口 `HEALTH_ADDR`（`127.0.0.1:8081` / `8082`）汇报 RabbitMQ 消费就绪状态。`go-judge` 检查 TCP 5051 并开启 `-auth-token`（默认 `leetgo-dev-judge-token`，可通过 `GO_JUDGE_TOKEN` 覆盖）与 `-tmp-fs-param=size=64m,nr_inodes=4096`。`web` 检查 `http://127.0.0.1/healthz`。
* `agent` 的外部模型环境变量（`LLM_BASE_URL`、`LLM_API_KEY`、`LLM_MODEL`）均为可选：留空时服务正常启动，L1/L2/L4/L5 渐进式提示完全离线可用，WA 诊断、L3 实时提示、自动出题与 AC Hack 复核会返回明确的未配置提示，不影响正常刷题与判题。
* `.env.example` 列出本地参数（含 `JWT_SECRET`、`JUDGE_CONCURRENCY`、`GO_JUDGE_TOKEN`、`WEB_PORT`）。仓库与 Docker 构建上下文均忽略 `.env`。仅启动基础设施时无需 JWT 密钥。
* 停止用 `docker compose --profile app down`，保留 PostgreSQL 数据卷。切换到宿主机开发前先停止容器版后端，避免端口冲突和重复消费者。

### 在宿主机运行 Go 进程

环境要求：Go 1.27.3+、Docker Compose、Node.js ≥ 22.12 + `pnpm`（前端）。

### 1.1 启动基础设施

```bash
# 启动 PostgreSQL 18、Redis 8、RabbitMQ 4
docker compose up -d

# 如需代码试跑与正式判题，构建并启动 go-judge（默认监听 127.0.0.1:5051）
docker compose up -d --build go-judge
```

> PostgreSQL 18 官方镜像的数据卷挂载在 `/var/lib/postgresql`（见 [`docker-compose.yml`](../../docker-compose.yml)）。

### 1.2 配置环境变量

在启动后端各进程的 shell 中按需设置：

```bash
export DATABASE_SOURCE='postgres://postgres:postgres@127.0.0.1:5432/leetgo?sslmode=disable'
export REDIS_ADDR='127.0.0.1:6379'
export RABBITMQ_URL='amqp://leetgo:leetgo@127.0.0.1:5672/'
export JWT_SECRET="$(openssl rand -hex 32)"
```

`api` 和 `core` 的 `REDIS_ADDR` 必须指向同一 Redis 实例，供判题终态发布与订阅。

`go-judge` 可选环境变量（用于 `api` 与 `judge-worker` 进程）：

* `GO_JUDGE_ADDR`：执行器 gRPC 地址，默认 `127.0.0.1:5051`；
* `GO_JUDGE_TOKEN`：当执行器开启 `-auth-token` 时提供相同令牌；
* `GO_JUDGE_PYTHON`：沙箱内 Python 路径，默认 `/usr/bin/python3`。

`judge-worker` 额外可选环境变量：

* `CORE_ADDR`：`core` 内部 gRPC 地址，默认 `127.0.0.1:9001`；
* `JUDGE_CONCURRENCY`：并发判题槽位与 RabbitMQ prefetch 数量，默认 `2`。

### 1.3 启动后端进程

在各自终端中启动五个后端进程（`CORE_AUTO_MIGRATE=true` 仅用于本地开发自动执行迁移）：

```bash
CORE_AUTO_MIGRATE=true go run ./cmd/core -conf configs/core/config.yaml
AGENT_ADDR=127.0.0.1:9002 go run ./cmd/api -conf configs/api/config.yaml
go run ./cmd/judge-worker
go run ./cmd/mail-worker
go run ./cmd/agent
```

* `core` 默认监听 `127.0.0.1:9001`（内部 gRPC，唯一连 PostgreSQL）；
* `api` 默认监听 HTTP `:8000` / gRPC `:9000`；
* `agent` 默认监听内部 gRPC `127.0.0.1:9002` 与健康探针 `:8083`，按需配置 `LLM_BASE_URL` / `LLM_API_KEY` / `LLM_MODEL`（不配置也可启动，静态提示可用）；
* `judge-worker` 仅读取 `RABBITMQ_URL` 等环境变量（不连 PostgreSQL），消费 `judge.submit.normal` 与死信队列 `judge.dead`，并通过内部 gRPC 向 `core` 拉取任务与回写结果。早期队列升级见 [判题队列升级](#判题队列升级)；
* `mail-worker` 本地使用模拟发送器，等待约 10 秒后将验证码 JSON 打印到**自身标准输出**，不会发送真实邮件：

```json
{"event":"simulated_email_delivered","email":"user@example.com","purpose":"register","code":"<6 位验证码>"}
```

#### 判题队列升级

从早期无死信参数的队列升级时，已获 RabbitMQ 确认的任务有 `published_at`，删队后 Outbox 不会自动补投。

1. 暂停新提交，保留旧版 `core` 和 `judge-worker` 排空任务。
2. 停止旧版 `core` 和 `judge-worker`，在对应 RabbitMQ vhost 确认 `judge.submit.normal` 的 `messages_ready`、`messages_unacknowledged` 均为 `0`，并在业务库执行 `SELECT count(*) FROM submission WHERE state = 'queued';`，确认结果为 `0`。有积压时恢复旧版处理，等两边均排空再切换。
3. 删除已排空的旧队列，启动新版 `core` 和 `judge-worker` 建立新拓扑，再恢复接收提交。

如果旧队列已误删，在仍暂停提交且 `core`、`judge-worker` 全部停止的维护窗口，对业务库执行以下补投修复。新版 `core` 启动后会重新发布这些仍未完成的任务，终态提交不受影响。

```sql
UPDATE judge_job AS j
SET published_at = NULL
FROM submission AS s
WHERE s.id = j.submission_id
  AND s.state = 'queued'
  AND j.published_at IS NOT NULL;
```

### 1.4 导入示例题库（可选，可重复执行）

```bash
# 基础示例题库（29 题）或完整 Hot 100 双模式预置题库（100 题，含标程与 L1/L2/L4 提示）。
# 两者可共存且可重复执行，重复导入仅补新题，已有题目须通过管理后台改版。
psql "${DATABASE_SOURCE:-postgres://postgres:postgres@127.0.0.1:5432/leetgo?sslmode=disable}" \
  -v ON_ERROR_STOP=1 -f db/seed/problems.sql
psql "${DATABASE_SOURCE:-postgres://postgres:postgres@127.0.0.1:5432/leetgo?sslmode=disable}" \
  -v ON_ERROR_STOP=1 -f db/seed/hot100.sql
```

### 1.5 启动前端

```bash
cd web
pnpm install
pnpm dev
```

打开 <http://localhost:5173>，Vite 开发服务器会将 `/v1` 代理至 `http://127.0.0.1:8000`（更多前端命令见 [`web/README.md`](../../web/README.md)）。

---

## 2. 开发与代码生成命令

`go.mod` 固定了 Wire 版本，Buf 配置固定了 Protobuf 插件版本。首次配置安装固定版本 CLI：

```bash
make init       # 安装固定版本的 buf 与 sqlc
make api        # 生成 Protobuf API 绑定与 openapi.yaml
make config     # 生成内部配置 Protobuf 绑定
make generate   # 运行 sqlc + Wire + go mod tidy
make all        # 依次执行 api / config / generate
make build      # 构建全部二进制到 bin/
```

---

## 3. 测试命令

### 持续集成

[CI 工作流](../../.github/workflows/ci.yml) 在 PR、推送到 `main` 或手动触发时运行。同一 PR 或分支有新运行时取消旧运行。四组任务并行执行，只需要仓库读取权限。

| 任务 | 检查范围 |
|---|---|
| Go | 按 `go.mod` 安装 Go，运行 `go test -race ./...`、`make build` 和 Compose `app` 配置校验 |
| 集成测试 | 使用临时 PostgreSQL 18、Redis 8 和 RabbitMQ 4。判题相关测试会清理队列，RabbitMQ 测试包用 `-p 1` 串行执行 |
| 契约与生成物 | `make init` 安装固定版本工具，运行 `buf lint`、`buf breaking` 和 `make all`，检查已跟踪文件差异及未提交的新文件 |
| Web | Node.js 24 和 `web/package.json` 指定的 pnpm，按锁文件安装，依次执行 typecheck、test、lint、build |

PR 的兼容性基线是目标分支的提交，推送到 `main` 时对比推送前的提交。首次推送、手动运行或基线尚未引入 Buf 时跳过兼容性比较，其他检查照常运行。现有协议的命名例外在 `buf.yaml` 中按文件和规则列出。

CI 不启动特权 go-judge 容器，也不执行端到端测试。需要验证真实沙箱时单独运行 `make test-judge`。

### 后端测试

```bash
# 全部单元测试与核心判题并发竞争检测
go test ./...
go test -race ./internal/judge ./internal/judgeworker

# PostgreSQL 集成测试（会创建并删除独立临时 schema）
make test-pg

# 真实 go-judge 沙箱回归自测集（需先启动 go-judge 容器）
make test-judge
```

可选的真实中间件 / 端到端集成测试（请使用一次性服务或独立 vhost）：

```bash
LEETGO_TEST_REDIS=127.0.0.1:6379 go test -race ./internal/auth/data

# 若与 `internal/judgeworker` 同指一个 RabbitMQ vhost，需加 -p 1 避免与 `submission/queue` 测试争抢 judge.dead
LEETGO_TEST_RABBITMQ='amqp://leetgo:leetgo@127.0.0.1:5672/' \
  go test -p 1 -race ./internal/mail ./internal/submission/queue ./internal/judgeworker

# 启动独立的模拟 mail-worker 并将其 stdout 重定向到日志文件，传入该文件绝对路径
LEETGO_TEST_API_HTTP=http://127.0.0.1:8000 LEETGO_TEST_API_GRPC=127.0.0.1:9000 \
  LEETGO_TEST_MAIL_LOG=/path/to/simulated-mail.log \
  go test -race ./internal/auth/service -run TestHTTPAndGRPCAuthFlow
```

### 前端检查

```bash
cd web
pnpm typecheck
pnpm test
pnpm lint
```

---

## 4. Docker 镜像构建与运行

根目录 [`Dockerfile`](../../Dockerfile) 使用 `make build` 构建五个进程（`api`、`core`、`judge-worker`、`mail-worker`、`agent`）和短时运行的 `healthcheck` 探针。Compose 用 `migrate` 构建本地共享镜像，其他进程复用该镜像。单独构建镜像可运行 `docker build -t leetgo-backend:local .`。

### 独立迁移

部署前先备份数据库并确认可恢复。将 `DATABASE_SOURCE` 指向目标 PostgreSQL URL，用待部署版本的 Core 执行以下命令。

```bash
./bin/core -conf configs/core/config.yaml -migrate-only
```

此模式只执行内嵌迁移，不启动 gRPC、Redis 或 MQ 客户端，不读取 `CORE_AUTO_MIGRATE` 开关。没有待执行的迁移也会成功退出。退出码非零时停止部署，检查迁移日志和数据库版本状态。成功后再用 `CORE_AUTO_MIGRATE=false` 启动服务。生产环境不要导入开发种子题。

---

## 5. 生产部署与安全隔离原则（参考目标）

> 以下为面向容器编排（如 Kubernetes）的参考隔离规范，随 M1–M3 逐步落地；进程职责详见 [`architecture.md`](../architecture.md)。

| 工作负载 | 伸缩依据 | 部署硬约束 |
|---|---|---|
| `api` | QPS / SSE 长连接数 | 公网接入层；无 DB 凭据与连接池；仅在 `trusted_proxies` 内信任 `X-Forwarded-For` |
| `core` | DB 读写吞吐 | **唯一允许连接 PostgreSQL 的进程**；多副本依靠 `FOR UPDATE SKIP LOCKED` 无冲突补投 Outbox |
| `judge-worker` | RabbitMQ 队列积压 | 无状态、无暴露端口、**不连 PostgreSQL**；通过内部 gRPC 向 `core` 拉任务与幂等回写终态 |
| `mail-worker` | 队列积压 | 接入真实 SMTP 后替换 `mail.Sender`，日志严禁打印验证码 |
| `go-judge`（正式判题池） | 判题 CPU 并发 | 特权运行，专用节点池 + taint；内核 ≥ 5.19；必开 `-no-fallback` `-auth-token` `-enable-grpc` `-file-timeout` |
| `go-judge`（试跑池） | 试跑并发 | 与正式判题池物理分离，避免高频试跑挤占正式判题算力 |
| `agent`（M3） | 并发会话 / 队列任务 | 无状态（会话存 Redis）；受配额与熔断保护，故障不影响刷题与判题 |

### 网络与凭据最小权限清单

* **PostgreSQL（5432）**：仅放行 `core`（及受控迁移 Job）入站；`api`、`judge-worker`、`mail-worker`、`agent` 全部禁止直连。
* **内部 gRPC（`core :9001`）**：永不暴露公网，仅放行 `api`、`judge-worker`、`agent`；跨主机部署必须启用 mTLS 或同等认证加密。
* **`go-judge`（5051）**：正式判题池仅放行 `judge-worker`（及 M3 `agent` 对拍），试跑池仅放行 `api`；执行器宿主机/容器**禁止出公网**，不挂云凭据。
* **公网出口控制**：仅 `agent`（外部 LLM API）与 `mail-worker`（SMTP）允许受控出公网；`core`、`judge-worker`、`go-judge` 全部无公网出口。
* **迁移与密钥**：生产严格关闭 `CORE_AUTO_MIGRATE`，由独立迁移 Job 先备份后执行；`configs/` 禁止存放密钥，真实凭据经环境变量或密钥管理注入。
* **中间件与会话加固**：生产 RabbitMQ 至少 3 节点组成集群（quorum queue 才有节点容错）；Redis / RabbitMQ / PG 启用认证与 TLS；浏览器端进入生产前将刷新令牌迁移至 HttpOnly Cookie 并补齐 CSRF 防护。
