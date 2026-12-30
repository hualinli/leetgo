# 仓库开发规范

- 本项目为 Go 1.27 + Kratos v3 后端，proto-first，依赖用 Wire 注入，`api/*/v1` 绑定由 `buf` 生成。
- 数据库为 PostgreSQL，访问层只用 sqlc + pgx，不用 ORM。
- 中间件为 Redis（验证码 / 会话 / 限流）与 RabbitMQ（邮件与判题任务）。新增任何需要独立部署或单独运维的组件之前先问，不要直接改。
- 用户代码只在 go-judge 沙箱里执行：`internal/` 下不出现 `os/exec`，业务进程不自己启动用户源码。
- 前端为 React 19 + Vite + TypeScript + TanStack Router/Query + Tailwind 4。已决：不做 SSR、不上 Next.js、不换路由库。

## 项目结构

五个 Go 进程（`api` / `core` / `judge-worker` / `mail-worker` / `agent`）+ 一个执行器（go-judge）+ 一个前端。

`internal/` 下有**两条平行的分层链**，外加提交的跨进程薄链路，不要混：

- `internal/{biz,data,service}` —— core 的领域层，唯一连 PostgreSQL。
- `internal/auth/{biz,data,service,gateway}` —— api 进程内的鉴权子系统，通过 `gateway` 用 gRPC 访问 core。
- `internal/submission/{gateway,queue,events}` —— 提交的跨进程薄链路：api 侧的 `gateway` 走内部 gRPC，core 侧的 `queue` 发布判题任务，`events` 用 Redis Pub/Sub 传递判题终态通知；提交数据仍在 `internal/{biz,data,service}`。

`internal/mail` 由 api（发布）与 mail-worker（消费）共用；`internal/judge` 由 api（试跑）、judge-worker（正式判题）与 agent（WA 对拍 / 自动出题验证）共用；`internal/submission/queue` 由 core（发布）与 judge-worker（共用拓扑与消息体）共用；`internal/agent/queue` 由 core（发布出题任务）与 agent（消费 `agent.authoring` 与死信队列）共用；`internal/submission/events` 由 core（发布终态通知）与 api（SSE 订阅）共用；`internal/conf` 与 `internal/server` 由 api 和 core 共用。

| 路径 | 内容 | 进程 |
|---|---|---|
| `api/agent/v1/` | AI 契约：`InternalAgentCoreService` / `InternalAuthoringService`（core 内部提供）、`AgentService`（agent 内部 WA 诊断与渐进式提示，**永不出网**）、公开 `HintService`（`/v1/problems/{slug}/hints`）与管理员 `AuthoringService`（`/v1/admin/authoring/jobs`） | core、agent、api |
| `api/auth/v1/` | 公开鉴权契约：验证码、注册、登录、刷新、登出、账户资料、改密、管理员权限检查 | api |
| `api/problem/v1/` | 公开题库契约：`ProblemService`（列表 / 详情 / 管理员发布、更新、下架）、`RunService`（试跑） | core 实现 `ProblemService`，api 同时注册两者 |
| `api/submission/v1/` | 公开提交契约（创建 / 查询）与内部 `InternalSubmissionService`（core 提供，api 与 judge-worker 调用） | core 实现内部服务，api 注册公开服务 |
| `api/user/v1/` | 内部用户契约：用户读写与凭据版本，**永不出网** | core 提供，api 的 `auth/gateway` 调用 |
| `cmd/agent/` | 内部 AI 诊断进程（gRPC `:9002` + HTTP `/healthz`），无配置文件，只读环境变量（不连 PostgreSQL） | agent |
| `cmd/api/` | 公开进程（HTTP `:8000` / gRPC `:9000`）。`wire.go` 只做装配，构造函数在 `providers.go` | api |
| `cmd/core/` | 内部进程（gRPC `:9001`），唯一连 PostgreSQL 的进程，并发布判题任务 | core |
| `cmd/judge-worker/` | MQ 判题消费进程，无配置文件，只读环境变量（不连 PostgreSQL） | judge-worker |
| `cmd/mail-worker/` | MQ 消费进程，无配置文件，只读 `RABBITMQ_URL` | mail-worker |
| `internal/biz/` | DO、用例、仓储接口、typed errors（user / problem / submission / agent） | core |
| `internal/data/` | sqlc + pgx 仓储实现；`Data` 持有连接池并执行迁移 | core |
| `internal/data/sqlc/` | 生成物（DO NOT EDIT），源自 `db/queries/*.sql` | core |
| `internal/service/` | `user.v1` / `problem.v1` / `submission.v1` / `agent.v1` 的 gRPC 实现（DTO ↔ DO） | core |
| `internal/agent/` | WA 诊断 Eino `ChatModelAgent` 编排、L1～L5 渐进式提示确定性 FSM 与 L3 防剧透护栏、题目输入校验、Redis 每日配额与 `compare_case` 沙箱对拍工具 | agent |
| `internal/agent/authoring/` | 自动化出题 Eino `compose.Graph` 流水线（S1 契约 → S2 双解 → S3 混合用例与沙箱生成器 → S4 双解对拍 → S6 独立盲解 + 回环修复）与 MQ Worker | agent |
| `internal/agent/queue/` | 出题任务 RabbitMQ 发布、Outbox 补投、拓扑声明与消费者（`agent.authoring` + `agent.authoring.dead`） | core（发布）、agent（消费） |
| `internal/agent/gateway/` | `Diagnoser`（登录用户 WA 诊断 SSE 代理）、`Hints`（渐进式提示公开网关）与 `Authoring`（管理员 AI 出题公开网关，校验 admin 后转发至 core） | api |
| `internal/auth/biz/` | 鉴权用例与端口接口（`Users` / `Sessions` / `Tokens` / `Mailer`）、typed errors | api |
| `internal/auth/data/` | `Sessions`（Redis 会话与轮换记录）、`Tokens`（JWT 签发与校验） | api |
| `internal/auth/service/` | `auth.v1` 实现；`problem/gateway` 与 `submission/gateway` 也用它校验身份 | api |
| `internal/auth/gateway/` | 用 gRPC 调 core，实现 `biz.Users` | api |
| `internal/problem/gateway/` | `Problems`（`problem.v1` 透传与管理员权限校验）、`Runs`（试跑编排）、`RunLimiter`（Redis 限流） | api |
| `internal/submission/gateway/` | `Submissions`：校验登录用户后调用 core 的 `InternalSubmissionService`；提交限流与防重（Redis Lua）；`SubmissionEvents`：判题终态 SSE 端点 | api |
| `internal/submission/queue/` | 判题任务发布、补投与 RabbitMQ 拓扑声明 | core（发布）、judge-worker（共用拓扑） |
| `internal/submission/events/` | 判题终态的 Redis Pub/Sub 发布与按提交订阅 | core（发布）、api（SSE 订阅） |
| `internal/judge/` | go-judge gRPC 客户端、Python / Go 运行、正式判题与可复用编译会话。`judgepb/` 是 go-judge 的 proto 副本，不是自家契约 | api（试跑）、judge-worker（正式判题）、agent（WA 对拍） |
| `internal/judgeworker/` | 判题消费编排、按版本只读 LRU 用例缓存与优雅停机，只调 core 内部 gRPC 与 `internal/judge` | judge-worker |
| `internal/mail/` | RabbitMQ 发布者、消费者与模拟发送器 | api（发布）、mail-worker（消费） |
| `internal/server/` | 三个 server 构造函数；`officialjson.go` 注册官方 JSON 编解码器；`bodylimit.go` 限制请求体 | core、api |
| `internal/conf/` | 配置 proto 与生成绑定（`make config`） | core、api |
| `configs/` | `api` 与 `core` 的 yaml；`judge-worker` 与 `mail-worker` 只用环境变量。禁止存放密钥 | api、core |
| `db/migrations/` | 版本化迁移，embed 进二进制，schema 唯一真源 | core（经 `internal/data`） |
| `db/queries/` | sqlc 的输入 | core |
| `db/seed/` | 可重复导入的题库种子 | 手工 |
| `docker/go-judge/` | 判题镜像 Dockerfile 与沙箱内编译脚本 `go-build.sh` | go-judge |
| `web/` | React 前端，只调 `/v1`，详见 `web/README.md` | 浏览器 |
| `docs/` | `architecture.md` 是目标态，不是现状 | 人 |


## 分层与依赖规则

三种模型在三层间流转。`biz` 定义 DO，`sqlc` 生成 PO，`service` 负责在传输边界转换并转发。

```text
   客户端 ──► DTO ──► service ──► DO ──► biz ──► DO ──► data ──► PO ──► 存储
                                         ▲                ▲
                                         │ 声明           │ 实现
                                         └─── 仓储接口 ────┘

   DTO  数据传输对象（Data Transfer Object）—— Proto 请求和响应。
   DO   领域对象（Domain Object）—— 纯 biz 模型，不依赖 Proto，也不含存储标签。
   PO   持久化对象（Persistent Object）—— `data` 内的 sqlc 生成结构，不出本层。
```

| 层 | 定义的模型 | 边界模型 | 禁止使用 |
| --- | --- | --- | --- |
| `service` | — | DTO ↔ DO | PO、存储客户端 |
| `biz` | DO | DO | DTO、PO、存储客户端 |
| `data` | PO | DO ↔ PO | DTO |

- `service` 导入 `api/...`（DTO）和 `biz`（DO），不得导入 `data`。
- `biz` 仅可为使用错误原因枚举而导入 `api/...`，不得导入 `service` 或 `data`。本层声明的仓储接口用于实现依赖倒置。
- `data` 导入 `biz` 以实现仓储接口，不得导入 `service` 或使用 DTO。
- 所有层之间的 Wire 装配只在 `cmd` 中进行。

依赖方向违背上述约定就属于分层缺陷，应调整设计以符合约定。

### 各层职责

**service（DTO ↔ DO）**

- `convert<Resource>` 将传入的 Proto 消息解析为 DO。返回时直接在处理方法里构造响应。响应类型以 Proto 声明为准，通常是资源本身（`return &v1.<Resource>{...}, nil`），也可能是集合封装（`*v1.<Resources>Set`）或删除操作的 `&emptypb.Empty{}`。内联构造让每个处理方法可以独立阅读。
- 嵌入 `Unimplemented<Resource>ServiceServer`。
- 局部更新使用 `fieldmask.Update`（`go.einride.tech/aip/fieldmask`）。列表分页目前是手写游标参数，未使用 AIP 的 `filtering` / `ordering` / `pagination`。
- 在服务边界校验请求参数，再委托用例处理。
- 返回 `biz` 错误。业务规则、存储访问和 PO 均由相应层负责。

**biz（只使用 DO）**

- 定义 DO（`type <Resource> struct`）、用例和仓储接口（`type <Resource>Repo interface`）。DO 不依赖 Proto，也不含存储标签。
- 使用 `errors.NotFound`、`errors.BadRequest` 和 API 错误原因枚举定义类型化错误。

**data（DO ↔ PO）**

- **仓储形式**：实现 `biz.<Resource>Repo`。构造函数返回接口，例如 `func New<Resource>Repo(d *Data) biz.<Resource>Repo`。
- **PO 与转换**：PO 就是 `sqlc` 生成的类型（如 `sqlc.User`），不手写、不出本层。读取用 `xToBiz` 转换（如 `userToBiz`），写入直接在仓储方法里构造 `sqlc.XxxParams`。
- **共享客户端**：`internal/data/data.go` 中的 `*Data` 持有长期使用的存储客户端。仓储通过 `*Data` 获取客户端。
- **查询**：筛选、排序、分页由仓储直接写进 `db/queries/*.sql`，`biz` 只传裸参数。
- **错误**：把驱动错误映射成 `biz` 的类型化错误，供上层统一处理。

**server**

- 创建 HTTP/gRPC 服务端、挂载中间件并注册服务。模型转换和业务逻辑由相应层负责。
- HTTP 服务使用官方 contrib JSON 编解码器 `contrib/encoding/json/v3`，在 `internal/server/officialjson.go` 中注册。它以 protobuf JSON 映射规则编码 protobuf 消息，公开媒体类型仍为 `application/json`。`application/protojson` 继续使用 Kratos 核心的 protojson 编解码器。保留 `TestJSONCodecUsesProtoJSON`，用来验证注册顺序，防止被 Kratos 核心的标准库 JSON 编解码器覆盖。

**web**

- `web/` 中的 React 应用仅通过公开 HTTP JSON API 调用鉴权、题库和提交服务。浏览器不得调用内部契约。
- 公开 HTTP API 采用 **protobuf JSON 映射（protojson）**。字段为 lowerCamelCase，时间戳为 RFC3339 格式，枚举使用名称。这些规则由官方 `contrib/encoding/json/v3` 编解码器提供。鉴权转换留在 `web/src/features/auth/wire.ts`，UI 模型使用 camelCase。
- 修改后在 `web/` 中运行 `pnpm typecheck`、`pnpm test` 和 `pnpm lint`。

### 新东西放在哪

按顺序判断：

1. 需要存表 → core：`internal/{biz,data,service}`
2. api 要用 core 的能力、且需要编排 → api：`internal/<子系统>/gateway`，实现 `biz` 里声明的端口接口
3. api 要用 core 的能力、纯转发 → api：`gateway` 直接实现对应 proto service，不加逻辑
4. 只在本进程内用 → api：`internal/<子系统>/{biz,data,service}`，不碰 core 的包
5. 要执行用户代码 → 没有这个选项，只走 `internal/judge`

装配写在 `cmd/<app>/wire.go`，构造函数放 `providers.go`；没有 `ProviderSet`。

判断不了就先问，不要自己发明一套结构。

### 分层测试

测试与被测代码同目录（`*_test.go`）。`biz`、`service` 用替身测试；`internal/data` 的测试连真实 PostgreSQL，用 `make test-pg`（会创建并删除独立 schema）。

## 代码生成与生成文件

`make api` 生成 proto 绑定与 OpenAPI，`make config` 生成配置绑定，`make generate` 跑 sqlc + Wire + `go mod tidy`，`make all` 是三者的组合。

禁止手工编辑生成物：`*.pb.go`、`*_http.pb.go`、`*_grpc.pb.go`、`internal/data/sqlc/*.go`、`wire_gen.go`。

改了 `.proto` 或 `db/queries/*.sql` 之后，先 `make all` 再提交；生成物与源文件放在同一个 commit。改完跑 `go test ./...`。

## 命名与错误原因

命名有两套，各自内部一致即可，**不要互相「纠正」**：

- core（一个包装多个资源，必须加前缀）：`<Resource>Repo`、`<Resource>Usecase`、`<Resource>Service`。
- api（一个包一个子系统，包名已表达归属）：端口接口按职责命名（`Users`、`Sessions`、`Tokens`、`Mailer`），实现按存储或传输命名（`Store`、`JWT`、`Users`）。

PO 转换统一叫 `xToBiz`（如 `userToBiz`）。

构造器：返回接口时不需要 `wire.Bind`（core 的仓储）；返回具体类型时必须显式 `wire.Bind`（api 的端口实现）。新增端口实现优先返回接口，除非调用方需要用具体类型的其他方法。

错误原因在 `api/<domain>/<version>/error_reason.proto` 声明，暴露风格也是两套：

- core：`Err<Resource><Cause>`，如 `ErrUserNotFound`。
- auth：`Err<Cause>`，如 `ErrNotFound`、`ErrLimited`、`ErrPasswordMismatch`。

原因字符串一律取 `error_reason.proto` 里的枚举，不新造。

## 提交与安全

- 使用 Conventional Commits，如 `feat:`、`fix:`、`refactor:`、`chore(deps):`、`docs:` 和 `test:`。重新生成的文件与其源文件一起提交。
- 提交尽量小，每次只包含一项可独立验证的改动。能独立运行的数据库迁移、API 和前端改动分开提交，完成并验证一步再做下一步。
- 每项改动完成并验证后，先向用户说明改动和验证结果，等用户 review 并明确同意提交后再执行 `git commit`。
- 禁止把真实凭据提交到 `configs/`。
- 每次提交前确保提交的版本可以运行，无论有没有 CI/CD。

## 编码守则

本节的通用规则与「项目结构」「分层与依赖规则」冲突时，以项目规则为准。

### 动手前

- 先说清会影响实现的关键假设，并区分哪些是事实、哪些是猜测。
- 先确认事实：数据形状、不变量，以及这段逻辑归哪个进程 / 哪个包。
- 需求有多种合理解读、或错误假设的代价很高时，先问清目标再动手。
- 有多种路线时把权衡说出来，不要自己挑一条静默推进。
- 修 bug 先复现或精确定位失败，再改行为；只治标时说明这是治标。
- 先把任务变成可验收的标准（预期行为、要跑的命令、要看的边界），再写代码。

### 改动的范围

- 只碰这次需求需要的文件和行，每一行都要能追溯到本次请求。
- 跟随周围的风格、命名和结构；现有模式不适配当前问题时不要照抄，说明原因。
- 不顺手重构、不重排格式、不「改进」无关代码。发现无关的死代码或问题，说出来，但不要动。
- 自己这次改动弄废弃的 import、变量、文件、测试，一并清掉。
- 走仓库已有的流程和工具（`make` / `pnpm` / `go test`），不引入仓库没在用的工具或流程。
- 方案明显比问题本身复杂时，先简化再继续。

### 写的代码

- 写满足需求的最小代码，不加投机性的功能、抽象或配置项。
- 不为猜测出来、几乎不会发生的竞态或边界加复杂度。确实要加，先说清会发生什么、概率多大、多写多少代码，同意了再做。
- 外部数据只在入口校验一次；往下传已确定类型的值，内部不再反复做防御性检查。
- 不提前抽只用一次的函数。只有会复用、包住了确实复杂的逻辑，或代表一个起得出名字的概念时才抽。
- 主流程只写正常路径，校验和细节放到它下面的小函数里。
- 注释简介易懂，用中文写。

### 验证

- 验证真实实现，不要把业务逻辑抄一份进测试，尽量少用 mock。
- 新行为要覆盖正常路径和相关的边界情况；在用户真正在意的那个边界上验证，不要只看代码。
- 多步任务保持一个短计划，并随手更新。
- 收尾跑当前最相关的检查；跑不了就明确说为什么没跑。
