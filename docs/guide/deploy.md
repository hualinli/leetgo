# 部署

> 摘自 [`architecture.md`](../architecture.md) 的 §9，章节号沿用原编号。

## 9. 部署

### 9.1 开发（docker compose）

```
postgres:18.6             :5432
redis:8.10.3              :6379
rabbitmq:4.4.0-management :5672 / :15672
S3 兼容开发端点           :9000（容器内端口）
core           :9001
judge          :9002
agent          :9003
api            :8000 (HTTP)  :9000 (gRPC)
go-judge       :5051 (gRPC)  :5052 (metrics)  ← privileged
judge-worker   ×2
```

示例版本对应 §1.3 的快照。落地 Compose 时解析上游稳定版并固定镜像 digest。PostgreSQL 18 官方容器的数据卷挂载在 `/var/lib/postgresql`。 [官方 PostgreSQL 镜像](https://hub.docker.com/_/postgres)

对象存储通过 S3 端点配置。开发环境使用仍有稳定版维护的兼容实现。 [MinIO 社区版归档](https://github.com/minio/minio)

### 9.2 生产（k8s）

| 工作负载 | 副本 | 资源 | 备注 |
|---|---|---|---|
| api | 3 | 0.5C / 512Mi | HPA by QPS |
| core | 2 | 0.5C / 512Mi | **`q judge.result` 的唯一消费者**；`submission`/`judge_event` 与 `judge_job.state` 的唯一业务写入点（§3.1） |
| judge | 2 | 0.5C / 256Mi | HPA 用 **KEDA** 读 `rabbitmq_queue_messages_ready` |
| judge-worker | 4+ | 2C / 2Gi | 独立 node pool；不含沙箱，只做 gRPC 客户端与比对 |
| go-judge | **DaemonSet，1/节点** | 与宿主机核数配比 | `privileged`；专用 node pool + taint；`-no-fallback` `-auth-token` `-enable-grpc` `-enable-metrics` |
| judge-worker-high | 1~2 | 2C / 2Gi | 只消费 `judge.submit.high`，保证交互提交不被 deepcheck 堵住 |
| agent | 3 | 1C / 1Gi | HPA by 并发会话 |

网络策略：`judge-worker` 仅允许访问 RabbitMQ + PostgreSQL + 对象存储 + go-judge，**禁止出公网**。PostgreSQL 权限**仅限 `judge_job` 表的租约/计数读写**（§3.1），不可写 `submission` / `judge_event` / `problem_version`——这三个由 `core` 独占写入。go-judge 只接受 judge-worker 的 5051，且自身无出网。`agent` 允许出公网（LLM API）。

> RabbitMQ 生产至少 3 节点组成集群，quorum queue 才能在节点故障时不丢消息。单节点 dev 可用，但无冗余。

### 9.3 可观测性

- OTel 全链路：`api → core/judge/agent → worker`，eino callback 接入同一 trace。
- 关键指标：判题 P50/P95 时长、队列积压、沙箱失败率、LLM 单位成本、提示采纳率、AC 率。
- 日志：结构化 JSON，prompt 落日志前脱敏。
