# LeetGo

LeetGo 是一个基于 Go（Kratos v3）+ `go-judge` + React 19 构建的在线判题与 AI 辅助算法练习平台。
核心技术主线：**确定性沙箱（`go-judge`）× LLM Agent 的可执行验证闭环**。

> 本地启动、测试、代码生成与部署说明统一见 **[运行与部署指南](docs/guide/deploy.md)**；当前逐项进度见 **[实现进度](docs/status.md)**。

---

## Feature 概览

### 已实现（核心判题、刷题体验、双模式题库与四大 AI 能力）

* **本地全栈环境与 CI**：配置 `JWT_SECRET` 后用 `docker compose --profile app up -d --build --wait` 一键启动全栈（Nginx 前端、`go-judge`、独立迁移、五个后端进程及健康检查）；[GitHub Actions CI](.github/workflows/ci.yml) 并行执行 Go 竞态测试、PG/Redis/MQ 集成测试、Buf 契约与生成物检查、前端校验与构建；已产出[压测与故障注入报告](docs/benchmark/2026-12-26-m2.5-benchmark-and-fault-injection.md)。
* **账户与安全会话**：邮箱验证码注册/登录/重置密码、Access + Refresh 双 Token 轮换与防重放、7 组防爆破限流、个人资料与改密、管理员角色。
* **一题双模式（ACM + 核心代码）与版本化题库**：同一道题同时支持 ACM `stdin_stdout` 与 LeetCode 风格核心代码 `function` 模式（共用标准文本用例、驱动层对用户透明、草稿按 `mode:language` 隔离）；支持题号游标分页、模糊标题搜索、难度与标签筛选、Hot 100 专题分组视图、随机一题（优先未通过）、题目页上一题/下一题导航、收藏、最近练习与继续做题；`/admin` 支持公开/隐藏/边界三类用例录入、不可变改版（3 MiB 上限）、下架与保留原题号的幂等重新上架。
* **预置 Hot 100 双模式题库**：[db/seed/hot100.sql](db/seed/hot100.sql) 内置 100 道 Hot 100 经典题（943 组用例、200 份 Go/Python 参考标程、300 条 L1/L2/L4 渐进提示），全部通过真实 `go-judge` 沙箱 4 路交叉验证（3,772 次执行 100% AC），零 LLM Token 开箱即刷。
* **同步试跑与异步判题闭环**：支持 Python / Go 公开样例与自定义 stdin 试跑（Go 预热 `GOCACHE` 并单次编译复用）；正式提交支持 `request_id` 幂等、Redis Lua 原子防重与限流（SE 后可立即重提）、Outbox + RabbitMQ 可靠投递、64MB 按版本 LRU 用例缓存、首个失败即停、`x-delivery-limit=3` 指数退避重试与 `judge.dead` 死信 `SE` 兜底、长时间 `queued` 任务巡检对账、SSE 终态实时推送，以及 `go-judge` 沙箱回归自测集与分阶段耗时打点。
* **做题状态、历史恢复、个人笔记与刷题统计**：单调维护 `user_problem_status`；浏览器草稿自动保存、历史代码一键恢复到编辑器、题目页个人 Markdown/KaTeX 复盘笔记（自动保存与预览）；首页紧凑进度条与 `/account` 完整刷题统计看板（180 天热力图、连续刷题天数、难度/语言/裁决分布与标签掌握度）。
* **AI 辅助闭环（独立 `agent` 进程，未配 API Key 时优雅降级）**：
  * **WA 诊断**：选中 WA 提交后，Eino 编排后台 `verify_fix` 全量自证 AC 与 `compare_case` 沙箱对拍，通过 SSE 输出三层防剧透教学卡片与极简反例，带 Redis 每日配额、`k=1` 递进记忆与 `<user_code>` 提示词注入防护；
  * **纯 Go 自动化出题流水线**：`/admin` 支持 One-Shot 经典题直出与多阶段深度模式（Eino `compose.Graph`）、ACM + 核心代码双模式自动出题、60 KiB OLE 防线、错解反测（Mutation Testing）自动补边界用例，发布时原子入库双语标程与 L1/L2/L4 提示；
  * **L1–L5 渐进式提示 FSM**：严格由 Go 状态机驱动（Redis 保存 14 天进度），L1/L2/L4 零 LLM 成本直出，L3 结合实时代码生成带防剧透护栏的行级微提示，L5 需显式确认与冷却后展示标程；
  * **AC 后一键 LLM Hack 复核与候选用例池**：AC 提交可触发红队边界审查，经 `go-judge` 实证击穿后自动进入 `/admin`「Hack 候选用例」池，管理员一键采纳并原子发布新题目版本。

### 延后项（按学习项目定位暂不公网运营）

* **生产运营与公网加固**：公网部署、真实 SMTP 发信、浏览器会话 HttpOnly Cookie + CSRF 加固、全局过载背压、管理员受控重判与审计日志、用户管理后台、数据库定期备份/恢复演练与真机 LLM `scripts/eval` 对照归档（详见 [`docs/roadmap.md`](docs/roadmap.md)）。

---

## 简明架构

架构定性：**单仓多二进制 + `core` 模块化单体 + 按硬边界拆分运行时进程**（完整阐述见 [`docs/architecture.md`](docs/architecture.md)）：

```mermaid
flowchart LR
    Web["浏览器 SPA<br/>React 19 + Vite"]
    API["api<br/>公网 BFF：鉴权 / 限流 / 试跑 / SSE"]
    Core["core<br/>唯一连 PG：用户 / 题目 / 提交 / Outbox"]
    MailW["mail-worker<br/>异步邮件"]
    JudgeW["judge-worker<br/>判题消费 / 比对 / 用例缓存"]
    Agent["agent<br/>WA 诊断 / 渐进提示 / 自动出题 / Hack 复核"]
    GoJudge["go-judge<br/>代码执行沙箱"]
    PG[("PostgreSQL 18")]
    Redis[("Redis 8")]
    MQ[("RabbitMQ 4")]

    Web -->|"HTTP / SSE"| API
    API -->|"内部 gRPC"| Core
    API --> Redis
    API -->|"同步试跑"| GoJudge
    API -->|"邮件任务"| MQ
    API -->|"内部 gRPC / 流式"| Agent

    Core --> PG
    Core -->|"判题 / 出题任务"| MQ
    Core -->|"终态通知"| Redis

    MQ --> MailW
    MQ --> JudgeW
    MQ -->|"出题队列"| Agent
    JudgeW --> GoJudge
    JudgeW -->|"拉任务 / 幂等回写"| Core
    Agent --> Core
    Agent --> GoJudge
    Agent --> Redis
```

* **技术栈**：Go 1.27 · Kratos v3（proto-first）· Wire · Eino · PostgreSQL 18（`sqlc` + `pgx/v5` + `golang-migrate`）· Redis 8 · RabbitMQ 4 · `go-judge` · React 19 + Vite + TanStack Router/Query + CodeMirror 6。
* **核心边界**：`core` 是唯一连接 PostgreSQL 的进程；用户与生成代码只在 `go-judge` 沙箱执行（`internal/` 零 `os/exec`）；公开 HTTP 使用官方 protojson 编解码，内部契约永不出网。

---

## 仓库目录

```text
api/                  Protobuf 契约与生成代码（auth / user / problem / submission / agent）
cmd/                  五个服务入口（api / core / judge-worker / mail-worker / agent）及短时探针 healthcheck
configs/              api 与 core 本地非敏感配置
db/                   版本化迁移（schema 唯一真源）、sqlc 查询与题库种子（含 Hot 100）
docker/go-judge/      go-judge 执行镜像与预热 GOCACHE 编译脚本
docs/                 架构蓝图、模块设计、压测报告、部署指南、进度与个人复盘笔记
internal/             Go 业务与基础设施分层（core 领域层 / api 鉴权与网关 / judge / judgeworker / mail / agent）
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
