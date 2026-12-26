# 数据设计原则与迁移纪律

> 对应 [`architecture.md`](../architecture.md) 中的数据层设计。
> **核心原则**：`db/migrations/` 下的版本化 SQL 是 Schema 唯一真源（I5），本文不重复维护全量 DDL，只记录存储分工、实体关系、关键表不变量与访问/迁移纪律；`core` 是唯一连接 PostgreSQL 的进程（I3）。

---

## 1. 存储介质分工

| 数据类别 | 存储介质 | 原因与边界 |
|---|---|---|
| 用户、题目与版本、测试用例、提交与裁决、Outbox 任务、后续 AI 标程/提示/调用记账 | **PostgreSQL 18** | 强事务、外键约束、JSONB、唯一持久化真源 |
| 鉴权会话与验证码、限流计数、判题终态事件 Pub/Sub 与后续 AI 会话状态 | **Redis 8** | 高频读写与原子 Lua；**不当持久化主库**，Pub/Sub 只做发后即忘推送（I8） |
| 邮件任务、判题任务、后续出题 / Hack 异步任务 | **RabbitMQ 4** | 持久化、Publisher Confirm、ACK、延迟重试与死信队列 |
| 超大测试用例与大输出（**远期演进**） | S3 兼容对象存储 | 前期全部存 PostgreSQL；当单题用例达几十 MB 或总规模达十万级导致行膨胀时，再外置对象存储并在表内保留 `ref` |

---

## 2. 核心实体关系与表不变量

### 2.1 当前核心实体关系（对应 `db/migrations/` 已落地的 7 张表）

```mermaid
erDiagram
    users ||--o{ submission : "creates"
    users ||--o{ user_problem_status : "tracks progress"
    problem ||--o{ problem_version : "has immutable versions"
    problem ||--o{ user_problem_status : "summarizes"
    problem_version ||--o{ test_case : "owns"
    problem_version ||--o{ submission : "pinned at submit time"
    submission ||--|| judge_job : "outbox 1:1"
```

### 2.2 已落地核心表的职责与不变量

| 表名 | 职责 | 必须守住的不变量 |
|---|---|---|
| `users` | 账户、bcrypt 密码哈希、`role`、`credential_version` | 改密与重置密码必须递增 `credential_version`，使旧刷新会话失效 |
| `problem` | 题号 `no`、`slug`、`tags`、`status`、`current_version_id` | 公开列表仅返回 `published`；管理列表覆盖 `published / archived`，支持下架期编辑与保留原题号重新上架；**禁止物理删除** |
| `problem_version` | 题面、模式列表（`contract_json->'modes'`，含 `stdin_stdout` 及可选 `function`）、时间/内存限制、模板（`templates`）、服务端驱动（`drivers`）等版本快照 | **严格不可变（I4）**；管理员编辑题目永远新增版本并切换 `current_version_id`；`drivers jsonb` 仅存服务端供试跑与判题使用，绝不随公开 `Problem` 响应返回给浏览器 |
| `test_case` | 挂在 `problem_version_id` 下，统一以 ACM 纯文本格式保存 `sample / hidden / edge`（JSON 对用户透明） | 列表接口绝不扫描用例大字段；Worker 按 `problem_version_id` 本地 LRU 缓存（版本不可变故无需失效）；写入版本时校验合并用例不超过 3 MiB（留足 gRPC 默认 4 MiB 余量） |
| `submission` | 提交记录、绑定 `(problem_id, problem_version_id)`、提交模式（`mode`: `'stdin_stdout' \| 'function'`）、状态与裁决 | 终态写入必须条件原子更新（`WHERE id = $1 AND state = 'queued'`）并通过可写 CTE 同步推进 `user_problem_status`；写入诊断文本前将 NUL 字节转义为 `\x00` 文本兼容 PostgreSQL `text/jsonb`；补齐耗时/内存与首个失败用例字段；建 `(user_id, problem_id, created_at DESC, id DESC)` 索引支撑按题分页 |
| `user_problem_status` | 用户做题状态稀疏派生表（主键 `(user_id, problem_id)`，仅存 `status` 与 `first_ac_at`） | 未尝试不存行；仅在 `submission` 写入 `state = 'judged'` 时于同条可写 CTE 内单调推进（`attempted → solved`），`SE` 不写入、已 `solved` 跳过更新且不覆写 `first_ac_at` |
| `judge_job` | Outbox 投递表（与 `submission` 1:1 同事务写入） | 通过部分索引 `WHERE published_at IS NULL` + `FOR UPDATE SKIP LOCKED` 支持多 `core` 实例无冲突补投 |

### 2.3 后续阶段按需增量（M3，具体字段在对应迁移中定义）

不在早期提前建空表，等进入 M3 时通过新迁移逐步引入：

* **`reference_solution`**：挂在 `problem_version_id` 下，保存参考标程。WA 诊断读取该版本已审核的标程；后续自动出题对拍与 Hack 复核也按版本取用暴力解或最优解。
* **`problem_hint`**：按 `(problem_version_id, level)` 保存预置/预生成的静态多级提示（L1/L2/L4/L5），降低单次请求 LLM 成本。
* **`authoring_job`**：记录管理员后台触发的自动化出题任务状态、阶段结果与多模型契约分歧项，供草稿审核使用。
* **`llm_call`**：记录每次 LLM 调用的模型、用途、token、耗时、成本与成败（I11）。

---

## 3. 数据访问约定（`sqlc + pgx/v5`）

采用 `sqlc` 生成类型安全查询 + `pgx/v5` 连接池，不引入 ORM：

* **固定查询**：写在 `db/queries/*.sql`，经 `make generate` 生成至 `internal/data/sqlc/`（禁止手改生成物）。
* **写后返回**：优先使用 `INSERT ... RETURNING` / `UPDATE ... RETURNING`，一次数据库往返完成写入与读取。
* **并发与幂等写入**：状态流转统一用条件更新（如 `UPDATE ... WHERE id = $1 AND state = 'queued'`）并检查影响行数；事务提交成功后再向上游返回落库确认或 ACK MQ（I9）。
* **分页与筛选**：题库列表使用 `after_no` 游标（每页固定 30 条）+ 单标签筛选；提交历史列表按 `(created_at DESC, id DESC)` 组合键游标分页（每页固定 20 条，游标以 Base64URL 编码 `<unixMicro>:<id>`）；后续若引入动态排序或筛选，**列名必须走白名单，值全部参数化**，严禁拼接用户输入。
* **驱动错误映射**：在 `internal/data/` 将 `pgx.ErrNoRows`、唯一键/外键冲突等错误映射为 `internal/biz/` 的类型化错误，不向业务层泄露驱动细节。

---

## 4. PostgreSQL 迁移纪律

* **唯一真源**：所有表结构变更只能通过 `db/migrations/<seq>_<name>.{up,down}.sql` 完成，由 `embed.FS` 随二进制打包，使用 `golang-migrate`（`pgx5://` 驱动）执行。
* **历史不可变**：已合入主分支的迁移文件禁止修改、删除或重命名；新变更一律追加新版本号文件。
* **事务与在线索引**：常规 DDL 显式放入事务保证原子性；大表在线建索引使用 `CREATE INDEX CONCURRENTLY`，单独放进无显式事务的迁移文件。
* **环境边界**：`CORE_AUTO_MIGRATE=true` 仅限本地开发方便启动，生产环境必须关闭，由独立部署步骤提前执行迁移并做好备份。
* **变更验证**：每次新增或修改迁移与查询后，运行 `make generate` 并用 `make test-pg` 对真实 PostgreSQL（独立临时 schema）跑完集成测试。
