# 判题链路与执行器

> 摘自 [`architecture.md`](../architecture.md) 的 §3、§4，章节号沿用原编号。§3.8 与 §4.0 / §4.10 是论证与备查内容，移入 [`notes/rationale.md`](../notes/rationale.md)。

## 3. 判题主链路

### 3.1 时序

```
client            api           core        RabbitMQ      judge       worker
  │ Submit ───────▶│             │             │            │           │
  │                │ 幂等查 ─────▶│             │            │           │
  │                │ 写 queued ──▶│             │            │           │
  │                │ publish judge.submit ────▶│            │           │
  │◀─ 202 {id} ────│             │             │            │           │
  │ SSE 订阅 ──────▶│             │             │            │           │
  │                │ 订阅 redis 频道 ──────────┼───────────▶│           │
  │                │             │             │ consume ──▶│（直接消费）│
  │                │             │             │            │           │ compile
  │                │             │             │            │           │ run cases
  │                │             │             │◀─ judge.result ────────│
  │                │             │◀─ 落库+事件 ─│            │           │
  │◀─ VERDICT ─────│◀─ redis pubsub ───────────│            │           │
  │                │             │             │            │           │
  │                │  若非 AC → publish agent.deepcheck ───▶ agent        │
  │◀─ DEEPCHECK ───│◀──────────────────────── agent 流式回调 ────────────│
```

> **写入权归属（S4 已决）**：`judge-worker` **不直接写 `submission` / `judge_event`**。它汇总 verdict 后发布 `judge.result`，由 `core` 消费并落库，再发 Redis 扇出。理由：终态唯一性（I12）、`problem_version` 冻结（I4）这些不变量属于 `core` 的 biz 层，落库点必须和不变量的所有者是同一个进程。worker 只负责执行与上报，不持有业务写权。唯一例外是 `judge_job` 的租约与 `attempts` 计数——它是**调度簿记表**，不是业务表，因此 `judge-worker` 仍然需要 PostgreSQL 连接。

> **两条通道分工，不要混用**：
> RabbitMQ = **工作队列**（有 ack / 重投 / DLX / 限流），承载"必须被执行一次"的任务。
> Redis pub/sub = **事件扇出**（fire-and-forget），承载"多个 api 副本都要收到"的实时推送。
> 用 Redis 做工作队列会丢任务；用 RabbitMQ 做浏览器扇出会产生大量短命临时队列。

### 3.2 阶段与状态

`submission.state`：`queued → compiling → running → judged`（终态）｜ `failed`（系统错误）

每个阶段写 `judge_event`（append-only），SSE 从事件表回放 + Redis pub/sub 增量，天然支持断线重连（`seq` 去重）。

### 3.3 判题执行顺序

1. **编译**（Go: `go build`；Python: `py_compile`），超时 15s，失败即 `CE`。
2. **样例用例**：必过，失败立即返回 `WA`（快反馈，省算力）。
3. **隐藏用例**：按权重顺序跑，失败即停。
4. **边界用例**：空/单元素/全相同/极值。
5. **裁决**：全部通过 → `AC`；否则按失败类型出 `WA / TLE / MLE / RE`。
6. **异步深度检查**（仅非 AC 或用户主动触发）：对抗用例 + 复杂度剖面，独立事件推送。

> `Run` 只走第 1~2 步（编译 + 样例/自定义输入），不进第 3~6 步。

### 3.4 消息拓扑（RabbitMQ quorum queue）

```
exchange  leetgo.judge  (direct, durable)
  ├─ rk judge.submit.high    → q judge.submit.high     (quorum)
  ├─ rk judge.submit.normal  → q judge.submit.normal   (quorum)
  └─ rk judge.run            → q judge.run             (quorum, max-length=5000)

exchange  leetgo.agent  (direct, durable)
  ├─ rk agent.deepcheck      → q agent.deepcheck       (quorum)
  └─ rk agent.profile        → q agent.profile         (quorum)

exchange  leetgo.result (direct, durable)
  └─ rk judge.result         → q judge.result          (quorum)

exchange  leetgo.dlx    (direct, durable)
  ├─ rk dead.judge           → q judge.dead           (quorum)
  └─ rk dead.agent           → q agent.dead           (quorum)
```

队列消费者归属：`q judge.submit.*` / `q judge.run` 只由 `judge-worker` 消费（`judge.run` 独立 worker 池）；`q judge.result` **只由 `core` 消费**，是 `submission` / `judge_event` 的唯一写入点，也是 `judge_job.state` 状态迁移的唯一写入者（`judge_job` 的租约与 `attempts` 计入由 worker 写，见表下说明）；`q judge.dead` 由运维消费者处理。

**`judge.result` 只做信封，不装大载荷**（与 A6 同一条原则）：消息体带 `submission_id` / `judge_job_id` / verdict / 计时 / 用例序号，**≤ 2KB**。失败用例的 `input` / `actual` / `stderr` 可能上百 KB（§B3），由 worker 先写入对象存储，消息里只回传 `failed_case_ref`；`core` 把该 ref 落进 `judge_event.payload`。这样移动写入权不会把消息体撞成 PostgreSQL 的替代品。

Submit 与 Agent 源队列用 policy 设置 `delayed-retry-type=failed`、`delayed-retry-min=5000`、`delayed-retry-max=30000`（毫秒）、`delivery-limit=3`。按来源设置 `dead-letter-exchange=leetgo.dlx` 和 `dead-letter-routing-key=dead.judge` 或 `dead.agent`，并设置 `dead-letter-strategy=at-least-once`、`overflow=reject-publish`。Run 队列也配置 `overflow=reject-publish`。消息 TTL 取请求的剩余预算，客户端按自身截止时间结束等待。

| 项 | 约定 | 原因 |
|---|---|---|
| ack 时机（worker） | 汇总完 verdict 后**必须等 `judge.result` 的 publisher confirm 返回再 ack `judge.submit`**；confirm 失败或超时则 `basic.reject(requeue=true)`，靠 `judge_job.state='done'` 短路重跑 | worker 不写库，所以不能靠 DB 事务保证「只提交一次」；确认点前移到发布 |
| ack 时机（core） | 消费 `judge.result` 后**先提交 PostgreSQL 事务（终态 + `judge_event` + `judge_job.state='done'`），再 ack**；已完成的 `judge_job` 直接 ack 短路 | I12 的落点在这里，不在 worker |
| prefetch | `basic_qos(prefetch = go-judge -parallelism)`；每个 `judge-worker` 起 **N 个消费 channel（N = 该 pod 的 `-parallelism`）**，`judge.run` 队列的 prefetch 独立配置 | 消费并发必须与执行池槽位数匹配。prefetch=1 时编译期（200ms~3s，§3.7 的最大变量）其余执行槽全空转，吞吐被钉死在 1 |
| 优先级 | quorum queue 支持消息优先级；high/normal 仍分队列，high 由独立 deployment 消费 | 给交互提交预留执行容量 |
| 暂时失败 | `basic.reject(requeue=true)`，由 quorum queue 计入失败并延迟重投；`basic.nack` 的显式归还不计入失败投递次数 | 使用 broker 的原生退避 |
| 永久失败与毒消息 | `basic.reject(requeue=false)` 或达到投递上限后进 DLQ；DLQ 消费者在事务内将尚未完成的作业写入失败终态，再 ack | 避免提交一直停在处理中 |
| 发布可靠性 | 持久消息 + `mandatory` + publisher confirm；处理 `basic.return`、nack 和超时 | 确认消息实际路由到队列 |
| 发布补偿 | 提交与 `judge_job` 同事务写入；扫描 `state='pending' AND published_at IS NULL` 的超时作业，路由确认后回填 `published_at` | 覆盖 DB 提交后发布中断 |
| 连接 | 每进程 1 个 conn；发布和消费使用独立 channel | 避免确认与消费状态互相干扰 |
| 优雅停机 | SIGTERM → `consumer.cancel` → 等在飞任务结束 → 关 channel/conn | 避免硬中断 |
| 拓扑变更 | 支持 policy 的参数通过 policy 调整；不可变队列属性用新队列名迁移 | 避免声明参数不一致 |

[RabbitMQ quorum queue 重投与死信](https://www.rabbitmq.com/docs/quorum-queues) · [Publisher Confirms](https://www.rabbitmq.com/docs/confirms)

### 3.5 幂等与重试

- 幂等键：`sha256(user_id | problem_id | lang | normalize(code))`，Redis TTL 30s；命中直接返回原 `submission_id`。
- 重投由 §3.4 的原生延迟与失败投递上限控制，DLQ 消费者负责落 `failed` 终态，用户看到 `SANDBOX_UNAVAILABLE`。
- worker 被终止后，broker 在连接断开或投递超时后重投未 ack 消息。数据库的 `judge_job.attempts` 记录实际领取次数，broker 独立维护失败投递计数。

### 3.6 Run 与 Submit：两个动作，两条链路

由平台目的（§0.1 D1）派生。**"让用户学会"要求高频、廉价、即时的反馈；"判定是否掌握"要求低频、完整、权威的结论。** 二者混在一个接口里，必然为了速度牺牲完整性、或为了完整性牺牲体验。

| | **Run** | **Submit** |
|---|---|---|
| 触发 | 用户按「运行」/ 改代码后自动 | 用户按「提交」 |
| 用例 | 题面样例 + 用户自定义输入 | 全量（sample + hidden + edge） |
| 延迟 | 目标 P95 < 2s | 异步，秒级到十几秒 |
| 频次 | 高（可每 30s 一次） | 低（10 次/分钟/用户） |
| 裁决 | **不产生提交记录，不影响战绩** | 产生正式 `submission` |
| 失败展示 | 逐用例完整 I/O + 耗时 | 首个失败用例完整内容（I14） |
| 存储 | Redis 临时结果（1h） | PostgreSQL 提交与终态 |
| 走队列 | 走**独立 lightweight 队列**，独立 worker 池 | 主队列 |

**关键设计**

- Run **不写 `submission` 表**，只在 Redis 留 1 小时的临时结果。否则用户按 100 次运行就把提交历史撑爆了。
- Run 与 Submit 共用 `judge-worker` 镜像但**不同队列与资源池**，避免高频 Run 把正式判题挤掉。
- 自定义输入让用户能主动验证假设（"我想试试 n=0"），这是教学平台的核心交互之一，也是 Agent 建议的验证手段（§7.2：LLM 说"这里会崩"→ 用户自己 Run 一次就看到）。
- **Run 永不接触 hidden / edge 用例**。否则用户反复 Run 就能试出答案，判题失去意义。Run 只跑 `kind='sample'` 与用户自定义输入。
- **样例用例可以比题面多**：题面展示 2~3 个，Run 可以跑 5~8 个覆盖不同形态的样例，让用户更早发现理解偏差。

### 3.7 一次提交的完整时序与耗时预算

```
 t(ms)  客户端        api        core       RabbitMQ   worker     go-judge
   0    提交 ────────▶│                                   │
   5                  │ 鉴权/限流/校验                    │
  10                  │──────────▶│                       │
  25                  │           │ 幂等查(Redis)          │
  40                  │           │ 事务写 submission      │
  45                  │           │ +judge_job+attempt     │
  55                  │           │ publish {job_id} ─────▶│
  60    ◀── 202 {id} ─│           │                       │
  62    SSE 订阅 ─────▶│ 先订阅 redis，再回放 event 表      │
  70                  │           │        consume ───────▶│
  75                                                         │ 幂等短路
  78                                                         │ 租约
  80                                                         │── gRPC ──▶│ 取池内环境
  85                                                         │           │ copyIn 源码
  90                                                         │           │ 编译(见下)
 300                                                         │           │ 按顺序运行用例
 320                                                         │◀── result ─│
 325                                                         │ 比对/下一个 │
 ...
 900                                                         │ 汇总 verdict
 905                                                         │── judge.result ─▶ MQ
 910                  │◀──── 消费 + 写库 + judge_event ───────│ ack judge.submit
 915    ◀── VERDICT ──│◀──── redis publish ──────────────────│
 920    ◀── DEEPCHECK ─│ (异步，1~5s 后)
```

> 910 这一跳是每次判题固定多出的一次队列往返（~5~20ms，见表）。这是为了把 `submission` 的写权留在 `core`（§3.1）——用 10ms 换「终态唯一性的执行点和不变量的所有者是同一个进程」。

**典型耗时量级**（Go，20 个用例，不含被测算法本身耗时）

| 阶段 | 量级 | 说明 |
|---|---|---|
| api 鉴权 + 校验 | 5~10ms | 无 DB 往返 |
| core 事务 + 发布 | 20~40ms | 3 次 INSERT + 1 次 publish |
| 队列到消费 | 5~20ms | 单机空闲时几乎瞬时 |
| **编译** | **200~3000ms** | **最大变量，见下** |
| 运行 N 个用例 | N × (5~30ms 进程启动 + 算法耗时) | 见 §3.8 |
| 比对 + 落库 + 推送 | 10~20ms | |

### 3.9 用例执行与并发

go-judge 的 `Request.cmd` 包含多条命令时，各命令分配独立执行环境并行运行。编译和依赖编译产物的命令必须拆成前后两个阶段。

P0 每个用例单独执行，由 worker 按题目用例顺序比对并在首错停止。后续可用同一 `fileId` 并行执行小批独立用例，按用例顺序选首个失败，批间提前停止。并发限额按实际执行命令数计算。

[go-judge 并行执行源码](https://github.com/criyle/go-judge/blob/master/envexec/group.go)

### 3.10 编译与运行的边界

**没有任何一个执行器"自带编译"。** nsjail 和 go-judge 都只执行你给的命令——`go build` 也是一条命令，编译器得在 rootfs 里（go-judge 默认 bind mount 宿主的 `/usr`、`/lib`、`/bin`，所以宿主要装 Go，或用 `mount.yaml` 自定义）。

真正的设计问题是：**编译和运行要不要在同一个沙箱里？**

答案是**不必，而且分开往往更好**：

| | 编译环境 | 运行环境 |
|---|---|---|
| 需要 | 编译器、GOCACHE（可写）、较大内存 | 最小 rootfs、无编译器 |
| 不需要 | 用户输入、比对 | GOCACHE、网络 |
| 限制 | 15s / 2GB | 2s / 256MB |
| 攻击面 | 编译器处理不可信输入 | **执行任意代码** |

分开的两个好处：运行镜像更小（没编译器 = 更少可利用的东西）；资源限制各自调优。

**三种执行器分别怎么编排**

| 执行器 | 编排方式 | 代价 |
|---|---|---|
| **go-judge** | 编译请求用 `copyOutCached` 获取 `fileId`，后续运行请求发往同一实例，通过 `copyIn` 引用产物 | 各阶段独立限时，产物留在执行器端 |
| **nsjail** | 两次调用：编译容器 → 运行容器，产物走宿主 bind mount | 多一次 10~30ms fork；但**产物传递反而更简单**（直接落在宿主目录，不需要 copyOut/copyIn 协议） |
| **Docker** | 两次 `docker run` | 600~1600ms，**不可接受** |
| **gVisor** | 编译走普通容器、运行走 gVisor | 分级沙箱（§4.10） |

> worker 负责串起编译、运行与清理。两阶段沿用各自的资源上限。执行器重启导致产物丢失时，下一次执行重新编译。

**一个必须避开的错误做法**：`nsjail -- sh -c "go build && ./a"`。它把编译时间算进了运行时限，还多一个 shell 进程和转义风险。要么两次调用，要么写一个专门的 runner 二进制。

---

## 4. 执行器：go-judge

**决定：使用 [`criyle/go-judge`](https://github.com/criyle/go-judge) 作为执行器，不自研沙箱。**
它把 namespace / cgroup v2 / seccomp / 计时计量这几件最容易写错的事，做成了一个**可部署的 gRPC 服务**。

> 上层只依赖 `Runner` 接口，换实现不动调度与判题逻辑：
>
> ```go
> type Runner interface {
>     Run(ctx context.Context, spec ExecSpec) (ExecResult, error)
> }
> // v1: goJudgeRunner（gRPC，见 §4.1）
> // 备选: nsjailRunner / gvisorRunner —— 只在 go-judge 出问题时才需要
> ```

### 4.1 为什么是它

| 理由 | 说明 |
|---|---|
| **把最高风险的代码外包出去** | 沙箱是全项目唯一"写错就是安全事故"的模块。自研等于从零踩 namespace 逃逸、seccomp 漏 syscall、cgroup 记账偏差的所有坑 |
| **测量口径已经是生产级** | `Result.time` 是 cgroup 记录的**纯 CPU 时间**，`memory` 是 cgroup 峰值（kernel ≥5.19 用 `memory.peak`）；§4.3 的"只计子进程 CPU、不含编译与容器启动"它天然满足 |
| **独立命令并行执行** | `Request.cmd` 支持并行执行独立用例；前后依赖由 worker 编排，产物通过 `fileId` 传递 |
| **状态枚举与我们的 verdict 一一对应** | 见下表，映射代码不到 20 行 |
| **自带 Prometheus 指标** | worker 队列长度、容器数、CPU/内存用量，直接接 §9.3 |
| **经受过真实 OJ 检验** | HydroOJ 的生产执行器 |

**状态映射（`go-judge Status` → 我们的 verdict）**

| go-judge | LeetGo |
|---|---|
| `Accepted` | 继续比对输出 |
| `Time Limit Exceeded` | `TLE` |
| `Memory Limit Exceeded` | `MLE` |
| `Output Limit Exceeded` | `RE`（`output_limit`） |
| `Signalled`（SIGSEGV/SIGFPE/SIGABRT） | `RE` |
| `Nonzero Exit Status` | `RE` |
| `Dangerous Syscall`（seccomp 拦截） | `RE`（`seccomp`） |
| `Internal Error` | 系统错误，**不进 verdict**，按 §3.5 重试 |

### 4.2 部署形态与硬配置

```
judge-worker ──gRPC(:5051)──▶ go-judge（DaemonSet，专用节点池）
                                 └─ /dev/shm 文件缓存
```

| 项 | 值 | 原因 |
|---|---|---|
| 镜像 | go-judge 最新稳定版，**锁 digest**（§1.3） | 执行环境可复现 |
| 运行 | `--privileged --shm-size=256m` | 嵌套 namespace 必需 |
| **`-no-fallback`** | **必须开** | 否则 cgroup 初始化失败时会**静默降级**到 rlimit/rusage，内存限制直接失效 |
| `-auth-token` | 必开 | 端点暴露即等于交出宿主权限 |
| `-enable-grpc` | 开 | 走 gRPC，不用 REST |
| `-enable-metrics` | 开 | Prometheus |
| `-output-limit` | `65536` | 默认 256MiB，对判题过大 |
| `-tmp-fs-param` | `size=64m,nr_inodes=4k` | 默认 128m，单容器内存开销翻倍 |
| `-parallelism` | 节点核数 × 0.5 | 判题是 CPU 密集型，留出余量 |
| 网络 | 仅允许 judge-worker 访问 5051 | 它是信任边界 |

**它是信任边界，不是普通依赖。** 官方文档自己写明：`--privileged` 给的是"broad host-level privileges"，必须跑在**专用、可信的宿主**上。所以：

- 单独 node pool + taint，不和 api/agent 混部；
- 只允许 judge-worker 的出向流量到它；
- 它本身**禁止出公网**。

### 4.3 两个必须处理的坑

**① 缓存文件会泄漏到 `/dev/shm`**
`copyOutCached` / `FileAdd` 返回的 `fileId` 存在 go-judge 的内存与 swap 里，需要客户端主动删除。配置 `-file-timeout` 作为最大存活时间，取值覆盖一次判题作业的最大总预算。

我们的做法：每个判题任务一个 `arena`，任务结束（含失败、超时、panic）用 `defer` 和独立的短时清理上下文调用 gRPC `FileDelete`。worker 硬中断或响应丢失时，由 `-file-timeout` 清理孤儿文件。

**② cgroup 记账精度依赖内核版本**

| 内核 | 内存口径 | 影响 |
|---|---|---|
| < 5.19 | `wait4` 的 maxrss | 报得**偏高**，Go/Python 会被误判 MLE |
| ≥ 5.19 | `memory.peak` | 准确 |
| ≥ 6.1 | 额外有 `procPeak` | 可用 fork bomb 检测 |

节点镜像钉在 5.19+，并在部署文档里写死，否则"同一份代码在不同节点上 MLE 与否不同"。

### 4.4 一个它可能满足不了的需求：Go 的 trace 采集

§4.8 需要每轮循环的变量快照（给苏格拉底对话用）。go-judge 的容器在 seccomp 下，**`ptrace` 类调试器很可能起不来**，delve 大概率不可用。

- **Python 可用**：`sys.settrace` 是语言层，不需要 ptrace。
- **Go 待验证**：需要实测 `dlv` 在容器内能否 attach。若不行，退路是"编译期插桩"（生成带 trace 埋点的代码）或该功能只对 Python 开放。

这不是 go-judge 的缺陷，是所有强沙箱的共同约束——**沙箱的意义就是不让程序被调试**。真要做，得给 trace 单开一条弱隔离通道，并明确它与判题通道不同级。

### 4.5 资源限制

| 资源 | 限制 | go-judge 字段 | 注意 |
|---|---|---|---|
| CPU 时间 | 单用例 2s（× 语言系数） | `cpuLimit`（ns） | 只计 CPU，不含等待 |
| 墙钟 | 10s 硬杀 | `clockLimit`（ns） | 防 `sleep(1000)` 类挂死 |
| 内存 | 256MB | `memoryLimit`（byte） | 需 kernel ≥5.19 才准 |
| 进程数 | 64，防 fork bomb | `procLimit` | kernel ≥6.1 可读 `procPeak` |
| 输出 | 64KB | `Collector.max` | 不用 `-output-limit` 的全局值 |
| 磁盘写 | 64MB | `-tmp-fs-param`（全局） | 注意这是**服务级**参数，不能按任务调 |
| CPU 亲和 | 可选 | `cpuSetLimit` | 抑制多副本互相抢核导致的计时抖动 |

### 4.6 计时与标定

- 计时口径：**只计子进程 CPU 时间**，不含编译与 jail 启动。
- 机器校准：worker 启动时跑固定基准程序，得出 `machine_factor`；判题时限按 `TL × factor` 归一化，写入 `judge_event` 以便审计。
- 语言系数：`go 1.0 / python 3.0`（可配，落 DB）。

### 4.7 语言支持（v1 只做两门）

| 语言 | 编译 | 运行 | trace | 编译缓存 |
|---|---|---|---|---|
| Go（§1.3 工具链基线） | `go build -o /work/a` | `/work/a` | delve（待验证，§4.4） | **GOCACHE 挂载 + 镜像内预热 `go build std`** |
| CPython（§1.3 工具链基线） | 不编译（直接跑，捕获 `SyntaxError`） | `python3 -B /work/main.py` | `sys.settrace`（采样） | 无 |

新增语言 = 新增一个 profile 配置（`compile_cmd`/`run_cmd`/系数/AST 解析器），不改调度代码。

### 4.8 trace 采集（提示系统用）

- 仅在 `agent` 请求且提交可重放时触发。
- 上限：1000 步、单步变量快照 ≤ 12 个、总 trace ≤ 2MB、wall 5s。
- 环形缓冲，超限截断并标记 `trace_truncated`。
- **禁止**对 TLE 用例做全量 trace（死循环必爆）；先跑无 trace 版拿 TLE，再在步数上限内重跑。

### 4.9 判题器自测（CI 门禁）

固定用例集，覆盖 `AC / WA / TLE / MLE / RE / CE / 输出超限 / fork bomb / 无限睡眠`，每次改动 runner 必跑。**这是判题正确性的唯一保障。**
