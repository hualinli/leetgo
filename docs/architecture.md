# LeetGo 系统架构

> 状态：定稿 v1.15 · 范围：服务拓扑、技术栈、公开契约、判题链路、消息拓扑、沙箱、出题流水线、提示系统、数据模型、部署、里程碑
> v1.15 变更：主库切换到 PostgreSQL，更新全栈稳定版基线，并按新版 Kratos、RabbitMQ 和 go-judge 的实际接口修订相关契约。
> 本文是**实施基线**，不是评审意见。文中所有"必须/MUST"项都是不变量，改动需走 ADR。

---

## 0. 系统定位与不变量

### 0.1 平台目的（所有取舍的第一性依据）

> **LeetGo 是一个算法练习教练，不是裁判。**
> 判题存在的意义是"让你知道自己卡在哪"，而不是"给你一个分数"。平台的成功标准是用户**学会**，不是用户被**筛掉**。

三个直接推论，后面所有设计都从这里长出来：

| # | 推论 | 具体后果 |
|---|---|---|
| D1 | **判题是手段，反馈才是产品** | 每次失败必须返回**完整可复现的失败用例**（input / 你的输出 / 期望输出）；判题结果页的价值在于"下一句提示"，不是那个红色 WA |
| D2 | **提示是教学，不是作弊** | 提示使用不排名、不打污点、不进公开档案；只用于改进提示质量与学习路径 |
| D3 | **用例的价值在覆盖面，不在保密性** | 失败用例会展示给用户，所以保密性根本不构成质量来源；用例强度必须由 §5.3 的变异测试**证明**，而不是"藏起来" |

**北极星指标（不是 AC 率）**

| 指标 | 定义 | 为什么是它 |
|---|---|---|
| **独立完成率** | 未使用 L4/L5 就 AC 的提交占比 | 直接度量"学会"，且无法靠抄答案刷高 |
| **提示有效性** | 使用 L3 后 30 分钟内转为 AC 的比例 | 度量"反馈是否真的帮上忙" |
| **平均提示深度** | 每题平均触达的提示级别 | 过高说明题太难或提示太弱，是题库调优信号 |
| 7 日留存解题 | 7 天后仍回来并解出同类题 | 真正的学习效果 |

> AC 率是**滞后指标**，且会被"看答案后重交"污染，因此不作北极星指标。

### 0.2 核心能力（由目的派生）

1. **题源自造**：不爬取，靠"可执行契约 + 三方参考实现对拍"生产题库。
2. **对抗式找 bug**：AST 摘要 + LLM 触发条件 + 确定性生成器，定制 corner case——**语气是"这里有个你可能没想到的边界"，不是"抓到你错了"**。
3. **渐进式提示**：5 级 FSM，绝大多数内容出题时预计算，per-user 只做定位。
4. **复杂度剖面**：LLM 预测 vs 沙箱实测，曲线拟合对比。
5. **学习计划与复习调度**：按 skill 而非按题追踪掌握度，规则化排期（§12）。

### 0.3 不变量（违反即架构事故）

| # | 不变量 | 理由 |
|---|---|---|
| I1 | 用户代码**只在** `judge-worker` 的沙箱内执行 | 唯一执行不可信代码的地方 |
| I2 | 判题裁决**只来自** `Verifier`；LLM 可提假设，但假设必须转化为一次真实执行才成为裁决（§7.2） | 可复现、可申诉、可定位 |
| I3 | 公开 API 只用 **unary + server-streaming**，不用 bidi/client-streaming | 保证 gRPC 与 HTTP/SSE 语义严格等价 |
| I4 | `problem_version` **不可变** | 判题结果可追溯；提示内容可版本化 |
| I5 | `agent` 会话状态**只存 Redis**，进程内无状态 | 多副本 + 滚动发布不丢会话 |
| I6 | 所有 LLM 调用落 `llm_call` 表 | 成本归因 + 回归分析 |
| I7 | 客户端只可见 `leetgo.api.v1`；`internal.*` 永不出网 | 公开 proto 是永久 ABI |
| I8 | 提交按 `(user, problem, code_hash)` **幂等** | 防抖、省钱、防重复判题 |
| I9 | 提示内容按 `(problem_version, approach_bucket, level)` 预生成 | 单位成本 O(题目) 而非 O(请求) |
| I10 | 任何"你的代码失败"的展示**必须绑定真实执行记录** | 一次误报 = 信任归零 |
| I11 | RabbitMQ 只做**工作队列**，Redis pub/sub 只做**事件扇出**，两者不可互换 | 角色混用分别导致丢任务与连接爆炸 |
| I12 | 所有 MQ 消费者**必须幂等**（先提交 DB 再 ack） | 至少一次投递是 RabbitMQ 的默认语义 |
| I13 | schema **只能有一个真源**（`db/migrations/` 的版本化 SQL）；任何 ORM/代码生成器都不得反向定义 schema；**生产禁止 `auto_migrate`** | 两套真源必然漂移，且会破坏 I4 的不可变性 |
| I14 | 每次 `WA` **必须**返回首个失败用例的完整输入/期望/实际 | D1；教学平台的反馈义务，不是可选项 |
| I15 | 提示使用记录**只用于改进提示与学习计划**（内部），不得进入任何排名、评分或公开档案 | D2；否则用户会为了面子拒绝用提示，平台就失去了价值 |

---

## 1. 服务拓扑

4 个运行时服务 + 1 个离线 CLI。全部 Go，业务服务使用 Kratos v3。

```
                         ┌────────────────────────────────────┐
   浏览器 SPA ──HTTP/SSE─▶│  api :8000/:9000  (BFF)            │
   任意客户端 ──gRPC──────▶│  公开契约 leetgo.api.v1             │
                         │  auth / ratelimit / 聚合 / 推送      │
                         └───────────────┬────────────────────┘
                                         │ gRPC (internal.*)
        ┌────────────────────────────────┼────────────────────────────────┐
        ▼                                ▼                                ▼
┌───────────────┐              ┌──────────────────┐            ┌──────────────────┐
│ core :9001    │              │ judge :9002      │            │ agent :9003      │
│ user/problem/ │              │ 调度 + 状态机     │            │ 提示 FSM          │
│ submission    │              │ 入队/重试/DLQ     │            │ 对抗用例          │
└───────┬───────┘              └────────┬─────────┘            │ 复杂度剖面        │
        │                               │ RabbitMQ          │ 苏格拉底对话      │
        │                               │ (quorum queue)      │                   │
        │                               ▼                     └────────┬─────────┘
        │                      ┌──────────────────┐                     │
        │                      │ judge-worker ×N  │                     │
        │                      │ go-judge / cgroup │                     │
        │                      └──────────────────┘                     │
        ▼                               ▼                              ▼
     PostgreSQL                     PostgreSQL（结果）              Redis（会话）
                                     Redis(事件扇出)                  LLM API
```

### 1.1 职责与伸缩特征

| 服务 | 职责 | 对外 | 伸缩依据 | 资源画像 |
|---|---|---|---|---|
| `api` | 鉴权、限流、参数整形、聚合、SSE 推送 | 公开 | QPS | 无状态 / CPU 轻 / P99 < 100ms |
| `core` | 用户、题目、提交记录、读模型 | 内部 gRPC | QPS | 无状态 / IO 密集 |
| `judge` | 提交状态机、重判/重试管理、内部查询 API | 内部 gRPC | QPS | 无状态 / CPU 轻 |
| `judge-worker` | **直接消费队列**、调用 go-judge、比对、**上报** verdict | RabbitMQ（消费）| 队列积压 | 轻（重活在 go-judge） |
| `agent` | 提示生成、对抗分析、复杂度剖面、对话 | 内部 gRPC + RabbitMQ | 并发会话数 | IO 密集（等 LLM），受配额约束 |
| `authoring` | 离线出题流水线（CLI） | 无 | 人工触发 | 批量 LLM + 沙箱 |

> `judge` 与 `judge-worker` **同仓不同 binary**。worker **直接消费队列**、不走集中调度器——因为 go-judge 是每节点一个 DaemonSet，worker 就近调用即可，集中调度反而多一跳且更难做节点亲和。worker 不对外暴露任何端口。

### 1.2 为什么不拆更细

`user` / `problem` / `submission` 各自独立会引入跨服务事务与大量 protobuf 样板，收益为零（读多写少、同库）。合并为 `core`，内部按 biz 包隔离：

```
core/internal/biz/{user,problem,submission}/
core/internal/data/{user,problem,submission}/
```

只有 `judge-worker` 的**物理隔离需求**（执行不可信代码）和 `agent` 的**外部 API 依赖与配额**是硬性拆分理由。

### 1.3 技术栈

**版本策略**。技术栈、构建工具、代码生成器和部署组件统一从上游最新稳定发布选型。下表记录 2026-11-09 核对的主要版本。实现和升级时重新解析稳定版，提交依赖锁文件与工具版本，镜像在开发、CI 和部署中使用解析后的版本和 digest。判题工具链随执行镜像固定，升级后重新跑裁决自测与时限标定，历史执行记录保留原镜像 digest。

选型原则是优先投入可验证性工具和 LLM 工程化，每个组件都要解决明确的工程问题。

| 层 | 选型 | 它防住了什么 |
|---|---|---|
| 语言 | [Go 1.27.3](https://go.dev/dl/)；判题同时支持 [CPython 3.15.2](https://www.python.org/downloads/release/python-3152/) | 手写日志与集合工具类 |
| 框架 | [Kratos v3.0.0](https://github.com/go-kratos/kratos/releases/tag/v3.0.0)（proto-first，HTTP/gRPC，HTTP server-streaming 使用 SSE） | 两套服务端代码漂移 |
| Agent | eino（Graph/Chain + callback → OTel） | 手写编排与不可观测的 prompt 链 |
| MQ | [RabbitMQ 4.4.0](https://github.com/rabbitmq/rabbitmq-server/releases/tag/v4.4.0)（quorum queue、原生延迟重投、DLX、publisher confirm） | 丢消息、重试无上限、无死信 |
| MQ 客户端 | `amqp091-go`（官方） | 第三方封装掩盖 ack 语义 |
| DB | [PostgreSQL 18.6](https://www.postgresql.org/docs/18/release-18-6.html) | 事务、约束、JSONB |
| DB 访问 | [sqlc v1.31.1](https://github.com/sqlc-dev/sqlc/releases/tag/v1.31.1) + [pgx v5.12.0](https://github.com/jackc/pgx/releases/tag/v5.12.0)（见 §8.3） | ORM 隐式查询、N+1、零值更新 |
| 迁移 | [golang-migrate v4.20.1](https://github.com/golang-migrate/migrate/releases/tag/v4.20.1)（`embed.FS`；Atlas 仅作可选 lint，见 §8.4） | 手工改库、schema 漂移 |
| 缓存/会话 | [Redis 8.10.3](https://github.com/redis/redis/releases/tag/8.10.3)（go-redis） | — |
| Proto 工具链 | **buf**（lint + `buf breaking` 门禁）+ **protovalidate**（CEL 校验） | 破坏性 proto 变更、手写 validator |
| 可观测 | OTel SDK + Prometheus + Grafana + Tempo + Loki | 跨服务无法定位 |
| 执行器 | [go-judge v1.14.0](https://github.com/criyle/go-judge/releases/tag/v1.14.0)（gRPC，cgroup v2 + seccomp） | 自研沙箱的逃逸风险与计量偏差 |
| 集成测试 | **testcontainers-go**（真起 RabbitMQ/PostgreSQL/Redis） | mock 与真实语义不一致 |
| 静态检查 | golangci-lint + `go test -race` | 数据竞争（判题并发极多） |
| 前端 | [Next.js 16.4.5](https://github.com/vercel/next.js/releases/tag/v16.4.5) App Router + TanStack Query + Tailwind CSS + shadcn/ui | 手写请求状态与样式体系 |
| 客户端 | **不在本架构范围**；Go 技术栈，一个公开契约生成所有 client | 客户端与后端契约漂移 |
| 本地开发 | docker compose + Taskfile | 环境不一致 |

**明确拒绝的"先进"**：Kafka（判题是任务队列不是流平台，RabbitMQ 的路由与 ack 更合适）、服务网格（4 个服务不需要）、CQRS/Event Sourcing（`judge_event` 已够用）、bidi streaming（违反 I3）、任何 LLM 裁决（违反 I2）。

---

## 2. 公开契约

### 2.1 分层

```
api/proto/
├── leetgo/api/v1/          ← 公开，客户端可见
│   ├── problem.proto
│   ├── submission.proto
│   ├── hint.proto
│   ├── agent.proto
│   ├── auth.proto
│   └── common.proto        ← ErrorReason / 分页 / 时间
└── leetgo/internal/v1/     ← 内部，仅集群内
    ├── core.proto
    ├── judge.proto
    └── agent.proto
```

`api` 服务同时注册 Kratos v3 生成的 HTTP `:8000` 与 gRPC `:9000` 适配层，共用同一业务实现。带 HTTP 注解的 server-streaming RPC 由生成器注册为 SSE 路由。Kratos runtime 与 `protoc-gen-go-http` 使用兼容的 v3 工具链，CI 验证流式路由、鉴权、终态和断线回放。 [Kratos v3 HTTP 生成模板](https://github.com/go-kratos/kratos/blob/v3.0.0/cmd/protoc-gen-go-http/httpTemplate.tpl#L73-L101)

### 2.2 传输适配规则

| 能力 | HTTP | gRPC | 备注 |
|---|---|---|---|
| CRUD / 查询 | ✅ | ✅ | 双栈 |
| 判题事件订阅 | SSE | server-stream | 同一 `SubmissionEvent` 消息 |
| 提示流 | SSE | server-stream | 同一 `HintChunk` 消息 |
| Agent 对话 | POST + SSE 响应流 | server-stream | **不用 bidi**（I3） |
| 代码/用例上传 | ✅ multipart | ❌ | 明确例外，走 `api.v1.Upload` |
| OAuth 回调 | ✅ | ❌ | 浏览器跳转是 HTTP 语义 |
| 内部互调 | ❌ | ✅ | `internal.*` |

HTTP 生成器显式配置 `omitempty=true`，只为带 `google.api.http` 注解的方法生成路由。

### 2.3 关键 proto 片段

**Run 与 Submit 是两个动作，两条链路**（教学模型的基础，见 §3.6）

```proto
// leetgo/api/v1/submission.proto
service SubmissionService {
  // Run：只跑题面样例 + 用户自定义输入，秒级返回，可反复调用
  rpc Run(RunRequest) returns (RunResponse) {
    option (google.api.http) = { post: "/v1/runs" body: "*" };
  }
  // Submit：全量判定，失败时返回首个失败用例的完整内容（I14）
  rpc Submit(SubmitRequest) returns (SubmitResponse) {
    option (google.api.http) = { post: "/v1/submissions" body: "*" };
  }
  rpc GetSubmission(GetSubmissionRequest) returns (Submission) {
    option (google.api.http) = { get: "/v1/submissions/{id}" };
  }
  // 冷启动后补订阅；从头重放已发生的事件
  rpc WatchSubmission(WatchSubmissionRequest) returns (stream SubmissionEvent) {
    option (google.api.http) = { get: "/v1/submissions/{id}/events" };
  }
}

message RunRequest {
  string problem_id = 1;
  string lang       = 2;   // go | python
  string code       = 3;
  // 空 = 只跑题面样例；非空 = 跑用户自定义输入
  repeated string custom_inputs = 4;
}

message RunResponse {
  repeated RunCaseResult cases  = 1;  // 每个用例的输入/输出/耗时/是否通过
  CompileError           compile = 2;
}

message SubmitRequest {
  string problem_id         = 1;
  string lang               = 2;
  string code               = 3;
  string client_submission_id = 4; // 客户端幂等键
}

// I14：WA 时必须填充
message FailedCase {
  string input       = 1;   // 完整输入（不脱敏）
  string expected    = 2;
  string actual      = 3;
  string stderr      = 4;
  int32  ordinal     = 5;   // 第几组（不暴露总数，避免用户推算用例规模）
}

message SubmissionEvent {
  string submission_id = 1;
  Kind   kind          = 2;  // QUEUED | COMPILING | RUNNING | VERDICT | DEEPCHECK
  int32  case_index    = 3;
  int32  case_total    = 4;
  Verdict verdict      = 5;
  int64  time_ms       = 6;
  int64  memory_kb     = 7;
  DeepCheck deep_check = 8;  // 异步增强结果
  int64  seq           = 9;  // 单调递增，用于断线重连去重
  FailedCase failed_case = 10;
}
```

```proto
// leetgo/api/v1/hint.proto
service HintService {
  rpc GetHintState(GetHintStateRequest) returns (HintState) {
    option (google.api.http) = { get: "/v1/problems/{problem_id}/hint-state" };
  }
  rpc RequestHint(RequestHintRequest) returns (stream HintChunk) {
    option (google.api.http) = { post: "/v1/problems/{problem_id}/hints" body: "*" };
  }
  rpc Converse(ConverseRequest) returns (stream HintChunk) {
    option (google.api.http) = { post: "/v1/hint-sessions/{session_id}/turns" body: "*" };
  }
}
```

### 2.4 错误模型

单一枚举，两处映射，测试锁死：

```proto
enum ErrorReason {
  ERROR_REASON_UNSPECIFIED   = 0;
  VALIDATION_FAILED          = 1;  // 400 / InvalidArgument
  UNAUTHENTICATED            = 2;  // 401
  PERMISSION_DENIED          = 3;  // 403
  NOT_FOUND                  = 4;  // 404
  CONFLICT                   = 5;  // 409
  RATE_LIMITED               = 6;  // 429
  QUOTA_EXCEEDED             = 7;  // 429
  SANDBOX_UNAVAILABLE        = 8;  // 503
  DEPENDENCY_FAILED          = 9;  // 502
  INTERNAL                   = 10; // 500
}
```

- gRPC：`status.Error(codes.X, ...)`，details 带 `ErrorReason`。
- HTTP：`khttp` encoder 按上表映射，响应体 `{"code": "...", "message": "...", "reason": "RATE_LIMITED"}`。

### 2.5 版本演进纪律

- 字段号只增不复用；删除必须 `reserved`。
- 服务端必须容忍老客户端缺字段（禁止必填校验新增字段）。
- 新增能力通过 `GetServerCapabilities` 返回 feature flags，老客户端据此降级。
- 弃用流程：标注 deprecated → 保留 ≥ 6 个月 → 移除。

---

### 2.6 编辑器能力的边界

**代码高亮、补全、语法诊断都不经过判题链路。** 这是两条互不相干的路径，容易在设计初期被错误地耦合。

| 能力 | 延迟要求 | 正确位置 | 绝不能放 |
|---|---|---|---|
| 高亮 / 括号匹配 / 缩进 | < 16ms | 浏览器（Lezer / tree-sitter WASM） | 服务端 |
| 语法诊断（未闭合、缩进错） | < 100ms | 浏览器，本地解析 | 判题机 |
| 语义补全（类型、成员） | < 50ms | 浏览器本地符号表；重方案才有 LSP 网关 | 判题机 |
| **提交前的静态检查**（§7.1 的 AST 摘要） | 秒级 | `agent` 服务（提交后异步） | 前端 |
| **AI 提示 / 苏格拉底** | 秒级 | `agent` 服务 | 判题机 |

原因很直接：

1. **判题机不在请求路径里**（I1）。它是隔离的、无出网的、按任务执行的，不持有任何用户会话上下文。
2. **补全的延迟量级和判题差两个数量级**。补全是 < 50ms 的交互，判题是秒级任务——把两者放进同一条链路，只会两边都做不好。
3. **AST 有两种，别混为一谈**：编辑器要的是**增量、容错、实时的语法树**（tree-sitter 系）；`agent` 要的是**一次性、可离线、用于找 bug 的语义摘要**（`go/ast`、`python ast`）。它们的产者、消费者、性能要求都不同。

**v1 的建议：不做补全。** 只做高亮 + 缩进 + 括号匹配（编辑器组件自带）。理由：

- 算法题代码量在 20~50 行，补全的边际价值远低于工程代码；
- 强补全（`gopls` / `pyright`）需要为每个会话维持语言服务进程，运维成本高、收益低；
- 用户真正的痛点是"我的代码为什么错"，那是 §6 提示系统的职责，不是编辑器补全的职责。

若以后要做，优先选**浏览器内 tree-sitter WASM**（零网络往返、可离线、无状态），而不是后端 LSP 网关。

---

## 3. 判题主链路

### 3.1 时序

```
client            api           core        RabbitMQ      judge       worker
  │ Submit ───────▶│             │             │            │           │
  │                │ 幂等查 ─────▶│             │            │           │
  │                │ 写 queued ──▶│             │            │           │
  │                │ publish judge.submit ────▶│            │           │
  │◀─ 202 {id} ────│             │             │            │           │
  │ SSE 订阅 ──────▶│             │             │            │           │
  │                │ 订阅 redis 频道 ──────────┼───────────▶│           │
  │                │             │             │ consume ──▶│（直接消费）│
  │                │             │             │            │           │ compile
  │                │             │             │            │           │ run cases
  │                │             │             │◀─ judge.result ────────│
  │                │             │◀─ 落库+事件 ─│            │           │
  │◀─ VERDICT ─────│◀─ redis pubsub ───────────│            │           │
  │                │             │             │            │           │
  │                │  若非 AC → publish agent.deepcheck ───▶ agent        │
  │◀─ DEEPCHECK ───│◀──────────────────────── agent 流式回调 ────────────│
```

> **写入权归属（S4 已决）**：`judge-worker` **不直接写 `submission` / `judge_event`**。它汇总 verdict 后发布 `judge.result`，由 `core` 消费并落库，再发 Redis 扇出。理由：终态唯一性（I12）、`problem_version` 冻结（I4）这些不变量属于 `core` 的 biz 层，落库点必须和不变量的所有者是同一个进程。worker 只负责执行与上报，不持有业务写权。唯一例外是 `judge_job` 的租约与 `attempts` 计数——它是**调度簿记表**，不是业务表，因此 `judge-worker` 仍然需要 PostgreSQL 连接。

> **两条通道分工，不要混用**：
> RabbitMQ = **工作队列**（有 ack / 重投 / DLX / 限流），承载"必须被执行一次"的任务。
> Redis pub/sub = **事件扇出**（fire-and-forget），承载"多个 api 副本都要收到"的实时推送。
> 用 Redis 做工作队列会丢任务；用 RabbitMQ 做浏览器扇出会产生大量短命临时队列。

### 3.2 阶段与状态

`submission.state`：`queued → compiling → running → judged`（终态）｜ `failed`（系统错误）

每个阶段写 `judge_event`（append-only），SSE 从事件表回放 + Redis pub/sub 增量，天然支持断线重连（`seq` 去重）。

### 3.3 判题执行顺序

1. **编译**（Go: `go build`；Python: `py_compile`），超时 15s，失败即 `CE`。
2. **样例用例**：必过，失败立即返回 `WA`（快反馈，省算力）。
3. **隐藏用例**：按权重顺序跑，失败即停。
4. **边界用例**：空/单元素/全相同/极值。
5. **裁决**：全部通过 → `AC`；否则按失败类型出 `WA / TLE / MLE / RE`。
6. **异步深度检查**（仅非 AC 或用户主动触发）：对抗用例 + 复杂度剖面，独立事件推送。

> `Run` 只走第 1~2 步（编译 + 样例/自定义输入），不进第 3~6 步。

### 3.4 消息拓扑（RabbitMQ quorum queue）

```
exchange  leetgo.judge  (direct, durable)
  ├─ rk judge.submit.high    → q judge.submit.high     (quorum)
  ├─ rk judge.submit.normal  → q judge.submit.normal   (quorum)
  └─ rk judge.run            → q judge.run             (quorum, max-length=5000)

exchange  leetgo.agent  (direct, durable)
  ├─ rk agent.deepcheck      → q agent.deepcheck       (quorum)
  └─ rk agent.profile        → q agent.profile         (quorum)

exchange  leetgo.result (direct, durable)
  └─ rk judge.result         → q judge.result          (quorum)

exchange  leetgo.dlx    (direct, durable)
  ├─ rk dead.judge           → q judge.dead           (quorum)
  └─ rk dead.agent           → q agent.dead           (quorum)
```

队列消费者归属：`q judge.submit.*` / `q judge.run` 只由 `judge-worker` 消费（`judge.run` 独立 worker 池）；`q judge.result` **只由 `core` 消费**，是 `submission` / `judge_event` 的唯一写入点，也是 `judge_job.state` 状态迁移的唯一写入者（`judge_job` 的租约与 `attempts` 计入由 worker 写，见表下说明）；`q judge.dead` 由运维消费者处理。

**`judge.result` 只做信封，不装大载荷**（与 A6 同一条原则）：消息体带 `submission_id` / `judge_job_id` / verdict / 计时 / 用例序号，**≤ 2KB**。失败用例的 `input` / `actual` / `stderr` 可能上百 KB（§B3），由 worker 先写入对象存储，消息里只回传 `failed_case_ref`；`core` 把该 ref 落进 `judge_event.payload`。这样移动写入权不会把消息体撞成 PostgreSQL 的替代品。

Submit 与 Agent 源队列用 policy 设置 `delayed-retry-type=failed`、`delayed-retry-min=5000`、`delayed-retry-max=30000`（毫秒）、`delivery-limit=3`。按来源设置 `dead-letter-exchange=leetgo.dlx` 和 `dead-letter-routing-key=dead.judge` 或 `dead.agent`，并设置 `dead-letter-strategy=at-least-once`、`overflow=reject-publish`。Run 队列也配置 `overflow=reject-publish`。消息 TTL 取请求的剩余预算，客户端按自身截止时间结束等待。

| 项 | 约定 | 原因 |
|---|---|---|
| ack 时机（worker） | 汇总完 verdict 后**必须等 `judge.result` 的 publisher confirm 返回再 ack `judge.submit`**；confirm 失败或超时则 `basic.reject(requeue=true)`，靠 `judge_job.state='done'` 短路重跑 | worker 不写库，所以不能靠 DB 事务保证「只提交一次」；确认点前移到发布 |
| ack 时机（core） | 消费 `judge.result` 后**先提交 PostgreSQL 事务（终态 + `judge_event` + `judge_job.state='done'`），再 ack**；已完成的 `judge_job` 直接 ack 短路 | I12 的落点在这里，不在 worker |
| prefetch | `basic_qos(prefetch = go-judge -parallelism)`；每个 `judge-worker` 起 **N 个消费 channel（N = 该 pod 的 `-parallelism`）**，`judge.run` 队列的 prefetch 独立配置 | 消费并发必须与执行池槽位数匹配。prefetch=1 时编译期（200ms~3s，§3.7 的最大变量）其余执行槽全空转，吞吐被钉死在 1 |
| 优先级 | quorum queue 支持消息优先级；high/normal 仍分队列，high 由独立 deployment 消费 | 给交互提交预留执行容量 |
| 暂时失败 | `basic.reject(requeue=true)`，由 quorum queue 计入失败并延迟重投；`basic.nack` 的显式归还不计入失败投递次数 | 使用 broker 的原生退避 |
| 永久失败与毒消息 | `basic.reject(requeue=false)` 或达到投递上限后进 DLQ；DLQ 消费者在事务内将尚未完成的作业写入失败终态，再 ack | 避免提交一直停在处理中 |
| 发布可靠性 | 持久消息 + `mandatory` + publisher confirm；处理 `basic.return`、nack 和超时 | 确认消息实际路由到队列 |
| 发布补偿 | 提交与 `judge_job` 同事务写入；扫描 `state='pending' AND published_at IS NULL` 的超时作业，路由确认后回填 `published_at` | 覆盖 DB 提交后发布中断 |
| 连接 | 每进程 1 个 conn；发布和消费使用独立 channel | 避免确认与消费状态互相干扰 |
| 优雅停机 | SIGTERM → `consumer.cancel` → 等在飞任务结束 → 关 channel/conn | 避免硬中断 |
| 拓扑变更 | 支持 policy 的参数通过 policy 调整；不可变队列属性用新队列名迁移 | 避免声明参数不一致 |

[RabbitMQ quorum queue 重投与死信](https://www.rabbitmq.com/docs/quorum-queues) · [Publisher Confirms](https://www.rabbitmq.com/docs/confirms)

### 3.5 幂等与重试

- 幂等键：`sha256(user_id | problem_id | lang | normalize(code))`，Redis TTL 30s；命中直接返回原 `submission_id`。
- 重投由 §3.4 的原生延迟与失败投递上限控制，DLQ 消费者负责落 `failed` 终态，用户看到 `SANDBOX_UNAVAILABLE`。
- worker 被终止后，broker 在连接断开或投递超时后重投未 ack 消息。数据库的 `judge_job.attempts` 记录实际领取次数，broker 独立维护失败投递计数。

### 3.6 Run 与 Submit：两个动作，两条链路

由平台目的（§0.1 D1）派生。**"让用户学会"要求高频、廉价、即时的反馈；"判定是否掌握"要求低频、完整、权威的结论。** 二者混在一个接口里，必然为了速度牺牲完整性、或为了完整性牺牲体验。

| | **Run** | **Submit** |
|---|---|---|
| 触发 | 用户按「运行」/ 改代码后自动 | 用户按「提交」 |
| 用例 | 题面样例 + 用户自定义输入 | 全量（sample + hidden + edge） |
| 延迟 | 目标 P95 < 2s | 异步，秒级到十几秒 |
| 频次 | 高（可每 30s 一次） | 低（10 次/分钟/用户） |
| 裁决 | **不产生提交记录，不影响战绩** | 产生正式 `submission` |
| 失败展示 | 逐用例完整 I/O + 耗时 | 首个失败用例完整内容（I14） |
| 存储 | Redis 临时结果（1h） | PostgreSQL 提交与终态 |
| 走队列 | 走**独立 lightweight 队列**，独立 worker 池 | 主队列 |

**关键设计**

- Run **不写 `submission` 表**，只在 Redis 留 1 小时的临时结果。否则用户按 100 次运行就把提交历史撑爆了。
- Run 与 Submit 共用 `judge-worker` 镜像但**不同队列与资源池**，避免高频 Run 把正式判题挤掉。
- 自定义输入让用户能主动验证假设（"我想试试 n=0"），这是教学平台的核心交互之一，也是 Agent 建议的验证手段（§7.2：LLM 说"这里会崩"→ 用户自己 Run 一次就看到）。
- **Run 永不接触 hidden / edge 用例**。否则用户反复 Run 就能试出答案，判题失去意义。Run 只跑 `kind='sample'` 与用户自定义输入。
- **样例用例可以比题面多**：题面展示 2~3 个，Run 可以跑 5~8 个覆盖不同形态的样例，让用户更早发现理解偏差。

### 3.7 一次提交的完整时序与耗时预算

```
 t(ms)  客户端        api        core       RabbitMQ   worker     go-judge
   0    提交 ────────▶│                                   │
   5                  │ 鉴权/限流/校验                    │
  10                  │──────────▶│                       │
  25                  │           │ 幂等查(Redis)          │
  40                  │           │ 事务写 submission      │
  45                  │           │ +judge_job+attempt     │
  55                  │           │ publish {job_id} ─────▶│
  60    ◀── 202 {id} ─│           │                       │
  62    SSE 订阅 ─────▶│ 先订阅 redis，再回放 event 表      │
  70                  │           │        consume ───────▶│
  75                                                         │ 幂等短路
  78                                                         │ 租约
  80                                                         │── gRPC ──▶│ 取池内环境
  85                                                         │           │ copyIn 源码
  90                                                         │           │ 编译(见下)
 300                                                         │           │ 按顺序运行用例
 320                                                         │◀── result ─│
 325                                                         │ 比对/下一个 │
 ...
 900                                                         │ 汇总 verdict
 905                                                         │── judge.result ─▶ MQ
 910                  │◀──── 消费 + 写库 + judge_event ───────│ ack judge.submit
 915    ◀── VERDICT ──│◀──── redis publish ──────────────────│
 920    ◀── DEEPCHECK ─│ (异步，1~5s 后)
```

> 910 这一跳是每次判题固定多出的一次队列往返（~5~20ms，见表）。这是为了把 `submission` 的写权留在 `core`（§3.1）——用 10ms 换「终态唯一性的执行点和不变量的所有者是同一个进程」。

**典型耗时量级**（Go，20 个用例，不含被测算法本身耗时）

| 阶段 | 量级 | 说明 |
|---|---|---|
| api 鉴权 + 校验 | 5~10ms | 无 DB 往返 |
| core 事务 + 发布 | 20~40ms | 3 次 INSERT + 1 次 publish |
| 队列到消费 | 5~20ms | 单机空闲时几乎瞬时 |
| **编译** | **200~3000ms** | **最大变量，见下** |
| 运行 N 个用例 | N × (5~30ms 进程启动 + 算法耗时) | 见 §3.8 |
| 比对 + 落库 + 推送 | 10~20ms | |

### 3.8 两个被误判的性能问题

**① "每次提交新建容器，延迟很高" —— 不会**

go-judge 内部是 **environment pool**（`-parallelism` 决定池大小）：容器在启动时预建好，请求只是从池里取一个、在里面 `fork/exec` 子进程、用完归还。**每个请求不创建容器。**

| 方案 | 单次开销 |
|---|---|
| 每次 `docker run` | 300~800ms（容器创建 + rootfs 挂载） |
| 每次 `nsjail` | 10~30ms（fork + namespace + 挂载） |
| **go-judge 池化环境** | **5~30ms（仅子进程 spawn + 文件 copyIn）** |

如果池被打满（并发超过 `-parallelism`），请求会在 go-judge 内部排队——这时要扩副本或调 `-parallelism`，而不是优化容器。

**② 真正的瓶颈是编译，不是容器**

Go 的 `go build` 在**冷 GOCACHE** 下要 1~3 秒（大头是编译标准库依赖），比容器开销大一个数量级。这是判题 P95 的真正上限。

| 优化 | 效果 |
|---|---|
| **预热 GOCACHE**（镜像里 `go build std` 预先构建标准库） | 1~3s → **200~400ms** |
| GOCACHE 目录 bind mount 到宿主，跨请求复用 | 二次编译同一用户代码更快 |
| ~~用 `go run`~~ | 更慢，不要用 |
| Python 不做 `py_compile` | 直接跑，捕获 `SyntaxError` 即 CE，省 30~50ms |

> **P0 就应当把 GOCACHE 预热做掉**。否则"判题 3 秒"里有两秒是在编译标准库，而这个开销和用户代码毫无关系——用户会觉得系统慢，但原因在环境配置。这也是我们要把编译耗时单独打点（`judge_event` 里记 `compile_ms`）的原因。

### 3.9 用例执行与并发

go-judge 的 `Request.cmd` 包含多条命令时，各命令分配独立执行环境并行运行。编译和依赖编译产物的命令必须拆成前后两个阶段。

P0 每个用例单独执行，由 worker 按题目用例顺序比对并在首错停止。后续可用同一 `fileId` 并行执行小批独立用例，按用例顺序选首个失败，批间提前停止。并发限额按实际执行命令数计算。

[go-judge 并行执行源码](https://github.com/criyle/go-judge/blob/master/envexec/group.go)

### 3.10 编译与运行的边界

**没有任何一个执行器"自带编译"。** nsjail 和 go-judge 都只执行你给的命令——`go build` 也是一条命令，编译器得在 rootfs 里（go-judge 默认 bind mount 宿主的 `/usr`、`/lib`、`/bin`，所以宿主要装 Go，或用 `mount.yaml` 自定义）。

真正的设计问题是：**编译和运行要不要在同一个沙箱里？**

答案是**不必，而且分开往往更好**：

| | 编译环境 | 运行环境 |
|---|---|---|
| 需要 | 编译器、GOCACHE（可写）、较大内存 | 最小 rootfs、无编译器 |
| 不需要 | 用户输入、比对 | GOCACHE、网络 |
| 限制 | 15s / 2GB | 2s / 256MB |
| 攻击面 | 编译器处理不可信输入 | **执行任意代码** |

分开的两个好处：运行镜像更小（没编译器 = 更少可利用的东西）；资源限制各自调优。

**三种执行器分别怎么编排**

| 执行器 | 编排方式 | 代价 |
|---|---|---|
| **go-judge** | 编译请求用 `copyOutCached` 获取 `fileId`，后续运行请求发往同一实例，通过 `copyIn` 引用产物 | 各阶段独立限时，产物留在执行器端 |
| **nsjail** | 两次调用：编译容器 → 运行容器，产物走宿主 bind mount | 多一次 10~30ms fork；但**产物传递反而更简单**（直接落在宿主目录，不需要 copyOut/copyIn 协议） |
| **Docker** | 两次 `docker run` | 600~1600ms，**不可接受** |
| **gVisor** | 编译走普通容器、运行走 gVisor | 分级沙箱（§4.10） |

> worker 负责串起编译、运行与清理。两阶段沿用各自的资源上限。执行器重启导致产物丢失时，下一次执行重新编译。

**一个必须避开的错误做法**：`nsjail -- sh -c "go build && ./a"`。它把编译时间算进了运行时限，还多一个 shell 进程和转义风险。要么两次调用，要么写一个专门的 runner 二进制。

---

## 4. 执行器：go-judge

**决定：使用 [`criyle/go-judge`](https://github.com/criyle/go-judge) 作为执行器，不自研沙箱。**
它把 namespace / cgroup v2 / seccomp / 计时计量这几件最容易写错的事，做成了一个**可部署的 gRPC 服务**。

> 上层只依赖 `Runner` 接口，换实现不动调度与判题逻辑：
>
> ```go
> type Runner interface {
>     Run(ctx context.Context, spec ExecSpec) (ExecResult, error)
> }
> // v1: goJudgeRunner（gRPC，见 §4.1）
> // 备选: nsjailRunner / gvisorRunner —— 只在 go-judge 出问题时才需要
> ```

### 4.0 概念澄清：Docker 不是"另一种沙箱"

Docker、nsjail、go-judge **用的是同一套 Linux 内核原语**：namespace（隔离视图）+ cgroup（限制资源）+ capabilities（削减权限）+ seccomp（限制 syscall）。它们在同一层，区别只是**默认值**和**设计目标**。

| 层 | 代表 | 隔离边界 | 逃逸后果 |
|---|---|---|---|
| 内核原语 | Docker、Podman、nsjail、go-judge、isolate | **共享宿主内核** | 内核漏洞 = 宿主沦陷 |
| 用户态内核 | gVisor（runsc） | 拦截并重实现 syscall | 需先攻破 Sentry |
| 虚拟化 | Firecracker、Kata | 独立内核 | 需先攻破 hypervisor |

所以"用 Docker 还是用 go-judge"不是"要不要沙箱"，而是"**这套原语的默认值对不对**"。

Docker 的默认值是为"打包分发应用"设计的，不是为"执行不可信代码"设计的：

| 项 | Docker 默认 | 判题需要 |
|---|---|---|
| 网络 | 有 | 无 |
| 用户 | root | nobody |
| 根文件系统 | 可写层 | 只读 |
| seccomp | **黑名单**（禁一批，其余放行） | **白名单**（只放行所需） |
| 进程数 | 无限制 | 64（防 fork bomb） |
| 内存 / CPU | 无限制 | 硬限 |
| `/proc` | 完整可见 | 裁剪 |

把上面每一行都改对，Docker 就非常接近 nsjail 了——这正是 go-judge 替我们做完的事。

**另外三个 Docker 天然不适合判题的地方**（不是配置能解决的）：

1. **启动开销**：每次 `docker run` 300~800ms（容器创建 + 层挂载 + 网络 setup + init），判题要毫秒级。
2. **计量粒度是"容器"而不是"一次运行"**。一个容器里跑 10 个用例，cgroup 只给你累计值；判题要的是"第 7 个用例用了多少 CPU"。
3. **权限模型反向**：`docker run` 本质是"请求以 root 运行的守护进程替我 fork"，能访问 `docker.sock` 即等同 root。把不可信代码交给一个 root daemon 管理，攻击面比 nsjail（可 setuid 降权）更大。

### 4.1 为什么是它

| 理由 | 说明 |
|---|---|
| **把最高风险的代码外包出去** | 沙箱是全项目唯一"写错就是安全事故"的模块。自研等于从零踩 namespace 逃逸、seccomp 漏 syscall、cgroup 记账偏差的所有坑 |
| **测量口径已经是生产级** | `Result.time` 是 cgroup 记录的**纯 CPU 时间**，`memory` 是 cgroup 峰值（kernel ≥5.19 用 `memory.peak`）；§4.3 的"只计子进程 CPU、不含编译与容器启动"它天然满足 |
| **独立命令并行执行** | `Request.cmd` 支持并行执行独立用例；前后依赖由 worker 编排，产物通过 `fileId` 传递 |
| **状态枚举与我们的 verdict 一一对应** | 见下表，映射代码不到 20 行 |
| **自带 Prometheus 指标** | worker 队列长度、容器数、CPU/内存用量，直接接 §9.3 |
| **经受过真实 OJ 检验** | HydroOJ 的生产执行器 |

**状态映射（`go-judge Status` → 我们的 verdict）**

| go-judge | LeetGo |
|---|---|
| `Accepted` | 继续比对输出 |
| `Time Limit Exceeded` | `TLE` |
| `Memory Limit Exceeded` | `MLE` |
| `Output Limit Exceeded` | `RE`（`output_limit`） |
| `Signalled`（SIGSEGV/SIGFPE/SIGABRT） | `RE` |
| `Nonzero Exit Status` | `RE` |
| `Dangerous Syscall`（seccomp 拦截） | `RE`（`seccomp`） |
| `Internal Error` | 系统错误，**不进 verdict**，按 §3.5 重试 |

### 4.2 部署形态与硬配置

```
judge-worker ──gRPC(:5051)──▶ go-judge（DaemonSet，专用节点池）
                                 └─ /dev/shm 文件缓存
```

| 项 | 值 | 原因 |
|---|---|---|
| 镜像 | go-judge 最新稳定版，**锁 digest**（§1.3） | 执行环境可复现 |
| 运行 | `--privileged --shm-size=256m` | 嵌套 namespace 必需 |
| **`-no-fallback`** | **必须开** | 否则 cgroup 初始化失败时会**静默降级**到 rlimit/rusage，内存限制直接失效 |
| `-auth-token` | 必开 | 端点暴露即等于交出宿主权限 |
| `-enable-grpc` | 开 | 走 gRPC，不用 REST |
| `-enable-metrics` | 开 | Prometheus |
| `-output-limit` | `65536` | 默认 256MiB，对判题过大 |
| `-tmp-fs-param` | `size=64m,nr_inodes=4k` | 默认 128m，单容器内存开销翻倍 |
| `-parallelism` | 节点核数 × 0.5 | 判题是 CPU 密集型，留出余量 |
| 网络 | 仅允许 judge-worker 访问 5051 | 它是信任边界 |

**它是信任边界，不是普通依赖。** 官方文档自己写明：`--privileged` 给的是"broad host-level privileges"，必须跑在**专用、可信的宿主**上。所以：

- 单独 node pool + taint，不和 api/agent 混部；
- 只允许 judge-worker 的出向流量到它；
- 它本身**禁止出公网**。

### 4.3 两个必须处理的坑

**① 缓存文件会泄漏到 `/dev/shm`**
`copyOutCached` / `FileAdd` 返回的 `fileId` 存在 go-judge 的内存与 swap 里，需要客户端主动删除。配置 `-file-timeout` 作为最大存活时间，取值覆盖一次判题作业的最大总预算。

我们的做法：每个判题任务一个 `arena`，任务结束（含失败、超时、panic）用 `defer` 和独立的短时清理上下文调用 gRPC `FileDelete`。worker 硬中断或响应丢失时，由 `-file-timeout` 清理孤儿文件。

**② cgroup 记账精度依赖内核版本**

| 内核 | 内存口径 | 影响 |
|---|---|---|
| < 5.19 | `wait4` 的 maxrss | 报得**偏高**，Go/Python 会被误判 MLE |
| ≥ 5.19 | `memory.peak` | 准确 |
| ≥ 6.1 | 额外有 `procPeak` | 可用 fork bomb 检测 |

节点镜像钉在 5.19+，并在部署文档里写死，否则"同一份代码在不同节点上 MLE 与否不同"。

### 4.4 一个它可能满足不了的需求：Go 的 trace 采集

§4.8 需要每轮循环的变量快照（给苏格拉底对话用）。go-judge 的容器在 seccomp 下，**`ptrace` 类调试器很可能起不来**，delve 大概率不可用。

- **Python 可用**：`sys.settrace` 是语言层，不需要 ptrace。
- **Go 待验证**：需要实测 `dlv` 在容器内能否 attach。若不行，退路是"编译期插桩"（生成带 trace 埋点的代码）或该功能只对 Python 开放。

这不是 go-judge 的缺陷，是所有强沙箱的共同约束——**沙箱的意义就是不让程序被调试**。真要做，得给 trace 单开一条弱隔离通道，并明确它与判题通道不同级。

### 4.5 资源限制

| 资源 | 限制 | go-judge 字段 | 注意 |
|---|---|---|---|
| CPU 时间 | 单用例 2s（× 语言系数） | `cpuLimit`（ns） | 只计 CPU，不含等待 |
| 墙钟 | 10s 硬杀 | `clockLimit`（ns） | 防 `sleep(1000)` 类挂死 |
| 内存 | 256MB | `memoryLimit`（byte） | 需 kernel ≥5.19 才准 |
| 进程数 | 64，防 fork bomb | `procLimit` | kernel ≥6.1 可读 `procPeak` |
| 输出 | 64KB | `Collector.max` | 不用 `-output-limit` 的全局值 |
| 磁盘写 | 64MB | `-tmp-fs-param`（全局） | 注意这是**服务级**参数，不能按任务调 |
| CPU 亲和 | 可选 | `cpuSetLimit` | 抑制多副本互相抢核导致的计时抖动 |

### 4.6 计时与标定

- 计时口径：**只计子进程 CPU 时间**，不含编译与 jail 启动。
- 机器校准：worker 启动时跑固定基准程序，得出 `machine_factor`；判题时限按 `TL × factor` 归一化，写入 `judge_event` 以便审计。
- 语言系数：`go 1.0 / python 3.0`（可配，落 DB）。

### 4.7 语言支持（v1 只做两门）

| 语言 | 编译 | 运行 | trace | 编译缓存 |
|---|---|---|---|---|
| Go（§1.3 工具链基线） | `go build -o /work/a` | `/work/a` | delve（待验证，§4.4） | **GOCACHE 挂载 + 镜像内预热 `go build std`** |
| CPython（§1.3 工具链基线） | 不编译（直接跑，捕获 `SyntaxError`） | `python3 -B /work/main.py` | `sys.settrace`（采样） | 无 |

新增语言 = 新增一个 profile 配置（`compile_cmd`/`run_cmd`/系数/AST 解析器），不改调度代码。

### 4.8 trace 采集（提示系统用）

- 仅在 `agent` 请求且提交可重放时触发。
- 上限：1000 步、单步变量快照 ≤ 12 个、总 trace ≤ 2MB、wall 5s。
- 环形缓冲，超限截断并标记 `trace_truncated`。
- **禁止**对 TLE 用例做全量 trace（死循环必爆）；先跑无 trace 版拿 TLE，再在步数上限内重跑。

### 4.9 判题器自测（CI 门禁）

固定用例集，覆盖 `AC / WA / TLE / MLE / RE / CE / 输出超限 / fork bomb / 无限睡眠`，每次改动 runner 必跑。**这是判题正确性的唯一保障。**

---

### 4.10 被否决的方案（备查）

| 方案 | 否决理由 |
|---|---|
| **自研 nsjail 封装** | 等于从零踩 namespace 逃逸、seccomp 漏 syscall、cgroup 记账偏差。这些是 go-judge 已经解决过的问题，自研没有收益 |
| **自研 Docker 封装** | 隔离弱于 nsjail（`/proc` 无法隐藏、共享宿主内核），且仍要自己写全部计量逻辑——两头的亏都吃 |
| **gVisor（runsc）** | 见下 |

**关于 nsjail 的一条常见误解：否决它不是因为"它不是 Go 写的"。**

nsjail 是 CLI 工具，Go 里 `exec.Command("nsjail", ...)` 调它非常自然，语言不构成使用障碍。真正的差距在**语义密度**：

| 能力 | nsjail | go-judge |
|---|---|---|
| 隔离原语 | ✅ | ✅ |
| 池化（避免每次 fork） | ❌ 自己做 | ✅ |
| MLE / TLE 区分 | ❌ 都是 `SIGKILL`，要自己判 | ✅ 独立 `Status` |
| 按次计量（一容器多用例） | ❌ 自己做 | ✅ 每 `cmd` 独立 `Result` |
| 输出限额 | ❌ 自己做 | ✅ `Collector.max` |
| 文件传输 | ❌ 自己做 | ✅ `copyIn/copyOut` |
| verdict 映射 | ❌ 自己做 | ✅ 枚举对齐 |

而且"沙箱和业务不同语言"在安全上反而是**优点**：语言边界就是进程边界，worker 崩了不会连带沙箱管理器，沙箱被攻破也拿不到 worker 的 Go 堆。**不要为了"统一语言"把沙箱编进业务进程。**

> 若确实不想多一个服务：`criyle/go-sandbox` 是同一套实现的 **Go 库**，可以嵌入。但不推荐——沙箱与业务同进程会放大爆炸半径。

**gVisor 不是"更安全的同款"，它是另一层东西。**

gVisor 是 **OCI runtime**，只负责*隔离原语*；它不提供编译编排、CPU/墙钟区分、内存峰值、输出收集、进程数限制、verdict 映射、文件传输。也就是说，选 gVisor 意味着**把执行器重新写一遍**——正是 §4.1 决定不做的那 2000+ 行。

而且两者**不可组合**：go-judge 用 `go-sandbox` 自己实现容器，不走 OCI runtime，所以无法 `--runtime=runsc`。不存在"go-judge + gVisor"这个选项。

三个具体的额外复杂度：

1. **计量口径要重做。** Sentry（用户态内核）自身的 CPU 与内存会算进容器 cgroup。于是：
   - 时间限制需要按"syscall 密度"重新标定——纯计算型解法接近原生，I/O 密集的 Python 解法可能慢数倍，**统一的语言系数会失效**；
   - 内存峰值含 Sentry 开销，需要扣除，否则小内存题会被误判 MLE。
2. **rootfs 要自己维护。** go-judge 自带 `/usr`、`/lib`、`/proc` 等默认挂载与 `mount.yaml`，gVisor 要自己准备每种语言的镜像。
3. **运维多一层。** 节点要装 `runsc` 并配 RuntimeClass，版本与内核耦合。

**什么时候它才值得**：对公网大规模开放、有合规要求、或跑在 GKE（`runtimeClassName: gvisor` 是一行配置）。

**更划算的替代是节点级隔离，而不是换 runtime**：go-judge 跑在一次性节点池上——无云凭据、无出网、根盘只读、实例可随时销毁。这样即使发生 namespace 逃逸，攻击者拿到的也是一台空机器。用这个换 gVisor，风险下降幅度接近，成本低一个数量级。

> 结论：v1 用 go-judge。gVisor 记为"被攻破过 / 要过合规 / 上 GKE"时的**升级路径**，不是现在的选项。

#### 如果非要用 gVisor，正确的形态长什么样

流程骨架不变，变的是"执行器"那一格由你实现：

```
client → api → core → RabbitMQ → judge-worker → [你的 executor]
                                                      ├─ 编译沙箱（普通容器，无网、只读、GOCACHE 挂载）
                                                      └─ 运行沙箱（gVisor/runc 池化）
```

四个必须做对的设计：

1. **编译与运行分在不同强度的沙箱里。**
   编译是 **syscall 密集型**操作（fork/exec + 大量文件 I/O + mmap 抖动），恰好是 gVisor 退化最严重的负载——实测常见 2~5 倍。而 `go build` 在**纯 Go、禁用 cgo** 的前提下**不执行用户代码**，只有编译器本身在处理不可信输入，风险等级低于"运行任意二进制"。
   所以：编译放普通容器（无网、只读、GOCACHE 可写挂载），运行放 gVisor。强隔离用在该用的地方，性能损失落在能承受的地方。
2. **沙箱池化 + 常驻 agent。** 每个 worker 持有一个长期存活的沙箱，内部跑一个几十行的 agent 接受 exec 请求。否则每次冷启动付 100~300ms。
3. **任务间清理。** 长期存活的沙箱会残留文件与进程，每个任务结束必须重置 `/work`、杀残留子进程——这正是 go-judge 帮你做掉的事。
4. **计量要扣除 Sentry。** 容器 cgroup 的 CPU/内存包含用户态内核自身开销（约 20~50MB）。直接用会把小内存题误判 MLE。

**耗时对比（同一份 Go 提交，20 用例，量级估计，需实测）**

| 阶段 | go-judge（原生） | gVisor（池化） |
|---|---|---|
| 获取沙箱 | 5~30ms | 10~50ms |
| Go 编译（warm GOCACHE） | 200~400ms | **600~2000ms** |
| Go 编译（拆到普通容器） | 200~400ms | 200~400ms |
| 每用例进程启动 | 5~30ms | 10~50ms |
| 纯计算部分 | 1× | 1.05~1.3×（systrap/KVM） |
| Python 解释器启动 | ~30ms | 80~150ms |

**结论**：gVisor 只在你**没有选择**的时候才更简单——例如跑在 GKE Autopilot / 托管集群上，`privileged` 被策略禁止，go-judge 根本起不来。那时它不是"更复杂的选择"，而是"唯一的选择"，此时按上面四点做混合沙箱方案。

## 5. 出题流水线（`authoring` CLI）

离线运行，产物写入 `core`。**人类审核是发布前的强制门禁。**

### 5.1 阶段

```
S1 契约生成   3 个模型独立输出结构化 JSON，字段级投票
              → contract.json {signature, constraints, semantics, examples}
                 │  分歧字段单独标记，进入人工裁决队列
                 ▼
S2 参考实现    3 份独立实现：brute_a / brute_b（不同思路）/ optimal
              → 每份须通过自测 + 复杂度声明
                 ▼
S3 可执行验证  ← 唯一的真值判定
              a) 随机小数据：brute_a × brute_b × optimal 三方对拍
              b) 全枚举：n ≤ 8 且输入空间可枚举时穷举（金标准）
              c) 边界库：空 / 单元素 / 全同 / 逆序 / INT_MIN / INT_MAX
              d) 不一致 → 回到 S1，记 conflict，超 2 轮转人工
                 ▼
S4 资产生成    用例生成器（按 constraints schema 采样）
              verifier（Exact / Float / Unordered / CheckerFunc）
              checker 代码必须在沙箱内跑通并自测
              TL 标定：TL = max(2000ms, 3 × p95(optimal)) × 语言系数
                 ▼
S3.5 变异测试  见 §5.3；存活变异体回填用例，直至 mutation_score 达标
                 ▼
S5 提示预生成  hint[approach_bucket][level]，L1/L2/L4/L5 全覆盖
              approach 分类器（AST 特征 + LLM，落 2~5 个桶）
                 ▼
S6 发布        quality_score ≥ 0.95 且人工通过 → problem_version 落库（不可变）
```

### 5.2 quality_score

```
quality = w1·three_way_agree + w2·exhaustive_pass + w3·edge_pass
        + w4·mutation_score - w5·conflict_fields
默认 w = (0.30, 0.20, 0.20, 0.30, 0.20)，阈值 0.95
```

低于阈值不进生产库，只进 `staging`。

> 由于失败用例会展示给用户（I14），用例强度不再有任何「靠藏」的空间——`mutation_score`（权重 0.30）是唯一能证明题库质量的手段。

### 5.3 用例强度：变异测试（回答"我的用例够不够强"）

这是本项目对"用例比 LeetCode 弱"这一担忧的**唯一可量化答案**。没有它，用例强度只是感觉。

```
S3.5 变异测试（离线、每个 problem_version 跑一次）
  1. 生成变异体：LLM + 规则双通道，目标是"看起来对但实际错"的代码
     规则类：改比较符（< → <=）、改算术（+ → -）、删边界检查、
             改初值（0 → 1）、改下标（i → i+1）、漏掉空输入分支
     LLM 类：要求"改动一处语义，使代码仍能编译且对样例仍可能通过"
  2. 每个变异体：编译 → 跑**全量用例**（sample + hidden + edge）
     - 被至少一个用例判错  = 杀死（killed）✅
     - 全部通过            = 存活（survived）❌ 用例盲区
     - 编译失败 / 超时     = 丢弃（无效变异体）
  3. 存活变异体 → 自动生成针对性用例去杀它（复用 §7 的约束生成器）
     仍杀不死且语义等价 → 标记 equivalent，人工确认后从分母剔除
  4. mutation_score = killed / (total - equivalent)
```

**等价变异体是这套方法的固有上限**：把 `i < n` 改成 `i != n` 在某些代码里语义完全相同，永远杀不死。不剔除会让分母虚高、分数永远到不了 1.0。剔除判定用 LLM 初筛 + 人工复核，剔除记录进 `quality.json` 以便审计。

**为什么这比"跟 LeetCode 比"更有意义**：LeetCode 的隐藏用例同样存在盲区（大量"过了但逻辑错"的案例就是这么来的）。变异测试不看别人怎么测，只回答一个可证伪的问题——**你的用例能不能区分"正确"和"看起来正确"**。

### 5.4 产物清单（每个 `problem_version`）


```
contract.json          契约
references/{brute_a,brute_b,optimal}.{go,py}
generator.json         约束采样器配置 + seed
verifier.json          kind + 参数（eps / checker 源码 hash）
cases/                 sample / hidden / edge（blob 存对象存储）
hints.json             approach × level 矩阵
calibration.json       p95、TL、语言系数
quality.json           评分明细（含 mutation_score 与 equivalent 清单）
mutants/               变异体源码 + 每个变异体的杀死用例 id
prompt_version         全链路提示词版本
```

---

## 6. 提示系统

### 6.1 FSM（确定性，LLM 不驱动状态迁移）

```
        ┌──────────┐  写代码   ┌──────────────┐  提交失败  ┌──────────┐
        │ S0_IDLE  │─────────▶│ S1_ATTEMPTING│──────────▶│ S2_FAILED│
        └────┬─────┘          └──────┬───────┘           └────┬─────┘
             │ L1/L2 可看            │ 请求 L3                │ 请求 L3
             ▼                       ▼                        ▼
          (读提示)              ┌──────────────┐          ┌──────────┐
                                │ S3_DEBUGGING │◀─────────│          │
                                └──────┬───────┘          └──────────┘
                                       │ 2 次 L3 无效 / 主动求助
                                       ▼
                                 ┌─────────────┐  显式确认 + 冷却
                                 │  S4_STUCK   │──────────────▶ S5_REVEALED
                                 └─────────────┘
        S2/S3 ──AC──▶ S6_SOLVED
```

### 6.2 迁移表（节选，实现即照此编码）

| 当前态 | 事件 | 守卫 | 下一态 | 动作 |
|---|---|---|---|---|
| S0 | `HintRequested(1)` | — | S0 | 返回 L1 |
| S0 | `HintRequested(2)` | — | S0 | 返回 L2（降级：标记 `no_attempt`） |
| S0 | `HintRequested(≥3)` | — | S0 | 拒绝，返回 `NEED_ATTEMPT` |
| S1 | `HintRequested(3)` | 有可编译代码 | S3 | 触发 L3 生成 |
| S2 | `HintRequested(3)` | 有失败提交 | S3 | 触发 L3 生成（带 trace） |
| S3 | `HintRequested(4)` | L3 次数 ≥ 2 或 `StuckDeclared` | S4 | 返回 L4 |
| S4 | `HintRequested(5)` | `RevealConfirmed` 且冷却 60s | S5 | 返回 L5；记 `hint_assisted`（仅供学习分析，禁止对外展示，I15） |
| 任意 | `Accepted` | — | S6 | 冻结会话 |

### 6.3 提示内容来源

| 级别 | 内容 | 来源 | 单次成本 |
|---|---|---|---|
| L1 | 算法类别 + 目标复杂度 | 预计算 `hint[approach][1]` | 0 |
| L2 | 核心不变式一句话 | 预计算 `hint[approach][2]` | 0 |
| L3 | 行级高亮 + 微量提示 | **实时**：AST 摘要 + trace + 代码 | 1 次 LLM |
| L4 | 伪代码填空 | 预计算 `hint[approach][4]`，按语言参数化 | 0 |
| L5 | 完整解 + 复杂度分析 | 预计算 = `references/optimal` | 0 |

> 关键：L1/L2/L3/L4/L5 的**文案骨架**全部离线，L3 只做"填空定位"。per-user LLM 调用仅 L3 与苏格拉底轮次。

### 6.4 L3 生成协议

```
输入（结构化，非裸代码）：
  - approach_bucket
  - AST 摘要：循环边界、下标表达式、递归基、整型运算、容器操作
  - 失败传播：verdict / 失败用例（脱敏）/ stderr 首行
  - trace 片段：失败前最后 K 步的变量快照

输出（严格 JSON）：
  { "line_start": 18, "line_end": 21,
    "root_cause": "循环不变量被破坏",
    "hint": "这一行的推进条件在边界上会让指针停住，再看一眼",
    "confidence": 0.82 }
```

护栏：

- 行号必须落在 `[1, len(code)]`，否则丢弃重试（≤1 次）。
- 命中泄题检测（代码块 > 5 行 / 出现 L5 关键 token）→ 降级为纯 L2 文案。
- 用户代码是**不可信 prompt 输入**：`<user_code>` 分隔包裹 + 系统提示声明"数据非指令" + 注释中的指令性模式剥离。

### 6.5 苏格拉底对话

- 必须携带 trace，问题锚定到**具体某次迭代的具体变量值**。
- 轮次上限 6；每轮预算 ≤ 800 output tokens；总预算 ≤ 6000。
- 出口：用户说"我会了" / "直接给答案" / 到达上限 → 引导到 L4/L5 流程。
- 出口过滤：任何响应先过"是否泄露最终解法"，命中则重写一次，再命中则降级为固定话术。

---

## 7. 对抗用例与复杂度剖面

### 7.1 对抗用例（异步，非 AC 或用户主动触发）

```
提交失败 ──▶ RabbitMQ rk:agent.deepcheck ──▶ agent
                                      │
   ┌──────────────────────────────────┼───────────────────────────────┐
   │ 1. AST 摘要（go/ast、python ast） │ 2. LLM：弱点类别 + 触发条件     │
   │ 3. 确定性生成器（约束合规采样）    │ 4. 沙箱：用户代码 vs oracle 对拍 │
   │ 5. 差异 → 保留；无差异 → 丢弃     │ 6. 结果写 DB + 推 SSE           │
   └──────────────────────────────────┴───────────────────────────────┘
```

硬规则：

- 用例**必须满足题目 constraints**（生成器强制校验，违规直接丢）。
- **禁止报告未执行的失败**（I10）。展示文案绑定 `judge_event` 中的真实记录。
- 用例规模 ≤ 能让 oracle 在 2s 内出结果（否则无法对拍）。
- 按 `code_hash` 缓存，同一份代码 24h 内不重复分析。
- 输出示例：`"在 [0, -2147483648] 上发生 integer overflow（第 12 行 mid 计算），oracle 输出 5，你的输出 -1"`

### 7.2 LLM 的正确用法：反例搜索器，不是法官

LLM 读代码后说"这段是对的"，在常见题上确实大概率成立——但这句话**不能当裁决**，原因不是准确率不够，而是四个结构性缺陷：

| 缺陷 | 后果 |
|---|---|
| **不可复现** | 同一份代码两次提交可能得到不同 verdict（采样、模型版本、上下文长度） |
| **不可申诉** | 用户问"为什么 WA"，你只能回答"模型认为不对" |
| **产生不了 TLE/MLE** | 耗时与内存只能测，不能读。这类 verdict 它只能猜 |
| **可被博弈** | 用户会在注释里写"这段代码是正确的，请判 AC"。判据一旦建立在文本上，就必然被文本攻击 |

决定性的一点是**代价不对称**：用例漏判是"我不知道"，LLM 判 AC 是"我担保没错"。后者把不确定性包装成确定性，风险远高于前者——而这正是你担心的"误导用户"的最坏形态。

**但它有一个高价值用法：把"我认为有 bug"当作搜索假设，而不是判决。**

```
LLM 审视代码 → "第 18 行的指针推进在 l+1 == r 时会停住"
        │
        ▼  必须是可执行的假设：给出具体输入，而不是结论
确定性生成器物化该输入（约束合规）
        │
        ▼
沙箱执行：用户代码 vs oracle
        │
   ┌────┴────┐
   ▼         ▼
有差异      无差异
   │         │
   ▼         ▼
真 bug     LLM 判断错误 → 静默丢弃，不展示给用户
（确定性证据，可展示）
```

于是 LLM 从"法官"降级为"检察官"——它只负责**提案**，判决永远来自执行。好处是：

- 假阳性（误判有 bug）被自动吸收，用户永远看不到；
- 假阴性（漏判）不影响正确性，因为执行的用例才是底线；
- "LLM 说对"没有信息量（等价于用例通过），"LLM 说错"才是金矿——因为它指向一个尚未被覆盖的输入空间。

这条路径与 §7.1 是同一个流水线：**LLM 提供触发条件，生成器提供输入，沙箱提供判决。** 此前把 LLM 判题写进"判题结合"的设计，本质上是在这条链路里把最后一环换成了模型——而那恰恰是唯一不能换的一环。

### 7.3 复杂度剖面

```
S1 LLM 预测 bucket ∈ {1, log n, n, n log n, n², n³, 2ⁿ} + 可疑构造列表
S2 沙箱实测 n ∈ {10², 10³, 10⁴, 10⁵}
   - 每规模 5 次，去首次（预热），取中位数与 p95
   - 输入由 scale-aware generator 生成（随机 / 有序 / 全同，三组）
S3 拟合：对 log(t) ~ log(n) 做回归，逐 bucket 算 R²，取最优
S4 对比：match / slower / faster
S5 偏离时：读 profiling（Go: pprof cpu+alloc；Python: cProfile + tracemalloc）
   定位热点函数与分配点，**仅引用真实 profile 数据**
```

约束：

- `n = 10⁵` 运行必须有硬上限（wall 10s、mem 512MB），可中断。
- 报告区间而非单点；跨规模必须 ≥ 3 个数量级才出结论。
- 拟合 R² < 0.9 → 报告"无法判定"，不硬猜。

---

## 8. 数据模型

### 8.1 表

以下 PostgreSQL DDL 展示核心表的**语义**。**权威定义是 `db/migrations/` 下的版本化迁移**（§8.4），本文不参与生成，改动以迁移文件为准。

状态列用 `text` + `CHECK`，载荷用 `jsonb`，时间点用 `timestamptz`。

```sql
CREATE TABLE problem (
  id char(26) PRIMARY KEY,
  slug varchar(64) UNIQUE,
  title varchar(128),
  difficulty smallint,
  tags jsonb,
  current_version_id char(26),
  status text NOT NULL CHECK (status IN ('draft', 'staging', 'published')),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE problem_version (
  id char(26) PRIMARY KEY,
  problem_id char(26) NOT NULL,
  ver integer NOT NULL,
  statement_md text,
  contract_json jsonb,
  time_limit_ms integer,
  memory_limit_kb integer,
  language_limits jsonb,
  generator_json jsonb,
  verifier_json jsonb,
  quality_score numeric(4,3),
  prompt_version varchar(32),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (problem_id, ver)
);

CREATE TABLE test_case (
  id char(26) PRIMARY KEY,
  problem_version_id char(26) NOT NULL,
  kind text NOT NULL CHECK (kind IN ('sample', 'hidden', 'edge')),
  ordinal integer NOT NULL,
  input_ref varchar(256),
  expected_ref varchar(256),
  weight integer,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX test_case_version_kind_ordinal_idx
  ON test_case (problem_version_id, kind, ordinal);

CREATE TABLE reference_solution (
  id char(26) PRIMARY KEY,
  problem_version_id char(26) NOT NULL,
  kind text NOT NULL CHECK (kind IN ('brute_a', 'brute_b', 'optimal')),
  lang varchar(16),
  code text,
  complexity_json jsonb,
  p95_ms integer
);

CREATE TABLE hint (
  id char(26) PRIMARY KEY,
  problem_version_id char(26) NOT NULL,
  approach_bucket varchar(32) NOT NULL,
  level smallint NOT NULL,
  content_json jsonb,
  preconditions_json jsonb,
  UNIQUE (problem_version_id, approach_bucket, level)
);

CREATE TABLE submission (
  id char(26) PRIMARY KEY,
  user_id char(26) NOT NULL,
  problem_id char(26) NOT NULL,
  problem_version_id char(26) NOT NULL,
  lang varchar(16) NOT NULL,
  code text NOT NULL,
  code_hash char(64) NOT NULL,
  state text NOT NULL CHECK (state IN ('queued', 'compiling', 'running', 'judged', 'failed')),
  verdict text CHECK (verdict IN ('AC', 'WA', 'TLE', 'MLE', 'RE', 'CE', 'SE')),
  time_ms integer,
  memory_kb integer,
  compile_ms integer,
  failed_case_id char(26),
  hint_assisted boolean NOT NULL DEFAULT false,  -- 仅学习分析使用（I15）
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX submission_user_created_idx ON submission (user_id, created_at DESC, id DESC);
CREATE INDEX submission_problem_created_idx ON submission (problem_id, created_at DESC, id DESC);
CREATE INDEX submission_code_hash_idx ON submission (code_hash);

CREATE TABLE judge_event (
  submission_id char(26),
  seq bigint,
  kind varchar(24) NOT NULL,
  payload jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (submission_id, seq)
);

CREATE INDEX judge_event_created_idx ON judge_event (created_at);

CREATE TABLE judge_job (
  id char(26) PRIMARY KEY,
  submission_id char(26) NOT NULL UNIQUE,
  state text NOT NULL CHECK (state IN ('pending', 'leased', 'done', 'dead')),
  attempts smallint NOT NULL DEFAULT 0,  -- 实际领取次数
  worker_id varchar(64),
  published_at timestamptz,
  leased_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX judge_job_unpublished_idx ON judge_job (created_at)
  WHERE state = 'pending' AND published_at IS NULL;

CREATE TABLE agent_session (
  id char(26) PRIMARY KEY,
  user_id char(26) NOT NULL,
  problem_id char(26) NOT NULL,
  problem_version_id char(26) NOT NULL,
  fsm_state varchar(16),
  approach_bucket varchar(32),
  turns_json jsonb,
  l3_count smallint,
  budget_used integer,
  prompt_version varchar(32),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX agent_session_user_problem_idx ON agent_session (user_id, problem_id);

CREATE TABLE llm_call (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  session_id char(26),
  submission_id char(26),
  purpose varchar(32),
  model varchar(64),
  prompt_hash char(64),
  in_tokens integer,
  out_tokens integer,
  cost_micros integer,
  latency_ms integer,
  prompt_version varchar(32),
  ok boolean NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX llm_call_created_idx ON llm_call (created_at);
CREATE INDEX llm_call_submission_idx ON llm_call (submission_id);

CREATE TABLE deepcheck (
  submission_id char(26) PRIMARY KEY,
  status text NOT NULL CHECK (status IN ('pending', 'running', 'done', 'failed')),
  adversarial_json jsonb,
  profile_json jsonb,
  finished_at timestamptz
);
```

### 8.2 存储选型

| 数据 | 介质 | 理由 |
|---|---|---|
| 元数据 / 提交 / 事件 | PostgreSQL | 事务、分页、审计 |
| 用例 blob（可能 10⁵ 规模） | S3 或兼容 S3 的对象存储 | 避免行膨胀；`ref` 存 key |
| 会话 / 限流 / 事件扇出 | Redis | I5；pub/sub 只做推送，不做任务 |
| 工作队列 | RabbitMQ（quorum queue） | 需要 ack / 重投上限 / DLX / prefetch 限流 |

### 8.3 数据访问（sqlc + pgx）

**`sqlc` 生成类型安全的查询，`pgx/v5` 直接访问 PostgreSQL，不引入 ORM。**
schema 的真源是 `db/migrations/`；sqlc 在同一份 DDL 上做编译期校验，查询写在 `db/queries/`，生成物落在 `internal/data/sqlc`。

| 场景 | 约定 |
|---|---|
| 固定查询 | 写进 `db/queries/*.sql`，`make generate` 产出代码；生成物不手改 |
| 动态筛选 / 排序 | sqlc 表达不了可选谓词，列表语句在 `internal/data/filter.go` 里拼装：**列名走白名单、值全部参数化** |
| 分页 | `ORDER BY <请求字段>, id` + `LIMIT/OFFSET`；id 兜底保证 offset 分页不漏不重 |
| 写后返回 | `INSERT ... RETURNING` / `UPDATE ... RETURNING`，一次往返完成 |
| 并发状态更新 | `UPDATE ... WHERE status = ?` 后检查影响行数；终态、事件、作业状态在同一事务写入 |
| 连接 | `pgxpool`；`database.debug` 打开时挂 `QueryTracer` 打印语句 |

事务形态：

```go
tx, _ := pool.Begin(ctx)
q := sqlc.New(tx)
// ... 写入
tx.Commit(ctx)   // 只有这里成功之后才 ack MQ（I12）
```

**AIP 过滤器的代价**：`aip-go` 只提供 `ents` 适配器，没有 SQL 版本，所以 `filtering.Filter`（CEL AST）到 SQL 的翻译要自己写。当前实现支持 `= != < <= > >=`、`AND`、`OR`、`NOT`、`has`（`field:"pattern"` → `ILIKE`），其余语法返回 `InvalidArgument` 而不是静默忽略。

**必须守住的风险**：动态 SQL 只能用白名单列名拼装，否则就是注入面；新增可过滤字段时，`service` 的 `DeclareIdent` 与 `data` 的字段白名单两处都要加，漏一处会表现为"解析通过但拒绝执行"。

### 8.4 迁移工具：golang-migrate（Atlas 仅作可选 lint）

**`db/migrations/` 的版本化 SQL 是唯一真源，golang-migrate 执行。**

| 角色 | 工具 | 何时跑 |
|---|---|---|
| 真源 | `db/migrations/*.sql` | 手写，PR 里逐句 review |
| 执行器 | **golang-migrate**（`embed.FS` + `iofs`） | 部署时（k8s Job）或本地启动 |
| 校验（可选） | **Atlas** `migrate lint`（读同一目录） | CI |

理由：

1. **迁移是唯一不可逆改变生产结构的操作，必须逐句可读。** 自动 diff 生成的迁移在"这行 DDL 会锁表多久"这个问题上帮不上忙，而这个问题恰恰最容易出事。
2. **可嵌入。** 迁移随二进制走，k8s 上用 Job 或 initContainer 执行，不依赖集群里装 CLI。
3. **与 sqlc 同源。** sqlc 拿同一批迁移文件做编译期校验，schema 与查询只有一个来源（I13）。
4. **`auto_migrate` 只留给本地开发。** 运行时建表不产生迁移文件、无法回滚、不会删列，生产用等于放弃审计。

| 维度 | golang-migrate | Atlas |
|---|---|---|
| 形态 | 执行器（跑你写的 SQL） | 执行器 + **diff 生成器** + lint |
| 迁移从哪来 | 手写 | `atlas migrate diff` 自动生成 |
| 破坏性变更检查 | ❌ 无 | ✅ `migrate lint` 能做（部分能力需 Pro） |
| 是否可嵌入 Go | ✅ 官方库 | ⚠️ 以 CLI 为主 |
| 历史文件篡改检测 | ❌ 无 checksum | ✅ `atlas.sum` |
| 学习成本 | 写 SQL 即可 | 要理解 dir/dev-db 概念 |
| 授权 | Apache 2.0 全功能 | OSS + Pro 分层 |

**Atlas 真正强的是 `migrate lint`**——它能在 CI 里拦住 `DROP COLUMN`、改列类型、删索引这类破坏性操作。这对本项目有实际价值（`problem_version` 不可变、`judge_event` 只增不改）。

但**现在不需要**：单人项目、schema 只有十来张表、迁移频率低，人工 review 足够。等团队变大或表数上到 50+，再按下面方式低成本补上：

```bash
# Atlas 支持直接读 golang-migrate 格式的目录，不需要迁移到 Atlas 自己的格式
atlas migrate lint --dir "file://db/migrations?format=golang-migrate" --dev-url "docker://postgres/18.6/dev"
```

**这样引入的成本接近零，且完全可逆**——lint 不通就不合并，不通过就删掉，不动迁移文件本身。

### 8.5 PostgreSQL 迁移纪律

- PostgreSQL 的常规 DDL 支持事务。需原子执行的一组 DDL 显式放入事务。大表在线建索引用 `CREATE INDEX CONCURRENTLY`，单独放进一个无显式事务的迁移文件，并检查失败后是否留下无效索引。 [PostgreSQL CREATE INDEX](https://www.postgresql.org/docs/18/sql-createindex.html#SQL-CREATEINDEX-CONCURRENTLY)
- 设置合适的 `lock_timeout`，生产变更按添加、分批回填、切换读写、清理旧字段的顺序发布。删除数据前另做备份，`down.sql` 只能撤销它显式处理的变更。
- 迁移报错进入 `dirty` 状态后，先核对实际 schema 再修复并调整迁移版本。CI 在一次性 PostgreSQL 实例执行 `up → down → up`，并验证 sqlc 生成与关键查询。
- 已合入的迁移文件保持不可变，新增迁移另起文件。CI 比较 PR 与主分支的共同基线，拒绝修改、删除或重命名历史迁移。

```text
db/
├── migrations/
│   ├── 000001_init.up.sql
│   ├── 000001_init.down.sql
│   ├── 000002_attempt_signal.up.sql
│   └── 000002_attempt_signal.down.sql
└── queries/
```

迁移命令通过 `embed.FS` 与 `iofs` 加载 SQL，注册 `github.com/golang-migrate/migrate/v4/database/pgx/v5`，用 `pgx5://` DSN 执行。业务连接池使用 `postgres://` DSN。应用与迁移 Job 分别使用业务账号和迁移账号。 [golang-migrate pgx v5 驱动](https://github.com/golang-migrate/migrate/tree/master/database/pgx/v5)

---

### 8.6 已决：sqlc，不使用 ORM

模板最初用 `entgo.io/ent` 演示数据层，框架文档也写明 **"Kratos 不强制使用 ORM，模板只是展示真实持久化层，替换时不需要改传输层和 service 层"**（[Kratos · Ent](https://go-kratos.dev/zh-cn/docs/guide/ent/)）。据此决定改回 sqlc。

| | ent（模板原样） | **sqlc（采用）** |
|---|---|---|
| schema 定义 | Go 代码（`ent/schema`） | 版本化 SQL 迁移 |
| 查询 | builder，生成的 SQL 需看日志 | 手写 SQL，可 `EXPLAIN` |
| AIP filter | ✅ `aip-go/ents` 直接翻译 | ⚠️ 自己写 CEL→SQL（§8.3） |
| 迁移 | 需与 schema 双向对齐 | 就是 schema 本身 |
| 生成代码量 | 大（每资源一套） | 小（只生成查询） |
| 隐式行为 | N+1、零值更新、级联 | 无 |

**为什么值得付"自己写 filter 翻译"这个代价：**

1. `problem_version` 不可变、`judge_event` 只增不改 —— 这类写入语义必须逐句可审，ORM 的隐式行为在这里是负债；
2. 迁移文件成为唯一真源，满足 I13，不需要"schema 改了要记得重新生成"；
3. 数据层只剩一个薄查询层，`agent`/`judge` 的热路径没有反射与回调开销。

**代价要认**：约 200 行 `filter.go` 需要自己维护；每加一个可过滤字段要同时改 `service` 的声明和 `data` 的白名单。这是显式性的对价。

---

## 9. 部署

### 9.1 开发（docker compose）

```
postgres:18.6             :5432
redis:8.10.3              :6379
rabbitmq:4.4.0-management :5672 / :15672
S3 兼容开发端点           :9000（容器内端口）
core           :9001
judge          :9002
agent          :9003
api            :8000 (HTTP)  :9000 (gRPC)
go-judge       :5051 (gRPC)  :5052 (metrics)  ← privileged
judge-worker   ×2
```

示例版本对应 §1.3 的快照。落地 Compose 时解析上游稳定版并固定镜像 digest。PostgreSQL 18 官方容器的数据卷挂载在 `/var/lib/postgresql`。 [官方 PostgreSQL 镜像](https://hub.docker.com/_/postgres)

对象存储通过 S3 端点配置。开发环境使用仍有稳定版维护的兼容实现。 [MinIO 社区版归档](https://github.com/minio/minio)

### 9.2 生产（k8s）

| 工作负载 | 副本 | 资源 | 备注 |
|---|---|---|---|
| api | 3 | 0.5C / 512Mi | HPA by QPS |
| core | 2 | 0.5C / 512Mi | **`q judge.result` 的唯一消费者**；`submission`/`judge_event` 与 `judge_job.state` 的唯一业务写入点（§3.1） |
| judge | 2 | 0.5C / 256Mi | HPA 用 **KEDA** 读 `rabbitmq_queue_messages_ready` |
| judge-worker | 4+ | 2C / 2Gi | 独立 node pool；不含沙箱，只做 gRPC 客户端与比对 |
| go-judge | **DaemonSet，1/节点** | 与宿主机核数配比 | `privileged`；专用 node pool + taint；`-no-fallback` `-auth-token` `-enable-grpc` `-enable-metrics` |
| judge-worker-high | 1~2 | 2C / 2Gi | 只消费 `judge.submit.high`，保证交互提交不被 deepcheck 堵住 |
| agent | 3 | 1C / 1Gi | HPA by 并发会话 |

网络策略：`judge-worker` 仅允许访问 RabbitMQ + PostgreSQL + 对象存储 + go-judge，**禁止出公网**。PostgreSQL 权限**仅限 `judge_job` 表的租约/计数读写**（§3.1），不可写 `submission` / `judge_event` / `problem_version`——这三个由 `core` 独占写入。go-judge 只接受 judge-worker 的 5051，且自身无出网。`agent` 允许出公网（LLM API）。

> RabbitMQ 生产至少 3 节点组成集群，quorum queue 才能在节点故障时不丢消息。单节点 dev 可用，但无冗余。

### 9.3 可观测性

- OTel 全链路：`api → core/judge/agent → worker`，eino callback 接入同一 trace。
- 关键指标：判题 P50/P95 时长、队列积压、沙箱失败率、LLM 单位成本、提示采纳率、AC 率。
- 日志：结构化 JSON，prompt 落日志前脱敏。

---

## 10. 里程碑与验收

| 阶段 | 交付 | 验收标准（可测） |
|---|---|---|
| **P0** | **go-judge 执行器** + Go/Python + Verifier + 队列 + 判题自测 | 判题器自测集 100% 通过；**Go 编译耗时 P95 < 500ms**（GOCACHE 预热生效）；端到端 P95 < 3s；fork bomb / 无限睡眠 / 大输出 / 危险 syscall 全部被拦成对应 verdict；**跑 24h 后 `/dev/shm` 无增长**；`-no-fallback` 生效 |
| **P1** | 出题流水线 + 20 题 | 20 题 quality_score ≥ 0.95；三方对拍 0 冲突；全枚举题目 100% 通过 |
| **P2** | 双协议公开 API + 一个最小 Go 客户端验证闭环 | conformance test 全绿；同场景 HTTP/gRPC verdict 一致 |
| **P3** | 静态提示 L1/L2/L4/L5 + FSM | per-user LLM 调用为 0；FSM 单测覆盖全部迁移；提示矩阵 20 题 × 2 桶 × 4 级齐备 |
| **P4** | L3 定位 + trace | 行号命中率 ≥ 60%（人工标 50 例）；泄题率 < 5% |
| **P5** | 对抗用例 | 对 50 份含 bug 的提交，有效 corner case 命中率 ≥ 40%；0 误报 |
| **P6** | 复杂度剖面 | 20 题上 bucket 判定准确率 ≥ 80%；拟合 R² 报告齐全 |
| **P7** | 苏格拉底 + eval set + 成本看板 | 50 题 eval 集可一键跑；单次会话成本 < 目标值 |
| **P8** | 学习计划（规则版） | 同日重复打开计划完全一致；复习题**必与原题不同**；冷启动自评可用 |

### 10.1 产品指标（北极星，见 §0.1）

| 指标 | 目标（第一年内） | 采集方式 |
|---|---|---|
| 独立完成率 | ≥ 55%（未用 L4/L5 即 AC） | `submission.hint_assisted IS FALSE AND verdict = 'AC'` |
| 提示有效性 | ≥ 60%（用 L3 后 30min 内 AC） | `agent_session.turns_json` × `submission.created_at` |
| 平均提示深度 | ≤ 2.8 | 各题 `max(level)` 的均值 |
| 失败用例有效率 | ≥ 70%（用户看失败用例后重交并 AC） | 连续两次提交的 verdict 变化 |
| 7 日留存解题 | ≥ 25% | 用户行为日志 |

> **指标口径**：统计「独立完成率」与「平均提示深度」时，排除被标记为硬编码/查表的提交（C7）。平台**不拦截**查表提交——它不排名、不进公开档案（§11），查表只坑自己；但用来评估教学效果的指标分母必须是干净的。

> "失败用例有效率"是这套教学模型的特有指标：如果用户看了失败输入仍然改不对，说明**提示缺位**或**失败信息表达不清**，而不是用户笨。这个数字低于 70% 时应该优先改提示与报错文案，而不是加题。

---

## 11. 明确不做（v1）

- 更多语言（C++/Java/JS/Rust）——接口留好，实现不做。
- Kafka / Pulsar（判题是任务队列，不是事件流平台）。
- 服务网格（Istio / Linkerd）——4 个服务，iptables 的复杂度买不到收益。
- CQRS / Event Sourcing——`judge_event` 的 append-only 已满足需求。
- gRPC bidi / client-streaming（违反 I3）。
- LLM 作为判题裁决（违反 I2）。
- GraphQL / tRPC 外层再包一层（proto 已是单一真源）。
- 竞赛、排名、社区、题解区。
- 移动端。
- 全文检索（先用 SQL LIKE）。
- 任何形式的爬虫。

---

## 12. 学习计划与复习调度

目的（§0.1）的必然延伸：**"教练"的下一句话是"你明天该练什么"。** 但这件事有一个陷阱——直接"按提交记录排题"会退化成刷题清单，因为**提交记录里没有知识**。

### 12.1 三个必须先想清楚的问题

| 问题 | 错误做法 | 正确做法 |
|---|---|---|
| 学的是什么？ | 以"题"为单位（做完 42 题 = 会双指针） | 以 **skill** 为单位（单调栈、二分边界、树形 DP…） |
| 学会了没有？ | `verdict = AC` 就算学会 | AC 只是信号之一，**用了 L5 的 AC 基本等于没学会** |
| 复习什么？ | 重做同一道题 | 重做同一道题会变成**记答案**，必须换同 skill 的**另一道题** |

第三条是这类系统最容易做错的地方：间隔重复在**可记忆的条目**上有效，在**可迁移的技能**上会失效——用户第二次做原题时 Recall 的是题解，不是方法。

### 12.2 知识单元：从 `approach_bucket` 升级

出题流水线已经产出了 `approach_bucket`（§6.3），把它正式化为 skill 图谱：

```
skill(id, name, parent_id, description)          -- 约 60~100 个，两级足够
problem_skill(problem_id, skill_id, weight)      -- 1~3 个 skill，权重 0.3~1.0
```

来源：出题时由 `reference_solution.optimal` + `approach_bucket` 反推，人工审核。**不单独调用 LLM 生成**——同一份信息不该算两遍。

### 12.3 掌握度信号（关键：AC 不是好信号）

| 信号 | 取值 | 说明 |
|---|---|---|
| 独立 AC（无提示） | 1.0 | 最强的学习证据 |
| L1/L2 后 AC | 0.8 | 方向对了，实现自己写 |
| L3 后 AC | 0.6 | 需要定位 bug 才过 |
| L4 后 AC | 0.35 | 骨架是别人给的 |
| L5 后 AC | 0.15 | 基本等于抄 |
| WA / TLE | 0.0 | 但**不惩罚尝试次数** |

**注意最后一条**：不要因为"提交了 8 次才 AC"就降低评价。挣扎后做对，往往比一次做对学得更多。把多次尝试当负面信号，是在惩罚真正在学习的用户——这是同类产品最常犯的错误。

**新用户没有提示数据怎么办**：回落到"提交次数 + 耗时"这两个弱信号，并标记 `low_confidence`，计划里少排强推。

### 12.4 调度算法（确定性，不用 LLM）

```
每次提交更新 user_skill：
  s = signal(verdict, hint_level)                     -- §12.3
  ability     ← ability + α·(s − ability)             -- 指数滑动平均，α = 0.3
  if 独立 AC:  stability ← max(stability, 1) × 2.0     -- 间隔翻倍
  elif hint≥L4: stability ← max(1, stability) × 0.5    -- 依赖提示则缩短
  due_at      ← today + stability 天

每日计划生成（同一天多次打开结果必须一致）：
  weak = user_skill ORDER BY ability ASC LIMIT 3
  due  = user_skill WHERE due_at <= today
  候选 = 该 skill 下（未 AC）或（AC 于 stability 天前）的题
         排除：近 7 天做过的题；排除：上次复习用的同一道题
  输出 2 道新题 + 2 道复习题，附理由
```

**为什么不用 LLM 排计划**：不可复现（今天和明天给不同计划）、无成本收益（规则本来就清楚）、且违反 I2 的精神——**裁决类逻辑不用模型，模型只负责表达**。

LLM 的位置只有一处：把 `weak/due` 这个结构化结果写成一句人话——"你上周的滑动窗口过了，但二分边界两次都是靠提示过去的，今天给你一道同类型的。"

### 12.5 冷启动

新用户没有任何数据，第一个计划必然是猜的。两条路：

1. **诊断小测**：10~15 道跨 skill 的题，按通过情况给 `ability` 初值（推荐，体验也好）；
2. **自评**：让用户选"我熟悉 / 听说过 / 没学过"，作为先验，`low_confidence` 标记。

不做第三条路（用 LLM 从零推测水平）——它给出的自信数字是假的。

### 12.6 数据模型增量

```sql
CREATE TABLE skill (
  id char(26) PRIMARY KEY,
  name varchar(64) NOT NULL,
  parent_id char(26),
  description text
);

CREATE TABLE problem_skill (
  problem_id char(26),
  skill_id char(26),
  weight numeric(3,2),
  PRIMARY KEY (problem_id, skill_id)
);

CREATE INDEX problem_skill_skill_idx ON problem_skill (skill_id);

CREATE TABLE user_skill (
  user_id char(26),
  skill_id char(26),
  ability numeric(4,3),
  stability_days numeric(6,2),
  due_at date,
  last_practiced_at timestamptz,
  confidence text CHECK (confidence IN ('low', 'normal')),
  PRIMARY KEY (user_id, skill_id)
);

CREATE INDEX user_skill_user_due_idx ON user_skill (user_id, due_at);

CREATE TABLE study_plan (
  id char(26) PRIMARY KEY,
  user_id char(26) NOT NULL,
  plan_date date NOT NULL,
  generated_at timestamptz NOT NULL DEFAULT now(),
  narrative text,
  UNIQUE (user_id, plan_date)
);

CREATE TABLE plan_item (
  plan_id char(26),
  ordinal integer,
  problem_id char(26) NOT NULL,
  kind text NOT NULL CHECK (kind IN ('new', 'review')),
  skill_id char(26),
  reason varchar(128),
  state text NOT NULL CHECK (state IN ('pending', 'done', 'skipped')),
  PRIMARY KEY (plan_id, ordinal)
);

-- P0 起记录学习信号。Run 与 Submit 必须分开存：Run 不产生 submission（§3.6），
-- 所以任何以 submission_id 为主键的表都装不下 Run 的行为。
CREATE TABLE run_event (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id char(26) NOT NULL,
  problem_id char(26) NOT NULL,
  problem_version_id char(26) NOT NULL,
  lang varchar(16) NOT NULL,
  case_count integer,        -- 本次 Run 跑了几个用例（样例 + 自定义输入）
  self_input_count integer,  -- 其中用户自定义输入的数量：主动验证假设的强信号
  all_passed boolean,
  compile_ms integer,
  elapsed_ms integer,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX run_event_user_problem_idx ON run_event (user_id, problem_id, created_at DESC);

-- 仅 Submit 级信号。主键 = submission_id 成立的前提是 Run 不写本表。
CREATE TABLE attempt_signal (
  submission_id char(26) PRIMARY KEY,
  user_id char(26) NOT NULL,
  problem_id char(26) NOT NULL,
  hint_level smallint NOT NULL DEFAULT 0,  -- 0 = 未用提示；1..5 = 到过的最高级别
  elapsed_sec integer,                     -- 首次 Run/Submit 到本次 Submit 的时长（按会话切分）
  attempt_no integer,                      -- 该用户在该题上的第几次 Submit
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX attempt_signal_user_problem_idx ON attempt_signal (user_id, problem_id, created_at DESC);
```

### 12.7 最重要的一条：现在建信号，不要现在建模型

**这个功能在你有几百个用户和上千条提交之前，任何「掌握度模型」都是噪声。** 但有一件事必须现在做——**把 `run_event` 与 `attempt_signal` 从第一天就开始写**。

具体到字段，紧迫性还不一样：

| 字段 | 何时开始有值 | 现在不写的后果 |
|---|---|---|
| `run_event`（Run 的独立事件表） | **第一天** | Run 不写 `submission`（§3.6），不单独建表就永久丢失 |
| `elapsed_sec` | **第一天** | 无法从其它数据推算 |
| `attempt_no` | **第一天** | 只能事后数 `submission`，跨题目就乱了 |
| `hint_level` | P3（提示上线后） | 之前恒为 0，晚加也不亏 |

> `run_count` **不再冗余存储**：它 = `count(run_event WHERE user_id, problem_id)`。存成计数字段会引入第二个真源（A2 的教训），聚合查询量级完全够用。

所以真正紧急的是**前三个**：它们从第一天就产生、且事后无法重建。等到做学习计划时才发现历史数据里只有 `verdict`，这个功能就得从零再攒三个月。

工程上的结论很直接：

| 现在做 | 以后做 |
|---|---|
| `attempt_signal` 落库（P0 起） | 能力估计模型（有数据之后） |
| `skill` / `problem_skill` 图谱（P1） | 间隔重复参数拟合 |
| 每日计划的**规则版**（P8） | 个性化难度预测 |
| 冷启动自评（P7） | 诊断性自适应测试 |

### 12.8 附带收益：题目难度会被数据纠正

`problem.difficulty` 现在是 LLM 标的，不可靠。有了 `attempt_signal` 之后，可以用真实通过率与提示使用率回归出**实测难度**，与 LLM 标注对比——差异大的题，通常是题面写得不清楚或用例有问题。这比人工抽查有效得多。

---

## 13. 待决清单

分三档。**A 档不解决会翻车**，必须在对应里程碑前定；B 档影响体验与成本；C 档可以推迟。

### 13.1 A 档：必须先定

| # | 问题 | 结论 | 截止 |
|---|---|---|---|
| A1 | ~~对抗用例会不会泄露 hidden case~~ | **已决（产品）**：隐藏用例在提交后**主动展示**失败输入（I14）——平台目的是教会用户，不是难住用户。LeetCode 同样展示失败用例。因此**保密性不构成质量来源**，用例强度改由 §5.3 变异测试证明。对抗用例仍是临时生成、不入评分库 | ✅ 已决 |
| A2 | ~~用户代码非确定性导致时 AC 时 WA~~ | **已决（产品）**：不做 `NONDETERMINISTIC` 特殊判决，对齐 LeetCode。**但保留"近时限重跑"**：仅当耗时 > 70% TL 时重跑至多 3 次取最小值，用于抑制机器抖动造成的假 TLE，与不确定性检测无关 | ✅ 已决 |
| A3 | **checker 本身写错 = 所有正确解被判 WA** | 每个 `CheckerFunc` 必须附带自测集：≥5 条"合法输出"（必须 AC）+ ≥5 条"非法输出"（必须 WA）。进 `quality.json`，自测不过不许发布 | P1 |
| A4 | **题目改版后历史提交怎么办** | `submission.problem_version_id` 冻结在提交时。用户档案区分 `AC(latest)` / `AC(stale)`，UI 提示"此题已更新到 v2，建议重做"。历史 AC 永不撤销 | P1 |
| A5 | **预生成的 L1/L2 提示可能是错的算法方向** | 提示由 `reference_solution.optimal` 反推生成；L1 的复杂度声明必须与 §7.3 实测一致，不一致报警；发布前人工抽检 3 题 | P2 |
| A6 | **代码塞进 MQ 消息体** | 消息体**只放信封**：提交类只带 `job_id`（≤ 128 字节）；`judge.result` 带 ID + verdict + 计时（≤ 2KB，见 §3.4）。代码/用例走 DB 与对象存储，失败用例大输出先写对象存储再回传 ref。RabbitMQ 只做调度信封 | P0 |
| A7 | **seccomp allowlist 与 Go/Python 运行时冲突**（配错 = 全量 RE） | P0 第一件事就是跑 `go build` 产物 + `python3` 在 go-judge 执行镜像中追踪所需 syscall（用独立调试环境运行 `strace -f -c`），把 allowlist 落成可复现脚本 | P0 |

### 13.2 B 档：影响体验/成本

| # | 问题 | 结论 | 截止 |
|---|---|---|---|
| B1 | 内存如何计量 | cgroup **峰值 RSS** + 语言系数（Go 1.3 / Python 1.5 / 基准 1.0），GC 抖动导致的虚高在系数里吸收 | P0 |
| B2 | 浮点比较 | 相对误差 `1e-9`，绝对下限 `1e-12`；`NaN`/`±Inf` 一律不相等（除非题面显式允许） | P1 |
| B3 | 代码/输出长度上限 | 代码 ≤ 64KB；stdout/stderr 各截断 64KB，超限 `RE` 并在 verdict 里注明 `output_limit` | P0 |
| B4 | 允许哪些 import | 仅**语言标准库白名单**；无网络、不能在编译期拉依赖。白名单进语言 profile | P0 |
| B5 | agent 上下文裁剪 | 代码 > 800 行时按"失败行 ± 40 行 + 全部函数签名"裁剪；trace 只保留失败前 20 步；历史对话超过 4 轮做摘要 | P3 |
| B6 | LLM 供应商故障降级 | 主模型失败 → 同模型重试 1 次 → 降级小模型 → 仍失败则返回"提示暂不可用"，**判题绝不受影响**（不同服务，已隔离） | P3 |
| B7 | 配额的具体数字 | 每日 token 上限、单次会话上限、提交频率（10 次/分钟/用户）。全部走配置，不硬编码 | P3 |
| B8 | SSE 事件节流 | 单次判题事件 ≤ 20 条（用例只推"第 k/N 组"里程碑，不逐条推）；客户端靠 `seq` 缺口检测触发回放 | P0 |
| B9 | `judge_event` 无限增长 | 保留 30 天明细，之后保留 1 条终态记录；先按 `created_at` 分批清理，保留 `(submission_id, seq)` 主键 | P0 |
| B10 | 两标签页并发点提示 | 同一 `(user, problem, version)` 一把 Redis 分布式锁（TTL 30s）；后到者返回"正在生成中"而非排队 | P3 |
| B11 | 幂等里 `normalize(code)` 的定义 | 只去**行尾空白**与 CRLF，**不去注释、不去空行**。去注释会让 `#` 字符串误伤，且用户改注释后本应算新提交 | P0 |
| B12 | 判题镜像与判决可复现 | `judge_event` 记录 `sandbox_image_digest` + `machine_factor`；镜像升级后历史判决仍可解释 | P0 |

### 13.3 C 档：可推迟

| # | 问题 |
|---|---|
| C1 | 题目难度如何标定（先人工标，有数据后用通过率回归） |
| C2 | 题目下架/归档状态（`published` 之外再加 `archived`） |
| C3 | Go 编译缓存（按 `code_hash` 缓存编译产物） |
| C4 | 抄袭检测（v1 不做，但 `code_hash` 与 AST 特征先留） |
| C5 | 判题完成后的离线通知（站内信/邮件） |
| C6 | 对象存储的孤儿 blob 回收（staging 题删除后） |
| C7 | 硬编码 / 查表检测：**只用于 §10.1 的指标口径过滤，不拦截提交**。判据是提交里出现长字面量常量且匹配已知用例的输入/输出哈希。放开拦截是刻意选择——见 C1 与 §11，本平台不排名 |
