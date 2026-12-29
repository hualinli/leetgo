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

1. **全栈容器编排与执行器加固（已完成）**：Compose 的 `app` profile 已包含中间件、加固后的 `go-judge`（锁定 `sha256` digest、开启 `-auth-token` 与 `-tmp-fs-param=size=64m,nr_inodes=4096`）、一次性迁移、四个后端进程及 Nginx 前端容器 `web`（转发 `/v1` 并关闭 SSE 端点缓冲）。所有宿主机端口仅绑定 `127.0.0.1`，`core` / `judge-worker` / `mail-worker` 不暴露宿主机端口。
2. **CI（已完成首次远程全绿）**：[GitHub Actions](../.github/workflows/ci.yml) 并行执行 Go 竞态测试与构建、PostgreSQL / Redis / RabbitMQ 集成测试、Buf 契约检查与生成物校验、前端类型检查与测试、Lint 和构建。详见[运行与部署指南](guide/deploy.md#持续集成)。
3. **独立迁移入口（已完成）**：`core -migrate-only` 执行内嵌迁移后退出。生产环境按[独立迁移步骤](guide/deploy.md#独立迁移)先备份，再迁移，成功后以 `CORE_AUTO_MIGRATE=false` 启动服务。
4. **可观测与 Worker 健康检查（已完成）**：已确认暂不引入 Prometheus + Grafana，复用结构化日志 + SQL + RabbitMQ 管理 API 完成压测统计；已补齐 `judge-worker` 与 `mail-worker` 的消费就绪健康检查探针（`HEALTH_ADDR` + `GET /healthz`）。
5. **压测与故障注入（已完成）**：按 [`design/benchmark.md`](design/benchmark.md) 跑完 S1～S5 全部场景与 F1/F2/F4/F5 故障注入，产出 [`benchmark/2026-12-26-m2.5-benchmark-and-fault-injection.md`](benchmark/2026-12-26-m2.5-benchmark-and-fault-injection.md)，并完成 **H3 SSE 实例级单订阅扇出优化**（200 并发下 Redis 连接数 -89.7%、`api` 内存 -54.6%、推送 P50 降至 1.5ms）。
6. **标程准备（已完成首批）**：已落地 29 道种子题（含 3 道双模式），并为 M3 首个目标题 `range-sum-queries` 备齐 Go / Python 参考标程（`db/seed/solutions/range-sum-queries/`，已过真机 `go-judge` 回归）。
7. **上线演示（待确认：服务器与域名）**：单机部署 + HTTPS + 演示账号；README 首屏放演示链接、提交到出结果的 GIF 与关键压测数字。
8. **生产安全补齐（待确认）**：真实邮件发送器（SMTP 或第三方发信服务，邮件日志不打印验证码）；刷新令牌迁至 HttpOnly Cookie + CSRF 防护，或暂保留现状并补严格 CSP（前者改公开契约与前端会话层，工作量较大）。

### 验收标准

* 全栈启动：按[部署指南](guide/deploy.md)配置 JWT 密钥，执行 `docker compose --profile app up -d --build --wait`。迁移任务成功退出，全部运行服务通过健康检查（含 Worker 消费就绪与 Nginx `web`）。
* 端到端验收（已通过）：经 Nginx `http://127.0.0.1:5173` 完成注册 → 试跑（Python / Go）→ 提交 → SSE 实时收到终态。
* CI 验收：PR 四组检查全部通过，破坏性 Proto 变更、生成物差异或漏提交的新生成文件会导致检查失败。
* 压测报告包含环境说明、各场景 P50 / P95 / P99、判题吞吐扩展曲线、洪峰排空时间和至少一轮优化前后对比；
* 故障注入结论为「提交零丢失、终态零重复、无永久 `queued`」，并给出各故障的恢复时间。

---

## M2.6：用户体验、业务可靠性与生产运维

目标是让用户中断后能继续练习，让管理员能发现和恢复异常提交，并通过演练验证数据与服务可恢复。以下 16 项均为规划（「生产环境资源隔离验证」已并入 M2.5），按投入产出比分为三档，进度见[实现进度](status.md)：

* **高优**：小改动或分布式一致性高亮点，可与 M2.5 并行推进。
* **随 M2.5**：与压测强绑定，压出拐点后联动落地。
* **可选・延后**：建议放在 M3（WA 诊断）稳定之后或正式上线运营后按需补齐。

**建议顺序**：先做 M2.6.1 的 3 项高优体验修复，以及 `提交请求幂等` 和只读巡检；`全局过载保护与背压` 随 M2.5 压测一起推进；M3 的 WA 诊断可以独立推进，无需等本阶段全部完成。

### M2.6.1 用户体验

| 功能 | 优先级 | 验收标准 |
|---|---|---|
| 代码草稿自动保存与恢复 | 高优 | 浏览器按账号、题目、语言隔离草稿。刷新或重新打开题目可恢复未提交代码，切换账号不显示其他人的草稿。 |
| SE 后重新提交 | 高优 | 系统错误后保留源码，允许原样重新提交。防重窗口内显示剩余等待时间，排队中仍阻止重复点击。 |
| 历史代码一键恢复 | 高优 | 可将本人历史提交的源码和语言载入编辑器。覆盖未保存修改前提示确认，取消后保留原稿。 |
| 题目改版提示与草稿保护 | 可选・延后 | 打开题目后若管理员发布新版，提交时提示版本变化并保留代码，用户确认新题面后再提交。已受理的提交继续使用原版本。涉及扩展公开 `POST /v1/submissions` 契约以携带预期题目版本，按待确认流程先审契约。 |
| 题目模糊搜索 | 可选・延后 | 按标题片段搜索，可与标签筛选、游标分页组合，结果排除草稿和下架题。 |
| 收藏题目 | 可选・延后 | 登录用户可收藏、取消和查看自己的收藏。重复操作不会产生重复记录，收藏不绕过题目可见性限制。 |
| 最近练习与继续做题 | 可选・延后 | 最近练习按时间倒序展示，同题去重。重新进入时优先恢复本机草稿，无草稿时可选择历史提交。 |

### M2.6.2 业务可靠性

| 功能 | 优先级 | 验收标准 |
|---|---|---|
| 提交请求幂等 | 高优 | 客户端为一次提交生成 `request_id`，网络重试复用该值。数据库以用户和请求 ID 保证唯一，同请求并发或响应丢失后重试均返回同一提交 ID，不重复建任务。同一 ID 携带不同内容时拒绝。SE 后主动重提使用新 ID。须与 `api` 网关现有 Redis 10 秒防重协同，同 `request_id` 的网络重试须放行至 `core` 走数据库唯一约束，避免被防重截断返回 `429`。 |
| 长时间 queued 巡检与对账 | 高优 | 结合提交年龄、`published_at` 和队列积压定位异常。未发布任务沿用 Outbox 补投，已确认但长期无终态的任务先告警、人工核查。仅凭等待时间不自动重投。 |
| 全局过载保护与背压 | 随 M2.5 | 混合压测中，超过容量时限制新请求并提示重试，已受理任务继续处理，负载回落后恢复接收。分别记录试跑延迟和正式判题积压。 |
| 管理员异常任务查询与重判 | 可选・延后 | 管理员能按状态和等待时长定位任务，区分未完成任务的补投与已终态提交的重判。重判保留原始结果，记录所用题目版本及新结果。重复操作不得重复派发同一次重判。 |
| 管理员操作审计 | 可选・延后 | 可按对象追溯题目改版、上下架、补投和重判的操作者、时间、原因及结果。普通用户无权执行或查看这些管理操作，审计日志不记录完整源码或凭据。 |

### M2.6.3 生产运维

| 功能 | 优先级 | 验收标准 |
|---|---|---|
| PostgreSQL 定期备份与恢复演练 | 可选・延后 | 从备份恢复到隔离环境，抽查用户、题目版本、提交和任务关联，记录实际数据缺口与恢复耗时，对照事先约定的 RPO 和 RTO。 |
| 服务异常告警 | 可选・延后 | 覆盖最老排队任务、Outbox 滞后、消费者停摆和 SE 比例异常。演练时能收到告警、按处置说明定位问题，并在恢复后解除告警。 |
| 数据库迁移兼容与应用回滚 | 可选・延后 | 在隔离环境验证升级后的数据库仍能支持上一版应用，模拟发布失败并回滚应用，确认核心读写和判题可用。 |
| 用户源码与历史记录保留策略 | 可选・延后 | 明确本机草稿、服务端源码、判题诊断及备份的保留期限、访问范围和清理方式。用过期与未过期样本验证清理边界。 |

---

## M2.7：一题双模式（ACM + LeetCode 核心代码模式）

目标：每道题默认支持 `stdin_stdout`（ACM）模式，同时可按需开启 `function`（核心代码）模式，**统一以单一 ACM 纯文本 `test_case` 作为唯一真源**（JSON 对用户透明），用户可在同一题内自由切换模式并共享统一的 `user_problem_status`。

### Feature 清单

1. **数据层与内部契约**：迁移 `000018_dual_mode` 将 `problem_version.contract_json` 升级为 `modes` 数组（`["stdin_stdout"]` 或 `["stdin_stdout", "function"]`），并在 `submission` 表新增 `mode` 字段；`problem_version.drivers`（仅服务端持有，绝不通过公开 `Problem` 返回给浏览器）仅在 `s.mode = 'function'` 时由 `GetJudgeTask` 返回。公开 `Problem` / `AdminProblem` 暴露 `modes`；`POST /v1/runs` 与 `POST /v1/submissions` 均携带 `mode`（并纳入 Redis 10s 防重指纹与 `request_id` 冲突校验）。
2. **沙箱执行脚手架（`internal/judge` + `docker/go-judge`）**：
   * **Python**：通过 `main.py` 脚手架重定向用户 `sys.stdout` 到 `sys.stderr`，先预编译 `solution.py` 将 `SyntaxError` 稳定映射为 `CE`，按需注入 `driver.PRELUDE`（如 `ListNode`）后调用 `driver.run(_mod, stdin)` 并输出返回值到真实 stdout。
   * **Go**：镜像预热补充 `encoding/json` 并将编译命令扩展为 `go build -p 2 -o main ./*.go`；通过 `leetgo_main.go` 重定向 `os.Stdout` 到 `os.Stderr` 后调用 `leetgoRun(raw)`；用户代码省略 `package` 声明时自动前置 `package main` 与 `//line solution.go:1` 保留原始报错行号。
3. **试跑与后台管理**：`RunSampleRequest` 支持 `mode` 与 `custom_input`；`/admin` 使用「同时开启核心代码（LeetCode）模式」复选框（`enableFunctionMode`），支持创建双模式题或在改版时按 `update_mask` 动态开关核心代码模式（关闭时自动清空新版本的 `drivers`，历史提交仍按旧版本判题）。
4. **种子题与前端**：`db/seed/problems.sql` 移除重复的 `lc-two-sum` / JSON 版 `lc-reverse-linked-list`，将 `range-sum-queries` 与 `two-sum` 升级为双模式，并新增纯 ACM 文本用例的双模式 `reverse-linked-list`（共 29 题，其中 3 道双模式）；前端支持题目页切换「核心代码 / ACM」，草稿（`v2`）、提交状态、冷却与 `requestId` 按 `mode:language` 槽位隔离，提交历史展示模式标签并支持恢复对应模式槽位。

### 验收标准

* 仅 ACM 题目拒绝 `mode=function` 的试跑与提交；双模式题目在同一套 ACM 纯文本用例下，两种模式均可独立完成试跑、提交与判题；
* `function` 模式下 Python / Go 的 `AC`、`WA`、`CE`（精确行号）、`RE`、调试输出隔离（`print` / `fmt.Println` 落到 `stderr` 不污染判定）以及自定义数据结构（`ListNode`）均通过真机 `go-judge` 回归验证；
* 公开 `GET /v1/problems/{slug}` 不返回 `drivers`；`api` 试跑、`judge-worker` 正式判题和 `make test-pg` 全部通过。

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

**已提前落地（ACM 模式）**

5. **免爬虫自动化出题与混合验证闭环**：`authoring_job` 异步任务 + RabbitMQ Outbox（`agent.authoring` + 死信队列）+ Eino `compose.Graph`（S1 契约 → S2 暴力/最优双解 → S3 手工样例/边界与沙箱固定种子生成器 → S4 `go-judge` 双解对拍与确定性真值 → S6 脱敏盲解验证 + 最多 2 轮回环修复）+ `/admin` 审核台一键发布（同步写入 `reference_solution`）与载入表单微调。S5 变异测试与核心代码模式自动出题留作后续扩展。

**延后到远期（保留设计，不排期）**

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
| M2.5 | 可观测方案 | 已确认暂不引入 Prometheus + Grafana，使用结构化日志 + SQL + RabbitMQ 管理 API |
| M2.5 | 浏览器会话加固 | HttpOnly Cookie + CSRF，或保留现状 + 严格 CSP（需权衡工作量） |
| M2.5 | 压测工具 | 默认 k6（SSE 场景用 Go 写的小客户端补充） |
| M2.6 | 重判规则 | 默认保留历史裁决，实施前明确目标版本、是否更新做题状态及授权范围 |
| M2.6 | 巡检、背压和告警阈值 | 根据正常排队时间、压测容量和恢复耗时确定 |
| M2.6 | 恢复目标与数据保留 | 明确可接受的数据丢失窗口（RPO）、恢复时间目标（RTO）及各类数据的保留期限 |
| M3 | WA 诊断模型与单次预算 | 已敲定默认值：OpenAI 兼容接口（`LLM_BASE_URL` / `LLM_API_KEY` / `LLM_MODEL`），最多 5 轮推理 / 2 次 `verify_fix` / 3 次 `compare_case` / 50s 超时 / 20 次/日配额 + Redis `k=1` 递进记忆（环境变量可调），SSE 推送进度 |
| 远期 | 自动化出题校验模式默认值 | 默认单强模型 + 双解对拍 + 盲解验证，严格模式按需开双模型契约交叉比对 |
