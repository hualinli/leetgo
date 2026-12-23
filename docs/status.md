# 实现进度

> 本文只追踪**当前已完成状态、正在推进的任务与手头发现的问题**；分阶段 Feature 规划见 [`roadmap.md`](roadmap.md)，原理与面试复盘笔记见 [`notes/`](notes/)。

---

## 当前焦点：M2 收尾完成，推进 M2.5

M1 正式判题最小闭环及 M2 队列死信兜底、做题状态与提交历史、提交限流防重、`/admin` 题库管理闭环、判题终态推送、判题器回归自测集与分阶段耗时打点均已完成，正在推进 M2.5（详见 [`roadmap.md`](roadmap.md#m25可运维可证明生产化与压测)）：

* [x] **队列容错与死信兜底**：`judge.submit.normal` 配 `x-delivery-limit=3`、`at-least-once` 死信与 `reject-publish`，`judge-worker` 按 `x-delivery-count` 指数退避 `basic.reject(true)` 并消费 `judge.dead` 原子收口 `failed / SE`（停机宽限计时已修复为连接关闭后触发）
* [x] **做题状态与提交历史闭环**：`user_problem_status` 稀疏表 + 终态可写 CTE 单调更新；公开状态与提交摘要游标分页接口；前端首页方案 A 状态列与按 AC 时间倒序「已通过」Tab、题面文字勋章及左侧「提交记录」分页与代码详情查看
* [x] **提交接口防刷与防重**：`POST /v1/submissions` 在 `api` 网关用单条 Redis Lua 原子执行 10 次/分钟用户限流与 10 秒同代码防重（不扣配额、429 + `Retry-After`、失败按 token 释放、Redis 异常 503）
* [x] **后台管理体验完善**：`GET /v1/admin/problems`（状态筛选）、`GET /v1/admin/problems/{slug}`（含隐藏/边界用例与版本）、`POST /v1/admin/problems/{slug}/restore`（幂等上架），支持下架期改版与 3 MiB 用例总大小校验；前端三类用例分组 Tab/折叠编辑与首页缓存失效修复
* [x] **判题终态 SSE 推送**：`core` 终态落库后经 Redis Pub/Sub 广播提交 ID，`api` 提供 `GET /v1/submissions/{id}/events`（归属校验、订阅后重查、心跳与断线查详情退避重连）
* [x] **自定义输入与失败用例重跑**：自由试跑支持自定义 stdin（64 KiB 上限、禁 NUL），前端支持失败用例一键带入重跑当前代码
* [x] **Outbox 15 秒空闲兜底扫描**：`Dispatcher` 启动即扫描、失败即刻唤醒、报错 3 秒退避、空闲每 15 秒扫未发布任务，覆盖多实例宕机恢复窗口
* [x] **题目页体验打磨**：题面 Markdown（禁用原始 HTML）与按需懒加载 KaTeX、可拖动分栏、按裁决着色、语言与试跑方式分段按钮及编辑器快捷键、统一顶栏、路由懒加载与 CodeMirror 独立 chunk、题库加载骨架
* [x] **判题器回归自测集与耗时打点**：`internal/judge/regression_test.go`（`make test-judge`）覆盖 Python / Go `AC/WA/TLE/MLE/RE/CE/OLE/sleep/fork bomb` 及预热编译耗时；`judge-worker` 已记录 `received_at`、`reported_at`、`cache_hit`、`compile_ms`、`exec_ms`、`report_ms`、`total_ms`

## 当前阶段：M2.5 可运维、可证明

详见 [`roadmap.md`](roadmap.md#m25可运维可证明生产化与压测)，标「待确认」的项开工前先确认。

* [x] Compose `app` 后端编排、独立迁移任务、基础设施和 API / Core 端点健康检查（已通过本地容器启动验证）
* [ ] 前端容器化、执行器加固与资源隔离验证（锁定 `go-judge` 镜像 digest，compose 开启 `-auth-token` 并显式设定 `-tmp-fs-param`，核对内部端点可达范围与满载下试跑/API 隔离目标）
* [x] [GitHub Actions CI 配置](../.github/workflows/ci.yml)：Go、PostgreSQL / Redis / RabbitMQ、Proto 与生成物、Web 四组并行检查
* [ ] 在 GitHub 上验证首次 CI 运行及 PR 兼容性检查
* [ ] 端到端验收（暂缓）：注册 → 试跑 → 提交 → SSE 收到终态
* [x] `core` 只迁移不启动的迁移入口与生产迁移步骤
* [ ] 可观测（待确认：Prometheus + Grafana）与 Worker 消费健康检查
* [ ] 压测与故障注入报告（至少一轮优化前后对比）
* [ ] 为 M3 选定的题目准备标程（已有 28 道 ACM 种子题）
* [ ] 上线演示（待确认）
* [ ] 真实邮件发送与浏览器会话加固（待确认）

---

## M2.6 计划（未开始）

逐项验收标准与分级说明见[路线图](roadmap.md#m26用户体验业务可靠性与生产运维)（`生产环境资源隔离验证`已并入 M2.5）。`高优`可与 M2.5 并行，`随 M2.5`与压测联动，`可选・延后`放在 M3 之后或正式上线运营后按需推进。

### M2.6.1 用户体验

* [ ] （高优）浏览器代码草稿自动保存与恢复
* [ ] （高优）SE 后允许原样重新提交
* [ ] （高优）历史代码一键恢复到编辑器
* [ ] （可选・延后）题目版本变更提示与草稿保护（需扩展公开提交契约）
* [ ] （可选・延后）题目模糊搜索
* [ ] （可选・延后）收藏题目
* [ ] （可选・延后）最近练习与继续做题

### M2.6.2 业务可靠性

* [ ] （高优）提交请求幂等（`request_id` 与数据库唯一约束，需与 Redis 10 秒防重协同）
* [ ] （高优）长时间 queued 任务巡检与对账
* [ ] （随 M2.5）全局过载保护与背压
* [ ] （可选・延后）管理员异常任务查询与重判
* [ ] （可选・延后）管理员操作审计日志

### M2.6.3 生产运维

* [ ] （可选・延后）PostgreSQL 定期备份与恢复演练
* [ ] （可选・延后）服务异常告警与处置说明
* [ ] （可选・延后）数据库迁移兼容与应用回滚
* [ ] （可选・延后）用户源码与历史记录保留策略

---

## 发现的问题与待优化

* [x] 注册发邮件时不检查账户是否存在就发，拿到验证码才显示可能用过或账户已经存在
* [x] 登录页没法重置密码
* [x] 管理员页前端优化（含隐藏用例录入、状态筛选与下架恢复，M2）
* [x] 正式提交接口限流（M2）

---

## 模块进度总览

### 1. 用户与鉴权

* [x] **注册与邮箱验证**：发码前检查邮箱是否已注册；随机 6 位验证码哈希存 Redis（10 分钟、一次性消费），邮件任务投递 RabbitMQ；本地 `mail-worker` 模拟输出到 stdout
* [x] **登录、登出与双 Token 轮换**：JWT Access Token（15 分钟）+ 不透明 Refresh Token（30 天，支持幂等重试与重放吊销）
* [x] **修改密码 / 忘记重置密码**：改密或验证码重置后递增凭证版本并吊销全部刷新会话
* [x] **防爆破限流**：注册、登录、改密等共 7 组 Redis 固定窗口限流（含可信代理 XFF 校验）
* [x] **个人资料管理**：查看与局部更新昵称、头像 URL
* [x] **管理员角色**：用户表 `role` 字段，`/v1/admin/access` 与题目管理接口校验 `admin`
* [ ] **用户管理后台**（远期）：管理员查看和管理用户

### 2. 题库管理

* [x] **公开题库列表与筛选**：按 `no` 升序游标分页（每页 30 条）、单标签筛选，草稿与下架不出现
* [x] **题目详情**：按 `slug` 查看题面、限制与公开样例
* [x] **管理员题目后台**：`/admin` 发布、公开/隐藏/边界三类用例分组录入与折叠编辑、不可变改版（合并用例 3 MiB 上限）、按状态筛选、下架与下架期编辑、幂等重新上架（保留题号与历史版本）
* [ ] **AI 自动化出题与边界样例**（远期）：管理员后台异步触发，详见 [`design/ai.md`](design/ai.md)

### 3. 试跑与正式提交

* [x] **代码编辑与同步试跑（Run）**：访客可用 CodeMirror 6 编辑 Python / Go；登录后经 `go-judge` 沙箱执行公开样例或自定义 stdin（默认空），支持将失败输入带回编辑器重跑当前代码（Go 预热 `GOCACHE` 并一次编译复用跑全部样例），受 Redis 限流与并发槽保护
* [x] **正式提交与 Outbox 发布**：`core` 同事务保存 `submission`（固定 `problem_version_id`）与 `judge_job`，优先同步发布 `{"job_id":"..."}` 到 `judge.submit.normal` 并异步记录 `published_at`，失败时唤醒分发器补投，空闲时每 15 秒通过 `FOR UPDATE SKIP LOCKED` 扫描遗留任务
* [x] **正式判题闭环**（M1）：`test_case` 支持内联 `hidden / edge`（28 道种子题均含隐藏与边界用例）；`submission` 扩展 `time_ms / memory_kb / passed_cases / total_cases / compile_output / failed_case / judged_at` 与 `'OLE'`；`core` 提供 `GetJudgeTask` / `ListProblemVersionTestCases` / 幂等 `ReportJudgeResult`（含诊断文本 NUL 转义）；`cmd/judge-worker` 消费 `judge.submit.normal`、维护 64MB 按版本 LRU 缓存、调 `Runner.Judge` 首个失败即停并支持停机宽限优雅停机；前端在互斥的「试跑 / 提交」面板展示裁决与 4KB 截断的首个失败用例
* [x] **队列容错与死信兜底**（M2）：`judge.submit.normal` 配 `x-delivery-limit=3`、`at-least-once` 死信策略与 `x-overflow=reject-publish`；`judge-worker` 瞬断按 `x-delivery-count` 指数退避并通过 `basic.reject(true)` 重投，同一连接独立通道消费 `judge.dead`（`x-delivery-limit=-1`）将遗留提交原子标记为 `failed / SE`
* [x] **做题状态与提交历史**（M2）：`user_problem_status` 稀疏派生表（随终态单条 CTE 单调更新，排除 `SE`）；`GET /v1/users/me/problem-statuses`（含题号/标题/难度并按 AC 时间倒序）与 `GET /v1/submissions`（`(created_at DESC, id DESC)` 游标分页）；前端首页方案 A 状态列与「已通过」Tab、题面文字勋章及左侧「提交记录」分页与只读源码查看
* [x] **提交限流与防重**（M2）：`api` 网关对 `POST /v1/submissions` 前置校验入参后以单条 Redis Lua 原子执行 10 秒同代码防重（不扣配额）与 10 次/分钟用户限流，拒绝返回 429 + `Retry-After`，下游失败按 token 撤销防重占位，Redis 故障返回 503，前端区分提示防重与限流
* [x] **判题终态 SSE 推送**（M2）：Redis Pub/Sub 通知、归属校验与订阅后重查，浏览器断线查详情并退避重连
* [x] **判题器自测与耗时打点**（M2）：详见 [`roadmap.md`](roadmap.md)

### 4. AI 特色能力（M3，未开始）

* [ ] **必做**：用 Eino 编排 WA 诊断与沙箱对拍，支持反例重跑，评测反例复现率、诊断准确性、耗时和成本。
* [ ] **可选**：渐进式提示。自动化出题与 LLM Hack 复核留到远期，详见 [AI 设计](design/ai.md)。
