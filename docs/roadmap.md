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

## M2：判题加固、实时体验与可观测（进行中）

目标：把 OJ 核心链路打磨到生产级容错与面试可深挖的工程深度。

### Feature 清单

* **队列容错与死信兜底（已完成）**：`judge.submit.normal` 已配 `x-delivery-limit=3`、`x-dead-letter-strategy=at-least-once` 与 `x-overflow=reject-publish`；`judge-worker` 瞬断按 `x-delivery-count` 指数退避并用 `basic.reject(true)` 重投，独立通道消费 `judge.dead`（`x-delivery-limit=-1`）将仍为 `queued` 的毒消息/超时任务原子标记为 `failed / SE`。
* **做题状态与提交历史（已完成）**：新增 `user_problem_status` 稀疏派生表（通过终态可写 CTE 单调更新，`SE` 不写入）与 `submission_user_problem_created_idx` 索引，提供 `GET /v1/users/me/problem-statuses`（含题号/标题/难度）及 `GET /v1/submissions`（`(created_at DESC, id DESC)` 组合键游标分页）；前端已落地首页方案 A 状态列与按 AC 时间倒序「已通过」Tab、题面文字勋章，以及题面页左侧「提交记录」分页列表与点击查看只读源码/诊断详情。
* **提交防刷与防重（已完成）**：`api` 网关对 `POST /v1/submissions` 前置校验入参后，通过单条 Redis Lua 脚本原子执行 **10 次/分钟/用户** 限流与 **10 秒同代码防重**（防重命中不扣减配额，拒绝统一返回 `429` + `Retry-After`，下游失败按 token 原子回滚防重占位，Redis 不可用 `503` fail-closed，前端提示区分防重与限流）。
* **后台体验完善（已完成）**：后端新增管理员列表 `GET /v1/admin/problems`（状态筛选 + 游标分页）、完整详情 `GET /v1/admin/problems/{slug}`（含 `hidden_cases / edge_cases` 及当前版本号）与幂等恢复 `POST /v1/admin/problems/{slug}/restore`，放开下架期编辑改版并在版本落库前校验合并用例 3 MiB 上限；前端 `/admin` 接入公开/隐藏/边界三类用例分组 Tab、可折叠卡片、旧草稿向后兼容、按状态筛选、下架期编辑标识与一键重新上架，并修复公开首页路由缓存失效。
* **判题终态推送（已完成）**：`core` 落库后通过 Redis Pub/Sub 发送提交 ID，`api` 提供 `GET /v1/submissions/{id}/events`，校验归属后订阅并重查。浏览器断线时先查详情，再按需退避重连。
* **自定义输入与重跑（已完成）**：Python / Go 支持自定义 stdin，用户可用失败输入直接试跑当前编辑器里的代码。
* **Outbox 补投（已完成）**：空闲分发器每 15 秒扫描待投任务，可接手其他副本在提交事务后遗留的记录。
* **判题器回归自测集与打点**：固定自测集覆盖 `AC / WA / TLE / MLE / RE / CE / OLE / fork bomb / 无限睡眠`；记录编译、排队、执行与回写耗时日志；锁定 `go-judge` 镜像 digest 并开启 `-auth-token`。

### 验收标准

* 判题器自测集 100% 通过，Go 预热编译耗时稳定在百毫秒级（目标 P95 < 500ms）；
* 模拟 `go-judge` 故障触发重试与死信，提交最终落 `failed / SE`，不永久卡死在 `queued`；
* SSE 断线重连后能正确拿到终态。

---

## M3：AI 特色能力闭环（独立 `agent` 服务）

目标：围绕「**`go-judge` 确定性沙箱 × LLM Agent 可执行验证闭环**」落地 4 项差异化能力，详见 [`design/ai.md`](design/ai.md)。

### Feature 清单（建议实施顺序）

1. **首个里程碑：从 WA 到修改后重跑**：先为「区间和查询」准备版本化标程与 Go 侧输入校验函数。在 `cmd/agent` 用 Eino 编排模型与 `compare_case(input)`，绑定用户选中的提交快照，展示经对拍验证的反例，复用自定义 stdin 重跑当前代码。本阶段接通配额、超时取消和经 `core` 写入的 `llm_call` 记账。
2. **渐进式提示（L1～L5）**：按用户和题目版本在 Redis 保存解锁进度。L3 基于已有失败记录调用一次模型，返回行级微提示；其余层级使用预置内容。
3. **扩展辅助 Debug**：根据对照评测结果增加题目，再分别定义 RE、TLE 的验证条件。
4. **免爬虫自动化出题与边界攻击性样例**（管理员 `/admin` 异步触发，用户侧无感）：消费 `q agent.authoring`，跑通「结构化契约（可选双模型交叉比对）→ 双解沙箱对拍 + 公开样例实跑核对 → 典型错解卡点检验 → 盲解往返验证（Blind Solver）→ 失败回环修复 → `staging` 草稿审核发布」。
5. **沙箱硬裁决 + LLM Hack 复核**：全量用例 AC 后异步消费 `q agent.hack`，LLM 提案 Hack 输入经 `go-judge` 与标程对拍，复现后交管理员审核，通过后加入新版本，原提交保留当时的 AC；支持可选非阻断 AI 代码点评。

### 验收标准

* **首个里程碑验收**：从提交 A 的 WA 发起诊断，验证提示行号对应 A，反例可用 A 重放。修改编辑器代码后，用同一输入重跑并核对输出。取消或耗尽预算时停止新增实验。
* 用已知错解对照评测一次提示与多轮诊断，记录反例复现、提示准确性、耗时与 token，并用正确实现作离线防幻觉对照。
* 关闭 `agent` 或模拟 LLM 故障时，用户注册、刷题、试跑与正式判题 100% 不受影响；
* 自动化出题能端到端产出通过双解对拍、错解 100% 卡死、盲解 AC 的可发布草稿；
* 每个标为「已验证」的反例都可追溯到对应版本的沙箱对拍记录。

---

## 远期探索（v1 之后按需补充）

* **统计、专题课程与学习计划**：刷题统计看板、专题题单/课程、按知识点（skill）追踪掌握度与「同考点换新题」复习调度；
* **生产安全补齐**：真实 SMTP 邮件发送器、浏览器会话迁移至 HttpOnly Cookie + CSRF 防护、管理员用户管理页；
* **高并发演进**：`core` Outbox 升级 AMQP channel 池并解耦事务内网络 IO、Worker 回写改走 `q judge.result` 异步批量削峰、超大测试用例迁 S3 兼容对象存储、判题域分库拆分、OTel 全链路追踪。

---

## 实施前待敲定的小参数（做到对应阶段再定）

| 阶段 | 待定项 | 默认方向 |
|---|---|---|
| M3 | 自动化出题校验模式默认值 | 默认单强模型 + 双解对拍 + 盲解验证，严格模式按需开双模型契约交叉比对 |
