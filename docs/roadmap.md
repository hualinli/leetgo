# Feature 清单与里程碑

> 本文维护项目的**分阶段 Feature 清单与可测验收标准**；当前逐项开发进度与手头问题见 [`status.md`](status.md)，架构边界见 [`architecture.md`](architecture.md)。

---

## M0：核心底座（已完成）

> 详细完成项见 [`status.md`](status.md)。

* 账户鉴权与安全会话（验证码注册/登录/重置密码、双 Token 轮换防重放、双层原子限流、管理员角色）；
* 公开题库（题号游标分页、标签筛选）与 `/admin` 题目管理后台（发布、不可变改版、下架）；
* Python / Go 同步沙箱试跑（`go-judge` + 预热只读 `GOCACHE` + `copyOutCached` 产物复用 + Redis 限流）；
* 正式提交落库与 `judge_job` Outbox 投递到 RabbitMQ。

---

## M1：正式判题最小闭环（已完成）

> 详细完成项见 [`status.md`](status.md)；已完成本地 `go-judge` 与 RabbitMQ 真机链路实测。

目标：跑通「用户提交 → MQ → `judge-worker` 沙箱全量判题 → 幂等写回 `core` → 页面展示裁决与失败用例」完整链路。

### Feature 清单

* **隐藏测试用例支持**：`test_case` 列重命名为 `input / expected`，支持 `sample / hidden / edge` 内联存储（保留可选 `*_ref` 扩展位），并已在 `db/seed/problems.sql` 为种子题幂等补充 9 条隐藏与边界用例（`/admin` 界面维护隐藏用例放 M2）。
* **`core` 内部判题契约**：扩展 `InternalSubmissionService`，提供 `GetJudgeTask`、`ListProblemVersionTestCases`、`ReportJudgeResult`；`submission` 补充耗时、内存、通过数/总数、编译输出、首个失败用例（单字段 4KB UTF-8 安全截断）与 `judged_at`（支持 `'OLE'`），终态采用 `WHERE s.state = 'queued'` 条件原子幂等写入。
* **`cmd/judge-worker` 进程**：消费 `judge.submit.normal` 瘦消息 `{"job_id":"..."}`，按 `problem_version_id` 维护默认 64MB 本地 LRU 用例缓存，复用 `internal/judge.Runner.Judge` 调 `go-judge` 编译并串行跑全量用例（首个失败即停、Python 编译期 `SyntaxError` 判 `CE`），收到 `core` 落库确认后 `basic.ack`，支持 `SIGTERM` 排空在飞任务后优雅停机。
* **前端结果展示（第一版轮询）**：提交后前端在互斥的「试跑 / 提交」面板短轮询 `GET /v1/submissions/{id}`，终态时展示裁决、耗时/内存、编译诊断与首个失败用例（输入 / 期望 / 实际 / stderr）。

### 验收标准

* 提交覆盖 `AC`、`WA`（首个失败即停并返回完整失败用例）、`CE`、`TLE`、`RE` 五种结果；
* 模拟同一 `job_id` 重复投递，数据库只保留首次有效终态且 Worker 正常 ACK；
* `go test ./...`（含 `-race ./internal/judge ./internal/judgeworker`）、`make test-pg` 与 `web` 检查全绿。

---

## M2：判题加固、实时体验与可观测（已完成）

目标：把 OJ 核心链路打磨到生产级容错与面试可深挖的工程深度。

### Feature 清单

* **队列容错与死信兜底（已完成）**：`judge.submit.normal` 已配 `x-delivery-limit=3`、`x-dead-letter-strategy=at-least-once` 与 `x-overflow=reject-publish`；`judge-worker` 瞬断按 `x-delivery-count` 指数退避并用 `basic.reject(true)` 重投，独立通道消费 `judge.dead`（`x-delivery-limit=-1`）将仍为 `queued` 的毒消息/超时任务原子标记为 `failed / SE`。
* **做题状态与提交历史（已完成）**：新增 `user_problem_status` 稀疏派生表（通过终态可写 CTE 单调更新，`SE` 不写入）与 `submission_user_problem_created_idx` 索引，提供 `GET /v1/users/me/problem-statuses`（含题号/标题/难度）及 `GET /v1/submissions`（`(created_at DESC, id DESC)` 组合键游标分页）；前端已落地首页方案 A 状态列与按 AC 时间倒序「已通过」Tab、题面文字勋章，以及题面页左侧「提交记录」分页列表与点击查看只读源码/诊断详情。
* **提交防刷与防重（已完成）**：`api` 网关对 `POST /v1/submissions` 前置校验入参后，通过单条 Redis Lua 脚本原子执行 **10 次/分钟/用户** 限流与 **10 秒同代码防重**（防重命中不扣减配额，拒绝统一返回 `429` + `Retry-After`，下游失败按 token 原子回滚防重占位，Redis 不可用 `503` fail-closed，前端提示区分防重与限流）。
* **后台体验完善（已完成）**：后端新增管理员列表 `GET /v1/admin/problems`（状态筛选 + 游标分页）、完整详情 `GET /v1/admin/problems/{slug}`（含 `hidden_cases / edge_cases` 及当前版本号）与幂等恢复 `POST /v1/admin/problems/{slug}/restore`，放开下架期编辑改版并在版本落库前校验合并用例 3 MiB 上限；前端 `/admin` 接入公开/隐藏/边界三类用例分组 Tab、可折叠卡片、旧草稿向后兼容、按状态筛选、下架期编辑标识与一键重新上架，并修复公开首页路由缓存失效。
* **判题终态推送（已完成）**：`core` 落库后通过 Redis Pub/Sub 发送提交 ID，`api` 提供 `GET /v1/submissions/{id}/events`，校验归属后订阅并重查。浏览器断线时先查详情，再按需退避重连。
* **自定义输入与重跑（已完成）**：Python / Go 支持自定义 stdin，用户可用失败输入直接试跑当前编辑器里的代码。
* **Outbox 补投（已完成）**：空闲分发器每 15 秒扫描待投任务，可接手其他副本在提交事务后遗留的记录。
* **判题器回归自测集与打点（已完成）**：`internal/judge/regression_test.go`（`make test-judge`）覆盖 Python / Go `AC / WA / TLE / MLE / RE / CE / OLE / fork bomb / 无限睡眠` 与预热编译耗时；`judge-worker` 以 `job_id` / `submission_id` 为关联键记录 `received_at`、`reported_at`、`cache_hit`、`compile_ms`、`exec_ms`、`report_ms`、`total_ms`（与库内 `created_at / published_at / judged_at` 拼出端到端分段，字段见 [`design/benchmark.md`](design/benchmark.md#3-打点字段)）。

### 验收标准

* 判题器自测集 100% 通过，Go 预热编译耗时稳定在百毫秒级（目标 P95 < 500ms）；
* 模拟 `go-judge` 故障触发重试与死信，提交最终落 `failed / SE`，不永久卡死在 `queued`；
* SSE 断线重连后能正确拿到终态。

---

## M2.5：可运维、可证明（生产化与压测）

目标：把「功能闭环」推进到「能一键部署、能观测、有数据」。先做可观测，再压测，再根据瓶颈优化。压测方案见 [`design/benchmark.md`](design/benchmark.md)。

> 标「待确认」的项会引入需要单独部署或运维的组件、外部服务或修改公开契约，按仓库规范先确认再实施。

### Feature 清单（建议顺序）

1. **后端编排已完成**：Compose 的 `app` profile 已包含中间件、go-judge、一次性迁移和四个后端进程，已通过本地容器启动验证。前端仍单独启动。下一步容器化前端，由反向代理提供静态文件并转发 `/v1`，关闭 SSE 端点缓冲。执行器还需锁定 `go-judge` 镜像 digest，在 compose 中开启 `-auth-token` 并显式设定 `-tmp-fs-param`。
2. **CI（暂缓）**：接入远程仓库后再安排 GitHub Actions，覆盖 `go test -race ./...`、`make test-pg`（PostgreSQL service container）、`buf lint` / `buf breaking`、生成物漂移检查（`make all` 后 `git diff --exit-code`）、`web` 的 typecheck / test / lint。
3. **独立迁移入口（已完成）**：`core -migrate-only` 执行内嵌迁移后退出。生产环境按[独立迁移步骤](guide/deploy.md#独立迁移)先备份，再迁移，成功后以 `CORE_AUTO_MIGRATE=false` 启动服务。
4. **可观测（待确认：引入 Prometheus + Grafana）**：已有基础设施和 API、Core 端点健康检查。待补 Worker 消费健康检查和各进程的 `/metrics`。核心指标为判题分阶段耗时直方图、裁决分布、Outbox 未发布积压与滞后、队列深度与死信数、试跑槽位占用与 429 数、SSE 在线连接数。不引入时，退而用结构化日志 + SQL + RabbitMQ 管理 API 完成压测统计。
5. **压测与故障注入**：按 [`design/benchmark.md`](design/benchmark.md) 跑提交链路、试跑、SSE 与故障注入四组场景，产出 `docs/benchmark/` 下的报告，至少完成一轮「定位瓶颈 → 优化 → 前后对比」（预期候选：Outbox 发布池排队、每条 SSE 独立 Redis 订阅）。
6. **标程准备**：已落地 28 道种子题，为 M3 选定的题目准备标程。
7. **上线演示（待确认：服务器与域名）**：单机部署 + HTTPS + 演示账号；README 首屏放演示链接、提交到出结果的 GIF 与关键压测数字。
8. **生产安全补齐（待确认）**：真实邮件发送器（SMTP 或第三方发信服务，邮件日志不打印验证码）；刷新令牌迁至 HttpOnly Cookie + CSRF 防护，或暂保留现状并补严格 CSP（前者改公开契约与前端会话层，工作量较大）。

### 验收标准

* 后端启动：按[部署指南](guide/deploy.md)配置 JWT 密钥，执行 `docker compose --profile app up -d --build --wait`。迁移任务成功退出，API 和 Core 通过健康检查。
* 端到端验收（暂缓）：准备题目并启动前端后，完成注册 → 试跑 → 提交 → SSE 收到终态。
* CI 验收（暂缓）：PR 检查全部通过，生成物漂移会导致检查失败。
* 压测报告包含环境说明、各场景 P50 / P95 / P99、判题吞吐扩展曲线、洪峰排空时间和至少一轮优化前后对比；
* 故障注入结论为「提交零丢失、终态零重复、无永久 `queued`」，并给出各故障的恢复时间。

---

## M3：AI 特色能力闭环（独立 `agent` 服务）

目标：围绕「**`go-judge` 确定性沙箱 × LLM Agent 可执行验证闭环**」，**先把一项能力做透并拿出评测数据**，再视时间扩展，详见 [`design/ai.md`](design/ai.md)。半成品的 AI 功能不进入主分支的对外介绍。

### Feature 清单

**必做**

1. **WA 诊断：从 WA 到修改后重跑**：先为「区间和查询」准备版本化标程与 Go 侧输入校验函数。在 `cmd/agent` 用 Eino 编排模型与 `compare_case(input)`，绑定用户选中的提交快照，展示经对拍验证的反例，复用自定义 stdin 重跑当前代码。本阶段接通配额、超时取消和经 `core` 写入的 `llm_call` 记账。
2. **诊断评测报告**：用已知错解对照评测「一次提示」与「多轮工具对拍」，输出反例复现率、提示指错次数、端到端耗时与 token 成本，并做正确实现的防幻觉对照。

**可选（必做完成且有余力时）**

3. **渐进式提示（L1～L5）**：按用户和题目版本在 Redis 保存解锁进度。L3 基于已有失败记录调用一次模型，返回行级微提示；其余层级使用预置内容，成本低。
4. **扩展辅助 Debug**：根据评测结果增加题目，再分别定义 RE、TLE 的验证条件。

**延后到远期（保留设计，不排期）**

5. **免爬虫自动化出题与边界攻击性样例**：单独一项就接近一个完整项目（结构化契约 → 双解对拍 → 错解卡点 → 盲解往返 → 回环修复 → 草稿审核），放在 WA 诊断稳定之后。
6. **沙箱硬裁决 + LLM Hack 复核**：AC 后异步消费 `q agent.hack`，复用 WA 诊断的 `compare_case` 工具，复现后交管理员审核并随新版本发布。

### 验收标准

* **WA 诊断验收**：从提交 A 的 WA 发起诊断，验证提示行号对应 A，反例可用 A 重放。修改编辑器代码后，用同一输入重跑并核对输出。取消或耗尽预算时停止新增实验。
* 评测报告覆盖至少一组已知错解（Go 与 Python），并包含正确实现的防幻觉对照；
* 关闭 `agent` 或模拟 LLM 故障时，用户注册、刷题、试跑与正式判题 100% 不受影响；
* 每个标为「已验证」的反例都可追溯到对应版本的沙箱对拍记录。

---

## 远期探索（v1 之后按需补充）

* **统计、专题课程与学习计划**：刷题统计看板、专题题单/课程、按知识点（skill）追踪掌握度与「同考点换新题」复习调度；
* **AI 延后项**：自动化出题与 LLM Hack 复核；
* **管理与运营**：管理员用户管理页；
* **高并发演进**：每个 `core` 已有两条独立 AMQP 发布连接。根据 M2.5 压测中的发布排队时间和数据库连接占用，决定是否扩大连接池或将 Confirm 等待移出数据库事务。其他候选项包括将 SSE 改为实例级单订阅扇出、试跑与正式判题 `go-judge` 池分离、Worker 回写改走 `q judge.result` 异步批量削峰、超大测试用例迁 S3 兼容对象存储、判题域分库拆分、OTel 全链路追踪。

---

## 实施前待敲定的小参数（做到对应阶段再定）

| 阶段 | 待定项 | 默认方向 |
|---|---|---|
| M2.5 | 可观测方案 | 待确认是否引入 Prometheus + Grafana；不引入则用结构化日志 + SQL 统计 |
| M2.5 | 浏览器会话加固 | HttpOnly Cookie + CSRF，或保留现状 + 严格 CSP（需权衡工作量） |
| M2.5 | 压测工具 | 默认 k6（SSE 场景用 Go 写的小客户端补充） |
| M3 | WA 诊断模型与单次预算 | 先定模型轮数、沙箱执行次数与总耗时上限，再根据评测调整 |
| 远期 | 自动化出题校验模式默认值 | 默认单强模型 + 双解对拍 + 盲解验证，严格模式按需开双模型契约交叉比对 |
