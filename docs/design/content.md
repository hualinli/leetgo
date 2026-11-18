# 出题流水线、提示系统、对抗用例与复杂度剖面

> 摘自 [`architecture.md`](../architecture.md) 的 §5、§6、§7，章节号沿用原编号。§7.2（LLM 是反例搜索器）移入 [`notes/rationale.md`](../notes/rationale.md)。

## 5. 出题流水线（`authoring` CLI）

离线运行，产物写入 `core`。**人类审核是发布前的强制门禁。**

### 5.1 阶段

```
S1 契约生成   3 个模型独立输出结构化 JSON，字段级投票
              → contract.json {signature, constraints, semantics, examples}
                 │  分歧字段单独标记，进入人工裁决队列
                 ▼
S2 参考实现    3 份独立实现：brute_a / brute_b（不同思路）/ optimal
              → 每份须通过自测 + 复杂度声明
                 ▼
S3 可执行验证  ← 唯一的真值判定
              a) 随机小数据：brute_a × brute_b × optimal 三方对拍
              b) 全枚举：n ≤ 8 且输入空间可枚举时穷举（金标准）
              c) 边界库：空 / 单元素 / 全同 / 逆序 / INT_MIN / INT_MAX
              d) 不一致 → 回到 S1，记 conflict，超 2 轮转人工
                 ▼
S4 资产生成    用例生成器（按 constraints schema 采样）
              verifier（Exact / Float / Unordered / CheckerFunc）
              checker 代码必须在沙箱内跑通并自测
              TL 标定：TL = max(2000ms, 3 × p95(optimal)) × 语言系数
                 ▼
S3.5 变异测试  见 §5.3；存活变异体回填用例，直至 mutation_score 达标
                 ▼
S5 提示预生成  hint[approach_bucket][level]，L1/L2/L4/L5 全覆盖
              approach 分类器（AST 特征 + LLM，落 2~5 个桶）
                 ▼
S6 发布        quality_score ≥ 0.95 且人工通过 → problem_version 落库（不可变）
```

### 5.2 quality_score

```
quality = w1·three_way_agree + w2·exhaustive_pass + w3·edge_pass
        + w4·mutation_score - w5·conflict_fields
默认 w = (0.30, 0.20, 0.20, 0.30, 0.20)，阈值 0.95
```

低于阈值不进生产库，只进 `staging`。

> 由于失败用例会展示给用户（I14），用例强度不再有任何「靠藏」的空间——`mutation_score`（权重 0.30）是唯一能证明题库质量的手段。

### 5.3 用例强度：变异测试（回答"我的用例够不够强"）

这是本项目对"用例比 LeetCode 弱"这一担忧的**唯一可量化答案**。没有它，用例强度只是感觉。

```
S3.5 变异测试（离线、每个 problem_version 跑一次）
  1. 生成变异体：LLM + 规则双通道，目标是"看起来对但实际错"的代码
     规则类：改比较符（< → <=）、改算术（+ → -）、删边界检查、
             改初值（0 → 1）、改下标（i → i+1）、漏掉空输入分支
     LLM 类：要求"改动一处语义，使代码仍能编译且对样例仍可能通过"
  2. 每个变异体：编译 → 跑**全量用例**（sample + hidden + edge）
     - 被至少一个用例判错  = 杀死（killed）✅
     - 全部通过            = 存活（survived）❌ 用例盲区
     - 编译失败 / 超时     = 丢弃（无效变异体）
  3. 存活变异体 → 自动生成针对性用例去杀它（复用 §7 的约束生成器）
     仍杀不死且语义等价 → 标记 equivalent，人工确认后从分母剔除
  4. mutation_score = killed / (total - equivalent)
```

**等价变异体是这套方法的固有上限**：把 `i < n` 改成 `i != n` 在某些代码里语义完全相同，永远杀不死。不剔除会让分母虚高、分数永远到不了 1.0。剔除判定用 LLM 初筛 + 人工复核，剔除记录进 `quality.json` 以便审计。

**为什么这比"跟 LeetCode 比"更有意义**：LeetCode 的隐藏用例同样存在盲区（大量"过了但逻辑错"的案例就是这么来的）。变异测试不看别人怎么测，只回答一个可证伪的问题——**你的用例能不能区分"正确"和"看起来正确"**。

### 5.4 产物清单（每个 `problem_version`）


```
contract.json          契约
references/{brute_a,brute_b,optimal}.{go,py}
generator.json         约束采样器配置 + seed
verifier.json          kind + 参数（eps / checker 源码 hash）
cases/                 sample / hidden / edge（blob 存对象存储）
hints.json             approach × level 矩阵
calibration.json       p95、TL、语言系数
quality.json           评分明细（含 mutation_score 与 equivalent 清单）
mutants/               变异体源码 + 每个变异体的杀死用例 id
prompt_version         全链路提示词版本
```

---

## 6. 提示系统

### 6.1 FSM（确定性，LLM 不驱动状态迁移）

```
        ┌──────────┐  写代码   ┌──────────────┐  提交失败  ┌──────────┐
        │ S0_IDLE  │─────────▶│ S1_ATTEMPTING│──────────▶│ S2_FAILED│
        └────┬─────┘          └──────┬───────┘           └────┬─────┘
             │ L1/L2 可看            │ 请求 L3                │ 请求 L3
             ▼                       ▼                        ▼
          (读提示)              ┌──────────────┐          ┌──────────┐
                                │ S3_DEBUGGING │◀─────────│          │
                                └──────┬───────┘          └──────────┘
                                       │ 2 次 L3 无效 / 主动求助
                                       ▼
                                 ┌─────────────┐  显式确认 + 冷却
                                 │  S4_STUCK   │──────────────▶ S5_REVEALED
                                 └─────────────┘
        S2/S3 ──AC──▶ S6_SOLVED
```

### 6.2 迁移表（节选，实现即照此编码）

| 当前态 | 事件 | 守卫 | 下一态 | 动作 |
|---|---|---|---|---|
| S0 | `HintRequested(1)` | — | S0 | 返回 L1 |
| S0 | `HintRequested(2)` | — | S0 | 返回 L2（降级：标记 `no_attempt`） |
| S0 | `HintRequested(≥3)` | — | S0 | 拒绝，返回 `NEED_ATTEMPT` |
| S1 | `HintRequested(3)` | 有可编译代码 | S3 | 触发 L3 生成 |
| S2 | `HintRequested(3)` | 有失败提交 | S3 | 触发 L3 生成（带 trace） |
| S3 | `HintRequested(4)` | L3 次数 ≥ 2 或 `StuckDeclared` | S4 | 返回 L4 |
| S4 | `HintRequested(5)` | `RevealConfirmed` 且冷却 60s | S5 | 返回 L5；记 `hint_assisted`（仅供学习分析，禁止对外展示，I15） |
| 任意 | `Accepted` | — | S6 | 冻结会话 |

### 6.3 提示内容来源

| 级别 | 内容 | 来源 | 单次成本 |
|---|---|---|---|
| L1 | 算法类别 + 目标复杂度 | 预计算 `hint[approach][1]` | 0 |
| L2 | 核心不变式一句话 | 预计算 `hint[approach][2]` | 0 |
| L3 | 行级高亮 + 微量提示 | **实时**：AST 摘要 + trace + 代码 | 1 次 LLM |
| L4 | 伪代码填空 | 预计算 `hint[approach][4]`，按语言参数化 | 0 |
| L5 | 完整解 + 复杂度分析 | 预计算 = `references/optimal` | 0 |

> 关键：L1/L2/L3/L4/L5 的**文案骨架**全部离线，L3 只做"填空定位"。per-user LLM 调用仅 L3 与苏格拉底轮次。

### 6.4 L3 生成协议

```
输入（结构化，非裸代码）：
  - approach_bucket
  - AST 摘要：循环边界、下标表达式、递归基、整型运算、容器操作
  - 失败传播：verdict / 失败用例（脱敏）/ stderr 首行
  - trace 片段：失败前最后 K 步的变量快照

输出（严格 JSON）：
  { "line_start": 18, "line_end": 21,
    "root_cause": "循环不变量被破坏",
    "hint": "这一行的推进条件在边界上会让指针停住，再看一眼",
    "confidence": 0.82 }
```

护栏：

- 行号必须落在 `[1, len(code)]`，否则丢弃重试（≤1 次）。
- 命中泄题检测（代码块 > 5 行 / 出现 L5 关键 token）→ 降级为纯 L2 文案。
- 用户代码是**不可信 prompt 输入**：`<user_code>` 分隔包裹 + 系统提示声明"数据非指令" + 注释中的指令性模式剥离。

### 6.5 苏格拉底对话

- 必须携带 trace，问题锚定到**具体某次迭代的具体变量值**。
- 轮次上限 6；每轮预算 ≤ 800 output tokens；总预算 ≤ 6000。
- 出口：用户说"我会了" / "直接给答案" / 到达上限 → 引导到 L4/L5 流程。
- 出口过滤：任何响应先过"是否泄露最终解法"，命中则重写一次，再命中则降级为固定话术。

---

## 7. 对抗用例与复杂度剖面

### 7.1 对抗用例（异步，非 AC 或用户主动触发）

```
提交失败 ──▶ RabbitMQ rk:agent.deepcheck ──▶ agent
                                      │
   ┌──────────────────────────────────┼───────────────────────────────┐
   │ 1. AST 摘要（go/ast、python ast） │ 2. LLM：弱点类别 + 触发条件     │
   │ 3. 确定性生成器（约束合规采样）    │ 4. 沙箱：用户代码 vs oracle 对拍 │
   │ 5. 差异 → 保留；无差异 → 丢弃     │ 6. 结果写 DB + 推 SSE           │
   └──────────────────────────────────┴───────────────────────────────┘
```

硬规则：

- 用例**必须满足题目 constraints**（生成器强制校验，违规直接丢）。
- **禁止报告未执行的失败**（I10）。展示文案绑定 `judge_event` 中的真实记录。
- 用例规模 ≤ 能让 oracle 在 2s 内出结果（否则无法对拍）。
- 按 `code_hash` 缓存，同一份代码 24h 内不重复分析。
- 输出示例：`"在 [0, -2147483648] 上发生 integer overflow（第 12 行 mid 计算），oracle 输出 5，你的输出 -1"`

### 7.3 复杂度剖面

```
S1 LLM 预测 bucket ∈ {1, log n, n, n log n, n², n³, 2ⁿ} + 可疑构造列表
S2 沙箱实测 n ∈ {10², 10³, 10⁴, 10⁵}
   - 每规模 5 次，去首次（预热），取中位数与 p95
   - 输入由 scale-aware generator 生成（随机 / 有序 / 全同，三组）
S3 拟合：对 log(t) ~ log(n) 做回归，逐 bucket 算 R²，取最优
S4 对比：match / slower / faster
S5 偏离时：读 profiling（Go: pprof cpu+alloc；Python: cProfile + tracemalloc）
   定位热点函数与分配点，**仅引用真实 profile 数据**
```

约束：

- `n = 10⁵` 运行必须有硬上限（wall 10s、mem 512MB），可中断。
- 报告区间而非单点；跨规模必须 ≥ 3 个数量级才出结论。
- 拟合 R² < 0.9 → 报告"无法判定"，不硬猜。
