# 判题消费、沙箱执行与死信兜底复盘

> 面向自我理解与面试口述的专题笔记（覆盖「MQ 消费 → 用例缓存 → `go-judge` 判题 → 幂等回写 → 重试与 `judge.dead` 死信兜底 → 前端短轮询」全过程；上游「同事务落库 + Outbox 投递」见 [`submission-outbox.md`](submission-outbox.md)）。

---

## 1. 一分钟怎么讲清楚

提交任务进入 RabbitMQ 后，`judge-worker` 承担**消费调度、沙箱执行与异常兜底**，核心目标是不丢任务、不乱写终态、异常不堵队列、也不连 PostgreSQL：

* **进程边界与瘦消息**：`judge-worker` 无数据库凭据，只从 RabbitMQ 消费极小信封 `{"job_id":"..."}`，通过内网 gRPC 向 `core` 拉取源码与限制（已终态直接跳过 ACK），测试用例按不可变 `problem_version_id` 缓存在进程内 64MB LRU 中，热路径不重复查库。
* **确定性沙箱判题**：复用 `internal/judge.Runner.Judge` 在 `go-judge` 中执行（Go 预热只读 `GOCACHE` 并一次编译缓存 `fileId` 复用；Python 首条用例语法错误判 `CE`），串行比对全部用例，**首个失败即停**并对诊断字段做 4KB UTF-8 安全截断。
* **幂等写回先确认再 ACK**：`core` 用 `WHERE s.state = 'queued'` 条件原子更新终态；`applied=false` 也返回成功确认让 Worker 安全 ACK，保证至少一次投递不覆盖已有终态。
* **重试退避与死信兜底**：`judge.submit.normal` 为 quorum queue（`x-delivery-limit=3` + `at-least-once` 死信策略）；沙箱或 `core` 瞬断时按 `x-delivery-count` 指数退避（`2s → 4s → 8s`）并通过 `basic.reject(requeue=true)` 计数重投；超过上限或被拒收的消息进入 `leetgo.dlx` → `judge.dead`，由同进程独立通道消费并将仍为 `queued` 的提交原子收口为 `failed / SE`。

---

## 2. 核心链路与关键机制

### 2.1 消费决策与死信兜底闭环

```mermaid
flowchart TD
    Q["judge.submit.normal (quorum, delivery-limit=3)"] --> Fetch["ProcessMessage: 拉任务 GetJudgeTask"]
    Fetch -->|"非 JSON / 空 job_id / 400 / 404"| RejectMain["basic.reject(requeue=false)"]
    Fetch -->|"非 queued 状态 (已终态)"| AckSkip["跳过执行 -> basic.ack"]
    Fetch -->|"core 瞬断 / Unavailable"| RetryMain["按 x-delivery-count 退避 -> basic.reject(requeue=true)"]
    Fetch -->|"queued 且参数合法"| Cache["查本地 64MB LRU 用例缓存 (未命中调 core)"]
    Cache --> Judge["go-judge 沙箱编译与串行判题 (首个失败即停)"]
    Judge -->|"沙箱基础设施故障"| RetryMain
    Judge -->|"裁决结果 ReportJudgeResult"| Report["core 条件原子更新 WHERE state='queued'"]
    Report -->|"成功确认 (含 applied=false)"| AckDone["basic.ack"]
    Report -->|"400 / 404 拒绝"| RejectMain
    Report -->|"core 瞬断"| RetryMain

    RetryMain -->|"未超 3 次重投回队列"| Q
    RetryMain -->|"超过 x-delivery-limit=3"| DLX["leetgo.dlx (rk: dead.judge)"]
    RejectMain --> DLX
    DLX --> DLQ["judge.dead (quorum, delivery-limit=-1)"]

    DLQ --> DeadProc["ProcessDeadLetter: 回写 state=failed, verdict=SE"]
    DeadProc -->|"非 JSON / 400 / 404"| DeadDrop["basic.reject(requeue=false) 丢弃并告警"]
    DeadProc -->|"成功或已终态 (applied=false)"| DeadAck["basic.ack"]
    DeadProc -->|"core 瞬断"| DeadRetry["指数退避 -> basic.nack(requeue=true)"]
    DeadRetry --> DLQ
```

### 2.2 代码里落地的 6 个工程细节

1. **不可变版本 64MB 字节上限只读 LRU 缓存**（[`internal/judgeworker/cache.go`](../../internal/judgeworker/cache.go)）
   * 依赖核心不变量 I4（`/admin` 改题一定创建新的 `problem_version_id`），因此缓存不需要 TTL 或失效通知。
   * 淘汰阈值按**近似内存字节数**（`DefaultCacheBytes = 64 << 20`）而不是条数控制，防止少数含大数据的题目撑爆 Worker 内存；单题超过上限时直接跳过写入，不驱逐已有热题。
   * **操作边界**：只有人工直接改 SQL 往同一个旧 `problem_version_id` 原地追加用例时才会命中旧缓存，此时重启 `judge-worker` 即可刷新。
2. **`go-judge` 编译复用、首败即停与 4KB UTF-8 截断**（[`internal/judge/judge.go`](../../internal/judge/judge.go)、[`go.go`](../../internal/judge/go.go)、[`python.go`](../../internal/judge/python.go)）
   * Go 每次调用沙箱内的 `/usr/local/bin/leetgo-go-build`（复刻构建期预热只读 `GOCACHE` 进 `/w/.go-cache`，`CGO_ENABLED=0` 禁网），编译产物通过 `copyOutCached` 拿到 `fileId`，全部用例复用同一二进制，`defer p.deleteFile` 清理（Worker 被硬杀时由 `go-judge` `-file-timeout=2m` 自动回收 `/dev/shm`）。
   * Python 不单独做 `py_compile`，而是仅在首个用例遇到非零退出且 `stderr` 符合 `File "..." + SyntaxError/IndentationError/TabError` 格式时判定为 `CE`（未跑完用例不写入 `time_ms / memory_kb`）。
   * 单用例使用 1 倍题目 `CPULimit` 与配套 `ClockLimit`（拦截 `sleep` 挂死）；遇到首个未通过用例立即停止后续执行并收集 `FailedCase`，各字段（`Input / Expected / Actual / Stderr`）按 `DiagnosticLimit = 4KB` 沿 `utf8.RuneStart` 回退截断，不劈裂中文字符。
3. **`core` 条件原子更新 + 幂等吸收重投**（[`db/queries/submission.sql`](../../db/queries/submission.sql)、[`internal/data/submission.go`](../../internal/data/submission.go)）
   * 终态写回 SQL 严格限定 `WHERE j.id = $1 AND s.state = 'queued'`，配合表级约束 `submission_result_state_check` 保证状态机与裁决字段、耗时、`judged_at` 严丝合缝。
   * 影响行数为 0 时继续通过 `GetSubmissionStateByJob` 区分「任务真不存在（返回 `NotFound`）」与「已被抢先判完或被死信收口（返回 `applied=false`）」，后者让 Worker 正常 `basic.ack`，绝不覆盖首份有效裁决。
4. **Quorum Queue 死信拓扑与 RabbitMQ 4.3+ `reject/nack` 语义差异**（[`internal/submission/queue/publisher.go`](../../internal/submission/queue/publisher.go)、[`internal/judgeworker/consumer.go`](../../internal/judgeworker/consumer.go)）
   * **前置配置约束**：主队列声明 `x-dead-letter-strategy: "at-least-once"` 保证死信转发不因 Broker 抖动丢失，RabbitMQ 要求必须显式搭配 `x-overflow: "reject-publish"`，否则会静默退化为 `at-most-once`。
   * **死信队列无限重投**：RabbitMQ 4.0+ 对 quorum queue 默认设 `delivery-limit=20`，若不显式为 `judge.dead` 指定 `x-delivery-limit: -1`，当 `core` 连续故障超过 20 次时会把等待收口为 `SE` 的死信直接丢掉，导致用户永远卡在 `queued`。
   * **RabbitMQ 4.3+ 实测关键差异**：4.3 起（本机为 RabbitMQ 4.4.0）quorum queue 区分两种重投语义——只有 `basic.reject(requeue=true)` 会递增 `x-delivery-count` 并计入 `x-delivery-limit`；而 `basic.nack(requeue=true)` 只递增 `x-acquired-count`、**永远不会触发死信**。因此消费端对**判题重试**统一用 `d.Reject(true)`，对**停机时未开始执行的消息归还**使用 `d.Nack(false, true)`，做到既能触发死信，又不在优雅重启时误消耗重试次数；同时 `judge.dead` 也用 `d.Nack(false, true)` 保证永久不丢。
5. **双通道协同消费与防死锁优雅停机**（[`internal/judgeworker/consumer.go`](../../internal/judgeworker/consumer.go)）
   * 单 AMQP 连接内维护两条独立 channel：主队列 `ch`（`Qos(Concurrency)`，互斥锁 `ackMu`）与死信队列 `dlqCh`（`Qos(1)` 单协程有序退避，互斥锁 `dlqAckMu`）。
   * 用派生的 `connCtx / connCancel` 协同两边生命周期：只要任一条 channel 发生异常关闭或 ACK 报错，立即调用 `connCancel()` 同时取消两边订阅，防止其中一条 channel 断线后另一条继续阻塞在 `wg.Wait()` 造成连接卡死。
   * 收到 `SIGTERM` 先向 Broker 发 `ch.Cancel` / `dlqCh.Cancel` 停拉新消息；已经进入执行的任务通过 `context.WithoutCancel(ctx)` + `ShutdownGrace`（默认 30s）等待落库 ACK 后再关连接，尚未开始执行但留在本地缓冲的消息立刻 `d.Nack(false, true)` 归还。
6. **前端阶梯短轮询与试跑/提交互斥面板**（[`problem-page.tsx`](../../web/src/features/problem/problem-page.tsx)、[`code-editor.tsx`](../../web/src/features/problem/code-editor.tsx)、[`submission-status.tsx`](../../web/src/features/problem/submission-status.tsx)）
   * 提交后采用链式 `setTimeout`（非固定 `setInterval`，避免请求堆积）按 `[600, 1000, 1000, 1500, 2000]` 毫秒阶梯查询 `GET /v1/submissions/{id}`，最多 40 次；连续报错 5 次停止自动轮询并暴露手动重试按钮；401 时唤起登录；切语言、卸载或提交同语言新代码时自动清理旧定时器。
   * 底部状态面板通过 `activePanel: 'run' | 'submit'` 严格互斥展示，试跑看样例期望与实际输出，提交只看全量裁决与首个失败用例详情。

### 2.3 消息结果决策对照表

| 队列 | 触发场景 | `Processor` 返回值 | AMQP 动作 | 下一步结果 |
|---|---|---|---|---|
| `judge.submit.normal` | 正常判完落库（含 `applied=false` 幂等跳过）或已终态 | `OutcomeAck` | `d.Ack(false)` | 任务正常结束，出队 |
| `judge.submit.normal` | 沙箱 / `core` 临时故障（非 400/404） | `OutcomeRetry` | 按 `x-delivery-count` 指数退避后 `d.Reject(true)` | 重投队列；超 3 次后入 `judge.dead` |
| `judge.submit.normal` | 非法 JSON、空 `job_id`、`core` 返回 400/404 | `OutcomeReject` | `d.Reject(false)` | 立即路由到 `judge.dead` |
| `judge.submit.normal` | `SIGTERM` 停机时队列未开始消费的缓冲消息 | 未执行 | `d.Nack(false, true)` | 归还队列且不计入 `delivery-limit` |
| `judge.dead` | 成功写入 `failed / SE` 或已被正常判题写过终态 | `OutcomeAck` | `d.Ack(false)` | 重置局部退避计数并结束 |
| `judge.dead` | 畸形 JSON、空 `job_id` 或 `job_id` 不存在（400/404） | `OutcomeReject` | `d.Reject(false)` | 记录 `ERROR` 日志并从死信出队 |
| `judge.dead` | `core` 暂时不可用 | `OutcomeRetry` | 按 `retryAttempt` 指数退避后 `d.Nack(false, true)` | 留在死信等待恢复，永不丢弃 |

---

## 3. 面试高频追问与已知局限

### Q1：为什么主队列重试必须调用 `basic.reject(requeue=true)` 而不是 `basic.nack(requeue=true)`？
* 在 RabbitMQ 4.3+（本机跑在 4.4.0）里，`quorum` 队列严格区分两者的语义：`basic.reject(requeue=true)` 表示**消费失败重投**，会同时递增 `x-delivery-count` 与 `x-acquired-count`；而 `basic.nack(requeue=true)` 表示**消费者未处理完批量退回**，只递增 `x-acquired-count`、不计入 `x-delivery-limit`。
* 如果错误地用 `d.Nack(false, true)` 重试故障任务，`go-judge` 持续宕机时消息会永远在主队列空转，死信队列永远收不到。反过来，优雅停机归还未开始的缓冲消息用 `d.Nack(false, true)`，恰好能避免重启把正常任务消耗掉重试次数。

### Q2：为什么 `judge.dead` 要配 `x-delivery-limit: -1`？如果 `core` 挂了几分钟，死信会丢吗？
* 不会丢。RabbitMQ 4.0 起 quorum queue 默认带 `delivery-limit=20`，而 `judge.dead` 本身没有第二级死信交换机，如果沿用默认值，`core` 宕机导致死信消费者重投 20 次后会把消息**直接静默删除**。
* 配为 `-1`（unlimited）配合 `d.Nack(false, true)` 和消费者上限 `15s` 的指数退避，哪怕 `core` 维护几分钟，死信也能温和等待并在恢复后把所有遗留提交收口为 `failed / SE`。

### Q3：为什么退避等待放在 `judge-worker` 侧，而不是用 RabbitMQ 4.3 原生的 `x-delayed-retry-type`？
* 第一，兼容性更好：不强绑定 RabbitMQ ≥ 4.3 的私有队列参数，在 4.0 / 4.1 / 4.2 集群上同样能按 `x-delivery-count` 实现 `2s → 4s → 8s` 退避。
* 第二，可热切换：生产环境如果是 RabbitMQ ≥ 4.3 且队列积压敏感（不希望退避期间占住 worker goroutine），无需改代码或重建队列，运维可以直接在服务端下发 `rabbitmqctl set_policy ... '{"delayed-retry-type":"failed","delayed-retry-min":2000,"delayed-retry-max":15000}'`，并把 worker 启动选项的 `RetryDelay` 调小即可无缝交给 Broker。

### Q4：为什么 `judge-worker` 本地缓存 64MB 用例不需要失效逻辑？有没有已知边界？
* 因为题目表与题目版本表分离，`problem_version` 落库即不可变（I4），`submission` 和 `judge_job` 永远锁定提交当时的 `problem_version_id`。
* **已知边界**：仅在开发阶段用 SQL 往**同一个** `problem_version_id` 原地插新用例时（如直接重导种子脚本），已加载过该版本的 `judge-worker` 会读到缓存中的旧切片，需要重启 worker；生产 `/admin` 改题一定会生成新版本 ID，不存在这个问题。

### Q5：为什么坚持“先 `core` 落库确认再 `basic.ack`”，不怕回写后 ACK 丢了导致重判吗？
* 这是一个**主动取舍**：“先 ACK 再落库”一旦写库失败或进程崩溃，任务就永久丢失且用户永远卡在 `queued`；而“先落库再 ACK”最多只在「写库已成功、发 `Ack` 前瞬间断网」这个极窄窗口触发一次重投。
* 即使真发生重投，新拿到的 Worker 在调用 `GetJudgeTask` 时发现 `state != 'queued'` 会直接跳过沙箱直接 ACK；即便两份投递并发执行，也会被 PostgreSQL `WHERE state = 'queued'` 的条件更新幂等吸收。

### Q6：为什么前端结果通知先用短轮询而不直接做 SSE？
* 判题大多在百毫秒到几秒内结束，M1 阶段先用链式阶梯短轮询即可零新增连接模型跑通端到端闭环，并天然避开浏览器标签休眠、反代缓冲（`X-Accel-Buffering`）与断线补发等边缘问题。
* M2 升级 SSE 时，不变量 I8 已经铺好：`core` 更新终态时向 Redis Pub/Sub 扇出通知，`api` 采用**「先 `SUBSCRIBE` Redis 频道 → 再查一次 `core` 当前状态」**，哪怕事件在建流前后 1ms 发出也不会漏推。

---

## 4. 源码锚点（复习速查）

* RabbitMQ 主/死信 quorum queue 拓扑声明：[`internal/submission/queue/publisher.go`](../../internal/submission/queue/publisher.go)
* `judge-worker` 入口与环境变量：[`cmd/judge-worker/main.go`](../../cmd/judge-worker/main.go)
* 双通道消费、指数退避 `basic.reject(true)` 与优雅停机：[`internal/judgeworker/consumer.go`](../../internal/judgeworker/consumer.go)
* 判题编排与死信 `failed / SE` 收口：[`internal/judgeworker/processor.go`](../../internal/judgeworker/processor.go)
* 64MB 按版本字节上限只读 LRU 用例缓存：[`internal/judgeworker/cache.go`](../../internal/judgeworker/cache.go)
* 沙箱正式判题（编译复用、首败即停、4KB UTF-8 截断）：[`internal/judge/judge.go`](../../internal/judge/judge.go)、[`internal/judge/go.go`](../../internal/judge/go.go)、[`internal/judge/python.go`](../../internal/judge/python.go)
* `core` 条件原子幂等回写 SQL 与仓储：[`db/queries/submission.sql`](../../db/queries/submission.sql)、[`internal/data/submission.go`](../../internal/data/submission.go)
* 判题结果状态机与约束迁移：[`db/migrations/000013_submission_judge_result.up.sql`](../../db/migrations/000013_submission_judge_result.up.sql)
* 内部判题契约转换与参数校验：[`internal/service/submission.go`](../../internal/service/submission.go)
* 前端阶梯短轮询与试跑/提交互斥面板：[`web/src/features/problem/code-editor.tsx`](../../web/src/features/problem/code-editor.tsx)、[`web/src/features/problem/submission-status.tsx`](../../web/src/features/problem/submission-status.tsx)、[`web/src/features/problem/submission.ts`](../../web/src/features/problem/submission.ts)
