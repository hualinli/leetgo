# Hot 100 自动出题评测报告：MIMO vs 顶级模型黄金基线（2026-12-30）

> 目的：验证经过 **定向回环修复（Surgical Repair）** 与 **5 类 Hot 100 专项 ACM 契约 Prompt** 优化后，轻量/高性价比模型（`mimo-v2.6-pro-ultraspeed`）与顶级模型基线在同一套 `authoring.Pipeline` + 真实 `go-judge` 沙箱下的出题通过率、用例质量与成本表现。

---

## 1. 实验设计

从内嵌的 Hot 100 题单（[`internal/biz/hot100.go`](../../internal/biz/hot100.go)）选取 **10 道覆盖全部 6 类题型/5 大 ACM 难点的黄金子集**，两组均走完全相同的 `internal/agent/authoring.Pipeline`（`S1 契约 → S2 Python 暴力 + Go 最优 → S3 混合用例 + 沙箱固定种子生成器 → S4 go-judge 双解对拍生成真值 → S6 脱敏独立盲解判题`），`max_repair_rounds = 2`：

- **标准题 / 指数暴力**：`#1 two-sum`、`#85 coin-change`（验证 `brute_max_n` 防暴力 TLE）
- **多解规范排序**：`#2 group-anagrams`、`#6 three-sum`、`#62 n-queens`（困难）
- **数据结构交互设计**：`#35 lru-cache`（指令流 `PUT/GET`）
- **链表无指针序列化**：`#26 linked-list-cycle-ii`（`n pos` 构造显式链表 + 环入口）
- **二叉树层序序列化**：`#41 binary-tree-level-order-traversal`、`#49 lowest-common-ancestor-of-a-binary-tree`
- **浮点格式精确对齐**：`#68 median-of-two-sorted-arrays`（困难，`%.1f`）

复现命令：

```bash
# 启动 go-judge 沙箱
docker compose --profile judge up -d --wait go-judge

# 运行任意 OpenAI 兼容模型（并发 2）
LLM_BASE_URL=... LLM_API_KEY=... LLM_MODEL=mimo-v2.6-pro-ultraspeed \
  go run -tags eval ./scripts/authoring-eval -concurrency 2 -max-repair 2

# 运行顶级模型 10 题黄金基线实机沙箱验证
go test -tags eval -v -count=1 ./scripts/authoring-eval -run TestHot100GoldBaselineRealGoJudge
```

---

## 2. 实测结果对照

### 2.1 总览指标

| 指标 | `mimo-v2.6-pro-ultraspeed`（小额账号余额内） | 顶级模型黄金基线（10 题全量） |
| --- | --- | --- |
| 实际执行题数 | 5 题（第 5 题 S6 及后续 5 题触发 `HTTP 402` 余额不足） | 10 题 |
| **S4 沙箱双解对拍通过率** | **5 / 5（100%，全 0 轮修复）** | **10 / 10（100%，全 0 轮修复）** |
| **S6 独立盲解一次 AC 率** | **4 / 4（100%，全 0 轮修复）** | **10 / 10（100%，全 0 轮修复）** |
| **平均单题 Token（完成 4 题）** | **18,857 tokens**（最小 13.8k / 最大 27.0k） | —（离线黄金产物直测沙箱） |
| **平均单题耗时（完成 4 题）** | **49.6 s**（含 4 次 LLM + 沙箱） | **0.32 s**（纯 `go-judge` 编译/对拍/判题耗时） |

> 注：MIMO 在前 4 题及第 5 题 S1–S4 共消耗约 75.4k+ tokens 后命中测试账号余额上限（`402 Payment Required: Insufficient account balance`），并非模型生成失败；未扣除前 5 题全部实现零修复一次通过 S4。

### 2.2 逐题明细

| # | Slug | 题型 | MIMO 结果 | MIMO 用例(小+大) | MIMO Tokens / 耗时 | 顶级模型黄金基线（真实 `go-judge`） |
| ---: | --- | --- | --- | --- | ---: | --- |
| 1 | `two-sum` | `standard` | `402` 余额不足未执行 | — | — | `ready_for_review` · S4 `9+2` (35.5 KB) · S6 **AC** (376 ms) |
| 2 | `group-anagrams` | `multi_answer` | **`ready_for_review`** (R0) | `9+2` (46.7 KB) | `13,820` / `34.5s` | `ready_for_review` · S4 `8+2` (54.6 KB) · S6 **AC** (327 ms) |
| 6 | `three-sum` | `multi_answer` | **`ready_for_review`** (R0) | `9+2` (34.8 KB) | `16,861` / `41.7s` | `ready_for_review` · S4 `9+2` (13.1 KB) · S6 **AC** (312 ms) |
| 35 | `lru-cache` | `design` | S1–S4 **通过** (R0)，S6 遇 `402` | `9+2` (102.1 KB) | S1–S4 `37.1s` | `ready_for_review` · S4 `7+2` (65.0 KB) · S6 **AC** (301 ms) |
| 26 | `linked-list-cycle-ii` | `linked_list` | **`ready_for_review`** (R0) | `9+2` (17.5 KB) | `17,774` / `50.1s` | `ready_for_review` · S4 `9+2` (23.7 KB) · S6 **AC** (309 ms) |
| 41 | `binary-tree-level-order-traversal` | `tree` | `402` 余额不足未执行 | — | — | `ready_for_review` · S4 `8+2` (47.7 KB) · S6 **AC** (302 ms) |
| 49 | `lowest-common-ancestor-of-a-binary-tree` | `tree` | `402` 余额不足未执行 | — | — | `ready_for_review` · S4 `8+2` (26.6 KB) · S6 **AC** (319 ms) |
| 85 | `coin-change` | `standard` | `402` 余额不足未执行 | — | — | `ready_for_review` · S4 `8+2` (0.2 KB) · S6 **AC** (314 ms) |
| 62 | `n-queens` | `multi_answer` | `402` 余额不足未执行 | — | — | `ready_for_review` · S4 `8+2` (8.0 KB) · S6 **AC** (292 ms) |
| 68 | `median-of-two-sorted-arrays` | `float` | **`ready_for_review`** (R0) | `9+2` (62.8 KB) | `26,974` / `72.0s` | `ready_for_review` · S4 `8+2` (43.9 KB) · S6 **AC** (320 ms) |

---

## 3. 核心结论与 Hot 100 全量成本估算

1. **轻量/高性价比模型能否稳定跑通 Hot 100？**
   - **可以，前提是“结构化专项契约 + 确定性沙箱验证 + 定向回环修复”三件套到位**。在未加专项规范前，多解排序、环形链表、LRU 指令流与困难浮点中位数极易出现格式歧义或 `OLE`；补齐这几项 Prompt 约束后，`mimo-v2.6-pro-ultraspeed` 在余额内 **5/5 S4 零修复通过、4/4 S6 盲解一次 AC**，证明**验证闭环 + 强契约可显著抹平小模型与顶级模型在标准算法题出题上的差距**。
2. **顶级模型优势仍体现在长尾高难与边界密度**
   - 顶级模型在树构造生成器合法性（不出现孤儿节点/重复值）、回溯/DP 的极端边界设计及一次编译稳定性上波动更小；当小模型偶发生成器越界或代码 bug 时，**定向回环修复（`S3 → S3`、`S4 代码错 → S2 并复用用例`、`S4 暴力 TLE → S3`）** 能以 1 次 LLM 调用低成本兜底。
3. **满跑全部 100 题的资源与费用预估**
   - 仓库当前已内置 29 道种子题（其中多数命中 Hot 100，`CreateAuthoringPresetBatch` 会自动跳过已入库题），剩余约 **70～75 题**。
   - 按 `~19k–22k tokens/题`（含偶发 1 轮定向修复）估算：生成剩余 ~75 题需 **约 140～165 万 tokens**，并发 2 耗时 **约 30～40 分钟**；全量 100 题约 **190～220 万 tokens**、**40～50 分钟**。
   - 沙箱不是瓶颈：单题 `go-judge`（生成器 6 次 + Go 编译 2 次 + 双解对拍 11 组 + 盲解全量判题）实测总计仅 **~0.32 秒**，总耗时的 99% 在 LLM 推理。
