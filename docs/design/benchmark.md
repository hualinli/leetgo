# 压测与故障注入方案（M2.5）

> 对应 [`roadmap.md`](../roadmap.md) 的 M2.5。本文定义**测什么、怎么测、结果怎么写**；测出的数据放在 `docs/benchmark/<日期>-<场景>.md`，不回写本文。
> 判题链路与容量参数以 [`judge.md`](judge.md) 为准。

---

## 1. 先建立容量模型

OJ 的瓶颈在沙箱 CPU，不在 API QPS。正式判题的理论吞吐上限：

$$
\text{判题吞吐上限（次/秒）} \approx \frac{\min(\sum \text{go-judge parallelism},\ \text{沙箱可用核数})}{\text{单次判题平均墙钟耗时（秒）}}
$$

* 单次判题耗时由题目和裁决决定：**纯 CPU 死循环类 TLE 约在 `CpuTimeLimit` 处终止**（1s 时限约占槽 1s），而**睡眠/阻塞类挂死会占满墙钟上限**（`max(2×CPU, CPU+2s)`，1s 时限约占槽 3s），所以负载模型里必须写明 TLE 比例及类型。
* 压测报告要把实测吞吐与理论上限放在一起，差值就是调度、编译、gRPC 和回写的开销。
* 不追求 API 万级 QPS 这类数字。对 OJ 有意义的是：**判题吞吐、端到端延迟分段、洪峰排空时间、故障下零丢失**。

### 当前代码中的容量旋钮

| 旋钮 | 当前值 | 位置 |
|---|---|---|
| 试跑并发槽 | 每个 `api` 进程 2，满则 429 | `internal/judge`（`NewRunner`） |
| 试跑限流 | 10 次/分钟/用户 | `internal/problem/gateway/run_limit.go` |
| 提交限流与防重 | 10 次/分钟/用户，10 秒同代码防重 | `internal/submission/gateway/limit.go` |
| 判题并发 | `JUDGE_CONCURRENCY`，默认 2（prefetch 与槽位相同） | `cmd/judge-worker` |
| 沙箱并行度 | `-parallelism=2` | `docker-compose.yml` |
| Outbox 发布 | 每个 `core` 实例同时最多 2 条在等 Confirm，单次尝试超时 2s | `internal/submission/queue/dispatcher.go` |
| SSE | 实例级单订阅共享频道（`leetgo:submission:terminal`）+ 内存扇出；最长等待约 20s 后结束，前端再重连 | `internal/submission/events/redis.go`、`internal/submission/gateway/events.go` |
| 用例缓存 | 每个 worker 64MB LRU | `internal/judgeworker/cache.go` |

### 预期瓶颈（先写假设，再用数据证实或推翻）

1. **H1 Outbox 发布池饱和**：两个发布会话都在等待 Confirm 时，后续提交开始排队。对比原单连接版本与当前双连接版本的受理 P99、发布吞吐和 PG 连接占用。
2. **H2 沙箱 CPU**：worker 扩到总并行度超过沙箱核数后，吞吐不再增长，单次执行耗时反而变长。
3. **H3 SSE 订阅**：并发 SSE 数上来后，Redis 连接数线性增长；排队较长时，前端每约 20s 重连一次，放大请求量。
4. **H4 试跑与判题互相干扰**：本地共用一个 `go-judge`，判题打满时试跑 P95 明显劣化。

---

## 2. 场景与指标

统一报告 P50 / P95 / P99、错误率与吞吐，按 Go / Python 分开统计。

### S1 正式提交链路（核心）

| 指标 | 采集方式 |
|---|---|
| 受理延迟：`POST /v1/submissions` | 压测客户端 |
| 端到端延迟：发出提交 → 收到 SSE `terminal` | 压测客户端 |
| 分段延迟（见第 3 节） | 数据库时间戳 + 结构化日志 |
| 判题吞吐（次/秒）与扩展曲线 | worker 数 × `JUDGE_CONCURRENCY` 取 1×2、2×2、4×2……，直到吞吐曲线变平，并说明原因 |
| 洪峰排空 | 瞬间注入 N 个提交（模拟比赛开场），记录队列深度随时间的曲线和排空耗时 |
| 资源 | 各进程 CPU / 内存、PG 活跃连接、RabbitMQ 队列深度 |

**负载形态**：

* 稳态：恒定到达率阶梯加压（例如 1 → 2 → 5 → 10 次/秒，每档 3 分钟），找出 P99 拐点。
* 洪峰：一次性注入 200 / 500 / 1000 个提交。
* **裁决配比要写明**，建议 AC 60% / WA 25% / TLE 10% / CE 5%，另跑一组纯 AC 作对照。

### S2 同步试跑

* 样例试跑与自由试跑分开测，编译耗时和执行耗时分开报（体现 Go 预热 `GOCACHE` 的收益）。
* 槽位饱和时的 429 比例与排队情况。
* **干扰测试（H4）**：S1 稳态运行时并发跑 S2，对比试跑 P95 的劣化幅度。

### S3 读路径

* 题库列表、题目详情、提交历史分页的 P99 与 PG 连接池使用率。
* 只需证明这条路径不是瓶颈，不作为重点。

### S4 SSE

* 单个 `api` 实例的并发连接数、每连接内存、Redis 连接数、推送延迟（`judged_at` → 客户端收到）。
* **重连风暴**：持有 N 条连接时重启 `api`，观察重连是否按退避分散，以及恢复耗时。

### S5 故障注入

| 编号 | 注入方式 | 期望结果 | 记录 |
|---|---|---|---|
| F1 | 判题中途 `kill -9` 一个 worker | 消息重投，最终只有一个终态 | 丢失数、重复终态数、恢复耗时 |
| F2 | 停掉 `go-judge` 后持续提交 | 退避重试，超过投递上限进入死信，收口为 `failed / SE`；恢复后新提交正常 | 收口耗时、恢复后的积压排空耗时 |
| F3 | `core` 在提交事务提交后、发布前崩溃（可在测试构建中注入） | 重启后启动扫描补投 | 补投耗时（应 ≤ 扫描周期） |
| F4 | 稳态压测中重启 RabbitMQ | Outbox 追平，worker 重连继续消费 | 追平耗时、期间受理延迟 |
| F5 | 断开 Redis | 提交与试跑因限流 fail-closed 返回 503，登录与刷新依赖 Redis 会话同样失败；已入队的判题与落库不受影响；SSE 立即结束，前端降级为查详情 | 错误码分布、恢复耗时 |

**验收结论用一句话概括**：提交零丢失、终态零重复、无永久 `queued`。核对 SQL：

```sql
-- 压测窗口内仍未终态的提交（排空后应为 0）
SELECT count(*) FROM submission WHERE state = 'queued' AND created_at >= :start;
-- 压测窗口内仍未发布的任务（排空后应为 0）
SELECT count(*) FROM judge_job WHERE published_at IS NULL AND created_at >= :start;
```

---

## 3. 打点字段

端到端分段由「数据库已有时间戳 + `judge-worker` 结构化日志」拼出，不依赖 OTel。日志统一带 `job_id` / `submission_id`。

| 时间点 | 来源 | 状态 |
|---|---|---|
| `t_post`：客户端发出提交 | 压测客户端 | — |
| `created_at`：提交落库 | `submission.created_at` | 已有 |
| `published_at`：Broker 确认 | `judge_job.published_at` | 已有 |
| `received_at`：worker 收到消息 | `judge-worker` 日志 | 已有 |
| `compile_ms` / `exec_ms` / `cache_hit` | `judge-worker` 日志 | 已有 |
| `judged_at`：终态落库 | `submission.judged_at` | 已有 |
| `reported_at` / `report_ms` / `total_ms`：worker 收到回写确认与耗时 | `judge-worker` 日志 | 已有 |
| `t_terminal`：客户端收到 SSE `terminal` | 压测客户端 | — |

| 分段 | 计算 |
|---|---|
| 受理 | `created_at - t_post`（客户端看到的是整个 POST 往返） |
| Outbox 滞后 | `published_at - created_at` |
| 排队 | `received_at - published_at` |
| 判题 | `compile_ms + exec_ms` |
| 回写 | `judged_at` 与 worker 判题结束之差（或参考 `report_ms`） |
| 推送 | `t_terminal - judged_at` |

> 单机压测时各进程共用时钟；跨机部署需先确认 NTP 同步，否则分段只看同一进程内的差值。另因 `published_at` 在 RabbitMQ Confirm 返回后才写入 PG 事务，低负载下 `received_at` 可能早于 `published_at` 几毫秒导致「排队」差值略微为负，统计时对负值按 0 截断或改用发布前时间戳。

---

## 4. 实施注意

* **绕开自己的限流**：预先在测试库批量创建压测用户（直接写库，跳过邮件验证码），每个虚拟用户的提交频率低于 10 次/分钟；需要单用户高频时，在报告中写明临时调高了哪个阈值。
* **工具**：默认 k6 负责 HTTP 场景；SSE 与端到端计时用一个 Go 小客户端（可读性好，也便于统计分段）。工具引入前按 roadmap 待确认项走。
* **环境必须写明**：CPU 型号与核数、内存、内核版本、各组件是否同机、压测客户端是否同机（同机会抢 CPU）、各旋钮取值、Git commit。
* **预热**：正式计时前先跑 1 分钟，让 `GOCACHE` 副本、用例 LRU 和连接池进入稳态。
* **每轮只改一个变量**。

---

## 5. 报告模板

`docs/benchmark/<日期>-<场景>.md`：

1. **目标与假设**：本轮要验证 H1～H4 中的哪一条。
2. **环境**：硬件、版本、拓扑、旋钮取值、commit。
3. **负载模型**：到达率或并发、持续时间、语言与裁决配比、题目。
4. **结果**：表格（P50 / P95 / P99、吞吐、错误率）+ 曲线截图（延迟随负载、队列深度随时间）。
5. **瓶颈分析**：证据链（哪个指标先饱和、日志或火焰图）。
6. **优化与对比**：改了什么（链接 commit），优化前后同条件数据。
7. **结论与下一步**。

### 简历可用的表述形态

* 「单机 X 核下正式判题吞吐 Y 次/秒，达到理论上限的 Z%；worker 水平扩展至沙箱 CPU 饱和前近线性。」
* 「1000 个提交瞬时洪峰在 N 秒内排空，P99 端到端延迟 M 秒。」
* 「将 Outbox 单连接串行发布改为双连接并行后提交受理 P99 从 A ms 降至 B ms。」（以实测为准）
* 「故障注入（kill worker / 停沙箱 / 重启 MQ / core 崩溃）下提交零丢失、终态零重复。」
