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

## M1：正式判题最小闭环（当前焦点）

目标：跑通「用户提交 → MQ → `judge-worker` 沙箱全量判题 → 幂等写回 `core` → 页面展示裁决与失败用例」完整链路。

### Feature 清单

* **隐藏测试用例管理**：`test_case` 支持 `hidden / edge` 类型（先存 PostgreSQL，列表查询不扫大字段），支持通过种子或 `/admin` 后台维护。
* **`core` 内部判题契约**：扩展 `InternalSubmissionService`，提供 `GetJudgeTask`、`GetProblemTestCases`、`ReportJudgeResult`；`submission` 补充耗时、内存与首个失败用例字段，终态采用 `WHERE id = $1 AND state = 'queued'` 条件原子幂等写入。
* **`cmd/judge-worker` 进程**：消费 `judge.submit.normal` 瘦消息 `{"job_id":"..."}`，按 `problem_version_id` 做本地 LRU 缓存，复用 `internal/judge` 调 `go-judge` 编译并串行跑公开/隐藏用例（首个失败即停），收到 `core` 落库确认后 `basic.ack`。
* **前端结果展示（第一版轮询）**：提交后前端短轮询 `GET /v1/submissions/{id}`，终态时展示裁决、耗时/内存与首个失败用例（输入 / 期望 / 实际 / stderr）。

### 验收标准

* 提交覆盖 `AC`、`WA`（首个失败即停并返回完整失败用例）、`CE`、`TLE`、`RE` 五种结果；
* 模拟同一 `job_id` 重复投递，数据库只保留首次有效终态且 Worker 正常 ACK；
* `go test -race ./...` 与 `make test-pg` 全绿。

---

## M2：判题加固、实时体验与可观测

目标：把 OJ 核心链路打磨到生产级容错与面试可深挖的工程深度。

### Feature 清单

* **队列容错与优雅停机**：为 `judge.submit.normal` 配置 quorum queue 延迟退避重试与 `delivery-limit=3`；接入死信队列 `judge.dead` 将毒消息原子标记为 `failed / SE`；Worker 支持 `SIGTERM` 排空在飞任务后退出。
* **提交防刷与防抖**：`api` 增加提交接口 Redis 限流（如 10 次/分钟/用户）；可选按 `code_hash` 做短窗口防重复提交。
* **提交历史与后台体验**：支持按用户/题目查询历史提交列表与详情；优化 `/admin` 管理页面体验。
* **实时进度推送（SSE）**：`core` 更新状态/终态时发布 Redis Pub/Sub 事件，`api` 提供 Kratos SSE 端点 `GET /v1/submissions/{id}/events`（先订阅后查库防漏事件 + 终态兜底），替换前端轮询。
* **判题器回归自测集与打点**：固定自测集覆盖 `AC / WA / TLE / MLE / RE / CE / OLE / fork bomb / 无限睡眠`；记录编译、排队、执行与回写耗时日志；锁定 `go-judge` 镜像 digest 并开启 `-auth-token`。

### 验收标准

* 判题器自测集 100% 通过，Go 预热编译耗时稳定在百毫秒级（目标 P95 < 500ms）；
* 模拟 `go-judge` 故障触发重试与死信，提交最终落 `failed / SE`，不永久卡死在 `queued`；
* SSE 断线重连后能正确拿到终态。

---

## M3：AI 特色能力闭环（独立 `agent` 服务）

目标：围绕「**`go-judge` 确定性沙箱 × LLM Agent 可执行验证闭环**」落地 4 项差异化能力，详见 [`design/ai.md`](design/ai.md)。

### Feature 清单（建议实施顺序）

1. **`agent` 服务底座**：新建 `cmd/agent`，封装 LLM 客户端、Redis 会话存储、`llm_call` 成本/耗时落库表、用户代码防 Prompt 注入包裹与配额降级。
2. **多级渐进式提示 FSM（L1~L5）**：确定性状态机驱动，L1/L2/L4/L5 静态预置（0 LLM 成本），L3 基于题面/源码/失败用例实时输出严格 JSON 行级定位 + 防泄题护栏 + SSE 流式推送。
3. **辅助 Debug**：用户提交失败后定位可疑代码行，并生成经 `go-judge` 标程对拍验证的最小反例（0 误报）。
4. **免爬虫自动化出题与边界攻击性样例**（管理员 `/admin` 异步触发，用户侧无感）：消费 `q agent.authoring`，跑通「结构化契约（可选双模型交叉比对）→ 双解沙箱对拍 + 公开样例实跑核对 → 典型错解卡点检验 → 盲解往返验证（Blind Solver）→ 失败回环修复 → `staging` 草稿审核发布」。
5. **沙箱硬裁决 + LLM Hack 复核**：全量用例 AC 后异步消费 `q agent.hack`，LLM 提案 Hack 输入经 `go-judge` 与标程对拍，坐实则推翻假 AC 并沉淀用例进题库（0 误报）；支持可选非阻断 AI 代码点评。

### 验收标准

* 关闭 `agent` 或模拟 LLM 故障时，用户注册、刷题、试跑与正式判题 100% 不受影响；
* 自动化出题能端到端产出通过双解对拍、错解 100% 卡死、盲解 AC 的可发布草稿；
* 辅助 Debug 与 LLM Hack 复核展示的反例 100% 绑定沙箱真实对拍差异（0 误报）。

---

## 远期探索（v1 之后按需补充）

* **统计、专题课程与学习计划**：刷题统计看板、专题题单/课程、按知识点（skill）追踪掌握度与「同考点换新题」复习调度；
* **生产安全补齐**：真实 SMTP 邮件发送器、浏览器会话迁移至 HttpOnly Cookie + CSRF 防护、管理员用户管理页；
* **高并发演进**：`core` Outbox 升级 AMQP channel 池并解耦事务内网络 IO、Worker 回写改走 `q judge.result` 异步批量削峰、超大测试用例迁 S3 兼容对象存储、判题域分库拆分、OTel 全链路追踪。

---

## 实施前待敲定的小参数（做到对应阶段再定）

| 阶段 | 待定项 | 默认方向 |
|---|---|---|
| M1 | Worker 本地用例 LRU 缓存上限 | 先设 128MB（按进程配置） |
| M1 | 失败用例 stdout/stderr 截断上限 | 单字段截断至 64KB，防 DB 单行膨胀 |
| M2 | 提交防刷限流与防抖窗口 | 10 次/分钟/用户；防抖窗口 5~10 秒 |
| M3 | 自动化出题校验模式默认值 | 默认单强模型 + 双解对拍 + 盲解验证，严格模式按需开双模型契约交叉比对 |
