# 学习计划与复习调度

> 摘自 [`architecture.md`](../architecture.md) 的 §12，章节号沿用原编号。

## 12. 学习计划与复习调度

目的（§0.1）的必然延伸：**"教练"的下一句话是"你明天该练什么"。** 但这件事有一个陷阱——直接"按提交记录排题"会退化成刷题清单，因为**提交记录里没有知识**。

### 12.1 三个必须先想清楚的问题

| 问题 | 错误做法 | 正确做法 |
|---|---|---|
| 学的是什么？ | 以"题"为单位（做完 42 题 = 会双指针） | 以 **skill** 为单位（单调栈、二分边界、树形 DP…） |
| 学会了没有？ | `verdict = AC` 就算学会 | AC 只是信号之一，**用了 L5 的 AC 基本等于没学会** |
| 复习什么？ | 重做同一道题 | 重做同一道题会变成**记答案**，必须换同 skill 的**另一道题** |

第三条是这类系统最容易做错的地方：间隔重复在**可记忆的条目**上有效，在**可迁移的技能**上会失效——用户第二次做原题时 Recall 的是题解，不是方法。

### 12.2 知识单元：从 `approach_bucket` 升级

出题流水线已经产出了 `approach_bucket`（§6.3），把它正式化为 skill 图谱：

```
skill(id, name, parent_id, description)          -- 约 60~100 个，两级足够
problem_skill(problem_id, skill_id, weight)      -- 1~3 个 skill，权重 0.3~1.0
```

来源：出题时由 `reference_solution.optimal` + `approach_bucket` 反推，人工审核。**不单独调用 LLM 生成**——同一份信息不该算两遍。

### 12.3 掌握度信号（关键：AC 不是好信号）

| 信号 | 取值 | 说明 |
|---|---|---|
| 独立 AC（无提示） | 1.0 | 最强的学习证据 |
| L1/L2 后 AC | 0.8 | 方向对了，实现自己写 |
| L3 后 AC | 0.6 | 需要定位 bug 才过 |
| L4 后 AC | 0.35 | 骨架是别人给的 |
| L5 后 AC | 0.15 | 基本等于抄 |
| WA / TLE | 0.0 | 但**不惩罚尝试次数** |

**注意最后一条**：不要因为"提交了 8 次才 AC"就降低评价。挣扎后做对，往往比一次做对学得更多。把多次尝试当负面信号，是在惩罚真正在学习的用户——这是同类产品最常犯的错误。

**新用户没有提示数据怎么办**：回落到"提交次数 + 耗时"这两个弱信号，并标记 `low_confidence`，计划里少排强推。

### 12.4 调度算法（确定性，不用 LLM）

```
每次提交更新 user_skill：
  s = signal(verdict, hint_level)                     -- §12.3
  ability     ← ability + α·(s − ability)             -- 指数滑动平均，α = 0.3
  if 独立 AC:  stability ← max(stability, 1) × 2.0     -- 间隔翻倍
  elif hint≥L4: stability ← max(1, stability) × 0.5    -- 依赖提示则缩短
  due_at      ← today + stability 天

每日计划生成（同一天多次打开结果必须一致）：
  weak = user_skill ORDER BY ability ASC LIMIT 3
  due  = user_skill WHERE due_at <= today
  候选 = 该 skill 下（未 AC）或（AC 于 stability 天前）的题
         排除：近 7 天做过的题；排除：上次复习用的同一道题
  输出 2 道新题 + 2 道复习题，附理由
```

**为什么不用 LLM 排计划**：不可复现（今天和明天给不同计划）、无成本收益（规则本来就清楚）、且违反 I2 的精神——**裁决类逻辑不用模型，模型只负责表达**。

LLM 的位置只有一处：把 `weak/due` 这个结构化结果写成一句人话——"你上周的滑动窗口过了，但二分边界两次都是靠提示过去的，今天给你一道同类型的。"

### 12.5 冷启动

新用户没有任何数据，第一个计划必然是猜的。两条路：

1. **诊断小测**：10~15 道跨 skill 的题，按通过情况给 `ability` 初值（推荐，体验也好）；
2. **自评**：让用户选"我熟悉 / 听说过 / 没学过"，作为先验，`low_confidence` 标记。

不做第三条路（用 LLM 从零推测水平）——它给出的自信数字是假的。

### 12.6 数据模型增量

```sql
CREATE TABLE skill (
  id char(26) PRIMARY KEY,
  name varchar(64) NOT NULL,
  parent_id char(26),
  description text
);

CREATE TABLE problem_skill (
  problem_id char(26),
  skill_id char(26),
  weight numeric(3,2),
  PRIMARY KEY (problem_id, skill_id)
);

CREATE INDEX problem_skill_skill_idx ON problem_skill (skill_id);

CREATE TABLE user_skill (
  user_id char(26),
  skill_id char(26),
  ability numeric(4,3),
  stability_days numeric(6,2),
  due_at date,
  last_practiced_at timestamptz,
  confidence text CHECK (confidence IN ('low', 'normal')),
  PRIMARY KEY (user_id, skill_id)
);

CREATE INDEX user_skill_user_due_idx ON user_skill (user_id, due_at);

CREATE TABLE study_plan (
  id char(26) PRIMARY KEY,
  user_id char(26) NOT NULL,
  plan_date date NOT NULL,
  generated_at timestamptz NOT NULL DEFAULT now(),
  narrative text,
  UNIQUE (user_id, plan_date)
);

CREATE TABLE plan_item (
  plan_id char(26),
  ordinal integer,
  problem_id char(26) NOT NULL,
  kind text NOT NULL CHECK (kind IN ('new', 'review')),
  skill_id char(26),
  reason varchar(128),
  state text NOT NULL CHECK (state IN ('pending', 'done', 'skipped')),
  PRIMARY KEY (plan_id, ordinal)
);

-- P0 起记录学习信号。Run 与 Submit 必须分开存：Run 不产生 submission（§3.6），
-- 所以任何以 submission_id 为主键的表都装不下 Run 的行为。
CREATE TABLE run_event (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id char(26) NOT NULL,
  problem_id char(26) NOT NULL,
  problem_version_id char(26) NOT NULL,
  lang varchar(16) NOT NULL,
  case_count integer,        -- 本次 Run 跑了几个用例（样例 + 自定义输入）
  self_input_count integer,  -- 其中用户自定义输入的数量：主动验证假设的强信号
  all_passed boolean,
  compile_ms integer,
  elapsed_ms integer,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX run_event_user_problem_idx ON run_event (user_id, problem_id, created_at DESC);

-- 仅 Submit 级信号。主键 = submission_id 成立的前提是 Run 不写本表。
CREATE TABLE attempt_signal (
  submission_id char(26) PRIMARY KEY,
  user_id char(26) NOT NULL,
  problem_id char(26) NOT NULL,
  hint_level smallint NOT NULL DEFAULT 0,  -- 0 = 未用提示；1..5 = 到过的最高级别
  elapsed_sec integer,                     -- 首次 Run/Submit 到本次 Submit 的时长（按会话切分）
  attempt_no integer,                      -- 该用户在该题上的第几次 Submit
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX attempt_signal_user_problem_idx ON attempt_signal (user_id, problem_id, created_at DESC);
```

### 12.7 最重要的一条：现在建信号，不要现在建模型

**这个功能在你有几百个用户和上千条提交之前，任何「掌握度模型」都是噪声。** 但有一件事必须现在做——**把 `run_event` 与 `attempt_signal` 从第一天就开始写**。

具体到字段，紧迫性还不一样：

| 字段 | 何时开始有值 | 现在不写的后果 |
|---|---|---|
| `run_event`（Run 的独立事件表） | **第一天** | Run 不写 `submission`（§3.6），不单独建表就永久丢失 |
| `elapsed_sec` | **第一天** | 无法从其它数据推算 |
| `attempt_no` | **第一天** | 只能事后数 `submission`，跨题目就乱了 |
| `hint_level` | P3（提示上线后） | 之前恒为 0，晚加也不亏 |

> `run_count` **不再冗余存储**：它 = `count(run_event WHERE user_id, problem_id)`。存成计数字段会引入第二个真源（A2 的教训），聚合查询量级完全够用。

所以真正紧急的是**前三个**：它们从第一天就产生、且事后无法重建。等到做学习计划时才发现历史数据里只有 `verdict`，这个功能就得从零再攒三个月。

工程上的结论很直接：

| 现在做 | 以后做 |
|---|---|
| `attempt_signal` 落库（P0 起） | 能力估计模型（有数据之后） |
| `skill` / `problem_skill` 图谱（P1） | 间隔重复参数拟合 |
| 每日计划的**规则版**（P8） | 个性化难度预测 |
| 冷启动自评（P7） | 诊断性自适应测试 |

### 12.8 附带收益：题目难度会被数据纠正

`problem.difficulty` 现在是 LLM 标的，不可靠。有了 `attempt_signal` 之后，可以用真实通过率与提示使用率回归出**实测难度**，与 LLM 标注对比——差异大的题，通常是题面写得不清楚或用例有问题。这比人工抽查有效得多。
