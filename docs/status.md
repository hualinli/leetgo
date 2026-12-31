# 实现进度

> 本文只追踪**当前已完成状态、正在推进的任务与手头发现的问题**；分阶段 Feature 规划见 [`roadmap.md`](roadmap.md)，原理与面试复盘笔记见 [`notes/`](notes/)。

---

## 当前焦点：M3 AI 能力落地（WA 诊断 + 自动化出题 + 渐进式提示 L1–L5 已完成）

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

* [x] Compose `app` 全栈编排（含 Nginx 前端容器 `web`、独立迁移、后端及全部健康检查探针）
* [x] 执行器加固与端口隔离：`go-judge` 锁定 `sha256` digest、开启 `-auth-token` 与 `-tmp-fs-param=size=64m,nr_inodes=4096`，宿主机端口仅绑定 `127.0.0.1`、`core` 与两个 Worker 不暴露宿主机端口（满载干扰压测验证随下一步压测进行）
* [x] [GitHub Actions CI 配置](../.github/workflows/ci.yml)：Go、PostgreSQL / Redis / RabbitMQ、Proto 与生成物、Web 四组并行检查
* [x] 在 GitHub 上验证首次 CI 运行（CI #1 四组并行检查全部通过；PR 兼容性检查在首个 PR 自动触发）
* [x] 容器化全栈端到端验收：经 Nginx `http://127.0.0.1:5173` 完成注册 → 试跑（Python / Go）→ 提交 → SSE 实时收到终态
* [x] `core` 只迁移不启动的迁移入口与生产迁移步骤
* [x] Worker 消费健康检查与可观测方案确认（暂不引入 Prometheus + Grafana，复用结构化日志 + SQL + RabbitMQ API）
* [x] 压测与故障注入报告（见 [2026-12-26 报告](benchmark/2026-12-26-m2.5-benchmark-and-fault-injection.md)，含 H3 SSE 单订阅扇出优化前后对比）
* [x] 为 M3 选定的题目准备标程（已完成 `range-sum-queries` Go/Python 标程并过真机 `go-judge` 验证）
* [ ] 上线演示 / 真实邮件发送 / 浏览器会话加固（按学习项目定位暂不上公网，延后）

---

## M2.6 计划（未开始）

逐项验收标准与分级说明见[路线图](roadmap.md#m26用户体验业务可靠性与生产运维)（`生产环境资源隔离验证`已并入 M2.5）。`高优`可与 M2.5 并行，`随 M2.5`与压测联动，`可选・延后`放在 M3 之后或正式上线运营后按需推进。

### M2.6.1 用户体验

* [x] （高优）浏览器代码草稿自动保存与恢复（按账号、题目、语言隔离）
* [x] （高优）SE 后允许原样重新提交（防重窗口 `Retry-After` 倒计时，排队中阻止重复点击）
* [x] （高优）历史代码一键恢复到编辑器（未保存修改覆盖前确认）
* [ ] （可选・延后）题目版本变更提示与草稿保护（需扩展公开提交契约）
* [x] （可选・已完成）题目模糊搜索（按标题片段大小写不敏感匹配，与标签筛选、游标分页组合，排除草稿和下架题）
* [x] （可选・已完成）收藏题目（`000021_user_problem_favorites` 幂等收藏/取消、不绕过可见性限制，首页「收藏」Tab 与题面星标同步）
* [x] （可选・已完成）最近练习与继续做题（按最近提交倒序同题去重、跳过下架题，重新进入优先恢复本机草稿，无草稿时一键载入最近提交或跳转历史提交）
* [x] （可选・已完成）个人刷题统计看板（`GET /v1/users/me/practice-stats` 聚合已发布题库难度进度、通过率、按本地时区计算的当前/最长连续刷题天数、180 天每日提交热力图、语言/裁决分布与标签掌握度；题库首页展示顶部紧凑概览条，个人中心 `/account` 展示完整看板并支持按标签跳转练习）
* [x] （可选・已完成）题库多维筛选、Hot 100 专题视图、上/下一题与随机抽题、个人题目笔记（`ListProblems` 支持按难度筛选、`GET /v1/problem-sets/hot100` 按 17 个专题分组展示 Hot 100 进度与难度/状态筛选、`GET /v1/problem-sets/random` 优先抽取未通过题并支持全部通过回退、`GetProblem` 返回按题号跳下架的 `prev_slug`/`next_slug`、`000024_user_problem_notes` 落地按用户与题目隔离的 Markdown/KaTeX 个人笔记自动保存与预览）

### M2.6.2 业务可靠性

* [x] （高优）提交请求幂等（`request_id` 与数据库唯一约束，需与 Redis 10 秒防重协同）
* [x] （高优）长时间 queued 任务巡检与对账
* [ ] （随 M2.5）全局过载保护与背压
* [ ] （可选・延后）管理员异常任务查询与重判
* [ ] （可选・延后）管理员操作审计日志

### M2.6.3 生产运维

* [ ] （可选・延后）PostgreSQL 定期备份与恢复演练
* [ ] （可选・延后）服务异常告警与处置说明
* [ ] （可选・延后）数据库迁移兼容与应用回滚
* [ ] （可选・延后）用户源码与历史记录保留策略

---

## M2.7：一题双模式（ACM + 核心代码，已完成重构）

详见 [`roadmap.md`](roadmap.md#m27一题双模式acm--leetcode-核心代码模式)。

* [x] 数据层与契约：`000018_dual_mode` 迁移将 `contract_json` 升级为 `modes` 数组并为 `submission` 增加 `mode` 列；`POST /v1/runs` / `POST /v1/submissions`、防重指纹及 `request_id` 冲突校验均携带 `mode`；`GetJudgeTask` 仅在 `s.mode = 'function'` 时下发 `driver`
* [x] 沙箱执行器：`docker/go-judge` 预热 `encoding/json` 与多文件构建，`internal/judge` 支持 Python / Go `function` 脚手架与调试输出隔离（双模式重构零改动）
* [x] 种子题与前端：`range-sum-queries`、`two-sum` 升级为双模式并新增纯 ACM 文本用例的 `reverse-linked-list`（共 29 题）；题目页支持切换「核心代码 / ACM」且按 `mode:language` 隔离草稿/状态/冷却，`/admin` 使用复选框动态开关核心代码模式
* [x] 测试验证：`go test` / `-race`、前端检查、`make test-pg`、`make test-judge` 与 Redis 防重隔离验证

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
* [x] **AI 自动化出题与边界样例**：管理员后台 `/admin` 「AI 自动出题」Tab 异步触发（`authoring_job` + RabbitMQ Outbox + Eino `compose.Graph` S1–S4/S6 验证回环 + 沙箱固定种子数据生成 + 审核预览 / 一键发布同步入库参考标程 / 载入出题表单微调 / 废弃）
* [x] **预置完整 Hot 100 双模式题库种子**：[db/seed/hot100.sql](../db/seed/hot100.sql) 覆盖全部 100 道 Hot 100 经典题（ACM + 核心代码双模式、943 组用例、200 份已审核 Go/Python 参考标程、300 条 L1/L2/L4 静态渐进提示），全部 100 题均通过真实 `go-judge` 沙箱 4 路交叉验证（Python/Go × ACM/核心代码，3,772 次执行 100% AC）及真机 PostgreSQL 幂等导入与共存测试（[hot100_seed_test.go](../internal/data/hot100_seed_test.go)），零 LLM Token 开箱可用

### 3. 试跑与正式提交

* [x] **代码编辑与同步试跑（Run）**：访客可用 CodeMirror 6 编辑 Python / Go；登录后经 `go-judge` 沙箱执行公开样例或自定义 stdin（默认空），支持将失败输入带回编辑器重跑当前代码（Go 预热 `GOCACHE` 并一次编译复用跑全部样例），受 Redis 限流与并发槽保护
* [x] **正式提交与 Outbox 发布**：`core` 同事务保存 `submission`（固定 `problem_version_id`）与 `judge_job`，优先同步发布 `{"job_id":"..."}` 到 `judge.submit.normal` 并异步记录 `published_at`，失败时唤醒分发器补投，空闲时每 15 秒通过 `FOR UPDATE SKIP LOCKED` 扫描遗留任务
* [x] **正式判题闭环**（M1）：`test_case` 支持内联 `hidden / edge`（28 道种子题均含隐藏与边界用例）；`submission` 扩展 `time_ms / memory_kb / passed_cases / total_cases / compile_output / failed_case / judged_at` 与 `'OLE'`；`core` 提供 `GetJudgeTask` / `ListProblemVersionTestCases` / 幂等 `ReportJudgeResult`（含诊断文本 NUL 转义）；`cmd/judge-worker` 消费 `judge.submit.normal`、维护 64MB 按版本 LRU 缓存、调 `Runner.Judge` 首个失败即停并支持停机宽限优雅停机；前端在互斥的「试跑 / 提交」面板展示裁决与 4KB 截断的首个失败用例
* [x] **队列容错与死信兜底**（M2）：`judge.submit.normal` 配 `x-delivery-limit=3`、`at-least-once` 死信策略与 `x-overflow=reject-publish`；`judge-worker` 瞬断按 `x-delivery-count` 指数退避并通过 `basic.reject(true)` 重投，同一连接独立通道消费 `judge.dead`（`x-delivery-limit=-1`）将遗留提交原子标记为 `failed / SE`
* [x] **做题状态与提交历史**（M2）：`user_problem_status` 稀疏派生表（随终态单条 CTE 单调更新，排除 `SE`）；`GET /v1/users/me/problem-statuses`（含题号/标题/难度并按 AC 时间倒序）与 `GET /v1/submissions`（`(created_at DESC, id DESC)` 游标分页）；前端首页方案 A 状态列与「已通过」Tab、题面文字勋章及左侧「提交记录」分页与只读源码查看
* [x] **提交限流与防重**（M2）：`api` 网关对 `POST /v1/submissions` 前置校验入参后以单条 Redis Lua 原子执行 10 秒同代码防重（不扣配额）与 10 次/分钟用户限流，拒绝返回 429 + `Retry-After`，下游失败按 token 撤销防重占位，Redis 故障返回 503，前端区分提示防重与限流
* [x] **判题终态 SSE 推送**（M2）：Redis Pub/Sub 通知、归属校验与订阅后重查，浏览器断线查详情并退避重连
* [x] **判题器自测与耗时打点**（M2）：详见 [`roadmap.md`](roadmap.md)

### 4. AI 特色能力（M3，WA 诊断、自动化出题与渐进式提示已落地）

* [x] **WA 诊断主链路**：迁移 `000019_agent_wa_diagnosis` 新增 `reference_solution` 与 `llm_call` 并预置 `range-sum-queries` 标程；新增 `api/agent/v1` 内部契约与独立进程 `cmd/agent`（Eino ADK + OpenAI 兼容接口 + 后台全量 `verify_fix` 自证 AC + `compare_case` 极简教学用例对拍与编译产物复用 + Redis 每日配额与 `k=1` 递进记忆 + `<user_code>`/`<previous_diff>` 注入防护）；**已打通 AI 自动出题闭环**：任意带已审核 `reference_solution` 的题目均可直接开启 WA 诊断（专用校验器优先，未注册题型走基础安全校验 + 标程沙箱二次拦截）；`api` 暴露 `POST /v1/submissions/{id}/diagnose` SSE 流；前端落地三层防剧透教学卡片；已提供 `scripts/eval`（`//go:build eval`）对照评测脚本。
* [x] **LLM 自动化出题闭环（纯 Go + `go-judge` 升级版）**：迁移 `000020_authoring_jobs` 新增 `authoring_job` 表；`internal/agent/authoring` 使用 Eino `compose.Graph` 支持 **One-Shot 经典题快速模式**（1 次 LLM + 失败定向修复）与 **深度多阶段模式**（`S1→S2→S3→S4→S6`），原生支持 **ACM + 核心代码双模式出题**（模板编译校验 + 4 路 `go-judge` 交叉对拍）、**60 KiB 输出上限（OLE）防线**、KaTeX/HTML 静态护栏、**S5 错解反测（Mutation Testing，逃逸错解自动补造杀手边界用例）** 与发布时原子同步入库双语言 `reference_solution` 及 L1/L2/L4 `problem_hint`；`/admin` 支持选择生成模式、双模式与错解反测开关。
* [x] **渐进式提示（L1～L5 确定性 FSM）**：迁移 `000022_problem_hints` 新增 `problem_hint` 表并为 `range-sum-queries` / `two-sum` / `reverse-linked-list` 预置 L1/L2/L4 静态提示；`api/agent/v1/hint.proto` 定义公开 `HintService`（`GET /v1/problems/{slug}/hints`、`POST /v1/problems/{slug}/hints/unlock`）与内部契约；`agent` 实现严格由 Go 驱动的 5 级确定性状态机（进度按 `user_id:problem_version_id` 存 Redis 14 天保持无状态）：L1/L2/L4 0 LLM 消耗（缺失预置时零成本自动拼装兜底）、L3 单次 LLM 结合用户实时编辑器代码/最近失败提交给出行级微提示（`<user_code>` 闭合标签中和 + 行号夹紧 + 拦截超过 5 行代码块的防剧透护栏 + 不可用优雅降级 + 每日配额与 `llm_call` 记账）、L5 显式确认与 L4 后 30 秒冷却才展示已审核最优标程；前端题目页新增懒加载「渐进提示」Tab（5 级进度条、L3 实时代码刷新、L5 确认与倒计时）。
* [x] **AC 后一键 LLM Hack 复核与管理员候选用例池**：迁移 `000023_hack_candidates` 新增 `hack_candidate` 表；`api/agent/v1/hack.proto` 定义公开 `HackReviewService`（`POST /v1/submissions/{submission_id}/hack-review`）与管理员 `HackCandidateService`（`/v1/admin/hack-candidates` 列表/采纳升版/忽略）；`agent` 执行 LLM 红队边界审查 + `go-judge` 沙箱对拍实证（绝不采信 LLM 口头判定，命中真实反例自动写入管理员候选池，按 `(version, mode, lang, code_hash)` 在 Redis 缓存 24h）；管理员采纳后单事务发布新不可变题目版本（继承旧版用例/标程/提示并追加新边界用例，历史 AC 保留原裁决）；前端 AC 提交卡片新增「挑战边界 / LLM Hack 复核」面板，`/admin` 新增「Hack 候选用例」审核 Tab。
* [ ] **真实模型评测报告**：接入真实 OpenAI 兼容 API Key 后跑出 `scripts/eval` 对比数据并归档报告。
