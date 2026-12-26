# 判题主链路与执行器设计

> 对应 [`architecture.md`](../architecture.md) 中的核心判题与沙箱部分。
> 核心原则：**Run 与 Submit 分道；用户代码只在 `go-judge` 沙箱内执行（I1）；`core` 是唯一连 PostgreSQL 的进程（I3）；先落库确认再 ACK（I9）**。

---

## 1. Run 与 Submit：两条分道链路

试跑（Run）追求高频、低延迟调试反馈；正式提交（Submit）追求全量、权威、可追溯裁决。两者分离，互不拖累：

| 维度 | 试跑（Run，已落地） | 正式提交（Submit，已落地） |
|---|---|---|
| 链路 | 浏览器 → `api` → `go-judge`（同步返回） | 浏览器 → `api` → `core`（Outbox）→ RabbitMQ → `judge-worker` → `go-judge` → `core` |
| 用例范围 | 公开样例或自定义 stdin（默认空）。失败重跑使用页面传入的输入，试跑接口无需读取隐藏用例库 | 全量用例（公开样例 + 隐藏/边界/攻击性用例） |
| 持久化 | 不写 `submission` 表 | 写入 `submission` 与 `judge_job`，锁定不可变 `problem_version_id` |
| 过载保护 | Redis 按用户限流（10 次/60s）+ 每个 `api` 进程 2 个沙箱并发槽（满则 429） | 提交限流与 10s 同代码防重（已落地）+ RabbitMQ 队列削峰 + Worker 水平扩容 |
| 沙箱池隔离 | 生产环境使用独立试跑 `go-judge` 池 | 生产环境使用独立正式判题 `go-judge` 池，避免被高频试跑挤占 |
| 失败展示 | 展示各样例输出与编译耗时；多样例超总预算（22s）返回已完成部分 | **首个失败即停**，返回首个失败用例的输入/期望/实际/stderr（I10，单字段按 4KB 做 UTF-8 安全截断） |

> `cmd/api`（试跑）与 `cmd/judge-worker`（正式判题）共享同一套 `internal/judge` 执行器封装，确保编译参数、资源限制、状态映射与文件清理只有一份实现。

---

## 2. 正式判题主链路

### 2.1 端到端时序（第一版闭环）

```mermaid
sequenceDiagram
    participant API as api
    participant C as core（唯一连 PG）
    participant PG as PostgreSQL
    participant MQ as RabbitMQ
    participant W as judge-worker
    participant J as go-judge

    API->>C: CreateOwnedSubmission
    C->>PG: 单事务：锁定 problem_version_id，写入 submission + judge_job
    C->>MQ: 优先同步发布 {"job_id":"..."}（Publisher Confirm）
    MQ-->>C: Confirm（异步写入 published_at）
    C-->>API: 返回提交记录（state=queued）

    MQ->>W: 投递 {"job_id":"..."}
    W->>C: 内部 gRPC GetJudgeTask(job_id)
    C-->>W: 返回源码、语言、版本、时限/内存（若已终态则直接跳过）
    Note over W: 按 problem_version_id 查本地 LRU 用例缓存；未命中再调 core 拉取
    W->>J: Go 编译一次复用 fileId / Python 直接运行，串行跑用例（首个失败即停）
    J-->>W: 运行状态、耗时、内存、stdout/stderr
    W->>C: 内部 gRPC ReportJudgeResult(job_id, verdict, failed_case...)
    C->>PG: 可写 CTE 原子回写（WHERE state='queued'，若 state='judged' 同步推进 user_problem_status）
    PG-->>C: 提交成功
    C-->>W: 返回落库确认 OK
    W->>MQ: basic.ack
```

### 2.2 关键设计要点

* **瘦消息 `{"job_id":"..."}`**：
  * 延续当前 `internal/submission/queue/publisher.go` 的消息格式：MQ 消息极小（< 100B），Outbox 表和补投逻辑无需联表拼装 64KB 源码；
  * 同一 Worker 用 singleflight 合并同一 `job_id` 的并发处理，所有重复投递等待同一次处理结果，各自执行 ACK 或重试。处理结束后的新投递重新查询 `GetJudgeTask`，已终态则直接 ACK。不同 Worker 仍可能重复执行，由数据库条件更新保证终态只写入一次。
* **用例按题目版本缓存**：
  * 隐藏测试用例前期存 PostgreSQL（见 [`data.md`](data.md)），Worker 按 `problem_version_id` 做进程内只读 LRU 缓存（默认上限 64MB）。因 `problem_version` 不可变（I4），缓存无需失效机制，热路径几乎不打 `core`。
* **执行顺序与首个失败即停**：
  1. **准备程序**：Go 在沙箱编译一次，通过 `copyOutCached` 拿到 `fileId`，后续用例复用并在结束后 `defer FileDelete` 清理；Python 直接执行源码并捕获 `SyntaxError` 为 `CE`。
  2. **串行跑公开样例 → 串行跑隐藏/边界用例**：逐条比对 `stdout` 与期望输出，**首个失败即停**并记录完整 `FailedCase`；全部通过则判 `AC`。
* **终态幂等写入与做题状态维护**：
  * `core` 执行单条可写 CTE：仅当 `submission.state = 'queued'` 时原子回写终态；若本次回写成功且 `state = 'judged'`，在同一条语句中将 `user_problem_status` 单调推进为 `attempted` 或 `solved`（`failed / SE` 不污染状态表，已 `solved` 的记录直接跳过更新并保留最早 `first_ac_at`）。
  * 影响行数为 0 说明已被先前的投递写过终态，`core` 不覆盖也不会触发状态表写入，且仍返回成功确认供 Worker 安全 ACK。
* **终态推送**：
  * PostgreSQL 成功写入 `judged` 或 `failed` 后，`core` 异步向 Redis Pub/Sub 按提交 ID 广播通知。重复回写不广播，Redis 发布失败不影响裁决。
  * `GET /v1/submissions/{id}/events` 使用 Bearer Token，沿用详情接口的归属校验。已终态直接发送 `terminal` 事件并结束，排队时等待 Redis 确认订阅后再读一次 `core`。事件的 `data` 是详情接口同格式的 JSON。当前在 `internal/submission/events` 内实现**实例级单订阅扇出 Hub**：每个 `api` 进程仅向 Redis 订阅一条共享频道 `leetgo:submission:terminal`（占用 1 条独立连接），再按 `submission_id` 在内存中精准扇出给等待中的 SSE 连接；Redis 断连时立刻关闭全部本地订阅通道，触发上层重查数据库终态。压测前后对比见 [2026-12-26 报告](../benchmark/2026-12-26-m2.5-benchmark-and-fault-injection.md#45-s4-sse-优化前后对比h3)。
  * 等待期间每 10 秒发送注释心跳，默认等待 20 秒后再查一次状态并结束连接。Redis 订阅失败时立即结束流，订阅中断时先查一次状态再结束。浏览器断线后先查详情，仍未完成时退避重连。反向代理需关闭该端点的响应缓冲。

---

## 3. 消息拓扑、可靠性与容错

### 3.1 RabbitMQ 拓扑（quorum queue）

* **当前（M2 队列容错已落地）**：
  * `exchange leetgo.judge (direct, durable)` → `rk judge.submit.normal` → `q judge.submit.normal (quorum)`：
    * `x-delivery-limit=3`、`x-dead-letter-exchange=leetgo.dlx`、`x-dead-letter-routing-key=dead.judge`、`x-dead-letter-strategy=at-least-once`、`x-overflow=reject-publish`（`reject-publish` 为 `at-least-once` 死信的硬性前提）；
    * 消费端瞬断重试按 `x-delivery-count` 做指数退避（默认 `2s → 4s → 8s`，上限 `15s`）并调用 `basic.reject(requeue=true)`（RabbitMQ 4.3+ 中只有 `reject(true)` 计入 `x-delivery-limit`，停机未开始任务仍用 `nack(true)` 归还）；如运维侧在 RabbitMQ ≥ 4.3 上开启 `delayed-retry-type=failed` Policy，也可无缝由 Broker 侧接管退避。
  * `exchange leetgo.dlx (direct, durable)` → `rk dead.judge` → `q judge.dead (quorum, x-delivery-limit=-1)`：
    * 禁用 RabbitMQ 4.0+ 默认的 20 次投递上限；`judge-worker` 同连接独立通道有序消费死信，将仍停留在 `queued` 的提交原子标记为 `failed / SE`（若 `core` 暂不可用则指数退避 `nack(true)` 永不丢弃），避免用户永远卡在「等待判题」。
* **M3（AI 异步任务）**：
  * 增加 `exchange leetgo.agent` → `q agent.authoring`（管理员触发的自动化出题）与 `q agent.hack`（提交 AC 后的异步 LLM Hack 复核），配独立死信 `q agent.dead`。
* **高并发演进（阶段 2）**：
  * 如 Worker 同步 gRPC 回写压力过大，引入 `exchange leetgo.result` → `q judge.result`，Worker 将结果投递确认后即可 ACK `judge.submit.normal`，由 `core` 按可控并发批量消费落库削峰。

### 3.2 消费参数与优雅停机

* **prefetch 与并发槽**：`judge-worker` 读取 `JUDGE_CONCURRENCY`（默认 2），同时作为主队列 `basic_qos(prefetch)`、消费协程数和执行器槽位数。部署时应与对应 `go-judge` 的 `-parallelism` 保持一致（本地 compose 为 2），否则多出的任务只会在 `go-judge` 内部排队。
* **连接与双通道协同规范**：`judge-worker` 每进程 1 个 AMQP connection，同一连接内主队列（`Qos(Concurrency)`）与死信队列（`Qos(1)`）使用独立 channel；任一 channel 异常断开或收到停机信号时通过派生 `connCtx` 同时取消两边订阅，防止单侧退出引发 `Wait()` 死锁；发布与消费亦保持独立 channel。
* **优雅停机**：收到 `SIGTERM` → `consumer.cancel` 停止拉新任务 → 等待在飞判题完成并回写 ACK（默认宽限 30s，从收到停机信号 / 连接开始关闭时计时）→ 关闭 channel/connection；未开始的任务用 `nack(true)` 归还队列。

### 3.3 故障兜底矩阵

| 故障场景 | 兜底机制 |
|---|---|
| 提交时 RabbitMQ 不可用 | `submission` 与 `judge_job` 已同事务落库，接口正常返回 `queued`；`core` 后台 `Dispatcher` 启动即扫描，收到失败信号立即唤醒补投（扫描出错按 3s 退避），空闲时每 15s 通过 `FOR UPDATE SKIP LOCKED` 兜底扫描接手多实例遗留任务 |
| MQ Confirm 成功，但写 `published_at` 前 `core` 宕机 | 重启后补投一次（至少一次投递），由下游 `GetJudgeTask` 跳过或 `core` 条件更新幂等吸收 |
| Worker 执行中途宕机或 `go-judge` 报 `Internal Error` | 未发送 `basic.ack` 或指数退避 `basic.reject(requeue=true)`，达 `x-delivery-limit=3` 后进入 `judge.dead`，由同进程死信通道原子收口为 `failed / SE` |
| `core` 回写成功，但 Worker 发 `basic.ack` 前断网 | MQ 重投后被 `core` 幂等逻辑吸收，不覆盖已有终态 |
| Worker 被硬杀导致 `fileId` 未清理 | `go-judge` 启动参数 `-file-timeout=2m` 自动回收 `/dev/shm` 孤儿文件 |

> **Outbox 发布并发**：每个 `core` 复用两条按需连接的独立 AMQP 会话，每条会话独占连接和 channel，分别处理 Confirm、退回和超时断连。实时投递与补投共用池，单次尝试含排队最多 2 秒。发布事务仍持有 PG 行锁等待 Confirm，最多并行占用两个数据库连接。压测见 [benchmark.md](benchmark.md)。

### 3.4 防重复提交、限流与请求幂等（已落地）

* `api` 网关对 `POST /v1/submissions` 在鉴权与前置参数校验（含可选 `request_id`：`^[A-Za-z0-9_-]{1,64}$`）之后、调用 `core` 之前，通过单条 Redis Lua 脚本原子执行：
  1. **同 `request_id` 幂等重试放行**（`judge:submit-req:<user_id>:<request_id>`，TTL 与限流窗口一致）：命中直接放行至 `core`（不触发 429 防重，也不重复扣减配额），由 PostgreSQL `(user_id, request_id)` 部分唯一索引返回原提交；同一 `request_id` 携带不同题目/模式/语言/源码时返回 `409 ERROR_REASON_SUBMISSION_REQUEST_ID_CONFLICT`；
  2. **10 秒同代码防重**（`judge:submit-debounce:<user_id>:<sha256>`，指纹对带长度前缀的 `slug | mode | lang | normalize(source)` 计算，`normalize` 统一换行符并裁剪行尾空白、保留注释与空行）：命中返回 `429 ERROR_REASON_SUBMISSION_DUPLICATE` + `Retry-After`，且**不扣减**限流配额；
  3. **按用户 10 次/分钟限流**（`judge:submit-rate:<user_id>`）：超限返回 `429 ERROR_REASON_SUBMISSION_RATE_LIMITED` + `Retry-After`；
  4. **失败回滚与兜底**：下游 `core` 报错时按 token Compare-And-Delete 释放防重锁；仅在 400–499（非 409）时释放 `request_id` 占位（5xx/超时保留以便重试穿透）；Redis 不可用时 fail-closed 返回 `503`。
* **长时间 `queued` 巡检与对账**（`internal/submission/queue/reconciler.go`）：`core` 每 30 秒只读扫描超过 2 分钟仍处于 `queued` 的记录，并通过 AMQP `QueueDeclarePassive` 检查主队列与死信队列深度和消费者数。未发布任务仅唤醒 Outbox 补投；已发布任务按 `broker_unreachable` / `no_consumers` / `queue_backlog` / `suspected_lost_or_stuck` 分级告警日志，**绝不凭等待时间自动重投**。

---

## 4. 执行器：`go-judge` 与沙箱隔离

采用 [`criyle/go-judge`](https://github.com/criyle/go-judge)（gRPC 接口）作为唯一代码执行器，不自研沙箱。

### 4.1 状态映射（`go-judge Status` → LeetGo Verdict）

| `go-judge Status` | LeetGo 裁决 |
|---|---|
| `Accepted` | 继续比对输出（一致 `AC`，不一致 `WA`） |
| `Time Limit Exceeded` | `TLE` |
| `Memory Limit Exceeded` | `MLE` |
| `Output Limit Exceeded` | `OLE` |
| `Signalled` / `Nonzero Exit Status` / `Dangerous Syscall` | `RE`（当前不单独区分 seccomp 拦截） |
| `File Error` / 其他未知状态 / RPC 失败 | 执行器错误，不落终态裁决；正式判题按瞬时故障退避重试，超过投递上限进入死信收口为 `SE` |

> 编译阶段：Go 编译超出 CPU / 内存 / 输出限制时保留 `TLE / MLE / OLE`，其余失败判 `CE`；Python 仅在第一个用例以非零退出且 stderr 为 `SyntaxError / IndentationError / TabError` 时判 `CE`。

### 4.2 资源限制与关键配置

| 项 | 默认基线 | go-judge 参数 / 字段 | 说明 |
|---|---|---|---|
| CPU 时间 | 正式判题取题目 `time_limit_ms`；样例试跑取题目限制但不超过 2s；自由试跑固定 1s；Go 编译 10s。暂无语言系数 | `cpuLimit`（ns） | 仅计子进程纯 CPU 时间 |
| 墙钟时间 | 运行取 `max(2×CPU, CPU+2s)`，gRPC 调用再多留 2s；Go 编译 13s | `clockLimit`（ns） | 拦截 `sleep(1000)` 类挂死 |
| 内存限制 | 正式判题取题目 `memory_limit_kb`；样例试跑不超过 256MB；自由试跑 64MB；Go 编译 512MB | `memoryLimit`（byte） | 依赖宿主机内核 ≥ 5.19 的 `memory.peak` 精确计量 |
| 进程数 | Go 编译 64，Go 运行 16（`GOMAXPROCS=2`），Python 运行 1 | `procLimit` | 防 fork bomb |
| 单次输出 | stdout / stderr 各 64KB；编译产物上限 32MB | `Collector.max` / `copyOutMax` | 防大输出打爆内存 |
| 临时磁盘 | `size=64m,nr_inodes=4096` | `-tmp-fs-param` | 本地 compose 已显式限制，防用户代码写爆临时工作目录 |
| 安全底线 | 本地 compose 已开 `-no-fallback`、`-file-timeout=2m`、`-parallelism=2`、`-tmp-fs-param=size=64m,nr_inodes=4096`、`-auth-token`（经 `GO_JUDGE_TOKEN` 注入），且镜像已锁定 `sha256` digest | `-no-fallback`、`-auth-token`、`-file-timeout=2m` | 禁 cgroup 静默降级、防未授权访问、防 `/dev/shm` 泄漏 |

### 4.3 语言执行基线（v1 仅 Go 与 Python）

* **Go**：执行镜像在构建期预热常用标准库（含 `encoding/json`）到只读目录 `/usr/local/share/leetgo-go-cache`；编译脚本每次将只读缓存复制到本次沙箱工作目录的 `GOCACHE`（兼顾编译速度与请求隔离），以 `go build -p 2 -o main ./*.go`（`CGO_ENABLED=0`、禁用网络与外部依赖）编译一次后复用 `fileId` 执行各用例，运行时设 `GOMAXPROCS=2`。
* **Python 3**：直接用 `python3` 执行源码，不单独做 `py_compile`，首个用例出现 `SyntaxError / IndentationError / TabError` 判 `CE`。

### 4.4 一题双模式与核心代码脚手架（`function` 模式）

每道题默认支持 `stdin_stdout`（ACM）模式；在 `problem_version.contract_json->'modes'` 中包含 `"function"` 并配置 `problem_version.drivers`（仅服务端读取，公开详情不返回）后，同一题可同时支持核心代码模式。两种模式共享**同一份 ACM 纯文本 `test_case`**；试跑与提交均携带 `mode`（仅当 `submission.mode = 'function'` 时 `GetJudgeTask` 返回 `driver`），试跑支持 `custom_input=true` 按样例文本格式执行单次输入。

* **Python**：`CopyIn` 包含 `main.py`（固定脚手架）、`driver.py` 与 `solution.py`。脚手架先保存真实 `_real_stdout` 并将 `sys.stdout` 重定向到 `sys.stderr`，再预编译 `solution.py`（捕获 `SyntaxError` 以 `traceback.print_exc(limit=0)` 输出并 `sys.exit(2)`，确保 `isPythonSyntaxError` 稳定判 `CE`）；随后导入 `driver`，将可选的 `driver.PRELUDE`（如 `ListNode`）注入用户模块命名空间并执行 `driver.run(_mod, sys.stdin.read())`，最后把返回值写回 `_real_stdout`。
* **Go**：`CopyIn` 包含 `leetgo_main.go`（固定脚手架）、`driver.go` 与 `solution.go`。用户代码若省略 `package` 声明，自动前置 `package main` 与 `//line solution.go:1` 保留原始报错行号。脚手架重定向 `os.Stdout` 到 `os.Stderr` 后调用 `leetgoRun(string(raw))`，出错输出到 `os.Stderr` 并 `os.Exit(1)`，成功将返回值写回真实 stdout。

#### 题目与模板格式约束

核心代码模式统一对齐 LeetCode 官方习惯，确保题解和用户代码可直接复用：

| 维度 | 约定 |
|---|---|
| **Python 模板** | 统一使用 `class Solution:` + 驼峰方法名（如 `def twoSum(self, nums: list[int], target: int) -> list[int]:`） |
| **Python Driver** | 每次执行通过 `mod.Solution().<method>(...)` 新建实例以隔离状态；需先校验 `Solution` 类与目标方法存在；自定义类型（如 `ListNode`、`TreeNode`）经 `PRELUDE = {"ListNode": ListNode}` 注入用户模块命名空间 |
| **Go 模板** | 统一使用顶层驼峰函数（如 `func twoSum(nums []int, target int) []int`），不写 `package main`（由执行器自动前置 `package main` 与 `//line solution.go:1`） |
| **Go Driver** | 声明 `package main`，实现 `func leetgoRun(raw string) (string, error)`，并在同包内定义 `ListNode` 等自定义结构体 |
| **测试用例格式** | 两种模式共享同一份 ACM 纯文本 `test_case.input` 与 `test_case.expected`（JSON 对用户透明）；Driver 负责解析纯文本输入、调用用户函数并将结果格式化为期望的纯文本输出；顺序无关的返回值由 Driver 规范化排序；指针结构（链表/树）由 Driver 做成环检测后再序列化 |

---

## 5. 判题器自测与 LLM Hack 边界

* **判题器自测集（M2 必建）**：维护固定回归用例集，覆盖 `AC / WA / TLE / MLE / RE / CE / OLE / fork bomb / 无限睡眠`；每次升级执行镜像或修改 `internal/judge` 必跑，作为判题正确性的底线保障。
* **与 LLM Hack 复核的边界**：判题主链路永远只输出确定性沙箱裁决；如果用户在全量用例 `AC` 后触发了异步 **LLM Hack 复核**，该流程由 `agent` 消费 `q agent.hack` 执行，同样必须将 LLM 提案的 Hack 输入送进 `go-judge` 与题目标程对拍——复现差异后由管理员审核，采纳的用例随新版本发布（详见 [`ai.md`](ai.md)）。
