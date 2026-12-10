# 正式提交、事务 Outbox 与消息可靠性复盘

> 面向自我理解与面试口述的专题笔记（覆盖提交入库与 Outbox 投递链路；下游消费、沙箱判题、退避重试与死信兜底见 [`judge-pipeline.md`](judge-pipeline.md)）。

---

## 1. 一分钟怎么讲清楚

用户提交代码时，必须同时完成「PostgreSQL 落库」和「RabbitMQ 发判题任务」两件事，不能直接双写（否则容易出现库里有提交但 MQ 丢消息，或消息先到但库里查不到）。

LeetGo 用 **Transactional Outbox（本地消息表）+ 优先同步投递 + 至少一次投递 + 下游幂等** 解决：

* **同事务落库**：`core` 在同一个 PostgreSQL 本地事务里，原子锁定题目当前版本写入 `submission`，同时插入 `judge_job`（`published_at IS NULL`）作为发件箱。
* **低延迟同步优先**：事务提交后立刻尝试同步发 RabbitMQ（`persistent` + `mandatory` + Publisher Confirm），Broker 一确认就放行 HTTP 响应，后台事务异步写入 `published_at`。
* **无冲突后台补投**：后台 `Dispatcher` 启动即扫描，投递失败信号可唤醒空闲扫描，扫描出错后等待 3 秒再试。空闲时每 15 秒通过部分索引和 `FOR UPDATE SKIP LOCKED` 检查一次，接手其他副本遗留的任务。
* **幂等闭环（M1）**：Outbox 语义是「至少一次投递」，由下游 `judge-worker` 判前校验 + `core` 条件原子更新 `WHERE id = $1 AND state = 'queued'` 兜底幂等，确认落库后再 `basic.ack`。

---

## 2. 核心链路与关键机制

### 2.1 提交入库与 Outbox 投递流程

```mermaid
sequenceDiagram
    participant API as api
    participant UC as core / Usecase
    participant PG as PostgreSQL
    participant D as Dispatcher + Publisher
    participant MQ as RabbitMQ (quorum)

    API->>UC: CreateOwnedSubmission(user, slug, lang, source)
    UC->>PG: 单事务：InsertSubmission(锁 current_version_id) + InsertJudgeJob(published_at=NULL)
    PG-->>UC: 提交成功
    UC->>D: DispatchSubmissionJob(jobID)
    D->>PG: 短事务：LockUnpublishedJudgeJobByID (FOR UPDATE)
    D->>MQ: Publish(persistent, mandatory=true, {"job_id": ...})
    MQ-->>D: Publisher Confirm（且无 basic.return）
    D-->>UC: 立刻唤醒请求返回 HTTP 200 (state=queued)
    D->>PG: 后台事务继续 MarkJudgeJobPublished + COMMIT
    Note over D,MQ: 若发布失败：HTTP 仍返回 200，立即唤醒 Dispatcher.Run 补投（扫描出错按 3s 退避，空闲每 15s 兜底）
```

### 2.2 代码里落地的 5 个工程细节

1. **单 SQL 原子校验发布态并锁定题目版本**（`db/queries/submission.sql`）
   * `INSERT INTO submission ... SELECT ..., p.id, p.current_version_id ... FROM problem p WHERE p.slug = $1 AND p.status = 'published' RETURNING *`。
   * 一条 SQL 原子完成「校验已发布 + 取当前不可变版本 + 插入提交」，再配合复合外键 `(problem_id, problem_version_id) REFERENCES problem_version(problem_id, id)`，彻底避免先查后插的 TOCTOU 竞态。
2. **部分索引 + `FOR UPDATE SKIP LOCKED` 支持多副本无冲突补投**（`db/queries/judge_job.sql`）
   * 建部分索引 `CREATE INDEX judge_job_unpublished_idx ON judge_job (created_at, id) WHERE published_at IS NULL`：只索引极少量的未发送任务，体积极小、扫描极快。
   * 补投查询用 `ORDER BY created_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`：多个 `core` 副本同时扫发件箱时，直接跳过已被其他副本锁住的行，既不阻塞也不重复争抢。
3. **Confirm 后提前唤醒请求 + 脱离请求上下文记账**（`dispatcher.go`）
   * 在 `d.inFlight.Go` 协程里用 `context.WithoutCancel(ctx)` 跑发布与落库记账；一旦 RabbitMQ Confirm 返回就往 `ready` channel 发信号放行 HTTP 响应，用户不必等后面的 `MarkJudgeJobPublished` 落库；服务停机时通过 `Dispatcher.Wait()` 排空在飞投递。
4. **真正的「已入队」确认：`mandatory` + `basic.return` + Publisher Confirm**（`publisher.go`）
   * 开启通道 `Confirm` 模式，消息设 `DeliveryMode: amqp.Persistent` 与 `mandatory: true`，并且监听 `ch.NotifyReturn`。
   * 收到 Confirm 后同步检查 `p.returned`：因为 RabbitMQ 规定无法路由的消息会**先发 `basic.return`，再发 Confirm**，二者一起校验才能确认消息真的进了队列而不是在 Exchange 被丢弃。
5. **底层 AMQP 阻塞防卡死**（`publisher.go`）
   * `amqp091-go` 的握手、拓扑声明和部分发布路径不原生响应 `context` 取消，因此用 `context.AfterFunc(ctx, func() { _ = socket.Close() })` 在 2 秒超时后强制关底层 TCP 连接，防止协程永久泄漏，并断开重连。

### 2.3 全链路故障推演（为什么不会丢、也不会写乱）

| 故障点 | 现象 | 兜底结果 |
|---|---|---|
| 提交时 RabbitMQ 挂了 | 同步发布报错 | `submission` 和 `judge_job` 已落库，HTTP 仍返回 `queued`；`Dispatcher.Run` 收到 `d.retry` 信号后立即补投，扫描报错时按 3 秒退避重试，MQ 恢复即自动续上 |
| MQ Confirm 成功，写 `published_at` 前 `core` 宕机 | 重启后该条记录仍为 `published_at IS NULL` | 启动扫描重发一次（**至少一次投递**）→ 下游按 `job_id` 幂等吸收，不覆盖终态 |
| 多副本下实例 A 提交 DB 事务后、发 MQ 前崩溃 | `judge_job` 仍为 `published_at IS NULL`，实例 B 未收到 `d.retry` | 实例 B 空闲每 15 秒通过部分索引与 `FOR UPDATE SKIP LOCKED` 兜底扫描接手补投，不依赖实例 A 重启 |
| Worker 判题一半宕机或 `go-judge` 报 `Internal Error` | 未发送 `basic.ack` 或指数退避 `basic.reject(true)` | RabbitMQ 重投给其他 Worker；已配置 quorum queue `x-delivery-limit=3` + 死信队列 `judge.dead` 原子收口 `failed / SE` |
| Worker 调 `core` 回写终态成功，ACK 前断网 | MQ 重投同一 `job_id` | `core` 查任务发现已终态（或条件更新 `WHERE state='queued'` 影响 0 行），直接返回成功确认，Worker 安全 ACK |

---

## 3. 面试高频追问与已知局限

### Q1：为什么不用「写完 DB 直接发 MQ」，一定要多建一张 `judge_job` 表？
* 直接双写存在两个致命窗口：① DB 提交后、发 MQ 前进程崩了或网络断了 → **任务永久丢失**，用户永远卡在 `queued`；② 先发 MQ 再写 DB → Worker 消费速度比 DB 提交快时查不到记录，或 DB 回滚了但 MQ 已经发出去。
* 建本地消息表（Outbox）把「写业务数据」和「登记待发消息」收进同一个本地事务，借 PostgreSQL ACID 换来跨系统的最终一致性，不需要引入重量级 2PC / 分布式事务框架。

### Q2：当前 `publishJob` 在 PostgreSQL 事务里等待 RabbitMQ Confirm，高并发下有什么隐患？
* **坦诚点出当前代码的真实边界**（面试极加分！）：
  1. **事务内做网络 IO**：[judge_job.go](../../internal/data/judge_job.go) 当前在 `pgx.BeginFunc` 里持行锁调用 `publish`；如果 RabbitMQ 响应变慢，这条事务会占住一条 PG 连接和行锁，直到确认返回或 2 秒超时（超时在 `dispatcher.go` 的 `tryPublish` 里设置）。
  2. **单 channel 串行发布**：[dispatcher.go](../../internal/submission/queue/dispatcher.go) 的 `d.inUse`（容量 1）让单个 `core` 实例一次只等一条消息的 Confirm。正因为串行，同一时刻只有一条发布事务占连接，**真正的问题是吞吐**：并发提交在信号量上排队，`POST /v1/submissions` 延迟随排队增长，单实例发布吞吐上限约为 1 /（事务 + Confirm 往返耗时）；排队超过 2 秒的任务会放弃同步发布，交给分发器补投。
* **为什么现在这样写 & 怎么演进**：早期并发量下「持锁发布 + 立刻标记」逻辑最简、几乎零重复发；吞吐上涨后，演进为 **AMQP channel 池** + **解耦长事务**（改为短事务写入租约时间 `publishing_until` 后立即释放 DB 连接，发完 MQ Confirm 再开一个短事务写 `published_at`）。

### Q3：为什么只发 `{"job_id":"..."}`（瘦消息），不把代码和用例塞进 RabbitMQ？
* 源码最大 64KB，测试用例可能上百 KB；塞进 MQ 会显著放大 Broker 内存与磁盘持久化压力，还会让 Outbox 补投不得不联表拼装大载荷。
* 发瘦消息（< 100B）让 RabbitMQ 只做轻量可靠信封，Worker 收到后内网 1 次 gRPC（< 1ms）找 `core` 拉执行单——还能**在编译前顺手检查是否已经终态**，跳过重复判题；测试用例按不可变 `problem_version_id` 在 Worker 本地 LRU 缓存，热路径几乎不打 `core`。

### Q4：RabbitMQ 开启 Publisher Confirm 还不够吗？为什么要加 `mandatory: true` + `NotifyReturn`？
* **经典坑点**：Publisher Confirm 只表示消息到达了 Exchange 并落盘，**即使 Routing Key 匹配不到任何队列，RabbitMQ 默认静默丢弃后依然会返回 Confirm Ack**。
* 只有同时设置 `mandatory: true` 并检查 `basic.return`（协议保证 `basic.return` 一定先于对应的 Confirm 到达），才能 100% 确认消息真正路由进了目标队列。

### Q5：为什么判题队列选 RabbitMQ（quorum queue）而不是 Kafka 或 Redis？
* **对比 Kafka**：Kafka 是高吞吐顺序日志流，分区内只能按 offset 顺序提交，不擅长「单条任务按需 ACK、单条失败延迟退避重试、单条超限进死信队列」以及按执行槽 `prefetch` 精准控流；判题是典型**工作队列**，RabbitMQ 的逐消息 ACK + quorum queue 原生重试/DLX 更贴合。
* **对比 Redis**：Redis Pub/Sub 发后即忘会丢任务；Redis List 没有原生 ACK/重投/死信，用 Streams 自己维护消费组、超时认领和死信又是在重复造 RabbitMQ 的轮子。因此项目严守不变量 I8：**RabbitMQ 做工作队列，Redis Pub/Sub 只做实时事件扇出**。

### Q6：既然已经建了 `judge_job` 表，为什么不直接去掉 RabbitMQ、纯靠 PostgreSQL 表做队列？
* 如果去掉 RabbitMQ 只保留 `judge_job`，它就从「事务 Outbox」变成一个 **PG-backed 队列**。两边都能做到至少一次投递，取舍主要在**隔离性与运维复用**：
  * **性能与主库隔离**：纯 PG 队列在领任务、心跳续约、失败重调度、完成归档时全打在主库上，突发高峰下容易给主库连接池和 `VACUUM` 带来写放大；当前 Outbox + MQ 正常只需插入 `judge_job` 和标记 `published_at`，消费/心跳/重投全由 RabbitMQ 承接，每个空闲 `Dispatcher` 每 15 秒查询一次未发布任务。
  * **崩溃恢复与机制成本**：RabbitMQ 断线后依赖 AMQP 10s 心跳自动重投 `Unacked` 消息，并原生提供 `prefetch` 背压、`x-delivery-limit` 与死信队列；纯 PG 队列必须自己实现租约（`locked_until`）、长任务续约协程、过期回收扫描器与退避调度。
  * **项目边界决策**：系统原本就为异步邮件引入了 RabbitMQ，复用成本接近零；同时 `AGENTS.md` 规定仅 `core` 连 PostgreSQL，`judge-worker` 不直接连库，因此把调度交给 RabbitMQ 最契合架构分工。（若未来做“中小体量且无现成 MQ”的新项目，PG 队列减少一个中间件反而是务实选项。）

### Q7：正常链路下写入 `judge_job` 后还要 `UPDATE published_at`，算写放大吗？能不能跳过更新全交给兜底扫描？
* 正常链路是「Tx1 插 `submission` + `judge_job` → 同步发 MQ Confirm → 放行 HTTP 响应 → Tx2 更新 `published_at`」。虽然每次确实多 1 次单行 `UPDATE`，但它带来明显收益：通过部分索引 `WHERE published_at IS NULL` 让正常消息立刻移出索引，兜底扫描集始终接近 0 行，不会在重启时把历史提交全量重投一遍。
* `judge_job` 还承担另一半职责：`GetJudgeTask`、`CompleteSubmissionByJob` 和 `GetSubmissionStateByJob` 都通过 `job_id` 反向关联 `submission_id`，所以不能在发布后直接删行（否则需要调整 MQ 消息直接传 `submission_id` 并改造关联路径）。
* 如果真想省掉 `published_at` 更新，兜底就得改为「定时扫描超过 N 秒仍停在 `submission.state = 'queued'` 的旧记录补发」——前提是能接受判题排队超过 N 秒触发误补投、且下游已有完全幂等保障；而对当前系统来说，比单行 `UPDATE` 更早成为瓶颈的是「持 PG 行锁等待 MQ Confirm」与单 channel 串行发布（见 Q2）。

---

## 4. 源码锚点（复习速查）

* 下游消费、沙箱判题与死信兜底专题：[`judge-pipeline.md`](judge-pipeline.md)

* 原子锁版本插入提交 SQL：[`db/queries/submission.sql`](../../db/queries/submission.sql)
* Outbox 部分索引与 `FOR UPDATE SKIP LOCKED` SQL：[`db/migrations/000011_judge_jobs.up.sql`](../../db/migrations/000011_judge_jobs.up.sql)、[`db/queries/judge_job.sql`](../../db/queries/judge_job.sql)
* 同事务落库 `submission` + `judge_job`：[`internal/data/submission.go`](../../internal/data/submission.go)
* 持锁发布并记账 `published_at`：[`internal/data/judge_job.go`](../../internal/data/judge_job.go)
* 优先同步投递、失败即刻唤醒、3 秒错误退避与 15 秒空闲兜底扫描：[`internal/submission/queue/dispatcher.go`](../../internal/submission/queue/dispatcher.go)
* RabbitMQ quorum queue 声明、Confirm + `mandatory` + `context.AfterFunc` 超时断连：[`internal/submission/queue/publisher.go`](../../internal/submission/queue/publisher.go)
* `core` 启动挂载后台补投协程与优雅停机等待：[`cmd/core/main.go`](../../cmd/core/main.go)
