# LeetGo 系统架构

> **文档定位**：本项目的大方向总纲与防跑偏基线（低频维护，不随代码细节逐日修改）。
> 架构定性：**单仓多二进制 + `core` 模块化单体 + 按硬边界拆分运行时进程**。

## 文档导航

| 用途 | 文件 |
|---|---|
| 工程规范、分层约束与目录结构 | [`AGENTS.md`](../AGENTS.md) |
| 当前实现进度与待办清单 | [`status.md`](status.md) |
| 分阶段 Feature 清单与里程碑 | [`roadmap.md`](roadmap.md) |
| 判题主链路与 go-judge 沙箱设计 | [`design/judge.md`](design/judge.md) |
| 数据设计原则与迁移纪律 | [`design/data.md`](design/data.md) |
| 精选 AI 能力设计（提示 FSM / 对抗用例） | [`design/ai.md`](design/ai.md) |
| 容量模型、压测与故障注入 | [`design/benchmark.md`](design/benchmark.md) |
| 部署拓扑与安全隔离原则 | [`guide/deploy.md`](guide/deploy.md) |
| 选型取舍与个人复盘笔记 | [`notes/`](notes/) |

---

## 0. 系统定位、能力边界与不变量

### 0.1 定位

> **LeetGo 是一个面向算法练习的在线判题与辅助学习平台。**
> 判题本身是手段，清晰可复现的失败反馈与可控的引导才是核心价值。

### 0.2 v1 核心能力边界

详细 Feature 拆解与验收标准见 [`roadmap.md`](roadmap.md)，此处只定大边界（核心主线：**确定性沙箱 `go-judge` × LLM Agent 的可执行验证闭环**）：

1. **账户与安全会话**：邮箱验证码注册/登录/重置密码、Access + Refresh 双 Token 轮换与防重放、防爆破限流、个人资料管理、管理员角色。
2. **题库与版本化管理**：公开题库分页与标签筛选、管理员发布/编辑/下架题目；编辑生成不可变新版本，下架保留历史提交可追溯性。
3. **同步代码试跑（Run）**：支持 Python / Go 公开样例与自定义 stdin 自由运行，走 `go-judge` 沙箱秒级同步返回，不污染提交历史。
4. **异步正式判题（Submit）**：提交与判题任务同事务落库（Outbox），经 RabbitMQ 由独立 Worker 在沙箱全量判题；首个失败即停并返回失败诊断，幂等写回终态，通过 SSE 通知页面。
5. **AI 特色能力（M3，必做项为 Eino 编排的 WA 诊断与评测；渐进式提示可选；自动化出题与 Hack 复核延后到远期，设计保留如下）**：
   * **自动化出题与边界攻击性样例生成**（管理员后台异步触发，用户侧无感）：免爬虫，基于 LLM 记忆还原题目并生成边界/极端攻击性样例；通过「结构化契约（可选多模型交叉比对）→ 暴力解与最优解沙箱对拍 → 常见错解卡点检验 → 盲解往返验证 → 失败回环修复」抵御幻觉，验证通过后落草稿供管理员发布。
   * **渐进式提示**：从 tag / 思路方向 → 核心不变量 → 行级微提示 → 伪代码 → 完整题解的多级确定性 FSM 提示。
   * **沙箱硬裁决 + LLM Hack 复核**：`go-judge` 负责确定性底线裁决；用例全过后可由 LLM 提出 Hack 反例并送沙箱与标程对拍验证（验证后交管理员审核，通过后随新题目版本发布，历史 AC 保留），外加可选非阻断 AI 代码点评。
   * **辅助 Debug**：用户选择 WA 提交后，Agent 按提交快照构造并验证反例，提示对应源码中的可疑行。
6. **统计与课程（远期演进）**：在核心主线稳定后逐步补充刷题统计、专题课程与复习推荐，早期只预留基础记录，不背重模型负担。

### 0.3 核心不变量（防跑偏红线）

| # | 不变量 | 理由 |
|---|---|---|
| I1 | 用户代码**只在** `go-judge` 沙箱内执行；业务代码禁止出现 `os/exec` | 唯一执行不可信代码的安全边界 |
| I2 | 判题裁决**只来自**确定性执行与比对；LLM 可提 Hack 反例或出题假设，但必须经沙箱真实执行与标程对拍验证才生效 | 反例可重放，根因提示供用户结合源码核查 |
| I3 | `core` 是**唯一**连接 PostgreSQL 的进程；其他进程均通过内部 gRPC 读写核心数据 | 收口 DB 权限与连接池，防多副本连接风暴 |
| I4 | `problem_version` **不可变**；历史提交永远绑定提交当刻的版本 | 判题结果可追溯、可复判 |
| I5 | Schema **只有一个真源**（`db/migrations/` 版本化 SQL）；`sqlc` 编译期校验，不用 ORM；生产禁止 `auto_migrate` | 防止 schema 漂移与隐式查询 |
| I6 | 公开契约与内部契约物理隔离：`api/user/v1`、`InternalSubmissionService` 等内部接口**永不出网** | 保护密码哈希与内部写权限 |
| I7 | 公开 API 只用 **unary + server-streaming**（HTTP 对应 SSE），不用 bidi / client-streaming | 保证 HTTP 与 gRPC 语义等价 |
| I8 | RabbitMQ 只做**可靠工作队列**（持久化 / Confirm / ACK / 重试 / DLQ），Redis Pub/Sub 只做**实时事件扇出** | 角色混用分别导致丢任务或连接爆炸 |
| I9 | 所有 MQ 消费者与结果回写接口**必须幂等**（先落库确认，再 ACK） | RabbitMQ 默认至少一次投递 |
| I10 | 正式判题 `WA` 必须返回首个失败用例的输入/期望/实际输出，超长诊断字段截断并标记；AI 服务不可用时**绝不影响**刷题与判题 | 核心教学反馈与故障域隔离 |
| I11 | `agent` 会话状态只存 Redis，进程内无状态；LLM 调用落库记账 | 支持多副本与成本/延迟归因 |

---

## 1. 服务拓扑与拆分原则

### 1.1 运行时拓扑

实线为当前已落地链路，虚线为后续阶段补齐链路（全部业务进程在同一 Go 仓库内，编译为独立二进制）：

```mermaid
flowchart LR
    Web["浏览器 SPA<br/>React 19 + Vite"]

    subgraph Public["公网接入层（无 DB 连接）"]
        API["api :8000 / :9000<br/>BFF：鉴权 / 限流 / 试跑 / SSE"]
    end

    subgraph Internal["内网核心层（永不出网）"]
        Core["core :9001<br/>领域数据 + Outbox 发布<br/>（唯一连 PostgreSQL）"]
        JudgeW["judge-worker ×N<br/>判题消费 / 比对 / 用例缓存"]
        MailW["mail-worker<br/>异步邮件发送"]
        Agent["agent（M3）<br/>WA 诊断与评测 / 可选提示"]
    end

    subgraph Sandbox["特权隔离执行层（禁公网）"]
        GoJudge["go-judge :5051<br/>namespace + cgroup v2 + seccomp"]
    end

    subgraph Infra["基础设施"]
        PG[("PostgreSQL 18<br/>唯一持久化真源")]
        Redis[("Redis 8<br/>会话 / 限流 / PubSub")]
        MQ[("RabbitMQ 4<br/>可靠任务队列")]
    end

    Web -->|"HTTP(protojson) / SSE"| API
    API -->|"内部 gRPC"| Core
    API --> Redis
    API -->|"同步试跑 gRPC"| GoJudge
    API -->|"发布邮件任务"| MQ
    API -.->|"内部 gRPC / 流式"| Agent

    Core --> PG
    Core -->|"Outbox 发布判题任务"| MQ
    Core -->|"判题状态扇出"| Redis

    MQ -->|"消费邮件"| MailW
    MQ -->|"消费判题任务"| JudgeW
    MQ -.->|"远期：出题与 Hack 复核"| Agent
    JudgeW -->|"编译 / 执行 gRPC"| GoJudge
    JudgeW -->|"拉任务与用例 / 幂等回写终态"| Core

    Agent -.->|"读取提交快照与标程 / 调用记账"| Core
    Agent -.->|"沙箱对拍验证"| GoJudge
    Agent -.->|"会话状态"| Redis
```

### 1.2 进程职责与资源画像

| 进程 | 职责 | 暴露范围 | 伸缩依据 | 资源画像 |
|---|---|---|---|---|
| `api` | 公网 BFF：鉴权、限流、代理 IP 解析、同步试跑、SSE 推送 | 公网 HTTP/gRPC | QPS / 长连接数 | 无状态、无 DB 连接 |
| `core` | 用户、题目、提交与判题任务状态机；Outbox 发布与终态幂等落库 | 仅内网 gRPC | DB 读写吞吐 | 无状态、IO 密集（唯一连 PG） |
| `judge-worker` | 消费判题队列、按版本缓存用例、调 `go-judge` 执行并比对、回写 `core` | 无暴露端口 | MQ 队列积压 | 无状态、无 DB 连接 |
| `mail-worker` | 消费邮件队列，发送验证码邮件（本地为模拟发送器） | 无暴露端口 | 队列积压 | 极轻、外部 SMTP IO |
| `go-judge` | 代码编译与运行沙箱（cgroup v2 + seccomp） | 仅内网 gRPC | 判题 CPU 并发 | 特权容器、CPU 密集、禁公网 |
| `agent`（M3） | WA 诊断、反例验证与评测，渐进式提示可选 | 内网 gRPC，远期出题与 Hack 复核再接入 MQ | 并发会话 / 任务数 | 外部 LLM 慢 IO、受配额约束 |

### 1.3 拆分原则：为什么这样拆，以及为什么不拆更细

所有进程拆分都必须满足至少一条物理硬边界：**安全/权限边界、资源伸缩轴冲突、故障域隔离、执行模型不同**。

* **必须拆出来的进程**：
  * `go-judge`：需要特权运行不可信用户代码，绝对不能与业务共享进程内存与凭据。
  * `judge-worker`：秒级~十几秒异步计算，按队列积压水平扩容，不持有 DB 连接池；异常重试与积压不影响在线接口。
  * `agent`（M3）与 `mail-worker`：强依赖外部慢公网 API（LLM / SMTP），必须独立出网权限与故障域，外部服务不可用时不影响刷题和判题。
  * `api` 与 `core` 分离：① 公网入口零 DB 凭据；② 公网登录爆破、JWT 验签与 SSE 长连接独立扩容，不拖垮 PostgreSQL 连接池；③ `bcrypt` 密码校验卸载在可横向扩容的 `api` 层，减轻 `core` 的 CPU 压力（代价是内网 `user.v1` 会向 `api` 返回密码哈希，因此 `core` 必须严格部署在可信内网）。
  * **试跑沙箱边界**：Run 长期保持 `api` 同步直调 `go-judge`（换取秒级体验），通过 `-auth-token` + Redis 用户限流 + 进程内并发槽控压，且绝不接触隐藏用例；生产环境将**试跑 `go-judge` 池与正式判题 `go-judge` 池物理分离**，避免高频试跑挤占正式判题算力。
* **刻意不拆的部分**：
  * **`user` / `problem` / `submission` 合在 `core`**：同库、读多写少、存在强本地事务与外键依赖（如提交时同事务锁定 `problem_version_id` 并写入 `judge_job` Outbox），拆成多服务只会引入分布式事务和样板 RPC。
  * **不单独拆 `judge` 控制面服务**：判题的真正瓶颈在执行层（`go-judge` 算力与 `judge-worker` 槽位），`core` 每次提交只做毫秒级的入库和终态回写。不拆库只拆控制面没有并发收益，反而破坏本地事务 Outbox。

### 1.4 高并发演进台阶

按瓶颈出现顺序演进，早期不提前引入复杂度：

1. **阶段 1（当前）**：每个 `core` 实例复用两条独立 AMQP 连接并行发布，仍在数据库事务内等待 Confirm。多副本补投通过 `FOR UPDATE SKIP LOCKED` 跳过已锁定任务。`judge-worker` 和 `go-judge` 可按队列积压水平扩容。
2. **阶段 2（吞吐继续上升）**：根据压测结果决定是否扩大发布连接池、将 Confirm 等待移出事务。若终态回写成为瓶颈，可改为投递 `q judge.result` 队列，由 `core` 按可控并发批量消费落库削峰。
3. **阶段 3（比赛级瞬时洪峰）**：将判题写入域（`submission` / `judge_job`）连同独立 PostgreSQL 实例一起从 `core` 拆出，实现物理写隔离。

---

## 2. 技术栈基线

### 2.1 当前已落地

| 层 | 选型 | 解决的问题 |
|---|---|---|
| 语言 | Go 1.27；判题支持 Go & Python 3 | 并发、静态类型与单二进制部署 |
| 服务框架 | Kratos v3（proto-first，HTTP + gRPC + HTTP SSE） | 单一契约驱动双协议，防接口漂移；SSE 推送判题终态 |
| 依赖注入 | Wire（编译期生成） | 零反射装配，边界清晰 |
| 数据库 | PostgreSQL 18 + `sqlc` + `pgx/v5` | 强事务、JSONB、类型安全 SQL、零 ORM 隐式行为 |
| 迁移 | `golang-migrate`（`embed.FS`） | 版本化 SQL 随二进制交付，`core -migrate-only` 可独立执行迁移 |
| 本地后端编排 | Docker Compose `app` profile | PostgreSQL、Redis、RabbitMQ 和 go-judge 有容器探针。Core 检查 gRPC Health，API 同时检查 gRPC Health 和 HTTP `/healthz` |
| 缓存 / 会话 | Redis 8（`go-redis` + Lua 脚本 + Pub/Sub） | 原子令牌轮换、防爆破限流、验证码与判题终态通知 |
| 消息队列 | RabbitMQ 4（quorum queue + `amqp091-go`） | Publisher Confirm、ACK、延迟重试与死信 |
| 沙箱执行器 | `go-judge`（gRPC，cgroup v2 + seccomp） | 替代自研沙箱，提供精确 CPU/内存计量与隔离 |
| Proto 工具链 | `buf`（lint + 代码生成 + OpenAPI） | 契约一致性与生成规范 |
| 测试 | `go test -race` + 真实 PG 隔离 schema（`make test-pg`） | 发现数据竞争，验证真实 SQL 语义 |
| 前端 | React 19 + Vite + TypeScript + TanStack Router/Query + Tailwind CSS 4 + CodeMirror 6 | 轻量 SPA、类型安全路由与代码编辑体验 |

### 2.2 后续阶段按需引入

| 阶段 | 组件 / 能力 | 用途 |
|---|---|---|
| M2 | 判题各阶段耗时打点（沿用已在各进程入口与判题/提交链路使用的 `log/slog` 结构化日志） | 定位编译、排队、执行与回写耗时 |
| M2.5（待确认） | Prometheus 指标端点 + Grafana 看板、Worker 消费健康检查、k6 压测脚本 | 压测与故障注入的量化依据，见 [`design/benchmark.md`](design/benchmark.md) |
| M3 | Eino ADK + LLM API + 沙箱对拍工具 | WA 诊断与反例验证、效果评测，可选渐进式提示 |
| 远期可选 | S3 兼容对象存储 / OTel 全链路追踪 | 超大用例体量外置 / 多服务分布式链路排查 |

**明确拒绝的组件**：Kafka（判题是工作队列而非日志流平台）、Service Mesh（进程数极少，无收益）、CQRS / Event Sourcing、ORM、gRPC bidi streaming、LLM 直接判题。

---

## 3. 契约与分层原则

* **契约目录（以仓库实际 `api/` 为准，本文不重复贴易过期的 proto 片段）**：
  * 公开契约：`api/auth/v1`、`api/problem/v1`（含 `ProblemService` 与 `RunService`）、`api/submission/v1`（`SubmissionService`）。
  * 内部契约（永不出网）：`api/user/v1`、`api/submission/v1`（`InternalSubmissionService`，后续判题拉任务/回写结果也归入内部契约）。
* **传输协议**：
  * `api` 同时暴露 HTTP `:8000` 与 gRPC `:9000`；HTTP 使用官方 `contrib/encoding/json/v3` 按 protobuf JSON 规则编码（lowerCamelCase、RFC3339 时间、枚举名），与生成的 `openapi.yaml` 保持一致。
  * 流式场景对外均以 HTTP SSE 提供（判题终态推送当前由 `api` 直接注册 Kratos HTTP Handler `GET /v1/submissions/{id}/events` 输出 `text/event-stream`；后续 `api ↔ agent` 内部流式输出采用 gRPC server-streaming）。
* **错误模型**：按领域在 `api/<domain>/v1/error_reason.proto` 声明错误原因枚举，业务层返回 Kratos 类型化错误，统一输出 `{ code, reason, message }`。
* **版本演进纪律**：proto 字段号只增不复用，删除必须 `reserved`；服务端容忍旧客户端缺字段。
* **代码分层规范**：`service`（DTO ↔ DO）→ `biz`（纯 DO 与用例）→ `data`（PO / sqlc），详见 [`AGENTS.md`](../AGENTS.md)。

---

## 4. 明确不做（v1 范围护栏）

为保证单人可控、核心工程做深，v1 明确排除以下内容（仅保留演进接口，不投入实现）：

* 更多编程语言（C++ / Java / JS / Rust）——v1 专注 Go 与 Python；
* 任何形式的爬虫（题源全部由管理员手工录题或 AI 记忆还原 + 沙箱验证生成）；
* 纯 LLM 口头判题（无沙箱执行验证直接裁决 AC/WA，违反 I2）；
* 执行期调试器变量 trace（如 `delve` / `ptrace`）与逐行变量快照对话；
* 多规模复杂度剖面曲线拟合与 `pprof`/`cProfile` 自动分析；
* 竞赛、排行榜、社区讨论区、题解区、抄袭检测、移动端、独立全文检索引擎；
* 独立 `judge` 控制面服务、早期对象存储（测试用例未达大体积前存 PostgreSQL）、Kafka、Service Mesh；
* 统计看板、专题课程与复习计划（归入远期迭代，不挤占核心主线）。
