# LeetGo

LeetGo 是一个基于 Go（Kratos v3）+ `go-judge` + React 19 构建的在线判题与 AI 辅助算法练习平台。
核心技术主线：**确定性沙箱（`go-judge`）× LLM Agent 的可执行验证闭环**。

> 本地启动、测试、代码生成与部署说明统一见 **[运行与部署指南](docs/guide/deploy.md)**；当前逐项进度见 **[实现进度](docs/status.md)**。

---

## Feature 概览

### 已实现（M0 至 M2 及部分 M2.5）

* **本地全栈环境**：配置 JWT 密钥后用 `docker compose --profile app up -d --build --wait` 一键启动全栈（含 Nginx 前端、`go-judge`、独立迁移、后端及消费就绪健康检查）。
* **[持续集成](.github/workflows/ci.yml)**：配置了 Go 竞态测试、真实中间件集成测试、契约与生成物检查、前端测试与构建。
* **账户与安全会话**：邮箱验证码注册/登录/重置密码、Access + Refresh 双 Token 轮换与防重放、登录限流、个人资料与改密、管理员角色。
* **题库与版本化管理**：公开题库（题号游标分页、标签筛选）、`/admin` 管理后台（发布、公开/隐藏/边界三类用例录入与不可变改版、合并用例 3 MiB 上限校验、按状态筛选、下架与下架期编辑、保留原题号的幂等重新上架）。
* **同步代码试跑（Run）**：Python / Go 公开样例与自定义 stdin 自由运行，支持失败输入一键重跑当前代码，经 `go-judge` 沙箱秒级返回（Go 预热 `GOCACHE`、一次编译复用跑全部样例），不写入提交历史。
* **正式提交与全量判题（Submit）**：`api` 网关支持 10 次/分钟用户限流与 10 秒同代码防重（Redis Lua 原子执行）；提交与 `judge_job` 同事务落库并固定题目版本；`core` 经 Outbox 发往 RabbitMQ；`judge-worker` 消费队列、按题目版本缓存（64MB LRU）全量用例（含 `hidden / edge`）、调 `go-judge` 首个失败即停并条件原子幂等写回 `core`，具备 `x-delivery-limit=3` 指数退避重试与 `judge.dead` 死信 `failed / SE` 兜底；题目页通过 SSE 实时展示裁决、耗时/内存与首个失败用例详情。
* **做题状态与提交历史**：判题终态通过单条可写 CTE 单调维护 `user_problem_status`（排除 `SE`）；支持首页方案 A 做题状态图标、按首次 AC 时间倒序的「已通过」视图、题面状态勋章，以及每道题的个人提交记录游标分页与源码/诊断回看。
* **判题回归与耗时打点**：已提供真实沙箱回归自测集和分阶段耗时日志。

### 规划与开发中（M2.5–M3，详见 [`docs/roadmap.md`](docs/roadmap.md)）

* **M2.5 可运维、可证明**：压测与故障注入报告（方案见 [`docs/design/benchmark.md`](docs/design/benchmark.md)）、M3 标程准备、CI 远程验收；上线演示与生产安全加固暂缓。
* **[M2.6 用户体验、业务可靠性与生产运维](docs/roadmap.md#m26用户体验业务可靠性与生产运维)**：保存草稿与恢复练习，支持系统错误后重试，补齐提交幂等、异常任务对账、受控重判、过载保护、告警与恢复演练。
* **M3 AI 特色能力（独立 `agent` 服务）**：
  * **WA 诊断（必做）**：用户选中一次 WA 提交后，由 Eino 编排沙箱对拍，给出可重放的反例和针对提交快照的行级提示，并产出评测报告；
  * **多级渐进式提示 FSM（可选）**：从 tag 到题解 L1–L5 分级引导；
  * **自动化出题、LLM Hack 复核（延后到远期）**：保留设计，待 WA 诊断稳定后再排期。
* **远期演进**：刷题统计、专题课程与按知识点追踪的学习计划。

---

## 简明架构

架构定性：**单仓多二进制 + `core` 模块化单体 + 按硬边界拆分运行时进程**（实线为已落地链路，虚线为规划链路，完整阐述见 [`docs/architecture.md`](docs/architecture.md)）：

```mermaid
flowchart LR
    Web["浏览器 SPA<br/>React 19 + Vite"]
    API["api<br/>公网 BFF：鉴权 / 限流 / 试跑 / SSE"]
    Core["core<br/>唯一连 PG：用户 / 题目 / 提交 / Outbox"]
    MailW["mail-worker<br/>异步邮件"]
    JudgeW["judge-worker<br/>判题消费 / 比对 / 用例缓存"]
    Agent["agent（M3）<br/>WA 诊断与评测 / 可选提示"]
    GoJudge["go-judge<br/>代码执行沙箱"]
    PG[("PostgreSQL 18")]
    Redis[("Redis 8")]
    MQ[("RabbitMQ 4")]

    Web -->|"HTTP / SSE"| API
    API -->|"内部 gRPC"| Core
    API --> Redis
    API -->|"同步试跑"| GoJudge
    API -->|"邮件任务"| MQ
    API -.->|"内部 gRPC / 流式"| Agent

    Core --> PG
    Core -->|"判题任务"| MQ
    Core -->|"终态通知"| Redis

    MQ --> MailW
    MQ --> JudgeW
    MQ -.->|"远期：出题与 Hack 复核"| Agent
    JudgeW --> GoJudge
    JudgeW -->|"拉任务 / 幂等回写"| Core
    Agent -.-> Core
    Agent -.-> GoJudge
    Agent -.-> Redis
```

* **技术栈**：Go 1.27 · Kratos v3（proto-first）· Wire · PostgreSQL 18（`sqlc` + `pgx/v5` + `golang-migrate`）· Redis 8 · RabbitMQ 4 · `go-judge` · React 19 + Vite + TanStack Router/Query + CodeMirror 6。
* **核心边界**：`core` 是唯一连接 PostgreSQL 的进程；用户代码只在 `go-judge` 沙箱执行；公开 HTTP 使用官方 protojson 编解码，内部契约永不出网。

---

## 仓库目录

```text
api/                  Protobuf 契约与生成代码（auth / user / problem / submission）
cmd/                  四个服务入口（api / core / judge-worker / mail-worker）及短时探针 healthcheck
configs/              api 与 core 本地非敏感配置
db/                   版本化迁移（schema 唯一真源）、sqlc 查询与题库种子
docker/go-judge/      go-judge 执行镜像与预热 GOCACHE 编译脚本
docs/                 架构蓝图、模块设计、部署指南、进度与个人复盘笔记
internal/             Go 业务与基础设施分层（core 领域层 / api 鉴权与网关 / judge / judgeworker / mail）
web/                  React 19 前端应用
openapi.yaml          由 proto 生成的公开 HTTP OpenAPI 契约
```

---

## 文档导航

| 文档 | 说明 |
|---|---|
| [`docs/guide/deploy.md`](docs/guide/deploy.md) | 本地启动、环境变量、代码生成、测试、Docker 与生产隔离 |
| [`docs/architecture.md`](docs/architecture.md) | 系统架构总纲、服务拆分原则、核心不变量与演进台阶 |
| [`docs/roadmap.md`](docs/roadmap.md) | M0–M3 分阶段 Feature 清单与验收标准 |
| [`docs/status.md`](docs/status.md) | 当前开发进度与待办问题 |
| [`docs/design/judge.md`](docs/design/judge.md) | 试跑与正式判题链路、消息拓扑与 `go-judge` 配置 |
| [`docs/design/data.md`](docs/design/data.md) | 存储分工、核心表不变量与迁移纪律 |
| [`docs/design/ai.md`](docs/design/ai.md) | WA 诊断与评测、可选渐进式提示，以及远期出题与 Hack 复核设计 |
| [`docs/design/benchmark.md`](docs/design/benchmark.md) | 容量模型、压测场景与指标、故障注入与报告模板 |
| [`docs/notes/`](docs/notes/) | 技术选型取舍与模块复盘笔记（鉴权、Outbox、判题闭环与死信兜底） |
| [`web/README.md`](web/README.md) | 前端技术栈、路由与本地命令 |
| [`AGENTS.md`](AGENTS.md) | 仓库代码规范、分层约束与生成物规则 |
