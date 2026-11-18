# LeetGo 系统架构

> 状态：定稿 v1.15 · 范围：服务拓扑、技术栈、公开契约、判题链路、消息拓扑、沙箱、出题流水线、提示系统、数据模型、部署、里程碑
> v1.15 变更：主库切换到 PostgreSQL，更新全栈稳定版基线，并按新版 Kratos、RabbitMQ 和 go-judge 的实际接口修订相关契约。
> 本文是**实施基线**，不是评审意见。文中所有"必须/MUST"项都是不变量，改动需走 ADR。

---

## 文档索引

正文只保留总览；分册沿用原章节号，跨文件的「见 §X」按本表定位。

| 章节 | 内容 | 文件 |
| --- | --- | --- |
| §0 | 系统定位与不变量 | 本文 |
| §1 | 服务拓扑与技术栈 | 本文 |
| §2.1–2.5 | 公开契约：分层、传输、proto、错误模型、版本纪律 | 本文 |
| §2.6 | 编辑器能力的边界 | `notes/rationale.md` |
| §3 | 判题主链路 | `design/judge.md` |
| §3.8 | 两个被误判的性能问题 | `notes/rationale.md` |
| §4 | 执行器：go-judge | `design/judge.md` |
| §4.0、§4.10 | Docker 不是沙箱；被否决的执行器方案 | `notes/rationale.md` |
| §5 | 出题流水线 | `design/content.md` |
| §6 | 提示系统 | `design/content.md` |
| §7 | 对抗用例与复杂度剖面 | `design/content.md` |
| §7.2 | LLM 是反例搜索器，不是法官 | `notes/rationale.md` |
| §8 | 数据模型、存储选型、sqlc、迁移纪律 | `design/data.md` |
| §8.4、§8.6 | 迁移工具选型；sqlc 与 ent 的对比 | `notes/rationale.md` |
| §9 | 部署 | `guide/deploy.md` |
| §10 | 里程碑与验收 | `roadmap.md` |
| §11 | 明确不做（v1） | 本文 |
| §12 | 学习计划与复习调度 | `design/learning-plan.md` |
| §13 | 待决清单 | `roadmap.md` |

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
