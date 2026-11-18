# 数据模型

> 摘自 [`architecture.md`](../architecture.md) 的 §8，章节号沿用原编号。§8.4（迁移工具选型）与 §8.6（sqlc vs ent）是选型对比，移入 [`notes/rationale.md`](../notes/rationale.md)。

## 8. 数据模型

### 8.1 表

以下 PostgreSQL DDL 展示核心表的**语义**。**权威定义是 `db/migrations/` 下的版本化迁移**（§8.4），本文不参与生成，改动以迁移文件为准。

状态列用 `text` + `CHECK`，载荷用 `jsonb`，时间点用 `timestamptz`。

```sql
CREATE TABLE problem (
  id char(26) PRIMARY KEY,
  slug varchar(64) UNIQUE,
  title varchar(128),
  difficulty smallint,
  tags jsonb,
  current_version_id char(26),
  status text NOT NULL CHECK (status IN ('draft', 'staging', 'published')),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE problem_version (
  id char(26) PRIMARY KEY,
  problem_id char(26) NOT NULL,
  ver integer NOT NULL,
  statement_md text,
  contract_json jsonb,
  time_limit_ms integer,
  memory_limit_kb integer,
  language_limits jsonb,
  generator_json jsonb,
  verifier_json jsonb,
  quality_score numeric(4,3),
  prompt_version varchar(32),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (problem_id, ver)
);

CREATE TABLE test_case (
  id char(26) PRIMARY KEY,
  problem_version_id char(26) NOT NULL,
  kind text NOT NULL CHECK (kind IN ('sample', 'hidden', 'edge')),
  ordinal integer NOT NULL,
  input_ref varchar(256),
  expected_ref varchar(256),
  weight integer,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX test_case_version_kind_ordinal_idx
  ON test_case (problem_version_id, kind, ordinal);

CREATE TABLE reference_solution (
  id char(26) PRIMARY KEY,
  problem_version_id char(26) NOT NULL,
  kind text NOT NULL CHECK (kind IN ('brute_a', 'brute_b', 'optimal')),
  lang varchar(16),
  code text,
  complexity_json jsonb,
  p95_ms integer
);

CREATE TABLE hint (
  id char(26) PRIMARY KEY,
  problem_version_id char(26) NOT NULL,
  approach_bucket varchar(32) NOT NULL,
  level smallint NOT NULL,
  content_json jsonb,
  preconditions_json jsonb,
  UNIQUE (problem_version_id, approach_bucket, level)
);

CREATE TABLE submission (
  id char(26) PRIMARY KEY,
  user_id char(26) NOT NULL,
  problem_id char(26) NOT NULL,
  problem_version_id char(26) NOT NULL,
  lang varchar(16) NOT NULL,
  code text NOT NULL,
  code_hash char(64) NOT NULL,
  state text NOT NULL CHECK (state IN ('queued', 'compiling', 'running', 'judged', 'failed')),
  verdict text CHECK (verdict IN ('AC', 'WA', 'TLE', 'MLE', 'RE', 'CE', 'SE')),
  time_ms integer,
  memory_kb integer,
  compile_ms integer,
  failed_case_id char(26),
  hint_assisted boolean NOT NULL DEFAULT false,  -- 仅学习分析使用（I15）
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX submission_user_created_idx ON submission (user_id, created_at DESC, id DESC);
CREATE INDEX submission_problem_created_idx ON submission (problem_id, created_at DESC, id DESC);
CREATE INDEX submission_code_hash_idx ON submission (code_hash);

CREATE TABLE judge_event (
  submission_id char(26),
  seq bigint,
  kind varchar(24) NOT NULL,
  payload jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (submission_id, seq)
);

CREATE INDEX judge_event_created_idx ON judge_event (created_at);

CREATE TABLE judge_job (
  id char(26) PRIMARY KEY,
  submission_id char(26) NOT NULL UNIQUE,
  state text NOT NULL CHECK (state IN ('pending', 'leased', 'done', 'dead')),
  attempts smallint NOT NULL DEFAULT 0,  -- 实际领取次数
  worker_id varchar(64),
  published_at timestamptz,
  leased_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX judge_job_unpublished_idx ON judge_job (created_at)
  WHERE state = 'pending' AND published_at IS NULL;

CREATE TABLE agent_session (
  id char(26) PRIMARY KEY,
  user_id char(26) NOT NULL,
  problem_id char(26) NOT NULL,
  problem_version_id char(26) NOT NULL,
  fsm_state varchar(16),
  approach_bucket varchar(32),
  turns_json jsonb,
  l3_count smallint,
  budget_used integer,
  prompt_version varchar(32),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX agent_session_user_problem_idx ON agent_session (user_id, problem_id);

CREATE TABLE llm_call (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  session_id char(26),
  submission_id char(26),
  purpose varchar(32),
  model varchar(64),
  prompt_hash char(64),
  in_tokens integer,
  out_tokens integer,
  cost_micros integer,
  latency_ms integer,
  prompt_version varchar(32),
  ok boolean NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX llm_call_created_idx ON llm_call (created_at);
CREATE INDEX llm_call_submission_idx ON llm_call (submission_id);

CREATE TABLE deepcheck (
  submission_id char(26) PRIMARY KEY,
  status text NOT NULL CHECK (status IN ('pending', 'running', 'done', 'failed')),
  adversarial_json jsonb,
  profile_json jsonb,
  finished_at timestamptz
);
```

### 8.2 存储选型

| 数据 | 介质 | 理由 |
|---|---|---|
| 元数据 / 提交 / 事件 | PostgreSQL | 事务、分页、审计 |
| 用例 blob（可能 10⁵ 规模） | S3 或兼容 S3 的对象存储 | 避免行膨胀；`ref` 存 key |
| 会话 / 限流 / 事件扇出 | Redis | I5；pub/sub 只做推送，不做任务 |
| 工作队列 | RabbitMQ（quorum queue） | 需要 ack / 重投上限 / DLX / prefetch 限流 |

### 8.3 数据访问（sqlc + pgx）

**`sqlc` 生成类型安全的查询，`pgx/v5` 直接访问 PostgreSQL，不引入 ORM。**
schema 的真源是 `db/migrations/`；sqlc 在同一份 DDL 上做编译期校验，查询写在 `db/queries/`，生成物落在 `internal/data/sqlc`。

| 场景 | 约定 |
|---|---|
| 固定查询 | 写进 `db/queries/*.sql`，`make generate` 产出代码；生成物不手改 |
| 动态筛选 / 排序 | sqlc 表达不了可选谓词，列表语句在 `internal/data/filter.go` 里拼装：**列名走白名单、值全部参数化** |
| 分页 | `ORDER BY <请求字段>, id` + `LIMIT/OFFSET`；id 兜底保证 offset 分页不漏不重 |
| 写后返回 | `INSERT ... RETURNING` / `UPDATE ... RETURNING`，一次往返完成 |
| 并发状态更新 | `UPDATE ... WHERE status = ?` 后检查影响行数；终态、事件、作业状态在同一事务写入 |
| 连接 | `pgxpool`；`database.debug` 打开时挂 `QueryTracer` 打印语句 |

事务形态：

```go
tx, _ := pool.Begin(ctx)
q := sqlc.New(tx)
// ... 写入
tx.Commit(ctx)   // 只有这里成功之后才 ack MQ（I12）
```

**AIP 过滤器的代价**：`aip-go` 只提供 `ents` 适配器，没有 SQL 版本，所以 `filtering.Filter`（CEL AST）到 SQL 的翻译要自己写。当前实现支持 `= != < <= > >=`、`AND`、`OR`、`NOT`、`has`（`field:"pattern"` → `ILIKE`），其余语法返回 `InvalidArgument` 而不是静默忽略。

**必须守住的风险**：动态 SQL 只能用白名单列名拼装，否则就是注入面；新增可过滤字段时，`service` 的 `DeclareIdent` 与 `data` 的字段白名单两处都要加，漏一处会表现为"解析通过但拒绝执行"。

### 8.5 PostgreSQL 迁移纪律

- PostgreSQL 的常规 DDL 支持事务。需原子执行的一组 DDL 显式放入事务。大表在线建索引用 `CREATE INDEX CONCURRENTLY`，单独放进一个无显式事务的迁移文件，并检查失败后是否留下无效索引。 [PostgreSQL CREATE INDEX](https://www.postgresql.org/docs/18/sql-createindex.html#SQL-CREATEINDEX-CONCURRENTLY)
- 设置合适的 `lock_timeout`，生产变更按添加、分批回填、切换读写、清理旧字段的顺序发布。删除数据前另做备份，`down.sql` 只能撤销它显式处理的变更。
- 迁移报错进入 `dirty` 状态后，先核对实际 schema 再修复并调整迁移版本。CI 在一次性 PostgreSQL 实例执行 `up → down → up`，并验证 sqlc 生成与关键查询。
- 已合入的迁移文件保持不可变，新增迁移另起文件。CI 比较 PR 与主分支的共同基线，拒绝修改、删除或重命名历史迁移。

```text
db/
├── migrations/
│   ├── 000001_init.up.sql
│   ├── 000001_init.down.sql
│   ├── 000002_attempt_signal.up.sql
│   └── 000002_attempt_signal.down.sql
└── queries/
```

迁移命令通过 `embed.FS` 与 `iofs` 加载 SQL，注册 `github.com/golang-migrate/migrate/v4/database/pgx/v5`，用 `pgx5://` DSN 执行。业务连接池使用 `postgres://` DSN。应用与迁移 Job 分别使用业务账号和迁移账号。 [golang-migrate pgx v5 驱动](https://github.com/golang-migrate/migrate/tree/master/database/pgx/v5)
