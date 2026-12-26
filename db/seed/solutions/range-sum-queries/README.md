# 区间和查询（`range-sum-queries`）参考标程

供 M3 WA 诊断与沙箱对拍使用，对应 ACM 纯文本输入/输出契约（`db/seed/problems.sql`）。

## 输入约束

- 第 1 行：`n q`（$1 \le n, q \le 2 \times 10^5$）
- 第 2 行：`n` 个整数 $a_0 \dots a_{n-1}$（$-10^9 \le a_i \le 10^9$）
- 接下来 `q` 行：每行两个整数 `l r`（$0 \le l \le r < n$）

## 复杂度与注意点

- 时间复杂度：$O(n + q)$，空间复杂度：$O(n)$。
- 区间和可能超出 32 位有符号整数范围，Go 版本使用 `int64` 前缀和数组。
- 验证：均已覆盖 `sample`、`hidden` 与 64 位边界 `edge` 用例（见 `internal/judge/regression_test.go`）。
