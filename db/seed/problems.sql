-- Starter problem bank for local development. Existing problems are preserved.
-- Run with: psql "$DATABASE_SOURCE" -v ON_ERROR_STOP=1 -f db/seed/problems.sql
-- Display numbers are taken from the sequence on first publish, so the seed can
-- be imported next to existing problems without colliding on problem.no.
BEGIN;

CREATE TEMP TABLE seed_problems (
    id char(26) PRIMARY KEY,
    version_id char(26) NOT NULL,
    slug text NOT NULL,
    title text NOT NULL,
    difficulty smallint NOT NULL,
    tags jsonb NOT NULL,
    time_limit_ms integer NOT NULL,
    memory_limit_kb integer NOT NULL,
    statement_md text NOT NULL
) ON COMMIT DROP;

INSERT INTO seed_problems VALUES
    ('01K00000000000000000000001', '01K00000000000000000000101', 'range-sum-queries',
     '区间和查询', 1, '["数组", "前缀和"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $a_0, a_1, \dots, a_{n-1}$，以及 $q$ 次区间和查询。每次查询给出两个下标 $l$ 和 $r$（$0 \le l \le r < n$），请你计算闭区间 $[l, r]$ 内所有元素的和，即：

$$
\sum_{i=l}^{r} a_i
$$

## 输入格式

第一行包含两个整数 $n$ 和 $q$，分别表示数组长度和查询次数。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

接下来 $q$ 行，每行包含两个整数 $l$ 和 $r$，表示一次区间和查询。

## 输出格式

输出共 $q$ 行，每行一个整数，依次对应每次查询的区间和。

## 数据范围

- $1 \le n, q \le 2 \times 10^5$
- $-10^9 \le a_i \le 10^9$
- $0 \le l \le r < n$

## 提示

区间和可能超出 32 位有符号整数范围，请使用 64 位整数进行计算与存储。$statement$),
    ('01K00000000000000000000002', '01K00000000000000000000102', 'longest-budget-window',
     '预算内的最长连续区间', 2, '["数组", "滑动窗口"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的非负整数数组 $a_0, a_1, \dots, a_{n-1}$，其中 $a_i$ 表示第 $i$ 项任务的开销。同时给定总预算 $B$。

请你找出满足元素和不超过 $B$ 的最长连续子数组，输出它的长度。形式化地，求最大的 $r - l + 1$（$0 \le l \le r < n$），使得：

$$
\sum_{i=l}^{r} a_i \le B
$$

如果不存在任何满足条件的非空连续子数组，则输出 $0$。

## 输入格式

第一行包含两个整数 $n$ 和 $B$，分别表示数组长度和总预算。

第二行包含 $n$ 个非负整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示满足条件的最长连续子数组的长度。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $0 \le a_i \le 10^9$
- $0 \le B \le 10^{15}$

## 提示

由于所有元素均非负，区间和随右端点右移单调不减，可使用双指针在 $O(n)$ 时间内求解。$statement$),
    ('01K00000000000000000000003', '01K00000000000000000000103', 'minimum-grid-route-cost',
     '网格最小通行费', 2, '["矩阵", "动态规划"]',
     2000, 65536,
     $statement$## 题目描述

给定一个 $m \times n$ 的非负整数矩阵 $g$，其中第 $i$ 行第 $j$ 列的格子（$0 \le i < m$，$0 \le j < n$）的通行费用为 $g_{i,j}$。

你从左上角格子 $(0, 0)$ 出发，每次只能**向右**移动一格（到达 $(i, j+1)$）或**向下**移动一格（到达 $(i+1, j)$），最终到达右下角格子 $(m-1, n-1)$。路径的总通行费为经过的所有格子（包含起点与终点）的费用之和。

请你求出从 $(0, 0)$ 到 $(m-1, n-1)$ 的最小总通行费。

## 输入格式

第一行包含两个整数 $m$ 和 $n$，分别表示矩阵的行数和列数。

接下来 $m$ 行，每行包含 $n$ 个非负整数，表示矩阵 $g$ 各行的通行费用。

## 输出格式

输出一个整数，表示最小总通行费。

## 数据范围

- $1 \le m, n \le 500$
- $0 \le g_{i,j} \le 10^9$

## 提示

总通行费可能超出 32 位有符号整数范围，请使用 64 位整数保存结果。$statement$),
    ('01K00000000000000000000004', '01K00000000000000000000104', 'two-sum',
     '两数之和', 1, '["数组", "哈希表"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $a_0, a_1, \dots, a_{n-1}$ 和一个目标整数 $\text{target}$。请你在数组中找出和为目标值 $\text{target}$ 的那两个不同位置的元素，并输出它们的 $0$-based 下标。

题目保证有且只有一组满足条件的下标 $(i, j)$（$0 \le i < j < n$）。

## 输入格式

第一行包含两个整数 $n$ 和 $\text{target}$，分别表示数组长度和目标值。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一行两个整数 $i$ 和 $j$（满足 $0 \le i < j < n$ 且 $a_i + a_j = \text{target}$），按升序排列，中间用一个空格分隔。

## 数据范围

- $2 \le n \le 10^5$
- $-10^9 \le a_i \le 10^9$
- $-2 \times 10^9 \le \text{target} \le 2 \times 10^9$
- 保证存在唯一解$statement$),
    ('01K00000000000000000000005', '01K00000000000000000000105', 'longest-consecutive-sequence',
     '最长连续序列', 2, '["数组", "哈希表"]',
     2000, 65536,
     $statement$## 题目描述

给定一个包含 $n$ 个整数的未排序数组 $a_0, a_1, \dots, a_{n-1}$，请你找出其中数值连续的最长序列的长度（不要求这些元素在原数组中连续出现）。

重复出现的相同数值不增加连续序列的长度。例如序列 $[1, 2, 2, 3]$ 构成的最长连续序列为 $\{1, 2, 3\}$，长度为 $3$。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

若 $n > 0$，第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示最长数字连续序列的长度。

## 数据范围

- $0 \le n \le 10^5$
- $-10^9 \le a_i \le 10^9$

## 提示

请设计时间复杂度为 $O(n)$ 的算法解决此问题。$statement$),
    ('01K00000000000000000000006', '01K00000000000000000000106', 'move-zeroes',
     '移动零', 1, '["数组", "双指针"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $a_0, a_1, \dots, a_{n-1}$。

请将数组中的所有 $0$ 移动到数组的末尾，同时保持所有非零元素的相对顺序不变。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一行 $n$ 个整数，表示移动零操作完成后的数组，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le a_i \le 10^9$

## 提示

可以使用双指针在 $O(n)$ 时间复杂度、$O(1)$ 额外空间复杂度内完成原地调整。$statement$),
    ('01K00000000000000000000007', '01K00000000000000000000107', 'container-with-most-water',
     '盛最多水的容器', 2, '["数组", "双指针", "贪心"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的非负整数数组 $h_0, h_1, \dots, h_{n-1}$。在平面直角坐标系中，第 $i$ 条垂线的两个端点分别为 $(i, 0)$ 和 $(i, h_i)$。

请你选择两条不同的垂线 $i$ 和 $j$（$0 \le i < j < n$），使它们与 $x$ 轴共同构成的容器能够容纳最多的水。容器的储水量定义为：

$$
(j - i) \times \min(h_i, h_j)
$$

请输出容器可以储存的最大水量。

## 输入格式

第一行包含一个整数 $n$，表示垂线的数量。

第二行包含 $n$ 个非负整数 $h_0, h_1, \dots, h_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示最大储水量。

## 数据范围

- $2 \le n \le 10^5$
- $0 \le h_i \le 10^9$

## 提示

最大储水量可能超出 32 位有符号整数范围，请使用 64 位整数保存结果。$statement$),
    ('01K00000000000000000000008', '01K00000000000000000000108', 'trapping-rain-water',
     '接雨水', 3, '["数组", "双指针", "单调栈"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的非负整数数组 $h$，其中 $h_i$ 表示第 $i$ 个宽度为 $1$ 的柱子的高度。下雨之后，柱子之间凹陷的区域可以接住雨水。请计算这些柱子总共能接住多少单位的雨水。

## 输入格式

第一行包含一个整数 $n$，表示柱子的数量。

第二行包含 $n$ 个整数 $h_1, h_2, \dots, h_n$，相邻整数之间以空格分隔。

## 输出格式

输出一个整数，表示能接住的雨水总量。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $0 \le h_i \le 10^9$

## 提示

答案可能超过 $32$ 位有符号整数范围，建议使用 $64$ 位整数类型保存结果。
$statement$),
    ('01K00000000000000000000009', '01K00000000000000000000109', 'longest-substring-without-repeating',
     '无重复字符的最长子串', 2, '["字符串", "滑动窗口", "哈希表"]',
     2000, 65536,
     $statement$## 题目描述

给定一个字符串 $s$，请你找出其中不含有重复字符的最长连续子串的长度。

## 输入格式

输入仅一行，包含一个非空的可见 ASCII 字符串 $s$，字符串中不包含任何空白字符（空格、制表符或换行符）。

## 输出格式

输出一个整数，表示不含重复字符的最长连续子串的长度。

## 数据范围

- $1 \le |s| \le 10^5$
- $s$ 仅由可见 ASCII 字符（ASCII 码 $33$ 至 $126$）组成，不含空白字符。
$statement$),
    ('01K00000000000000000000010', '01K00000000000000000000110', 'subarray-sum-equals-k',
     '和为 K 的子数组', 2, '["数组", "前缀和", "哈希表"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $a$ 和一个整数 $k$，请统计并返回该数组中元素和等于 $k$ 的非空连续子数组的个数。

## 输入格式

第一行包含两个整数 $n$ 和 $k$，以空格分隔。

第二行包含 $n$ 个整数 $a_1, a_2, \dots, a_n$，相邻整数之间以空格分隔。

## 输出格式

输出一个整数，表示元素和等于 $k$ 的非空连续子数组数量。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $-10^9 \le a_i \le 10^9$
- $-10^{15} \le k \le 10^{15}$

## 提示

前缀和与总方案数均可能超过 $32$ 位有符号整数范围，建议使用 $64$ 位整数类型保存结果。
$statement$),
    ('01K00000000000000000000011', '01K00000000000000000000111', 'sliding-window-maximum',
     '滑动窗口最大值', 3, '["数组", "单调队列", "滑动窗口"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $a$，有一个大小为 $k$ 的滑动窗口从数组最左侧移动到最右侧。每次滑动窗口向右移动 $1$ 位，窗口中始终包含 $k$ 个连续元素。请依次输出滑动窗口在每个位置时的最大值。

## 输入格式

第一行包含两个整数 $n$ 和 $k$，以空格分隔。

第二行包含 $n$ 个整数 $a_1, a_2, \dots, a_n$，相邻整数之间以空格分隔。

## 输出格式

输出一行，包含 $n - k + 1$ 个整数，相邻整数之间以单个空格分隔，依次表示每个窗口位置的最大值。

## 数据范围

- $1 \le k \le n \le 2 \times 10^5$
- $-10^9 \le a_i \le 10^9$
$statement$),
    ('01K00000000000000000000012', '01K00000000000000000000112', 'maximum-subarray',
     '最大子数组和', 2, '["数组", "动态规划", "分治"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $a$，请你找出一个具有最大元素和的非空连续子数组，并输出其最大和。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_1, a_2, \dots, a_n$，相邻整数之间以空格分隔。

## 输出格式

输出一个整数，表示非空连续子数组的最大元素和。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $-10^9 \le a_i \le 10^9$

## 提示

答案可能超过 $32$ 位有符号整数范围，建议使用 $64$ 位整数类型保存结果。
$statement$),
    ('01K00000000000000000000013', '01K00000000000000000000113', 'merge-intervals',
     '合并区间', 2, '["数组", "排序"]',
     2000, 65536,
     $statement$## 题目描述

给定 $n$ 个闭区间 $[l_i, r_i]$，请你合并所有存在重叠（包括端点相交）的区间，并按左端点升序输出合并后的所有互不重叠区间。

## 输入格式

第一行包含一个整数 $n$，表示区间的数量。

接下来 $n$ 行，每行包含两个整数 $l_i$ 和 $r_i$，以空格分隔，表示一个闭区间 $[l_i, r_i]$。

## 输出格式

输出若干行，每行包含两个整数，以单个空格分隔，表示一个合并后的闭区间。结果按左端点升序排列。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $-10^9 \le l_i \le r_i \le 10^9$
$statement$),
    ('01K00000000000000000000014', '01K00000000000000000000114', 'product-of-array-except-self',
     '除自身以外数组的乘积', 2, '["数组", "前缀和"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $a$，请计算并输出一个长度为 $n$ 的数组 $ans$，其中 $ans_i$ 等于数组 $a$ 中除 $a_i$ 之外其余所有元素的乘积。

要求算法的时间复杂度为 $O(n)$，且不能使用除法运算。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_1, a_2, \dots, a_n$，相邻整数之间以空格分隔。

## 输出格式

输出一行，包含 $n$ 个整数 $ans_1, ans_2, \dots, ans_n$，相邻整数之间以单个空格分隔。

## 数据范围

- $2 \le n \le 2 \times 10^5$
- $-10^9 \le a_i \le 10^9$
- 保证所有测试数据中每一个输出值 $ans_i$ 都在 $64$ 位有符号整数范围内（即 $[-2^{63}, 2^{63} - 1]$）。
$statement$),
    ('01K00000000000000000000015', '01K00000000000000000000115', 'search-in-rotated-sorted-array',
     '搜索旋转排序数组', 2, '["数组", "二分查找"]',
     2000, 65536,
     $statement$## 题目描述

整数数组 $nums$ 原本按严格递增顺序排列，数组中的所有元素互不相同。在给出输入之前，该数组在某个未知下标 $k$（$0 \le k < n$）上进行了左旋转，使得数组变为 $[nums[k], nums[k+1], \dots, nums[n-1], nums[0], nums[1], \dots, nums[k-1]]$。例如，$[0, 1, 2, 4, 5, 6, 7]$ 在下标 $3$ 处旋转后可能变为 $[4, 5, 6, 7, 0, 1, 2]$。

给定旋转后的数组 $nums$ 和一个整数 $target$，如果 $nums$ 中存在目标值 $target$，请输出它的下标（从 $0$ 开始）；否则输出 `-1`。

请设计一个时间复杂度为 $O(\log n)$ 的算法解决此问题。

## 输入格式

第一行包含两个整数 $n$ 和 $target$，分别表示数组长度和目标值。

第二行包含 $n$ 个用空格分隔的整数 $nums[0], nums[1], \dots, nums[n-1]$。

## 输出格式

输出一个整数，表示 $target$ 在数组中的 $0$-based 下标；如果不存在则输出 `-1`。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $-10^9 \le nums[i], target \le 10^9$
- $nums$ 中的所有元素互不相同
- $nums$ 由某个严格递增数组经过一次旋转得到（可能旋转 $0$ 次）
$statement$),
    ('01K00000000000000000000016', '01K00000000000000000000116', 'find-minimum-in-rotated-sorted-array',
     '寻找旋转排序数组中的最小值', 2, '["数组", "二分查找"]',
     2000, 65536,
     $statement$## 题目描述

已知一个长度为 $n$ 的严格递增数组，经过 $0$ 次或多次循环旋转后得到数组 $nums$。例如，原数组 $[0, 1, 2, 4, 5, 6, 7]$ 旋转后可能变为 $[4, 5, 6, 7, 0, 1, 2]$。

数组中的所有元素互不相同，请你找出并输出数组中的最小元素。

请设计一个时间复杂度为 $O(\log n)$ 的算法解决此问题。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个用空格分隔的整数 $nums[0], nums[1], \dots, nums[n-1]$。

## 输出格式

输出一个整数，表示数组中的最小值。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $-10^9 \le nums[i] \le 10^9$
- $nums$ 中的所有元素互不相同
- $nums$ 由某个严格递增数组经过旋转得到
$statement$),
    ('01K00000000000000000000017', '01K00000000000000000000117', 'valid-parentheses',
     '有效的括号', 1, '["字符串", "栈"]',
     2000, 65536,
     $statement$## 题目描述

给定一个仅由圆括号 `(`、`)`、方括号 `[`、`]` 和花括号 `{`、`}` 组成的字符串 $s$，请判断该字符串是否是有效的括号序列。

有效括号序列需同时满足以下条件：

1. 左括号必须用相同类型的右括号闭合；
2. 左括号必须以正确的顺序闭合；
3. 每个右括号都有一个对应的相同类型的左括号。

## 输入格式

一行，包含一个字符串 $s$。

## 输出格式

如果 $s$ 是有效的括号序列，输出 `YES`；否则输出 `NO`。

## 数据范围

- $1 \le |s| \le 2 \times 10^5$
- $s$ 仅包含字符 `(`、`)`、`[`、`]`、`{`、`}`
$statement$),
    ('01K00000000000000000000018', '01K00000000000000000000118', 'daily-temperatures',
     '每日温度', 2, '["数组", "单调栈"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $temperatures$，其中 $temperatures[i]$ 表示第 $i$ 天的气温。

对于每一天 $i$（$0 \le i < n$），请计算最少需要等待多少天才能迎来一个气温严格高于 $temperatures[i]$ 的日子。如果之后没有任何一天的气温更高，则该天对应的答案为 $0$。

## 输入格式

第一行包含一个整数 $n$，表示总天数。

第二行包含 $n$ 个用空格分隔的整数 $temperatures[0], temperatures[1], \dots, temperatures[n-1]$。

## 输出格式

输出一行，包含 $n$ 个用空格分隔的整数，依次表示每一天对应的等待天数。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $30 \le temperatures[i] \le 100$
$statement$),
    ('01K00000000000000000000019', '01K00000000000000000000119', 'largest-rectangle-in-histogram',
     '柱状图中最大的矩形', 3, '["数组", "单调栈"]',
     2000, 65536,
     $statement$## 题目描述

给定 $n$ 个非负整数 $heights[0], heights[1], \dots, heights[n-1]$，用来表示柱状图中各个柱子的高度。每根柱子彼此相邻，且宽度均为 $1$。

请计算并输出在该柱状图中能够勾勒出来的矩形的最大面积。

## 输入格式

第一行包含一个整数 $n$，表示柱子的数量。

第二行包含 $n$ 个用空格分隔的非负整数 $heights[0], heights[1], \dots, heights[n-1]$。

## 输出格式

输出一个整数，表示柱状图中能够勾勒出的最大矩形面积。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $0 \le heights[i] \le 10^9$

## 提示

最大矩形面积可能超过 $32$ 位有符号整数的范围，使用静态类型语言时请注意使用 $64$ 位整数。
$statement$),
    ('01K00000000000000000000020', '01K00000000000000000000120', 'kth-largest-element',
     '数组中的第 K 个最大元素', 2, '["数组", "堆", "排序"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数数组 $nums$ 和一个整数 $k$，请找出并输出数组中第 $k$ 个最大的元素。

请注意，这里指的是将数组按非递增顺序排序后的第 $k$ 个元素，而不是第 $k$ 个不同的元素（重复元素会分别占据名次）。

## 输入格式

第一行包含两个整数 $n$ 和 $k$。

第二行包含 $n$ 个用空格分隔的整数 $nums[0], nums[1], \dots, nums[n-1]$。

## 输出格式

输出一个整数，表示数组中第 $k$ 大的元素。

## 数据范围

- $1 \le k \le n \le 2 \times 10^5$
- $-10^9 \le nums[i] \le 10^9$
$statement$),
    ('01K00000000000000000000021', '01K00000000000000000000121', 'jump-game-ii',
     '跳跃游戏 II', 2, '["数组", "贪心"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的非负整数数组 $nums$，你最初位于数组的下标 $0$ 处。

每个元素 $nums[i]$ 表示你在下标 $i$ 处可以向后跳跃的最大长度。也就是说，如果你在下标 $i$ 处，可以跳跃到任意满足 $0 \le j \le nums[i]$ 且 $i + j < n$ 的下标 $i + j$。

题目保证一定可以到达最后一个下标 $n - 1$，请计算并输出到达下标 $n - 1$ 的最少跳跃次数。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个用空格分隔的非负整数 $nums[0], nums[1], \dots, nums[n-1]$。

## 输出格式

输出一个整数，表示到达下标 $n - 1$ 的最少跳跃次数。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $0 \le nums[i] \le 10^5$
- 题目保证从下标 $0$ 出发一定可以到达下标 $n - 1$
$statement$),
    ('01K00000000000000000000022', '01K00000000000000000000122', 'house-robber',
     '打家劫舍', 2, '["数组", "动态规划"]',
     2000, 65536,
     $statement$## 题目描述

一条街道上按顺序排着 $n$ 间房屋，第 $i$ 间房屋（$1 \le i \le n$）中存放着非负金额 $a_i$ 的现金。

如果同一晚连续闯入相邻的两间房屋，就会触发警报系统。请你在不触发警报的前提下，计算一晚最多能够窃取到的现金总额。

## 输入格式

第一行包含一个正整数 $n$，表示房屋的数量。

第二行包含 $n$ 个非负整数 $a_1, a_2, \dots, a_n$，相邻整数之间用单个空格分隔，依次表示每间房屋中的现金金额。

## 输出格式

输出一行一个整数，表示不触发警报时能够窃取到的最高现金总额。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le a_i \le 10^9$

## 提示

设 $dp[i]$ 表示考虑前 $i$ 间房屋所能窃取的最大总额，则状态转移方程为 $dp[i] = \max(dp[i-1], dp[i-2] + a_i)$。答案可能超过 $32$ 位有符号整数范围，请使用 $64$ 位整数类型存储结果。$statement$),
    ('01K00000000000000000000023', '01K00000000000000000000123', 'coin-change',
     '零钱兑换', 2, '["数组", "动态规划"]',
     2000, 65536,
     $statement$## 题目描述

给定 $n$ 种不同面额的硬币，第 $i$ 种硬币的面额为 $c_i$，且每种硬币的数量无限。现在需要凑出总金额 $S$，请计算凑成该总金额所需的最少硬币个数。

如果无法使用给定的硬币凑出总金额 $S$，请输出 `-1`。

## 输入格式

第一行包含两个整数 $n$ 和 $S$，分别表示硬币的种类数与目标总金额。

第二行包含 $n$ 个正整数 $c_1, c_2, \dots, c_n$，相邻整数之间用单个空格分隔，依次表示每种硬币的面额。

## 输出格式

输出一行一个整数，表示凑成总金额 $S$ 所需的最少硬币个数；若无法凑出，输出 `-1`。

## 数据范围

- $1 \le n \le 100$
- $0 \le S \le 10^4$
- $1 \le c_i \le 10^4$

## 提示

当 $S = 0$ 时，不需要使用任何硬币即可凑出，最少硬币个数为 $0$。$statement$),
    ('01K00000000000000000000024', '01K00000000000000000000124', 'longest-increasing-subsequence',
     '最长递增子序列', 2, '["数组", "动态规划", "二分查找"]',
     2000, 65536,
     $statement$## 题目描述

给定一个长度为 $n$ 的整数序列 $a_1, a_2, \dots, a_n$，请计算其中**严格递增**子序列的最大长度。

子序列是从原序列中删除零个或多个元素（不改变剩余元素相对顺序）得到的序列；严格递增指子序列中相邻元素均满足前一个元素严格小于后一个元素。

## 输入格式

第一行包含一个正整数 $n$，表示序列的长度。

第二行包含 $n$ 个整数 $a_1, a_2, \dots, a_n$，相邻整数之间用单个空格分隔。

## 输出格式

输出一行一个整数，表示最长严格递增子序列的长度。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le a_i \le 10^9$

## 提示

由于 $n$ 最大可达 $10^5$，建议使用贪心维护结尾最小值并配合二分查找，在 $O(n \log n)$ 时间内求解。$statement$),
    ('01K00000000000000000000025', '01K00000000000000000000125', 'edit-distance',
     '编辑距离', 2, '["字符串", "动态规划"]',
     2000, 65536,
     $statement$## 题目描述

给定两个由小写英文字母组成的非空字符串 $s$ 和 $t$。你可以对字符串 $s$ 执行以下三种单步操作，每种操作的代价均为 $1$：

1. 在任意位置插入一个小写英文字母；
2. 删除任意位置上的一个字符；
3. 将任意位置上的一个字符替换为另一个小写英文字母。

请计算将字符串 $s$ 转换为字符串 $t$ 所需的最少操作次数。

## 输入格式

第一行包含一个非空字符串 $s$。

第二行包含一个非空字符串 $t$。

## 输出格式

输出一行一个整数，表示将 $s$ 转换为 $t$ 所需的最少操作次数。

## 数据范围

- $1 \le |s|, |t| \le 1000$
- $s$ 与 $t$ 均仅由小写英文字母组成。

## 提示

设 $dp[i][j]$ 表示将 $s$ 的前 $i$ 个字符转换为 $t$ 的前 $j$ 个字符所需的最少操作次数，可结合滚动数组将空间复杂度优化至 $O(\min(|s|, |t|))$。$statement$),
    ('01K00000000000000000000026', '01K00000000000000000000126', 'longest-common-subsequence',
     '最长公共子序列', 2, '["字符串", "动态规划"]',
     2000, 65536,
     $statement$## 题目描述

给定两个由小写英文字母组成的非空字符串 $s$ 和 $t$，请计算它们的最长公共子序列（Longest Common Subsequence）的长度。

字符串的子序列是指在不改变剩余字符相对顺序的前提下，从原字符串中删除零个或多个字符后形成的新序列。若一个序列同时是 $s$ 和 $t$ 的子序列，则称其为 $s$ 和 $t$ 的公共子序列。

## 输入格式

第一行包含一个非空字符串 $s$。

第二行包含一个非空字符串 $t$。

## 输出格式

输出一行一个整数，表示 $s$ 和 $t$ 的最长公共子序列长度；若不存在公共子序列，输出 `0`。

## 数据范围

- $1 \le |s|, |t| \le 1000$
- $s$ 与 $t$ 均仅由小写英文字母组成。

## 提示

令 $dp[i][j]$ 表示 $s$ 的前 $i$ 个字符与 $t$ 的前 $j$ 个字符的最长公共子序列长度，可使用一维滚动数组将空间复杂度优化至 $O(\min(|s|, |t|))$。$statement$),
    ('01K00000000000000000000027', '01K00000000000000000000127', 'number-of-islands',
     '岛屿数量', 2, '["矩阵", "图论", "深度优先搜索"]',
     2000, 65536,
     $statement$## 题目描述

给定一个由 `'0'`（水域）和 `'1'`（陆地）组成的 $n \times m$ 二维网格地图，请你计算网格中岛屿的数量。

岛屿由在水平方向或竖直方向上相邻（四连通）的 `'1'` 组成，且被 `'0'` 包围。可以假设网格的边界外侧全部为水域。

## 输入格式

第一行包含两个正整数 $n$ 和 $m$，分别表示网格的行数与列数。

接下来的 $n$ 行，每行包含一个长度为 $m$ 的字符串（不含空格），仅由字符 `'0'` 和 `'1'` 组成。

## 输出格式

输出一行一个整数，表示网格中岛屿的数量。

## 数据范围

- $1 \le n, m \le 500$
- 网格中的每个字符为 `'0'` 或 `'1'`。

## 提示

网格规模最多包含 $2.5 \times 10^5$ 个单元格，在 Python 等语言中直接进行递归深度优先搜索可能触发栈溢出，建议使用迭代式深度优先搜索或广度优先搜索。$statement$),
    ('01K00000000000000000000028', '01K00000000000000000000128', 'course-schedule',
     '课程表', 2, '["图论", "拓扑排序"]',
     2000, 65536,
     $statement$## 题目描述

某学院共开设了 $n$ 门课程，编号依次为 $0$ 到 $n - 1$。部分课程存在先修要求，共给出 $m$ 条先修关系。

每条先修关系由两个整数 $a$ 和 $b$ 描述，表示**学习课程 $a$ 之前必须先完成课程 $b$**。请判断是否存在一种合法的修读顺序，使你可以完成全部 $n$ 门课程的学习。

如果可以完成所有课程，输出 `YES`；否则输出 `NO`。

## 输入格式

第一行包含两个整数 $n$ 和 $m$，分别表示课程总数和先修关系的数量。

接下来的 $m$ 行，每行包含两个整数 $a$ 和 $b$，相邻整数之间用单个空格分隔，表示学习课程 $a$ 之前必须先完成课程 $b$。

## 输出格式

输出一行一个字符串：若能够完成所有课程，输出 `YES`；否则输出 `NO`。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le m \le 2 \times 10^5$
- $0 \le a, b < n$
- 输入中可能包含重复的先修关系或 $a = b$ 的自环。$statement$),
    ('01K00000000000000000000029', '01K00000000000000000000129', 'reverse-linked-list',
     '反转链表', 1, '["链表"]',
     2000, 65536,
     $statement$## 题目描述

给定一个包含 $n$ 个节点的单链表，请你反转链表，并输出反转后的所有节点值。

- 在 **ACM 模式**下，按输入格式读取节点数量与节点值并输出结果。
- 在 **核心代码模式**下，判题环境已注入 `ListNode` 定义，你只需补全 `reverseList` 方法（环境会自动检测成环）。

## 输入格式

第一行包含一个整数 $n$，表示链表节点数。

若 $n > 0$，第二行包含 $n$ 个整数，相邻整数之间用空格分隔，依次表示链表各节点的值。

## 输出格式

输出一行，包含反转后的 $n$ 个整数，相邻整数之间用一个空格分隔；若 $n = 0$，输出空行。

## 数据范围

- $0 \le n \le 5000$
- $-5000 \le \text{node.val} \le 5000$ $statement$);

INSERT INTO problem (id, slug, title, difficulty, tags, status)
SELECT id, slug, title, difficulty, tags, 'staging'
FROM seed_problems
ON CONFLICT (slug) DO NOTHING;

INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb, templates)
SELECT seed.version_id, seed.id, 1, seed.statement_md, '{"modes":["stdin_stdout"]}'::jsonb, seed.time_limit_ms, seed.memory_limit_kb,
       jsonb_build_object('python', E'import sys\n\n# 在这里读入数据并输出答案。\n',
                          'go', E'package main\n\nfunc main() {\n\t// 在这里读入数据并输出答案。\n}\n')
FROM seed_problems seed
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
WHERE p.status = 'staging' AND p.current_version_id IS NULL
ON CONFLICT (problem_id, ver) DO NOTHING;

-- 为指定种子题挂载核心代码（LeetCode）模式模板与 driver（均解析同一份 ACM 文本用例）。
-- 仅在尚未发布（staging）时执行，确保已发布版本不可变且脚本可重复执行。
UPDATE problem_version v
SET contract_json = '{"modes":["stdin_stdout","function"]}'::jsonb,
    templates = dual.templates,
    drivers = dual.drivers
FROM (VALUES
    ('range-sum-queries',
     jsonb_build_object(
         'python', $py_tpl$class Solution:
    def rangeSumQueries(self, nums: list[int], queries: list[list[int]]) -> list[int]:
        pass
$py_tpl$,
         'go', $go_tpl$func rangeSumQueries(nums []int64, queries [][2]int) []int64 {
	return nil
}
$go_tpl$
     ),
     jsonb_build_object(
         'python', $py_drv$def run(mod, raw_input: str) -> str:
    tokens = raw_input.split()
    if len(tokens) < 2:
        raise ValueError("输入至少需要 n 和 q 两个整数")
    n, q = int(tokens[0]), int(tokens[1])
    expected = 2 + n + 2 * q
    if len(tokens) != expected:
        raise ValueError(f"期望 {expected} 个整数，实际收到 {len(tokens)} 个")
    nums = [int(tokens[2 + i]) for i in range(n)]
    pos = 2 + n
    queries = []
    for _ in range(q):
        queries.append([int(tokens[pos]), int(tokens[pos + 1])])
        pos += 2
    solution_cls = getattr(mod, "Solution", None)
    if solution_cls is None:
        raise ValueError("请定义 Solution 类")
    method = getattr(solution_cls(), "rangeSumQueries", None)
    if method is None:
        raise ValueError("请在 Solution 类中实现 rangeSumQueries 方法")
    ans = method(nums, queries)
    if not isinstance(ans, (list, tuple)) or len(ans) != q:
        raise ValueError(f"返回值必须是长度为 {q} 的整数列表")
    return "\n".join(str(int(v)) for v in ans)
$py_drv$,
         'go', $go_drv$package main

import (
	"fmt"
	"strconv"
	"strings"
)

func leetgoRun(raw string) (string, error) {
	fields := strings.Fields(raw)
	if len(fields) < 2 {
		return "", fmt.Errorf("输入至少需要 n 和 q 两个整数")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil {
		return "", fmt.Errorf("解析 n 失败: %w", err)
	}
	q, err := strconv.Atoi(fields[1])
	if err != nil {
		return "", fmt.Errorf("解析 q 失败: %w", err)
	}
	if n < 0 || q < 0 || len(fields) != 2+n+2*q {
		return "", fmt.Errorf("输入数量与 n=%d, q=%d 不匹配", n, q)
	}
	nums := make([]int64, n)
	for i := range n {
		nums[i], err = strconv.ParseInt(fields[2+i], 10, 64)
		if err != nil {
			return "", fmt.Errorf("解析 nums[%d] 失败: %w", i, err)
		}
	}
	queries := make([][2]int, q)
	pos := 2 + n
	for i := range q {
		l, err := strconv.Atoi(fields[pos])
		if err != nil {
			return "", fmt.Errorf("解析查询 l 失败: %w", err)
		}
		r, err := strconv.Atoi(fields[pos+1])
		if err != nil {
			return "", fmt.Errorf("解析查询 r 失败: %w", err)
		}
		queries[i] = [2]int{l, r}
		pos += 2
	}
	ans := rangeSumQueries(nums, queries)
	if len(ans) != q {
		return "", fmt.Errorf("返回值长度应为 %d，实际为 %d", q, len(ans))
	}
	lines := make([]string, q)
	for i, v := range ans {
		lines[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(lines, "\n"), nil
}
$go_drv$
     )),
    ('two-sum',
     jsonb_build_object(
         'python', $py_tpl$class Solution:
    def twoSum(self, nums: list[int], target: int) -> list[int]:
        pass
$py_tpl$,
         'go', $go_tpl$func twoSum(nums []int, target int) []int {
	return nil
}
$go_tpl$
     ),
     jsonb_build_object(
         'python', $py_drv$def run(mod, raw_input: str) -> str:
    tokens = raw_input.split()
    if len(tokens) < 2:
        raise ValueError("输入至少需要 n 和 target 两个整数")
    n, target = int(tokens[0]), int(tokens[1])
    if len(tokens) != 2 + n:
        raise ValueError(f"期望 {2 + n} 个整数，实际收到 {len(tokens)} 个")
    nums = [int(tokens[2 + i]) for i in range(n)]
    solution_cls = getattr(mod, "Solution", None)
    if solution_cls is None:
        raise ValueError("请定义 Solution 类")
    method = getattr(solution_cls(), "twoSum", None)
    if method is None:
        raise ValueError("请在 Solution 类中实现 twoSum 方法")
    ans = method(nums, target)
    if not isinstance(ans, (list, tuple)) or len(ans) != 2:
        raise ValueError("返回值必须是包含两个整数下标的列表")
    a, b = sorted([int(ans[0]), int(ans[1])])
    return f"{a} {b}"
$py_drv$,
         'go', $go_drv$package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func leetgoRun(raw string) (string, error) {
	fields := strings.Fields(raw)
	if len(fields) < 2 {
		return "", fmt.Errorf("输入至少需要 n 和 target 两个整数")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil {
		return "", fmt.Errorf("解析 n 失败: %w", err)
	}
	target, err := strconv.Atoi(fields[1])
	if err != nil {
		return "", fmt.Errorf("解析 target 失败: %w", err)
	}
	if n < 0 || len(fields) != 2+n {
		return "", fmt.Errorf("输入数量与 n=%d 不匹配", n)
	}
	nums := make([]int, n)
	for i := range n {
		nums[i], err = strconv.Atoi(fields[2+i])
		if err != nil {
			return "", fmt.Errorf("解析 nums[%d] 失败: %w", i, err)
		}
	}
	ans := twoSum(nums, target)
	if len(ans) != 2 {
		return "", fmt.Errorf("返回值必须是长度为 2 的下标切片")
	}
	out := []int{ans[0], ans[1]}
	sort.Ints(out)
	return fmt.Sprintf("%d %d", out[0], out[1]), nil
}
$go_drv$
     )),
    ('reverse-linked-list',
     jsonb_build_object(
         'python', $py_tpl$# 节点定义已由判题环境注入：
# class ListNode:
#     def __init__(self, val: int = 0, next: "ListNode | None" = None): ...

class Solution:
    def reverseList(self, head: ListNode | None) -> ListNode | None:
        pass
$py_tpl$,
         'go', $go_tpl$// 节点定义已由判题环境提供：
// type ListNode struct {
//     Val  int
//     Next *ListNode
// }

func reverseList(head *ListNode) *ListNode {
	return nil
}
$go_tpl$
     ),
     jsonb_build_object(
         'python', $py_drv$class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next

PRELUDE = {"ListNode": ListNode}

def _build(values):
    dummy = ListNode(0)
    cur = dummy
    for v in values:
        cur.next = ListNode(v)
        cur = cur.next
    return dummy.next

def _dump(head):
    out = []
    seen = set()
    cur = head
    while cur is not None:
        if id(cur) in seen:
            raise ValueError("检测到链表成环")
        seen.add(id(cur))
        out.append(str(cur.val))
        cur = cur.next
    return " ".join(out)

def run(mod, raw_input: str) -> str:
    tokens = raw_input.split()
    if not tokens:
        raise ValueError("输入第一行必须包含节点数 n")
    n = int(tokens[0])
    if n < 0 or len(tokens) != 1 + n:
        raise ValueError(f"输入数量与 n={n} 不匹配")
    values = [int(tokens[1 + i]) for i in range(n)]
    head = _build(values)
    solution_cls = getattr(mod, "Solution", None)
    if solution_cls is None:
        raise ValueError("请定义 Solution 类")
    method = getattr(solution_cls(), "reverseList", None)
    if method is None:
        raise ValueError("请在 Solution 类中实现 reverseList 方法")
    ans = method(head)
    return _dump(ans)
$py_drv$,
         'go', $go_drv$package main

import (
	"fmt"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func leetgoBuildList(vals []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

func leetgoDumpList(head *ListNode) (string, error) {
	out := []string{}
	seen := make(map[*ListNode]struct{})
	for cur := head; cur != nil; cur = cur.Next {
		if _, ok := seen[cur]; ok {
			return "", fmt.Errorf("检测到链表成环")
		}
		seen[cur] = struct{}{}
		out = append(out, strconv.Itoa(cur.Val))
	}
	return strings.Join(out, " "), nil
}

func leetgoRun(raw string) (string, error) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return "", fmt.Errorf("输入第一行必须包含节点数 n")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil {
		return "", fmt.Errorf("解析 n 失败: %w", err)
	}
	if n < 0 || len(fields) != 1+n {
		return "", fmt.Errorf("输入数量与 n=%d 不匹配", n)
	}
	vals := make([]int, n)
	for i := range n {
		vals[i], err = strconv.Atoi(fields[1+i])
		if err != nil {
			return "", fmt.Errorf("解析节点值失败: %w", err)
		}
	}
	ans := reverseList(leetgoBuildList(vals))
	return leetgoDumpList(ans)
}
$go_drv$
     ))
) AS dual(slug, templates, drivers)
JOIN seed_problems seed ON seed.slug = dual.slug
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
WHERE v.id = seed.version_id AND v.problem_id = p.id
  AND p.status = 'staging' AND p.current_version_id IS NULL;

-- 仅初始化尚未发布的版本，已发布题目须通过改版更新题面与用例。
INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected)
SELECT tc.id, v.id, tc.kind, tc.ordinal, tc.input, tc.expected
FROM (VALUES
    ('01K00000000000000000000201', 'range-sum-queries', 'sample', 1, E'5 3\n3 -2 4 1 -1\n0 4\n1 3\n2 2', E'5\n3\n4'),
    ('01K00000000000000000000202', 'range-sum-queries', 'sample', 2, E'1 1\n-7\n0 0', '-7'),
    ('01K00000000000000000000211', 'range-sum-queries', 'hidden', 1, E'6 4\n-5 10 -3 7 -2 4\n0 5\n1 4\n0 0\n3 5', E'11\n12\n-5\n9'),
    ('01K00000000000000000000212', 'range-sum-queries', 'edge', 1, E'4 2\n1000000000 1000000000 1000000000 1000000000\n0 3\n1 3', E'4000000000\n3000000000'),
    ('01K00000000000000000000213', 'range-sum-queries', 'edge', 2, E'3 2\n-1000000000 0 -1000000000\n0 2\n1 1', E'-2000000000\n0'),
    ('01K00000000000000000000203', 'longest-budget-window', 'sample', 1, E'6 5\n2 1 4 0 1 3', '3'),
    ('01K00000000000000000000204', 'longest-budget-window', 'sample', 2, E'5 0\n3 0 0 1 0', '2'),
    ('01K00000000000000000000214', 'longest-budget-window', 'hidden', 1, E'7 6\n5 5 1 2 1 1 1', '5'),
    ('01K00000000000000000000215', 'longest-budget-window', 'edge', 1, E'4 3\n4 5 6 7', '0'),
    ('01K00000000000000000000216', 'longest-budget-window', 'edge', 2, E'3 3000000000\n1000000000 1000000000 1000000000', '3'),
    ('01K00000000000000000000205', 'minimum-grid-route-cost', 'sample', 1, E'3 3\n1 3 1\n1 5 1\n4 2 1', '7'),
    ('01K00000000000000000000206', 'minimum-grid-route-cost', 'sample', 2, E'1 1\n8', '8'),
    ('01K00000000000000000000217', 'minimum-grid-route-cost', 'hidden', 1, E'2 4\n1 10 1 1\n1 1 1 1', '5'),
    ('01K00000000000000000000218', 'minimum-grid-route-cost', 'edge', 1, E'1 4\n1000000000 0 1000000000 1000000000', '3000000000'),
    ('01K00000000000000000000219', 'minimum-grid-route-cost', 'edge', 2, E'4 1\n3\n0\n4\n2', '9'),
    ('01K000000000000000000004S1', 'two-sum', 'sample', 1, E'4 9\n2 7 11 15', '0 1'),
    ('01K000000000000000000004S2', 'two-sum', 'sample', 2, E'3 6\n3 2 4', '1 2'),
    ('01K000000000000000000004H1', 'two-sum', 'hidden', 1, E'5 -1\n-3 4 3 90 -4', '2 4'),
    ('01K000000000000000000004H2', 'two-sum', 'hidden', 2, E'6 100\n15 25 35 65 80 10', '2 3'),
    ('01K000000000000000000004E1', 'two-sum', 'edge', 1, E'2 6\n3 3', '0 1'),
    ('01K000000000000000000004E2', 'two-sum', 'edge', 2, E'4 -2000000000\n1000000000 -1000000000 5 -1000000000', '1 3'),
    ('01K000000000000000000005S1', 'longest-consecutive-sequence', 'sample', 1, E'6\n100 4 200 1 3 2', '4'),
    ('01K000000000000000000005S2', 'longest-consecutive-sequence', 'sample', 2, E'10\n0 3 7 2 5 8 4 6 0 1', '9'),
    ('01K000000000000000000005H1', 'longest-consecutive-sequence', 'hidden', 1, E'8\n-2 -1 0 1 1 2 5 6', '5'),
    ('01K000000000000000000005H2', 'longest-consecutive-sequence', 'hidden', 2, E'5\n10 30 20 50 40', '1'),
    ('01K000000000000000000005E1', 'longest-consecutive-sequence', 'edge', 1, '0', '0'),
    ('01K000000000000000000005E2', 'longest-consecutive-sequence', 'edge', 2, E'4\n-1000000000 -1000000000 -1000000000 -1000000000', '1'),
    ('01K000000000000000000006S1', 'move-zeroes', 'sample', 1, E'5\n0 1 0 3 12', '1 3 12 0 0'),
    ('01K000000000000000000006S2', 'move-zeroes', 'sample', 2, E'1\n0', '0'),
    ('01K000000000000000000006H1', 'move-zeroes', 'hidden', 1, E'7\n0 0 -5 2 0 8 -1', '-5 2 8 -1 0 0 0'),
    ('01K000000000000000000006H2', 'move-zeroes', 'hidden', 2, E'4\n4 2 -1 9', '4 2 -1 9'),
    ('01K000000000000000000006E1', 'move-zeroes', 'edge', 1, E'5\n0 0 0 0 0', '0 0 0 0 0'),
    ('01K000000000000000000006E2', 'move-zeroes', 'edge', 2, E'4\n1000000000 0 -1000000000 0', '1000000000 -1000000000 0 0'),
    ('01K000000000000000000007S1', 'container-with-most-water', 'sample', 1, E'9\n1 8 6 2 5 4 8 3 7', '49'),
    ('01K000000000000000000007S2', 'container-with-most-water', 'sample', 2, E'2\n1 1', '1'),
    ('01K000000000000000000007H1', 'container-with-most-water', 'hidden', 1, E'6\n4 3 2 1 4 2', '16'),
    ('01K000000000000000000007H2', 'container-with-most-water', 'hidden', 2, E'7\n2 3 10 5 7 8 9', '36'),
    ('01K000000000000000000007E1', 'container-with-most-water', 'edge', 1, E'5\n0 0 5 0 0', '0'),
    ('01K000000000000000000007E2', 'container-with-most-water', 'edge', 2, E'3\n1000000000 1 1000000000', '2000000000'),
    ('01K000000000000000000008S1', 'trapping-rain-water', 'sample', 1, E'12\n0 1 0 2 1 0 1 3 2 1 2 1\n', '6'),
    ('01K000000000000000000008S2', 'trapping-rain-water', 'sample', 2, E'6\n4 2 0 3 2 5\n', '9'),
    ('01K000000000000000000008H1', 'trapping-rain-water', 'hidden', 1, E'9\n3 0 2 0 4 1 2 0 3\n', '13'),
    ('01K000000000000000000008H2', 'trapping-rain-water', 'hidden', 2, E'11\n1 2 5 3 4 2 6 1 3 2 4\n', '12'),
    ('01K000000000000000000008E1', 'trapping-rain-water', 'edge', 1, E'1\n5\n', '0'),
    ('01K000000000000000000008E2', 'trapping-rain-water', 'edge', 2, E'5\n1000000000 0 0 0 1000000000\n', '3000000000'),
    ('01K000000000000000000009S1', 'longest-substring-without-repeating', 'sample', 1, E'abcabcbb\n', '3'),
    ('01K000000000000000000009S2', 'longest-substring-without-repeating', 'sample', 2, E'bbbbb\n', '1'),
    ('01K000000000000000000009H1', 'longest-substring-without-repeating', 'hidden', 1, E'pwwkew\n', '3'),
    ('01K000000000000000000009H2', 'longest-substring-without-repeating', 'hidden', 2, E'aA1!bB2@aA1!cC3#dD4$\n', '16'),
    ('01K000000000000000000009E1', 'longest-substring-without-repeating', 'edge', 1, E'z\n', '1'),
    ('01K000000000000000000009E2', 'longest-substring-without-repeating', 'edge', 2, E'!"#$%&''()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\n', '94'),
    ('01K000000000000000000010S1', 'subarray-sum-equals-k', 'sample', 1, E'3 2\n1 1 1\n', '2'),
    ('01K000000000000000000010S2', 'subarray-sum-equals-k', 'sample', 2, E'3 3\n1 2 3\n', '2'),
    ('01K000000000000000000010H1', 'subarray-sum-equals-k', 'hidden', 1, E'6 0\n1 -1 0 1 -1 0\n', '11'),
    ('01K000000000000000000010H2', 'subarray-sum-equals-k', 'hidden', 2, E'5 3000000000\n1000000000 1000000000 1000000000 -1000000000 1000000000\n', '2'),
    ('01K000000000000000000010E1', 'subarray-sum-equals-k', 'edge', 1, E'1 -1000000000\n-1000000000\n', '1'),
    ('01K000000000000000000010E2', 'subarray-sum-equals-k', 'edge', 2, E'5 0\n0 0 0 0 0\n', '15'),
    ('01K000000000000000000011S1', 'sliding-window-maximum', 'sample', 1, E'8 3\n1 3 -1 -3 5 3 6 7\n', '3 3 5 5 6 7'),
    ('01K000000000000000000011S2', 'sliding-window-maximum', 'sample', 2, E'1 1\n1\n', '1'),
    ('01K000000000000000000011H1', 'sliding-window-maximum', 'hidden', 1, E'7 3\n9 8 7 6 -1 -2 -5\n', '9 8 7 6 -1'),
    ('01K000000000000000000011H2', 'sliding-window-maximum', 'hidden', 2, E'8 4\n4 4 2 4 1 5 5 3\n', '4 4 5 5 5'),
    ('01K000000000000000000011E1', 'sliding-window-maximum', 'edge', 1, E'5 1\n-1000000000 0 1000000000 -5 42\n', '-1000000000 0 1000000000 -5 42'),
    ('01K000000000000000000011E2', 'sliding-window-maximum', 'edge', 2, E'5 5\n-10 -20 -3 -50 -7\n', '-3'),
    ('01K000000000000000000012S1', 'maximum-subarray', 'sample', 1, E'9\n-2 1 -3 4 -1 2 1 -5 4\n', '6'),
    ('01K000000000000000000012S2', 'maximum-subarray', 'sample', 2, E'5\n5 4 -1 7 8\n', '23'),
    ('01K000000000000000000012H1', 'maximum-subarray', 'hidden', 1, E'8\n3 -2 5 -1 4 -10 6 2\n', '9'),
    ('01K000000000000000000012H2', 'maximum-subarray', 'hidden', 2, E'4\n1000000000 1000000000 -1 1000000000\n', '2999999999'),
    ('01K000000000000000000012E1', 'maximum-subarray', 'edge', 1, E'1\n-1000000000\n', '-1000000000'),
    ('01K000000000000000000012E2', 'maximum-subarray', 'edge', 2, E'5\n-8 -3 -6 -2 -5\n', '-2'),
    ('01K000000000000000000013S1', 'merge-intervals', 'sample', 1, E'4\n1 3\n2 6\n8 10\n15 18\n', E'1 6\n8 10\n15 18'),
    ('01K000000000000000000013S2', 'merge-intervals', 'sample', 2, E'2\n1 4\n4 5\n', '1 5'),
    ('01K000000000000000000013H1', 'merge-intervals', 'hidden', 1, E'5\n5 7\n1 10\n2 3\n12 15\n10 12\n', '1 15'),
    ('01K000000000000000000013H2', 'merge-intervals', 'hidden', 2, E'6\n-10 -5\n-8 -8\n0 2\n-6 -1\n5 9\n5 9\n', E'-10 -1\n0 2\n5 9'),
    ('01K000000000000000000013E1', 'merge-intervals', 'edge', 1, E'1\n0 0\n', '0 0'),
    ('01K000000000000000000013E2', 'merge-intervals', 'edge', 2, E'3\n1000000000 1000000000\n0 5\n-1000000000 -999999999\n', E'-1000000000 -999999999\n0 5\n1000000000 1000000000'),
    ('01K000000000000000000014S1', 'product-of-array-except-self', 'sample', 1, E'4\n1 2 3 4\n', '24 12 8 6'),
    ('01K000000000000000000014S2', 'product-of-array-except-self', 'sample', 2, E'5\n-1 1 0 -3 3\n', '0 0 9 0 0'),
    ('01K000000000000000000014H1', 'product-of-array-except-self', 'hidden', 1, E'4\n0 2 0 5\n', '0 0 0 0'),
    ('01K000000000000000000014H2', 'product-of-array-except-self', 'hidden', 2, E'5\n-100000 200000 -3 4 5\n', '-12000000 6000000 -400000000000 300000000000 240000000000'),
    ('01K000000000000000000014E1', 'product-of-array-except-self', 'edge', 1, E'2\n-7 13\n', '13 -7'),
    ('01K000000000000000000014E2', 'product-of-array-except-self', 'edge', 2, E'3\n1000000000 1000000000 2\n', '2000000000 2000000000 1000000000000000000'),
    ('01K000000000000000000015S1', 'search-in-rotated-sorted-array', 'sample', 1, E'7 0\n4 5 6 7 0 1 2', '4'),
    ('01K000000000000000000015S2', 'search-in-rotated-sorted-array', 'sample', 2, E'7 3\n4 5 6 7 0 1 2', '-1'),
    ('01K000000000000000000015H1', 'search-in-rotated-sorted-array', 'hidden', 1, E'8 15\n-10 -3 0 5 9 12 15 20', '6'),
    ('01K000000000000000000015H2', 'search-in-rotated-sorted-array', 'hidden', 2, E'6 10\n8 9 10 1 3 5', '2'),
    ('01K000000000000000000015E1', 'search-in-rotated-sorted-array', 'edge', 1, E'1 0\n1', '-1'),
    ('01K000000000000000000015E2', 'search-in-rotated-sorted-array', 'edge', 2, E'2 -1000000000\n1000000000 -1000000000', '1'),
    ('01K000000000000000000016S1', 'find-minimum-in-rotated-sorted-array', 'sample', 1, E'5\n3 4 5 1 2', '1'),
    ('01K000000000000000000016S2', 'find-minimum-in-rotated-sorted-array', 'sample', 2, E'7\n4 5 6 7 0 1 2', '0'),
    ('01K000000000000000000016H1', 'find-minimum-in-rotated-sorted-array', 'hidden', 1, E'5\n11 13 15 17 19', '11'),
    ('01K000000000000000000016H2', 'find-minimum-in-rotated-sorted-array', 'hidden', 2, E'6\n-5 -2 0 3 7 -10', '-10'),
    ('01K000000000000000000016E1', 'find-minimum-in-rotated-sorted-array', 'edge', 1, E'1\n-1000000000', '-1000000000'),
    ('01K000000000000000000016E2', 'find-minimum-in-rotated-sorted-array', 'edge', 2, E'2\n1000000000 -999999999', '-999999999'),
    ('01K000000000000000000017S1', 'valid-parentheses', 'sample', 1, '()[]{}', 'YES'),
    ('01K000000000000000000017S2', 'valid-parentheses', 'sample', 2, '([)]', 'NO'),
    ('01K000000000000000000017H1', 'valid-parentheses', 'hidden', 1, '{[()()]()}', 'YES'),
    ('01K000000000000000000017H2', 'valid-parentheses', 'hidden', 2, '((({{[]}})', 'NO'),
    ('01K000000000000000000017E1', 'valid-parentheses', 'edge', 1, '[', 'NO'),
    ('01K000000000000000000017E2', 'valid-parentheses', 'edge', 2, ')(', 'NO'),
    ('01K000000000000000000018S1', 'daily-temperatures', 'sample', 1, E'8\n73 74 75 71 69 72 76 73', '1 1 4 2 1 1 0 0'),
    ('01K000000000000000000018S2', 'daily-temperatures', 'sample', 2, E'4\n30 40 50 60', '1 1 1 0'),
    ('01K000000000000000000018H1', 'daily-temperatures', 'hidden', 1, E'6\n50 50 50 40 40 51', '5 4 3 2 1 0'),
    ('01K000000000000000000018H2', 'daily-temperatures', 'hidden', 2, E'7\n80 70 75 65 75 85 80', '5 1 3 1 1 0 0'),
    ('01K000000000000000000018E1', 'daily-temperatures', 'edge', 1, E'1\n100', '0'),
    ('01K000000000000000000018E2', 'daily-temperatures', 'edge', 2, E'5\n90 80 70 70 60', '0 0 0 0 0'),
    ('01K000000000000000000019S1', 'largest-rectangle-in-histogram', 'sample', 1, E'6\n2 1 5 6 2 3', '10'),
    ('01K000000000000000000019S2', 'largest-rectangle-in-histogram', 'sample', 2, E'2\n2 4', '4'),
    ('01K000000000000000000019H1', 'largest-rectangle-in-histogram', 'hidden', 1, E'7\n1 3 5 7 5 3 1', '15'),
    ('01K000000000000000000019H2', 'largest-rectangle-in-histogram', 'hidden', 2, E'8\n6 2 5 0 4 5 1 6', '8'),
    ('01K000000000000000000019E1', 'largest-rectangle-in-histogram', 'edge', 1, E'4\n0 0 0 0', '0'),
    ('01K000000000000000000019E2', 'largest-rectangle-in-histogram', 'edge', 2, E'3\n1000000000 1000000000 1000000000', '3000000000'),
    ('01K000000000000000000020S1', 'kth-largest-element', 'sample', 1, E'6 2\n3 2 1 5 6 4', '5'),
    ('01K000000000000000000020S2', 'kth-largest-element', 'sample', 2, E'9 4\n3 2 3 1 2 4 5 5 6', '4'),
    ('01K000000000000000000020H1', 'kth-largest-element', 'hidden', 1, E'7 5\n-1 -5 0 -1 3 3 -2', '-1'),
    ('01K000000000000000000020H2', 'kth-largest-element', 'hidden', 2, E'5 5\n10 20 30 40 50', '10'),
    ('01K000000000000000000020E1', 'kth-largest-element', 'edge', 1, E'1 1\n-1000000000', '-1000000000'),
    ('01K000000000000000000020E2', 'kth-largest-element', 'edge', 2, E'5 3\n1000000000 1000000000 1000000000 1000000000 1000000000', '1000000000'),
    ('01K000000000000000000021S1', 'jump-game-ii', 'sample', 1, E'5\n2 3 1 1 4', '2'),
    ('01K000000000000000000021S2', 'jump-game-ii', 'sample', 2, E'5\n2 3 0 1 4', '2'),
    ('01K000000000000000000021H1', 'jump-game-ii', 'hidden', 1, E'8\n2 4 1 2 0 2 1 0', '3'),
    ('01K000000000000000000021H2', 'jump-game-ii', 'hidden', 2, E'6\n1 1 1 1 1 0', '5'),
    ('01K000000000000000000021E1', 'jump-game-ii', 'edge', 1, E'1\n0', '0'),
    ('01K000000000000000000021E2', 'jump-game-ii', 'edge', 2, E'4\n10 0 0 0', '1'),
    ('01K000000000000000000022S1', 'house-robber', 'sample', 1, E'4\n1 2 3 1', '4'),
    ('01K000000000000000000022S2', 'house-robber', 'sample', 2, E'5\n2 7 9 3 1', '12'),
    ('01K000000000000000000022H1', 'house-robber', 'hidden', 1, E'8\n4 1 1 9 1 1 8 2', '21'),
    ('01K000000000000000000022H2', 'house-robber', 'hidden', 2, E'6\n10 5 1 5 10 5', '21'),
    ('01K000000000000000000022E1', 'house-robber', 'edge', 1, E'1\n0', '0'),
    ('01K000000000000000000022E2', 'house-robber', 'edge', 2, E'5\n1000000000 1000000000 1000000000 1000000000 1000000000', '3000000000'),
    ('01K000000000000000000023S1', 'coin-change', 'sample', 1, E'3 11\n1 2 5', '3'),
    ('01K000000000000000000023S2', 'coin-change', 'sample', 2, E'1 3\n2', '-1'),
    ('01K000000000000000000023H1', 'coin-change', 'hidden', 1, E'3 6\n1 3 4', '2'),
    ('01K000000000000000000023H2', 'coin-change', 'hidden', 2, E'4 27\n2 5 7 10', '3'),
    ('01K000000000000000000023E1', 'coin-change', 'edge', 1, E'3 0\n1 2 5', '0'),
    ('01K000000000000000000023E2', 'coin-change', 'edge', 2, E'2 5\n6 10', '-1'),
    ('01K000000000000000000024S1', 'longest-increasing-subsequence', 'sample', 1, E'8\n10 9 2 5 3 7 101 18', '4'),
    ('01K000000000000000000024S2', 'longest-increasing-subsequence', 'sample', 2, E'6\n0 1 0 3 2 3', '4'),
    ('01K000000000000000000024H1', 'longest-increasing-subsequence', 'hidden', 1, E'9\n-5 -2 -2 0 -1 3 2 5 4', '5'),
    ('01K000000000000000000024H2', 'longest-increasing-subsequence', 'hidden', 2, E'10\n3 10 2 1 20 4 5 6 7 8', '6'),
    ('01K000000000000000000024E1', 'longest-increasing-subsequence', 'edge', 1, E'5\n7 7 7 7 7', '1'),
    ('01K000000000000000000024E2', 'longest-increasing-subsequence', 'edge', 2, E'6\n1000000000 5 0 -3 -100 -1000000000', '1'),
    ('01K000000000000000000025S1', 'edit-distance', 'sample', 1, E'horse\nros', '3'),
    ('01K000000000000000000025S2', 'edit-distance', 'sample', 2, E'intention\nexecution', '5'),
    ('01K000000000000000000025H1', 'edit-distance', 'hidden', 1, E'algorithm\naltruistic', '6'),
    ('01K000000000000000000025H2', 'edit-distance', 'hidden', 2, E'saturday\nsunday', '3'),
    ('01K000000000000000000025E1', 'edit-distance', 'edge', 1, E'a\na', '0'),
    ('01K000000000000000000025E2', 'edit-distance', 'edge', 2, E'aaaa\nbbbbbbb', '7'),
    ('01K000000000000000000026S1', 'longest-common-subsequence', 'sample', 1, E'abcde\nace', '3'),
    ('01K000000000000000000026S2', 'longest-common-subsequence', 'sample', 2, E'abc\ndef', '0'),
    ('01K000000000000000000026H1', 'longest-common-subsequence', 'hidden', 1, E'abcbdab\nbdcaba', '4'),
    ('01K000000000000000000026H2', 'longest-common-subsequence', 'hidden', 2, E'aggtab\ngxtxayb', '4'),
    ('01K000000000000000000026E1', 'longest-common-subsequence', 'edge', 1, E'z\nz', '1'),
    ('01K000000000000000000026E2', 'longest-common-subsequence', 'edge', 2, E'aaaaaa\nbaabaa', '4'),
    ('01K000000000000000000027S1', 'number-of-islands', 'sample', 1, E'4 5\n11110\n11010\n11000\n00000', '1'),
    ('01K000000000000000000027S2', 'number-of-islands', 'sample', 2, E'4 5\n11000\n11000\n00100\n00011', '3'),
    ('01K000000000000000000027H1', 'number-of-islands', 'hidden', 1, E'5 5\n11111\n10001\n10101\n10001\n11111', '2'),
    ('01K000000000000000000027H2', 'number-of-islands', 'hidden', 2, E'3 6\n101010\n010101\n101010', '9'),
    ('01K000000000000000000027E1', 'number-of-islands', 'edge', 1, E'1 1\n0', '0'),
    ('01K000000000000000000027E2', 'number-of-islands', 'edge', 2, E'1 5\n11111', '1'),
    ('01K000000000000000000028S1', 'course-schedule', 'sample', 1, E'2 1\n1 0', 'YES'),
    ('01K000000000000000000028S2', 'course-schedule', 'sample', 2, E'2 2\n1 0\n0 1', 'NO'),
    ('01K000000000000000000028H1', 'course-schedule', 'hidden', 1, E'5 5\n1 0\n2 0\n3 1\n3 2\n4 3', 'YES'),
    ('01K000000000000000000028H2', 'course-schedule', 'hidden', 2, E'5 4\n1 0\n3 2\n4 3\n2 4', 'NO'),
    ('01K000000000000000000028E1', 'course-schedule', 'edge', 1, '4 0', 'YES'),
    ('01K000000000000000000028E2', 'course-schedule', 'edge', 2, E'3 1\n2 2', 'NO'),
    ('01K000000000000000000029S1', 'reverse-linked-list', 'sample', 1, E'5\n1 2 3 4 5', '5 4 3 2 1'),
    ('01K000000000000000000029S2', 'reverse-linked-list', 'sample', 2, E'2\n1 2', '2 1'),
    ('01K000000000000000000029H1', 'reverse-linked-list', 'hidden', 1, E'5\n-5 0 5 10 -10', '-10 10 5 0 -5'),
    ('01K000000000000000000029E1', 'reverse-linked-list', 'edge', 1, '0', ''),
    ('01K000000000000000000029E2', 'reverse-linked-list', 'edge', 2, E'1\n42', '42')
) AS tc(id, slug, kind, ordinal, input, expected)
JOIN seed_problems seed ON seed.slug = tc.slug
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
JOIN problem_version v ON v.id = seed.version_id AND v.problem_id = p.id
WHERE p.status = 'staging' AND p.current_version_id IS NULL
ON CONFLICT DO NOTHING;

UPDATE problem p
SET current_version_id = v.id, status = 'published'
FROM seed_problems seed
JOIN problem_version v ON v.id = seed.version_id AND v.problem_id = seed.id
WHERE p.id = seed.id AND p.slug = seed.slug AND p.status = 'staging' AND p.current_version_id IS NULL;

INSERT INTO reference_solution (id, problem_version_id, kind, lang, code, approved)
SELECT rs.id, v.id, rs.kind, rs.lang, rs.code, true
FROM (VALUES
    ('01K000000000000000000001RG', 'range-sum-queries', 'optimal', 'go', $go_ref$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n, q int
	if _, err := fmt.Fscan(in, &n, &q); err != nil {
		return
	}
	pref := make([]int64, n+1)
	for i := 1; i <= n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		pref[i] = pref[i-1] + x
	}
	for range q {
		var l, r int
		fmt.Fscan(in, &l, &r)
		fmt.Fprintln(out, pref[r+1]-pref[l])
	}
}$go_ref$),
    ('01K000000000000000000001RP', 'range-sum-queries', 'optimal', 'python', $py_ref$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, q = data[0], data[1]
    pref = [0] * (n + 1)
    for i in range(n):
        pref[i + 1] = pref[i] + data[2 + i]
    out = []
    idx = 2 + n
    for _ in range(q):
        l, r = data[idx], data[idx + 1]
        out.append(str(pref[r + 1] - pref[l]))
        idx += 2
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()$py_ref$)
) AS rs(id, slug, kind, lang, code)
JOIN seed_problems seed ON seed.slug = rs.slug
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
JOIN problem_version v ON v.id = seed.version_id AND v.problem_id = p.id
WHERE p.current_version_id = v.id
ON CONFLICT (problem_version_id, kind, lang) DO NOTHING;

COMMIT;
