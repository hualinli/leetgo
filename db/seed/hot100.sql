-- Complete Hot 100 Dual-Mode (ACM + Core Function) Problem Bank.
-- Idempotent import (preserves existing problems by slug; safe to run alongside db/seed/problems.sql).
-- Run with: psql "$DATABASE_SOURCE" -v ON_ERROR_STOP=1 -f db/seed/hot100.sql
BEGIN;

CREATE TEMP TABLE hot100_seed (
    id char(26) PRIMARY KEY,
    version_id char(26) NOT NULL,
    slug text NOT NULL,
    title text NOT NULL,
    difficulty smallint NOT NULL,
    tags jsonb NOT NULL,
    time_limit_ms integer NOT NULL,
    memory_limit_kb integer NOT NULL,
    statement_md text NOT NULL,
    templates jsonb NOT NULL,
    drivers jsonb NOT NULL
) ON COMMIT DROP;

INSERT INTO hot100_seed VALUES
    ('01H10000000000000000000001', '01H10000000000000000010001', $sl$two-sum$sl$, $ti$两数之和$ti$, 1, $tg$["哈希表", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $a$ 和一个整数目标值 $\text{target}$，请你在数组中找出和为目标值 $\text{target}$ 的两个不同下标 $i$ 和 $j$（$0 \le i < j < n$），使得 $a_i + a_j = \text{target}$。

若存在多组满足条件的下标对，约定输出 $i$ 最小的一组（若 $i$ 相同，则取 $j$ 最小的一组）；若不存在任何满足条件的下标对，输出 `-1`。

## 输入格式

第一行包含两个整数 $n$ 和 $\text{target}$，以空格分隔。

若 $n > 0$，第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间以空格分隔。

## 输出格式

若存在满足条件的下标对，输出一行两个整数 $i$ 和 $j$（$0 \le i < j < n$），以单个空格分隔；否则输出 `-1`。

## 数据范围

- $0 \le n \le 10^5$
- $-10^{15} \le a_i, \text{target} \le 10^{15}$

## 提示

- 在 **ACM 模式**下，按输入格式读取 $n$、$\text{target}$ 与数组元素，输出两个 $0$-based 下标或 `-1`。
- 在 **核心代码模式**下，请实现 `twoSum(nums, target)` 返回包含两个升序下标的列表/切片；若无解请返回空列表（或 `nil`），判题驱动会自动将其格式化为 `-1`。
- 两个元素之和可能超出 $32$ 位有符号整数范围，请使用 $64$ 位整数（如 Go 中的 `int64`）进行计算。$st$,
     $tp${"python": "class Solution:\n    def twoSum(self, nums: list[int], target: int) -> list[int]:\n        pass\n", "go": "func twoSum(nums []int64, target int64) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 n 和 target 两个整数\")\n    n, target = int(tokens[0]), int(tokens[1])\n    if n < 0 or len(tokens) != 2 + n:\n        raise ValueError(f\"期望 {2 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"twoSum\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 twoSum 方法\")\n    ans = method(nums, target)\n    if ans is None:\n        return \"-1\"\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是整数列表\")\n    if len(ans) == 0:\n        return \"-1\"\n    if len(ans) != 2:\n        raise ValueError(\"返回值必须是空列表或包含两个下标的列表\")\n    a, b = sorted([int(ans[0]), int(ans[1])])\n    return f\"{a} {b}\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 n 和 target 两个整数\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\ttarget, err := strconv.ParseInt(fields[1], 10, 64)\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 target 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int64, n)\n\tfor i := 0; i < n; i++ {\n\t\tnums[i], err = strconv.ParseInt(fields[2+i], 10, 64)\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := twoSum(nums, target)\n\tif len(ans) == 0 {\n\t\treturn \"-1\", nil\n\t}\n\tif len(ans) != 2 {\n\t\treturn \"\", fmt.Errorf(\"返回值必须是空切片或长度为 2 的下标切片\")\n\t}\n\tout := []int{ans[0], ans[1]}\n\tsort.Ints(out)\n\treturn fmt.Sprintf(\"%d %d\", out[0], out[1]), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000002', '01H10000000000000000010002', $sl$group-anagrams$sl$, $ti$字母异位词分组$ti$, 2, $tg$["哈希表", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定 $n$ 个仅包含小写英文字母的非空字符串，请你将其中的**字母异位词**分到同一组，并按规范顺序输出所有分组。

字母异位词指由相同字母重新排列形成的字符串（每个字母出现次数完全相同）。

## 输入格式

第一行包含一个整数 $n$，表示字符串数量。

若 $n > 0$，第二行包含 $n$ 个由小写英文字母组成的字符串，相邻字符串之间以空格分隔。

## 输出格式

若 $n = 0$，输出一行 `EMPTY`。

否则输出若干行，每行表示一个字母异位词分组：
- 组内字符串按字典序升序排列，相邻字符串之间以单个空格分隔；
- 各组之间按每组第一个字符串的字典序升序排列。

## 数据范围

- $0 \le n \le 10^4$
- $1 \le |s_i| \le 100$，$s_i$ 仅由小写英文字母 `'a'`–`'z'` 组成

## 提示

- 在 **ACM 模式**下，需要将每组内部及各组之间按题目规定的字典序排序后输出。
- 在 **核心代码模式**下，你只需实现 `groupAnagrams(strs)` 返回分组结果，判题驱动会自动按组内字典序及组首串字典序完成规范化排序（若返回空列表则输出 `EMPTY`）。$st$,
     $tp${"python": "class Solution:\n    def groupAnagrams(self, strs: list[str]) -> list[list[str]]:\n        pass\n", "go": "func groupAnagrams(strs []string) [][]string {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含整数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    strs = tokens[1:]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"groupAnagrams\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 groupAnagrams 方法\")\n    ans = method(strs)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是二维字符串列表\")\n    if len(ans) == 0:\n        return \"EMPTY\"\n    groups = []\n    for g in ans:\n        if not isinstance(g, (list, tuple)) or len(g) == 0:\n            raise ValueError(\"每个分组必须是非空字符串列表\")\n        groups.append(sorted(str(s) for s in g))\n    groups.sort(key=lambda g: (g[0], g))\n    return \"\\n\".join(\" \".join(g) for g in groups)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tstrs := make([]string, n)\n\tcopy(strs, fields[1:])\n\tans := groupAnagrams(strs)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tgroups := make([][]string, len(ans))\n\tfor i, g := range ans {\n\t\tif len(g) == 0 {\n\t\t\treturn \"\", fmt.Errorf(\"每个分组必须是非空字符串切片\")\n\t\t}\n\t\tcp := make([]string, len(g))\n\t\tcopy(cp, g)\n\t\tsort.Strings(cp)\n\t\tgroups[i] = cp\n\t}\n\tsort.Slice(groups, func(i, j int) bool {\n\t\tif groups[i][0] != groups[j][0] {\n\t\t\treturn groups[i][0] < groups[j][0]\n\t\t}\n\t\treturn strings.Join(groups[i], \" \") < strings.Join(groups[j], \" \")\n\t})\n\tlines := make([]string, len(groups))\n\tfor i, g := range groups {\n\t\tlines[i] = strings.Join(g, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000003', '01H10000000000000000010003', $sl$longest-consecutive-sequence$sl$, $ti$最长连续序列$ti$, 2, $tg$["哈希表", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个未排序的整数数组 $a$，请你找出数字连续的最长序列（不要求序列元素在原数组中连续）的长度。

请你设计并实现时间复杂度为 $O(n)$ 的算法解决此问题。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

若 $n > 0$，第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间以空格分隔。

## 输出格式

输出一个整数，表示数字连续的最长序列的长度；若 $n = 0$，输出 `0`。

## 数据范围

- $0 \le n \le 10^5$
- $-10^9 \le a_i \le 10^9$

## 提示

- 数组中可能包含重复元素与负数，连续序列中相同数字只计一次长度。
- 要求 $O(n)$ 时间复杂度，直接排序为 $O(n \log n)$，建议使用哈希集合仅从序列起点向上扩展。$st$,
     $tp${"python": "class Solution:\n    def longestConsecutive(self, nums: list[int]) -> int:\n        pass\n", "go": "func longestConsecutive(nums []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含整数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"longestConsecutive\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 longestConsecutive 方法\")\n    ans = method(nums)\n    return str(int(ans))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(longestConsecutive(nums)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000004', '01H10000000000000000010004', $sl$move-zeroes$sl$, $ti$移动零$ti$, 1, $tg$["双指针", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $a$，请你将数组中所有的 `0` 移动到数组末尾，同时保持所有非零元素的相对顺序不变。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间以空格分隔。

## 输出格式

输出一行，包含移动后的 $n$ 个整数，相邻整数之间以单个空格分隔。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le a_i \le 10^9$

## 提示

- 在 **ACM 模式**下，按格式读入并输出调整后的数组即可（可原地双指针覆盖，末尾补 `0`）。
- 在 **核心代码模式**下，请在 `moveZeroes(nums)` 中原地修改 `nums`，无需返回值；建议采用快慢双指针实现 $O(n)$ 时间、$O(1)$ 额外空间。$st$,
     $tp${"python": "class Solution:\n    def moveZeroes(self, nums: list[int]) -> None:\n        # 原地修改 nums，无需返回\n        pass\n", "go": "// 原地修改 nums，无需返回\nfunc moveZeroes(nums []int) {\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含整数 n\")\n    n = int(tokens[0])\n    if n < 1 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"moveZeroes\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 moveZeroes 方法\")\n    method(nums)\n    return \" \".join(str(x) for x in nums)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tmoveZeroes(nums)\n\tout := make([]string, n)\n\tfor i, v := range nums {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000005', '01H10000000000000000010005', $sl$container-with-most-water$sl$, $ti$盛最多水的容器$ti$, 2, $tg$["双指针", "贪心"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的非负整数数组 $h$，其中第 $i$ 条垂线的两个端点分别是 $(i, 0)$ 和 $(i, h_i)$（$0 \le i < n$）。

找出其中的两条垂线，使得它们与 $x$ 轴共同构成的容器可以容纳最多的水，并输出容器可以储存的最大水量。注意容器不能倾斜。

## 输入格式

第一行包含一个整数 $n$，表示垂线数量。

第二行包含 $n$ 个非负整数 $h_0, h_1, \dots, h_{n-1}$，相邻整数之间以空格分隔。

## 输出格式

输出一个整数，表示可以储存的最大水量。

## 数据范围

- $2 \le n \le 10^5$
- $0 \le h_i \le 10^9$

## 提示

- 盛水量公式为 $(j - i) \times \min(h_i, h_j)$，结果可能超过 $32$ 位有符号整数范围，请使用 $64$ 位整数（如 Go 中的 `int64`）保存面积与答案。$st$,
     $tp${"python": "class Solution:\n    def maxArea(self, height: list[int]) -> int:\n        pass\n", "go": "func maxArea(height []int) int64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含整数 n\")\n    n = int(tokens[0])\n    if n < 2 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    height = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"maxArea\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 maxArea 方法\")\n    return str(int(method(height)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 2 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\theight := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\theight[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 height[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.FormatInt(maxArea(height), 10), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000006', '01H10000000000000000010006', $sl$three-sum$sl$, $ti$三数之和$ti$, 2, $tg$["双指针", "排序"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $a$，请你找出所有满足 $i \ne j$、$i \ne k$、$j \ne k$ 且 $a_i + a_j + a_k = 0$ 的**不重复**三元组 $(x, y, z)$。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

若 $n > 0$，第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间以空格分隔。

## 输出格式

若不存在满足条件的三元组，输出一行 `EMPTY`。

否则输出若干行，每行包含 $3$ 个整数（以单个空格分隔），满足：
- 每个三元组内部按升序排列（$x \le y \le z$）；
- 不包含重复的三元组；
- 所有三元组整体按字典序升序排列。

## 数据范围

- $0 \le n \le 3000$
- $-10^9 \le a_i \le 10^9$

## 提示

- 三数之和可能超出 $32$ 位有符号整数范围，建议使用 $64$ 位整数进行加法判断。
- 在 **核心代码模式**下，只需返回所有不重复的三元组（空集返回空列表/`nil`），判题驱动会对每个三元组排序、去重并按字典序排序后对比。$st$,
     $tp${"python": "class Solution:\n    def threeSum(self, nums: list[int]) -> list[list[int]]:\n        pass\n", "go": "func threeSum(nums []int) [][]int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含整数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"threeSum\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 threeSum 方法\")\n    ans = method(nums)\n    if ans is None:\n        return \"EMPTY\"\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是二维整数列表\")\n    uniq = set()\n    for t in ans:\n        if not isinstance(t, (list, tuple)) or len(t) != 3:\n            raise ValueError(\"每个三元组必须恰好包含 3 个整数\")\n        uniq.add(tuple(sorted(int(x) for x in t)))\n    if not uniq:\n        return \"EMPTY\"\n    ordered = sorted(uniq)\n    return \"\\n\".join(f\"{a} {b} {c}\" for a, b, c in ordered)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := threeSum(nums)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tseen := make(map[[3]int]struct{}, len(ans))\n\ttriplets := make([][3]int, 0, len(ans))\n\tfor _, t := range ans {\n\t\tif len(t) != 3 {\n\t\t\treturn \"\", fmt.Errorf(\"每个三元组必须恰好包含 3 个整数\")\n\t\t}\n\t\tcp := []int{t[0], t[1], t[2]}\n\t\tsort.Ints(cp)\n\t\tkey := [3]int{cp[0], cp[1], cp[2]}\n\t\tif _, ok := seen[key]; !ok {\n\t\t\tseen[key] = struct{}{}\n\t\t\ttriplets = append(triplets, key)\n\t\t}\n\t}\n\tif len(triplets) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tsort.Slice(triplets, func(i, j int) bool {\n\t\tif triplets[i][0] != triplets[j][0] {\n\t\t\treturn triplets[i][0] < triplets[j][0]\n\t\t}\n\t\tif triplets[i][1] != triplets[j][1] {\n\t\t\treturn triplets[i][1] < triplets[j][1]\n\t\t}\n\t\treturn triplets[i][2] < triplets[j][2]\n\t})\n\tlines := make([]string, len(triplets))\n\tfor i, t := range triplets {\n\t\tlines[i] = fmt.Sprintf(\"%d %d %d\", t[0], t[1], t[2])\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000007', '01H10000000000000000010007', $sl$trapping-rain-water$sl$, $ti$接雨水$ti$, 3, $tg$["双指针", "单调栈"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定 $n$ 个非负整数，表示每个宽度为 $1$ 的柱子的高度图，计算按此排列的柱子在下雨之后总共能接住多少单位的雨水。

## 输入格式

第一行包含一个整数 $n$，表示柱子的数量。

若 $n > 0$，第二行包含 $n$ 个非负整数 $h_0, h_1, \dots, h_{n-1}$，相邻整数之间以空格分隔。

## 输出格式

输出一个整数，表示能接住的雨水总量。

## 数据范围

- $0 \le n \le 2 \times 10^5$
- $0 \le h_i \le 10^9$

## 提示

- 雨水总量可能超过 $32$ 位有符号整数范围，请使用 $64$ 位整数（如 Go 中的 `int64`）累计并输出结果。$st$,
     $tp${"python": "class Solution:\n    def trap(self, height: list[int]) -> int:\n        pass\n", "go": "func trap(height []int) int64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含整数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    height = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"trap\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 trap 方法\")\n    return str(int(method(height)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\theight := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\theight[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 height[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.FormatInt(trap(height), 10), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000008', '01H10000000000000000010008', $sl$longest-substring-without-repeating$sl$, $ti$无重复字符的最长子串$ti$, 2, $tg$["滑动窗口", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个非空字符串 $s$，请你找出其中不含有重复字符的**最长连续子串**的长度。

## 输入格式

输入仅一行，包含一个非空的可见 ASCII 字符串 $s$，字符串中不包含任何空白字符（空格、制表符或换行符）。

## 输出格式

输出一个整数，表示不含重复字符的最长连续子串的长度。

## 数据范围

- $1 \le |s| \le 10^5$
- $s$ 仅由可见非空白 ASCII 字符（ASCII 码 $33$ 至 $126$）组成

## 提示

- 在 **ACM 模式**下，注意直接读取非空白字符串 token（如去除末尾换行），不要错误截取字符。
- 字符集覆盖全部可见 ASCII 字符（包含大小写字母、数字与标点符号），开数组记录最近出现位置时应覆盖至少 $128$ 个 ASCII 码位。$st$,
     $tp${"python": "class Solution:\n    def lengthOfLongestSubstring(self, s: str) -> int:\n        pass\n", "go": "func lengthOfLongestSubstring(s string) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 1:\n        raise ValueError(\"输入必须恰好包含一个非空可见字符串\")\n    s = tokens[0]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"lengthOfLongestSubstring\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 lengthOfLongestSubstring 方法\")\n    return str(int(method(s)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 1 {\n\t\treturn \"\", fmt.Errorf(\"输入必须恰好包含一个非空可见字符串\")\n\t}\n\treturn strconv.Itoa(lengthOfLongestSubstring(fields[0])), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000009', '01H10000000000000000010009', $sl$find-all-anagrams-in-a-string$sl$, $ti$找到字符串中所有字母异位词$ti$, 2, $tg$["滑动窗口", "哈希表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定两个仅包含小写英文字母的字符串 $s$ 和 $p$，请你找出 $s$ 中所有是 $p$ 的**字母异位词**的连续子串，并输出这些子串的起始 $0$-based 下标。

字母异位词指字母种类与各字母出现次数完全相同、仅排列顺序可能不同的字符串。

## 输入格式

第一行包含字符串 $s$。

第二行包含模式串 $p$。

## 输出格式

按升序输出一行全部满足条件的起始 $0$-based 下标，相邻下标之间以单个空格分隔；若不存在任何匹配子串，输出 `EMPTY`。

## 数据范围

- $1 \le |s|, |p| \le 10^5$
- $s$ 和 $p$ 均仅由小写英文字母 `'a'`–`'z'` 组成

## 提示

- 当 $|s| < |p|$ 或无任何匹配时，注意输出 `EMPTY`（在核心代码模式下返回空列表/`nil`，驱动会自动输出 `EMPTY`）。
- 窗口长度固定为 $|p|$，滑动时只需增减两端各一个字符的计数，可在 $O(|s|)$ 时间内完成。$st$,
     $tp${"python": "class Solution:\n    def findAnagrams(self, s: str, p: str) -> list[int]:\n        pass\n", "go": "func findAnagrams(s string, p string) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 2:\n        raise ValueError(\"输入必须包含字符串 s 和 p\")\n    s, p = tokens[0], tokens[1]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"findAnagrams\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 findAnagrams 方法\")\n    ans = method(s, p)\n    if ans is None:\n        return \"EMPTY\"\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是整数列表\")\n    if len(ans) == 0:\n        return \"EMPTY\"\n    out = sorted(int(x) for x in ans)\n    return \" \".join(str(x) for x in out)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 2 {\n\t\treturn \"\", fmt.Errorf(\"输入必须包含字符串 s 和 p\")\n\t}\n\tans := findAnagrams(fields[0], fields[1])\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tcp := make([]int, len(ans))\n\tcopy(cp, ans)\n\tsort.Ints(cp)\n\tout := make([]string, len(cp))\n\tfor i, v := range cp {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000010', '01H10000000000000000010010', $sl$subarray-sum-equals-k$sl$, $ti$和为 K 的子数组$ti$, 2, $tg$["前缀和", "哈希表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $a$ 和一个整数 $k$，请你统计并返回该数组中元素和等于 $k$ 的**非空连续子数组**的个数。

## 输入格式

第一行包含两个整数 $n$ 和 $k$，以空格分隔。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间以空格分隔。

## 输出格式

输出一个整数，表示元素和等于 $k$ 的非空连续子数组数量。

## 数据范围

- $1 \le n \le 2 \times 10^5$
- $-10^9 \le a_i \le 10^9$
- $-10^{15} \le k \le 10^{15}$

## 提示

- 数组中可能包含负数与 `0`，因此不能使用普通同向双指针，应结合前缀和与哈希表统计。
- 前缀和及满足条件的子数组个数均可能超过 $32$ 位有符号整数范围，请使用 $64$ 位整数（如 Go 中的 `int64`）。$st$,
     $tp${"python": "class Solution:\n    def subarraySum(self, nums: list[int], k: int) -> int:\n        pass\n", "go": "func subarraySum(nums []int, k int64) int64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 n 和 k\")\n    n, k = int(tokens[0]), int(tokens[1])\n    if n < 1 or len(tokens) != 2 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"subarraySum\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 subarraySum 方法\")\n    return str(int(method(nums, k)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n 和 k\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tk, err := strconv.ParseInt(fields[1], 10, 64)\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 k 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tnums[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.FormatInt(subarraySum(nums, k), 10), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000011', '01H10000000000000000010011', $sl$sliding-window-maximum$sl$, $ti$滑动窗口最大值$ti$, 3, $tg$["单调队列", "滑动窗口"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $nums$ 和一个大小为 $k$ 的滑动窗口。滑动窗口从数组最左侧开始，每次向右移动一位，直到抵达数组最右侧。

你每次只能看到滑动窗口内的 $k$ 个数字。请你依次求出并输出每个滑动窗口中的最大值。

## 输入格式

第一行包含两个整数 $n$ 和 $k$，分别表示数组长度和滑动窗口大小。

第二行包含 $n$ 个整数 $nums[0], nums[1], \dots, nums[n-1]$，相邻整数之间用空格分隔。

## 输出格式

输出一行，包含 $n - k + 1$ 个整数，依次表示每个滑动窗口中的最大值，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le k \le n \le 10^5$
- $-10^9 \le nums[i] \le 10^9$

## 提示

可以使用双端队列维护一个元素值单调递减的下标序列（单调队列），使每个元素至多入队和出队各一次，在 $O(n)$ 时间内求解。$st$,
     $tp${"python": "class Solution:\n    def maxSlidingWindow(self, nums: list[int], k: int) -> list[int]:\n        pass\n", "go": "func maxSlidingWindow(nums []int, k int) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 n 和 k 两个整数\")\n    n, k = int(tokens[0]), int(tokens[1])\n    if n < 1 or k < 1 or k > n:\n        raise ValueError(f\"非法参数 n={n}, k={k}\")\n    if len(tokens) != 2 + n:\n        raise ValueError(f\"期望 {2 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"maxSlidingWindow\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 maxSlidingWindow 方法\")\n    ans = method(nums, k)\n    expected_len = n - k + 1\n    if not isinstance(ans, (list, tuple)) or len(ans) != expected_len:\n        raise ValueError(f\"返回值必须是长度为 {expected_len} 的整数列表\")\n    return \" \".join(str(int(v)) for v in ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 n 和 k 两个整数\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tk, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 k 失败: %w\", err)\n\t}\n\tif n < 1 || k < 1 || k > n || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入参数或元素数量与 n=%d, k=%d 不匹配\", n, k)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := maxSlidingWindow(nums, k)\n\texpectedLen := n - k + 1\n\tif len(ans) != expectedLen {\n\t\treturn \"\", fmt.Errorf(\"返回值长度应为 %d，实际为 %d\", expectedLen, len(ans))\n\t}\n\tout := make([]string, expectedLen)\n\tfor i, v := range ans {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000012', '01H10000000000000000010012', $sl$minimum-window-substring$sl$, $ti$最小覆盖子串$ti$, 3, $tg$["滑动窗口", "哈希表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定两个仅包含英文字母的字符串 $s$ 和 $t$，请你找出 $s$ 中涵盖 $t$ 所有字符（包括每个字符出现的次数）的最短连续子串。

如果 $s$ 中不存在涵盖 $t$ 所有字符的子串，则输出 `EMPTY`（函数模式下请返回空字符串 `""`）。若存在多个长度相同的最短覆盖子串，强制约定输出起始下标最小的那个。

## 输入格式

第一行包含一个字符串 $s$。

第二行包含一个字符串 $t$。

## 输出格式

输出一行，表示满足条件且起始下标最小的最短覆盖子串；若不存在，则输出 `EMPTY`。

## 数据范围

- $1 \le |s|, |t| \le 10^5$
- $s$ 和 $t$ 仅由大小写英文字母组成，且区分大小写

## 提示

使用左右指针维护滑动窗口，统计窗口内各字符频次与需求频次的匹配数，可在 $O(|s| + |t|)$ 时间内完成；当遇到同样长度的更优解时保留先出现的起始位置即可。$st$,
     $tp${"python": "class Solution:\n    def minWindow(self, s: str, t: str) -> str:\n        pass\n", "go": "func minWindow(s string, t string) string {\n\treturn \"\"\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 2:\n        raise ValueError(f\"期望输入 2 个字符串 s 和 t，实际收到 {len(tokens)} 个\")\n    s, t = tokens[0], tokens[1]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"minWindow\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 minWindow 方法\")\n    ans = method(s, t)\n    if not isinstance(ans, str):\n        raise ValueError(\"返回值必须是字符串\")\n    return \"EMPTY\" if ans == \"\" else ans\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 2 {\n\t\treturn \"\", fmt.Errorf(\"期望输入 2 个字符串 s 和 t，实际收到 %d 个\", len(fields))\n\t}\n\tans := minWindow(fields[0], fields[1])\n\tif ans == \"\" {\n\t\treturn \"EMPTY\", nil\n\t}\n\treturn ans, nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000013', '01H10000000000000000010013', $sl$maximum-subarray$sl$, $ti$最大子数组和$ti$, 2, $tg$["数组", "动态规划"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $nums$，请你找出一个具有最大和的连续非空子数组（子数组至少包含一个元素），返回其最大和。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $nums[0], nums[1], \dots, nums[n-1]$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示最大连续非空子数组和。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le nums[i] \le 10^9$

## 提示

最大子数组和可能超出 $32$ 位有符号整数范围，请使用 $64$ 位整数进行计算与存储；可使用 Kadane 算法在 $O(n)$ 时间、$O(1)$ 额外空间内完成。$st$,
     $tp${"python": "class Solution:\n    def maxSubArray(self, nums: list[int]) -> int:\n        pass\n", "go": "func maxSubArray(nums []int64) int64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if n < 1 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"maxSubArray\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 maxSubArray 方法\")\n    ans = method(nums)\n    return str(int(ans))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int64, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.ParseInt(fields[1+i], 10, 64)\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := maxSubArray(nums)\n\treturn strconv.FormatInt(ans, 10), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000014', '01H10000000000000000010014', $sl$merge-intervals$sl$, $ti$合并区间$ti$, 2, $tg$["数组", "排序"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定 $n$ 个闭区间 $[l_i, r_i]$，请你合并所有存在重叠（包括端点相接，如 $[1, 4]$ 与 $[4, 5]$）的区间，并按左端点严格升序输出合并后的全部互不重叠区间。

## 输入格式

第一行包含一个整数 $n$，表示区间数量。

接下来 $n$ 行，每行包含两个整数 $l_i$ 和 $r_i$，表示一个闭区间 $[l_i, r_i]$。

## 输出格式

第一行输出一个整数 $m$，表示合并后的区间数量。

接下来 $m$ 行，按左端点升序每行输出两个整数 $l$ 和 $r$，中间用一个空格分隔。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le l_i \le r_i \le 10^9$

## 提示

先将所有区间按左端点升序（左端点相同时按右端点升序）排序，随后线性扫描即可合并所有重叠区间。$st$,
     $tp${"python": "class Solution:\n    def merge(self, intervals: list[list[int]]) -> list[list[int]]:\n        pass\n", "go": "func merge(intervals [][]int) [][]int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含区间数 n\")\n    n = int(tokens[0])\n    if n < 1 or len(tokens) != 1 + 2 * n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    intervals = [[int(tokens[1 + 2 * i]), int(tokens[2 + 2 * i])] for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"merge\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 merge 方法\")\n    ans = method(intervals)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是二维整数列表\")\n    lines = [str(len(ans))]\n    for item in ans:\n        if not isinstance(item, (list, tuple)) or len(item) != 2:\n            raise ValueError(\"每个区间必须包含两个整数\")\n        lines.append(f\"{int(item[0])} {int(item[1])}\")\n    return \"\\n\".join(lines)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含区间数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+2*n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tintervals := make([][]int, n)\n\tpos := 1\n\tfor i := range n {\n\t\tl, err := strconv.Atoi(fields[pos])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析左端点失败: %w\", err)\n\t\t}\n\t\tr, err := strconv.Atoi(fields[pos+1])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析右端点失败: %w\", err)\n\t\t}\n\t\tintervals[i] = []int{l, r}\n\t\tpos += 2\n\t}\n\tans := merge(intervals)\n\tlines := make([]string, 0, 1+len(ans))\n\tlines = append(lines, strconv.Itoa(len(ans)))\n\tfor _, iv := range ans {\n\t\tif len(iv) != 2 {\n\t\t\treturn \"\", fmt.Errorf(\"每个区间长度必须为 2\")\n\t\t}\n\t\tlines = append(lines, fmt.Sprintf(\"%d %d\", iv[0], iv[1]))\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000015', '01H10000000000000000010015', $sl$rotate-array$sl$, $ti$轮转数组$ti$, 2, $tg$["数组", "双指针"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $nums$，请你将数组中的元素向右轮转 $k$ 个位置，其中 $k$ 是非负整数（$k$ 可能大于或等于 $n$）。

例如，数组 $[1, 2, 3, 4, 5]$ 向右轮转 $2$ 步后变为 $[4, 5, 1, 2, 3]$。

## 输入格式

第一行包含两个整数 $n$ 和 $k$，分别表示数组长度和向右轮转的步数。

第二行包含 $n$ 个整数 $nums[0], nums[1], \dots, nums[n-1]$，相邻整数之间用空格分隔。

## 输出格式

输出一行 $n$ 个整数，表示向右轮转 $k$ 步后的数组，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le k \le 10^9$
- $-10^9 \le nums[i] \le 10^9$

## 提示

函数模式下请原地修改传入的 $nums$；可以使用三次数组翻转在 $O(n)$ 时间和 $O(1)$ 额外空间内完成轮转。$st$,
     $tp${"python": "class Solution:\n    def rotate(self, nums: list[int], k: int) -> None:\n        pass\n", "go": "func rotate(nums []int, k int) {\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 n 和 k 两个整数\")\n    n, k = int(tokens[0]), int(tokens[1])\n    if n < 1 or k < 0 or len(tokens) != 2 + n:\n        raise ValueError(f\"输入参数或元素数量与 n={n}, k={k} 不匹配\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"rotate\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 rotate 方法\")\n    method(nums, k)\n    if len(nums) != n:\n        raise ValueError(f\"原地修改后数组长度应为 {n}，实际为 {len(nums)}\")\n    return \" \".join(str(int(v)) for v in nums)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 n 和 k 两个整数\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tk, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 k 失败: %w\", err)\n\t}\n\tif n < 1 || k < 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入参数或元素数量与 n=%d, k=%d 不匹配\", n, k)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\trotate(nums, k)\n\tout := make([]string, n)\n\tfor i, v := range nums {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000016', '01H10000000000000000010016', $sl$product-of-array-except-self$sl$, $ti$除自身以外数组的乘积$ti$, 2, $tg$["数组", "前缀和"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $nums$，请你构造并输出一个长度为 $n$ 的数组 $answer$，其中 $answer[i]$ 等于 $nums$ 中除 $nums[i]$ 之外其余所有元素的乘积。

由于乘积可能很大，约定每个结果均对 $10^9 + 7$ 取**非负模**，即输出唯一满足：

$$
answer[i] \equiv \prod_{j \ne i} nums[j] \pmod{10^9 + 7}, \quad 0 \le answer[i] < 10^9 + 7
$$

的整数。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $nums[0], nums[1], \dots, nums[n-1]$，相邻整数之间用空格分隔。

## 输出格式

输出一行 $n$ 个整数 $answer[0], answer[1], \dots, answer[n-1]$，相邻整数之间用一个空格分隔。

## 数据范围

- $2 \le n \le 10^5$
- $-10^9 \le nums[i] \le 10^9$

## 提示

数组中可能包含 $0$ 和负数，请不要使用除法。利用前缀积和后缀积可在 $O(n)$ 时间内求解，且可将除返回数组外的额外空间复杂度控制在 $O(1)$；中间乘法请注意防止 $64$ 位溢出并保证取模结果非负。$st$,
     $tp${"python": "class Solution:\n    def productExceptSelf(self, nums: list[int]) -> list[int]:\n        pass\n", "go": "func productExceptSelf(nums []int) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if n < 2 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"productExceptSelf\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 productExceptSelf 方法\")\n    ans = method(nums)\n    if not isinstance(ans, (list, tuple)) or len(ans) != n:\n        raise ValueError(f\"返回值必须是长度为 {n} 的整数列表\")\n    return \" \".join(str(int(v)) for v in ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 2 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := productExceptSelf(nums)\n\tif len(ans) != n {\n\t\treturn \"\", fmt.Errorf(\"返回值长度应为 %d，实际为 %d\", n, len(ans))\n\t}\n\tout := make([]string, n)\n\tfor i, v := range ans {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000017', '01H10000000000000000010017', $sl$first-missing-positive$sl$, $ti$缺失的第一个正数$ti$, 3, $tg$["数组", "哈希表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个未排序的整数数组 $nums$，请你找出其中没有出现的最小的正整数（正整数从 $1$ 开始）。

请你实现时间复杂度为 $O(n)$ 并且只使用常数级别额外空间的算法解决此问题。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $nums[0], nums[1], \dots, nums[n-1]$，相邻整数之间用空格分隔。

## 输出格式

输出一个正整数，表示数组中没有出现的最小正整数。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le nums[i] \le 10^9$

## 提示

长度为 $n$ 的数组对应的答案一定落在 $[1, n + 1]$ 范围内，因此可以利用原数组下标本身作为哈希桶，将属于 $[1, n]$ 的数值 $x$ 放到下标 $x - 1$ 处。$st$,
     $tp${"python": "class Solution:\n    def firstMissingPositive(self, nums: list[int]) -> int:\n        pass\n", "go": "func firstMissingPositive(nums []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if n < 1 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"firstMissingPositive\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 firstMissingPositive 方法\")\n    ans = method(nums)\n    return str(int(ans))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(firstMissingPositive(nums)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000018', '01H10000000000000000010018', $sl$set-matrix-zeroes$sl$, $ti$矩阵置零$ti$, 2, $tg$["矩阵", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个 $m \times n$ 的整数矩阵 $matrix$。如果矩阵中某个元素为 $0$，则将其所在整行和整列的所有元素都设为 $0$。请你输出置零后的最终矩阵。

请尽量使用原地算法（额外空间复杂度为 $O(1)$）完成。

## 输入格式

第一行包含两个整数 $m$ 和 $n$，分别表示矩阵的行数和列数。

接下来 $m$ 行，每行包含 $n$ 个整数，表示矩阵 $matrix$ 各行的元素，相邻整数之间用空格分隔。

## 输出格式

输出共 $m$ 行，每行包含 $n$ 个整数，表示置零后的最终矩阵，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le m, n \le 200$
- $-10^9 \le matrix[i][j] \le 10^9$

## 提示

函数模式下请原地修改传入的 $matrix$；可用矩阵的第一行和第一列来标记其余行列是否需要置零，并单独用两个布尔变量记录第一行和第一列原本是否含 $0$。$st$,
     $tp${"python": "class Solution:\n    def setZeroes(self, matrix: list[list[int]]) -> None:\n        pass\n", "go": "func setZeroes(matrix [][]int) {\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 m 和 n\")\n    m, n = int(tokens[0]), int(tokens[1])\n    if m < 1 or n < 1 or len(tokens) != 2 + m * n:\n        raise ValueError(f\"输入数量与 m={m}, n={n} 不匹配\")\n    matrix = []\n    pos = 2\n    for _ in range(m):\n        matrix.append([int(tokens[pos + j]) for j in range(n)])\n        pos += n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"setZeroes\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 setZeroes 方法\")\n    method(matrix)\n    if len(matrix) != m or any(len(row) != n for row in matrix):\n        raise ValueError(\"原地修改不得改变矩阵维度\")\n    return \"\\n\".join(\" \".join(str(int(v)) for v in row) for row in matrix)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 m 和 n\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif m < 1 || n < 1 || len(fields) != 2+m*n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 m=%d, n=%d 不匹配\", m, n)\n\t}\n\tmatrix := make([][]int, m)\n\tpos := 2\n\tfor i := range m {\n\t\trow := make([]int, n)\n\t\tfor j := range n {\n\t\t\trow[j], err = strconv.Atoi(fields[pos])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析矩阵元素失败: %w\", err)\n\t\t\t}\n\t\t\tpos++\n\t\t}\n\t\tmatrix[i] = row\n\t}\n\tsetZeroes(matrix)\n\tlines := make([]string, m)\n\tfor i := range m {\n\t\tparts := make([]string, n)\n\t\tfor j := range n {\n\t\t\tparts[j] = strconv.Itoa(matrix[i][j])\n\t\t}\n\t\tlines[i] = strings.Join(parts, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000019', '01H10000000000000000010019', $sl$spiral-matrix$sl$, $ti$螺旋矩阵$ti$, 2, $tg$["矩阵", "模拟"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个 $m \times n$ 的整数矩阵 $matrix$，请你按照顺时针螺旋顺序（从左上角出发，先向右、再向下、再向左、再向上，逐层向内）输出矩阵中的所有元素。

## 输入格式

第一行包含两个整数 $m$ 和 $n$，分别表示矩阵的行数和列数。

接下来 $m$ 行，每行包含 $n$ 个整数，表示矩阵 $matrix$ 各行的元素，相邻整数之间用空格分隔。

## 输出格式

输出一行共 $m \times n$ 个整数，按顺时针螺旋顺序依次输出所有元素，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le m, n \le 200$
- $-10^9 \le matrix[i][j] \le 10^9$

## 提示

维护上下左右四个边界 `top`、`bottom`、`left`、`right`，按层模拟并及时收缩边界；注意在奇数行或奇数列退化到单行、单列时避免重复遍历。$st$,
     $tp${"python": "class Solution:\n    def spiralOrder(self, matrix: list[list[int]]) -> list[int]:\n        pass\n", "go": "func spiralOrder(matrix [][]int) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 m 和 n\")\n    m, n = int(tokens[0]), int(tokens[1])\n    if m < 1 or n < 1 or len(tokens) != 2 + m * n:\n        raise ValueError(f\"输入数量与 m={m}, n={n} 不匹配\")\n    matrix = []\n    pos = 2\n    for _ in range(m):\n        matrix.append([int(tokens[pos + j]) for j in range(n)])\n        pos += n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"spiralOrder\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 spiralOrder 方法\")\n    ans = method(matrix)\n    if not isinstance(ans, (list, tuple)) or len(ans) != m * n:\n        raise ValueError(f\"返回值必须是长度为 {m * n} 的整数列表\")\n    return \" \".join(str(int(v)) for v in ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 m 和 n\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif m < 1 || n < 1 || len(fields) != 2+m*n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 m=%d, n=%d 不匹配\", m, n)\n\t}\n\tmatrix := make([][]int, m)\n\tpos := 2\n\tfor i := range m {\n\t\trow := make([]int, n)\n\t\tfor j := range n {\n\t\t\trow[j], err = strconv.Atoi(fields[pos])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析矩阵元素失败: %w\", err)\n\t\t\t}\n\t\t\tpos++\n\t\t}\n\t\tmatrix[i] = row\n\t}\n\tans := spiralOrder(matrix)\n\tif len(ans) != m*n {\n\t\treturn \"\", fmt.Errorf(\"返回值长度应为 %d，实际为 %d\", m*n, len(ans))\n\t}\n\tout := make([]string, m*n)\n\tfor i, v := range ans {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000020', '01H10000000000000000010020', $sl$rotate-image$sl$, $ti$旋转图像$ti$, 2, $tg$["矩阵", "模拟"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个 $n \times n$ 的二维整数矩阵 $matrix$ 表示一幅图像，请你将其顺时针旋转 $90$ 度并输出旋转后的矩阵。

请原地完成旋转（仅使用 $O(1)$ 额外空间，不要另行分配完整的新矩阵）。

## 输入格式

第一行包含一个整数 $n$，表示方阵的阶数。

接下来 $n$ 行，每行包含 $n$ 个整数，表示矩阵 $matrix$ 各行的元素，相邻整数之间用空格分隔。

## 输出格式

输出共 $n$ 行，每行包含 $n$ 个整数，表示顺时针旋转 $90$ 度后的矩阵，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le n \le 200$
- $-10^9 \le matrix[i][j] \le 10^9$

## 提示

函数模式下请原地修改传入的 $matrix$；顺时针旋转 $90$ 度等价于“先按主对角线转置，再将每一行水平翻转”，整个过程无需任何额外矩阵空间。$st$,
     $tp${"python": "class Solution:\n    def rotate(self, matrix: list[list[int]]) -> None:\n        pass\n", "go": "func rotate(matrix [][]int) {\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含矩阵阶数 n\")\n    n = int(tokens[0])\n    if n < 1 or len(tokens) != 1 + n * n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    matrix = []\n    pos = 1\n    for _ in range(n):\n        matrix.append([int(tokens[pos + j]) for j in range(n)])\n        pos += n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"rotate\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 rotate 方法\")\n    method(matrix)\n    if len(matrix) != n or any(len(row) != n for row in matrix):\n        raise ValueError(\"原地修改不得改变矩阵维度\")\n    return \"\\n\".join(\" \".join(str(int(v)) for v in row) for row in matrix)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含矩阵阶数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+n*n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tmatrix := make([][]int, n)\n\tpos := 1\n\tfor i := range n {\n\t\trow := make([]int, n)\n\t\tfor j := range n {\n\t\t\trow[j], err = strconv.Atoi(fields[pos])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析矩阵元素失败: %w\", err)\n\t\t\t}\n\t\t\tpos++\n\t\t}\n\t\tmatrix[i] = row\n\t}\n\trotate(matrix)\n\tlines := make([]string, n)\n\tfor i := range n {\n\t\tparts := make([]string, n)\n\t\tfor j := range n {\n\t\t\tparts[j] = strconv.Itoa(matrix[i][j])\n\t\t}\n\t\tlines[i] = strings.Join(parts, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000021', '01H10000000000000000010021', $sl$search-a-2d-matrix-ii$sl$, $ti$搜索二维矩阵 II$ti$, 2, $tg$["矩阵", "二分查找"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

编写一个高效的算法来搜索 $m \times n$ 整数矩阵 $\text{matrix}$ 中的多个目标值 $\text{target}$。该矩阵具有以下特性：

- 每行的元素从左到右升序排列（允许相等）。
- 每列的元素从上到下升序排列（允许相等）。

给定 $q$ 次查询，每次查询判断目标值 $\text{target}$ 是否存在于矩阵中。

- 在 **ACM 模式**下，读取矩阵与 $q$ 个查询目标，逐行输出 `YES` 或 `NO`。
- 在 **核心代码模式**下，请实现 `searchMatrix(matrix, target)` 方法判断单个目标值是否存在，判题驱动会对每个查询调用一次该方法（请勿修改输入矩阵）。

## 输入格式

第一行包含三个整数 $m, n, q$，分别表示矩阵的行数、列数和查询次数。

接下来 $m$ 行，每行包含 $n$ 个用空格分隔的整数，表示矩阵 $\text{matrix}$。

最后一行包含 $q$ 个用空格分隔的整数，依次表示每次查询的目标值 $\text{target}$。

## 输出格式

输出共 $q$ 行，每行输出 `YES` 或 `NO`，表示对应查询的目标值是否存在于矩阵中。

## 数据范围

- $1 \le m, n \le 300$
- $1 \le q \le 10^4$
- $-10^9 \le \text{matrix}[i][j], \text{target} \le 10^9$
- 保证矩阵每行、每列均按非降序排列。

## 提示

- 从矩阵的右上角 $(0, n-1)$ 或左下角 $(m-1, 0)$ 出发，可以在 $O(m + n)$ 时间内完成单次搜索。
$st$,
     $tp${"python": "from typing import List\n\n\nclass Solution:\n    def searchMatrix(self, matrix: List[List[int]], target: int) -> bool:\n        pass\n", "go": "func searchMatrix(matrix [][]int, target int) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import List\n\nPRELUDE = {\"List\": List}\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 3:\n        raise ValueError(\"输入至少包含 m, n, q\")\n    m, n, q = int(tokens[0]), int(tokens[1]), int(tokens[2])\n    if len(tokens) != 3 + m * n + q:\n        raise ValueError(\"输入长度与 m, n, q 不匹配\")\n    idx = 3\n    matrix = []\n    for _ in range(m):\n        row = [int(tokens[idx + j]) for j in range(n)]\n        idx += n\n        matrix.append(row)\n    queries = [int(tokens[idx + j]) for j in range(q)]\n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    sol = solution_cls()\n    method = getattr(sol, \"searchMatrix\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 searchMatrix 方法\")\n\n    out = []\n    for target in queries:\n        out.append(\"YES\" if method(matrix, target) else \"NO\")\n    return \"\\n\".join(out)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 3 {\n\t\treturn \"\", fmt.Errorf(\"输入至少包含 m, n, q\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tq, err := strconv.Atoi(fields[2])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 q 失败: %w\", err)\n\t}\n\tif m <= 0 || n <= 0 || q <= 0 || len(fields) != 3+m*n+q {\n\t\treturn \"\", fmt.Errorf(\"输入长度与 m=%d, n=%d, q=%d 不匹配\", m, n, q)\n\t}\n\tidx := 3\n\tmatrix := make([][]int, m)\n\tfor i := 0; i < m; i++ {\n\t\trow := make([]int, n)\n\t\tfor j := 0; j < n; j++ {\n\t\t\tv, err := strconv.Atoi(fields[idx])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析矩阵元素失败: %w\", err)\n\t\t\t}\n\t\t\trow[j] = v\n\t\t\tidx++\n\t\t}\n\t\tmatrix[i] = row\n\t}\n\tout := make([]string, q)\n\tfor k := 0; k < q; k++ {\n\t\ttarget, err := strconv.Atoi(fields[idx+k])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析查询目标失败: %w\", err)\n\t\t}\n\t\tif searchMatrix(matrix, target) {\n\t\t\tout[k] = \"YES\"\n\t\t} else {\n\t\t\tout[k] = \"NO\"\n\t\t}\n\t}\n\treturn strings.Join(out, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000022', '01H10000000000000000010022', $sl$intersection-of-two-linked-lists$sl$, $ti$相交链表$ti$, 1, $tg$["链表", "双指针"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你两个单链表的头节点 `headA` 和 `headB`，请你找出并返回两个单链表相交的起始节点。如果两个链表不存在相交节点，返回空值。

题目数据保证整个链式结构中不存在环，且链表中节点值可能重复（相交判定基于节点引用/内存地址而非节点值）。

- 在 **ACM 模式**下，输入依次给出链表 A 独有前缀、链表 B 独有前缀与公共后缀，请构建显式链表并使用双指针模拟遍历，输出首个相交节点的值（不相交输出 `NONE`）。
- 在 **核心代码模式**下，判题环境已注入 `ListNode` 定义并按共享尾节点构好两张链表，你只需实现 `getIntersectionNode` 返回相交节点或空值。

## 输入格式

第一行包含三个非负整数 $\text{lenA}, \text{lenB}, \text{lenC}$，分别表示链表 A 独有前缀长度、链表 B 独有前缀长度以及两链表公共后缀长度。

随后依次给出 $\text{lenA}$ 个整数（若 $\text{lenA} > 0$）、$\text{lenB}$ 个整数（若 $\text{lenB} > 0$）以及 $\text{lenC}$ 个整数（若 $\text{lenC} > 0$）。当 $\text{lenC} > 0$ 时，两链表在公共后缀的第一个节点处相交。

## 输出格式

若两链表相交，输出一个整数表示首个相交节点的值；否则输出 `NONE`。

## 数据范围

- $0 \le \text{lenA}, \text{lenB}, \text{lenC} \le 10^4$
- $-10^9 \le \text{node.val} \le 10^9$

## 提示

- 双指针分别走完自身链表后切换到对方表头，两者走过的总步数相同，若有交点必在首个交点相遇，否则同时到达空指针。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def getIntersectionNode(self, headA: Optional[ListNode], headB: Optional[ListNode]) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc getIntersectionNode(headA, headB *ListNode) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build_segment(vals, tail=None):\n    dummy = ListNode(0)\n    cur = dummy\n    nodes = []\n    for v in vals:\n        node = ListNode(v)\n        cur.next = node\n        cur = node\n        nodes.append(node)\n    cur.next = tail\n    return dummy.next, nodes\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 3:\n        raise ValueError(\"输入第一行必须包含 lenA, lenB, lenC\")\n    len_a, len_b, len_c = int(tokens[0]), int(tokens[1]), int(tokens[2])\n    if len_a < 0 or len_b < 0 or len_c < 0 or len(tokens) != 3 + len_a + len_b + len_c:\n        raise ValueError(\"输入长度与 lenA, lenB, lenC 不匹配\")\n    idx = 3\n    vals_a = [int(tokens[idx + i]) for i in range(len_a)]\n    idx += len_a\n    vals_b = [int(tokens[idx + i]) for i in range(len_b)]\n    idx += len_b\n    vals_c = [int(tokens[idx + i]) for i in range(len_c)]\n\n    head_c, nodes_c = _build_segment(vals_c)\n    head_a, nodes_a = _build_segment(vals_a, head_c)\n    head_b, nodes_b = _build_segment(vals_b, head_c)\n    set_a = {id(n) for n in nodes_a + nodes_c}\n    set_b = {id(n) for n in nodes_b + nodes_c}\n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"getIntersectionNode\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 getIntersectionNode 方法\")\n\n    ans = method(head_a, head_b)\n    if ans is None:\n        return \"NONE\"\n    if id(ans) not in set_a or id(ans) not in set_b:\n        raise ValueError(\"返回的节点不是两条链表的公共节点\")\n    return str(ans.val)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildSeg(vals []int, tail *ListNode) (*ListNode, []*ListNode) {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tnodes := make([]*ListNode, 0, len(vals))\n\tfor _, v := range vals {\n\t\tn := &ListNode{Val: v}\n\t\tcur.Next = n\n\t\tcur = n\n\t\tnodes = append(nodes, n)\n\t}\n\tcur.Next = tail\n\treturn dummy.Next, nodes\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 3 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 lenA, lenB, lenC\")\n\t}\n\tlenA, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tlenB, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tlenC, err := strconv.Atoi(fields[2])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif lenA < 0 || lenB < 0 || lenC < 0 || len(fields) != 3+lenA+lenB+lenC {\n\t\treturn \"\", fmt.Errorf(\"输入长度与 lenA, lenB, lenC 不匹配\")\n\t}\n\tparseSlice := func(start, count int) ([]int, error) {\n\t\tres := make([]int, count)\n\t\tfor i := 0; i < count; i++ {\n\t\t\tv, err := strconv.Atoi(fields[start+i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, err\n\t\t\t}\n\t\t\tres[i] = v\n\t\t}\n\t\treturn res, nil\n\t}\n\tvalsA, err := parseSlice(3, lenA)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tvalsB, err := parseSlice(3+lenA, lenB)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tvalsC, err := parseSlice(3+lenA+lenB, lenC)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\n\theadC, nodesC := leetgoBuildSeg(valsC, nil)\n\theadA, nodesA := leetgoBuildSeg(valsA, headC)\n\theadB, nodesB := leetgoBuildSeg(valsB, headC)\n\n\tsetA := make(map[*ListNode]struct{}, len(nodesA)+len(nodesC))\n\tfor _, n := range nodesA {\n\t\tsetA[n] = struct{}{}\n\t}\n\tsetB := make(map[*ListNode]struct{}, len(nodesB)+len(nodesC))\n\tfor _, n := range nodesB {\n\t\tsetB[n] = struct{}{}\n\t}\n\tfor _, n := range nodesC {\n\t\tsetA[n] = struct{}{}\n\t\tsetB[n] = struct{}{}\n\t}\n\n\tans := getIntersectionNode(headA, headB)\n\tif ans == nil {\n\t\treturn \"NONE\", nil\n\t}\n\t_, okA := setA[ans]\n\t_, okB := setB[ans]\n\tif !okA || !okB {\n\t\treturn \"\", fmt.Errorf(\"返回的节点不是两条链表的公共节点\")\n\t}\n\treturn strconv.Itoa(ans.Val), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000023', '01H10000000000000000010023', $sl$reverse-linked-list$sl$, $ti$反转链表$ti$, 1, $tg$["链表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你单链表的头节点 `head`，请你反转链表，并返回反转后的链表。

- 在 **ACM 模式**下，按输入格式读取节点数与节点值并输出反转后的序列（空链表输出 `EMPTY`）。
- 在 **核心代码模式**下，判题环境已注入 `ListNode` 定义，你只需补全 `reverseList` 方法（环境会自动检测成环）。

## 输入格式

第一行包含一个整数 $n$，表示链表节点数。

若 $n > 0$，第二行包含 $n$ 个用空格分隔的整数，依次表示链表各节点的值；若 $n = 0$，则无第二行。

## 输出格式

输出一行：若 $n > 0$，输出反转后的 $n$ 个整数，相邻整数之间用一个空格分隔；若 $n = 0$，输出 `EMPTY`。

## 数据范围

- $0 \le n \le 10^4$
- $-10^9 \le \text{node.val} \le 10^9$

## 提示

- 迭代法仅需三个指针 `prev`、`cur`、`nxt` 原地修改 `next` 指向，空间复杂度为 $O(1)$。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def reverseList(self, head: Optional[ListNode]) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc reverseList(head *ListNode) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\n\ndef _dump(head):\n    if head is None:\n        return \"EMPTY\"\n    out = []\n    seen = set()\n    cur = head\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"检测到链表成环\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.next\n    return \" \".join(out)\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含节点数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    values = [int(tokens[1 + i]) for i in range(n)]\n    head = _build(values)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"reverseList\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 reverseList 方法\")\n    return _dump(method(head))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoDumpList(head *ListNode) (string, error) {\n\tif head == nil {\n\t\treturn \"EMPTY\", nil\n\t}\n\tout := []string{}\n\tseen := make(map[*ListNode]struct{})\n\tfor cur := head; cur != nil; cur = cur.Next {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"检测到链表成环\")\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含节点数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tvals := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tvals[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t}\n\t}\n\treturn leetgoDumpList(reverseList(leetgoBuildList(vals)))\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000024', '01H10000000000000000010024', $sl$palindrome-linked-list$sl$, $ti$回文链表$ti$, 1, $tg$["链表", "双指针"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个单链表的头节点 `head`，请你判断该链表是否为回文链表。如果是，返回 `true`；否则，返回 `false`。空链表和单节点链表均视为回文链表。

- 在 **ACM 模式**下，按输入格式读取节点数与节点值，输出 `true` 或 `false`。
- 在 **核心代码模式**下，判题环境已注入 `ListNode` 定义，你只需补全 `isPalindrome` 方法。

## 输入格式

第一行包含一个整数 $n$，表示链表节点数。

若 $n > 0$，第二行包含 $n$ 个用空格分隔的整数，依次表示链表各节点的值；若 $n = 0$，则无第二行。

## 输出格式

输出一行，`true` 表示该链表是回文链表，`false` 表示不是。

## 数据范围

- $0 \le n \le 10^4$
- $-10^9 \le \text{node.val} \le 10^9$

## 提示

- 可使用快慢指针定位中点，反转后半部分链表并逐一比较，从而达到 $O(n)$ 时间与 $O(1)$ 空间复杂度。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def isPalindrome(self, head: Optional[ListNode]) -> bool:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc isPalindrome(head *ListNode) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含节点数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    values = [int(tokens[1 + i]) for i in range(n)]\n    head = _build(values)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"isPalindrome\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 isPalindrome 方法\")\n    return \"true\" if method(head) else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含节点数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tvals := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tvals[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\tif isPalindrome(leetgoBuildList(vals)) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000025', '01H10000000000000000010025', $sl$linked-list-cycle$sl$, $ti$环形链表$ti$, 1, $tg$["链表", "双指针"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个链表的头节点 `head`，判断链表中是否有环。

如果链表中有某个节点可以通过连续跟踪 `next` 指针再次到达，则链表中存在环。在输入描述中，`pos` 表示链表尾节点连接到的位置（0-based 下标）；如果 `pos` 为 `-1`，则链表中不存在环。

- 在 **ACM 模式**下，请根据 `n`、`pos` 和节点值构造显式单链表节点与环边，并使用快慢指针或哈希表判定是否存在环。
- 在 **核心代码模式**下，判题环境已构造好带环（或无环）的 `ListNode` 链表，你只需实现 `hasCycle` 方法。

## 输入格式

第一行包含两个整数 $n$ 和 $\text{pos}$，分别表示链表节点数和尾节点指向的 0-based 下标（无环时 $\text{pos} = -1$；当 $n = 0$ 时 $\text{pos} = -1$）。

若 $n > 0$，第二行包含 $n$ 个用空格分隔的整数，依次表示链表各节点的值；若 $n = 0$，则无第二行。

## 输出格式

输出一行，若链表存在环输出 `true`，否则输出 `false`。

## 数据范围

- $0 \le n \le 10^4$
- $-1 \le \text{pos} < n$（$n = 0$ 时 $\text{pos} = -1$）
- $-10^9 \le \text{node.val} \le 10^9$

## 提示

- 使用快慢指针（Floyd 判圈算法）：慢指针每次走 $1$ 步，快指针每次走 $2$ 步；若存在环，快慢指针必然在环内相遇。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def hasCycle(self, head: Optional[ListNode]) -> bool:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc hasCycle(head *ListNode) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build_cycle(values, pos):\n    if not values:\n        return None\n    nodes = [ListNode(v) for v in values]\n    for i in range(len(nodes) - 1):\n        nodes[i].next = nodes[i + 1]\n    if 0 <= pos < len(nodes):\n        nodes[-1].next = nodes[pos]\n    return nodes[0]\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 n 和 pos\")\n    n, pos = int(tokens[0]), int(tokens[1])\n    if n < 0 or len(tokens) != 2 + n:\n        raise ValueError(\"输入数量与 n 不匹配\")\n    if (n == 0 and pos != -1) or (n > 0 and not (-1 <= pos < n)):\n        raise ValueError(f\"非法 pos={pos}\")\n    values = [int(tokens[2 + i]) for i in range(n)]\n    head = _build_cycle(values, pos)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"hasCycle\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 hasCycle 方法\")\n    return \"true\" if method(head) else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildCycle(vals []int, pos int) *ListNode {\n\tif len(vals) == 0 {\n\t\treturn nil\n\t}\n\tnodes := make([]*ListNode, len(vals))\n\tfor i, v := range vals {\n\t\tnodes[i] = &ListNode{Val: v}\n\t}\n\tfor i := 0; i < len(nodes)-1; i++ {\n\t\tnodes[i].Next = nodes[i+1]\n\t}\n\tif pos >= 0 && pos < len(nodes) {\n\t\tnodes[len(nodes)-1].Next = nodes[pos]\n\t}\n\treturn nodes[0]\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n 和 pos\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tpos, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif n < 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tif (n == 0 && pos != -1) || (n > 0 && (pos < -1 || pos >= n)) {\n\t\treturn \"\", fmt.Errorf(\"非法 pos=%d\", pos)\n\t}\n\tvals := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tvals[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\tif hasCycle(leetgoBuildCycle(vals, pos)) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000026', '01H10000000000000000010026', $sl$linked-list-cycle-ii$sl$, $ti$环形链表 II$ti$, 2, $tg$["链表", "双指针"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个链表的头节点 `head`，返回链表开始入环的第一个节点。如果链表无环，则返回空值（在 ACM 模式下输出 `-1`）。

为了表示链表中的环，输入中使用整数 `pos` 来表示链表尾节点连接到链表中的位置（0-based 下标）。如果 `pos` 是 `-1`，则在该链表中没有环。不允许修改给定的链表结构。

- 在 **ACM 模式**下，构造显式单链表并找出入环节点的 0-based 下标（无环输出 `-1`）。
- 在 **核心代码模式**下，判题环境已构造好链表与环边，你只需实现 `detectCycle` 返回入环节点指针/引用（无环返回空值），判题驱动将自动映射为 0-based 下标。

## 输入格式

第一行包含两个整数 $n$ 和 $\text{pos}$，分别表示链表节点数与尾节点指向的 0-based 下标（无环时 $\text{pos} = -1$；当 $n = 0$ 时 $\text{pos} = -1$）。

若 $n > 0$，第二行包含 $n$ 个用空格分隔的整数，依次表示链表各节点的值；若 $n = 0$，则无第二行。

## 输出格式

输出一个整数：若存在环，输出入环节点的 0-based 下标；否则输出 `-1`。

## 数据范围

- $0 \le n \le 10^4$
- $-1 \le \text{pos} < n$（$n = 0$ 时 $\text{pos} = -1$）
- $-10^9 \le \text{node.val} \le 10^9$

## 提示

- 快慢指针首次相遇后，令另一指针从 `head` 出发与慢指针同步每次走 $1$ 步，两者再次相遇处即为环入口。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def detectCycle(self, head: Optional[ListNode]) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc detectCycle(head *ListNode) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build_cycle(values, pos):\n    if not values:\n        return None, {}\n    nodes = [ListNode(v) for v in values]\n    for i in range(len(nodes) - 1):\n        nodes[i].next = nodes[i + 1]\n    if 0 <= pos < len(nodes):\n        nodes[-1].next = nodes[pos]\n    idx_map = {id(node): i for i, node in enumerate(nodes)}\n    return nodes[0], idx_map\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 n 和 pos\")\n    n, pos = int(tokens[0]), int(tokens[1])\n    if n < 0 or len(tokens) != 2 + n:\n        raise ValueError(\"输入数量与 n 不匹配\")\n    if (n == 0 and pos != -1) or (n > 0 and not (-1 <= pos < n)):\n        raise ValueError(f\"非法 pos={pos}\")\n    values = [int(tokens[2 + i]) for i in range(n)]\n    head, idx_map = _build_cycle(values, pos)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"detectCycle\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 detectCycle 方法\")\n    ans = method(head)\n    if ans is None:\n        return \"-1\"\n    if id(ans) not in idx_map:\n        raise ValueError(\"返回的节点不属于原链表\")\n    return str(idx_map[id(ans)])\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildCycle(vals []int, pos int) (*ListNode, map[*ListNode]int) {\n\tidxMap := make(map[*ListNode]int, len(vals))\n\tif len(vals) == 0 {\n\t\treturn nil, idxMap\n\t}\n\tnodes := make([]*ListNode, len(vals))\n\tfor i, v := range vals {\n\t\tnodes[i] = &ListNode{Val: v}\n\t\tidxMap[nodes[i]] = i\n\t}\n\tfor i := 0; i < len(nodes)-1; i++ {\n\t\tnodes[i].Next = nodes[i+1]\n\t}\n\tif pos >= 0 && pos < len(nodes) {\n\t\tnodes[len(nodes)-1].Next = nodes[pos]\n\t}\n\treturn nodes[0], idxMap\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n 和 pos\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tpos, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif n < 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tif (n == 0 && pos != -1) || (n > 0 && (pos < -1 || pos >= n)) {\n\t\treturn \"\", fmt.Errorf(\"非法 pos=%d\", pos)\n\t}\n\tvals := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tvals[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\thead, idxMap := leetgoBuildCycle(vals, pos)\n\tans := detectCycle(head)\n\tif ans == nil {\n\t\treturn \"-1\", nil\n\t}\n\tidx, ok := idxMap[ans]\n\tif !ok {\n\t\treturn \"\", fmt.Errorf(\"返回的节点不属于原链表\")\n\t}\n\treturn strconv.Itoa(idx), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000027', '01H10000000000000000010027', $sl$merge-two-sorted-lists$sl$, $ti$合并两个有序链表$ti$, 1, $tg$["链表", "双指针"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

将两个升序单链表合并为一个新的 **升序** 链表并返回。新链表是通过拼接给定的两个链表的所有节点组成的。

- 在 **ACM 模式**下，按输入格式读取两条链表并输出合并后的有序序列（均为空时输出 `EMPTY`）。
- 在 **核心代码模式**下，判题环境已注入 `ListNode` 定义，你只需补全 `mergeTwoLists` 方法。

## 输入格式

第一行包含一个整数 $n_1$，表示第一条链表的节点数；若 $n_1 > 0$，紧接着一行包含 $n_1$ 个非降序排列的整数。

下一行包含一个整数 $n_2$，表示第二条链表的节点数；若 $n_2 > 0$，紧接着一行包含 $n_2$ 个非降序排列的整数。

## 输出格式

输出一行：若合并后非空，输出所有节点值（空格分隔）；若两条链表均为空（$n_1 = n_2 = 0$），输出 `EMPTY`。

## 数据范围

- $0 \le n_1, n_2 \le 10^4$
- $-10^9 \le \text{node.val} \le 10^9$
- 两条输入链表均保证按非降序排列。

## 提示

- 引入哑节点（dummy head）可以避免单独处理合并后表头的初始化分支。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def mergeTwoLists(self, list1: Optional[ListNode], list2: Optional[ListNode]) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\n\ndef _dump(head):\n    if head is None:\n        return \"EMPTY\"\n    out = []\n    seen = set()\n    cur = head\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"检测到链表成环\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.next\n    return \" \".join(out)\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"缺少 n1\")\n    n1 = int(tokens[0])\n    if n1 < 0 or len(tokens) < 1 + n1 + 1:\n        raise ValueError(\"输入长度不足\")\n    vals1 = [int(tokens[1 + i]) for i in range(n1)]\n    n2 = int(tokens[1 + n1])\n    if n2 < 0 or len(tokens) != 2 + n1 + n2:\n        raise ValueError(\"输入长度与 n1, n2 不匹配\")\n    vals2 = [int(tokens[2 + n1 + i]) for i in range(n2)]\n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"mergeTwoLists\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 mergeTwoLists 方法\")\n    return _dump(method(_build(vals1), _build(vals2)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoDumpList(head *ListNode) (string, error) {\n\tif head == nil {\n\t\treturn \"EMPTY\", nil\n\t}\n\tout := []string{}\n\tseen := make(map[*ListNode]struct{})\n\tfor cur := head; cur != nil; cur = cur.Next {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"检测到链表成环\")\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"缺少 n1\")\n\t}\n\tn1, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif n1 < 0 || len(fields) < 2+n1 {\n\t\treturn \"\", fmt.Errorf(\"输入长度不足\")\n\t}\n\tvals1 := make([]int, n1)\n\tfor i := 0; i < n1; i++ {\n\t\tvals1[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\tn2, err := strconv.Atoi(fields[1+n1])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif n2 < 0 || len(fields) != 2+n1+n2 {\n\t\treturn \"\", fmt.Errorf(\"输入长度与 n1, n2 不匹配\")\n\t}\n\tvals2 := make([]int, n2)\n\tfor i := 0; i < n2; i++ {\n\t\tvals2[i], err = strconv.Atoi(fields[2+n1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\treturn leetgoDumpList(mergeTwoLists(leetgoBuildList(vals1), leetgoBuildList(vals2)))\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000028', '01H10000000000000000010028', $sl$add-two-numbers$sl$, $ti$两数相加$ti$, 2, $tg$["链表", "数学"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你两个 **非空** 的单链表，表示两个非负整数。它们每位数字都是按照 **逆序** 的方式存储的，并且每个节点只能存储 **一位** 数字（$0 \sim 9$）。

请你将两个数相加，并以相同形式返回一个表示和的链表。你可以假设除了数字 $0$ 之外，这两个数都不会以 $0$ 开头。

- 在 **ACM 模式**下，按输入格式读取两串逆序数字，输出相加后的逆序各位数字。
- 在 **核心代码模式**下，判题环境已注入 `ListNode` 定义，你只需补全 `addTwoNumbers` 方法。

## 输入格式

第一行包含一个整数 $n_1$，表示第一个数的位数；第二行包含 $n_1$ 个用空格分隔的整数（范围 $0 \sim 9$），按从低位到高位的逆序给出。

第三行包含一个整数 $n_2$，表示第二个数的位数；第四行包含 $n_2$ 个用空格分隔的整数（范围 $0 \sim 9$），按从低位到高位的逆序给出。

## 输出格式

输出一行，包含相加结果的各位数字（按从低位到高位的逆序，相邻数字用空格分隔）。

## 数据范围

- $1 \le n_1, n_2 \le 100$
- $0 \le \text{node.val} \le 9$
- 保证除数字 $0$ 外无前导零。

## 提示

- 数字位数可达 $100$ 位，超出 64 位整型表示范围，切勿转为整数再相加，应当逐位模拟加法与进位。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def addTwoNumbers(self, l1: Optional[ListNode], l2: Optional[ListNode]) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\n\ndef _dump(head):\n    if head is None:\n        return \"EMPTY\"\n    out = []\n    seen = set()\n    cur = head\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"检测到链表成环\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.next\n    return \" \".join(out)\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"缺少 n1\")\n    n1 = int(tokens[0])\n    if n1 <= 0 or len(tokens) < 2 + n1:\n        raise ValueError(\"输入长度不足\")\n    vals1 = [int(tokens[1 + i]) for i in range(n1)]\n    n2 = int(tokens[1 + n1])\n    if n2 <= 0 or len(tokens) != 2 + n1 + n2:\n        raise ValueError(\"输入长度与 n1, n2 不匹配\")\n    vals2 = [int(tokens[2 + n1 + i]) for i in range(n2)]\n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"addTwoNumbers\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 addTwoNumbers 方法\")\n    return _dump(method(_build(vals1), _build(vals2)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoDumpList(head *ListNode) (string, error) {\n\tif head == nil {\n\t\treturn \"EMPTY\", nil\n\t}\n\tout := []string{}\n\tseen := make(map[*ListNode]struct{})\n\tfor cur := head; cur != nil; cur = cur.Next {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"检测到链表成环\")\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"缺少 n1\")\n\t}\n\tn1, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif n1 <= 0 || len(fields) < 2+n1 {\n\t\treturn \"\", fmt.Errorf(\"输入长度不足\")\n\t}\n\tvals1 := make([]int, n1)\n\tfor i := 0; i < n1; i++ {\n\t\tvals1[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\tn2, err := strconv.Atoi(fields[1+n1])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif n2 <= 0 || len(fields) != 2+n1+n2 {\n\t\treturn \"\", fmt.Errorf(\"输入长度与 n1, n2 不匹配\")\n\t}\n\tvals2 := make([]int, n2)\n\tfor i := 0; i < n2; i++ {\n\t\tvals2[i], err = strconv.Atoi(fields[2+n1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\treturn leetgoDumpList(addTwoNumbers(leetgoBuildList(vals1), leetgoBuildList(vals2)))\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000029', '01H10000000000000000010029', $sl$remove-nth-node-from-end-of-list$sl$, $ti$删除链表的倒数第 N 个结点$ti$, 2, $tg$["链表", "双指针"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个单链表，删除链表的倒数第 $k$ 个结点，并且返回链表的头节点。

- 在 **ACM 模式**下，按输入格式读取链表长度 $\text{len}$、$k$ 与各节点值，输出删除后的序列（为空时输出 `EMPTY`）。
- 在 **核心代码模式**下，判题环境已注入 `ListNode` 定义，你只需补全 `removeNthFromEnd(head, n)` 方法（其中参数 `n` 即对应 $k$）。

## 输入格式

第一行包含两个整数 $\text{len}$ 和 $k$，分别表示链表节点数和要删除的倒数位置（1-based）。

第二行包含 $\text{len}$ 个用空格分隔的整数，依次表示链表各节点的值。

## 输出格式

输出一行：若删除后链表非空，输出剩余节点值（空格分隔）；若删除后为空链表，输出 `EMPTY`。

## 数据范围

- $1 \le \text{len} \le 10^4$
- $1 \le k \le \text{len}$
- $-10^9 \le \text{node.val} \le 10^9$

## 提示

- 在头节点前增加哑节点 `dummy`，并使用间距为 $k + 1$ 的快慢双指针，即可在一趟扫描内精准定位待删除节点的前驱。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def removeNthFromEnd(self, head: Optional[ListNode], n: int) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc removeNthFromEnd(head *ListNode, n int) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\n\ndef _dump(head):\n    if head is None:\n        return \"EMPTY\"\n    out = []\n    seen = set()\n    cur = head\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"检测到链表成环\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.next\n    return \" \".join(out)\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 len 和 k\")\n    length, k = int(tokens[0]), int(tokens[1])\n    if length <= 0 or k < 1 or k > length or len(tokens) != 2 + length:\n        raise ValueError(\"输入数量与 len/k 不匹配\")\n    values = [int(tokens[2 + i]) for i in range(length)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"removeNthFromEnd\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 removeNthFromEnd 方法\")\n    return _dump(method(_build(values), k))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoDumpList(head *ListNode) (string, error) {\n\tif head == nil {\n\t\treturn \"EMPTY\", nil\n\t}\n\tout := []string{}\n\tseen := make(map[*ListNode]struct{})\n\tfor cur := head; cur != nil; cur = cur.Next {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"检测到链表成环\")\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 len 和 k\")\n\t}\n\tlength, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tk, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif length <= 0 || k < 1 || k > length || len(fields) != 2+length {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 len/k 不匹配\")\n\t}\n\tvals := make([]int, length)\n\tfor i := 0; i < length; i++ {\n\t\tvals[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\treturn leetgoDumpList(removeNthFromEnd(leetgoBuildList(vals), k))\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000030', '01H10000000000000000010030', $sl$swap-nodes-in-pairs$sl$, $ti$两两交换链表中的节点$ti$, 2, $tg$["链表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个单链表，两两交换其中相邻的节点，并返回交换后链表的头节点。你必须在不修改节点内部的值的情况下完成本题（即只能进行节点指针交换）。

- 在 **ACM 模式**下，按输入格式读取节点数与节点值，输出交换后的链表序列（空链表输出 `EMPTY`）。
- 在 **核心代码模式**下，判题环境已注入 `ListNode` 定义，你只需补全 `swapPairs` 方法（环境会自动检测成环）。

## 输入格式

第一行包含一个整数 $n$，表示链表节点数。

若 $n > 0$，第二行包含 $n$ 个用空格分隔的整数，依次表示链表各节点的值；若 $n = 0$，则无第二行。

## 输出格式

输出一行：若 $n > 0$，输出两两交换后的 $n$ 个整数（相邻整数用空格分隔）；若 $n = 0$，输出 `EMPTY`。

## 数据范围

- $0 \le n \le 10^4$
- $-10^9 \le \text{node.val} \le 10^9$

## 提示

- 使用哑节点 `dummy` 与前驱指针 `prev`，每次检查 `prev.next` 和 `prev.next.next` 是否同时存在，并按顺序重连三条边即可。
$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def swapPairs(self, head: Optional[ListNode]) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc swapPairs(head *ListNode) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\n\ndef _build(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\n\ndef _dump(head):\n    if head is None:\n        return \"EMPTY\"\n    out = []\n    seen = set()\n    cur = head\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"检测到链表成环\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.next\n    return \" \".join(out)\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含节点数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    values = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"swapPairs\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 swapPairs 方法\")\n    return _dump(method(_build(values)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoDumpList(head *ListNode) (string, error) {\n\tif head == nil {\n\t\treturn \"EMPTY\", nil\n\t}\n\tout := []string{}\n\tseen := make(map[*ListNode]struct{})\n\tfor cur := head; cur != nil; cur = cur.Next {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"检测到链表成环\")\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含节点数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tvals := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tvals[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t}\n\treturn leetgoDumpList(swapPairs(leetgoBuildList(vals)))\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000031', '01H10000000000000000010031', $sl$reverse-nodes-in-k-group$sl$, $ti$K 个一组翻转链表$ti$, 3, $tg$["链表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个包含 $n$ 个节点的单链表以及正整数 $k$，请你每 $k$ 个节点一组进行翻转，并返回修改后的链表。

如果节点总数不是 $k$ 的整数倍，那么最后剩余不足 $k$ 个的节点请保持原有顺序。你不能只是单纯地改变节点内部的值，而是需要实际进行节点指针的交换。

## 输入格式

第一行包含两个整数 $n$ 和 $k$，分别表示链表节点数和分组大小。

若 $n > 0$，第二行包含 $n$ 个整数 $v_0, v_1, \dots, v_{n-1}$，表示从头到尾的链表节点值，相邻整数之间用空格分隔。

## 输出格式

若链表为空（$n = 0$），输出 `EMPTY`。

否则输出一行 $n$ 个整数，表示翻转后的链表节点值序列，相邻整数之间用空格分隔。

## 数据范围

- $0 \le n \le 10^5$
- $1 \le k \le 10^5$
- $-10^9 \le v_i \le 10^9$

## 提示

请特别注意 $k = 1$、$k = n$、$k > n$ 以及 $n$ 不能被 $k$ 整除等边界情况；空链表时请输出 `EMPTY`。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional）：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def reverseKGroup(self, head: Optional[ListNode], k: int) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc reverseKGroup(head *ListNode, k int) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\ndef _build_list(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\ndef _dump_list(head):\n    out = []\n    seen = set()\n    cur = head\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"检测到链表成环\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.next\n    return \" \".join(out) if out else \"EMPTY\"\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 n 和 k\")\n    n = int(tokens[0])\n    k = int(tokens[1])\n    if n < 0 or len(tokens) != 2 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    values = [int(tokens[2 + i]) for i in range(n)]\n    head = _build_list(values)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"reverseKGroup\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 reverseKGroup 方法\")\n    ans = method(head, k)\n    return _dump_list(ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoDumpList(head *ListNode) (string, error) {\n\tout := []string{}\n\tseen := make(map[*ListNode]struct{})\n\tfor cur := head; cur != nil; cur = cur.Next {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"检测到链表成环\")\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\tif len(out) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n 和 k\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tk, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 k 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tvals := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tvals[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t}\n\t}\n\tans := reverseKGroup(leetgoBuildList(vals), k)\n\treturn leetgoDumpList(ans)\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000032', '01H10000000000000000010032', $sl$copy-list-with-random-pointer$sl$, $ti$随机链表的复制$ti$, 2, $tg$["链表", "哈希表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个长度为 $n$ 的单链表，每个节点包含一个整数值 `val`、一个指向下一节点的指针 `next`，以及一个额外增加的随机指针 `random`，该指针可以指向链表中的任意节点（包含自身）或空节点 `null`。

请你构造这个链表的**深拷贝**。深拷贝应该正好由 $n$ 个**全新**节点组成，其中每个新节点的值都设为其对应的原节点的值，新节点的 `next` 指针和 `random` 指针也都应指向复制链表中的对应新节点，不能指向原链表中的任何节点。

## 输入格式

第一行包含一个整数 $n$，表示链表节点数量。

接下来 $n$ 行，第 $i$ 行（$0 \le i < n$）包含两个整数 $\text{val}_i$ 和 $\text{random\_idx}_i$，分别表示第 $i$ 个节点的值及其 `random` 指针指向节点的 $0$-based 下标；若 `random` 指向空节点，则 $\text{random\_idx}_i = -1$。

## 输出格式

若链表为空（$n = 0$），输出 `EMPTY`。

否则输出 $n$ 行，每行包含两个整数 `val random_idx`，按顺序表示深拷贝链表中每个节点的值及其 `random` 指针在复制链表中指向的 $0$-based 下标（空指针用 `-1` 表示）。

## 数据范围

- $0 \le n \le 10^4$
- $-10^4 \le \text{val}_i \le 10^4$
- $-1 \le \text{random\_idx}_i < n$

## 提示

链表中可能存在相同的节点值，且 `random` 指针可以指向节点自身或形成任意跳转；函数模式下判题器会校验返回链表中的所有节点均为独立新建节点。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional）：\n# class Node:\n#     def __init__(self, val: int = 0, next: Optional[\"Node\"] = None, random: Optional[\"Node\"] = None): ...\n\nclass Solution:\n    def copyRandomList(self, head: Optional[Node]) -> Optional[Node]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type Node struct {\n//     Val    int\n//     Next   *Node\n//     Random *Node\n// }\n\nfunc copyRandomList(head *Node) *Node {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\nclass Node:\n    def __init__(self, val: int = 0, next: Optional[\"Node\"] = None, random: Optional[\"Node\"] = None):\n        self.val = val\n        self.next = next\n        self.random = random\n\nPRELUDE = {\"Node\": Node, \"Optional\": Optional}\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含节点数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + 2 * n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nodes = []\n    rand_idxs = []\n    for i in range(n):\n        v = int(tokens[1 + 2 * i])\n        r = int(tokens[2 + 2 * i])\n        if r < -1 or r >= n:\n            raise ValueError(f\"random 下标越界: {r}\")\n        nodes.append(Node(v))\n        rand_idxs.append(r)\n    for i in range(n):\n        if i + 1 < n:\n            nodes[i].next = nodes[i + 1]\n        if rand_idxs[i] != -1:\n            nodes[i].random = nodes[rand_idxs[i]]\n    orig_ids = {id(nd) for nd in nodes}\n    head = nodes[0] if n > 0 else None\n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"copyRandomList\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 copyRandomList 方法\")\n    ans = method(head)\n\n    if n == 0:\n        if ans is not None:\n            raise ValueError(\"空链表应返回 None\")\n        return \"EMPTY\"\n\n    copied = []\n    copy_idx = {}\n    cur = ans\n    while cur is not None:\n        if id(cur) in copy_idx:\n            raise ValueError(\"检测到复制链表 next 成环\")\n        if id(cur) in orig_ids:\n            raise ValueError(\"检测到直接复用了原链表节点，未完成深拷贝\")\n        copy_idx[id(cur)] = len(copied)\n        copied.append(cur)\n        cur = cur.next\n        if len(copied) > n:\n            raise ValueError(\"复制链表长度超过原链表\")\n    if len(copied) != n:\n        raise ValueError(f\"复制链表长度 {len(copied)} 与原链表长度 {n} 不一致\")\n\n    lines = []\n    for nd in copied:\n        if nd.random is None:\n            r_idx = -1\n        else:\n            rid = id(nd.random)\n            if rid in orig_ids:\n                raise ValueError(\"检测到 random 指针仍指向原链表节点\")\n            if rid not in copy_idx:\n                raise ValueError(\"检测到 random 指针指向复制到链表之外的节点\")\n            r_idx = copy_idx[rid]\n        lines.append(f\"{nd.val} {r_idx}\")\n    return \"\\n\".join(lines)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype Node struct {\n\tVal    int\n\tNext   *Node\n\tRandom *Node\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含节点数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+2*n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnodes := make([]*Node, n)\n\trandIdxs := make([]int, n)\n\torigSet := make(map[*Node]struct{}, n)\n\tfor i := 0; i < n; i++ {\n\t\tv, err := strconv.Atoi(fields[1+2*i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t}\n\t\tr, err := strconv.Atoi(fields[2+2*i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 random 下标失败: %w\", err)\n\t\t}\n\t\tif r < -1 || r >= n {\n\t\t\treturn \"\", fmt.Errorf(\"random 下标越界: %d\", r)\n\t\t}\n\t\tnodes[i] = &Node{Val: v}\n\t\trandIdxs[i] = r\n\t\torigSet[nodes[i]] = struct{}{}\n\t}\n\tfor i := 0; i < n; i++ {\n\t\tif i+1 < n {\n\t\t\tnodes[i].Next = nodes[i+1]\n\t\t}\n\t\tif randIdxs[i] != -1 {\n\t\t\tnodes[i].Random = nodes[randIdxs[i]]\n\t\t}\n\t}\n\tvar head *Node\n\tif n > 0 {\n\t\thead = nodes[0]\n\t}\n\tans := copyRandomList(head)\n\tif n == 0 {\n\t\tif ans != nil {\n\t\t\treturn \"\", fmt.Errorf(\"空链表应返回 nil\")\n\t\t}\n\t\treturn \"EMPTY\", nil\n\t}\n\tcopied := make([]*Node, 0, n)\n\tcopyIdx := make(map[*Node]int, n)\n\tfor cur := ans; cur != nil; cur = cur.Next {\n\t\tif _, seen := copyIdx[cur]; seen {\n\t\t\treturn \"\", fmt.Errorf(\"检测到复制链表 next 成环\")\n\t\t}\n\t\tif _, isOrig := origSet[cur]; isOrig {\n\t\t\treturn \"\", fmt.Errorf(\"检测到直接复用了原链表节点，未完成深拷贝\")\n\t\t}\n\t\tcopyIdx[cur] = len(copied)\n\t\tcopied = append(copied, cur)\n\t\tif len(copied) > n {\n\t\t\treturn \"\", fmt.Errorf(\"复制链表长度超过原链表\")\n\t\t}\n\t}\n\tif len(copied) != n {\n\t\treturn \"\", fmt.Errorf(\"复制链表长度 %d 与原链表长度 %d 不一致\", len(copied), n)\n\t}\n\tlines := make([]string, n)\n\tfor i, nd := range copied {\n\t\trIdx := -1\n\t\tif nd.Random != nil {\n\t\t\tif _, isOrig := origSet[nd.Random]; isOrig {\n\t\t\t\treturn \"\", fmt.Errorf(\"检测到 random 指针仍指向原链表节点\")\n\t\t\t}\n\t\t\tidx, ok := copyIdx[nd.Random]\n\t\t\tif !ok {\n\t\t\t\treturn \"\", fmt.Errorf(\"检测到 random 指针指向复制到链表之外的节点\")\n\t\t\t}\n\t\t\trIdx = idx\n\t\t}\n\t\tlines[i] = fmt.Sprintf(\"%d %d\", nd.Val, rIdx)\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000033', '01H10000000000000000010033', $sl$sort-list$sl$, $ti$排序链表$ti$, 2, $tg$["链表", "归并排序"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你链表的头节点 `head`，请将其按**升序**排列并返回排序后的链表。

进阶要求：在 $O(n \log n)$ 时间复杂度和常数级空间复杂度下完成排序。

## 输入格式

第一行包含一个整数 $n$，表示链表节点数量（$n = 0$ 表示空链表）。

若 $n > 0$，第二行包含 $n$ 个整数 $v_0, v_1, \dots, v_{n-1}$，表示从头到尾的链表节点值，相邻整数之间用空格分隔。

## 输出格式

若链表为空（$n = 0$），输出 `EMPTY`。

否则输出一行 $n$ 个升序排列的整数，相邻整数之间用空格分隔。

## 数据范围

- $0 \le n \le 10^5$
- $-10^9 \le v_i \le 10^9$

## 提示

链表不支持随机下标访问，自底向上或自顶向下的归并排序是最契合链表结构的 $O(n \log n)$ 算法。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional）：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def sortList(self, head: Optional[ListNode]) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc sortList(head *ListNode) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import Optional\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional}\n\ndef _build_list(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\ndef _dump_list(head):\n    out = []\n    seen = set()\n    cur = head\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"检测到链表成环\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.next\n    return \" \".join(out) if out else \"EMPTY\"\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含节点数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    values = [int(tokens[1 + i]) for i in range(n)]\n    head = _build_list(values)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"sortList\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 sortList 方法\")\n    ans = method(head)\n    return _dump_list(ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoDumpList(head *ListNode) (string, error) {\n\tout := []string{}\n\tseen := make(map[*ListNode]struct{})\n\tfor cur := head; cur != nil; cur = cur.Next {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"检测到链表成环\")\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\tif len(out) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含节点数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tvals := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tvals[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t}\n\t}\n\tans := sortList(leetgoBuildList(vals))\n\treturn leetgoDumpList(ans)\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000034', '01H10000000000000000010034', $sl$merge-k-sorted-lists$sl$, $ti$合并 K 个升序链表$ti$, 3, $tg$["链表", "堆"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个链表数组，每个链表都已经按升序排列。

请你将所有链表合并到一个升序链表中，并返回合并后的链表。

## 输入格式

第一行包含一个整数 $k$，表示链表的数量。

接下来 $k$ 行，每行首先包含一个整数 $\text{len}_i$，表示第 $i$ 个链表的长度；随后包含 $\text{len}_i$ 个按非降序排列的整数，相邻整数之间用空格分隔（当 $\text{len}_i = 0$ 时，该行仅包含 `0`）。

## 输出格式

若所有链表均为空（总节点数为 $0$），输出 `EMPTY`。

否则输出一行升序排列的所有节点值，相邻整数之间用空格分隔。

## 数据范围

- $0 \le k \le 10^4$
- $0 \le \text{len}_i \le 500$
- $\sum_{i=0}^{k-1} \text{len}_i \le 10^5$
- $-10^9 \le \text{val} \le 10^9$

## 提示

请勿对每条链表做简单的两两顺序合并，否则时间复杂度会退化为 $O(kN)$；使用最小堆或分治两两归并均可做到 $O(N \log k)$。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional、List）：\n# class ListNode:\n#     def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None): ...\n\nclass Solution:\n    def mergeKLists(self, lists: List[Optional[ListNode]]) -> Optional[ListNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type ListNode struct {\n//     Val  int\n//     Next *ListNode\n// }\n\nfunc mergeKLists(lists []*ListNode) *ListNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from typing import List, Optional\n\nclass ListNode:\n    def __init__(self, val: int = 0, next: Optional[\"ListNode\"] = None):\n        self.val = val\n        self.next = next\n\nPRELUDE = {\"ListNode\": ListNode, \"Optional\": Optional, \"List\": List}\n\ndef _build_list(values):\n    dummy = ListNode(0)\n    cur = dummy\n    for v in values:\n        cur.next = ListNode(v)\n        cur = cur.next\n    return dummy.next\n\ndef _dump_list(head):\n    out = []\n    seen = set()\n    cur = head\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"检测到链表成环\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.next\n    return \" \".join(out) if out else \"EMPTY\"\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含链表数量 k\")\n    k = int(tokens[0])\n    if k < 0:\n        raise ValueError(\"k 不能为负数\")\n    idx = 1\n    lists = []\n    for _ in range(k):\n        if idx >= len(tokens):\n            raise ValueError(\"链表描述不完整\")\n        sz = int(tokens[idx])\n        idx += 1\n        if sz < 0 or idx + sz > len(tokens):\n            raise ValueError(\"链表长度或节点数量不匹配\")\n        vals = [int(tokens[idx + j]) for j in range(sz)]\n        idx += sz\n        lists.append(_build_list(vals))\n    if idx != len(tokens):\n        raise ValueError(\"输入末尾存在多余 token\")\n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"mergeKLists\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 mergeKLists 方法\")\n    ans = method(lists)\n    return _dump_list(ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype ListNode struct {\n\tVal  int\n\tNext *ListNode\n}\n\nfunc leetgoBuildList(vals []int) *ListNode {\n\tdummy := &ListNode{}\n\tcur := dummy\n\tfor _, v := range vals {\n\t\tcur.Next = &ListNode{Val: v}\n\t\tcur = cur.Next\n\t}\n\treturn dummy.Next\n}\n\nfunc leetgoDumpList(head *ListNode) (string, error) {\n\tout := []string{}\n\tseen := make(map[*ListNode]struct{})\n\tfor cur := head; cur != nil; cur = cur.Next {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"检测到链表成环\")\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\tif len(out) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含链表数量 k\")\n\t}\n\tk, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 k 失败: %w\", err)\n\t}\n\tif k < 0 {\n\t\treturn \"\", fmt.Errorf(\"k 不能为负数\")\n\t}\n\tidx := 1\n\tlists := make([]*ListNode, k)\n\tfor i := 0; i < k; i++ {\n\t\tif idx >= len(fields) {\n\t\t\treturn \"\", fmt.Errorf(\"链表描述不完整\")\n\t\t}\n\t\tsz, err := strconv.Atoi(fields[idx])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析链表长度失败: %w\", err)\n\t\t}\n\t\tidx++\n\t\tif sz < 0 || idx+sz > len(fields) {\n\t\t\treturn \"\", fmt.Errorf(\"链表长度或节点数量不匹配\")\n\t\t}\n\t\tvals := make([]int, sz)\n\t\tfor j := 0; j < sz; j++ {\n\t\t\tvals[j], err = strconv.Atoi(fields[idx+j])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t}\n\t\tidx += sz\n\t\tlists[i] = leetgoBuildList(vals)\n\t}\n\tif idx != len(fields) {\n\t\treturn \"\", fmt.Errorf(\"输入末尾存在多余 token\")\n\t}\n\tans := mergeKLists(lists)\n\treturn leetgoDumpList(ans)\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000035', '01H10000000000000000010035', $sl$lru-cache$sl$, $ti$LRU 缓存$ti$, 2, $tg$["设计", "哈希表", "链表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

请你设计并实现一个满足 **LRU（最近最少使用）缓存** 约束的数据结构：

- 初始化容量为正整数 $\text{capacity}$。
- `get(key)`：如果关键字 `key` 存在于缓存中，则返回关键字的值，并将该项标记为**最近使用**；否则返回 `-1`。
- `put(key, value)`：如果关键字 `key` 已经存在，则变更其数据值 `value` 并将其标记为**最近使用**；如果不存在，则插入该组 `(key, value)`。当缓存数据数量达到容量上限 $\text{capacity}$ 且需要插入新关键字时，应该逐出**最久未使用**的关键字，再插入新项。

函数 `get` 和 `put` 必须均以 $O(1)$ 的平均时间复杂度运行。

## 输入格式

第一行包含两个整数 $\text{capacity}$ 和 $Q$，分别表示缓存容量和操作总数。

接下来 $Q$ 行，每行为以下两种指令之一：

- `GET k`：查询关键字 $k$ 的值。
- `PUT k v`：写入或更新键值对 $(k, v)$。

## 输出格式

对于每次 `GET k` 操作，输出一行一个整数表示查询结果（命中输出对应 `value`，未命中输出 `-1`）。

若整组数据中没有任何 `GET` 操作，输出 `EMPTY`。

## 数据范围

- $1 \le \text{capacity} \le 3000$
- $1 \le Q \le 10^5$
- $0 \le k \le 10^4$
- $0 \le v \le 10^5$

## 提示

`GET` 命中或 `PUT` 更新已有键时都会刷新该键的最近使用时间；当 `key` 或 `value` 为 $0$ 时请注意不要与未命中或空值混淆。$st$,
     $tp${"python": "class LRUCache:\n    def __init__(self, capacity: int):\n        pass\n\n    def get(self, key: int) -> int:\n        pass\n\n    def put(self, key: int, value: int) -> None:\n        pass\n", "go": "type LRUCache struct {\n}\n\nfunc Constructor(capacity int) LRUCache {\n\treturn LRUCache{}\n}\n\nfunc (this *LRUCache) Get(key int) int {\n\treturn -1\n}\n\nfunc (this *LRUCache) Put(key int, value int) {\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    lines = [line.strip() for line in raw_input.splitlines() if line.strip()]\n    if not lines:\n        raise ValueError(\"输入第一行必须包含 capacity 和 Q\")\n    first = lines[0].split()\n    if len(first) != 2:\n        raise ValueError(\"输入第一行格式必须为: capacity Q\")\n    cap = int(first[0])\n    q = int(first[1])\n    if len(lines) != 1 + q:\n        raise ValueError(f\"指令行数与 Q={q} 不匹配\")\n\n    cls = getattr(mod, \"LRUCache\", None)\n    if cls is None:\n        raise ValueError(\"请定义 LRUCache 类\")\n    cache = cls(cap)\n    out = []\n    for i in range(q):\n        parts = lines[1 + i].split()\n        op = parts[0]\n        if op == \"GET\":\n            if len(parts) != 2:\n                raise ValueError(f\"无效 GET 指令: {lines[1 + i]}\")\n            out.append(str(cache.get(int(parts[1]))))\n        elif op == \"PUT\":\n            if len(parts) != 3:\n                raise ValueError(f\"无效 PUT 指令: {lines[1 + i]}\")\n            cache.put(int(parts[1]), int(parts[2]))\n        else:\n            raise ValueError(f\"未知指令: {op}\")\n    return \"\\n\".join(out) if out else \"EMPTY\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 capacity 和 Q\")\n\t}\n\tcapVal, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 capacity 失败: %w\", err)\n\t}\n\tq, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 Q 失败: %w\", err)\n\t}\n\tcache := Constructor(capVal)\n\tidx := 2\n\tout := []string{}\n\tfor i := 0; i < q; i++ {\n\t\tif idx >= len(fields) {\n\t\t\treturn \"\", fmt.Errorf(\"指令数量不足\")\n\t\t}\n\t\top := fields[idx]\n\t\tidx++\n\t\tswitch op {\n\t\tcase \"GET\":\n\t\t\tif idx >= len(fields) {\n\t\t\t\treturn \"\", fmt.Errorf(\"GET 缺少参数\")\n\t\t\t}\n\t\t\tk, err := strconv.Atoi(fields[idx])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析 key 失败: %w\", err)\n\t\t\t}\n\t\t\tidx++\n\t\t\tout = append(out, strconv.Itoa(cache.Get(k)))\n\t\tcase \"PUT\":\n\t\t\tif idx+1 >= len(fields) {\n\t\t\t\treturn \"\", fmt.Errorf(\"PUT 缺少参数\")\n\t\t\t}\n\t\t\tk, err := strconv.Atoi(fields[idx])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析 key 失败: %w\", err)\n\t\t\t}\n\t\t\tv, err := strconv.Atoi(fields[idx+1])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析 value 失败: %w\", err)\n\t\t\t}\n\t\t\tidx += 2\n\t\t\tcache.Put(k, v)\n\t\tdefault:\n\t\t\treturn \"\", fmt.Errorf(\"未知指令: %s\", op)\n\t\t}\n\t}\n\tif idx != len(fields) {\n\t\treturn \"\", fmt.Errorf(\"输入末尾存在多余 token\")\n\t}\n\tif len(out) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\treturn strings.Join(out, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000036', '01H10000000000000000010036', $sl$binary-tree-inorder-traversal$sl$, $ti$二叉树的中序遍历$ti$, 1, $tg$["二叉树", "递归"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵二叉树的根节点 `root`，返回它的**中序遍历**结果（即按照「左子树 $\to$ 根节点 $\to$ 右子树」的顺序访问所有节点）。

## 输入格式

二叉树采用层序序列化数组格式输入：

第一行包含一个整数 $m$，表示层序序列中的 token 个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的 token，每个 token 要么是一个整数（表示节点值），要么是 `null`（表示该位置为空节点）。

## 输出格式

若二叉树为空，输出 `EMPTY`。

否则输出一行若干个整数，表示中序遍历的节点值序列，相邻整数之间用空格分隔。

## 数据范围

- 树中节点数量在 $[0, 10^4]$ 范围内
- $0 \le m \le 2 \times 10^4$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

递归实现简洁直观，但当树退化为长度为 $10^4$ 的链时可能导致递归栈溢出，建议使用显式栈迭代遍历。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional、List）：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def inorderTraversal(self, root: Optional[TreeNode]) -> List[int]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc inorderTraversal(root *TreeNode) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\nclass TreeNode:\n    def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None):\n        self.val = val\n        self.left = left\n        self.right = right\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\ndef _build_tree(raw_input: str):\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入必须包含 token 数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入数量与 m={m} 不匹配\")\n    if m == 0 or tokens[1] == \"null\":\n        return None\n    root = TreeNode(int(tokens[1]))\n    q = deque([root])\n    i = 2\n    end = 1 + m\n    while q and i < end:\n        node = q.popleft()\n        if i < end:\n            if tokens[i] != \"null\":\n                node.left = TreeNode(int(tokens[i]))\n                q.append(node.left)\n            i += 1\n        if i < end:\n            if tokens[i] != \"null\":\n                node.right = TreeNode(int(tokens[i]))\n                q.append(node.right)\n            i += 1\n    return root\n\ndef run(mod, raw_input: str) -> str:\n    root = _build_tree(raw_input)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"inorderTraversal\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 inorderTraversal 方法\")\n    ans = method(root)\n    if ans is None:\n        raise ValueError(\"返回值不能为 None\")\n    if len(ans) == 0:\n        return \"EMPTY\"\n    return \" \".join(str(int(x)) for x in ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(raw string) (*TreeNode, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn nil, fmt.Errorf(\"输入必须包含 token 数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn nil, fmt.Errorf(\"输入数量与 m=%d 不匹配\", m)\n\t}\n\tif m == 0 || fields[1] == \"null\" {\n\t\treturn nil, nil\n\t}\n\trootVal, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点值失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: rootVal}\n\tq := []*TreeNode{root}\n\ti := 2\n\tend := 1 + m\n\tfor len(q) > 0 && i < end {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Left)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Right)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\troot, err := leetgoBuildTree(raw)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tans := inorderTraversal(root)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tout := make([]string, len(ans))\n\tfor i, v := range ans {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000037', '01H10000000000000000010037', $sl$maximum-depth-of-binary-tree$sl$, $ti$二叉树的最大深度$ti$, 1, $tg$["二叉树", "DFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵二叉树的根节点 `root`，求它的最大深度。

二叉树的最大深度是指从根节点到最远叶子节点的最长路径上的节点数（空树的深度为 $0$）。

## 输入格式

二叉树采用层序序列化数组格式输入：

第一行包含一个整数 $m$，表示层序序列中的 token 个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的 token，每个 token 要么是一个整数（表示节点值），要么是 `null`（表示该位置为空节点）。

## 输出格式

输出一个整数，表示二叉树的最大深度。

## 数据范围

- 树中节点数量在 $[0, 10^4]$ 范围内
- $0 \le m \le 2 \times 10^4$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

空树深度为 $0$，单节点树深度为 $1$；当树高度较大时，BFS 层序遍历或显式栈 DFS 可避免递归栈溢出。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional）：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def maxDepth(self, root: Optional[TreeNode]) -> int:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc maxDepth(root *TreeNode) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\nclass TreeNode:\n    def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None):\n        self.val = val\n        self.left = left\n        self.right = right\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\ndef _build_tree(raw_input: str):\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入必须包含 token 数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入数量与 m={m} 不匹配\")\n    if m == 0 or tokens[1] == \"null\":\n        return None\n    root = TreeNode(int(tokens[1]))\n    q = deque([root])\n    i = 2\n    end = 1 + m\n    while q and i < end:\n        node = q.popleft()\n        if i < end:\n            if tokens[i] != \"null\":\n                node.left = TreeNode(int(tokens[i]))\n                q.append(node.left)\n            i += 1\n        if i < end:\n            if tokens[i] != \"null\":\n                node.right = TreeNode(int(tokens[i]))\n                q.append(node.right)\n            i += 1\n    return root\n\ndef run(mod, raw_input: str) -> str:\n    root = _build_tree(raw_input)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"maxDepth\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 maxDepth 方法\")\n    return str(int(method(root)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(raw string) (*TreeNode, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn nil, fmt.Errorf(\"输入必须包含 token 数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn nil, fmt.Errorf(\"输入数量与 m=%d 不匹配\", m)\n\t}\n\tif m == 0 || fields[1] == \"null\" {\n\t\treturn nil, nil\n\t}\n\trootVal, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点值失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: rootVal}\n\tq := []*TreeNode{root}\n\ti := 2\n\tend := 1 + m\n\tfor len(q) > 0 && i < end {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Left)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Right)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\troot, err := leetgoBuildTree(raw)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\treturn strconv.Itoa(maxDepth(root)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000038', '01H10000000000000000010038', $sl$invert-binary-tree$sl$, $ti$翻转二叉树$ti$, 1, $tg$["二叉树", "DFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一棵二叉树的根节点 `root`，请你左右翻转这棵二叉树（即交换每个节点的左右子树），并返回翻转后的根节点。

## 输入格式

二叉树采用层序序列化数组格式输入：

第一行包含一个整数 $m$，表示层序序列中的 token 个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的 token，每个 token 要么是一个整数（表示节点值），要么是 `null`（表示该位置为空节点）。

## 输出格式

若二叉树为空，输出 `EMPTY`。

否则输出两行：

- 第一行为翻转后二叉树的**前序遍历**序列（根 $\to$ 左 $\to$ 右）；
- 第二行为翻转后二叉树的**中序遍历**序列（左 $\to$ 根 $\to$ 右）。

每行内节点值之间用单个空格分隔。

## 数据范围

- 树中节点数量在 $[0, 10^4]$ 范围内
- $0 \le m \le 2 \times 10^4$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

每个节点的左右孩子指针都要交换；同时输出前序与中序遍历序列可以唯一确定翻转后的树结构，空树请输出 `EMPTY`。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional）：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def invertTree(self, root: Optional[TreeNode]) -> Optional[TreeNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc invertTree(root *TreeNode) *TreeNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\nclass TreeNode:\n    def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None):\n        self.val = val\n        self.left = left\n        self.right = right\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\ndef _build_tree(raw_input: str):\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入必须包含 token 数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入数量与 m={m} 不匹配\")\n    if m == 0 or tokens[1] == \"null\":\n        return None\n    root = TreeNode(int(tokens[1]))\n    q = deque([root])\n    i = 2\n    end = 1 + m\n    while q and i < end:\n        node = q.popleft()\n        if i < end:\n            if tokens[i] != \"null\":\n                node.left = TreeNode(int(tokens[i]))\n                q.append(node.left)\n            i += 1\n        if i < end:\n            if tokens[i] != \"null\":\n                node.right = TreeNode(int(tokens[i]))\n                q.append(node.right)\n            i += 1\n    return root\n\ndef _preorder(root):\n    res = []\n    if root is None:\n        return res\n    stack = [root]\n    while stack:\n        node = stack.pop()\n        res.append(str(node.val))\n        if node.right is not None:\n            stack.append(node.right)\n        if node.left is not None:\n            stack.append(node.left)\n    return res\n\ndef _inorder(root):\n    res = []\n    stack = []\n    cur = root\n    while cur is not None or stack:\n        while cur is not None:\n            stack.append(cur)\n            cur = cur.left\n        cur = stack.pop()\n        res.append(str(cur.val))\n        cur = cur.right\n    return res\n\ndef run(mod, raw_input: str) -> str:\n    root = _build_tree(raw_input)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"invertTree\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 invertTree 方法\")\n    ans = method(root)\n    if ans is None:\n        return \"EMPTY\"\n    return \" \".join(_preorder(ans)) + \"\\n\" + \" \".join(_inorder(ans))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(raw string) (*TreeNode, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn nil, fmt.Errorf(\"输入必须包含 token 数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn nil, fmt.Errorf(\"输入数量与 m=%d 不匹配\", m)\n\t}\n\tif m == 0 || fields[1] == \"null\" {\n\t\treturn nil, nil\n\t}\n\trootVal, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点值失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: rootVal}\n\tq := []*TreeNode{root}\n\ti := 2\n\tend := 1 + m\n\tfor len(q) > 0 && i < end {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Left)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Right)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t}\n\treturn root, nil\n}\n\nfunc leetgoPreorder(root *TreeNode) string {\n\tif root == nil {\n\t\treturn \"\"\n\t}\n\tres := []string{}\n\tstack := []*TreeNode{root}\n\tfor len(stack) > 0 {\n\t\tnode := stack[len(stack)-1]\n\t\tstack = stack[:len(stack)-1]\n\t\tres = append(res, strconv.Itoa(node.Val))\n\t\tif node.Right != nil {\n\t\t\tstack = append(stack, node.Right)\n\t\t}\n\t\tif node.Left != nil {\n\t\t\tstack = append(stack, node.Left)\n\t\t}\n\t}\n\treturn strings.Join(res, \" \")\n}\n\nfunc leetgoInorder(root *TreeNode) string {\n\tres := []string{}\n\tstack := []*TreeNode{}\n\tcur := root\n\tfor cur != nil || len(stack) > 0 {\n\t\tfor cur != nil {\n\t\t\tstack = append(stack, cur)\n\t\t\tcur = cur.Left\n\t\t}\n\t\tcur = stack[len(stack)-1]\n\t\tstack = stack[:len(stack)-1]\n\t\tres = append(res, strconv.Itoa(cur.Val))\n\t\tcur = cur.Right\n\t}\n\treturn strings.Join(res, \" \")\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\troot, err := leetgoBuildTree(raw)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tans := invertTree(root)\n\tif ans == nil {\n\t\treturn \"EMPTY\", nil\n\t}\n\treturn leetgoPreorder(ans) + \"\\n\" + leetgoInorder(ans), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000039', '01H10000000000000000010039', $sl$symmetric-tree$sl$, $ti$对称二叉树$ti$, 1, $tg$["二叉树", "BFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一棵二叉树的根节点 `root`，请你检查它是否轴对称（即关于中心线镜像对称）。

## 输入格式

二叉树采用层序序列化数组格式输入：

第一行包含一个整数 $m$，表示层序序列中的 token 个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的 token，每个 token 要么是一个整数（表示节点值），要么是 `null`（表示该位置为空节点）。

## 输出格式

如果二叉树轴对称，输出 `true`；否则输出 `false`。

## 数据范围

- 树中节点数量在 $[0, 10^4]$ 范围内
- $0 \le m \le 2 \times 10^4$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

空树和仅包含根节点的树均视为轴对称（输出 `true`）。注意镜像比较的是左子树的左孩子与右子树的右孩子、左子树的右孩子与右子树的左孩子。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional）：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def isSymmetric(self, root: Optional[TreeNode]) -> bool:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc isSymmetric(root *TreeNode) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\nclass TreeNode:\n    def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None):\n        self.val = val\n        self.left = left\n        self.right = right\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\ndef _build_tree(raw_input: str):\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入必须包含 token 数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入数量与 m={m} 不匹配\")\n    if m == 0 or tokens[1] == \"null\":\n        return None\n    root = TreeNode(int(tokens[1]))\n    q = deque([root])\n    i = 2\n    end = 1 + m\n    while q and i < end:\n        node = q.popleft()\n        if i < end:\n            if tokens[i] != \"null\":\n                node.left = TreeNode(int(tokens[i]))\n                q.append(node.left)\n            i += 1\n        if i < end:\n            if tokens[i] != \"null\":\n                node.right = TreeNode(int(tokens[i]))\n                q.append(node.right)\n            i += 1\n    return root\n\ndef run(mod, raw_input: str) -> str:\n    root = _build_tree(raw_input)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"isSymmetric\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 isSymmetric 方法\")\n    ans = method(root)\n    return \"true\" if ans else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(raw string) (*TreeNode, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn nil, fmt.Errorf(\"输入必须包含 token 数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn nil, fmt.Errorf(\"输入数量与 m=%d 不匹配\", m)\n\t}\n\tif m == 0 || fields[1] == \"null\" {\n\t\treturn nil, nil\n\t}\n\trootVal, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点值失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: rootVal}\n\tq := []*TreeNode{root}\n\ti := 2\n\tend := 1 + m\n\tfor len(q) > 0 && i < end {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Left)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Right)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\troot, err := leetgoBuildTree(raw)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif isSymmetric(root) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000040', '01H10000000000000000010040', $sl$diameter-of-binary-tree$sl$, $ti$二叉树的直径$ti$, 1, $tg$["二叉树", "DFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一棵二叉树的根节点 `root`，请你计算该二叉树的**直径**长度。

二叉树的**直径**是指树中任意两个节点之间最长路径的长度（以路径经过的**边数**计）。这条路径可能经过也可能不经过根节点 `root`。

## 输入格式

二叉树采用层序序列化数组格式输入：

第一行包含一个整数 $m$，表示层序序列中的 token 个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的 token，每个 token 要么是一个整数（表示节点值），要么是 `null`（表示该位置为空节点）。

## 输出格式

输出一个整数，表示二叉树的最大直径（边数）。

## 数据范围

- 树中节点数量在 $[0, 10^4]$ 范围内
- $0 \le m \le 2 \times 10^4$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

空树与单节点树的直径均为 $0$；最长路径不一定经过整棵树的根节点，需要在每个节点处都尝试更新答案。$st$,
     $tp${"python": "# 节点定义已由判题环境注入（含 Optional）：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def diameterOfBinaryTree(self, root: Optional[TreeNode]) -> int:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc diameterOfBinaryTree(root *TreeNode) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\nclass TreeNode:\n    def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None):\n        self.val = val\n        self.left = left\n        self.right = right\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\ndef _build_tree(raw_input: str):\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入必须包含 token 数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入数量与 m={m} 不匹配\")\n    if m == 0 or tokens[1] == \"null\":\n        return None\n    root = TreeNode(int(tokens[1]))\n    q = deque([root])\n    i = 2\n    end = 1 + m\n    while q and i < end:\n        node = q.popleft()\n        if i < end:\n            if tokens[i] != \"null\":\n                node.left = TreeNode(int(tokens[i]))\n                q.append(node.left)\n            i += 1\n        if i < end:\n            if tokens[i] != \"null\":\n                node.right = TreeNode(int(tokens[i]))\n                q.append(node.right)\n            i += 1\n    return root\n\ndef run(mod, raw_input: str) -> str:\n    root = _build_tree(raw_input)\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"diameterOfBinaryTree\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 diameterOfBinaryTree 方法\")\n    return str(int(method(root)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(raw string) (*TreeNode, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn nil, fmt.Errorf(\"输入必须包含 token 数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn nil, fmt.Errorf(\"输入数量与 m=%d 不匹配\", m)\n\t}\n\tif m == 0 || fields[1] == \"null\" {\n\t\treturn nil, nil\n\t}\n\trootVal, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点值失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: rootVal}\n\tq := []*TreeNode{root}\n\ti := 2\n\tend := 1 + m\n\tfor len(q) > 0 && i < end {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Left)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t\tif i < end {\n\t\t\tif fields[i] != \"null\" {\n\t\t\t\tv, err := strconv.Atoi(fields[i])\n\t\t\t\tif err != nil {\n\t\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t\t}\n\t\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\t\tq = append(q, node.Right)\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\troot, err := leetgoBuildTree(raw)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\treturn strconv.Itoa(diameterOfBinaryTree(root)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000041', '01H10000000000000000010041', $sl$binary-tree-level-order-traversal$sl$, $ti$二叉树的层序遍历$ti$, 2, $tg$["二叉树", "BFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵二叉树的根节点 `root`，请你返回其节点值的**层序遍历**结果（即逐层地、从左到右访问所有节点）。

## 输入格式

第一行包含一个整数 $m$，表示层序序列化数组中的元素个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的标记，每个标记为一个整数或 `null`，按从上到下、从左到右的层序顺序描述二叉树（`null` 表示对应子节点为空）。

## 输出格式

若二叉树为空，输出一行 `EMPTY`。

否则按层序从上到下输出若干行，每行包含当前层所有节点的值（从左到右），相邻整数之间用一个空格分隔。

## 数据范围

- 树中节点数量 $0 \le n \le 10^5$
- 层序序列化标记数 $0 \le m \le 2 \times 10^5$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

建议使用广度优先搜索（BFS）配合队列，在每一轮循环开始时记录当前队列长度 $k$，一次性弹出并收集该层的 $k$ 个节点。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def levelOrder(self, root: Optional[TreeNode]) -> list[list[int]]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc levelOrder(root *TreeNode) [][]int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含标记数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入标记数量与 m={m} 不匹配\")\n    root = _build_tree(tokens[1:])\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"levelOrder\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 levelOrder 方法\")\n    ans = method(root)\n    if not isinstance(ans, list):\n        raise ValueError(\"返回值必须是二维列表 list[list[int]]\")\n    if not ans:\n        return \"EMPTY\"\n    return \"\\n\".join(\" \".join(str(int(v)) for v in level) for level in ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含标记数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn \"\", fmt.Errorf(\"输入标记数量与 m=%d 不匹配\", m)\n\t}\n\troot, err := leetgoBuildTree(fields[1:])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tans := levelOrder(root)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tlines := make([]string, len(ans))\n\tfor i, level := range ans {\n\t\tparts := make([]string, len(level))\n\t\tfor j, v := range level {\n\t\t\tparts[j] = strconv.Itoa(v)\n\t\t}\n\t\tlines[i] = strings.Join(parts, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000042', '01H10000000000000000010042', $sl$convert-sorted-array-to-binary-search-tree$sl$, $ti$将有序数组转换为二叉搜索树$ti$, 1, $tg$["二叉树", "分治"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个严格升序排列的整数数组 `nums`，请你将其转换为一棵**高度平衡**二叉搜索树（每个节点的左右两个子树的高度差的绝对值不超过 $1$）。

为确保构造出的树结构唯一，约定每次选取区间 $[l, r]$ 的中间位置 $\text{mid} = \lfloor (l + r) / 2 \rfloor$（当区间长度为偶数时取左中点）作为当前子树的根节点，随后递归构造左子树 $[l, \text{mid}-1]$ 与右子树 $[\text{mid}+1, r]$。请输出构造出的二叉搜索树的**前序遍历**序列。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个严格升序排列的整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用一个空格分隔。

## 输出格式

输出一行 $n$ 个整数，表示构造出的高度平衡二叉搜索树的前序遍历序列，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le a_0 < a_1 < \dots < a_{n-1} \le 10^9$

## 提示

分治构造时只需传递左右下标边界，避免切片复制产生额外时间与空间开销；注意严格使用 `mid = (l + r) // 2`（右移或整数除法）以确保与唯一标准结构一致。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def sortedArrayToBST(self, nums: list[int]) -> Optional[TreeNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc sortedArrayToBST(nums []int) *TreeNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef _preorder(root: Optional[TreeNode]) -> list[str]:\n    if root is None:\n        return []\n    out: list[str] = []\n    stack = [root]\n    while stack:\n        node = stack.pop()\n        out.append(str(node.val))\n        if node.right is not None:\n            stack.append(node.right)\n        if node.left is not None:\n            stack.append(node.left)\n    return out\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入整数数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"sortedArrayToBST\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 sortedArrayToBST 方法\")\n    root = method(nums)\n    out = _preorder(root)\n    return \" \".join(out) if out else \"EMPTY\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoPreorder(root *TreeNode) []string {\n\tif root == nil {\n\t\treturn nil\n\t}\n\tvar out []string\n\tstack := []*TreeNode{root}\n\tfor len(stack) > 0 {\n\t\tnode := stack[len(stack)-1]\n\t\tstack = stack[:len(stack)-1]\n\t\tout = append(out, strconv.Itoa(node.Val))\n\t\tif node.Right != nil {\n\t\t\tstack = append(stack, node.Right)\n\t\t}\n\t\tif node.Left != nil {\n\t\t\tstack = append(stack, node.Left)\n\t\t}\n\t}\n\treturn out\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入整数数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析元素失败: %w\", err)\n\t\t}\n\t}\n\troot := sortedArrayToBST(nums)\n\tout := leetgoPreorder(root)\n\tif len(out) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000043', '01H10000000000000000010043', $sl$validate-binary-search-tree$sl$, $ti$验证二叉搜索树$ti$, 2, $tg$["二叉树", "DFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵二叉树的根节点 `root`，判断其是否是一棵有效的**严格二叉搜索树**。

有效二叉搜索树定义如下：
- 节点的左子树只包含**严格小于**当前节点值的节点；
- 节点的右子树只包含**严格大于**当前节点值的节点；
- 所有左子树和右子树自身也必须是二叉搜索树。

空树视为有效的二叉搜索树。

## 输入格式

第一行包含一个整数 $m$，表示层序序列化数组中的元素个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的标记，每个标记为一个整数或 `null`，按从上到下、从左到右的层序顺序描述二叉树（`null` 表示对应子节点为空）。

## 输出格式

输出一行 `true` 或 `false`，表示该二叉树是否为有效的严格二叉搜索树。

## 数据范围

- 树中节点数量 $0 \le n \le 10^5$
- 层序序列化标记数 $0 \le m \le 2 \times 10^5$
- $-2^{63} \le \text{Node.val} \le 2^{63} - 1$

## 提示

仅比较节点与其直接左右子节点是不够的，右子树中的深层节点也可能破坏祖先节点的下界约束；同时节点值覆盖整个 64 位有符号整数范围，切勿用固定的 32 位或 64 位极值哨兵直接参与开区间比较。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def isValidBST(self, root: Optional[TreeNode]) -> bool:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc isValidBST(root *TreeNode) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含标记数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入标记数量与 m={m} 不匹配\")\n    root = _build_tree(tokens[1:])\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"isValidBST\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 isValidBST 方法\")\n    ans = method(root)\n    return \"true\" if bool(ans) else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含标记数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn \"\", fmt.Errorf(\"输入标记数量与 m=%d 不匹配\", m)\n\t}\n\troot, err := leetgoBuildTree(fields[1:])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif isValidBST(root) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000044', '01H10000000000000000010044', $sl$kth-smallest-element-in-a-bst$sl$, $ti$二叉搜索树中第 K 小的元素$ti$, 2, $tg$["二叉树", "DFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵有效的二叉搜索树的根节点 `root`，以及一个正整数 $k$，请你找出其中第 $k$ 小的节点值（从 $1$ 开始计数）。

## 输入格式

第一行包含一个整数 $m$，表示层序序列化数组中的元素个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的标记，每个标记为一个整数或 `null`，按从上到下、从左到右的层序顺序描述二叉树（`null` 表示对应子节点为空）。

第三行包含一个正整数 $k$。

## 输出格式

输出一个整数，表示该二叉搜索树中第 $k$ 小的节点值。

## 数据范围

- 树中节点数量 $1 \le n \le 10^5$
- 层序序列化标记数 $1 \le m \le 2 \times 10^5$
- $1 \le k \le n$
- $-10^9 \le \text{Node.val} \le 10^9$
- 保证输入是一棵严格合法的二叉搜索树

## 提示

利用二叉搜索树中序遍历单调递增的性质，在迭代中序遍历过程中计数并在到达第 $k$ 个节点时提前结束，时间复杂度仅需 $O(h + k)$（$h$ 为树高）。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def kthSmallest(self, root: Optional[TreeNode], k: int) -> int:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc kthSmallest(root *TreeNode, k int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含标记数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 2 + m:\n        raise ValueError(f\"输入标记数量与 m={m} 和 k 不匹配\")\n    root = _build_tree(tokens[1 : 1 + m])\n    k = int(tokens[1 + m])\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"kthSmallest\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 kthSmallest 方法\")\n    return str(int(method(root, k)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含标记数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 2+m {\n\t\treturn \"\", fmt.Errorf(\"输入标记数量与 m=%d 和 k 不匹配\", m)\n\t}\n\troot, err := leetgoBuildTree(fields[1 : 1+m])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tk, err := strconv.Atoi(fields[1+m])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 k 失败: %w\", err)\n\t}\n\treturn strconv.Itoa(kthSmallest(root, k)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000045', '01H10000000000000000010045', $sl$binary-tree-right-side-view$sl$, $ti$二叉树的右视图$ti$, 2, $tg$["二叉树", "BFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵二叉树的根节点 `root`，想象自己站在它的右侧，按照从顶部到底部的顺序，返回从右侧所能看到的节点值。

## 输入格式

第一行包含一个整数 $m$，表示层序序列化数组中的元素个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的标记，每个标记为一个整数或 `null`，按从上到下、从左到右的层序顺序描述二叉树（`null` 表示对应子节点为空）。

## 输出格式

若二叉树为空，输出一行 `EMPTY`。

否则输出一行若干整数，按从顶到底的顺序表示每一层最右侧的节点值，相邻整数之间用一个空格分隔。

## 数据范围

- 树中节点数量 $0 \le n \le 10^5$
- 层序序列化标记数 $0 \le m \le 2 \times 10^5$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

不能只沿着根节点的右指针一路向下走，因为右子树较浅时，左侧更深的子树节点依然可以从右侧看到。使用层序遍历收集每层最后一个节点，或按「根—右—左」顺序深搜记录每个深度首次访问的节点即可。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def rightSideView(self, root: Optional[TreeNode]) -> list[int]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc rightSideView(root *TreeNode) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含标记数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入标记数量与 m={m} 不匹配\")\n    root = _build_tree(tokens[1:])\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"rightSideView\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 rightSideView 方法\")\n    ans = method(root)\n    if not isinstance(ans, list):\n        raise ValueError(\"返回值必须是整数列表 list[int]\")\n    if not ans:\n        return \"EMPTY\"\n    return \" \".join(str(int(v)) for v in ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含标记数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn \"\", fmt.Errorf(\"输入标记数量与 m=%d 不匹配\", m)\n\t}\n\troot, err := leetgoBuildTree(fields[1:])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tans := rightSideView(root)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tparts := make([]string, len(ans))\n\tfor i, v := range ans {\n\t\tparts[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(parts, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000046', '01H10000000000000000010046', $sl$flatten-binary-tree-to-linked-list$sl$, $ti$二叉树展开为链表$ti$, 2, $tg$["二叉树", "DFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定二叉树的根节点 `root`，请你将它**原地展开**为一个单向链表：
- 展开后的单链表使用 `TreeNode` 表示，其中 `right` 子指针指向链表中的下一个节点，而 `left` 子指针始终为 `null`（`nil` / `None`）；
- 展开后的单链表应该与二叉树的**前序遍历**顺序相同。

展开完成后，输出沿 `right` 指针从头到尾遍历得到的节点值序列。

## 输入格式

第一行包含一个整数 $m$，表示层序序列化数组中的元素个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的标记，每个标记为一个整数或 `null`，按从上到下、从左到右的层序顺序描述二叉树（`null` 表示对应子节点为空）。

## 输出格式

若二叉树为空，输出一行 `EMPTY`。

否则输出一行 $n$ 个整数，表示展开为单向右链后依次经过的节点值，相邻整数之间用一个空格分隔。

## 数据范围

- 树中节点数量 $0 \le n \le 10^5$
- 层序序列化标记数 $0 \le m \le 2 \times 10^5$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

可以使用类似 Morris 遍历的 $O(1)$ 额外空间方法：若当前节点 `cur` 存在左子树，找到左子树的最右节点（即前序遍历中左子树的最后一个节点），将 `cur.right` 接到该最右节点的右侧，再将 `cur.left` 移至 `cur.right` 并把 `cur.left` 置空。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def flatten(self, root: Optional[TreeNode]) -> None:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc flatten(root *TreeNode) {\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含标记数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入标记数量与 m={m} 不匹配\")\n    root = _build_tree(tokens[1:])\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"flatten\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 flatten 方法\")\n    method(root)\n    if root is None:\n        return \"EMPTY\"\n    out = []\n    seen = set()\n    cur = root\n    while cur is not None:\n        if id(cur) in seen:\n            raise ValueError(\"展开后的右链存在环\")\n        if cur.left is not None:\n            raise ValueError(f\"节点 {cur.val} 的 left 指针未置空\")\n        seen.add(id(cur))\n        out.append(str(cur.val))\n        cur = cur.right\n    return \" \".join(out)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含标记数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 1+m {\n\t\treturn \"\", fmt.Errorf(\"输入标记数量与 m=%d 不匹配\", m)\n\t}\n\troot, err := leetgoBuildTree(fields[1:])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tflatten(root)\n\tif root == nil {\n\t\treturn \"EMPTY\", nil\n\t}\n\tvar out []string\n\tseen := make(map[*TreeNode]struct{})\n\tfor cur := root; cur != nil; cur = cur.Right {\n\t\tif _, ok := seen[cur]; ok {\n\t\t\treturn \"\", fmt.Errorf(\"展开后的右链存在环\")\n\t\t}\n\t\tif cur.Left != nil {\n\t\t\treturn \"\", fmt.Errorf(\"节点 %d 的 Left 指针未置空\", cur.Val)\n\t\t}\n\t\tseen[cur] = struct{}{}\n\t\tout = append(out, strconv.Itoa(cur.Val))\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000047', '01H10000000000000000010047', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, $ti$从前序与中序遍历序列构造二叉树$ti$, 2, $tg$["二叉树", "分治"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵**不含重复元素**二叉树的前序遍历序列 `preorder` 和中序遍历序列 `inorder`，请你还原出这棵二叉树，并输出它的**后序遍历**序列。

## 输入格式

第一行包含一个整数 $n$，表示二叉树的节点数。

第二行包含 $n$ 个互不相同的整数，表示前序遍历序列 `preorder`。

第三行包含 $n$ 个互不相同的整数，表示中序遍历序列 `inorder`。

## 输出格式

输出一行 $n$ 个整数，表示还原出的二叉树的后序遍历序列，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le \text{{Node.val}} \le 10^9$
- 保证 `preorder` 与 `inorder` 均无重复元素，且对应同一棵合法二叉树

## 提示

前序遍历的第一个元素一定是当前子树的根节点；利用哈希表在中序遍历中 $O(1)$ 定位根节点位置，即可划分左右子树各自的长度并递归还原。也可以仅用单个栈在 $O(n)$ 时间内迭代构造整棵树。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def buildTree(self, preorder: list[int], inorder: list[int]) -> Optional[TreeNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc buildTree(preorder []int, inorder []int) *TreeNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef _postorder(root: Optional[TreeNode]) -> list[str]:\n    if root is None:\n        return []\n    out: list[str] = []\n    stack = [root]\n    while stack:\n        node = stack.pop()\n        out.append(str(node.val))\n        if node.left is not None:\n            stack.append(node.left)\n        if node.right is not None:\n            stack.append(node.right)\n    out.reverse()\n    return out\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含节点数 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + 2 * n:\n        raise ValueError(f\"输入序列总长度与 n={n} 不匹配\")\n    preorder = [int(tokens[1 + i]) for i in range(n)]\n    inorder = [int(tokens[1 + n + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"buildTree\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 buildTree 方法\")\n    root = method(preorder, inorder)\n    out = _postorder(root)\n    return \" \".join(out) if out else \"EMPTY\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoPostorder(root *TreeNode) []string {\n\tif root == nil {\n\t\treturn nil\n\t}\n\tvar out []string\n\tstack := []*TreeNode{root}\n\tfor len(stack) > 0 {\n\t\tnode := stack[len(stack)-1]\n\t\tstack = stack[:len(stack)-1]\n\t\tout = append(out, strconv.Itoa(node.Val))\n\t\tif node.Left != nil {\n\t\t\tstack = append(stack, node.Left)\n\t\t}\n\t\tif node.Right != nil {\n\t\t\tstack = append(stack, node.Right)\n\t\t}\n\t}\n\tfor l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {\n\t\tout[l], out[r] = out[r], out[l]\n\t}\n\treturn out\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含节点数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+2*n {\n\t\treturn \"\", fmt.Errorf(\"输入序列总长度与 n=%d 不匹配\", n)\n\t}\n\tpreorder := make([]int, n)\n\tinorder := make([]int, n)\n\tfor i := range n {\n\t\tpreorder[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 preorder 失败: %w\", err)\n\t\t}\n\t\tinorder[i], err = strconv.Atoi(fields[1+n+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 inorder 失败: %w\", err)\n\t\t}\n\t}\n\troot := buildTree(preorder, inorder)\n\tout := leetgoPostorder(root)\n\tif len(out) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000048', '01H10000000000000000010048', $sl$path-sum-iii$sl$, $ti$路径总和 III$ti$, 2, $tg$["二叉树", "前缀和"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵二叉树的根节点 `root` 和一个整数 `targetSum`，请你统计该二叉树里**节点值之和等于 `targetSum` 的路径**的数目。

路径**不需要**从根节点开始，也**不需要**在叶子节点结束，但路径方向必须是向下的（只能从父节点走到子节点，且路径至少包含一个节点）。

## 输入格式

第一行包含一个整数 $m$，表示层序序列化数组中的元素个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的标记，每个标记为一个整数或 `null`，按从上到下、从左到右的层序顺序描述二叉树（`null` 表示对应子节点为空）。

若 $m = 0$，第二行直接给出目标整数 `targetSum`；若 $m > 0$，第三行给出目标整数 `targetSum`。

## 输出格式

输出一个整数，表示满足路径节点值之和等于 `targetSum` 的向下路径条数。

## 数据范围

- 树中节点数量 $0 \le n \le 10^5$
- 层序序列化标记数 $0 \le m \le 2 \times 10^5$
- $-10^9 \le \text{Node.val} \le 10^9$
- $-10^{15} \le \text{targetSum} \le 10^{15}$

## 提示

沿根向下的路径和问题等价于树上的「和为 K 的子数组」：在深度优先搜索过程中维护从根到当前节点的前缀和及各前缀和在当前路径上出现的次数，进入节点时先统计 `curSum - targetSum` 的出现次数，回溯离开节点时撤销当前前缀和计数；路径前缀和可能超出 32 位整数范围，请使用 64 位整数。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def pathSum(self, root: Optional[TreeNode], targetSum: int) -> int:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc pathSum(root *TreeNode, targetSum int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含标记数 m\")\n    m = int(tokens[0])\n    if m < 0 or len(tokens) != 2 + m:\n        raise ValueError(f\"输入标记数量与 m={m} 和 targetSum 不匹配\")\n    root = _build_tree(tokens[1 : 1 + m])\n    target_sum = int(tokens[1 + m])\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"pathSum\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 pathSum 方法\")\n    return str(int(method(root, target_sum)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含标记数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m < 0 || len(fields) != 2+m {\n\t\treturn \"\", fmt.Errorf(\"输入标记数量与 m=%d 和 targetSum 不匹配\", m)\n\t}\n\troot, err := leetgoBuildTree(fields[1 : 1+m])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\ttargetSum, err := strconv.Atoi(fields[1+m])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 targetSum 失败: %w\", err)\n\t}\n\treturn strconv.Itoa(pathSum(root, targetSum)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000049', '01H10000000000000000010049', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, $ti$二叉树的最近公共祖先$ti$, 2, $tg$["二叉树", "DFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一棵**节点值互不相同**的非空二叉树，找到该树中两个指定节点 `p` 和 `q` 的**最近公共祖先（LCA）**。

最近公共祖先定义为：对于有根树 $T$ 的两个节点 $p$、$q$，最近公共祖先表示为一个节点 $x$，满足 $x$ 是 $p$、$q$ 的祖先且 $x$ 的深度尽可能大（**一个节点也可以是它自己的祖先**）。

## 输入格式

第一行包含一个整数 $m$，表示层序序列化数组中的元素个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的标记，每个标记为一个整数或 `null`，按从上到下、从左到右的层序顺序描述二叉树（`null` 表示对应子节点为空）。

第三行包含两个整数 $p$ 和 $q$，表示需要查询最近公共祖先的两个节点的值（保证树中所有节点值互不相同，且 $p \neq q$ 均存在于树中）。

## 输出格式

输出一个整数，表示最近公共祖先节点的值。

## 数据范围

- 树中节点数量 $2 \le n \le 10^5$
- 层序序列化标记数 $2 \le m \le 2 \times 10^5$
- $-10^9 \le \text{Node.val} \le 10^9$
- 所有节点值互不相同，$p \neq q$ 且均存在于二叉树中

## 提示

自底向上后序遍历：若当前节点为空，或等于 `p` 或 `q`，直接返回当前节点；否则递归检查左右子树返回值，若两侧均非空说明 `p` 与 `q` 分居两侧，当前节点即为最近公共祖先；否则返回非空的那一侧。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def lowestCommonAncestor(\n        self, root: Optional[TreeNode], p: Optional[TreeNode], q: Optional[TreeNode]\n    ) -> Optional[TreeNode]:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef _find_node(root: Optional[TreeNode], target: int) -> Optional[TreeNode]:\n    if root is None:\n        return None\n    stack = [root]\n    while stack:\n        node = stack.pop()\n        if node.val == target:\n            return node\n        if node.right is not None:\n            stack.append(node.right)\n        if node.left is not None:\n            stack.append(node.left)\n    return None\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含标记数 m\")\n    m = int(tokens[0])\n    if m <= 0 or len(tokens) != 3 + m:\n        raise ValueError(f\"输入标记数量与 m={m} 和 p q 不匹配\")\n    root = _build_tree(tokens[1 : 1 + m])\n    p_val = int(tokens[1 + m])\n    q_val = int(tokens[2 + m])\n    p_node = _find_node(root, p_val)\n    q_node = _find_node(root, q_val)\n    if p_node is None or q_node is None:\n        raise ValueError(\"未在树中找到节点 p 或 q\")\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"lowestCommonAncestor\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 lowestCommonAncestor 方法\")\n    ans = method(root, p_node, q_node)\n    if ans is None:\n        raise ValueError(\"lowestCommonAncestor 返回了 None\")\n    return str(ans.val)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoFindNode(root *TreeNode, target int) *TreeNode {\n\tif root == nil {\n\t\treturn nil\n\t}\n\tstack := []*TreeNode{root}\n\tfor len(stack) > 0 {\n\t\tnode := stack[len(stack)-1]\n\t\tstack = stack[:len(stack)-1]\n\t\tif node.Val == target {\n\t\t\treturn node\n\t\t}\n\t\tif node.Right != nil {\n\t\t\tstack = append(stack, node.Right)\n\t\t}\n\t\tif node.Left != nil {\n\t\t\tstack = append(stack, node.Left)\n\t\t}\n\t}\n\treturn nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含标记数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m <= 0 || len(fields) != 3+m {\n\t\treturn \"\", fmt.Errorf(\"输入标记数量与 m=%d 和 p q 不匹配\", m)\n\t}\n\troot, err := leetgoBuildTree(fields[1 : 1+m])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tpVal, err := strconv.Atoi(fields[1+m])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 p 失败: %w\", err)\n\t}\n\tqVal, err := strconv.Atoi(fields[2+m])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 q 失败: %w\", err)\n\t}\n\tpNode := leetgoFindNode(root, pVal)\n\tqNode := leetgoFindNode(root, qVal)\n\tif pNode == nil || qNode == nil {\n\t\treturn \"\", fmt.Errorf(\"未在树中找到节点 p 或 q\")\n\t}\n\tans := lowestCommonAncestor(root, pNode, qNode)\n\tif ans == nil {\n\t\treturn \"\", fmt.Errorf(\"lowestCommonAncestor 返回了 nil\")\n\t}\n\treturn strconv.Itoa(ans.Val), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000050', '01H10000000000000000010050', $sl$binary-tree-maximum-path-sum$sl$, $ti$二叉树中的最大路径和$ti$, 3, $tg$["二叉树", "树形DP"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

二叉树中的**路径**被定义为一条节点序列，序列中每对相邻节点之间都存在一条边。同一个节点在一条路径序列中**至多出现一次**。该路径**至少包含一个**节点，且不一定经过根节点。

**路径和**是路径中各节点值的总和。给定一棵**非空**二叉树的根节点 `root`，返回其**最大路径和**。

## 输入格式

第一行包含一个整数 $m$，表示层序序列化数组中的元素个数（$m = 0$ 表示空树）。

若 $m > 0$，第二行包含 $m$ 个以空格分隔的标记，每个标记为一个整数或 `null`，按从上到下、从左到右的层序顺序描述二叉树（`null` 表示对应子节点为空）。

## 输出格式

输出一个整数，表示二叉树中的最大路径和。

## 数据范围

- 树中节点数量 $1 \le n \le 10^5$
- 层序序列化标记数 $1 \le m \le 2 \times 10^5$
- $-10^9 \le \text{Node.val} \le 10^9$

## 提示

在每个节点处做树形 DP：节点向父节点向上提供的最大单链贡献为 $\max(0, \text{val} + \max(\text{leftGain}, \text{rightGain}))$，而以当前节点为最高拐点的路径和为 $\text{val} + \text{leftGain} + \text{rightGain}$；当树中全是负数节点时，答案仍是某个负节点值而非 $0$，且总和可能超出 32 位整数范围，请使用 64 位整数。$st$,
     $tp${"python": "# 节点定义已由判题环境注入：\n# class TreeNode:\n#     def __init__(self, val: int = 0, left: Optional[\"TreeNode\"] = None, right: Optional[\"TreeNode\"] = None): ...\n\nclass Solution:\n    def maxPathSum(self, root: Optional[TreeNode]) -> int:\n        pass\n", "go": "// 节点定义已由判题环境提供：\n// type TreeNode struct {\n//     Val   int\n//     Left  *TreeNode\n//     Right *TreeNode\n// }\n\nfunc maxPathSum(root *TreeNode) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "from collections import deque\nfrom typing import List, Optional\n\n\nclass TreeNode:\n    def __init__(\n        self,\n        val: int = 0,\n        left: Optional[\"TreeNode\"] = None,\n        right: Optional[\"TreeNode\"] = None,\n    ):\n        self.val = val\n        self.left = left\n        self.right = right\n\n\nPRELUDE = {\"TreeNode\": TreeNode, \"Optional\": Optional, \"List\": List}\n\n\ndef _build_tree(tokens: list[str]) -> Optional[TreeNode]:\n    if not tokens or tokens[0] == \"null\":\n        return None\n    root = TreeNode(int(tokens[0]))\n    q = deque([root])\n    i = 1\n    m = len(tokens)\n    while q and i < m:\n        node = q.popleft()\n        if i < m and tokens[i] != \"null\":\n            node.left = TreeNode(int(tokens[i]))\n            q.append(node.left)\n        i += 1\n        if i < m and tokens[i] != \"null\":\n            node.right = TreeNode(int(tokens[i]))\n            q.append(node.right)\n        i += 1\n    return root\n\n\ndef run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含标记数 m\")\n    m = int(tokens[0])\n    if m <= 0 or len(tokens) != 1 + m:\n        raise ValueError(f\"输入标记数量与 m={m} 不匹配\")\n    root = _build_tree(tokens[1:])\n    if root is None:\n        raise ValueError(\"输入树不能为空\")\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"maxPathSum\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 maxPathSum 方法\")\n    return str(int(method(root)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\ntype TreeNode struct {\n\tVal   int\n\tLeft  *TreeNode\n\tRight *TreeNode\n}\n\nfunc leetgoBuildTree(tokens []string) (*TreeNode, error) {\n\tif len(tokens) == 0 || tokens[0] == \"null\" {\n\t\treturn nil, nil\n\t}\n\tv0, err := strconv.Atoi(tokens[0])\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"解析根节点失败: %w\", err)\n\t}\n\troot := &TreeNode{Val: v0}\n\tq := []*TreeNode{root}\n\ti := 1\n\tm := len(tokens)\n\tfor len(q) > 0 && i < m {\n\t\tnode := q[0]\n\t\tq = q[1:]\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Left = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Left)\n\t\t}\n\t\ti++\n\t\tif i < m && tokens[i] != \"null\" {\n\t\t\tv, err := strconv.Atoi(tokens[i])\n\t\t\tif err != nil {\n\t\t\t\treturn nil, fmt.Errorf(\"解析节点值失败: %w\", err)\n\t\t\t}\n\t\t\tnode.Right = &TreeNode{Val: v}\n\t\t\tq = append(q, node.Right)\n\t\t}\n\t\ti++\n\t}\n\treturn root, nil\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含标记数 m\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif m <= 0 || len(fields) != 1+m {\n\t\treturn \"\", fmt.Errorf(\"输入标记数量与 m=%d 不匹配\", m)\n\t}\n\troot, err := leetgoBuildTree(fields[1:])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif root == nil {\n\t\treturn \"\", fmt.Errorf(\"输入树不能为空\")\n\t}\n\treturn strconv.Itoa(maxPathSum(root)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000051', '01H10000000000000000010051', $sl$number-of-islands$sl$, $ti$岛屿数量$ti$, 2, $tg$["图论", "BFS", "DFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个由 `'0'`（水域）和 `'1'`（陆地）组成的 $m \times n$ 二维网格地图，请你计算网格中岛屿的数量。

岛屿总是被水包围，并且每座岛屿只能由水平方向和竖直方向上相邻（四连通）的陆地连接形成。你可以假设网格的四条边均被水包围。

## 输入格式

第一行包含两个整数 $m$ 和 $n$，分别表示网格的行数与列数。

接下来 $m$ 行，每行包含一个长度为 $n$ 且仅由字符 `'0'` 和 `'1'` 组成的字符串（不含空格）。

## 输出格式

输出一个整数，表示网格中岛屿的数量。

## 数据范围

- $1 \le m, n \le 300$
- 网格中的每个字符为 `'0'` 或 `'1'`

## 提示

遍历网格时，每当遇到未访问的 `'1'`，就将答案加 $1$ 并通过 BFS 或迭代 DFS 将同一座岛屿的所有连通陆地标记为已访问。网格最多有 $9 \times 10^4$ 个格子，在 Python 中使用迭代式搜索可避免触发递归栈深度限制。$st$,
     $tp${"python": "class Solution:\n    def numIslands(self, grid: list[list[str]]) -> int:\n        pass\n", "go": "func numIslands(grid [][]byte) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 m 和 n 两个整数\")\n    m, n = int(tokens[0]), int(tokens[1])\n    if m <= 0 or n <= 0 or len(tokens) != 2 + m:\n        raise ValueError(f\"输入行数与 m={m} 不匹配\")\n    grid = []\n    for i in range(m):\n        row = tokens[2 + i]\n        if len(row) != n:\n            raise ValueError(f\"第 {i} 行长度应为 {n}，实际为 {len(row)}\")\n        grid.append(list(row))\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"numIslands\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 numIslands 方法\")\n    return str(int(fn(grid)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 m 和 n 两个整数\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif m <= 0 || n <= 0 || len(fields) != 2+m {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 m=%d 不匹配\", m)\n\t}\n\tgrid := make([][]byte, m)\n\tfor i := 0; i < m; i++ {\n\t\tif len(fields[2+i]) != n {\n\t\t\treturn \"\", fmt.Errorf(\"第 %d 行长度应为 %d\", i, n)\n\t\t}\n\t\tgrid[i] = []byte(fields[2+i])\n\t}\n\treturn strconv.Itoa(numIslands(grid)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000052', '01H10000000000000000010052', $sl$rotting-oranges$sl$, $ti$腐烂的橘子$ti$, 2, $tg$["图论", "BFS"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

在给定的 $m \times n$ 网格 `grid` 中，每个单元格可以有以下三个值之一：

- $0$ 代表空单元格；
- $1$ 代表新鲜橘子；
- $2$ 代表腐烂的橘子。

每分钟，腐烂的橘子周围 $4$ 个方向（上、下、左、右）上相邻的新鲜橘子都会腐烂。

返回直到单元格中没有新鲜橘子为止所必须经过的最小分钟数。如果不可能，返回 `-1`。

## 输入格式

第一行包含两个整数 $m$ 和 $n$，表示网格的行数与列数。

接下来 $m$ 行，每行包含 $n$ 个整数（$0$、$1$ 或 $2$），相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示使所有新鲜橘子腐烂所需的最少分钟数；若无法使所有新鲜橘子都腐烂，输出 `-1`。

## 数据范围

- $1 \le m, n \le 100$
- $\text{grid}[i][j] \in \{0, 1, 2\}$

## 提示

所有初始腐烂的橘子会在第 $0$ 分钟同时向外扩散，这是典型的多源广度优先搜索问题。若初始时网格中没有任何新鲜橘子，答案直接为 $0$。$st$,
     $tp${"python": "class Solution:\n    def orangesRotting(self, grid: list[list[int]]) -> int:\n        pass\n", "go": "func orangesRotting(grid [][]int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 m 和 n 两个整数\")\n    m, n = int(tokens[0]), int(tokens[1])\n    if m <= 0 or n <= 0 or len(tokens) != 2 + m * n:\n        raise ValueError(f\"输入数量与 {m}x{n} 不匹配\")\n    grid = []\n    idx = 2\n    for _ in range(m):\n        grid.append([int(tokens[idx + j]) for j in range(n)])\n        idx += n\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"orangesRotting\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 orangesRotting 方法\")\n    return str(int(fn(grid)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 m 和 n 两个整数\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif m <= 0 || n <= 0 || len(fields) != 2+m*n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 %dx%d 不匹配\", m, n)\n\t}\n\tgrid := make([][]int, m)\n\tidx := 2\n\tfor i := 0; i < m; i++ {\n\t\tgrid[i] = make([]int, n)\n\t\tfor j := 0; j < n; j++ {\n\t\t\tv, err := strconv.Atoi(fields[idx])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析网格元素失败: %w\", err)\n\t\t\t}\n\t\t\tgrid[i][j] = v\n\t\t\tidx++\n\t\t}\n\t}\n\treturn strconv.Itoa(orangesRotting(grid)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000053', '01H10000000000000000010053', $sl$course-schedule$sl$, $ti$课程表$ti$, 2, $tg$["图论", "拓扑排序"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

你这个学期必须选修 $n$ 门课程，记为 $0$ 到 $n - 1$。

在选修某些课程之前需要一些先修课程。共给出 $m$ 条先修关系，其中每条先修关系 $[a_i, b_i]$ 表示：如果要学习课程 $a_i$，则**必须**先学习课程 $b_i$。

请你判断是否可能完成所有课程的学习？如果可以，输出 `true`；否则，输出 `false`。

## 输入格式

第一行包含两个整数 $n$ 和 $m$，分别表示课程总数和先修依赖的条数。

接下来 $m$ 行，每行包含两个整数 $a_i$ 和 $b_i$，表示学习课程 $a_i$ 之前必须先完成课程 $b_i$。

## 输出格式

输出一行一个字符串：如果可以完成全部课程，输出 `true`；否则输出 `false`。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le m \le 10^5$
- $0 \le a_i, b_i < n$
- 输入中可能包含重复的先修关系或 $a_i = b_i$ 的自环

## 提示

将每条先修关系 $[a, b]$ 视作一条从 $b$ 指向 $a$ 的有向边，问题等价于判断该有向图是否为有向无环图（DAG）。可使用 Kahn 算法（基于入度的拓扑排序）在 $O(n + m)$ 时间内求解。$st$,
     $tp${"python": "class Solution:\n    def canFinish(self, numCourses: int, prerequisites: list[list[int]]) -> bool:\n        pass\n", "go": "func canFinish(numCourses int, prerequisites [][]int) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 n 和 m 两个整数\")\n    n, m = int(tokens[0]), int(tokens[1])\n    if n < 0 or m < 0 or len(tokens) != 2 + 2 * m:\n        raise ValueError(f\"输入数量与 m={m} 不匹配\")\n    prereqs = []\n    idx = 2\n    for _ in range(m):\n        prereqs.append([int(tokens[idx]), int(tokens[idx + 1])])\n        idx += 2\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"canFinish\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 canFinish 方法\")\n    return \"true\" if bool(fn(n, prereqs)) else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 n 和 m 两个整数\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tm, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tif n < 0 || m < 0 || len(fields) != 2+2*m {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 m=%d 不匹配\", m)\n\t}\n\tprereqs := make([][]int, m)\n\tidx := 2\n\tfor i := 0; i < m; i++ {\n\t\ta, err := strconv.Atoi(fields[idx])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析先修课 a 失败: %w\", err)\n\t\t}\n\t\tb, err := strconv.Atoi(fields[idx+1])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析先修课 b 失败: %w\", err)\n\t\t}\n\t\tprereqs[i] = []int{a, b}\n\t\tidx += 2\n\t}\n\tif canFinish(n, prereqs) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000054', '01H10000000000000000010054', $sl$implement-trie-prefix-tree$sl$, $ti$实现 Trie (前缀树)$ti$, 2, $tg$["设计", "字典树"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

Trie（发音类似 "try"）或者说**前缀树**是一种树形数据结构，用于高效地存储和检索字符串数据集中的键。这一数据结构有相当多的应用情景，例如自动补全和拼写检查。

请你实现前缀树，支持以下三种操作：

- `INSERT word`：向前缀树中插入字符串 `word`；
- `SEARCH word`：如果字符串 `word` 在前缀树中，返回 `true`（即之前已经插入过完整单词 `word`）；否则返回 `false`；
- `STARTSWITH prefix`：如果之前已经插入的字符串 `word` 之中存在以 `prefix` 为前缀的字符串，返回 `true`；否则返回 `false`。

在**核心代码模式**下：
- Python 请实现 `class Trie` 的 `__init__`、`insert(self, word: str)`、`search(self, word: str)` 与 `startsWith(self, prefix: str)` 方法；
- Go 请实现 `type Trie struct`、`Constructor() Trie` 以及指针接收器方法 `Insert(word string)`、`Search(word string) bool`、`StartsWith(prefix string) bool`。

## 输入格式

第一行包含一个正整数 $Q$，表示操作次数。

接下来 $Q$ 行，每行描述一次操作，格式为以下三种之一：

- `INSERT s`
- `SEARCH s`
- `STARTSWITH p`

其中 `s` 和 `p` 均为仅由小写英文字母组成的非空字符串。

## 输出格式

对于每次 `SEARCH` 和 `STARTSWITH` 操作，输出一行结果：`true` 或 `false`。

## 数据范围

- $1 \le Q \le 3 \times 10^4$
- $1 \le |s|, |p| \le 2000$
- 所有字符串均仅包含小写英文字母 `'a'` 到 `'z'`
- 保证每个测试数据至少包含一次 `SEARCH` 或 `STARTSWITH` 查询

## 提示

每个树节点可以维护一个大小为 $26$ 的子节点数组（或字符映射表）以及一个布尔标记 `isEnd`，用于区分当前节点是“某个已插入单词的结尾”还是“仅仅作为其他单词的前缀存在”。$st$,
     $tp${"python": "class Trie:\n    def __init__(self) -> None:\n        pass\n\n    def insert(self, word: str) -> None:\n        pass\n\n    def search(self, word: str) -> bool:\n        pass\n\n    def startsWith(self, prefix: str) -> bool:\n        pass\n", "go": "type Trie struct {\n}\n\nfunc Constructor() Trie {\n\treturn Trie{}\n}\n\nfunc (this *Trie) Insert(word string) {\n}\n\nfunc (this *Trie) Search(word string) bool {\n\treturn false\n}\n\nfunc (this *Trie) StartsWith(prefix string) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入不能为空\")\n    q = int(tokens[0])\n    if q < 0 or len(tokens) != 1 + 2 * q:\n        raise ValueError(f\"输入指令数量与 Q={q} 不匹配\")\n    trie_cls = getattr(mod, \"Trie\", None)\n    if trie_cls is None:\n        raise ValueError(\"请定义 Trie 类\")\n    trie = trie_cls()\n    for method_name in (\"insert\", \"search\", \"startsWith\"):\n        if getattr(trie, method_name, None) is None:\n            raise ValueError(f\"请在 Trie 类中实现 {method_name} 方法\")\n    out = []\n    idx = 1\n    for _ in range(q):\n        op, arg = tokens[idx], tokens[idx + 1]\n        idx += 2\n        if op == \"INSERT\":\n            trie.insert(arg)\n        elif op == \"SEARCH\":\n            out.append(\"true\" if bool(trie.search(arg)) else \"false\")\n        elif op == \"STARTSWITH\":\n            out.append(\"true\" if bool(trie.startsWith(arg)) else \"false\")\n        else:\n            raise ValueError(f\"未知指令: {op}\")\n    return \"\\n\".join(out)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入不能为空\")\n\t}\n\tq, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 Q 失败: %w\", err)\n\t}\n\tif q < 0 || len(fields) != 1+2*q {\n\t\treturn \"\", fmt.Errorf(\"输入指令数量与 Q=%d 不匹配\", q)\n\t}\n\ttrie := Constructor()\n\tout := make([]string, 0)\n\tidx := 1\n\tfor i := 0; i < q; i++ {\n\t\top, arg := fields[idx], fields[idx+1]\n\t\tidx += 2\n\t\tswitch op {\n\t\tcase \"INSERT\":\n\t\t\ttrie.Insert(arg)\n\t\tcase \"SEARCH\":\n\t\t\tif trie.Search(arg) {\n\t\t\t\tout = append(out, \"true\")\n\t\t\t} else {\n\t\t\t\tout = append(out, \"false\")\n\t\t\t}\n\t\tcase \"STARTSWITH\":\n\t\t\tif trie.StartsWith(arg) {\n\t\t\t\tout = append(out, \"true\")\n\t\t\t} else {\n\t\t\t\tout = append(out, \"false\")\n\t\t\t}\n\t\tdefault:\n\t\t\treturn \"\", fmt.Errorf(\"未知指令: %s\", op)\n\t\t}\n\t}\n\treturn strings.Join(out, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000055', '01H10000000000000000010055', $sl$permutations$sl$, $ti$全排列$ti$, 2, $tg$["回溯", "递归"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个不含重复数字的整数数组 `nums`，请你生成并返回其所有可能的全排列。

在 **ACM 模式**下，为了保证输出结果的唯一性，请将所有全排列按整数序列的字典序升序输出（从左到右逐个比较整数大小）。在**核心代码模式**下，判题驱动会自动对返回的排列列表按同样规则排序后再校验，你的函数可以按任意顺序返回所有排列。

## 输入格式

第一行包含一个正整数 $n$，表示数组长度。

第二行包含 $n$ 个互不相同的整数，相邻整数之间用空格分隔。

## 输出格式

输出共 $n!$ 行，每行包含 $n$ 个整数（用单个空格分隔），表示一个全排列。所有行按整数序列的字典序升序排列。

## 数据范围

- $1 \le n \le 6$
- $-100 \le \text{nums}[i] \le 100$
- 数组中的所有元素互不相同

## 提示

回溯时先将输入数组按升序排序，并维护一个布尔数组 `used` 记录当前哪些下标已被选入路径；按升序枚举未使用的元素即可天然按字典序生成全部 $n!$ 个排列。$st$,
     $tp${"python": "class Solution:\n    def permute(self, nums: list[int]) -> list[list[int]]:\n        pass\n", "go": "func permute(nums []int) [][]int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入不能为空\")\n    n = int(tokens[0])\n    if n <= 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"permute\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 permute 方法\")\n    ans = fn(nums)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是二维整数列表\")\n    norm = sorted([int(x) for x in row] for row in ans)\n    return \"\\n\".join(\" \".join(str(x) for x in row) for row in norm)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoCmpIntSlice(a, b []int) int {\n\tn := len(a)\n\tif len(b) < n {\n\t\tn = len(b)\n\t}\n\tfor i := 0; i < n; i++ {\n\t\tif a[i] < b[i] {\n\t\t\treturn -1\n\t\t}\n\t\tif a[i] > b[i] {\n\t\t\treturn 1\n\t\t}\n\t}\n\tif len(a) < len(b) {\n\t\treturn -1\n\t}\n\tif len(a) > len(b) {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入不能为空\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n <= 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := permute(nums)\n\tnorm := make([][]int, len(ans))\n\tfor i, row := range ans {\n\t\tcp := make([]int, len(row))\n\t\tcopy(cp, row)\n\t\tnorm[i] = cp\n\t}\n\tsort.Slice(norm, func(i, j int) bool {\n\t\treturn leetgoCmpIntSlice(norm[i], norm[j]) < 0\n\t})\n\tlines := make([]string, len(norm))\n\tfor i, row := range norm {\n\t\tparts := make([]string, len(row))\n\t\tfor j, v := range row {\n\t\t\tparts[j] = strconv.Itoa(v)\n\t\t}\n\t\tlines[i] = strings.Join(parts, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000056', '01H10000000000000000010056', $sl$subsets$sl$, $ti$子集$ti$, 2, $tg$["回溯", "位运算"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个整数数组 `nums`，数组中的元素**互不相同**。返回该数组所有可能的子集（幂集）。

解集不能包含重复的子集。

- 在 **ACM 模式**下，为了保证输出格式唯一：每个子集内部按整数升序排列，所有子集按整数序列的字典序升序输出（较短前缀优先），空集输出为 `EMPTY`（因此第一行固定为 `EMPTY`）。
- 在**核心代码模式**下，判题驱动会自动对每个子集内部排序并对所有子集排序后比对，你的函数可以按任意顺序返回。

## 输入格式

第一行包含一个正整数 $n$，表示数组长度。

第二行包含 $n$ 个互不相同的整数，相邻整数之间用空格分隔。

## 输出格式

输出共 $2^n$ 行。空集输出 `EMPTY`；非空子集每行输出若干个升序排列的整数，相邻整数之间用单个空格分隔。全部子集按整数序列的字典序升序输出。

## 数据范围

- $1 \le n \le 12$
- $-100 \le \text{nums}[i] \le 100$
- 数组中的所有元素互不相同

## 提示

先将输入数组升序排序，在回溯函数中记录当前收集的路径 `path`，每进入一层递归就记录一次 `path`，并从下标 `start` 开始向后枚举下一个元素即可按字典序不重不漏地生成全部子集。$st$,
     $tp${"python": "class Solution:\n    def subsets(self, nums: list[int]) -> list[list[int]]:\n        pass\n", "go": "func subsets(nums []int) [][]int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入不能为空\")\n    n = int(tokens[0])\n    if n <= 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"subsets\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 subsets 方法\")\n    ans = fn(nums)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是二维整数列表\")\n    norm = sorted(sorted(int(x) for x in row) for row in ans)\n    if not norm:\n        return \"EMPTY\"\n    return \"\\n\".join(\"EMPTY\" if not row else \" \".join(str(x) for x in row) for row in norm)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoCmpIntSlice(a, b []int) int {\n\tn := len(a)\n\tif len(b) < n {\n\t\tn = len(b)\n\t}\n\tfor i := 0; i < n; i++ {\n\t\tif a[i] < b[i] {\n\t\t\treturn -1\n\t\t}\n\t\tif a[i] > b[i] {\n\t\t\treturn 1\n\t\t}\n\t}\n\tif len(a) < len(b) {\n\t\treturn -1\n\t}\n\tif len(a) > len(b) {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入不能为空\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n <= 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := subsets(nums)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tnorm := make([][]int, len(ans))\n\tfor i, row := range ans {\n\t\tcp := make([]int, len(row))\n\t\tcopy(cp, row)\n\t\tsort.Ints(cp)\n\t\tnorm[i] = cp\n\t}\n\tsort.Slice(norm, func(i, j int) bool {\n\t\treturn leetgoCmpIntSlice(norm[i], norm[j]) < 0\n\t})\n\tlines := make([]string, len(norm))\n\tfor i, row := range norm {\n\t\tif len(row) == 0 {\n\t\t\tlines[i] = \"EMPTY\"\n\t\t\tcontinue\n\t\t}\n\t\tparts := make([]string, len(row))\n\t\tfor j, v := range row {\n\t\t\tparts[j] = strconv.Itoa(v)\n\t\t}\n\t\tlines[i] = strings.Join(parts, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000057', '01H10000000000000000010057', $sl$letter-combinations-of-a-phone-number$sl$, $ti$电话号码的字母组合$ti$, 2, $tg$["回溯", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个仅包含数字 `2` 到 `9` 的字符串 `digits`，返回所有它能表示的字母组合。

数字到字母的映射与九宫格电话按键相同：

- `'2'` -> `"abc"`
- `'3'` -> `"def"`
- `'4'` -> `"ghi"`
- `'5'` -> `"jkl"`
- `'6'` -> `"mno"`
- `'7'` -> `"pqrs"`
- `'8'` -> `"tuv"`
- `'9'` -> `"wxyz"`

- 在 **ACM 模式**下，若输入为空串（用单个字符 `-` 表示），输出 `EMPTY`；否则按 ASCII 字典序升序每行输出一个字母组合。
- 在**核心代码模式**下，空输入会作为 `""` 传入 `letterCombinations`，判题驱动会自动排序返回的字符串列表并将空结果规范化为 `EMPTY`。

## 输入格式

输入仅一行，包含一个字符串 `digits`：若为空串则输入 `-`，否则为长度 $1$ 到 $7$ 的数字字符串（仅含 `'2'` 到 `'9'`）。

## 输出格式

若 `digits` 为 `-`（空串），输出一行 `EMPTY`；否则每行输出一个长度为 $|\text{digits}|$ 的字母组合，按 ASCII 字典序升序排列。

## 数据范围

- $0 \le |\text{digits}| \le 7$（ACM 输入中以 `-` 表示长度为 $0$ 的空串）
- 非空时 `digits[i]` 均为 `'2'` 到 `'9'` 之间的数字字符

## 提示

按照 `digits` 的下标从左到右逐位进行回溯，由于每个按键对应的字母本身已经按升序排列，依次枚举当前数字对应的字符即可天然按字典序生成全部组合。$st$,
     $tp${"python": "class Solution:\n    def letterCombinations(self, digits: str) -> list[str]:\n        pass\n", "go": "func letterCombinations(digits string) []string {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        digits = \"\"\n    else:\n        digits = \"\" if tokens[0] == \"-\" else tokens[0]\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"letterCombinations\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 letterCombinations 方法\")\n    ans = fn(digits)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是字符串列表\")\n    norm = sorted(str(s) for s in ans)\n    if not norm:\n        return \"EMPTY\"\n    return \"\\n\".join(norm)\n", "go": "package main\n\nimport (\n\t\"sort\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tdigits := \"\"\n\tif len(fields) > 0 && fields[0] != \"-\" {\n\t\tdigits = fields[0]\n\t}\n\tans := letterCombinations(digits)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tnorm := make([]string, len(ans))\n\tcopy(norm, ans)\n\tsort.Strings(norm)\n\treturn strings.Join(norm, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000058', '01H10000000000000000010058', $sl$combination-sum$sl$, $ti$组合总和$ti$, 2, $tg$["回溯", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个**无重复元素**的正整数数组 `candidates` 和一个目标正整数 `target`，找出 `candidates` 中可以使数字和为目标数 `target` 的所有不同组合。

`candidates` 中的同一个数字可以**无限制重复被选取**。如果至少一个数字的被选数量不同，则两种组合是不同的。

- 在 **ACM 模式**下，每个组合内部必须按升序排列，所有组合按整数序列的字典序升序输出；若没有任何合法组合，输出 `EMPTY`。
- 在**核心代码模式**下，判题驱动会自动对每个组合内部排序并按整数序列字典序排列所有组合后进行校验（无解规范化为 `EMPTY`）。

## 输入格式

第一行包含两个正整数 $n$ 和 $\text{target}$，分别表示候选数字个数与目标和。

第二行包含 $n$ 个互不相同的正整数，相邻整数之间用空格分隔。

## 输出格式

若存在合法组合，每行输出一个内部升序排列的组合（整数之间用单个空格分隔），所有组合按整数序列的字典序升序排列；若不存在任何合法组合，输出一行 `EMPTY`。

## 数据范围

- $1 \le n \le 30$
- $2 \le \text{candidates}[i] \le 40$
- $1 \le \text{target} \le 25$
- 保证每个测试数据的合法组合总数不超过 $500$

## 提示

先将 `candidates` 升序排序。回溯时维护当前起点下标 `start` 与剩余目标和 `rem`：从 `start` 开始枚举元素（下一次递归仍传当前下标 `i`，以允许重复选取同一元素），当 `candidates[i] > rem` 时可以直接剪枝跳出循环。$st$,
     $tp${"python": "class Solution:\n    def combinationSum(self, candidates: list[int], target: int) -> list[list[int]]:\n        pass\n", "go": "func combinationSum(candidates []int, target int) [][]int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 n 和 target 两个整数\")\n    n, target = int(tokens[0]), int(tokens[1])\n    if n <= 0 or len(tokens) != 2 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    candidates = [int(tokens[2 + i]) for i in range(n)]\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"combinationSum\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 combinationSum 方法\")\n    ans = fn(candidates, target)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是二维整数列表\")\n    if not ans:\n        return \"EMPTY\"\n    norm = sorted(sorted(int(x) for x in row) for row in ans)\n    return \"\\n\".join(\" \".join(str(x) for x in row) for row in norm)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoCmpIntSlice(a, b []int) int {\n\tn := len(a)\n\tif len(b) < n {\n\t\tn = len(b)\n\t}\n\tfor i := 0; i < n; i++ {\n\t\tif a[i] < b[i] {\n\t\t\treturn -1\n\t\t}\n\t\tif a[i] > b[i] {\n\t\t\treturn 1\n\t\t}\n\t}\n\tif len(a) < len(b) {\n\t\treturn -1\n\t}\n\tif len(a) > len(b) {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 n 和 target 两个整数\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\ttarget, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 target 失败: %w\", err)\n\t}\n\tif n <= 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tcandidates := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tcandidates[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 candidates[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := combinationSum(candidates, target)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tnorm := make([][]int, len(ans))\n\tfor i, row := range ans {\n\t\tcp := make([]int, len(row))\n\t\tcopy(cp, row)\n\t\tsort.Ints(cp)\n\t\tnorm[i] = cp\n\t}\n\tsort.Slice(norm, func(i, j int) bool {\n\t\treturn leetgoCmpIntSlice(norm[i], norm[j]) < 0\n\t})\n\tlines := make([]string, len(norm))\n\tfor i, row := range norm {\n\t\tparts := make([]string, len(row))\n\t\tfor j, v := range row {\n\t\t\tparts[j] = strconv.Itoa(v)\n\t\t}\n\t\tlines[i] = strings.Join(parts, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000059', '01H10000000000000000010059', $sl$generate-parentheses$sl$, $ti$括号生成$ti$, 2, $tg$["回溯", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

数字 $n$ 代表生成括号的对数，请你设计一个函数（或程序），用于生成所有由 $n$ 对括号组成的**有效**（括号合法匹配）括号组合。

- 在 **ACM 模式**下，每行输出一个有效括号字符串，按 ASCII 字典序升序排列（注意 `'('` 的 ASCII 码小于 `')'`）。
- 在**核心代码模式**下，判题驱动会自动将返回的字符串列表按 ASCII 字典序排序后再校验，你的函数可以按任意顺序返回所有有效组合。

## 输入格式

输入仅一行，包含一个正整数 $n$，表示括号的对数。

## 输出格式

输出共若干行（第 $n$ 个卡特兰数 $\frac{1}{n+1}\binom{2n}{n}$ 行），每行一个长度为 $2n$ 的有效括号字符串，按 ASCII 字典序升序排列。

## 数据范围

- $1 \le n \le 8$

## 提示

回溯过程中维护当前已放入的左括号数 `left` 与右括号数 `right`：只要 `left < n` 就可以放 `'('`，只要 `right < left` 就可以放 `')'`。先尝试放 `'('` 再尝试放 `')'`，恰好会按 ASCII 字典序生成全部合法括号串。$st$,
     $tp${"python": "class Solution:\n    def generateParenthesis(self, n: int) -> list[str]:\n        pass\n", "go": "func generateParenthesis(n int) []string {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 1:\n        raise ValueError(\"输入必须包含单个整数 n\")\n    n = int(tokens[0])\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"generateParenthesis\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 generateParenthesis 方法\")\n    ans = fn(n)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是字符串列表\")\n    norm = sorted(str(s) for s in ans)\n    return \"\\n\".join(norm)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 1 {\n\t\treturn \"\", fmt.Errorf(\"输入必须包含单个整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tans := generateParenthesis(n)\n\tnorm := make([]string, len(ans))\n\tcopy(norm, ans)\n\tsort.Strings(norm)\n\treturn strings.Join(norm, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000060', '01H10000000000000000010060', $sl$word-search$sl$, $ti$单词搜索$ti$, 2, $tg$["回溯", "矩阵"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个 $m \times n$ 的二维字符网格 `board` 和一个字符串单词 `word`。如果 `word` 存在于网格中，返回 `true`；否则，返回 `false`。

单词必须按照字母顺序，通过相邻的单元格内的字母构成，其中“相邻”单元格是那些水平相邻或垂直相邻（四连通）的单元格。同一个单元格内的字母不允许被重复使用。

## 输入格式

第一行包含两个正整数 $m$ 和 $n$，表示网格的行数与列数。

接下来 $m$ 行，每行包含一个长度为 $n$ 且仅由英文字母组成的字符串（不含空格）。

最后一行包含目标单词 `word`（仅由英文字母组成）。

## 输出格式

输出一行一个字符串：如果网格中存在拼出 `word` 的路径，输出 `true`；否则输出 `false`。

## 数据范围

- $1 \le m, n \le 10$
- $1 \le |\text{word}| \le 15$
- `board` 与 `word` 仅由大小写英文字母组成（区分大小写）

## 提示

从每个匹配 `word[0]` 的格子出发进行深度优先回溯，进入格子时临时将字符替换为占位符（如 `'#'`）以标记已访问，回溯离开时再恢复原字符。搜索前可先统计字符频次剪枝，或比较首尾字符出现次数以减少分支爆炸。$st$,
     $tp${"python": "class Solution:\n    def exist(self, board: list[list[str]], word: str) -> bool:\n        pass\n", "go": "func exist(board [][]byte, word string) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 3:\n        raise ValueError(\"输入至少需要 m、n、网格行和 word\")\n    m, n = int(tokens[0]), int(tokens[1])\n    if m <= 0 or n <= 0 or len(tokens) != 2 + m + 1:\n        raise ValueError(f\"输入数量与 m={m} 不匹配\")\n    board = []\n    for i in range(m):\n        row = tokens[2 + i]\n        if len(row) != n:\n            raise ValueError(f\"第 {i} 行长度应为 {n}，实际为 {len(row)}\")\n        board.append(list(row))\n    word = tokens[2 + m]\n    cls = getattr(mod, \"Solution\", None)\n    if cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    fn = getattr(cls(), \"exist\", None)\n    if fn is None:\n        raise ValueError(\"请在 Solution 类中实现 exist 方法\")\n    return \"true\" if bool(fn(board, word)) else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 3 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 m、n、网格行和 word\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif m <= 0 || n <= 0 || len(fields) != 2+m+1 {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 m=%d 不匹配\", m)\n\t}\n\tboard := make([][]byte, m)\n\tfor i := 0; i < m; i++ {\n\t\tif len(fields[2+i]) != n {\n\t\t\treturn \"\", fmt.Errorf(\"第 %d 行长度应为 %d\", i, n)\n\t\t}\n\t\tboard[i] = []byte(fields[2+i])\n\t}\n\tword := fields[2+m]\n\tif exist(board, word) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000061', '01H10000000000000000010061', $sl$palindrome-partitioning$sl$, $ti$分割回文串$ti$, 2, $tg$["回溯", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个仅由小写英文字母组成的非空字符串 $s$，请你将 $s$ 分割成若干个连续子串，使得每个子串都是**回文串**。

请你找出 $s$ 的所有合法回文分割方案，并按字典序升序输出。

- 在 **ACM 模式**下，每行输出一种分割方案，同一方案内的各回文子串用单个空格分隔。
- 在 **核心代码模式**下，请实现 `partition(s)`，返回所有合法的回文子串列表。

## 输入格式

输入仅一行，包含一个由小写英文字母组成的字符串 $s$。

## 输出格式

输出若干行，每行表示一种合法的分割方案，各回文子串之间用单个空格分隔。

所有分割方案按照整行字符串的 ASCII 字典序（等价于按子串序列的字典序）升序输出。

## 数据范围

- $1 \le |s| \le 12$
- $s$ 仅包含小写英文字母。

## 提示

可以先用动态规划在 $O(|s|^2)$ 时间内预处理出所有区间 $[i, j]$ 是否为回文串，再使用回溯搜索所有分割方案。$st$,
     $tp${"python": "class Solution:\n    def partition(self, s: str) -> list[list[str]]:\n        pass\n", "go": "func partition(s string) [][]string {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 1:\n        raise ValueError(\"输入必须包含单个非空字符串 s\")\n    s = tokens[0]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"partition\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 partition 方法\")\n    ans = method(s)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是二维字符串列表\")\n    lines = []\n    for part in ans:\n        if not isinstance(part, (list, tuple)) or not part:\n            raise ValueError(\"每个分割方案必须是非空字符串列表\")\n        strs = [str(x) for x in part]\n        lines.append(\" \".join(strs))\n    lines.sort()\n    return \"\\n\".join(lines)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 1 {\n\t\treturn \"\", fmt.Errorf(\"输入必须包含单个非空字符串 s\")\n\t}\n\tans := partition(fields[0])\n\tlines := make([]string, 0, len(ans))\n\tfor _, part := range ans {\n\t\tif len(part) == 0 {\n\t\t\treturn \"\", fmt.Errorf(\"每个分割方案必须是非空字符串切片\")\n\t\t}\n\t\tlines = append(lines, strings.Join(part, \" \"))\n\t}\n\tsort.Strings(lines)\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000062', '01H10000000000000000010062', $sl$n-queens$sl$, $ti$N 皇后$ti$, 3, $tg$["回溯"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

按照国际象棋的规则，皇后可以攻击与之处在同一行、同一列或同一斜线上的棋子。

**$n$ 皇后问题**研究的是如何将 $n$ 个皇后放置在 $n \times n$ 的棋盘上，并且使皇后彼此之间不能相互攻击。

给定正整数 $n$，请你找出所有不同的 $n$ 皇后问题的合法放置方案。

- 在 **ACM 模式**下，为便于确定性比对，约定每个解表示为一行 $n$ 个 $0$-based 列下标 $c_0, c_1, \dots, c_{n-1}$（其中 $c_i$ 表示第 $i$ 行皇后所在的列），全部解按字典序升序输出；若无解，输出 `EMPTY`。
- 在 **核心代码模式**下，请实现 `solveNQueens(n)`，返回所有棋盘布局（每行由 `'Q'` 和 `'.'` 组成，判题环境会自动将棋盘转为上述规范列下标并排序比对）。

## 输入格式

输入仅一行，包含一个正整数 $n$。

## 输出格式

若有合法解，每行输出一个解，包含 $n$ 个用单个空格分隔的整数 $c_0\ c_1\ \dots\ c_{n-1}$，所有解按字典序升序排列。

若不存在任何合法解，输出一行 `EMPTY`。

## 数据范围

- $1 \le n \le 9$

## 提示

逐行放置皇后即可天然保证每行恰有一个皇后，只需用列数组和两条对角线集合（$r - c$ 与 $r + c$）进行冲突剪枝。$st$,
     $tp${"python": "class Solution:\n    def solveNQueens(self, n: int) -> list[list[str]]:\n        pass\n", "go": "func solveNQueens(n int) [][]string {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 1:\n        raise ValueError(\"输入必须包含单个整数 n\")\n    n = int(tokens[0])\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"solveNQueens\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 solveNQueens 方法\")\n    ans = method(n)\n    if not isinstance(ans, (list, tuple)):\n        raise ValueError(\"返回值必须是二维字符串列表\")\n    if not ans:\n        return \"EMPTY\"\n    parsed = []\n    for board in ans:\n        if not isinstance(board, (list, tuple)) or len(board) != n:\n            raise ValueError(f\"每个棋盘必须包含 {n} 行\")\n        cols = []\n        for row in board:\n            if not isinstance(row, str) or len(row) != n or row.count(\"Q\") != 1 or row.count(\".\") != n - 1:\n                raise ValueError(\"棋盘每行必须是长度为 n、仅含一个 Q 和其余为 . 的字符串\")\n            cols.append(row.index(\"Q\"))\n        parsed.append(tuple(cols))\n    parsed.sort()\n    return \"\\n\".join(\" \".join(str(c) for c in cols) for cols in parsed)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 1 {\n\t\treturn \"\", fmt.Errorf(\"输入必须包含单个整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tans := solveNQueens(n)\n\tif len(ans) == 0 {\n\t\treturn \"EMPTY\", nil\n\t}\n\tparsed := make([][]int, 0, len(ans))\n\tfor _, board := range ans {\n\t\tif len(board) != n {\n\t\t\treturn \"\", fmt.Errorf(\"每个棋盘必须包含 %d 行\", n)\n\t\t}\n\t\tcols := make([]int, n)\n\t\tfor r, row := range board {\n\t\t\tif len(row) != n {\n\t\t\t\treturn \"\", fmt.Errorf(\"棋盘第 %d 行长度不为 %d\", r, n)\n\t\t\t}\n\t\t\tqIdx := -1\n\t\t\tfor c := range n {\n\t\t\t\tif row[c] == 'Q' {\n\t\t\t\t\tif qIdx != -1 {\n\t\t\t\t\t\treturn \"\", fmt.Errorf(\"棋盘第 %d 行包含多个 Q\", r)\n\t\t\t\t\t}\n\t\t\t\t\tqIdx = c\n\t\t\t\t} else if row[c] != '.' {\n\t\t\t\t\treturn \"\", fmt.Errorf(\"棋盘包含非法字符 %c\", row[c])\n\t\t\t\t}\n\t\t\t}\n\t\t\tif qIdx == -1 {\n\t\t\t\treturn \"\", fmt.Errorf(\"棋盘第 %d 行缺少 Q\", r)\n\t\t\t}\n\t\t\tcols[r] = qIdx\n\t\t}\n\t\tparsed = append(parsed, cols)\n\t}\n\tsort.Slice(parsed, func(i, j int) bool {\n\t\tfor k := range n {\n\t\t\tif parsed[i][k] != parsed[j][k] {\n\t\t\t\treturn parsed[i][k] < parsed[j][k]\n\t\t\t}\n\t\t}\n\t\treturn false\n\t})\n\tlines := make([]string, len(parsed))\n\tfor i, cols := range parsed {\n\t\tparts := make([]string, n)\n\t\tfor k, c := range cols {\n\t\t\tparts[k] = strconv.Itoa(c)\n\t\t}\n\t\tlines[i] = strings.Join(parts, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000063', '01H10000000000000000010063', $sl$search-insert-position$sl$, $ti$搜索插入位置$ti$, 1, $tg$["二分查找", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的严格升序整数数组 $a_0, a_1, \dots, a_{n-1}$ 和一个目标值 $\text{target}$。请你在数组中找到目标值，并返回其 $0$-based 下标；如果目标值不存在于数组中，返回它将会被按顺序插入的位置（即第一个大于等于 $\text{target}$ 的元素下标，若均小于 $\text{target}$ 则为 $n$）。

请设计时间复杂度为 $O(\log n)$ 的算法解决此问题。

## 输入格式

第一行包含两个整数 $n$ 和 $\text{target}$，分别表示数组长度和目标值。

第二行包含 $n$ 个严格升序排列的整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示目标值的 $0$-based 下标或应插入的位置。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le a_i, \text{target} \le 10^9$
- $a$ 为无重复元素的严格升序数组

## 提示

该问题等价于在升序数组中求 $\text{target}$ 的下界（`lower_bound`），即满足 $a_i \ge \text{target}$ 的最小下标 $i$。$st$,
     $tp${"python": "class Solution:\n    def searchInsert(self, nums: list[int], target: int) -> int:\n        pass\n", "go": "func searchInsert(nums []int, target int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 n 和 target 两个整数\")\n    n, target = int(tokens[0]), int(tokens[1])\n    if len(tokens) != 2 + n:\n        raise ValueError(f\"期望 {2 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"searchInsert\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 searchInsert 方法\")\n    return str(int(method(nums, target)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 n 和 target 两个整数\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\ttarget, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 target 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(searchInsert(nums, target)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000064', '01H10000000000000000010064', $sl$search-a-2d-matrix$sl$, $ti$搜索二维矩阵$ti$, 2, $tg$["二分查找", "矩阵"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个满足下述两条性质的 $m \times n$ 整数矩阵：

1. 每行中的整数从左到右按非严格递增顺序排列；
2. 每行的第一个整数严格大于前一行的最后一个整数。

给定一个目标整数 $\text{target}$，如果 $\text{target}$ 存在于矩阵中，输出 `true`；否则输出 `false`。

## 输入格式

第一行包含三个整数 $m$、$n$ 和 $\text{target}$，分别表示矩阵行数、列数和目标值。

接下来 $m$ 行，每行包含 $n$ 个整数，表示矩阵中的元素，相邻整数之间用空格分隔。

## 输出格式

输出一行字符串：`true` 或 `false`。

## 数据范围

- $1 \le m, n \le 300$
- $-10^9 \le \text{matrix}[i][j], \text{target} \le 10^9$

## 提示

如果将二维矩阵按行优先顺序展平，它恰好构成一个长度为 $m \times n$ 的有序一维数组，可直接通过一维二分查找定位。$st$,
     $tp${"python": "class Solution:\n    def searchMatrix(self, matrix: list[list[int]], target: int) -> bool:\n        pass\n", "go": "func searchMatrix(matrix [][]int, target int) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 3:\n        raise ValueError(\"输入至少需要 m, n 和 target 三个整数\")\n    m, n, target = int(tokens[0]), int(tokens[1]), int(tokens[2])\n    if len(tokens) != 3 + m * n:\n        raise ValueError(f\"期望 {3 + m * n} 个整数，实际收到 {len(tokens)} 个\")\n    matrix = []\n    pos = 3\n    for _ in range(m):\n        matrix.append([int(tokens[pos + j]) for j in range(n)])\n        pos += n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"searchMatrix\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 searchMatrix 方法\")\n    return \"true\" if method(matrix, target) else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 3 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 m, n 和 target 三个整数\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\ttarget, err := strconv.Atoi(fields[2])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 target 失败: %w\", err)\n\t}\n\tif m < 1 || n < 1 || len(fields) != 3+m*n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 m=%d, n=%d 不匹配\", m, n)\n\t}\n\tmatrix := make([][]int, m)\n\tpos := 3\n\tfor i := range m {\n\t\tmatrix[i] = make([]int, n)\n\t\tfor j := range n {\n\t\t\tmatrix[i][j], err = strconv.Atoi(fields[pos])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析矩阵元素失败: %w\", err)\n\t\t\t}\n\t\t\tpos++\n\t\t}\n\t}\n\tif searchMatrix(matrix, target) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000065', '01H10000000000000000010065', $sl$find-first-and-last-position-in-sorted-array$sl$, $ti$在排序数组中查找元素的第一个和最后一个位置$ti$, 2, $tg$["二分查找", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的按非递减顺序排列的整数数组 $a_0, a_1, \dots, a_{n-1}$，以及一个目标值 $\text{target}$。

请你找出给定目标值在数组中的开始位置和结束位置（$0$-based 下标）。如果数组中不存在目标值 $\text{target}$，则输出 `-1 -1`。

请设计时间复杂度为 $O(\log n)$ 的算法解决此问题。

## 输入格式

第一行包含两个整数 $n$ 和 $\text{target}$，分别表示数组长度和目标值。

若 $n > 0$，第二行包含 $n$ 个非递减排列的整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一行两个整数，分别表示 $\text{target}$ 首次出现和末次出现的 $0$-based 下标；若不存在则输出 `-1 -1`。

## 数据范围

- $0 \le n \le 10^5$
- $-10^9 \le a_i, \text{target} \le 10^9$
- $a_0 \le a_1 \le \dots \le a_{n-1}$

## 提示

分别使用二分查找寻找第一个大于等于 $\text{target}$ 的位置以及第一个严格大于 $\text{target}$ 的位置即可在 $O(\log n)$ 时间内完成。$st$,
     $tp${"python": "class Solution:\n    def searchRange(self, nums: list[int], target: int) -> list[int]:\n        pass\n", "go": "func searchRange(nums []int, target int) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 n 和 target 两个整数\")\n    n, target = int(tokens[0]), int(tokens[1])\n    if len(tokens) != 2 + n:\n        raise ValueError(f\"期望 {2 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"searchRange\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 searchRange 方法\")\n    ans = method(nums, target)\n    if not isinstance(ans, (list, tuple)) or len(ans) != 2:\n        raise ValueError(\"返回值必须是包含两个整数下标的列表\")\n    return f\"{int(ans[0])} {int(ans[1])}\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 n 和 target 两个整数\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\ttarget, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 target 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := searchRange(nums, target)\n\tif len(ans) != 2 {\n\t\treturn \"\", fmt.Errorf(\"返回值必须是长度为 2 的切片\")\n\t}\n\treturn fmt.Sprintf(\"%d %d\", ans[0], ans[1]), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000066', '01H10000000000000000010066', $sl$search-in-rotated-sorted-array$sl$, $ti$搜索旋转排序数组$ti$, 2, $tg$["二分查找", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

整数数组 `nums` 在预先未知的某个下标 $k$（$0 \le k < n$）上进行了左旋转，得到数组：

$$
[\text{nums}[k], \text{nums}[k+1], \dots, \text{nums}[n-1], \text{nums}[0], \text{nums}[1], \dots, \text{nums}[k-1]]
$$

原数组中所有元素**互不相同**且按严格升序排列。

给定旋转后的数组及目标整数 $\text{target}$，如果 $\text{target}$ 存在于数组中，输出其 $0$-based 下标，否则输出 `-1`。要求时间复杂度为 $O(\log n)$。

## 输入格式

第一行包含两个整数 $n$ 和 $\text{target}$，分别表示数组长度和目标值。

第二行包含 $n$ 个互不相同的整数，表示旋转后的升序数组，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示 $\text{target}$ 的 $0$-based 下标；若不存在则输出 `-1`。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le \text{nums}[i], \text{target} \le 10^9$
- 数组中所有元素互不相同

## 提示

每次将当前区间一分为二时，左右两半至少有一半是完全单调递增的，据此判断 $\text{target}$ 落在哪一侧。$st$,
     $tp${"python": "class Solution:\n    def search(self, nums: list[int], target: int) -> int:\n        pass\n", "go": "func search(nums []int, target int) int {\n\treturn -1\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 n 和 target 两个整数\")\n    n, target = int(tokens[0]), int(tokens[1])\n    if len(tokens) != 2 + n:\n        raise ValueError(f\"期望 {2 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"search\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 search 方法\")\n    return str(int(method(nums, target)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 n 和 target 两个整数\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\ttarget, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 target 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(search(nums, target)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000067', '01H10000000000000000010067', $sl$find-minimum-in-rotated-sorted-array$sl$, $ti$寻找旋转排序数组中的最小值$ti$, 2, $tg$["二分查找", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

已知一个长度为 $n$、元素**互不相同**的严格升序数组经过了 $1$ 到 $n$ 次旋转（相当于将数组首部若干元素循环移到末尾）。

请你找出并返回该旋转排序数组中的最小元素。要求时间复杂度为 $O(\log n)$。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个互不相同的整数，表示旋转后的数组，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示数组中的最小元素。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le \text{nums}[i] \le 10^9$
- 数组中所有元素互不相同

## 提示

将中点元素 `nums[mid]` 与当前区间右端点 `nums[hi]` 进行比较，可以判断最小值位于哪一侧。$st$,
     $tp${"python": "class Solution:\n    def findMin(self, nums: list[int]) -> int:\n        pass\n", "go": "func findMin(nums []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if len(tokens) != 1 + n:\n        raise ValueError(f\"期望 {1 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"findMin\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 findMin 方法\")\n    return str(int(method(nums)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(findMin(nums)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000068', '01H10000000000000000010068', $sl$median-of-two-sorted-arrays$sl$, $ti$寻找两个正序数组的中位数$ti$, 3, $tg$["二分查找", "分治"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定两个大小分别为 $m$ 和 $n$ 的非递减（正序）整数数组 `nums1` 和 `nums2`（保证至少有一个数组非空）。请你找出并返回这两个正序数组合并后的**中位数**。

请设计时间复杂度为 $O(\log(\min(m, n)))$ 的算法解决此问题。

## 输入格式

第一行包含两个非负整数 $m$ 和 $n$，分别表示 `nums1` 和 `nums2` 的长度。

第二行包含 $m$ 个非递减整数表示 `nums1`（当 $m = 0$ 时该行为空）。

第三行包含 $n$ 个非递减整数表示 `nums2`（当 $n = 0$ 时该行为空）。

## 输出格式

输出一行一个浮点数，严格保留 **$1$ 位小数**（即 `%.1f` 格式，例如 `2.0` 或 `2.5`）。

## 数据范围

- $0 \le m, n \le 10^5$
- $1 \le m + n \le 2 \times 10^5$
- $-10^9 \le \text{nums1}[i], \text{nums2}[j] \le 10^9$

## 提示

在较短的数组上二分划分位置 $i$，即可唯一确定较长数组的划分位置 $j = \lfloor (m + n + 1) / 2 \rfloor - i$，使左半部分元素总数固定且所有左半元素均不大于右半元素。$st$,
     $tp${"python": "class Solution:\n    def findMedianSortedArrays(self, nums1: list[int], nums2: list[int]) -> float:\n        pass\n", "go": "func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 m 和 n 两个整数\")\n    m, n = int(tokens[0]), int(tokens[1])\n    if m < 0 or n < 0 or len(tokens) != 2 + m + n:\n        raise ValueError(f\"期望 {2 + m + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums1 = [int(tokens[2 + i]) for i in range(m)]\n    nums2 = [int(tokens[2 + m + j]) for j in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"findMedianSortedArrays\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 findMedianSortedArrays 方法\")\n    ans = float(method(nums1, nums2))\n    if ans == 0.0:\n        ans = 0.0\n    return f\"{ans:.1f}\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 m 和 n 两个整数\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif m < 0 || n < 0 || m+n < 1 || len(fields) != 2+m+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 m=%d, n=%d 不匹配\", m, n)\n\t}\n\tnums1 := make([]int, m)\n\tfor i := range m {\n\t\tnums1[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums1[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tnums2 := make([]int, n)\n\tfor j := range n {\n\t\tnums2[j], err = strconv.Atoi(fields[2+m+j])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums2[%d] 失败: %w\", j, err)\n\t\t}\n\t}\n\tans := findMedianSortedArrays(nums1, nums2)\n\tif ans == 0 {\n\t\tans = 0\n\t}\n\treturn fmt.Sprintf(\"%.1f\", ans), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000069', '01H10000000000000000010069', $sl$valid-parentheses$sl$, $ti$有效的括号$ti$, 1, $tg$["栈", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个只包括 `'('`、`')'`、`'{'`、`'}'`、`'['`、`']'` 的非空字符串 $s$，判断该字符串是否有效。

有效字符串需满足：

1. 左括号必须用相同类型的右括号闭合；
2. 左括号必须以正确的顺序闭合；
3. 每个右括号都有一个对应的相同类型的左括号。

若字符串有效，输出 `true`；否则输出 `false`。

## 输入格式

输入仅一行，包含一个只由 `()[]{}` 组成的字符串 $s$。

## 输出格式

输出一行字符串：`true` 或 `false`。

## 数据范围

- $1 \le |s| \le 10^5$
- $s$ 仅由 `'('`、`')'`、`'['`、`']'`、`'{'`、`'}'` 构成

## 提示

遇到左括号时将其压栈，遇到右括号时检查栈顶是否为匹配的左括号并弹栈。$st$,
     $tp${"python": "class Solution:\n    def isValid(self, s: str) -> bool:\n        pass\n", "go": "func isValid(s string) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 1:\n        raise ValueError(\"输入必须包含单个括号字符串\")\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"isValid\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 isValid 方法\")\n    return \"true\" if method(tokens[0]) else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 1 {\n\t\treturn \"\", fmt.Errorf(\"输入必须包含单个括号字符串\")\n\t}\n\tif isValid(fields[0]) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000070', '01H10000000000000000010070', $sl$min-stack$sl$, $ti$最小栈$ti$, 2, $tg$["栈", "设计"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

设计一个支持在常数时间 $O(1)$ 内完成压栈、弹栈、取栈顶以及检索最小元素操作的数据结构 `MinStack`：

- `PUSH x`：将整数 $x$ 推入栈中；
- `POP`：删除栈顶的元素；
- `TOP`：获取栈顶元素；
- `GETMIN`：检索栈中的最小元素。

- 在 **ACM 模式**下，读取指令流并按要求输出结果。
- 在 **核心代码模式**下，请实现 `MinStack` 类（Python 为 `class MinStack`，Go 为 `type MinStack struct` 及 `Constructor()`、`Push`、`Pop`、`Top`、`GetMin`）。

## 输入格式

第一行包含一个正整数 $Q$，表示操作指令的总数。

接下来 $Q$ 行，每行包含一条操作指令，格式为以下四种之一：
- `PUSH x`
- `POP`
- `TOP`
- `GETMIN`

数据保证执行 `POP`、`TOP` 和 `GETMIN` 时栈非空，且至少包含一次 `TOP` 或 `GETMIN` 查询。

## 输出格式

每遇到一次 `TOP` 或 `GETMIN` 指令，输出一行一个整数表示对应结果。

## 数据范围

- $1 \le Q \le 10^5$
- $-10^9 \le x \le 10^9$
- 所有 `POP`、`TOP`、`GETMIN` 操作均在非空栈上执行

## 提示

使用一个与数据栈同步入栈出栈的辅助最小栈，保存每个前缀状态下的当前最小值，即可使四种操作均为严格 $O(1)$。$st$,
     $tp${"python": "class MinStack:\n    def __init__(self) -> None:\n        pass\n\n    def push(self, val: int) -> None:\n        pass\n\n    def pop(self) -> None:\n        pass\n\n    def top(self) -> int:\n        pass\n\n    def getMin(self) -> int:\n        pass\n", "go": "type MinStack struct {\n}\n\nfunc Constructor() MinStack {\n\treturn MinStack{}\n}\n\nfunc (this *MinStack) Push(val int) {\n}\n\nfunc (this *MinStack) Pop() {\n}\n\nfunc (this *MinStack) Top() int {\n\treturn 0\n}\n\nfunc (this *MinStack) GetMin() int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    lines = [line.strip() for line in raw_input.splitlines() if line.strip()]\n    if not lines:\n        raise ValueError(\"输入第一行必须包含操作数 Q\")\n    q = int(lines[0])\n    if len(lines) != 1 + q:\n        raise ValueError(f\"期望 {q} 条指令，实际收到 {len(lines) - 1} 条\")\n    cls = getattr(mod, \"MinStack\", None)\n    if cls is None:\n        raise ValueError(\"请定义 MinStack 类\")\n    st = cls()\n    out = []\n    for line in lines[1:]:\n        parts = line.split()\n        op = parts[0]\n        if op == \"PUSH\":\n            st.push(int(parts[1]))\n        elif op == \"POP\":\n            st.pop()\n        elif op == \"TOP\":\n            out.append(str(int(st.top())))\n        elif op == \"GETMIN\":\n            out.append(str(int(st.getMin())))\n        else:\n            raise ValueError(f\"未知指令: {op}\")\n    return \"\\n\".join(out)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tlines := make([]string, 0)\n\tfor _, line := range strings.Split(strings.ReplaceAll(raw, \"\\r\\n\", \"\\n\"), \"\\n\") {\n\t\ttrimmed := strings.TrimSpace(line)\n\t\tif trimmed != \"\" {\n\t\t\tlines = append(lines, trimmed)\n\t\t}\n\t}\n\tif len(lines) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含操作数 Q\")\n\t}\n\tq, err := strconv.Atoi(lines[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 Q 失败: %w\", err)\n\t}\n\tif len(lines) != 1+q {\n\t\treturn \"\", fmt.Errorf(\"期望 %d 条指令，实际收到 %d 条\", q, len(lines)-1)\n\t}\n\tst := Constructor()\n\tvar out []string\n\tfor _, line := range lines[1:] {\n\t\tparts := strings.Fields(line)\n\t\tswitch parts[0] {\n\t\tcase \"PUSH\":\n\t\t\tif len(parts) != 2 {\n\t\t\t\treturn \"\", fmt.Errorf(\"PUSH 指令缺少参数\")\n\t\t\t}\n\t\t\tv, err := strconv.Atoi(parts[1])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析 PUSH 参数失败: %w\", err)\n\t\t\t}\n\t\t\tst.Push(v)\n\t\tcase \"POP\":\n\t\t\tst.Pop()\n\t\tcase \"TOP\":\n\t\t\tout = append(out, strconv.Itoa(st.Top()))\n\t\tcase \"GETMIN\":\n\t\t\tout = append(out, strconv.Itoa(st.GetMin()))\n\t\tdefault:\n\t\t\treturn \"\", fmt.Errorf(\"未知指令: %s\", parts[0])\n\t\t}\n\t}\n\treturn strings.Join(out, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000071', '01H10000000000000000010071', $sl$decode-string$sl$, $ti$字符串解码$ti$, 2, $tg$["栈", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个经过编码的字符串 $s$，请你返回它解码后的字符串。

编码规则为 `k[encoded_string]`，表示方括号内部的 `encoded_string` 正好重复 $k$ 次。注意 $k$ 保证为正整数。

你可以认为输入字符串总是有效的：输入中不包含额外空格，且原始数据不包含任何数字，所有数字只表示重复次数 $k$（例如不会出现类似 `3a` 或 `2[4]` 的输入）。题目保证解码后的字符串长度不超过 $32768$（即 $32\text{ KiB}$）。

## 输入格式

输入只有一行，包含一个合法的编码字符串 $s$。

## 输出格式

输出一行，表示解码后的字符串。

## 数据范围

- $1 \le |s| \le 1000$
- $s$ 仅由小写英文字母、数字 `0`–`9` 以及方括号 `[`、`]` 组成
- 所有重复次数 $k$ 满足 $1 \le k \le 1000$
- 解码后字符串长度不超过 $32768$

## 提示

由于编码结构支持多层嵌套，每遇到 `[` 时可以将当前的重复次数与已构造的前缀字符串压入栈中，待遇到匹配的 `]` 时出栈并按次数拼接。$st$,
     $tp${"python": "class Solution:\n    def decodeString(self, s: str) -> str:\n        pass\n", "go": "func decodeString(s string) string {\n\treturn \"\"\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 1:\n        raise ValueError(\"输入应包含一个编码字符串\")\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"decodeString\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 decodeString 方法\")\n    ans = method(tokens[0])\n    if not isinstance(ans, str):\n        raise ValueError(\"返回值必须是字符串\")\n    return ans\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 1 {\n\t\treturn \"\", fmt.Errorf(\"输入应包含一个编码字符串\")\n\t}\n\treturn decodeString(fields[0]), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000072', '01H10000000000000000010072', $sl$daily-temperatures$sl$, $ti$每日温度$ti$, 2, $tg$["单调栈", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 `temperatures`，其中 `temperatures[i]` 表示第 $i$ 天的气温（$0 \le i < n$）。

对于每一天 $i$，请你计算至少需要等待多少天才能等到一个气温**严格更高**的日子；如果之后都不会出现更高的温度，则该天对应的答案为 $0$。

## 输入格式

第一行包含一个整数 $n$，表示总天数。

第二行包含 $n$ 个用空格分隔的整数 $temperatures[0], temperatures[1], \dots, temperatures[n-1]$。

## 输出格式

输出一行，包含 $n$ 个用空格分隔的整数，依次表示每一天需要等待的天数。

## 数据范围

- $1 \le n \le 10^5$
- $30 \le temperatures[i] \le 100$

## 提示

可以使用单调栈在 $O(n)$ 时间内求出每个位置右侧第一个严格大于当前元素的位置。$st$,
     $tp${"python": "class Solution:\n    def dailyTemperatures(self, temperatures: list[int]) -> list[int]:\n        pass\n", "go": "func dailyTemperatures(temperatures []int) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"期望 {1 + n} 个整数，实际收到 {len(tokens)} 个\")\n    temps = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"dailyTemperatures\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 dailyTemperatures 方法\")\n    ans = method(temps)\n    if not isinstance(ans, (list, tuple)) or len(ans) != n:\n        raise ValueError(f\"返回值长度应为 {n}\")\n    return \" \".join(str(int(x)) for x in ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\ttemps := make([]int, n)\n\tfor i := range n {\n\t\ttemps[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 temperatures[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := dailyTemperatures(temps)\n\tif len(ans) != n {\n\t\treturn \"\", fmt.Errorf(\"返回值长度应为 %d，实际为 %d\", n, len(ans))\n\t}\n\tout := make([]string, n)\n\tfor i, v := range ans {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000073', '01H10000000000000000010073', $sl$largest-rectangle-in-histogram$sl$, $ti$柱状图中最大的矩形$ti$, 3, $tg$["单调栈", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定 $n$ 个非负整数 $heights[0], heights[1], \dots, heights[n-1]$，用来表示柱状图中各个柱子的高度。每根柱子彼此相邻，且宽度均为 $1$。

请你计算并输出在该柱状图中能够勾勒出来的矩形的最大面积。

## 输入格式

第一行包含一个整数 $n$，表示柱子的数量。

第二行包含 $n$ 个用空格分隔的非负整数 $heights[0], heights[1], \dots, heights[n-1]$。

## 输出格式

输出一个整数，表示柱状图中能够勾勒出的最大矩形面积。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le heights[i] \le 10^9$

## 提示

最大矩形面积可能超过 $32$ 位有符号整数的范围，请使用 $64$ 位整数保存与计算面积。可使用单调递增栈在 $O(n)$ 时间内求出每根柱子作为最矮柱子时能向左右延伸的最大宽度。$st$,
     $tp${"python": "class Solution:\n    def largestRectangleArea(self, heights: list[int]) -> int:\n        pass\n", "go": "func largestRectangleArea(heights []int) int64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含 n\")\n    n = int(tokens[0])\n    if n < 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"期望 {1 + n} 个整数，实际收到 {len(tokens)} 个\")\n    heights = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"largestRectangleArea\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 largestRectangleArea 方法\")\n    return str(int(method(heights)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\theights := make([]int, n)\n\tfor i := range n {\n\t\theights[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 heights[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.FormatInt(largestRectangleArea(heights), 10), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000074', '01H10000000000000000010074', $sl$kth-largest-element$sl$, $ti$数组中的第 K 个最大元素$ti$, 2, $tg$["堆", "分治"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的未排序整数数组 `nums` 和一个整数 $k$，请你找出并输出数组中第 $k$ 个最大的元素。

请注意，你需要找的是数组按降序排序后的第 $k$ 个元素（不去重），而不是第 $k$ 个不同的元素。

## 输入格式

第一行包含两个整数 $n$ 和 $k$。

第二行包含 $n$ 个用空格分隔的整数 $nums[0], nums[1], \dots, nums[n-1]$。

## 输出格式

输出一个整数，表示数组中第 $k$ 大的元素。

## 数据范围

- $1 \le k \le n \le 10^5$
- $-10^9 \le nums[i] \le 10^9$

## 提示

可以使用大小为 $k$ 的小根堆在 $O(n \log k)$ 时间内求解，也可以借助三路划分的快速选择算法在平均 $O(n)$ 时间内完成。注意处理存在大量重复元素的情况。$st$,
     $tp${"python": "class Solution:\n    def findKthLargest(self, nums: list[int], k: int) -> int:\n        pass\n", "go": "func findKthLargest(nums []int, k int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 n 和 k\")\n    n, k = int(tokens[0]), int(tokens[1])\n    if n < 1 or len(tokens) != 2 + n:\n        raise ValueError(f\"期望 {2 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"findKthLargest\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 findKthLargest 方法\")\n    return str(int(method(nums, k)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n 和 k\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tk, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 k 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(findKthLargest(nums, k)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000075', '01H10000000000000000010075', $sl$top-k-frequent-elements$sl$, $ti$前 K 个高频元素$ti$, 2, $tg$["堆", "哈希表"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 `nums` 和一个正整数 $k$，请你找出其中出现频率最高的 $k$ 个不同整数。

为确保输出唯一确定，本题约定：
1. 若多个不同整数的出现频率相同，优先选择**数值较小**的整数；
2. 选出这 $k$ 个不同整数后，最终统一按**数值升序**排列输出（在函数模式下，评测驱动亦会对返回的 $k$ 个元素按数值升序排序后再校验）。

## 输入格式

第一行包含两个整数 $n$ 和 $k$。

第二行包含 $n$ 个用空格分隔的整数 $nums[0], nums[1], \dots, nums[n-1]$。

## 输出格式

输出一行，包含 $k$ 个用空格分隔的整数，按数值严格升序排列。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le nums[i] \le 10^9$
- $1 \le k \le m$，其中 $m$ 为数组中不同整数的个数

## 提示

先用哈希表统计每个整数的出现频次，再维护容量为 $k$ 的堆（或桶排序）选出前 $k$ 项，最后将结果按数值升序排列即可。$st$,
     $tp${"python": "class Solution:\n    def topKFrequent(self, nums: list[int], k: int) -> list[int]:\n        pass\n", "go": "func topKFrequent(nums []int, k int) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入第一行必须包含 n 和 k\")\n    n, k = int(tokens[0]), int(tokens[1])\n    if n < 1 or len(tokens) != 2 + n:\n        raise ValueError(f\"期望 {2 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[2 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"topKFrequent\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 topKFrequent 方法\")\n    ans = method(nums, k)\n    if not isinstance(ans, (list, tuple)) or len(ans) != k:\n        raise ValueError(f\"返回值必须是长度为 {k} 的整数列表\")\n    vals = sorted(int(x) for x in ans)\n    return \" \".join(str(x) for x in vals)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n 和 k\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tk, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 k 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 2+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tans := topKFrequent(nums, k)\n\tif len(ans) != k {\n\t\treturn \"\", fmt.Errorf(\"返回值长度应为 %d，实际为 %d\", k, len(ans))\n\t}\n\tout := make([]int, k)\n\tcopy(out, ans)\n\tsort.Ints(out)\n\tstrs := make([]string, k)\n\tfor i, v := range out {\n\t\tstrs[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(strs, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000076', '01H10000000000000000010076', $sl$find-median-from-data-stream$sl$, $ti$数据流的中位数$ti$, 3, $tg$["堆", "设计"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

请你设计一个支持动态向数据流中添加整数并高效查询当前中位数的数据结构 `MedianFinder`：

- `ADD x`（函数模式对应 `addNum(num)` / `AddNum(num)`）：将整数 $x$ 添加到数据流中；
- `FIND`（函数模式对应 `findMedian()` / `FindMedian()`）：返回目前为止所有已添加元素的中位数。

如果当前元素总数为奇数，中位数为排序后正中间的那个整数；如果为偶数，中位数为中间两个数的算术平均值。所有查询结果均严格保留 $1$ 位小数输出（例如 `2.5` 或 `3.0`）。

## 输入格式

第一行包含一个整数 $Q$，表示操作总数。

接下来 $Q$ 行，每行一条指令，格式为 `ADD x` 或 `FIND`。

## 输出格式

对于每条 `FIND` 指令，输出一行保留 $1$ 位小数的中位数（`%.1f` 格式）。

## 数据范围

- $1 \le Q \le 10^5$
- $-10^9 \le x \le 10^9$
- 保证每次执行 `FIND` 指令时，数据流中至少包含一个元素
- 保证至少存在一次 `FIND` 指令

## 提示

可以使用“对顶堆”维护有序序列的两半：一个大根堆保存较小的一半元素，一个小根堆保存较大的一半元素，并始终保持两堆大小差不超过 $1$。$st$,
     $tp${"python": "class MedianFinder:\n    def __init__(self):\n        pass\n\n    def addNum(self, num: int) -> None:\n        pass\n\n    def findMedian(self) -> float:\n        pass\n", "go": "type MedianFinder struct {\n}\n\nfunc Constructor() MedianFinder {\n\treturn MedianFinder{}\n}\n\nfunc (this *MedianFinder) AddNum(num int) {\n}\n\nfunc (this *MedianFinder) FindMedian() float64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含操作数 Q\")\n    q = int(tokens[0])\n    cls = getattr(mod, \"MedianFinder\", None)\n    if cls is None:\n        raise ValueError(\"请定义 MedianFinder 类\")\n    mf = cls()\n    out = []\n    pos = 1\n    for step in range(q):\n        if pos >= len(tokens):\n            raise ValueError(f\"第 {step + 1} 条指令缺失\")\n        op = tokens[pos]\n        pos += 1\n        if op == \"ADD\":\n            if pos >= len(tokens):\n                raise ValueError(\"ADD 指令缺少参数\")\n            x = int(tokens[pos])\n            pos += 1\n            mf.addNum(x)\n        elif op == \"FIND\":\n            val = float(mf.findMedian())\n            if val == 0.0:\n                val = 0.0\n            out.append(f\"{val:.1f}\")\n        else:\n            raise ValueError(f\"未知指令: {op}\")\n    if pos != len(tokens):\n        raise ValueError(\"存在多余的输入数据\")\n    return \"\\n\".join(out)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含操作数 Q\")\n\t}\n\tq, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 Q 失败: %w\", err)\n\t}\n\tmf := Constructor()\n\tout := make([]string, 0)\n\tpos := 1\n\tfor step := 0; step < q; step++ {\n\t\tif pos >= len(fields) {\n\t\t\treturn \"\", fmt.Errorf(\"第 %d 条指令缺失\", step+1)\n\t\t}\n\t\top := fields[pos]\n\t\tpos++\n\t\tswitch op {\n\t\tcase \"ADD\":\n\t\t\tif pos >= len(fields) {\n\t\t\t\treturn \"\", fmt.Errorf(\"ADD 指令缺少参数\")\n\t\t\t}\n\t\t\tx, err := strconv.Atoi(fields[pos])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析 ADD 参数失败: %w\", err)\n\t\t\t}\n\t\t\tpos++\n\t\t\tmf.AddNum(x)\n\t\tcase \"FIND\":\n\t\t\tval := mf.FindMedian()\n\t\t\tif val == 0 {\n\t\t\t\tval = 0\n\t\t\t}\n\t\t\tout = append(out, fmt.Sprintf(\"%.1f\", val))\n\t\tdefault:\n\t\t\treturn \"\", fmt.Errorf(\"未知指令: %s\", op)\n\t\t}\n\t}\n\tif pos != len(fields) {\n\t\treturn \"\", fmt.Errorf(\"存在多余的输入数据\")\n\t}\n\treturn strings.Join(out, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000077', '01H10000000000000000010077', $sl$best-time-to-buy-and-sell-stock$sl$, $ti$买卖股票的最佳时机$ti$, 1, $tg$["贪心", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的数组 `prices`，其中 `prices[i]` 表示第 $i$ 天的股票价格。

你只能选择在某一天买入这只股票，并选择在未来的某一个不同的日子卖出。请你计算你所能获取的最大利润；如果不能获取任何利润，返回 $0$。

## 输入格式

第一行包含一个整数 $n$，表示天数。

第二行包含 $n$ 个用空格分隔的非负整数 $prices[0], prices[1], \dots, prices[n-1]$。

## 输出格式

输出一个整数，表示能够获取的最大利润。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le prices[i] \le 10^9$

## 提示

遍历每天的股价时，只需记录截至当天之前出现过的历史最低买入价，就能立刻算出当天卖出的最大收益。$st$,
     $tp${"python": "class Solution:\n    def maxProfit(self, prices: list[int]) -> int:\n        pass\n", "go": "func maxProfit(prices []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含 n\")\n    n = int(tokens[0])\n    if n < 1 or len(tokens) != 1 + n:\n        raise ValueError(f\"期望 {1 + n} 个整数，实际收到 {len(tokens)} 个\")\n    prices = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"maxProfit\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 maxProfit 方法\")\n    return str(int(method(prices)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tprices := make([]int, n)\n\tfor i := range n {\n\t\tprices[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 prices[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(maxProfit(prices)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000078', '01H10000000000000000010078', $sl$jump-game$sl$, $ti$跳跃游戏$ti$, 2, $tg$["贪心", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个非负整数数组 `nums`，你最初位于数组的第一个下标 $0$。

数组中的每个元素 `nums[i]` 表示你在该位置可以跳跃的最大长度。请你判断你是否能够到达最后一个下标 $n - 1$；如果可以，输出 `true`，否则输出 `false`。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个用空格分隔的非负整数 $nums[0], nums[1], \dots, nums[n-1]$。

## 输出格式

输出一行，`true` 或 `false`。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le nums[i] \le 10^5$

## 提示

从左到右扫描时维护当前能够到达的最远下标 `farthest`；一旦当前下标 `i > farthest`，说明无法继续前进。$st$,
     $tp${"python": "class Solution:\n    def canJump(self, nums: list[int]) -> bool:\n        pass\n", "go": "func canJump(nums []int) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含 n\")\n    n = int(tokens[0])\n    if n < 1 or len(tokens) != 1 + n:\n        raise ValueError(f\"期望 {1 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"canJump\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 canJump 方法\")\n    ans = method(nums)\n    if not isinstance(ans, bool):\n        raise ValueError(\"返回值必须是 bool\")\n    return \"true\" if ans else \"false\"\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tif canJump(nums) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000079', '01H10000000000000000010079', $sl$jump-game-ii$sl$, $ti$跳跃游戏 II$ti$, 2, $tg$["贪心", "动态规划"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的非负整数数组 `nums`，你最初位于数组的下标 $0$ 处。

每个元素 `nums[i]` 表示你在下标 $i$ 处可以向后跳跃的最大长度。也就是说，如果你在下标 $i$ 处，可以跳跃到任意满足 $0 \le j \le nums[i]$ 且 $i + j < n$ 的下标 $i + j$。

题目保证一定可以到达最后一个下标 $n - 1$，请计算并输出到达下标 $n - 1$ 的最少跳跃次数。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个用空格分隔的非负整数 $nums[0], nums[1], \dots, nums[n-1]$。

## 输出格式

输出一个整数，表示到达下标 $n - 1$ 的最少跳跃次数。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le nums[i] \le 10^5$
- 题目保证从下标 $0$ 出发一定可以到达下标 $n - 1$

## 提示

按“每一跳能到达的最远边界”分层贪心推进：在当前层的区间 `[0, end]` 内扫描时同步更新下一层能到达的最远位置 `farthest`，到达 `end` 时跳跃次数加 $1$。$st$,
     $tp${"python": "class Solution:\n    def jump(self, nums: list[int]) -> int:\n        pass\n", "go": "func jump(nums []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含 n\")\n    n = int(tokens[0])\n    if n < 1 or len(tokens) != 1 + n:\n        raise ValueError(f\"期望 {1 + n} 个整数，实际收到 {len(tokens)} 个\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"jump\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 jump 方法\")\n    return str(int(method(nums)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n < 1 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(jump(nums)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000080', '01H10000000000000000010080', $sl$partition-labels$sl$, $ti$划分字母区间$ti$, 2, $tg$["贪心", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个仅由小写英文字母组成的字符串 $s$。我们要把这个字符串划分为尽可能多的连续片段，使得同一个字母最多出现在一个片段中。

注意，划分结果需要满足：将所有划分出的片段按顺序连接，得到的字符串仍然是 $s$。

请你按从左到右的顺序输出每个片段的长度。

## 输入格式

输入只有一行，包含一个非空的小写英文字母字符串 $s$。

## 输出格式

输出一行，包含若干个用空格分隔的整数，依次表示划分出的每个片段的长度。

## 数据范围

- $1 \le |s| \le 10^5$
- $s$ 仅由小写英文字母 `'a'`–`'z'` 组成

## 提示

先预处理记录每种字母在字符串中最后一次出现的下标。从左到右扫描时，当前片段的右端点至少要覆盖段内所有已出现字母的最后出现位置。$st$,
     $tp${"python": "class Solution:\n    def partitionLabels(self, s: str) -> list[int]:\n        pass\n", "go": "func partitionLabels(s string) []int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 1:\n        raise ValueError(\"输入应包含一个字符串\")\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"partitionLabels\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 partitionLabels 方法\")\n    ans = method(tokens[0])\n    if not isinstance(ans, (list, tuple)) or len(ans) == 0:\n        raise ValueError(\"返回值必须是非空整数列表\")\n    return \" \".join(str(int(x)) for x in ans)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 1 {\n\t\treturn \"\", fmt.Errorf(\"输入应包含一个字符串\")\n\t}\n\tans := partitionLabels(fields[0])\n\tif len(ans) == 0 {\n\t\treturn \"\", fmt.Errorf(\"返回值不能为空\")\n\t}\n\tout := make([]string, len(ans))\n\tfor i, v := range ans {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000081', '01H10000000000000000010081', $sl$climbing-stairs$sl$, $ti$爬楼梯$ti$, 1, $tg$["动态规划"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

假设你正在爬楼梯，需要爬到第 $n$ 级台阶。每次你可以选择向上爬 $1$ 级台阶，或者向上爬 $2$ 级台阶。

请你计算共有多少种不同的方法可以爬到楼顶（第 $n$ 级台阶）。由于答案可能非常大，请将结果对 $10^9 + 7$（即 `1000000007`）取模后输出。

## 输入格式

输入仅一行，包含一个正整数 $n$，表示楼梯的总级数。

## 输出格式

输出一个非负整数，表示爬到第 $n$ 级台阶的不同方法数对 $10^9 + 7$ 取模的结果。

## 数据范围

- $1 \le n \le 10^5$

## 提示

注意在递推计算每一步时及时对 $10^9 + 7$ 取模，避免整数溢出。$st$,
     $tp${"python": "class Solution:\n    def climbStairs(self, n: int) -> int:\n        pass\n", "go": "func climbStairs(n int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    n = int(raw_input.strip())\n    return str(mod.Solution().climbStairs(n))\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tn, err := strconv.Atoi(strings.TrimSpace(raw))\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\treturn strconv.Itoa(climbStairs(n)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000082', '01H10000000000000000010082', $sl$pascals-triangle$sl$, $ti$杨辉三角$ti$, 1, $tg$["动态规划", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个正整数 $\text{numRows}$，请你生成「杨辉三角」的前 $\text{numRows}$ 行。

在杨辉三角中，每个数是它左上方和右上方的数的和。具体地，第 $i$ 行（$0$-based，$0 \le i < \text{numRows}$）共有 $i + 1$ 个数，其中首尾元素均为 $1$，中间第 $j$ 个元素（$0 < j < i$）满足：

$$
a_{i, j} = a_{i-1, j-1} + a_{i-1, j}
$$

## 输入格式

输入仅一行，包含一个正整数 $\text{numRows}$。

## 输出格式

输出共 $\text{numRows}$ 行。第 $i$ 行输出 $i + 1$ 个整数（$0$-based），同一行内相邻两个数之间用一个空格分隔。

## 数据范围

- $1 \le \text{numRows} \le 30$

## 提示

当 $\text{numRows} = 30$ 时，杨辉三角中的最大元素不超过 $10^8$，可以直接使用 32 位有符号整数存储。$st$,
     $tp${"python": "from typing import List\n\n\nclass Solution:\n    def generate(self, numRows: int) -> List[List[int]]:\n        pass\n", "go": "func generate(numRows int) [][]int {\n\treturn nil\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    num_rows = int(raw_input.strip())\n    rows = mod.Solution().generate(num_rows)\n    return \"\\n\".join(\" \".join(str(x) for x in row) for row in rows)\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tnumRows, err := strconv.Atoi(strings.TrimSpace(raw))\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\trows := generate(numRows)\n\tlines := make([]string, len(rows))\n\tfor i, row := range rows {\n\t\tparts := make([]string, len(row))\n\t\tfor j, v := range row {\n\t\t\tparts[j] = strconv.Itoa(v)\n\t\t}\n\t\tlines[i] = strings.Join(parts, \" \")\n\t}\n\treturn strings.Join(lines, \"\\n\"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000083', '01H10000000000000000010083', $sl$house-robber$sl$, $ti$打家劫舍$ti$, 2, $tg$["动态规划"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

你是一个专业的小偷，计划偷窃沿街的房屋。每间房内都藏有一定的现金，第 $i$ 间房屋存放的非负金额为 $a_i$。

相邻的房屋装有相互连通的防盗系统，如果两间相邻的房屋在同一晚上被小偷闯入，系统会自动报警。请你计算在不触动警报装置的情况下，一晚能够偷窃到的最高总金额。

## 输入格式

第一行包含一个正整数 $n$，表示房屋的数量。

第二行包含 $n$ 个非负整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示能够偷窃到的最高总金额。

## 数据范围

- $1 \le n \le 10^5$
- $0 \le a_i \le 10^9$

## 提示

最高总金额可能超出 32 位有符号整数范围，请使用 64 位有符号整数（如 Go 的 `int64`）进行计算和存储。$st$,
     $tp${"python": "from typing import List\n\n\nclass Solution:\n    def rob(self, nums: List[int]) -> int:\n        pass\n", "go": "func rob(nums []int) int64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = list(map(int, raw_input.split()))\n    n = tokens[0]\n    nums = tokens[1 : 1 + n]\n    return str(mod.Solution().rob(nums))\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tv, err := strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t\tnums[i] = v\n\t}\n\treturn strconv.FormatInt(rob(nums), 10), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000084', '01H10000000000000000010084', $sl$perfect-squares$sl$, $ti$完全平方数$ti$, 2, $tg$["动态规划", "数学"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个正整数 $n$，返回和为 $n$ 的完全平方数的最少数量。

完全平方数是一个整数，其值等于另一个整数的平方；换句话说，其值等于一个整数自乘的积。例如，$1, 4, 9, 16$ 都是完全平方数，而 $3$ 和 $11$ 不是。

## 输入格式

输入仅一行，包含一个正整数 $n$。

## 输出格式

输出一个整数，表示组成和为 $n$ 的完全平方数的最少数量。

## 数据范围

- $1 \le n \le 10^5$

## 提示

本题数据范围较大（$n \le 10^5$），若使用普通 $O(n\sqrt{n})$ 动态规划，需注意常数优化；也可以结合 BFS 或拉格朗日四平方和定理做到更低复杂度。$st$,
     $tp${"python": "class Solution:\n    def numSquares(self, n: int) -> int:\n        pass\n", "go": "func numSquares(n int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    n = int(raw_input.strip())\n    return str(mod.Solution().numSquares(n))\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tn, err := strconv.Atoi(strings.TrimSpace(raw))\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\treturn strconv.Itoa(numSquares(n)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000085', '01H10000000000000000010085', $sl$coin-change$sl$, $ti$零钱兑换$ti$, 2, $tg$["动态规划", "背包"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个包含 $m$ 种不同面额硬币的整数数组 $\text{coins}$ 以及一个非负总金额 $\text{amount}$。

每种硬币的数量是无限的。请你计算并输出可以凑成总金额所需的**最少的硬币个数**。如果没有任何一种硬币组合能组成总金额，输出 `-1`。

## 输入格式

第一行包含两个整数 $m$ 和 $\text{amount}$，分别表示硬币种类数和目标总金额。

第二行包含 $m$ 个正整数 $\text{coins}_0, \text{coins}_1, \dots, \text{coins}_{m-1}$，表示每种硬币的面额，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示凑成总金额的最少硬币个数；若无法凑成，输出 `-1`。

## 数据范围

- $1 \le m \le 12$
- $0 \le \text{amount} \le 10^4$
- $1 \le \text{coins}_i \le 10^9$

## 提示

注意硬币面额可能远大于 $\text{amount}$（最高可达 $10^9$），转移时需跳过大于目标金额的面额；贪心优先选最大面额并不总是正确（例如面额 `1, 3, 4` 凑 `6`）。$st$,
     $tp${"python": "from typing import List\n\n\nclass Solution:\n    def coinChange(self, coins: List[int], amount: int) -> int:\n        pass\n", "go": "func coinChange(coins []int, amount int) int {\n\treturn -1\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = list(map(int, raw_input.split()))\n    m, amount = tokens[0], tokens[1]\n    coins = tokens[2 : 2 + m]\n    return str(mod.Solution().coinChange(coins, amount))\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tamount, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tcoins := make([]int, m)\n\tfor i := 0; i < m; i++ {\n\t\tv, err := strconv.Atoi(fields[2+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t\tcoins[i] = v\n\t}\n\treturn strconv.Itoa(coinChange(coins, amount)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000086', '01H10000000000000000010086', $sl$word-break$sl$, $ti$单词拆分$ti$, 2, $tg$["动态规划", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个非空小写英文字母字符串 $s$ 和一个包含 $m$ 个单词的字符串列表 $\text{wordDict}$。请你判断 $s$ 是否可以被空格拆分为一个或多个在字典中出现的单词的拼接。

注意：不要求字典中出现的单词全部都被使用，并且字典中的单词可以重复使用。

## 输入格式

第一行包含一个非空小写英文字母字符串 $s$。

第二行包含一个正整数 $m$，表示字典中单词的数量。

第三行包含 $m$ 个非空小写英文字母单词，相邻单词之间用空格分隔。

## 输出格式

如果 $s$ 可以被拆分为字典中单词的拼接，输出 `true`；否则输出 `false`。

## 数据范围

- $1 \le |s| \le 1000$
- $1 \le m \le 1000$
- 每个字典单词长度在 $[1, 50]$ 之间，仅包含小写英文字母

## 提示

使用前缀集合哈希或记录字典单词最大长度可有效控制每次状态转移的枚举次数，避免回溯导致的指数级时间退化。$st$,
     $tp${"python": "from typing import List\n\n\nclass Solution:\n    def wordBreak(self, s: str, wordDict: List[str]) -> bool:\n        pass\n", "go": "func wordBreak(s string, wordDict []string) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    s = tokens[0]\n    m = int(tokens[1])\n    word_dict = tokens[2 : 2 + m]\n    return \"true\" if mod.Solution().wordBreak(s, word_dict) else \"false\"\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\ts := fields[0]\n\tm, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\twordDict := fields[2 : 2+m]\n\tif wordBreak(s, wordDict) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000087', '01H10000000000000000010087', $sl$longest-increasing-subsequence$sl$, $ti$最长递增子序列$ti$, 2, $tg$["动态规划", "二分查找"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个长度为 $n$ 的整数数组 $a_0, a_1, \dots, a_{n-1}$，请你找出其中**最长严格递增子序列**的长度。

子序列是由数组派生而来的序列，删除（或不删除）数组中的元素而不改变其余元素的顺序。严格递增要求子序列中任意相邻两项满足 $x_k < x_{k+1}$。

## 输入格式

第一行包含一个正整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示最长严格递增子序列的长度。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le a_i \le 10^9$

## 提示

由于 $n$ 最大可达 $10^5$，请设计时间复杂度为 $O(n \log n)$ 的最优算法。$st$,
     $tp${"python": "from typing import List\n\n\nclass Solution:\n    def lengthOfLIS(self, nums: List[int]) -> int:\n        pass\n", "go": "func lengthOfLIS(nums []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = list(map(int, raw_input.split()))\n    n = tokens[0]\n    nums = tokens[1 : 1 + n]\n    return str(mod.Solution().lengthOfLIS(nums))\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tv, err := strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t\tnums[i] = v\n\t}\n\treturn strconv.Itoa(lengthOfLIS(nums)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000088', '01H10000000000000000010088', $sl$maximum-product-subarray$sl$, $ti$乘积最大子数组$ti$, 2, $tg$["动态规划", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个长度为 $n$ 的整数数组 $a_0, a_1, \dots, a_{n-1}$，请你找出数组中乘积最大的**非空连续子数组**（该子数组中至少包含一个数字），并输出该子数组所对应的乘积。

## 输入格式

第一行包含一个正整数 $n$，表示数组的长度。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示最大连续子数组乘积。

## 数据范围

- $1 \le n \le 10^5$
- $-10 \le a_i \le 10$
- 数组中任意不含 $0$ 的连续子段长度不超过 $15$，保证任意非空连续子数组的乘积均在 $64$ 位有符号整数范围内

## 提示

最大乘积可能超过 32 位有符号整数范围，请使用 64 位有符号整数（如 Go 的 `int64`）进行计算和返回。$st$,
     $tp${"python": "from typing import List\n\n\nclass Solution:\n    def maxProduct(self, nums: List[int]) -> int:\n        pass\n", "go": "func maxProduct(nums []int) int64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = list(map(int, raw_input.split()))\n    n = tokens[0]\n    nums = tokens[1 : 1 + n]\n    return str(mod.Solution().maxProduct(nums))\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tv, err := strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t\tnums[i] = v\n\t}\n\treturn strconv.FormatInt(maxProduct(nums), 10), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000089', '01H10000000000000000010089', $sl$partition-equal-subset-sum$sl$, $ti$分割等和子集$ti$, 2, $tg$["动态规划", "背包"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个只包含正整数的非空数组 $a_0, a_1, \dots, a_{n-1}$。请你判断是否可以将这个数组分割成两个子集，使得两个子集的元素和相等。

## 输入格式

第一行包含一个正整数 $n$，表示数组长度。

第二行包含 $n$ 个正整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

如果可以分割成两个元素和相等的子集，输出 `true`；否则输出 `false`。

## 数据范围

- $1 \le n \le 200$
- $1 \le a_i \le 100$

## 提示

若数组总和为奇数，或最大元素严格大于总和的一半，可直接判定无法分割。$st$,
     $tp${"python": "from typing import List\n\n\nclass Solution:\n    def canPartition(self, nums: List[int]) -> bool:\n        pass\n", "go": "func canPartition(nums []int) bool {\n\treturn false\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = list(map(int, raw_input.split()))\n    n = tokens[0]\n    nums = tokens[1 : 1 + n]\n    return \"true\" if mod.Solution().canPartition(nums) else \"false\"\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tnums := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tv, err := strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", err\n\t\t}\n\t\tnums[i] = v\n\t}\n\tif canPartition(nums) {\n\t\treturn \"true\", nil\n\t}\n\treturn \"false\", nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000090', '01H10000000000000000010090', $sl$longest-valid-parentheses$sl$, $ti$最长有效括号$ti$, 3, $tg$["动态规划", "栈"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给你一个只包含字符 `'('` 和 `')'` 的字符串 $s$，请你找出其中最长的**有效（格式正确且连续）**括号子串的长度。

## 输入格式

输入仅包含一行字符串 $s$，仅由 `'('` 和 `')'` 组成（若输入为空行或空文件，表示 $s$ 为空串）。

## 输出格式

输出一个整数，表示最长有效括号子串的长度。

## 数据范围

- $0 \le |s| \le 10^5$
- 字符串 $s$ 中只含有 `'('` 和 `')'`

## 提示

注意处理多段有效括号拼接（如 `()()`）以及深层嵌套（如 `(())`）的合并；当输入为空串时输出 `0`。$st$,
     $tp${"python": "class Solution:\n    def longestValidParentheses(self, s: str) -> int:\n        pass\n", "go": "func longestValidParentheses(s string) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    s = raw_input.strip()\n    return str(mod.Solution().longestValidParentheses(s))\n", "go": "package main\n\nimport (\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\ts := strings.TrimSpace(raw)\n\treturn strconv.Itoa(longestValidParentheses(s)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000091', '01H10000000000000000010091', $sl$unique-paths$sl$, $ti$不同路径$ti$, 2, $tg$["动态规划", "组合数学"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

一个机器人位于一个 $m \times n$ 网格的左上角 $(0, 0)$ 处。机器人每次只能**向下**或者**向右**移动一步，试图到达网格的右下角 $(m-1, n-1)$ 处。

问总共有多少条不同的路径？由于答案可能很大，请将结果对 $10^9 + 7$ 取模后输出。

## 输入格式

输入仅一行，包含两个整数 $m$ 和 $n$，分别表示网格的行数和列数，中间用一个空格分隔。

## 输出格式

输出一个整数，表示从左上角到右下角的不同路径总数对 $10^9 + 7$ 取模的结果。

## 数据范围

- $1 \le m, n \le 1000$

## 提示

请务必对结果取模 $10^9 + 7$（即 $1000000007$）。在动态规划中可使用一维滚动数组将空间复杂度优化至 $O(\min(m, n))$，也可利用组合数 $\binom{m+n-2}{m-1}$ 配合逆元在 $O(\min(m, n))$ 时间内完成计算。$st$,
     $tp${"python": "class Solution:\n    def uniquePaths(self, m: int, n: int) -> int:\n        pass\n", "go": "func uniquePaths(m int, n int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 2:\n        raise ValueError(f\"期望 2 个整数 m 和 n，实际收到 {len(tokens)} 个\")\n    m, n = int(tokens[0]), int(tokens[1])\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"uniquePaths\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 uniquePaths 方法\")\n    ans = method(m, n)\n    return str(int(ans))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 2 {\n\t\treturn \"\", fmt.Errorf(\"期望 2 个整数 m 和 n，实际收到 %d 个\", len(fields))\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\treturn strconv.Itoa(uniquePaths(m, n)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000092', '01H10000000000000000010092', $sl$minimum-path-sum$sl$, $ti$最小路径和$ti$, 2, $tg$["动态规划", "矩阵"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个包含非负整数的 $m \times n$ 网格 $\text{grid}$，请找出一条从左上角 $(0, 0)$ 到右下角 $(m-1, n-1)$ 的路径，使得路径上的数字总和为最小。

每次只能**向下**或者**向右**移动一步，路径数字总和包含起点和终点所在格子的数值。

## 输入格式

第一行包含两个整数 $m$ 和 $n$，分别表示网格的行数和列数。

接下来 $m$ 行，每行包含 $n$ 个非负整数，表示网格各行元素，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示从左上角到右下角的最小路径数字总和。

## 数据范围

- $1 \le m, n \le 500$
- $0 \le \text{grid}[i][j] \le 10^9$

## 提示

路径总和可能超出 $32$ 位有符号整数范围，请使用 $64$ 位整数（如 Go 中的 `int64`）进行状态计算与结果存储。$st$,
     $tp${"python": "class Solution:\n    def minPathSum(self, grid: list[list[int]]) -> int:\n        pass\n", "go": "func minPathSum(grid [][]int) int64 {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) < 2:\n        raise ValueError(\"输入至少需要 m 和 n 两个整数\")\n    m, n = int(tokens[0]), int(tokens[1])\n    if m <= 0 or n <= 0 or len(tokens) != 2 + m * n:\n        raise ValueError(f\"输入数量与 {m}x{n} 网格不匹配\")\n    grid = []\n    idx = 2\n    for _ in range(m):\n        grid.append([int(tokens[idx + j]) for j in range(n)])\n        idx += n\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"minPathSum\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 minPathSum 方法\")\n    ans = method(grid)\n    return str(int(ans))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) < 2 {\n\t\treturn \"\", fmt.Errorf(\"输入至少需要 m 和 n 两个整数\")\n\t}\n\tm, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 m 失败: %w\", err)\n\t}\n\tn, err := strconv.Atoi(fields[1])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif m <= 0 || n <= 0 || len(fields) != 2+m*n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 %dx%d 网格不匹配\", m, n)\n\t}\n\tgrid := make([][]int, m)\n\tidx := 2\n\tfor i := range m {\n\t\trow := make([]int, n)\n\t\tfor j := range n {\n\t\t\tv, err := strconv.Atoi(fields[idx])\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"解析 grid[%d][%d] 失败: %w\", i, j, err)\n\t\t\t}\n\t\t\trow[j] = v\n\t\t\tidx++\n\t\t}\n\t\tgrid[i] = row\n\t}\n\treturn strconv.FormatInt(minPathSum(grid), 10), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000093', '01H10000000000000000010093', $sl$longest-palindromic-substring$sl$, $ti$最长回文子串$ti$, 2, $tg$["动态规划", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个仅包含英文字母和数字的非空字符串 $s$，请你找出 $s$ 中最长的回文子串。

若有多个长度相同的最长回文子串，强制约定输出**起始下标最小**的那个子串。

## 输入格式

输入仅一行，包含一个非空字符串 $s$（仅由英文字母 `a-z`、`A-Z` 与数字 `0-9` 组成，不含空白字符）。

## 输出格式

输出一行一个字符串，表示满足条件的最长回文子串。

## 数据范围

- $1 \le |s| \le 2000$
- 英文字母区分大小写

## 提示

多解时务必以**起始下标最小**为准。除了区间动态规划外，还可以从每个字符及每对相邻字符出发执行中心扩展，在 $O(n^2)$ 时间和 $O(1)$ 额外空间内求解。$st$,
     $tp${"python": "class Solution:\n    def longestPalindrome(self, s: str) -> str:\n        pass\n", "go": "func longestPalindrome(s string) string {\n\treturn \"\"\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    s = raw_input.strip()\n    if not s:\n        raise ValueError(\"输入字符串不能为空\")\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"longestPalindrome\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 longestPalindrome 方法\")\n    ans = method(s)\n    if not isinstance(ans, str):\n        raise ValueError(\"返回值必须是字符串\")\n    return ans\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\ts := strings.TrimSpace(raw)\n\tif s == \"\" {\n\t\treturn \"\", fmt.Errorf(\"输入字符串不能为空\")\n\t}\n\treturn longestPalindrome(s), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000094', '01H10000000000000000010094', $sl$longest-common-subsequence$sl$, $ti$最长公共子序列$ti$, 2, $tg$["动态规划", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定两个仅由小写英文字母组成的非空字符串 $\text{text1}$ 和 $\text{text2}$，返回这两个字符串的最长**公共子序列**的长度。如果不存在公共子序列，返回 $0$。

一个字符串的子序列是指由原字符串在不改变字符相对顺序的情况下删除某些字符（也可以不删除任何字符）后组成的新字符串。

## 输入格式

第一行包含一个非空小写字母字符串 $\text{text1}$。

第二行包含一个非空小写字母字符串 $\text{text2}$。

## 输出格式

输出一个整数，表示最长公共子序列的长度。

## 数据范围

- $1 \le |\text{text1}|, |\text{text2}| \le 1000$
- $\text{text1}$ 和 $\text{text2}$ 仅包含小写英文字母

## 提示

定义 $dp[i][j]$ 表示 $\text{text1}$ 的前 $i$ 个字符与 $\text{text2}$ 的前 $j$ 个字符的最长公共子序列长度，可通过滚动数组将空间复杂度优化至 $O(\min(|\text{text1}|, |\text{text2}|))$。$st$,
     $tp${"python": "class Solution:\n    def longestCommonSubsequence(self, text1: str, text2: str) -> int:\n        pass\n", "go": "func longestCommonSubsequence(text1 string, text2 string) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 2:\n        raise ValueError(f\"期望 2 个字符串，实际收到 {len(tokens)} 个\")\n    text1, text2 = tokens[0], tokens[1]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"longestCommonSubsequence\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 longestCommonSubsequence 方法\")\n    return str(int(method(text1, text2)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 2 {\n\t\treturn \"\", fmt.Errorf(\"期望 2 个字符串，实际收到 %d 个\", len(fields))\n\t}\n\treturn strconv.Itoa(longestCommonSubsequence(fields[0], fields[1])), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000095', '01H10000000000000000010095', $sl$edit-distance$sl$, $ti$编辑距离$ti$, 2, $tg$["动态规划", "字符串"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定两个仅由小写英文字母组成的非空字符串 $\text{word1}$ 和 $\text{word2}$，请计算出将 $\text{word1}$ 转换成 $\text{word2}$ 所使用的最少操作数。

你可以对一个字符串进行如下三种操作（每次操作计 $1$ 次）：

- 插入一个字符
- 删除一个字符
- 替换一个字符

## 输入格式

第一行包含一个非空小写字母字符串 $\text{word1}$。

第二行包含一个非空小写字母字符串 $\text{word2}$。

## 输出格式

输出一个整数，表示将 $\text{word1}$ 转换为 $\text{word2}$ 的最少操作次数。

## 数据范围

- $1 \le |\text{word1}|, |\text{word2}| \le 500$
- $\text{word1}$ 和 $\text{word2}$ 仅包含小写英文字母

## 提示

设 $dp[i][j]$ 表示将 $\text{word1}$ 的前 $i$ 个字符转换为 $\text{word2}$ 的前 $j$ 个字符所需的最少操作数，思考插入、删除、替换分别对应的前驱状态，并注意边界初始化。$st$,
     $tp${"python": "class Solution:\n    def minDistance(self, word1: str, word2: str) -> int:\n        pass\n", "go": "func minDistance(word1 string, word2 string) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if len(tokens) != 2:\n        raise ValueError(f\"期望 2 个字符串，实际收到 {len(tokens)} 个\")\n    w1, w2 = tokens[0], tokens[1]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"minDistance\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 minDistance 方法\")\n    return str(int(method(w1, w2)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) != 2 {\n\t\treturn \"\", fmt.Errorf(\"期望 2 个字符串，实际收到 %d 个\", len(fields))\n\t}\n\treturn strconv.Itoa(minDistance(fields[0], fields[1])), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000096', '01H10000000000000000010096', $sl$single-number$sl$, $ti$只出现一次的数字$ti$, 1, $tg$["位运算", "数组"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个非空整数数组 $a_0, a_1, \dots, a_{n-1}$，除了某个元素只出现一次以外，其余每个元素均恰好出现两次。请你找出那个只出现了一次的元素。

## 输入格式

第一行包含一个正奇数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示数组中只出现一次的唯一元素。

## 数据范围

- $1 \le n \le 10^5$，且保证 $n$ 为奇数
- $-10^9 \le a_i \le 10^9$
- 保证恰好有一个元素出现 $1$ 次，其余元素均出现 $2$ 次

## 提示

请设计并实现时间复杂度为 $O(n)$、且仅使用 $O(1)$ 额外空间的线性扫描算法。$st$,
     $tp${"python": "class Solution:\n    def singleNumber(self, nums: list[int]) -> int:\n        pass\n", "go": "func singleNumber(nums []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if n <= 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"singleNumber\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 singleNumber 方法\")\n    return str(int(method(nums)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n <= 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(singleNumber(nums)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000097', '01H10000000000000000010097', $sl$majority-element$sl$, $ti$多数元素$ti$, 1, $tg$["数组", "摩尔投票"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $a_0, a_1, \dots, a_{n-1}$，请你找出并返回其中的**多数元素**。

多数元素是指在数组中出现次数**严格大于** $\lfloor n / 2 \rfloor$ 的元素。题目保证输入数组非空，且一定存在多数元素。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示数组中的多数元素。

## 数据范围

- $1 \le n \le 10^5$
- $-10^9 \le a_i \le 10^9$
- 保证存在出现次数严格大于 $\lfloor n / 2 \rfloor$ 的元素

## 提示

尝试设计时间复杂度为 $O(n)$、空间复杂度为 $O(1)$ 的算法（提示：Boyer-Moore 摩尔投票法）。$st$,
     $tp${"python": "class Solution:\n    def majorityElement(self, nums: list[int]) -> int:\n        pass\n", "go": "func majorityElement(nums []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if n <= 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"majorityElement\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 majorityElement 方法\")\n    return str(int(method(nums)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n <= 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(majorityElement(nums)), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000098', '01H10000000000000000010098', $sl$sort-colors$sl$, $ti$颜色分类$ti$, 2, $tg$["双指针", "排序"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个长度为 $n$ 的整数数组 $a_0, a_1, \dots, a_{n-1}$，其中每个元素只可能是 $0$、$1$ 或 $2$，分别代表红色、白色和蓝色。

请你对数组中的元素进行原地分类排序，使得相同颜色的元素相邻，并按照红色（$0$）、白色（$1$）、蓝色（$2$）的顺序升序排列。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$（$a_i \in \{0, 1, 2\}$），相邻整数之间用空格分隔。

## 输出格式

输出一行 $n$ 个整数，表示排序后的数组，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le n \le 10^5$
- $a_i \in \{0, 1, 2\}$

## 提示

在核心代码模式下，请**原地修改**传入的数组 `nums`（不要返回新数组）。尝试仅使用常数额外空间并在一趟扫描内完成排序（荷兰国旗三指针法）。$st$,
     $tp${"python": "class Solution:\n    def sortColors(self, nums: list[int]) -> None:\n        pass\n", "go": "func sortColors(nums []int) {\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if n <= 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"sortColors\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 sortColors 方法\")\n    method(nums)\n    if len(nums) != n:\n        raise ValueError(f\"原地修改后数组长度应保持为 {n}，实际为 {len(nums)}\")\n    return \" \".join(str(int(x)) for x in nums)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n <= 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tsortColors(nums)\n\tif len(nums) != n {\n\t\treturn \"\", fmt.Errorf(\"原地修改后切片长度应保持为 %d\", n)\n\t}\n\tout := make([]string, n)\n\tfor i, v := range nums {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000099', '01H10000000000000000010099', $sl$next-permutation$sl$, $ti$下一个排列$ti$, 2, $tg$["数组", "双指针"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

整数数组的**下一个排列**是指按字典序排列后仅比当前排列更大的下一个排列。

如果不存在更大的排列（即整个数组已经按非升序排列），则将数组重新排列为字典序最小的排列（即所有元素按升序排列）。

## 输入格式

第一行包含一个整数 $n$，表示数组长度。

第二行包含 $n$ 个整数 $a_0, a_1, \dots, a_{n-1}$，相邻整数之间用空格分隔。

## 输出格式

输出一行 $n$ 个整数，表示调整后的下一个排列，相邻整数之间用一个空格分隔。

## 数据范围

- $1 \le n \le 10^4$
- $-10^9 \le a_i \le 10^9$

## 提示

在核心代码模式下，请**原地修改**传入的数组 `nums`（不要返回新数组）。算法应在 $O(n)$ 时间复杂度和 $O(1)$ 额外空间复杂度内完成。$st$,
     $tp${"python": "class Solution:\n    def nextPermutation(self, nums: list[int]) -> None:\n        pass\n", "go": "func nextPermutation(nums []int) {\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含数组长度 n\")\n    n = int(tokens[0])\n    if n <= 0 or len(tokens) != 1 + n:\n        raise ValueError(f\"输入数量与 n={n} 不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"nextPermutation\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 nextPermutation 方法\")\n    method(nums)\n    if len(nums) != n:\n        raise ValueError(f\"原地修改后数组长度应保持为 {n}，实际为 {len(nums)}\")\n    return \" \".join(str(int(x)) for x in nums)\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含数组长度 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n <= 0 || len(fields) != 1+n {\n\t\treturn \"\", fmt.Errorf(\"输入数量与 n=%d 不匹配\", n)\n\t}\n\tnums := make([]int, n)\n\tfor i := range n {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\tnextPermutation(nums)\n\tif len(nums) != n {\n\t\treturn \"\", fmt.Errorf(\"原地修改后切片长度应保持为 %d\", n)\n\t}\n\tout := make([]string, n)\n\tfor i, v := range nums {\n\t\tout[i] = strconv.Itoa(v)\n\t}\n\treturn strings.Join(out, \" \"), nil\n}\n"}$dr$::jsonb),
    ('01H10000000000000000000100', '01H10000000000000000010100', $sl$find-the-duplicate-number$sl$, $ti$寻找重复数$ti$, 2, $tg$["双指针", "二分查找"]$tg$::jsonb, 2000, 65536,
     $st$## 题目描述

给定一个包含 $n + 1$ 个整数的数组 $\text{nums}$，其数字都在 $[1, n]$ 范围内（包含 $1$ 和 $n$）。根据抽屉原理，至少存在一个重复的整数。

题目保证 $\text{nums}$ 中**只有一个重复的整数**（该整数可能重复出现两次或更多次），请你找出这个重复的数。

## 输入格式

第一行包含一个整数 $n$（表示元素的取值上界，数组总长度为 $n + 1$）。

第二行包含 $n + 1$ 个整数 $a_0, a_1, \dots, a_n$（$1 \le a_i \le n$），相邻整数之间用空格分隔。

## 输出格式

输出一个整数，表示数组中唯一重复的那个数。

## 数据范围

- $1 \le n \le 10^5$
- 数组长度为 $n + 1$，且 $1 \le a_i \le n$
- 保证有且仅有一个整数在数组中重复出现

## 提示

你必须在**不修改**原数组且仅使用 $O(1)$ 额外空间的前提下，用 $O(n)$ 时间复杂度解决此问题（提示：将数组下标与元素值视作链表指针，结合 Floyd 判圈法寻找环的入口）。$st$,
     $tp${"python": "class Solution:\n    def findDuplicate(self, nums: list[int]) -> int:\n        pass\n", "go": "func findDuplicate(nums []int) int {\n\treturn 0\n}\n"}$tp$::jsonb,
     $dr${"python": "def run(mod, raw_input: str) -> str:\n    tokens = raw_input.split()\n    if not tokens:\n        raise ValueError(\"输入第一行必须包含整数 n\")\n    n = int(tokens[0])\n    if n <= 0 or len(tokens) != 1 + (n + 1):\n        raise ValueError(f\"期望 {n + 1} 个数组元素，实际数量不匹配\")\n    nums = [int(tokens[1 + i]) for i in range(n + 1)]\n    solution_cls = getattr(mod, \"Solution\", None)\n    if solution_cls is None:\n        raise ValueError(\"请定义 Solution 类\")\n    method = getattr(solution_cls(), \"findDuplicate\", None)\n    if method is None:\n        raise ValueError(\"请在 Solution 类中实现 findDuplicate 方法\")\n    return str(int(method(nums)))\n", "go": "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"strings\"\n)\n\nfunc leetgoRun(raw string) (string, error) {\n\tfields := strings.Fields(raw)\n\tif len(fields) == 0 {\n\t\treturn \"\", fmt.Errorf(\"输入第一行必须包含整数 n\")\n\t}\n\tn, err := strconv.Atoi(fields[0])\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"解析 n 失败: %w\", err)\n\t}\n\tif n <= 0 || len(fields) != 1+(n+1) {\n\t\treturn \"\", fmt.Errorf(\"期望 %d 个数组元素，实际数量不匹配\", n+1)\n\t}\n\tnums := make([]int, n+1)\n\tfor i := range n + 1 {\n\t\tnums[i], err = strconv.Atoi(fields[1+i])\n\t\tif err != nil {\n\t\t\treturn \"\", fmt.Errorf(\"解析 nums[%d] 失败: %w\", i, err)\n\t\t}\n\t}\n\treturn strconv.Itoa(findDuplicate(nums)), nil\n}\n"}$dr$::jsonb);

INSERT INTO problem (id, slug, title, difficulty, tags, status)
SELECT id, slug, title, difficulty, tags, 'staging'
FROM hot100_seed
ON CONFLICT DO NOTHING;

INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb, templates, drivers)
SELECT seed.version_id, p.id, 1, seed.statement_md,
       '{"modes": ["stdin_stdout", "function"]}'::jsonb,
       seed.time_limit_ms, seed.memory_limit_kb, seed.templates, seed.drivers
FROM hot100_seed seed
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
WHERE p.status = 'staging' AND p.current_version_id IS NULL
ON CONFLICT DO NOTHING;

INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected)
SELECT tc.id, v.id, tc.kind, tc.ordinal, tc.input, tc.expected
FROM (VALUES
    ('01H100000000000000001S0001', $sl$two-sum$sl$, 'sample', 1, $in$4 9
2 7 11 15
$in$, $ex$0 1$ex$),
    ('01H100000000000000001S0002', $sl$two-sum$sl$, 'sample', 2, $in$3 6
3 2 4
$in$, $ex$1 2$ex$),
    ('01H100000000000000001H0001', $sl$two-sum$sl$, 'hidden', 1, $in$4 5
1 2 3 4
$in$, $ex$0 3$ex$),
    ('01H100000000000000001H0002', $sl$two-sum$sl$, 'hidden', 2, $in$5 6
3 3 2 4 3
$in$, $ex$0 1$ex$),
    ('01H100000000000000001H0003', $sl$two-sum$sl$, 'hidden', 3, $in$5 -1
-3 4 3 90 -4
$in$, $ex$2 4$ex$),
    ('01H100000000000000001H0004', $sl$two-sum$sl$, 'hidden', 4, $in$4 10
1 2 3 4
$in$, $ex$-1$ex$),
    ('01H100000000000000001H0005', $sl$two-sum$sl$, 'hidden', 5, $in$6 10
5 1 9 5 4 6
$in$, $ex$0 3$ex$),
    ('01H100000000000000001E0001', $sl$two-sum$sl$, 'edge', 1, $in$0 0
$in$, $ex$-1$ex$),
    ('01H100000000000000001E0002', $sl$two-sum$sl$, 'edge', 2, $in$1 5
5
$in$, $ex$-1$ex$),
    ('01H100000000000000001E0003', $sl$two-sum$sl$, 'edge', 3, $in$4 -2000000000000
1000000000000 -1000000000000 5 -1000000000000
$in$, $ex$1 3$ex$),
    ('01H100000000000000002S0001', $sl$group-anagrams$sl$, 'sample', 1, $in$6
eat tea tan ate nat bat
$in$, $ex$ate eat tea
bat
nat tan$ex$),
    ('01H100000000000000002S0002', $sl$group-anagrams$sl$, 'sample', 2, $in$1
a
$in$, $ex$a$ex$),
    ('01H100000000000000002H0001', $sl$group-anagrams$sl$, 'hidden', 1, $in$5
ab ba ab c ba
$in$, $ex$ab ab ba ba
c$ex$),
    ('01H100000000000000002H0002', $sl$group-anagrams$sl$, 'hidden', 2, $in$5
a bb ccc dddd eeeee
$in$, $ex$a
bb
ccc
dddd
eeeee$ex$),
    ('01H100000000000000002H0003', $sl$group-anagrams$sl$, 'hidden', 3, $in$4
aab aba baa abb
$in$, $ex$aab aba baa
abb$ex$),
    ('01H100000000000000002H0004', $sl$group-anagrams$sl$, 'hidden', 4, $in$6
listen silent enlist inlets google elgoog
$in$, $ex$elgoog google
enlist inlets listen silent$ex$),
    ('01H100000000000000002H0005', $sl$group-anagrams$sl$, 'hidden', 5, $in$6
z a m z a z
$in$, $ex$a a
m
z z z$ex$),
    ('01H100000000000000002E0001', $sl$group-anagrams$sl$, 'edge', 1, $in$0
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000002E0002', $sl$group-anagrams$sl$, 'edge', 2, $in$4
aaa aaa aaa aaa
$in$, $ex$aaa aaa aaa aaa$ex$),
    ('01H100000000000000002E0003', $sl$group-anagrams$sl$, 'edge', 3, $in$4
dog cat bird fish
$in$, $ex$bird
cat
dog
fish$ex$),
    ('01H100000000000000003S0001', $sl$longest-consecutive-sequence$sl$, 'sample', 1, $in$6
100 4 200 1 3 2
$in$, $ex$4$ex$),
    ('01H100000000000000003S0002', $sl$longest-consecutive-sequence$sl$, 'sample', 2, $in$10
0 3 7 2 5 8 4 6 0 1
$in$, $ex$9$ex$),
    ('01H100000000000000003H0001', $sl$longest-consecutive-sequence$sl$, 'hidden', 1, $in$8
-2 -1 0 1 1 2 5 6
$in$, $ex$5$ex$),
    ('01H100000000000000003H0002', $sl$longest-consecutive-sequence$sl$, 'hidden', 2, $in$5
10 30 20 50 40
$in$, $ex$1$ex$),
    ('01H100000000000000003H0003', $sl$longest-consecutive-sequence$sl$, 'hidden', 3, $in$6
10 9 8 7 6 5
$in$, $ex$6$ex$),
    ('01H100000000000000003H0004', $sl$longest-consecutive-sequence$sl$, 'hidden', 4, $in$7
1 2 3 10 11 12 100
$in$, $ex$3$ex$),
    ('01H100000000000000003H0005', $sl$longest-consecutive-sequence$sl$, 'hidden', 5, $in$9
5 4 5 3 2 2 1 8 9
$in$, $ex$5$ex$),
    ('01H100000000000000003E0001', $sl$longest-consecutive-sequence$sl$, 'edge', 1, $in$0
$in$, $ex$0$ex$),
    ('01H100000000000000003E0002', $sl$longest-consecutive-sequence$sl$, 'edge', 2, $in$1
-1000000000
$in$, $ex$1$ex$),
    ('01H100000000000000003E0003', $sl$longest-consecutive-sequence$sl$, 'edge', 3, $in$4
1000000000 1000000000 -1000000000 -1000000000
$in$, $ex$1$ex$),
    ('01H100000000000000004S0001', $sl$move-zeroes$sl$, 'sample', 1, $in$5
0 1 0 3 12
$in$, $ex$1 3 12 0 0$ex$),
    ('01H100000000000000004S0002', $sl$move-zeroes$sl$, 'sample', 2, $in$1
0
$in$, $ex$0$ex$),
    ('01H100000000000000004H0001', $sl$move-zeroes$sl$, 'hidden', 1, $in$7
0 0 -5 2 0 8 -1
$in$, $ex$-5 2 8 -1 0 0 0$ex$),
    ('01H100000000000000004H0002', $sl$move-zeroes$sl$, 'hidden', 2, $in$4
4 2 -1 9
$in$, $ex$4 2 -1 9$ex$),
    ('01H100000000000000004H0003', $sl$move-zeroes$sl$, 'hidden', 3, $in$5
1 2 3 0 0
$in$, $ex$1 2 3 0 0$ex$),
    ('01H100000000000000004H0004', $sl$move-zeroes$sl$, 'hidden', 4, $in$6
0 -1 0 2 0 -3
$in$, $ex$-1 2 -3 0 0 0$ex$),
    ('01H100000000000000004H0005', $sl$move-zeroes$sl$, 'hidden', 5, $in$6
7 8 0 0 0 9
$in$, $ex$7 8 9 0 0 0$ex$),
    ('01H100000000000000004E0001', $sl$move-zeroes$sl$, 'edge', 1, $in$5
0 0 0 0 0
$in$, $ex$0 0 0 0 0$ex$),
    ('01H100000000000000004E0002', $sl$move-zeroes$sl$, 'edge', 2, $in$1
-1000000000
$in$, $ex$-1000000000$ex$),
    ('01H100000000000000004E0003', $sl$move-zeroes$sl$, 'edge', 3, $in$4
1000000000 0 -1000000000 0
$in$, $ex$1000000000 -1000000000 0 0$ex$),
    ('01H100000000000000005S0001', $sl$container-with-most-water$sl$, 'sample', 1, $in$9
1 8 6 2 5 4 8 3 7
$in$, $ex$49$ex$),
    ('01H100000000000000005S0002', $sl$container-with-most-water$sl$, 'sample', 2, $in$2
1 1
$in$, $ex$1$ex$),
    ('01H100000000000000005H0001', $sl$container-with-most-water$sl$, 'hidden', 1, $in$6
4 3 2 1 4 2
$in$, $ex$16$ex$),
    ('01H100000000000000005H0002', $sl$container-with-most-water$sl$, 'hidden', 2, $in$7
2 3 10 5 7 8 9
$in$, $ex$36$ex$),
    ('01H100000000000000005H0003', $sl$container-with-most-water$sl$, 'hidden', 3, $in$6
1 2 3 4 5 6
$in$, $ex$9$ex$),
    ('01H100000000000000005H0004', $sl$container-with-most-water$sl$, 'hidden', 4, $in$6
6 5 4 3 2 1
$in$, $ex$9$ex$),
    ('01H100000000000000005H0005', $sl$container-with-most-water$sl$, 'hidden', 5, $in$5
7 7 7 7 7
$in$, $ex$28$ex$),
    ('01H100000000000000005E0001', $sl$container-with-most-water$sl$, 'edge', 1, $in$4
0 0 0 0
$in$, $ex$0$ex$),
    ('01H100000000000000005E0002', $sl$container-with-most-water$sl$, 'edge', 2, $in$5
0 0 100 0 0
$in$, $ex$0$ex$),
    ('01H100000000000000005E0003', $sl$container-with-most-water$sl$, 'edge', 3, $in$4
1000000000 1 1 1000000000
$in$, $ex$3000000000$ex$),
    ('01H100000000000000006S0001', $sl$three-sum$sl$, 'sample', 1, $in$6
-1 0 1 2 -1 -4
$in$, $ex$-1 -1 2
-1 0 1$ex$),
    ('01H100000000000000006S0002', $sl$three-sum$sl$, 'sample', 2, $in$3
0 1 1
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000006H0001', $sl$three-sum$sl$, 'hidden', 1, $in$8
-2 0 1 1 2 -2 0 2
$in$, $ex$-2 0 2
-2 1 1$ex$),
    ('01H100000000000000006H0002', $sl$three-sum$sl$, 'hidden', 2, $in$5
0 0 0 0 0
$in$, $ex$0 0 0$ex$),
    ('01H100000000000000006H0003', $sl$three-sum$sl$, 'hidden', 3, $in$7
-3 -2 -1 0 1 2 3
$in$, $ex$-3 0 3
-3 1 2
-2 -1 3
-2 0 2
-1 0 1$ex$),
    ('01H100000000000000006H0004', $sl$three-sum$sl$, 'hidden', 4, $in$4
-5 -2 -1 -10
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000006H0005', $sl$three-sum$sl$, 'hidden', 5, $in$9
-4 -2 -2 -2 0 1 2 2 4
$in$, $ex$-4 0 4
-4 2 2
-2 -2 4
-2 0 2$ex$),
    ('01H100000000000000006E0001', $sl$three-sum$sl$, 'edge', 1, $in$0
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000006E0002', $sl$three-sum$sl$, 'edge', 2, $in$2
-1 1
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000006E0003', $sl$three-sum$sl$, 'edge', 3, $in$4
-1000000000 500000000 500000000 1000000000
$in$, $ex$-1000000000 500000000 500000000$ex$),
    ('01H100000000000000007S0001', $sl$trapping-rain-water$sl$, 'sample', 1, $in$12
0 1 0 2 1 0 1 3 2 1 2 1
$in$, $ex$6$ex$),
    ('01H100000000000000007S0002', $sl$trapping-rain-water$sl$, 'sample', 2, $in$6
4 2 0 3 2 5
$in$, $ex$9$ex$),
    ('01H100000000000000007H0001', $sl$trapping-rain-water$sl$, 'hidden', 1, $in$9
3 0 2 0 4 1 2 0 3
$in$, $ex$13$ex$),
    ('01H100000000000000007H0002', $sl$trapping-rain-water$sl$, 'hidden', 2, $in$11
1 2 5 3 4 2 6 1 3 2 4
$in$, $ex$12$ex$),
    ('01H100000000000000007H0003', $sl$trapping-rain-water$sl$, 'hidden', 3, $in$5
1 2 3 4 5
$in$, $ex$0$ex$),
    ('01H100000000000000007H0004', $sl$trapping-rain-water$sl$, 'hidden', 4, $in$5
5 4 3 2 1
$in$, $ex$0$ex$),
    ('01H100000000000000007H0005', $sl$trapping-rain-water$sl$, 'hidden', 5, $in$4
0 0 0 0
$in$, $ex$0$ex$),
    ('01H100000000000000007E0001', $sl$trapping-rain-water$sl$, 'edge', 1, $in$0
$in$, $ex$0$ex$),
    ('01H100000000000000007E0002', $sl$trapping-rain-water$sl$, 'edge', 2, $in$2
10 5
$in$, $ex$0$ex$),
    ('01H100000000000000007E0003', $sl$trapping-rain-water$sl$, 'edge', 3, $in$5
1000000000 0 0 0 1000000000
$in$, $ex$3000000000$ex$),
    ('01H100000000000000008S0001', $sl$longest-substring-without-repeating$sl$, 'sample', 1, $in$abcabcbb
$in$, $ex$3$ex$),
    ('01H100000000000000008S0002', $sl$longest-substring-without-repeating$sl$, 'sample', 2, $in$bbbbb
$in$, $ex$1$ex$),
    ('01H100000000000000008H0001', $sl$longest-substring-without-repeating$sl$, 'hidden', 1, $in$pwwkew
$in$, $ex$3$ex$),
    ('01H100000000000000008H0002', $sl$longest-substring-without-repeating$sl$, 'hidden', 2, $in$dvdf
$in$, $ex$3$ex$),
    ('01H100000000000000008H0003', $sl$longest-substring-without-repeating$sl$, 'hidden', 3, $in$tmmzuxt
$in$, $ex$5$ex$),
    ('01H100000000000000008H0004', $sl$longest-substring-without-repeating$sl$, 'hidden', 4, $in$abba
$in$, $ex$2$ex$),
    ('01H100000000000000008H0005', $sl$longest-substring-without-repeating$sl$, 'hidden', 5, $in$aA1!bB2@aA1!cC3#dD4$
$in$, $ex$16$ex$),
    ('01H100000000000000008E0001', $sl$longest-substring-without-repeating$sl$, 'edge', 1, $in$z
$in$, $ex$1$ex$),
    ('01H100000000000000008E0002', $sl$longest-substring-without-repeating$sl$, 'edge', 2, $in$!"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\]^_`abcdefghijklmnopqrstuvwxyz{|}~
$in$, $ex$94$ex$),
    ('01H100000000000000008E0003', $sl$longest-substring-without-repeating$sl$, 'edge', 3, $in$aaaaaaaaaaabcdefg
$in$, $ex$7$ex$),
    ('01H100000000000000009S0001', $sl$find-all-anagrams-in-a-string$sl$, 'sample', 1, $in$cbaebabacd
abc
$in$, $ex$0 6$ex$),
    ('01H100000000000000009S0002', $sl$find-all-anagrams-in-a-string$sl$, 'sample', 2, $in$abab
ab
$in$, $ex$0 1 2$ex$),
    ('01H100000000000000009H0001', $sl$find-all-anagrams-in-a-string$sl$, 'hidden', 1, $in$aaabaaabaaa
aab
$in$, $ex$1 2 3 5 6 7$ex$),
    ('01H100000000000000009H0002', $sl$find-all-anagrams-in-a-string$sl$, 'hidden', 2, $in$abcdefg
hij
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000009H0003', $sl$find-all-anagrams-in-a-string$sl$, 'hidden', 3, $in$xyzbca
abc
$in$, $ex$3$ex$),
    ('01H100000000000000009H0004', $sl$find-all-anagrams-in-a-string$sl$, 'hidden', 4, $in$listen
silent
$in$, $ex$0$ex$),
    ('01H100000000000000009H0005', $sl$find-all-anagrams-in-a-string$sl$, 'hidden', 5, $in$baa
aa
$in$, $ex$1$ex$),
    ('01H100000000000000009E0001', $sl$find-all-anagrams-in-a-string$sl$, 'edge', 1, $in$ab
abc
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000009E0002', $sl$find-all-anagrams-in-a-string$sl$, 'edge', 2, $in$aaaaa
a
$in$, $ex$0 1 2 3 4$ex$),
    ('01H100000000000000009E0003', $sl$find-all-anagrams-in-a-string$sl$, 'edge', 3, $in$z
a
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000010S0001', $sl$subarray-sum-equals-k$sl$, 'sample', 1, $in$3 2
1 1 1
$in$, $ex$2$ex$),
    ('01H100000000000000010S0002', $sl$subarray-sum-equals-k$sl$, 'sample', 2, $in$3 3
1 2 3
$in$, $ex$2$ex$),
    ('01H100000000000000010H0001', $sl$subarray-sum-equals-k$sl$, 'hidden', 1, $in$6 0
1 -1 0 1 -1 0
$in$, $ex$11$ex$),
    ('01H100000000000000010H0002', $sl$subarray-sum-equals-k$sl$, 'hidden', 2, $in$5 3000000000
1000000000 1000000000 1000000000 -1000000000 1000000000
$in$, $ex$2$ex$),
    ('01H100000000000000010H0003', $sl$subarray-sum-equals-k$sl$, 'hidden', 3, $in$6 -3
-1 -2 3 -3 0 -3
$in$, $ex$8$ex$),
    ('01H100000000000000010H0004', $sl$subarray-sum-equals-k$sl$, 'hidden', 4, $in$4 100
1 2 3 4
$in$, $ex$0$ex$),
    ('01H100000000000000010H0005', $sl$subarray-sum-equals-k$sl$, 'hidden', 5, $in$7 5
2 3 -2 2 5 -5 5
$in$, $ex$8$ex$),
    ('01H100000000000000010E0001', $sl$subarray-sum-equals-k$sl$, 'edge', 1, $in$1 -1000000000
-1000000000
$in$, $ex$1$ex$),
    ('01H100000000000000010E0002', $sl$subarray-sum-equals-k$sl$, 'edge', 2, $in$5 0
0 0 0 0 0
$in$, $ex$15$ex$),
    ('01H100000000000000010E0003', $sl$subarray-sum-equals-k$sl$, 'edge', 3, $in$1 0
5
$in$, $ex$0$ex$),
    ('01H100000000000000011S0001', $sl$sliding-window-maximum$sl$, 'sample', 1, $in$8 3
1 3 -1 -3 5 3 6 7
$in$, $ex$3 3 5 5 6 7$ex$),
    ('01H100000000000000011S0002', $sl$sliding-window-maximum$sl$, 'sample', 2, $in$1 1
1
$in$, $ex$1$ex$),
    ('01H100000000000000011H0001', $sl$sliding-window-maximum$sl$, 'hidden', 1, $in$7 3
9 8 7 6 -1 -2 -5
$in$, $ex$9 8 7 6 -1$ex$),
    ('01H100000000000000011H0002', $sl$sliding-window-maximum$sl$, 'hidden', 2, $in$8 4
4 4 2 4 1 5 5 3
$in$, $ex$4 4 5 5 5$ex$),
    ('01H100000000000000011H0003', $sl$sliding-window-maximum$sl$, 'hidden', 3, $in$6 2
-5 -4 -3 -2 -1 0
$in$, $ex$-4 -3 -2 -1 0$ex$),
    ('01H100000000000000011H0004', $sl$sliding-window-maximum$sl$, 'hidden', 4, $in$10 4
7 2 4 9 1 5 8 3 6 2
$in$, $ex$9 9 9 9 8 8 8$ex$),
    ('01H100000000000000011E0001', $sl$sliding-window-maximum$sl$, 'edge', 1, $in$5 1
-1000000000 0 1000000000 -5 42
$in$, $ex$-1000000000 0 1000000000 -5 42$ex$),
    ('01H100000000000000011E0002', $sl$sliding-window-maximum$sl$, 'edge', 2, $in$5 5
-10 -20 -3 -50 -7
$in$, $ex$-3$ex$),
    ('01H100000000000000011E0003', $sl$sliding-window-maximum$sl$, 'edge', 3, $in$6 3
7 7 7 7 7 7
$in$, $ex$7 7 7 7$ex$),
    ('01H100000000000000012S0001', $sl$minimum-window-substring$sl$, 'sample', 1, $in$ADOBECODEBANC
ABC
$in$, $ex$BANC$ex$),
    ('01H100000000000000012S0002', $sl$minimum-window-substring$sl$, 'sample', 2, $in$a
a
$in$, $ex$a$ex$),
    ('01H100000000000000012H0001', $sl$minimum-window-substring$sl$, 'hidden', 1, $in$a
aa
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000012H0002', $sl$minimum-window-substring$sl$, 'hidden', 2, $in$aa
aa
$in$, $ex$aa$ex$),
    ('01H100000000000000012H0003', $sl$minimum-window-substring$sl$, 'hidden', 3, $in$bacaba
ab
$in$, $ex$ba$ex$),
    ('01H100000000000000012H0004', $sl$minimum-window-substring$sl$, 'hidden', 4, $in$cabwefgewcwaefgcf
cae
$in$, $ex$cwae$ex$),
    ('01H100000000000000012H0005', $sl$minimum-window-substring$sl$, 'hidden', 5, $in$aAbBcC
ABC
$in$, $ex$AbBcC$ex$),
    ('01H100000000000000012E0001', $sl$minimum-window-substring$sl$, 'edge', 1, $in$abc
abcd
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000012E0002', $sl$minimum-window-substring$sl$, 'edge', 2, $in$zzzzz
a
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000013S0001', $sl$maximum-subarray$sl$, 'sample', 1, $in$9
-2 1 -3 4 -1 2 1 -5 4
$in$, $ex$6$ex$),
    ('01H100000000000000013S0002', $sl$maximum-subarray$sl$, 'sample', 2, $in$5
5 4 -1 7 8
$in$, $ex$23$ex$),
    ('01H100000000000000013H0001', $sl$maximum-subarray$sl$, 'hidden', 1, $in$8
3 -2 5 -1 4 -10 6 2
$in$, $ex$9$ex$),
    ('01H100000000000000013H0002', $sl$maximum-subarray$sl$, 'hidden', 2, $in$4
1000000000 1000000000 -1 1000000000
$in$, $ex$2999999999$ex$),
    ('01H100000000000000013H0003', $sl$maximum-subarray$sl$, 'hidden', 3, $in$8
-2 -3 4 -1 -2 1 5 -3
$in$, $ex$7$ex$),
    ('01H100000000000000013H0004', $sl$maximum-subarray$sl$, 'hidden', 4, $in$6
0 0 -1 0 0 0
$in$, $ex$0$ex$),
    ('01H100000000000000013E0001', $sl$maximum-subarray$sl$, 'edge', 1, $in$1
-1000000000
$in$, $ex$-1000000000$ex$),
    ('01H100000000000000013E0002', $sl$maximum-subarray$sl$, 'edge', 2, $in$5
-8 -3 -6 -2 -5
$in$, $ex$-2$ex$),
    ('01H100000000000000014S0001', $sl$merge-intervals$sl$, 'sample', 1, $in$4
1 3
2 6
8 10
15 18
$in$, $ex$3
1 6
8 10
15 18$ex$),
    ('01H100000000000000014S0002', $sl$merge-intervals$sl$, 'sample', 2, $in$2
1 4
4 5
$in$, $ex$1
1 5$ex$),
    ('01H100000000000000014H0001', $sl$merge-intervals$sl$, 'hidden', 1, $in$5
5 7
1 10
2 3
12 15
10 12
$in$, $ex$1
1 15$ex$),
    ('01H100000000000000014H0002', $sl$merge-intervals$sl$, 'hidden', 2, $in$6
-10 -5
-8 -8
0 2
-6 -1
5 9
5 9
$in$, $ex$3
-10 -1
0 2
5 9$ex$),
    ('01H100000000000000014H0003', $sl$merge-intervals$sl$, 'hidden', 3, $in$4
10 20
1 5
6 9
2 4
$in$, $ex$3
1 5
6 9
10 20$ex$),
    ('01H100000000000000014H0004', $sl$merge-intervals$sl$, 'hidden', 4, $in$5
1 4
0 0
2 3
5 6
0 2
$in$, $ex$2
0 4
5 6$ex$),
    ('01H100000000000000014E0001', $sl$merge-intervals$sl$, 'edge', 1, $in$1
0 0
$in$, $ex$1
0 0$ex$),
    ('01H100000000000000014E0002', $sl$merge-intervals$sl$, 'edge', 2, $in$3
1000000000 1000000000
0 5
-1000000000 -999999999
$in$, $ex$3
-1000000000 -999999999
0 5
1000000000 1000000000$ex$),
    ('01H100000000000000015S0001', $sl$rotate-array$sl$, 'sample', 1, $in$7 3
1 2 3 4 5 6 7
$in$, $ex$5 6 7 1 2 3 4$ex$),
    ('01H100000000000000015S0002', $sl$rotate-array$sl$, 'sample', 2, $in$4 2
-1 -100 3 99
$in$, $ex$3 99 -1 -100$ex$),
    ('01H100000000000000015H0001', $sl$rotate-array$sl$, 'hidden', 1, $in$5 12
10 20 30 40 50
$in$, $ex$40 50 10 20 30$ex$),
    ('01H100000000000000015H0002', $sl$rotate-array$sl$, 'hidden', 2, $in$6 1
-5 0 5 -10 10 3
$in$, $ex$3 -5 0 5 -10 10$ex$),
    ('01H100000000000000015H0003', $sl$rotate-array$sl$, 'hidden', 3, $in$8 5
1 1 2 2 3 3 4 4
$in$, $ex$2 3 3 4 4 1 1 2$ex$),
    ('01H100000000000000015H0004', $sl$rotate-array$sl$, 'hidden', 4, $in$7 6
1 2 3 4 5 6 7
$in$, $ex$2 3 4 5 6 7 1$ex$),
    ('01H100000000000000015E0001', $sl$rotate-array$sl$, 'edge', 1, $in$4 0
9 8 7 6
$in$, $ex$9 8 7 6$ex$),
    ('01H100000000000000015E0002', $sl$rotate-array$sl$, 'edge', 2, $in$4 4
9 8 7 6
$in$, $ex$9 8 7 6$ex$),
    ('01H100000000000000015E0003', $sl$rotate-array$sl$, 'edge', 3, $in$1 1000000000
42
$in$, $ex$42$ex$),
    ('01H100000000000000016S0001', $sl$product-of-array-except-self$sl$, 'sample', 1, $in$4
1 2 3 4
$in$, $ex$24 12 8 6$ex$),
    ('01H100000000000000016S0002', $sl$product-of-array-except-self$sl$, 'sample', 2, $in$5
-1 1 0 -3 3
$in$, $ex$0 0 9 0 0$ex$),
    ('01H100000000000000016H0001', $sl$product-of-array-except-self$sl$, 'hidden', 1, $in$4
0 2 0 5
$in$, $ex$0 0 0 0$ex$),
    ('01H100000000000000016H0002', $sl$product-of-array-except-self$sl$, 'hidden', 2, $in$3
-2 3 5
$in$, $ex$15 999999997 1000000001$ex$),
    ('01H100000000000000016H0003', $sl$product-of-array-except-self$sl$, 'hidden', 3, $in$6
1000000000 1000000000 1000000000 -1000000000 2 3
$in$, $ex$2058 2058 2058 999997949 999992804 999995205$ex$),
    ('01H100000000000000016H0004', $sl$product-of-array-except-self$sl$, 'hidden', 4, $in$5
1 1 1 1 1
$in$, $ex$1 1 1 1 1$ex$),
    ('01H100000000000000016E0001', $sl$product-of-array-except-self$sl$, 'edge', 1, $in$2
-7 13
$in$, $ex$13 1000000000$ex$),
    ('01H100000000000000016E0002', $sl$product-of-array-except-self$sl$, 'edge', 2, $in$2
0 0
$in$, $ex$0 0$ex$),
    ('01H100000000000000017S0001', $sl$first-missing-positive$sl$, 'sample', 1, $in$3
1 2 0
$in$, $ex$3$ex$),
    ('01H100000000000000017S0002', $sl$first-missing-positive$sl$, 'sample', 2, $in$4
3 4 -1 1
$in$, $ex$2$ex$),
    ('01H100000000000000017H0001', $sl$first-missing-positive$sl$, 'hidden', 1, $in$5
7 8 9 11 12
$in$, $ex$1$ex$),
    ('01H100000000000000017H0002', $sl$first-missing-positive$sl$, 'hidden', 2, $in$5
5 3 1 4 2
$in$, $ex$6$ex$),
    ('01H100000000000000017H0003', $sl$first-missing-positive$sl$, 'hidden', 3, $in$6
1 1 2 2 4 4
$in$, $ex$3$ex$),
    ('01H100000000000000017H0004', $sl$first-missing-positive$sl$, 'hidden', 4, $in$5
-1000000000 1000000000 1 2 4
$in$, $ex$3$ex$),
    ('01H100000000000000017E0001', $sl$first-missing-positive$sl$, 'edge', 1, $in$4
-5 0 -1000000000 -1
$in$, $ex$1$ex$),
    ('01H100000000000000017E0002', $sl$first-missing-positive$sl$, 'edge', 2, $in$1
1
$in$, $ex$2$ex$),
    ('01H100000000000000017E0003', $sl$first-missing-positive$sl$, 'edge', 3, $in$1
2
$in$, $ex$1$ex$),
    ('01H100000000000000018S0001', $sl$set-matrix-zeroes$sl$, 'sample', 1, $in$3 3
1 1 1
1 0 1
1 1 1
$in$, $ex$1 0 1
0 0 0
1 0 1$ex$),
    ('01H100000000000000018S0002', $sl$set-matrix-zeroes$sl$, 'sample', 2, $in$3 4
0 1 2 0
3 4 5 2
1 3 1 5
$in$, $ex$0 0 0 0
0 4 5 0
0 3 1 0$ex$),
    ('01H100000000000000018H0001', $sl$set-matrix-zeroes$sl$, 'hidden', 1, $in$3 3
1 0 3
4 5 6
7 8 9
$in$, $ex$0 0 0
4 0 6
7 0 9$ex$),
    ('01H100000000000000018H0002', $sl$set-matrix-zeroes$sl$, 'hidden', 2, $in$3 3
1 2 3
0 5 6
7 8 9
$in$, $ex$0 2 3
0 0 0
0 8 9$ex$),
    ('01H100000000000000018H0003', $sl$set-matrix-zeroes$sl$, 'hidden', 3, $in$2 3
-1 2 -3
4 -5 6
$in$, $ex$-1 2 -3
4 -5 6$ex$),
    ('01H100000000000000018H0004', $sl$set-matrix-zeroes$sl$, 'hidden', 4, $in$2 2
0 0
0 0
$in$, $ex$0 0
0 0$ex$),
    ('01H100000000000000018E0001', $sl$set-matrix-zeroes$sl$, 'edge', 1, $in$1 1
0
$in$, $ex$0$ex$),
    ('01H100000000000000018E0002', $sl$set-matrix-zeroes$sl$, 'edge', 2, $in$1 1
-1000000000
$in$, $ex$-1000000000$ex$),
    ('01H100000000000000018E0003', $sl$set-matrix-zeroes$sl$, 'edge', 3, $in$1 4
5 0 7 9
$in$, $ex$0 0 0 0$ex$),
    ('01H100000000000000019S0001', $sl$spiral-matrix$sl$, 'sample', 1, $in$3 3
1 2 3
4 5 6
7 8 9
$in$, $ex$1 2 3 6 9 8 7 4 5$ex$),
    ('01H100000000000000019S0002', $sl$spiral-matrix$sl$, 'sample', 2, $in$3 4
1 2 3 4
5 6 7 8
9 10 11 12
$in$, $ex$1 2 3 4 8 12 11 10 9 5 6 7$ex$),
    ('01H100000000000000019H0001', $sl$spiral-matrix$sl$, 'hidden', 1, $in$4 4
1 2 3 4
5 6 7 8
9 10 11 12
13 14 15 16
$in$, $ex$1 2 3 4 8 12 16 15 14 13 9 5 6 7 11 10$ex$),
    ('01H100000000000000019H0002', $sl$spiral-matrix$sl$, 'hidden', 2, $in$4 3
1 2 3
4 5 6
7 8 9
10 11 12
$in$, $ex$1 2 3 6 9 12 11 10 7 4 5 8$ex$),
    ('01H100000000000000019H0003', $sl$spiral-matrix$sl$, 'hidden', 3, $in$2 5
-1 -2 -3 -4 -5
6 7 8 9 10
$in$, $ex$-1 -2 -3 -4 -5 10 9 8 7 6$ex$),
    ('01H100000000000000019H0004', $sl$spiral-matrix$sl$, 'hidden', 4, $in$5 2
1 2
3 4
5 6
7 8
9 10
$in$, $ex$1 2 4 6 8 10 9 7 5 3$ex$),
    ('01H100000000000000019E0001', $sl$spiral-matrix$sl$, 'edge', 1, $in$1 5
10 20 30 40 50
$in$, $ex$10 20 30 40 50$ex$),
    ('01H100000000000000019E0002', $sl$spiral-matrix$sl$, 'edge', 2, $in$5 1
10
20
30
40
50
$in$, $ex$10 20 30 40 50$ex$),
    ('01H100000000000000019E0003', $sl$spiral-matrix$sl$, 'edge', 3, $in$1 1
-99
$in$, $ex$-99$ex$),
    ('01H100000000000000020S0001', $sl$rotate-image$sl$, 'sample', 1, $in$3
1 2 3
4 5 6
7 8 9
$in$, $ex$7 4 1
8 5 2
9 6 3$ex$),
    ('01H100000000000000020S0002', $sl$rotate-image$sl$, 'sample', 2, $in$4
5 1 9 11
2 4 8 10
13 3 6 7
15 14 12 16
$in$, $ex$15 13 2 5
14 3 4 1
12 6 8 9
16 7 10 11$ex$),
    ('01H100000000000000020H0001', $sl$rotate-image$sl$, 'hidden', 1, $in$2
1 2
3 4
$in$, $ex$3 1
4 2$ex$),
    ('01H100000000000000020H0002', $sl$rotate-image$sl$, 'hidden', 2, $in$5
-1 -2 -3 -4 -5
6 7 8 9 10
-11 0 11 12 13
14 15 -16 17 18
19 20 21 22 -23
$in$, $ex$19 14 -11 6 -1
20 15 0 7 -2
21 -16 11 8 -3
22 17 12 9 -4
-23 18 13 10 -5$ex$),
    ('01H100000000000000020H0003', $sl$rotate-image$sl$, 'hidden', 3, $in$3
1000000000 0 -1000000000
1 2 3
-4 -5 -6
$in$, $ex$-4 1 1000000000
-5 2 0
-6 3 -1000000000$ex$),
    ('01H100000000000000020H0004', $sl$rotate-image$sl$, 'hidden', 4, $in$4
1 2 3 4
2 5 6 7
3 6 8 9
4 7 9 0
$in$, $ex$4 3 2 1
7 6 5 2
9 8 6 3
0 9 7 4$ex$),
    ('01H100000000000000020E0001', $sl$rotate-image$sl$, 'edge', 1, $in$1
-42
$in$, $ex$-42$ex$),
    ('01H100000000000000020E0002', $sl$rotate-image$sl$, 'edge', 2, $in$2
7 7
7 7
$in$, $ex$7 7
7 7$ex$),
    ('01H100000000000000021S0001', $sl$search-a-2d-matrix-ii$sl$, 'sample', 1, $in$5 5 4
1 4 7 11 15
2 5 8 12 19
3 6 9 16 22
10 13 14 17 24
18 21 23 26 30
5 20 1 30$in$, $ex$YES
NO
YES
YES$ex$),
    ('01H100000000000000021S0002', $sl$search-a-2d-matrix-ii$sl$, 'sample', 2, $in$2 3 3
-5 0 3
-2 4 8
4 1 -5$in$, $ex$YES
NO
YES$ex$),
    ('01H100000000000000021H0001', $sl$search-a-2d-matrix-ii$sl$, 'hidden', 1, $in$4 6 6
-19 -16 -13 -11 -8 -7
-16 -12 -11 -7 -3 -2
-16 -12 -9 -3 0 0
-15 -11 -8 -3 3 6
-19 6 -3 -10 -999 999$in$, $ex$YES
YES
YES
NO
NO
NO$ex$),
    ('01H100000000000000021H0002', $sl$search-a-2d-matrix-ii$sl$, 'hidden', 2, $in$10 10 6
-47 -47 -45 -42 -42 -40 -40 -39 -39 -39
-47 -44 -43 -40 -37 -34 -33 -32 -32 -29
-46 -44 -42 -39 -37 -34 -30 -27 -26 -24
-45 -41 -39 -37 -34 -31 -28 -24 -21 -19
-45 -41 -38 -34 -34 -28 -28 -23 -19 -19
-44 -40 -36 -32 -30 -26 -25 -23 -18 -18
-43 -37 -34 -31 -30 -25 -22 -21 -18 -16
-40 -34 -33 -30 -29 -25 -19 -16 -13 -13
-38 -34 -31 -28 -28 -22 -18 -15 -10 -10
-36 -33 -30 -25 -25 -20 -17 -12 -10 -9
-39 -36 -26 -35 -8 -48$in$, $ex$YES
YES
YES
NO
NO
NO$ex$),
    ('01H100000000000000021H0003', $sl$search-a-2d-matrix-ii$sl$, 'hidden', 3, $in$8 12 18
1 1 2 3 4 5 6 6 7 7 7 8
1 1 3 4 4 6 7 8 8 8 8 8
2 2 3 4 5 6 7 8 9 9 10 11
3 4 4 4 5 6 8 8 9 9 10 12
4 4 5 5 5 7 9 9 9 10 10 13
5 6 6 6 7 8 10 10 10 11 11 14
5 7 8 8 8 8 11 11 12 13 14 15
5 7 8 8 9 9 11 12 13 14 15 15
-1 0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16$in$, $ex$NO
NO
YES
YES
YES
YES
YES
YES
YES
YES
YES
YES
YES
YES
YES
YES
YES
NO$ex$),
    ('01H100000000000000021H0004', $sl$search-a-2d-matrix-ii$sl$, 'hidden', 4, $in$50 60 8
-994 -988 -983 -976 -973 -963 -953 -952 -952 -945 -943 -936 -931 -922 -919 -912 -902 -892 -883 -873 -864 -854 -850 -847 -840 -833 -827 -823 -814 -808 -800 -800 -798 -793 -790 -786 -780 -778 -777 -769 -767 -766 -758 -754 -745 -739 -732 -731 -729 -723 -720 -710 -705 -700 -690 -681 -671 -668 -664 -663
-994 -983 -975 -971 -969 -953 -945 -942 -939 -930 -926 -920 -918 -912 -905 -899 -893 -885 -874 -863 -859 -844 -842 -832 -826 -817 -813 -812 -809 -805 -800 -795 -785 -780 -780 -779 -771 -762 -762 -756 -747 -740 -733 -730 -730 -722 -720 -719 -715 -712 -705 -700 -700 -695 -688 -679 -662 -656 -648 -648
-990 -980 -969 -963 -955 -950 -942 -933 -924 -917 -917 -907 -898 -897 -896 -890 -880 -877 -872 -863 -852 -836 -827 -819 -810 -803 -796 -786 -776 -771 -769 -765 -763 -758 -754 -750 -740 -730 -730 -729 -719 -718 -716 -708 -707 -697 -694 -689 -685 -680 -680 -678 -678 -669 -662 -658 -648 -638 -632 -630
-990 -979 -966 -958 -947 -943 -936 -930 -921 -909 -903 -902 -893 -890 -887 -879 -879 -872 -863 -855 -842 -826 -816 -814 -810 -798 -789 -779 -774 -764 -764 -760 -750 -750 -747 -737 -727 -718 -710 -701 -700 -696 -690 -687 -680 -675 -675 -670 -668 -659 -655 -646 -646 -640 -630 -628 -626 -618 -610 -604
-987 -976 -958 -950 -943 -936 -931 -929 -918 -903 -894 -892 -887 -879 -869 -864 -855 -853 -853 -847 -833 -826 -806 -803 -802 -795 -781 -771 -766 -756 -752 -751 -748 -745 -735 -729 -718 -708 -701 -694 -691 -681 -678 -674 -672 -666 -660 -657 -650 -643 -639 -639 -631 -624 -621 -621 -616 -607 -600 -596
-985 -973 -956 -944 -941 -930 -930 -929 -908 -894 -890 -881 -874 -871 -862 -859 -847 -840 -830 -830 -830 -821 -804 -796 -791 -784 -776 -765 -756 -746 -739 -730 -729 -725 -724 -719 -708 -704 -694 -693 -688 -672 -667 -666 -662 -659 -649 -647 -645 -639 -638 -628 -619 -615 -605 -602 -594 -591 -589 -582
-978 -970 -956 -934 -929 -919 -911 -906 -906 -891 -888 -877 -874 -867 -856 -856 -846 -831 -820 -812 -812 -809 -795 -788 -781 -773 -765 -757 -751 -740 -729 -729 -719 -714 -712 -707 -701 -694 -684 -674 -667 -659 -650 -647 -640 -637 -637 -627 -620 -617 -608 -599 -598 -593 -586 -584 -582 -582 -578 -573
-973 -966 -953 -934 -922 -917 -908 -904 -904 -882 -880 -875 -871 -859 -855 -853 -838 -821 -819 -802 -796 -795 -794 -785 -778 -765 -765 -756 -748 -737 -720 -711 -710 -707 -704 -698 -689 -681 -671 -671 -661 -655 -645 -635 -630 -624 -624 -615 -608 -608 -602 -590 -583 -581 -581 -571 -570 -566 -559 -555
-965 -963 -949 -929 -917 -907 -900 -890 -886 -876 -872 -872 -870 -855 -846 -845 -831 -816 -814 -800 -792 -788 -782 -781 -774 -755 -745 -738 -735 -735 -715 -705 -697 -696 -686 -679 -676 -668 -663 -660 -660 -648 -635 -631 -621 -616 -610 -608 -608 -602 -594 -587 -581 -581 -578 -568 -566 -561 -559 -545
-962 -952 -942 -926 -912 -899 -893 -887 -882 -867 -865 -860 -853 -851 -841 -836 -821 -814 -810 -790 -780 -779 -779 -776 -770 -750 -737 -731 -729 -723 -715 -695 -686 -682 -678 -675 -666 -663 -662 -660 -657 -642 -632 -624 -611 -601 -593 -590 -588 -578 -572 -566 -556 -552 -550 -542 -536 -536 -534 -534
-961 -950 -935 -925 -905 -899 -892 -877 -872 -866 -863 -852 -843 -839 -829 -822 -817 -808 -802 -782 -779 -775 -770 -770 -764 -746 -730 -720 -715 -711 -706 -693 -678 -673 -663 -653 -648 -645 -635 -633 -632 -628 -626 -624 -606 -601 -591 -585 -582 -570 -570 -566 -556 -550 -545 -533 -523 -515 -512 -510
-956 -941 -933 -916 -902 -898 -890 -873 -866 -862 -857 -849 -837 -831 -825 -822 -814 -804 -797 -779 -775 -769 -766 -765 -755 -739 -723 -718 -713 -702 -695 -693 -672 -665 -662 -645 -638 -636 -627 -626 -617 -617 -617 -613 -598 -596 -581 -581 -571 -569 -562 -561 -547 -541 -536 -524 -517 -508 -501 -497
-954 -932 -928 -906 -899 -894 -889 -871 -864 -856 -846 -841 -829 -825 -820 -814 -806 -803 -792 -771 -763 -763 -762 -752 -749 -736 -716 -711 -704 -698 -687 -684 -662 -654 -647 -641 -635 -625 -616 -611 -606 -597 -588 -581 -573 -567 -564 -554 -550 -547 -537 -535 -527 -519 -517 -516 -514 -504 -494 -488
-945 -924 -920 -903 -891 -887 -886 -862 -852 -842 -841 -837 -820 -819 -816 -806 -804 -803 -784 -763 -755 -745 -742 -732 -726 -720 -706 -696 -690 -686 -677 -675 -656 -651 -647 -637 -629 -619 -613 -601 -591 -587 -577 -567 -561 -554 -550 -541 -538 -538 -527 -522 -518 -513 -508 -500 -494 -486 -486 -482
-935 -922 -917 -901 -890 -882 -872 -859 -850 -833 -831 -826 -811 -803 -793 -784 -783 -783 -783 -753 -746 -736 -727 -725 -723 -714 -700 -692 -683 -683 -675 -673 -654 -642 -636 -626 -616 -609 -607 -595 -585 -580 -576 -557 -547 -544 -534 -526 -524 -523 -522 -517 -517 -512 -502 -490 -485 -477 -471 -464
-931 -921 -911 -901 -882 -873 -868 -857 -845 -825 -818 -817 -806 -802 -786 -778 -772 -762 -755 -746 -742 -727 -727 -719 -716 -704 -700 -683 -679 -676 -668 -664 -650 -633 -625 -619 -613 -603 -597 -590 -582 -575 -570 -553 -543 -533 -526 -526 -514 -513 -509 -508 -498 -497 -490 -480 -473 -468 -462 -457
-925 -918 -903 -897 -881 -871 -866 -849 -844 -822 -813 -803 -797 -789 -778 -770 -764 -755 -754 -738 -736 -726 -717 -711 -704 -701 -694 -680 -676 -672 -665 -664 -648 -623 -620 -619 -608 -594 -588 -579 -576 -566 -565 -547 -539 -532 -517 -513 -513 -510 -502 -496 -490 -485 -485 -475 -466 -456 -452 -452
-925 -910 -901 -897 -874 -863 -854 -843 -838 -815 -812 -794 -790 -779 -768 -768 -760 -750 -746 -736 -736 -724 -708 -706 -695 -695 -690 -672 -670 -664 -655 -647 -644 -623 -619 -615 -602 -584 -583 -571 -566 -560 -553 -540 -535 -531 -510 -500 -495 -492 -484 -474 -469 -466 -466 -464 -457 -446 -436 -426
-919 -901 -899 -897 -866 -863 -847 -839 -837 -813 -810 -790 -790 -777 -758 -748 -739 -736 -729 -719 -709 -706 -703 -698 -688 -683 -683 -670 -668 -654 -649 -643 -637 -613 -609 -605 -597 -578 -573 -568 -557 -555 -548 -532 -532 -527 -507 -492 -488 -478 -470 -461 -455 -452 -442 -433 -428 -423 -421 -413
-919 -892 -892 -883 -866 -856 -845 -832 -822 -807 -800 -782 -780 -769 -752 -742 -729 -719 -716 -714 -701 -693 -685 -685 -680 -673 -672 -662 -654 -648 -643 -639 -631 -612 -605 -605 -593 -575 -569 -561 -547 -545 -544 -527 -522 -515 -497 -487 -480 -476 -464 -456 -448 -445 -432 -424 -422 -413 -410 -401
-912 -883 -882 -876 -864 -855 -840 -830 -815 -798 -794 -774 -767 -761 -747 -741 -726 -713 -709 -700 -691 -688 -677 -677 -672 -667 -663 -652 -644 -639 -630 -620 -620 -610 -595 -595 -587 -571 -562 -560 -545 -535 -534 -527 -519 -512 -487 -481 -479 -467 -454 -448 -446 -436 -429 -423 -415 -413 -401 -400
-902 -876 -870 -861 -861 -853 -833 -820 -809 -789 -786 -772 -757 -757 -747 -732 -716 -708 -706 -697 -687 -678 -667 -659 -658 -654 -652 -646 -639 -633 -629 -611 -607 -599 -587 -580 -574 -567 -552 -552 -539 -532 -532 -525 -515 -505 -477 -470 -469 -463 -444 -436 -431 -425 -415 -407 -406 -397 -397 -393
-899 -869 -865 -855 -854 -848 -833 -818 -804 -781 -775 -772 -747 -745 -741 -727 -715 -701 -695 -694 -685 -673 -667 -656 -654 -652 -650 -639 -629 -620 -613 -603 -602 -595 -580 -571 -562 -560 -550 -550 -534 -531 -525 -524 -511 -500 -467 -463 -462 -459 -439 -433 -422 -414 -407 -402 -400 -390 -386 -385
-895 -867 -859 -853 -847 -838 -827 -818 -794 -777 -767 -763 -744 -738 -729 -721 -707 -694 -684 -682 -672 -669 -666 -649 -642 -637 -630 -629 -620 -616 -604 -602 -598 -592 -577 -561 -551 -550 -549 -546 -534 -521 -512 -507 -507 -493 -466 -455 -450 -442 -431 -422 -414 -413 -404 -398 -389 -382 -382 -377
-886 -857 -850 -848 -841 -838 -824 -810 -786 -770 -764 -756 -742 -734 -726 -719 -704 -692 -682 -678 -667 -665 -656 -643 -634 -627 -627 -619 -618 -613 -598 -589 -588 -581 -576 -556 -549 -544 -537 -534 -526 -512 -503 -493 -486 -484 -465 -450 -450 -433 -431 -416 -404 -404 -396 -394 -389 -372 -370 -366
-882 -853 -845 -836 -828 -826 -821 -802 -782 -765 -754 -748 -734 -734 -721 -719 -695 -686 -675 -670 -666 -656 -648 -639 -633 -622 -617 -617 -609 -602 -591 -585 -579 -576 -575 -555 -546 -544 -537 -532 -525 -512 -496 -486 -476 -467 -461 -444 -438 -427 -421 -406 -402 -400 -387 -386 -377 -369 -361 -352
-881 -844 -841 -829 -823 -820 -817 -801 -782 -764 -748 -745 -728 -722 -721 -716 -690 -678 -665 -659 -657 -654 -640 -638 -626 -616 -607 -604 -604 -594 -589 -584 -578 -569 -562 -554 -545 -535 -528 -528 -518 -512 -492 -484 -475 -464 -452 -442 -437 -419 -415 -402 -392 -384 -377 -374 -371 -368 -361 -343
-875 -840 -833 -820 -813 -806 -798 -795 -772 -754 -739 -730 -719 -714 -704 -699 -686 -669 -658 -653 -643 -634 -626 -619 -619 -614 -604 -595 -590 -582 -581 -576 -572 -567 -556 -550 -537 -527 -526 -525 -510 -504 -489 -474 -470 -457 -445 -437 -428 -410 -410 -400 -391 -382 -371 -371 -365 -363 -360 -333
-868 -835 -824 -814 -804 -798 -796 -788 -772 -753 -735 -722 -715 -713 -698 -695 -681 -664 -657 -650 -643 -632 -626 -619 -616 -607 -595 -590 -589 -581 -577 -572 -567 -566 -554 -543 -535 -519 -518 -514 -504 -502 -484 -474 -468 -450 -435 -435 -418 -403 -403 -398 -383 -381 -367 -366 -365 -356 -353 -332
-861 -833 -821 -808 -795 -785 -776 -773 -767 -745 -729 -718 -715 -713 -697 -687 -681 -664 -651 -646 -636 -624 -622 -613 -604 -602 -595 -583 -581 -573 -566 -564 -559 -551 -544 -538 -525 -518 -516 -504 -495 -488 -474 -465 -459 -440 -434 -434 -417 -400 -396 -395 -374 -369 -365 -365 -355 -347 -343 -326
-860 -832 -819 -806 -790 -783 -774 -768 -766 -736 -728 -716 -705 -696 -691 -687 -672 -662 -651 -636 -635 -619 -610 -601 -596 -586 -576 -575 -569 -562 -554 -550 -550 -547 -540 -529 -525 -515 -514 -502 -493 -483 -468 -462 -452 -438 -429 -419 -414 -394 -387 -383 -368 -363 -361 -352 -346 -337 -335 -321
-851 -831 -814 -801 -783 -774 -768 -759 -752 -731 -726 -713 -697 -687 -684 -683 -667 -659 -650 -629 -622 -609 -606 -591 -588 -583 -569 -568 -559 -550 -540 -530 -529 -529 -526 -519 -517 -513 -503 -499 -487 -477 -465 -457 -446 -438 -426 -411 -401 -393 -382 -372 -362 -358 -354 -343 -334 -331 -327 -319
-842 -824 -813 -800 -774 -766 -761 -757 -745 -723 -717 -712 -687 -687 -676 -667 -664 -651 -646 -627 -615 -602 -593 -587 -586 -575 -564 -561 -553 -542 -531 -522 -512 -512 -509 -499 -490 -486 -482 -482 -475 -468 -465 -448 -444 -438 -425 -404 -392 -384 -382 -366 -360 -353 -347 -339 -334 -326 -316 -308
-834 -822 -811 -798 -773 -759 -751 -744 -738 -714 -706 -701 -687 -686 -674 -667 -660 -648 -641 -624 -606 -597 -586 -582 -577 -573 -558 -549 -547 -538 -530 -514 -502 -494 -485 -478 -470 -468 -466 -461 -452 -449 -445 -436 -435 -428 -420 -400 -382 -382 -377 -362 -354 -346 -337 -331 -327 -324 -312 -300
-830 -815 -810 -796 -765 -751 -749 -741 -734 -712 -706 -700 -680 -676 -665 -662 -650 -647 -634 -616 -603 -589 -582 -579 -569 -566 -557 -548 -539 -533 -528 -510 -492 -486 -479 -476 -467 -465 -456 -455 -445 -442 -434 -431 -425 -416 -410 -398 -377 -369 -368 -357 -353 -338 -328 -325 -323 -316 -308 -300
-826 -809 -799 -791 -765 -751 -744 -732 -730 -705 -696 -690 -677 -674 -655 -648 -644 -639 -631 -611 -598 -587 -580 -572 -568 -560 -556 -542 -529 -528 -522 -500 -489 -478 -471 -461 -460 -460 -452 -443 -434 -426 -425 -415 -411 -410 -405 -393 -368 -363 -358 -357 -353 -337 -324 -320 -319 -315 -301 -296
-823 -806 -791 -783 -765 -743 -733 -732 -722 -696 -687 -684 -674 -668 -651 -644 -644 -636 -624 -606 -595 -577 -575 -568 -563 -556 -555 -534 -524 -519 -515 -498 -481 -477 -467 -451 -445 -439 -439 -432 -430 -425 -420 -411 -404 -394 -388 -379 -367 -357 -351 -342 -337 -333 -317 -309 -303 -298 -296 -296
-815 -805 -782 -772 -762 -742 -727 -720 -710 -696 -686 -681 -664 -661 -647 -642 -641 -631 -618 -603 -590 -573 -564 -564 -559 -548 -541 -525 -522 -510 -503 -492 -480 -468 -466 -443 -441 -435 -428 -427 -427 -419 -416 -411 -398 -394 -381 -371 -357 -348 -339 -333 -332 -322 -315 -299 -295 -294 -293 -289
-805 -799 -781 -765 -753 -740 -723 -718 -709 -689 -686 -680 -657 -653 -644 -638 -638 -628 -617 -602 -590 -566 -555 -547 -547 -547 -532 -519 -515 -504 -500 -487 -475 -467 -457 -435 -426 -422 -416 -407 -405 -397 -391 -383 -376 -370 -370 -368 -348 -340 -331 -329 -328 -318 -306 -295 -292 -285 -278 -270
-803 -798 -773 -756 -751 -738 -717 -716 -701 -682 -672 -672 -654 -652 -636 -628 -625 -621 -608 -594 -587 -556 -546 -537 -530 -529 -519 -516 -515 -499 -493 -479 -468 -459 -457 -427 -416 -410 -408 -400 -395 -394 -383 -374 -366 -361 -361 -360 -341 -337 -325 -320 -318 -315 -305 -291 -288 -275 -268 -266
-796 -795 -768 -755 -747 -732 -710 -704 -698 -672 -669 -667 -654 -645 -633 -624 -621 -614 -606 -592 -581 -552 -536 -533 -527 -526 -516 -510 -503 -490 -482 -471 -468 -454 -454 -424 -413 -400 -390 -381 -376 -375 -365 -365 -358 -350 -347 -340 -335 -325 -323 -314 -306 -296 -288 -281 -281 -274 -261 -257
-790 -786 -768 -751 -742 -727 -704 -696 -688 -668 -666 -659 -654 -641 -626 -619 -616 -613 -602 -582 -574 -542 -529 -524 -515 -510 -505 -504 -495 -485 -481 -469 -466 -447 -442 -416 -408 -393 -386 -374 -372 -363 -356 -356 -354 -347 -337 -329 -320 -310 -301 -298 -292 -287 -278 -270 -264 -255 -247 -243
-786 -776 -761 -750 -734 -727 -703 -688 -678 -659 -651 -650 -645 -638 -625 -614 -607 -599 -590 -574 -565 -542 -525 -514 -505 -498 -496 -486 -481 -481 -475 -469 -465 -442 -434 -411 -405 -392 -378 -366 -363 -353 -353 -345 -340 -330 -323 -323 -316 -306 -299 -296 -289 -279 -273 -269 -254 -244 -239 -235
-785 -773 -761 -749 -732 -724 -693 -685 -669 -656 -648 -646 -643 -637 -615 -605 -598 -597 -588 -567 -562 -540 -521 -509 -504 -494 -489 -480 -472 -468 -464 -456 -446 -442 -429 -406 -402 -386 -378 -358 -348 -347 -345 -341 -340 -323 -313 -313 -307 -303 -290 -289 -280 -272 -266 -260 -252 -240 -237 -234
-778 -772 -753 -742 -722 -721 -688 -684 -662 -653 -639 -631 -621 -621 -605 -599 -592 -583 -581 -565 -555 -530 -513 -505 -499 -488 -488 -475 -463 -458 -457 -448 -438 -433 -420 -398 -396 -381 -375 -348 -344 -343 -342 -340 -333 -321 -308 -302 -300 -296 -287 -277 -271 -264 -262 -254 -246 -232 -228 -222
-778 -768 -745 -737 -713 -703 -686 -684 -661 -646 -632 -623 -613 -611 -596 -587 -586 -577 -572 -562 -546 -522 -505 -495 -486 -477 -469 -469 -461 -458 -457 -438 -435 -426 -420 -398 -386 -381 -370 -339 -330 -330 -330 -329 -321 -311 -301 -294 -294 -288 -287 -275 -270 -256 -251 -247 -243 -229 -225 -221
-777 -758 -737 -732 -711 -696 -676 -668 -651 -637 -628 -615 -607 -607 -591 -579 -579 -572 -562 -556 -537 -515 -503 -486 -486 -475 -460 -452 -447 -437 -430 -427 -423 -420 -415 -391 -382 -377 -368 -339 -327 -325 -315 -315 -305 -302 -294 -292 -286 -276 -273 -264 -257 -256 -250 -240 -234 -229 -217 -207
-777 -755 -737 -724 -702 -686 -672 -662 -650 -630 -619 -614 -606 -597 -585 -570 -564 -558 -550 -544 -530 -508 -497 -484 -476 -467 -450 -441 -431 -424 -422 -416 -408 -408 -398 -385 -375 -371 -367 -329 -323 -319 -308 -304 -304 -302 -286 -277 -272 -263 -261 -257 -257 -247 -240 -232 -228 -221 -212 -204
-777 -752 -728 -718 -699 -677 -670 -652 -649 -628 -613 -604 -594 -594 -582 -563 -555 -546 -536 -533 -520 -505 -496 -482 -475 -467 -445 -435 -425 -422 -422 -412 -403 -400 -394 -384 -373 -361 -353 -329 -323 -313 -308 -297 -292 -289 -285 -267 -260 -253 -250 -246 -240 -239 -239 -224 -214 -207 -199 -190
-774 -750 -722 -714 -692 -669 -662 -643 -638 -625 -607 -602 -589 -582 -578 -558 -551 -546 -528 -527 -518 -502 -491 -474 -470 -464 -435 -430 -423 -420 -413 -404 -393 -383 -377 -372 -369 -361 -347 -323 -314 -307 -297 -291 -282 -272 -271 -258 -249 -244 -237 -234 -233 -228 -228 -224 -209 -198 -193 -185
-994 -663 -774 -185 -591 -2000 100000 -813$in$, $ex$YES
YES
YES
YES
YES
NO
NO
YES$ex$),
    ('01H100000000000000021H0005', $sl$search-a-2d-matrix-ii$sl$, 'hidden', 5, $in$120 100 13
-4994 -4988 -4983 -4978 -4977 -4977 -4977 -4977 -4974 -4974 -4974 -4970 -4965 -4960 -4955 -4948 -4945 -4942 -4936 -4931 -4928 -4928 -4925 -4925 -4919 -4915 -4908 -4903 -4902 -4900 -4895 -4888 -4881 -4881 -4881 -4874 -4867 -4865 -4858 -4854 -4847 -4844 -4838 -4835 -4833 -4830 -4830 -4827 -4826 -4820 -4817 -4810 -4807 -4802 -4802 -4799 -4792 -4789 -4788 -4781 -4781 -4781 -4775 -4771 -4766 -4759 -4755 -4753 -4751 -4744 -4739 -4733 -4727 -4721 -4715 -4710 -4703 -4699 -4695 -4694 -4691 -4684 -4679 -4673 -4669 -4667 -4662 -4662 -4662 -4662 -4658 -4653 -4651 -4644 -4641 -4635 -4629 -4625 -4622 -4615
-4989 -4983 -4980 -4977 -4970 -4969 -4963 -4959 -4958 -4952 -4946 -4944 -4944 -4943 -4942 -4939 -4936 -4929 -4929 -4923 -4921 -4920 -4918 -4916 -4916 -4910 -4907 -4897 -4894 -4887 -4885 -4884 -4877 -4875 -4869 -4865 -4865 -4858 -4853 -4850 -4843 -4842 -4836 -4829 -4825 -4818 -4814 -4811 -4805 -4805 -4800 -4793 -4791 -4789 -4788 -4781 -4778 -4772 -4768 -4765 -4762 -4760 -4760 -4759 -4754 -4749 -4745 -4742 -4742 -4735 -4729 -4722 -4720 -4717 -4712 -4709 -4702 -4692 -4691 -4689 -4682 -4677 -4677 -4667 -4667 -4665 -4658 -4655 -4648 -4642 -4642 -4640 -4640 -4636 -4633 -4626 -4619 -4614 -4608 -4601
-4985 -4983 -4979 -4977 -4965 -4958 -4957 -4957 -4957 -4948 -4940 -4935 -4933 -4927 -4927 -4927 -4925 -4925 -4919 -4919 -4917 -4910 -4909 -4905 -4902 -4898 -4893 -4891 -4890 -4884 -4880 -4879 -4875 -4875 -4867 -4865 -4864 -4853 -4849 -4844 -4840 -4836 -4832 -4828 -4825 -4817 -4814 -4810 -4802 -4797 -4791 -4784 -4779 -4772 -4765 -4760 -4753 -4751 -4747 -4740 -4733 -4730 -4730 -4728 -4721 -4719 -4716 -4713 -4709 -4702 -4702 -4700 -4697 -4690 -4690 -4687 -4681 -4677 -4672 -4667 -4662 -4660 -4654 -4648 -4645 -4638 -4637 -4632 -4630 -4627 -4624 -4622 -4622 -4621 -4618 -4612 -4612 -4608 -4604 -4597
-4979 -4973 -4969 -4962 -4961 -4953 -4950 -4947 -4942 -4940 -4939 -4928 -4923 -4919 -4916 -4913 -4908 -4902 -4896 -4894 -4888 -4886 -4884 -4882 -4877 -4877 -4873 -4867 -4861 -4860 -4854 -4848 -4847 -4843 -4840 -4833 -4829 -4824 -4824 -4822 -4819 -4818 -4811 -4808 -4804 -4800 -4800 -4795 -4792 -4792 -4784 -4781 -4778 -4768 -4765 -4757 -4751 -4748 -4747 -4740 -4727 -4725 -4725 -4718 -4716 -4715 -4714 -4713 -4706 -4699 -4698 -4693 -4687 -4686 -4684 -4680 -4678 -4673 -4672 -4666 -4655 -4654 -4653 -4644 -4643 -4636 -4631 -4626 -4621 -4621 -4615 -4613 -4608 -4608 -4607 -4602 -4598 -4592 -4586 -4581
-4975 -4966 -4961 -4955 -4954 -4950 -4945 -4945 -4936 -4929 -4926 -4920 -4916 -4909 -4903 -4901 -4899 -4895 -4888 -4887 -4884 -4879 -4878 -4871 -4871 -4864 -4864 -4862 -4860 -4857 -4849 -4847 -4845 -4839 -4838 -4829 -4829 -4823 -4822 -4818 -4815 -4809 -4807 -4806 -4799 -4796 -4791 -4786 -4783 -4782 -4781 -4779 -4773 -4763 -4757 -4750 -4749 -4748 -4744 -4738 -4720 -4716 -4710 -4706 -4701 -4694 -4694 -4690 -4687 -4682 -4676 -4674 -4670 -4670 -4666 -4662 -4657 -4650 -4643 -4636 -4630 -4630 -4625 -4620 -4616 -4613 -4610 -4607 -4600 -4595 -4588 -4584 -4579 -4578 -4578 -4572 -4570 -4569 -4563 -4558
-4969 -4966 -4960 -4949 -4944 -4937 -4930 -4930 -4924 -4921 -4920 -4919 -4912 -4909 -4903 -4899 -4898 -4895 -4887 -4881 -4876 -4876 -4869 -4866 -4863 -4863 -4861 -4860 -4859 -4852 -4842 -4838 -4837 -4833 -4833 -4829 -4829 -4823 -4819 -4816 -4813 -4805 -4799 -4794 -4793 -4793 -4786 -4780 -4777 -4771 -4770 -4767 -4760 -4758 -4754 -4743 -4740 -4733 -4728 -4722 -4717 -4715 -4707 -4705 -4697 -4693 -4693 -4685 -4681 -4678 -4674 -4672 -4668 -4667 -4662 -4658 -4656 -4644 -4643 -4635 -4630 -4629 -4625 -4615 -4609 -4607 -4601 -4601 -4596 -4588 -4587 -4581 -4576 -4576 -4574 -4567 -4564 -4563 -4560 -4555
-4968 -4961 -4956 -4942 -4936 -4931 -4926 -4919 -4915 -4910 -4906 -4901 -4897 -4892 -4886 -4882 -4882 -4878 -4875 -4869 -4865 -4860 -4859 -4856 -4850 -4844 -4837 -4830 -4830 -4824 -4821 -4815 -4810 -4810 -4805 -4800 -4799 -4792 -4788 -4785 -4781 -4776 -4769 -4768 -4764 -4762 -4760 -4757 -4753 -4750 -4743 -4741 -4741 -4738 -4737 -4733 -4730 -4729 -4728 -4715 -4713 -4707 -4706 -4699 -4691 -4689 -4683 -4680 -4673 -4673 -4669 -4666 -4662 -4657 -4650 -4648 -4643 -4643 -4642 -4630 -4623 -4618 -4614 -4611 -4603 -4598 -4593 -4592 -4588 -4585 -4583 -4577 -4573 -4570 -4563 -4557 -4552 -4550 -4543 -4537
-4964 -4954 -4948 -4941 -4932 -4925 -4923 -4915 -4908 -4903 -4903 -4895 -4891 -4889 -4884 -4879 -4872 -4869 -4862 -4855 -4849 -4847 -4847 -4842 -4841 -4837 -4831 -4826 -4820 -4817 -4815 -4814 -4809 -4804 -4798 -4798 -4798 -4792 -4787 -4784 -4778 -4774 -4769 -4768 -4759 -4759 -4754 -4751 -4750 -4748 -4740 -4733 -4727 -4726 -4720 -4713 -4711 -4710 -4704 -4702 -4695 -4688 -4687 -4685 -4682 -4680 -4675 -4669 -4663 -4658 -4656 -4651 -4647 -4643 -4641 -4639 -4634 -4633 -4630 -4624 -4617 -4615 -4614 -4611 -4596 -4590 -4588 -4583 -4576 -4571 -4567 -4560 -4553 -4551 -4544 -4541 -4541 -4537 -4534 -4533
-4964 -4947 -4947 -4934 -4926 -4919 -4917 -4914 -4904 -4897 -4892 -4887 -4883 -4876 -4869 -4868 -4862 -4856 -4849 -4843 -4837 -4831 -4826 -4826 -4821 -4819 -4814 -4810 -4803 -4796 -4795 -4788 -4784 -4780 -4776 -4776 -4773 -4771 -4767 -4760 -4755 -4752 -4749 -4745 -4745 -4745 -4745 -4740 -4740 -4739 -4737 -4728 -4726 -4726 -4713 -4706 -4700 -4699 -4694 -4691 -4686 -4686 -4682 -4676 -4669 -4666 -4661 -4658 -4654 -4651 -4647 -4647 -4644 -4636 -4634 -4633 -4630 -4630 -4630 -4619 -4613 -4613 -4610 -4607 -4596 -4589 -4583 -4583 -4570 -4568 -4560 -4555 -4550 -4550 -4543 -4541 -4534 -4531 -4528 -4524
-4958 -4940 -4939 -4933 -4921 -4918 -4911 -4906 -4904 -4892 -4890 -4882 -4878 -4876 -4869 -4864 -4858 -4855 -4849 -4838 -4833 -4824 -4822 -4815 -4809 -4805 -4800 -4800 -4793 -4788 -4783 -4782 -4778 -4775 -4768 -4761 -4760 -4759 -4755 -4751 -4747 -4740 -4736 -4732 -4728 -4728 -4723 -4722 -4718 -4714 -4709 -4703 -4697 -4692 -4686 -4680 -4680 -4678 -4672 -4671 -4667 -4667 -4666 -4662 -4658 -4657 -4653 -4653 -4646 -4641 -4634 -4632 -4625 -4622 -4620 -4616 -4610 -4605 -4601 -4595 -4589 -4587 -4583 -4581 -4575 -4569 -4565 -4562 -4556 -4555 -4555 -4555 -4546 -4542 -4538 -4535 -4532 -4531 -4524 -4523
-4955 -4940 -4933 -4929 -4914 -4907 -4906 -4900 -4897 -4892 -4887 -4877 -4874 -4869 -4868 -4861 -4856 -4855 -4845 -4834 -4828 -4821 -4814 -4810 -4806 -4800 -4795 -4793 -4791 -4786 -4783 -4781 -4775 -4774 -4766 -4754 -4750 -4743 -4743 -4743 -4742 -4738 -4733 -4730 -4722 -4717 -4715 -4715 -4715 -4713 -4703 -4703 -4695 -4689 -4686 -4674 -4670 -4670 -4664 -4660 -4656 -4653 -4646 -4644 -4642 -4638 -4632 -4628 -4627 -4622 -4618 -4615 -4609 -4608 -4607 -4600 -4596 -4596 -4593 -4592 -4583 -4576 -4576 -4574 -4573 -4568 -4565 -4555 -4553 -4553 -4548 -4542 -4541 -4535 -4535 -4529 -4525 -4519 -4516 -4511
-4949 -4936 -4930 -4923 -4913 -4901 -4895 -4889 -4886 -4881 -4875 -4870 -4864 -4864 -4859 -4853 -4850 -4847 -4845 -4827 -4820 -4815 -4813 -4807 -4804 -4799 -4792 -4788 -4781 -4780 -4776 -4775 -4771 -4770 -4766 -4753 -4744 -4738 -4734 -4734 -4727 -4722 -4722 -4715 -4709 -4709 -4704 -4697 -4697 -4695 -4688 -4687 -4683 -4676 -4669 -4662 -4656 -4654 -4648 -4645 -4638 -4634 -4627 -4621 -4618 -4615 -4610 -4610 -4607 -4604 -4603 -4599 -4596 -4590 -4584 -4580 -4575 -4573 -4570 -4567 -4567 -4565 -4558 -4551 -4545 -4543 -4538 -4538 -4531 -4529 -4525 -4522 -4519 -4516 -4515 -4514 -4512 -4512 -4507 -4507
-4945 -4935 -4925 -4919 -4906 -4896 -4894 -4883 -4879 -4879 -4869 -4869 -4857 -4854 -4849 -4848 -4843 -4839 -4832 -4826 -4815 -4810 -4804 -4800 -4796 -4794 -4787 -4782 -4781 -4774 -4771 -4764 -4759 -4759 -4753 -4751 -4738 -4734 -4727 -4727 -4724 -4721 -4721 -4709 -4703 -4699 -4694 -4693 -4691 -4685 -4680 -4674 -4667 -4662 -4662 -4662 -4649 -4648 -4648 -4642 -4632 -4631 -4622 -4615 -4612 -4612 -4605 -4598 -4597 -4597 -4592 -4586 -4584 -4578 -4578 -4575 -4575 -4573 -4570 -4563 -4558 -4557 -4556 -4549 -4543 -4537 -4534 -4530 -4529 -4524 -4518 -4515 -4510 -4510 -4506 -4499 -4499 -4496 -4492 -4491
-4940 -4932 -4923 -4918 -4906 -4893 -4890 -4878 -4871 -4866 -4859 -4859 -4851 -4848 -4847 -4841 -4836 -4833 -4831 -4821 -4810 -4806 -4802 -4793 -4793 -4792 -4785 -4781 -4776 -4771 -4765 -4764 -4757 -4750 -4749 -4745 -4736 -4727 -4720 -4713 -4710 -4707 -4705 -4703 -4698 -4692 -4689 -4685 -4684 -4682 -4679 -4671 -4661 -4655 -4649 -4643 -4643 -4641 -4640 -4639 -4625 -4620 -4617 -4613 -4606 -4603 -4603 -4593 -4593 -4590 -4588 -4583 -4579 -4573 -4570 -4568 -4563 -4559 -4552 -4550 -4546 -4546 -4542 -4540 -4540 -4532 -4530 -4525 -4521 -4520 -4511 -4510 -4503 -4499 -4498 -4493 -4489 -4489 -4484 -4479
-4936 -4928 -4923 -4911 -4904 -4888 -4881 -4872 -4864 -4864 -4856 -4850 -4846 -4846 -4846 -4840 -4833 -4826 -4823 -4821 -4807 -4802 -4798 -4793 -4786 -4779 -4779 -4778 -4775 -4764 -4759 -4752 -4745 -4739 -4733 -4728 -4727 -4721 -4719 -4706 -4700 -4700 -4695 -4690 -4687 -4682 -4675 -4670 -4668 -4668 -4662 -4659 -4652 -4648 -4645 -4640 -4634 -4629 -4624 -4618 -4615 -4614 -4610 -4608 -4606 -4603 -4603 -4592 -4589 -4588 -4587 -4580 -4573 -4567 -4567 -4567 -4563 -4556 -4547 -4546 -4542 -4541 -4541 -4536 -4534 -4526 -4522 -4517 -4510 -4506 -4503 -4499 -4497 -4496 -4492 -4492 -4483 -4482 -4481 -4477
-4934 -4926 -4921 -4905 -4902 -4884 -4875 -4865 -4863 -4856 -4851 -4849 -4846 -4839 -4838 -4834 -4831 -4821 -4821 -4817 -4805 -4802 -4795 -4791 -4779 -4776 -4774 -4770 -4769 -4762 -4759 -4752 -4741 -4733 -4727 -4722 -4721 -4720 -4712 -4705 -4696 -4694 -4691 -4685 -4682 -4679 -4669 -4665 -4665 -4665 -4661 -4657 -4646 -4642 -4635 -4634 -4629 -4629 -4619 -4617 -4615 -4612 -4610 -4605 -4598 -4597 -4592 -4585 -4579 -4578 -4576 -4571 -4565 -4560 -4556 -4550 -4549 -4544 -4539 -4534 -4530 -4529 -4522 -4516 -4509 -4508 -4508 -4503 -4498 -4493 -4491 -4491 -4489 -4487 -4483 -4479 -4472 -4469 -4468 -4462
-4931 -4921 -4921 -4904 -4900 -4884 -4868 -4862 -4858 -4849 -4848 -4847 -4846 -4832 -4827 -4824 -4823 -4817 -4813 -4813 -4805 -4795 -4791 -4784 -4772 -4771 -4771 -4769 -4763 -4758 -4757 -4752 -4737 -4726 -4725 -4720 -4714 -4712 -4706 -4700 -4695 -4690 -4683 -4676 -4670 -4668 -4665 -4665 -4660 -4657 -4655 -4651 -4646 -4640 -4634 -4628 -4624 -4623 -4614 -4613 -4609 -4606 -4599 -4596 -4591 -4584 -4582 -4580 -4574 -4569 -4566 -4559 -4553 -4553 -4552 -4543 -4538 -4532 -4525 -4518 -4517 -4517 -4514 -4511 -4509 -4502 -4500 -4496 -4494 -4488 -4483 -4476 -4471 -4466 -4464 -4457 -4450 -4444 -4440 -4434
-4928 -4917 -4917 -4903 -4897 -4883 -4863 -4862 -4856 -4844 -4838 -4835 -4828 -4825 -4824 -4818 -4816 -4811 -4807 -4806 -4803 -4793 -4786 -4779 -4765 -4760 -4760 -4756 -4753 -4753 -4750 -4747 -4736 -4725 -4725 -4720 -4708 -4706 -4700 -4695 -4688 -4681 -4674 -4669 -4663 -4663 -4657 -4657 -4655 -4653 -4646 -4645 -4644 -4633 -4630 -4621 -4620 -4615 -4614 -4610 -4602 -4598 -4594 -4587 -4584 -4578 -4574 -4572 -4572 -4564 -4562 -4554 -4550 -4547 -4547 -4540 -4531 -4529 -4519 -4513 -4513 -4509 -4509 -4509 -4503 -4501 -4499 -4495 -4490 -4488 -4478 -4476 -4470 -4466 -4458 -4455 -4446 -4437 -4431 -4427
-4928 -4913 -4909 -4903 -4895 -4883 -4862 -4857 -4850 -4841 -4832 -4832 -4824 -4823 -4822 -4814 -4808 -4804 -4804 -4797 -4792 -4788 -4786 -4775 -4758 -4757 -4754 -4748 -4748 -4742 -4742 -4737 -4730 -4719 -4717 -4710 -4704 -4697 -4696 -4690 -4688 -4675 -4669 -4664 -4662 -4657 -4656 -4651 -4647 -4640 -4633 -4628 -4627 -4627 -4622 -4616 -4615 -4612 -4606 -4605 -4595 -4595 -4589 -4583 -4582 -4572 -4572 -4569 -4569 -4557 -4550 -4546 -4541 -4538 -4534 -4534 -4531 -4528 -4513 -4512 -4505 -4504 -4500 -4493 -4493 -4493 -4488 -4482 -4477 -4471 -4470 -4464 -4459 -4454 -4450 -4449 -4442 -4437 -4428 -4427
-4928 -4909 -4905 -4903 -4895 -4883 -4861 -4854 -4846 -4837 -4828 -4827 -4822 -4818 -4818 -4811 -4802 -4796 -4794 -4793 -4790 -4786 -4786 -4773 -4755 -4755 -4753 -4744 -4740 -4737 -4732 -4725 -4724 -4717 -4714 -4704 -4702 -4694 -4691 -4690 -4685 -4674 -4662 -4656 -4649 -4646 -4639 -4636 -4632 -4629 -4628 -4627 -4624 -4617 -4616 -4612 -4605 -4602 -4595 -4592 -4588 -4583 -4577 -4570 -4568 -4561 -4561 -4560 -4559 -4552 -4548 -4540 -4533 -4529 -4522 -4519 -4517 -4514 -4512 -4506 -4505 -4500 -4500 -4487 -4484 -4477 -4477 -4475 -4470 -4469 -4463 -4458 -4453 -4447 -4446 -4443 -4438 -4432 -4427 -4425
-4927 -4907 -4900 -4897 -4891 -4879 -4857 -4849 -4842 -4831 -4828 -4826 -4820 -4812 -4805 -4805 -4796 -4789 -4783 -4777 -4771 -4764 -4759 -4759 -4748 -4746 -4746 -4737 -4732 -4730 -4728 -4718 -4718 -4710 -4705 -4699 -4697 -4691 -4690 -4688 -4683 -4673 -4659 -4653 -4647 -4641 -4632 -4625 -4622 -4615 -4615 -4609 -4602 -4597 -4592 -4585 -4583 -4580 -4579 -4573 -4572 -4571 -4567 -4566 -4559 -4552 -4548 -4543 -4539 -4538 -4537 -4531 -4525 -4523 -4515 -4512 -4509 -4504 -4497 -4491 -4484 -4480 -4474 -4469 -4465 -4460 -4460 -4458 -4458 -4451 -4451 -4446 -4442 -4439 -4435 -4433 -4427 -4424 -4421 -4417
-4925 -4905 -4899 -4891 -4884 -4872 -4857 -4848 -4838 -4826 -4824 -4818 -4815 -4809 -4804 -4803 -4790 -4785 -4781 -4770 -4768 -4763 -4757 -4750 -4748 -4746 -4741 -4736 -4725 -4725 -4719 -4717 -4716 -4706 -4704 -4697 -4692 -4685 -4683 -4682 -4677 -4669 -4659 -4651 -4640 -4635 -4630 -4621 -4616 -4609 -4609 -4608 -4596 -4591 -4587 -4579 -4574 -4573 -4571 -4566 -4564 -4557 -4557 -4551 -4550 -4545 -4541 -4536 -4532 -4530 -4528 -4526 -4518 -4511 -4509 -4503 -4502 -4502 -4494 -4484 -4481 -4476 -4467 -4466 -4465 -4460 -4460 -4456 -4451 -4449 -4443 -4438 -4432 -4432 -4430 -4428 -4422 -4420 -4415 -4412
-4922 -4900 -4894 -4885 -4884 -4869 -4856 -4842 -4833 -4823 -4816 -4809 -4806 -4800 -4795 -4790 -4789 -4784 -4781 -4769 -4768 -4756 -4753 -4744 -4741 -4735 -4729 -4728 -4722 -4717 -4717 -4714 -4713 -4700 -4700 -4696 -4688 -4685 -4676 -4674 -4674 -4669 -4656 -4650 -4637 -4628 -4626 -4617 -4613 -4609 -4603 -4600 -4596 -4590 -4580 -4579 -4568 -4564 -4557 -4556 -4551 -4545 -4543 -4539 -4535 -4535 -4532 -4526 -4522 -4522 -4515 -4511 -4509 -4504 -4498 -4495 -4494 -4491 -4488 -4482 -4481 -4469 -4463 -4459 -4454 -4451 -4451 -4448 -4447 -4440 -4438 -4433 -4430 -4425 -4424 -4417 -4416 -4411 -4410 -4410
-4915 -4894 -4887 -4881 -4880 -4863 -4853 -4838 -4833 -4822 -4811 -4803 -4803 -4798 -4790 -4790 -4784 -4777 -4775 -4762 -4761 -4749 -4747 -4738 -4736 -4735 -4723 -4719 -4712 -4709 -4703 -4698 -4692 -4688 -4681 -4677 -4673 -4672 -4666 -4660 -4655 -4655 -4654 -4644 -4637 -4624 -4623 -4610 -4610 -4607 -4601 -4597 -4594 -4587 -4580 -4575 -4561 -4561 -4551 -4547 -4546 -4545 -4538 -4531 -4527 -4523 -4523 -4516 -4513 -4506 -4504 -4500 -4496 -4496 -4489 -4482 -4482 -4477 -4475 -4469 -4465 -4465 -4458 -4451 -4449 -4445 -4438 -4436 -4429 -4424 -4424 -4420 -4418 -4417 -4412 -4409 -4402 -4401 -4400 -4397
-4913 -4892 -4886 -4876 -4871 -4859 -4853 -4834 -4826 -4817 -4807 -4801 -4799 -4796 -4788 -4788 -4779 -4772 -4765 -4755 -4754 -4743 -4739 -4733 -4726 -4720 -4715 -4709 -4707 -4705 -4701 -4696 -4689 -4686 -4678 -4672 -4667 -4661 -4661 -4654 -4647 -4644 -4642 -4642 -4635 -4621 -4621 -4603 -4602 -4600 -4597 -4591 -4589 -4580 -4576 -4569 -4559 -4559 -4544 -4539 -4538 -4534 -4528 -4522 -4521 -4515 -4511 -4507 -4506 -4501 -4499 -4492 -4491 -4490 -4485 -4476 -4476 -4469 -4465 -4461 -4455 -4455 -4451 -4449 -4447 -4438 -4431 -4430 -4427 -4424 -4418 -4417 -4415 -4409 -4407 -4407 -4396 -4389 -4386 -4382
-4910 -4890 -4886 -4874 -4867 -4859 -4850 -4830 -4819 -4813 -4802 -4797 -4796 -4796 -4783 -4776 -4773 -4768 -4758 -4753 -4750 -4738 -4738 -4732 -4721 -4717 -4712 -4703 -4697 -4693 -4692 -4687 -4687 -4686 -4676 -4668 -4660 -4660 -4660 -4652 -4642 -4637 -4631 -4629 -4622 -4620 -4613 -4596 -4593 -4591 -4587 -4586 -4584 -4579 -4573 -4563 -4553 -4552 -4539 -4537 -4537 -4533 -4522 -4516 -4509 -4507 -4501 -4499 -4497 -4497 -4493 -4485 -4480 -4475 -4470 -4467 -4462 -4455 -4452 -4446 -4446 -4442 -4436 -4432 -4430 -4426 -4420 -4414 -4414 -4410 -4403 -4402 -4402 -4400 -4393 -4392 -4388 -4384 -4381 -4379
-4905 -4883 -4882 -4872 -4862 -4857 -4846 -4824 -4814 -4808 -4800 -4795 -4792 -4791 -4778 -4771 -4767 -4763 -4756 -4749 -4744 -4734 -4734 -4731 -4714 -4714 -4709 -4696 -4690 -4687 -4684 -4682 -4679 -4676 -4676 -4667 -4655 -4650 -4649 -4646 -4641 -4635 -4628 -4624 -4620 -4616 -4606 -4595 -4586 -4582 -4576 -4572 -4570 -4566 -4566 -4560 -4550 -4547 -4539 -4537 -4536 -4532 -4520 -4515 -4504 -4504 -4498 -4493 -4493 -4487 -4480 -4475 -4473 -4471 -4469 -4462 -4457 -4455 -4447 -4441 -4437 -4435 -4431 -4424 -4417 -4411 -4407 -4407 -4403 -4403 -4400 -4399 -4393 -4387 -4386 -4385 -4385 -4381 -4379 -4372
-4904 -4880 -4876 -4868 -4860 -4851 -4842 -4817 -4809 -4804 -4797 -4795 -4790 -4790 -4772 -4765 -4761 -4757 -4754 -4743 -4743 -4734 -4728 -4727 -4707 -4704 -4698 -4690 -4689 -4681 -4676 -4675 -4673 -4668 -4668 -4660 -4648 -4642 -4642 -4637 -4630 -4626 -4621 -4616 -4611 -4610 -4605 -4591 -4585 -4575 -4568 -4567 -4563 -4558 -4554 -4552 -4543 -4537 -4532 -4529 -4526 -4521 -4519 -4511 -4498 -4492 -4491 -4485 -4479 -4477 -4473 -4469 -4462 -4456 -4454 -4453 -4447 -4442 -4435 -4433 -4432 -4428 -4427 -4424 -4416 -4411 -4404 -4398 -4396 -4389 -4383 -4382 -4379 -4374 -4370 -4370 -4365 -4363 -4361 -4356
-4898 -4875 -4868 -4866 -4854 -4845 -4839 -4816 -4807 -4800 -4794 -4791 -4787 -4785 -4765 -4762 -4761 -4757 -4754 -4736 -4731 -4729 -4726 -4721 -4707 -4704 -4692 -4687 -4682 -4681 -4673 -4667 -4661 -4656 -4654 -4650 -4641 -4637 -4631 -4627 -4625 -4622 -4621 -4616 -4605 -4598 -4593 -4588 -4578 -4570 -4566 -4566 -4562 -4556 -4551 -4545 -4543 -4530 -4524 -4520 -4514 -4514 -4510 -4505 -4497 -4490 -4489 -4485 -4477 -4473 -4471 -4464 -4459 -4451 -4449 -4444 -4441 -4435 -4434 -4433 -4427 -4422 -4422 -4416 -4410 -4406 -4403 -4393 -4389 -4383 -4378 -4374 -4374 -4374 -4369 -4363 -4356 -4352 -4349 -4348
-4894 -4874 -4864 -4861 -4852 -4841 -4837 -4809 -4800 -4793 -4793 -4785 -4779 -4778 -4758 -4754 -4749 -4748 -4746 -4736 -4728 -4722 -4717 -4711 -4702 -4700 -4686 -4681 -4675 -4672 -4670 -4662 -4659 -4649 -4646 -4640 -4633 -4628 -4623 -4620 -4613 -4606 -4605 -4599 -4592 -4588 -4585 -4583 -4575 -4570 -4561 -4555 -4549 -4543 -4537 -4535 -4528 -4522 -4517 -4513 -4506 -4499 -4499 -4493 -4492 -4485 -4481 -4474 -4469 -4467 -4461 -4459 -4453 -4445 -4438 -4433 -4427 -4426 -4420 -4417 -4412 -4410 -4407 -4401 -4395 -4395 -4389 -4384 -4383 -4380 -4377 -4371 -4370 -4363 -4362 -4358 -4355 -4347 -4342 -4336
-4891 -4873 -4864 -4854 -4849 -4838 -4836 -4807 -4799 -4793 -4788 -4782 -4773 -4770 -4755 -4749 -4749 -4741 -4734 -4734 -4726 -4720 -4712 -4706 -4701 -4700 -4681 -4681 -4674 -4668 -4668 -4655 -4652 -4645 -4644 -4635 -4630 -4628 -4620 -4616 -4612 -4599 -4595 -4588 -4585 -4578 -4571 -4564 -4557 -4553 -4549 -4547 -4544 -4537 -4533 -4529 -4524 -4519 -4514 -4513 -4505 -4497 -4490 -4485 -4478 -4472 -4472 -4467 -4462 -4458 -4457 -4454 -4449 -4443 -4434 -4428 -4423 -4419 -4419 -4416 -4411 -4408 -4400 -4396 -4391 -4387 -4382 -4376 -4369 -4369 -4367 -4364 -4362 -4362 -4362 -4352 -4351 -4343 -4338 -4329
-4889 -4866 -4858 -4854 -4849 -4831 -4824 -4805 -4799 -4786 -4786 -4777 -4771 -4770 -4755 -4749 -4745 -4735 -4729 -4728 -4721 -4716 -4706 -4700 -4700 -4700 -4676 -4675 -4672 -4665 -4661 -4649 -4643 -4643 -4640 -4634 -4625 -4620 -4616 -4615 -4609 -4597 -4592 -4582 -4578 -4578 -4566 -4564 -4557 -4548 -4548 -4544 -4538 -4535 -4527 -4520 -4515 -4508 -4503 -4502 -4497 -4493 -4486 -4484 -4473 -4465 -4465 -4465 -4457 -4454 -4449 -4448 -4445 -4442 -4427 -4422 -4422 -4419 -4412 -4409 -4403 -4400 -4394 -4389 -4382 -4380 -4375 -4368 -4363 -4360 -4359 -4354 -4352 -4351 -4350 -4346 -4343 -4342 -4337 -4324
-4887 -4863 -4853 -4847 -4841 -4830 -4823 -4800 -4798 -4779 -4774 -4770 -4768 -4768 -4755 -4745 -4740 -4734 -4725 -4719 -4719 -4713 -4706 -4698 -4697 -4696 -4675 -4672 -4668 -4662 -4660 -4645 -4643 -4636 -4629 -4625 -4622 -4617 -4613 -4608 -4607 -4596 -4586 -4581 -4573 -4572 -4560 -4554 -4550 -4543 -4543 -4538 -4532 -4532 -4520 -4517 -4512 -4501 -4501 -4495 -4492 -4492 -4485 -4480 -4473 -4465 -4462 -4462 -4454 -4449 -4449 -4442 -4442 -4435 -4426 -4416 -4412 -4406 -4400 -4393 -4388 -4384 -4380 -4378 -4372 -4372 -4367 -4366 -4362 -4354 -4354 -4353 -4350 -4343 -4340 -4333 -4328 -4327 -4321 -4320
-4886 -4856 -4848 -4846 -4834 -4825 -4821 -4793 -4788 -4772 -4770 -4767 -4767 -4767 -4750 -4738 -4731 -4729 -4722 -4719 -4714 -4706 -4699 -4694 -4692 -4690 -4669 -4669 -4665 -4658 -4656 -4638 -4631 -4626 -4622 -4618 -4611 -4606 -4602 -4599 -4594 -4588 -4581 -4574 -4573 -4569 -4557 -4552 -4549 -4543 -4541 -4537 -4525 -4525 -4518 -4511 -4510 -4494 -4488 -4484 -4480 -4476 -4474 -4468 -4462 -4456 -4450 -4448 -4443 -4436 -4430 -4425 -4418 -4416 -4410 -4404 -4404 -4399 -4394 -4386 -4381 -4379 -4377 -4375 -4366 -4363 -4359 -4359 -4352 -4347 -4347 -4342 -4340 -4334 -4329 -4329 -4321 -4318 -4315 -4314
-4886 -4853 -4847 -4845 -4832 -4823 -4817 -4791 -4782 -4769 -4769 -4762 -4756 -4755 -4745 -4736 -4729 -4728 -4715 -4708 -4703 -4702 -4698 -4692 -4686 -4684 -4665 -4660 -4653 -4653 -4649 -4635 -4630 -4623 -4620 -4617 -4611 -4602 -4601 -4597 -4589 -4581 -4578 -4572 -4566 -4562 -4550 -4544 -4537 -4532 -4532 -4532 -4522 -4515 -4508 -4504 -4504 -4490 -4488 -4480 -4474 -4469 -4467 -4464 -4457 -4454 -4444 -4441 -4440 -4432 -4430 -4423 -4413 -4408 -4402 -4400 -4399 -4393 -4386 -4385 -4380 -4375 -4371 -4370 -4360 -4359 -4354 -4350 -4350 -4340 -4333 -4332 -4331 -4330 -4325 -4325 -4321 -4318 -4314 -4312
-4884 -4853 -4845 -4844 -4825 -4822 -4811 -4791 -4779 -4765 -4763 -4758 -4756 -4750 -4745 -4729 -4728 -4724 -4711 -4702 -4698 -4692 -4685 -4680 -4675 -4668 -4664 -4655 -4646 -4639 -4636 -4629 -4625 -4616 -4613 -4613 -4604 -4602 -4598 -4595 -4582 -4578 -4576 -4568 -4559 -4552 -4543 -4541 -4536 -4527 -4522 -4519 -4517 -4512 -4508 -4501 -4497 -4485 -4480 -4475 -4471 -4468 -4463 -4457 -4456 -4452 -4437 -4435 -4431 -4430 -4430 -4418 -4407 -4402 -4397 -4391 -4385 -4378 -4376 -4374 -4370 -4365 -4360 -4357 -4351 -4348 -4347 -4340 -4335 -4332 -4325 -4324 -4324 -4319 -4313 -4311 -4304 -4299 -4297 -4295
-4880 -4847 -4842 -4838 -4820 -4820 -4809 -4785 -4773 -4758 -4752 -4750 -4747 -4747 -4739 -4725 -4723 -4718 -4707 -4701 -4694 -4687 -4680 -4677 -4672 -4665 -4659 -4651 -4641 -4635 -4632 -4626 -4619 -4612 -4610 -4606 -4600 -4596 -4594 -4590 -4578 -4576 -4571 -4564 -4556 -4548 -4539 -4537 -4529 -4524 -4515 -4508 -4507 -4505 -4499 -4493 -4486 -4484 -4477 -4470 -4467 -4461 -4461 -4452 -4445 -4440 -4431 -4425 -4418 -4415 -4411 -4406 -4405 -4399 -4395 -4385 -4380 -4371 -4364 -4363 -4358 -4356 -4351 -4346 -4346 -4345 -4340 -4334 -4332 -4326 -4323 -4317 -4315 -4308 -4308 -4303 -4302 -4295 -4288 -4286
-4873 -4844 -4842 -4835 -4816 -4813 -4802 -4778 -4766 -4753 -4751 -4749 -4740 -4736 -4733 -4718 -4712 -4712 -4700 -4699 -4688 -4685 -4678 -4670 -4669 -4658 -4652 -4648 -4638 -4634 -4631 -4621 -4616 -4609 -4605 -4604 -4596 -4593 -4591 -4583 -4577 -4574 -4564 -4560 -4553 -4547 -4538 -4534 -4529 -4519 -4515 -4508 -4502 -4496 -4494 -4487 -4482 -4479 -4475 -4465 -4460 -4454 -4453 -4450 -4444 -4437 -4431 -4422 -4414 -4407 -4407 -4405 -4401 -4399 -4392 -4378 -4371 -4371 -4362 -4357 -4353 -4351 -4349 -4345 -4342 -4341 -4336 -4331 -4326 -4323 -4320 -4311 -4305 -4304 -4298 -4298 -4295 -4294 -4281 -4277
-4871 -4839 -4833 -4833 -4814 -4811 -4801 -4774 -4761 -4746 -4740 -4734 -4734 -4733 -4730 -4712 -4707 -4705 -4699 -4695 -4688 -4684 -4677 -4665 -4660 -4655 -4652 -4646 -4633 -4626 -4625 -4618 -4612 -4606 -4603 -4602 -4595 -4589 -4582 -4576 -4576 -4568 -4557 -4554 -4553 -4546 -4534 -4527 -4522 -4519 -4515 -4501 -4494 -4490 -4487 -4483 -4479 -4477 -4472 -4458 -4457 -4448 -4442 -4436 -4433 -4432 -4429 -4420 -4407 -4404 -4399 -4394 -4390 -4386 -4383 -4372 -4370 -4370 -4359 -4354 -4351 -4349 -4346 -4339 -4336 -4334 -4333 -4328 -4321 -4319 -4317 -4311 -4302 -4301 -4295 -4291 -4289 -4288 -4281 -4271
-4869 -4839 -4830 -4824 -4810 -4806 -4795 -4771 -4757 -4746 -4740 -4727 -4724 -4724 -4724 -4706 -4701 -4700 -4695 -4694 -4685 -4682 -4671 -4659 -4659 -4653 -4650 -4640 -4626 -4625 -4625 -4617 -4607 -4604 -4596 -4595 -4588 -4584 -4575 -4569 -4566 -4566 -4550 -4544 -4539 -4536 -4534 -4523 -4517 -4516 -4511 -4500 -4488 -4484 -4484 -4481 -4477 -4471 -4471 -4453 -4448 -4444 -4442 -4435 -4432 -4432 -4426 -4419 -4401 -4395 -4391 -4389 -4387 -4380 -4377 -4369 -4365 -4364 -4357 -4347 -4346 -4341 -4339 -4334 -4327 -4320 -4316 -4311 -4305 -4303 -4299 -4298 -4291 -4291 -4284 -4284 -4278 -4275 -4270 -4263
-4863 -4834 -4824 -4819 -4803 -4799 -4795 -4769 -4757 -4739 -4739 -4727 -4722 -4716 -4715 -4700 -4694 -4691 -4691 -4684 -4679 -4673 -4668 -4658 -4652 -4646 -4639 -4638 -4620 -4619 -4614 -4607 -4602 -4597 -4593 -4593 -4587 -4583 -4575 -4567 -4560 -4558 -4543 -4536 -4531 -4526 -4525 -4518 -4510 -4505 -4500 -4494 -4487 -4477 -4473 -4468 -4464 -4457 -4451 -4445 -4445 -4441 -4437 -4434 -4430 -4425 -4421 -4416 -4401 -4392 -4387 -4382 -4377 -4374 -4367 -4364 -4362 -4356 -4349 -4342 -4336 -4336 -4329 -4328 -4325 -4315 -4314 -4305 -4302 -4302 -4298 -4298 -4289 -4282 -4277 -4272 -4271 -4267 -4263 -4257
-4859 -4829 -4824 -4814 -4803 -4799 -4790 -4765 -4752 -4734 -4730 -4725 -4719 -4715 -4709 -4694 -4692 -4691 -4686 -4678 -4674 -4667 -4665 -4656 -4652 -4646 -4632 -4631 -4617 -4615 -4614 -4605 -4595 -4588 -4584 -4578 -4571 -4568 -4567 -4560 -4553 -4547 -4537 -4536 -4529 -4525 -4520 -4516 -4506 -4505 -4497 -4492 -4487 -4471 -4466 -4466 -4461 -4455 -4445 -4445 -4441 -4441 -4432 -4428 -4425 -4424 -4415 -4411 -4400 -4385 -4378 -4374 -4374 -4371 -4367 -4362 -4357 -4352 -4349 -4341 -4334 -4334 -4329 -4323 -4320 -4310 -4307 -4302 -4298 -4294 -4294 -4291 -4283 -4282 -4273 -4266 -4261 -4258 -4253 -4252
-4856 -4827 -4818 -4810 -4798 -4798 -4784 -4763 -4747 -4734 -4724 -4724 -4715 -4711 -4707 -4693 -4685 -4678 -4677 -4671 -4666 -4661 -4661 -4656 -4649 -4643 -4627 -4623 -4615 -4611 -4605 -4600 -4595 -4583 -4578 -4576 -4568 -4568 -4563 -4557 -4551 -4546 -4533 -4533 -4528 -4518 -4515 -4515 -4499 -4497 -4494 -4489 -4484 -4471 -4464 -4464 -4454 -4450 -4443 -4440 -4434 -4430 -4425 -4423 -4416 -4415 -4415 -4407 -4400 -4381 -4374 -4370 -4369 -4363 -4361 -4359 -4357 -4349 -4346 -4336 -4328 -4327 -4324 -4316 -4313 -4303 -4302 -4295 -4294 -4290 -4289 -4283 -4277 -4270 -4268 -4263 -4256 -4255 -4249 -4248
-4855 -4826 -4818 -4806 -4793 -4787 -4779 -4761 -4744 -4728 -4724 -4722 -4710 -4706 -4706 -4693 -4685 -4674 -4673 -4671 -4661 -4655 -4654 -4654 -4648 -4638 -4620 -4619 -4608 -4603 -4597 -4591 -4589 -4580 -4571 -4571 -4563 -4563 -4559 -4554 -4545 -4544 -4530 -4530 -4521 -4513 -4509 -4507 -4496 -4489 -4484 -4481 -4478 -4471 -4458 -4458 -4454 -4445 -4438 -4431 -4425 -4421 -4419 -4413 -4409 -4407 -4400 -4397 -4392 -4380 -4372 -4370 -4364 -4363 -4354 -4351 -4344 -4344 -4341 -4333 -4326 -4326 -4324 -4316 -4307 -4302 -4299 -4290 -4290 -4289 -4289 -4277 -4273 -4264 -4261 -4255 -4248 -4245 -4238 -4231
-4854 -4821 -4811 -4799 -4788 -4785 -4774 -4761 -4739 -4724 -4722 -4722 -4705 -4700 -4693 -4687 -4685 -4674 -4670 -4663 -4658 -4649 -4643 -4640 -4634 -4628 -4617 -4614 -4606 -4597 -4592 -4587 -4585 -4574 -4569 -4568 -4557 -4557 -4555 -4551 -4538 -4531 -4524 -4518 -4512 -4511 -4505 -4499 -4492 -4486 -4484 -4481 -4471 -4471 -4454 -4449 -4445 -4438 -4438 -4428 -4421 -4414 -4413 -4413 -4404 -4404 -4395 -4390 -4390 -4378 -4365 -4361 -4360 -4360 -4352 -4348 -4342 -4335 -4330 -4329 -4319 -4315 -4310 -4305 -4304 -4296 -4289 -4285 -4281 -4280 -4276 -4273 -4266 -4257 -4251 -4248 -4247 -4243 -4238 -4226
-4847 -4821 -4806 -4795 -4785 -4779 -4772 -4755 -4739 -4722 -4717 -4716 -4698 -4698 -4688 -4683 -4683 -4673 -4668 -4661 -4655 -4648 -4642 -4637 -4630 -4622 -4611 -4607 -4601 -4590 -4586 -4581 -4574 -4572 -4568 -4568 -4557 -4550 -4548 -4542 -4533 -4530 -4520 -4515 -4507 -4504 -4498 -4492 -4488 -4483 -4479 -4477 -4464 -4458 -4450 -4444 -4443 -4433 -4431 -4423 -4414 -4414 -4411 -4411 -4402 -4395 -4389 -4383 -4377 -4376 -4358 -4355 -4353 -4349 -4348 -4348 -4338 -4329 -4323 -4320 -4319 -4310 -4307 -4305 -4302 -4295 -4283 -4278 -4278 -4277 -4275 -4266 -4265 -4255 -4245 -4239 -4235 -4233 -4233 -4224
-4843 -4815 -4804 -4794 -4778 -4772 -4769 -4754 -4732 -4715 -4710 -4704 -4694 -4694 -4687 -4679 -4674 -4672 -4662 -4655 -4649 -4647 -4641 -4636 -4626 -4620 -4611 -4603 -4597 -4585 -4578 -4575 -4572 -4566 -4561 -4561 -4551 -4549 -4544 -4541 -4529 -4522 -4514 -4514 -4502 -4499 -4492 -4488 -4488 -4477 -4475 -4473 -4458 -4456 -4449 -4440 -4435 -4432 -4428 -4416 -4409 -4403 -4402 -4395 -4389 -4388 -4385 -4382 -4373 -4366 -4351 -4350 -4345 -4338 -4334 -4332 -4330 -4326 -4322 -4320 -4315 -4309 -4302 -4297 -4297 -4293 -4277 -4276 -4269 -4269 -4268 -4266 -4262 -4253 -4239 -4233 -4226 -4221 -4221 -4218
-4836 -4809 -4797 -4792 -4774 -4767 -4765 -4748 -4726 -4711 -4704 -4704 -4691 -4684 -4682 -4675 -4673 -4665 -4658 -4651 -4644 -4637 -4631 -4630 -4621 -4618 -4611 -4597 -4593 -4585 -4572 -4571 -4567 -4563 -4555 -4548 -4547 -4545 -4538 -4533 -4526 -4517 -4507 -4504 -4498 -4493 -4487 -4486 -4482 -4471 -4468 -4467 -4451 -4445 -4438 -4431 -4428 -4425 -4421 -4409 -4404 -4398 -4396 -4393 -4386 -4383 -4382 -4377 -4366 -4364 -4350 -4346 -4340 -4337 -4327 -4320 -4320 -4317 -4313 -4310 -4308 -4303 -4297 -4290 -4287 -4285 -4271 -4267 -4265 -4259 -4255 -4250 -4248 -4248 -4234 -4229 -4225 -4220 -4220 -4218
-4830 -4809 -4791 -4790 -4772 -4761 -4761 -4746 -4722 -4706 -4701 -4698 -4688 -4680 -4674 -4671 -4667 -4660 -4656 -4648 -4637 -4636 -4629 -4627 -4616 -4616 -4604 -4592 -4588 -4582 -4568 -4568 -4560 -4556 -4555 -4541 -4540 -4540 -4534 -4532 -4524 -4515 -4506 -4500 -4493 -4488 -4482 -4480 -4473 -4471 -4465 -4460 -4448 -4438 -4436 -4428 -4428 -4423 -4419 -4403 -4396 -4391 -4390 -4388 -4379 -4379 -4376 -4372 -4359 -4358 -4345 -4344 -4335 -4330 -4321 -4319 -4317 -4317 -4309 -4307 -4303 -4302 -4290 -4286 -4284 -4281 -4264 -4261 -4255 -4253 -4253 -4244 -4244 -4239 -4230 -4224 -4223 -4215 -4209 -4202
-4827 -4806 -4785 -4782 -4772 -4760 -4755 -4741 -4720 -4702 -4694 -4687 -4685 -4675 -4668 -4664 -4658 -4653 -4648 -4643 -4632 -4626 -4624 -4622 -4612 -4607 -4598 -4588 -4582 -4575 -4564 -4559 -4556 -4550 -4544 -4534 -4528 -4521 -4514 -4512 -4512 -4508 -4506 -4496 -4486 -4479 -4478 -4474 -4473 -4470 -4465 -4456 -4443 -4433 -4433 -4427 -4427 -4417 -4414 -4397 -4396 -4385 -4378 -4373 -4370 -4365 -4362 -4358 -4354 -4353 -4338 -4334 -4331 -4325 -4318 -4316 -4313 -4309 -4309 -4303 -4302 -4296 -4287 -4283 -4279 -4279 -4259 -4258 -4250 -4250 -4245 -4244 -4243 -4233 -4223 -4216 -4213 -4206 -4206 -4199
-4825 -4804 -4782 -4776 -4771 -4760 -4751 -4734 -4717 -4701 -4690 -4682 -4682 -4675 -4665 -4659 -4653 -4652 -4643 -4643 -4625 -4622 -4618 -4616 -4609 -4603 -4594 -4584 -4578 -4571 -4564 -4555 -4549 -4547 -4542 -4528 -4523 -4518 -4509 -4504 -4501 -4499 -4496 -4493 -4483 -4475 -4473 -4471 -4464 -4458 -4455 -4453 -4436 -4432 -4432 -4423 -4419 -4413 -4413 -4391 -4387 -4384 -4378 -4373 -4369 -4361 -4355 -4353 -4353 -4350 -4333 -4328 -4321 -4315 -4308 -4308 -4308 -4303 -4302 -4302 -4302 -4293 -4280 -4273 -4273 -4268 -4256 -4249 -4243 -4240 -4239 -4235 -4230 -4230 -4216 -4210 -4203 -4201 -4199 -4198
-4822 -4797 -4776 -4774 -4767 -4753 -4747 -4727 -4713 -4697 -4687 -4679 -4676 -4672 -4661 -4653 -4647 -4642 -4640 -4635 -4621 -4615 -4612 -4610 -4609 -4601 -4592 -4581 -4572 -4567 -4560 -4548 -4543 -4542 -4540 -4527 -4518 -4517 -4502 -4501 -4498 -4491 -4488 -4481 -4481 -4473 -4467 -4464 -4460 -4457 -4448 -4442 -4431 -4424 -4424 -4421 -4416 -4411 -4404 -4388 -4386 -4378 -4371 -4364 -4364 -4354 -4351 -4349 -4345 -4338 -4332 -4327 -4316 -4311 -4303 -4302 -4299 -4299 -4294 -4289 -4282 -4279 -4276 -4270 -4263 -4263 -4252 -4245 -4242 -4240 -4238 -4232 -4223 -4223 -4209 -4205 -4196 -4194 -4194 -4187
-4817 -4792 -4770 -4768 -4761 -4746 -4742 -4727 -4710 -4694 -4686 -4679 -4672 -4666 -4655 -4651 -4642 -4635 -4631 -4630 -4620 -4608 -4608 -4605 -4598 -4598 -4589 -4580 -4566 -4561 -4555 -4545 -4537 -4530 -4525 -4521 -4513 -4511 -4501 -4500 -4495 -4486 -4479 -4478 -4478 -4466 -4463 -4458 -4453 -4447 -4442 -4440 -4425 -4420 -4417 -4417 -4413 -4407 -4398 -4386 -4381 -4373 -4369 -4357 -4353 -4349 -4349 -4347 -4343 -4338 -4329 -4321 -4314 -4305 -4296 -4290 -4283 -4277 -4274 -4274 -4270 -4264 -4262 -4262 -4259 -4258 -4247 -4244 -4239 -4236 -4233 -4231 -4217 -4212 -4202 -4198 -4195 -4190 -4190 -4181
-4817 -4792 -4770 -4764 -4761 -4742 -4740 -4725 -4706 -4689 -4682 -4677 -4670 -4662 -4650 -4644 -4639 -4635 -4631 -4629 -4619 -4608 -4605 -4598 -4592 -4586 -4585 -4575 -4565 -4560 -4555 -4545 -4531 -4526 -4525 -4515 -4508 -4505 -4498 -4497 -4489 -4482 -4477 -4473 -4466 -4463 -4458 -4458 -4448 -4444 -4437 -4431 -4421 -4420 -4412 -4408 -4403 -4396 -4395 -4386 -4381 -4373 -4363 -4351 -4346 -4345 -4341 -4339 -4334 -4330 -4326 -4321 -4310 -4300 -4291 -4288 -4276 -4269 -4266 -4265 -4265 -4262 -4255 -4252 -4251 -4250 -4247 -4239 -4238 -4236 -4230 -4226 -4217 -4211 -4198 -4191 -4191 -4186 -4181 -4178
-4816 -4790 -4770 -4759 -4753 -4738 -4736 -4725 -4705 -4685 -4675 -4671 -4668 -4661 -4644 -4637 -4637 -4631 -4626 -4619 -4614 -4604 -4597 -4594 -4592 -4582 -4576 -4573 -4565 -4558 -4550 -4543 -4525 -4525 -4521 -4508 -4502 -4501 -4498 -4495 -4489 -4480 -4475 -4467 -4462 -4458 -4458 -4457 -4448 -4439 -4433 -4430 -4418 -4412 -4407 -4407 -4402 -4391 -4390 -4383 -4379 -4369 -4359 -4351 -4344 -4344 -4335 -4329 -4326 -4322 -4317 -4312 -4310 -4293 -4290 -4281 -4270 -4263 -4263 -4256 -4252 -4252 -4245 -4243 -4243 -4236 -4236 -4231 -4229 -4224 -4220 -4220 -4213 -4204 -4195 -4184 -4183 -4177 -4170 -4167
-4814 -4784 -4769 -4758 -4746 -4737 -4729 -4718 -4701 -4682 -4675 -4667 -4667 -4661 -4640 -4635 -4631 -4627 -4624 -4619 -4613 -4603 -4596 -4592 -4586 -4581 -4570 -4565 -4562 -4551 -4543 -4536 -4518 -4514 -4508 -4506 -4502 -4495 -4494 -4488 -4482 -4475 -4474 -4467 -4460 -4452 -4451 -4448 -4443 -4435 -4433 -4424 -4418 -4408 -4404 -4402 -4398 -4390 -4384 -4381 -4373 -4365 -4354 -4347 -4338 -4333 -4328 -4325 -4323 -4315 -4311 -4308 -4301 -4286 -4286 -4276 -4265 -4261 -4255 -4254 -4245 -4242 -4235 -4232 -4231 -4226 -4220 -4217 -4217 -4216 -4210 -4203 -4203 -4202 -4188 -4177 -4177 -4174 -4169 -4164
-4813 -4782 -4765 -4753 -4745 -4732 -4722 -4713 -4695 -4678 -4672 -4664 -4660 -4658 -4634 -4633 -4629 -4620 -4616 -4610 -4606 -4598 -4593 -4592 -4580 -4579 -4564 -4561 -4559 -4551 -4538 -4534 -4514 -4509 -4505 -4503 -4499 -4494 -4490 -4482 -4480 -4471 -4468 -4462 -4456 -4451 -4447 -4446 -4443 -4434 -4432 -4420 -4415 -4407 -4401 -4398 -4397 -4387 -4382 -4378 -4371 -4365 -4354 -4347 -4335 -4330 -4326 -4321 -4319 -4311 -4306 -4299 -4295 -4285 -4281 -4269 -4265 -4259 -4253 -4251 -4238 -4237 -4234 -4227 -4226 -4223 -4220 -4210 -4209 -4202 -4200 -4196 -4192 -4192 -4188 -4176 -4169 -4162 -4155 -4153
-4806 -4775 -4758 -4750 -4740 -4725 -4715 -4706 -4691 -4672 -4669 -4662 -4654 -4652 -4627 -4622 -4619 -4614 -4612 -4606 -4606 -4592 -4589 -4587 -4575 -4574 -4561 -4554 -4553 -4548 -4536 -4529 -4509 -4503 -4497 -4491 -4486 -4484 -4479 -4474 -4467 -4462 -4460 -4459 -4452 -4449 -4446 -4441 -4441 -4431 -4426 -4416 -4415 -4404 -4401 -4397 -4393 -4383 -4376 -4374 -4367 -4363 -4352 -4343 -4335 -4330 -4320 -4316 -4311 -4307 -4303 -4299 -4290 -4284 -4274 -4265 -4263 -4259 -4246 -4240 -4231 -4227 -4226 -4219 -4219 -4219 -4218 -4206 -4202 -4197 -4190 -4189 -4184 -4180 -4176 -4169 -4162 -4159 -4155 -4150
-4803 -4768 -4754 -4748 -4740 -4720 -4712 -4704 -4687 -4669 -4665 -4656 -4654 -4645 -4622 -4615 -4615 -4612 -4612 -4601 -4597 -4592 -4589 -4585 -4572 -4567 -4555 -4548 -4547 -4541 -4535 -4522 -4509 -4503 -4494 -4485 -4484 -4482 -4472 -4471 -4464 -4461 -4459 -4456 -4447 -4447 -4439 -4435 -4433 -4429 -4419 -4412 -4409 -4398 -4395 -4392 -4387 -4380 -4374 -4371 -4364 -4360 -4351 -4341 -4329 -4326 -4313 -4313 -4308 -4303 -4296 -4296 -4283 -4277 -4271 -4260 -4257 -4251 -4239 -4236 -4229 -4226 -4221 -4214 -4211 -4207 -4202 -4202 -4201 -4193 -4185 -4181 -4177 -4177 -4171 -4167 -4157 -4152 -4150 -4149
-4803 -4768 -4748 -4741 -4734 -4718 -4711 -4698 -4680 -4668 -4658 -4651 -4651 -4643 -4622 -4609 -4604 -4604 -4603 -4598 -4590 -4585 -4583 -4583 -4569 -4565 -4548 -4548 -4545 -4538 -4532 -4518 -4504 -4498 -4488 -4480 -4474 -4468 -4464 -4458 -4456 -4453 -4452 -4452 -4440 -4435 -4432 -4428 -4425 -4423 -4412 -4410 -4402 -4398 -4395 -4390 -4386 -4375 -4368 -4365 -4363 -4357 -4345 -4336 -4325 -4325 -4310 -4305 -4299 -4299 -4293 -4293 -4279 -4277 -4265 -4255 -4255 -4248 -4233 -4232 -4224 -4222 -4214 -4211 -4206 -4203 -4199 -4193 -4189 -4187 -4185 -4174 -4174 -4170 -4168 -4164 -4155 -4150 -4148 -4141
-4798 -4761 -4747 -4738 -4732 -4712 -4707 -4698 -4676 -4661 -4657 -4647 -4645 -4638 -4620 -4609 -4600 -4593 -4591 -4586 -4583 -4581 -4576 -4574 -4567 -4563 -4546 -4540 -4535 -4533 -4527 -4517 -4502 -4494 -4486 -4477 -4473 -4466 -4460 -4455 -4453 -4451 -4447 -4447 -4435 -4428 -4422 -4418 -4412 -4412 -4410 -4409 -4401 -4391 -4386 -4385 -4379 -4372 -4368 -4360 -4354 -4350 -4340 -4333 -4324 -4324 -4307 -4305 -4294 -4290 -4283 -4281 -4278 -4270 -4264 -4255 -4252 -4247 -4230 -4225 -4224 -4215 -4210 -4206 -4200 -4199 -4195 -4186 -4180 -4176 -4175 -4173 -4167 -4163 -4161 -4154 -4153 -4150 -4147 -4140
-4794 -4756 -4743 -4738 -4730 -4707 -4707 -4693 -4673 -4659 -4656 -4646 -4643 -4633 -4616 -4606 -4598 -4589 -4589 -4579 -4575 -4568 -4561 -4556 -4552 -4551 -4544 -4537 -4529 -4524 -4519 -4517 -4501 -4493 -4480 -4470 -4469 -4461 -4458 -4449 -4443 -4442 -4437 -4435 -4434 -4423 -4418 -4417 -4412 -4409 -4407 -4406 -4398 -4390 -4381 -4377 -4374 -4371 -4363 -4359 -4352 -4343 -4339 -4327 -4320 -4317 -4305 -4298 -4287 -4286 -4279 -4278 -4274 -4268 -4262 -4254 -4247 -4246 -4228 -4225 -4219 -4212 -4206 -4205 -4193 -4193 -4187 -4184 -4174 -4172 -4166 -4164 -4159 -4158 -4154 -4152 -4145 -4139 -4135 -4132
-4792 -4751 -4743 -4735 -4724 -4707 -4705 -4692 -4668 -4658 -4653 -4642 -4636 -4632 -4615 -4603 -4598 -4585 -4580 -4574 -4568 -4562 -4557 -4549 -4546 -4546 -4537 -4532 -4522 -4521 -4512 -4511 -4498 -4491 -4473 -4467 -4466 -4460 -4456 -4446 -4437 -4436 -4435 -4434 -4427 -4420 -4417 -4411 -4408 -4406 -4406 -4402 -4398 -4386 -4375 -4369 -4365 -4358 -4351 -4349 -4346 -4343 -4336 -4326 -4317 -4310 -4301 -4298 -4283 -4282 -4275 -4269 -4262 -4255 -4250 -4250 -4242 -4237 -4222 -4215 -4208 -4205 -4201 -4196 -4190 -4187 -4182 -4178 -4167 -4162 -4161 -4155 -4155 -4154 -4147 -4140 -4138 -4134 -4133 -4126
-4788 -4751 -4740 -4730 -4721 -4703 -4701 -4692 -4664 -4654 -4646 -4638 -4633 -4628 -4614 -4598 -4598 -4583 -4580 -4568 -4561 -4557 -4551 -4547 -4544 -4542 -4537 -4530 -4515 -4510 -4508 -4501 -4495 -4490 -4467 -4461 -4456 -4451 -4450 -4440 -4436 -4431 -4426 -4425 -4425 -4413 -4409 -4402 -4395 -4390 -4389 -4388 -4386 -4384 -4373 -4364 -4362 -4352 -4347 -4345 -4344 -4340 -4333 -4320 -4313 -4303 -4299 -4291 -4277 -4273 -4269 -4265 -4257 -4249 -4246 -4242 -4236 -4231 -4221 -4213 -4205 -4205 -4194 -4187 -4185 -4181 -4174 -4168 -4167 -4155 -4154 -4153 -4146 -4139 -4139 -4132 -4128 -4121 -4117 -4114
-4787 -4745 -4734 -4730 -4721 -4701 -4694 -4687 -4662 -4649 -4643 -4637 -4626 -4626 -4607 -4596 -4589 -4583 -4580 -4565 -4557 -4551 -4545 -4542 -4539 -4532 -4532 -4523 -4511 -4505 -4501 -4494 -4490 -4483 -4466 -4460 -4453 -4444 -4444 -4438 -4434 -4424 -4417 -4417 -4412 -4407 -4402 -4396 -4395 -4383 -4382 -4381 -4377 -4373 -4369 -4357 -4350 -4347 -4345 -4338 -4338 -4334 -4333 -4314 -4313 -4301 -4295 -4284 -4273 -4269 -4264 -4259 -4254 -4243 -4239 -4239 -4229 -4222 -4220 -4207 -4202 -4201 -4192 -4180 -4179 -4173 -4171 -4165 -4160 -4151 -4149 -4147 -4143 -4138 -4131 -4129 -4123 -4115 -4109 -4107
-4780 -4740 -4728 -4723 -4715 -4698 -4694 -4682 -4655 -4646 -4642 -4632 -4625 -4625 -4602 -4591 -4585 -4577 -4577 -4564 -4553 -4549 -4540 -4540 -4534 -4531 -4528 -4519 -4504 -4498 -4498 -4489 -4489 -4476 -4465 -4454 -4451 -4444 -4443 -4433 -4428 -4420 -4415 -4414 -4410 -4400 -4398 -4390 -4388 -4382 -4382 -4380 -4377 -4368 -4363 -4352 -4349 -4341 -4341 -4335 -4335 -4329 -4326 -4308 -4305 -4299 -4291 -4280 -4268 -4261 -4255 -4248 -4244 -4239 -4234 -4228 -4226 -4219 -4217 -4203 -4198 -4192 -4185 -4174 -4169 -4168 -4163 -4160 -4153 -4150 -4149 -4143 -4143 -4133 -4128 -4125 -4120 -4113 -4107 -4105
-4775 -4738 -4727 -4721 -4713 -4695 -4689 -4676 -4651 -4644 -4639 -4625 -4624 -4619 -4601 -4585 -4581 -4575 -4569 -4557 -4548 -4546 -4539 -4535 -4534 -4531 -4523 -4515 -4504 -4494 -4491 -4485 -4485 -4473 -4461 -4448 -4443 -4441 -4437 -4427 -4425 -4416 -4410 -4409 -4407 -4399 -4395 -4385 -4382 -4381 -4377 -4376 -4369 -4365 -4358 -4352 -4346 -4334 -4330 -4324 -4322 -4321 -4314 -4305 -4305 -4294 -4291 -4275 -4268 -4255 -4254 -4248 -4239 -4235 -4233 -4226 -4221 -4215 -4212 -4197 -4192 -4190 -4180 -4171 -4169 -4164 -4158 -4158 -4150 -4149 -4149 -4139 -4137 -4132 -4121 -4121 -4118 -4106 -4102 -4099
-4772 -4736 -4720 -4719 -4708 -4695 -4682 -4675 -4646 -4637 -4636 -4623 -4616 -4610 -4595 -4579 -4575 -4572 -4565 -4553 -4543 -4541 -4538 -4533 -4531 -4530 -4516 -4511 -4502 -4490 -4484 -4477 -4473 -4472 -4456 -4442 -4436 -4430 -4427 -4422 -4417 -4411 -4410 -4404 -4402 -4399 -4390 -4379 -4376 -4369 -4363 -4357 -4357 -4352 -4350 -4349 -4339 -4327 -4327 -4323 -4321 -4317 -4309 -4305 -4299 -4287 -4286 -4273 -4266 -4254 -4254 -4242 -4234 -4230 -4227 -4222 -4219 -4208 -4203 -4195 -4191 -4183 -4179 -4167 -4165 -4163 -4153 -4146 -4145 -4142 -4135 -4129 -4123 -4122 -4121 -4119 -4118 -4100 -4097 -4090
-4772 -4736 -4719 -4714 -4704 -4693 -4680 -4673 -4644 -4636 -4629 -4618 -4610 -4605 -4592 -4574 -4571 -4566 -4558 -4551 -4539 -4533 -4528 -4525 -4520 -4518 -4512 -4504 -4497 -4485 -4482 -4476 -4472 -4467 -4451 -4442 -4430 -4424 -4422 -4415 -4408 -4403 -4401 -4396 -4393 -4388 -4388 -4376 -4376 -4365 -4363 -4351 -4347 -4347 -4340 -4338 -4336 -4323 -4322 -4319 -4319 -4313 -4306 -4303 -4298 -4282 -4277 -4267 -4261 -4247 -4247 -4242 -4227 -4224 -4218 -4215 -4211 -4207 -4199 -4192 -4186 -4182 -4179 -4162 -4156 -4150 -4147 -4144 -4141 -4136 -4131 -4124 -4122 -4122 -4114 -4114 -4114 -4100 -4097 -4083
-4772 -4731 -4712 -4711 -4699 -4692 -4673 -4672 -4644 -4635 -4622 -4617 -4607 -4599 -4591 -4568 -4562 -4558 -4553 -4544 -4533 -4533 -4522 -4517 -4514 -4514 -4505 -4503 -4494 -4485 -4481 -4469 -4462 -4460 -4444 -4441 -4429 -4418 -4414 -4412 -4405 -4401 -4400 -4390 -4389 -4383 -4382 -4373 -4373 -4362 -4357 -4347 -4345 -4342 -4333 -4329 -4322 -4322 -4320 -4316 -4309 -4308 -4303 -4298 -4293 -4280 -4274 -4267 -4260 -4244 -4237 -4236 -4220 -4217 -4212 -4211 -4210 -4206 -4194 -4187 -4183 -4182 -4173 -4157 -4149 -4148 -4146 -4142 -4134 -4130 -4123 -4123 -4119 -4112 -4106 -4100 -4094 -4093 -4093 -4081
-4769 -4725 -4708 -4703 -4692 -4685 -4666 -4662 -4638 -4628 -4620 -4610 -4601 -4592 -4590 -4565 -4556 -4552 -4545 -4541 -4527 -4524 -4518 -4517 -4511 -4510 -4505 -4502 -4489 -4485 -4476 -4465 -4461 -4453 -4437 -4430 -4424 -4416 -4410 -4406 -4402 -4398 -4394 -4387 -4386 -4383 -4382 -4366 -4364 -4357 -4356 -4346 -4342 -4340 -4333 -4327 -4315 -4309 -4302 -4297 -4293 -4292 -4290 -4288 -4287 -4278 -4268 -4263 -4258 -4244 -4231 -4226 -4215 -4211 -4210 -4207 -4203 -4200 -4194 -4187 -4176 -4171 -4165 -4155 -4142 -4138 -4136 -4130 -4127 -4125 -4120 -4115 -4113 -4107 -4104 -4099 -4092 -4090 -4083 -4079
-4766 -4718 -4708 -4700 -4690 -4678 -4664 -4659 -4638 -4624 -4618 -4604 -4595 -4587 -4585 -4558 -4552 -4548 -4542 -4536 -4520 -4520 -4518 -4517 -4504 -4498 -4497 -4492 -4488 -4483 -4474 -4460 -4454 -4452 -4430 -4427 -4424 -4415 -4410 -4404 -4402 -4393 -4387 -4381 -4379 -4375 -4371 -4365 -4358 -4357 -4354 -4339 -4334 -4332 -4330 -4322 -4310 -4309 -4299 -4291 -4291 -4287 -4282 -4277 -4275 -4268 -4262 -4256 -4253 -4243 -4229 -4225 -4210 -4208 -4201 -4200 -4193 -4193 -4190 -4186 -4171 -4170 -4163 -4151 -4136 -4130 -4130 -4130 -4121 -4115 -4108 -4105 -4102 -4097 -4094 -4091 -4088 -4083 -4083 -4072
-4763 -4713 -4708 -4700 -4690 -4674 -4662 -4656 -4633 -4619 -4616 -4600 -4594 -4584 -4582 -4552 -4550 -4545 -4542 -4533 -4518 -4512 -4506 -4505 -4504 -4491 -4484 -4477 -4476 -4472 -4468 -4453 -4448 -4445 -4428 -4421 -4414 -4413 -4404 -4403 -4395 -4386 -4384 -4375 -4368 -4368 -4365 -4361 -4356 -4355 -4351 -4339 -4332 -4329 -4323 -4320 -4306 -4302 -4298 -4288 -4287 -4280 -4276 -4270 -4268 -4265 -4255 -4248 -4242 -4237 -4227 -4218 -4206 -4204 -4200 -4196 -4190 -4190 -4188 -4185 -4168 -4162 -4155 -4144 -4130 -4129 -4124 -4117 -4111 -4107 -4104 -4104 -4101 -4093 -4088 -4085 -4080 -4075 -4074 -4065
-4760 -4707 -4707 -4698 -4688 -4673 -4659 -4652 -4627 -4613 -4613 -4600 -4587 -4584 -4579 -4551 -4547 -4545 -4542 -4529 -4511 -4510 -4499 -4499 -4495 -4488 -4484 -4471 -4465 -4458 -4452 -4452 -4442 -4435 -4424 -4415 -4409 -4402 -4401 -4398 -4388 -4379 -4373 -4373 -4366 -4362 -4355 -4350 -4344 -4342 -4335 -4335 -4326 -4322 -4321 -4314 -4303 -4295 -4295 -4287 -4287 -4278 -4274 -4263 -4259 -4253 -4253 -4243 -4239 -4234 -4227 -4211 -4201 -4200 -4193 -4191 -4190 -4189 -4187 -4178 -4164 -4156 -4150 -4142 -4128 -4124 -4123 -4115 -4109 -4106 -4104 -4104 -4096 -4087 -4085 -4080 -4077 -4073 -4068 -4060
-4760 -4703 -4703 -4698 -4684 -4667 -4655 -4645 -4622 -4612 -4611 -4593 -4582 -4579 -4572 -4544 -4540 -4537 -4537 -4523 -4511 -4509 -4499 -4492 -4486 -4479 -4479 -4469 -4462 -4457 -4452 -4447 -4436 -4430 -4420 -4411 -4407 -4398 -4392 -4392 -4381 -4372 -4367 -4365 -4363 -4358 -4348 -4342 -4335 -4329 -4326 -4322 -4315 -4308 -4304 -4301 -4295 -4294 -4292 -4286 -4282 -4271 -4264 -4257 -4256 -4250 -4248 -4236 -4230 -4225 -4223 -4204 -4198 -4193 -4189 -4184 -4182 -4182 -4177 -4175 -4162 -4153 -4150 -4138 -4122 -4116 -4112 -4107 -4104 -4100 -4094 -4091 -4090 -4081 -4078 -4071 -4065 -4065 -4065 -4054
-4753 -4700 -4695 -4694 -4681 -4664 -4655 -4638 -4617 -4606 -4605 -4587 -4581 -4575 -4566 -4541 -4533 -4531 -4528 -4523 -4510 -4508 -4497 -4487 -4481 -4477 -4477 -4465 -4461 -4456 -4448 -4445 -4430 -4428 -4417 -4410 -4405 -4392 -4388 -4383 -4381 -4366 -4365 -4364 -4360 -4352 -4344 -4340 -4330 -4328 -4322 -4321 -4309 -4306 -4301 -4296 -4295 -4288 -4284 -4278 -4274 -4267 -4260 -4252 -4252 -4249 -4243 -4236 -4229 -4219 -4216 -4200 -4195 -4186 -4183 -4176 -4172 -4169 -4162 -4155 -4151 -4147 -4142 -4134 -4115 -4115 -4109 -4106 -4099 -4097 -4094 -4087 -4085 -4078 -4073 -4064 -4064 -4058 -4052 -4051
-4752 -4699 -4693 -4688 -4678 -4662 -4654 -4636 -4611 -4602 -4598 -4584 -4576 -4570 -4560 -4536 -4531 -4527 -4524 -4522 -4503 -4503 -4491 -4481 -4474 -4471 -4468 -4463 -4461 -4450 -4446 -4444 -4429 -4426 -4411 -4403 -4402 -4389 -4386 -4377 -4370 -4362 -4355 -4350 -4350 -4346 -4341 -4339 -4328 -4324 -4320 -4320 -4307 -4304 -4301 -4290 -4287 -4281 -4274 -4273 -4270 -4265 -4256 -4250 -4246 -4242 -4238 -4233 -4222 -4219 -4216 -4196 -4195 -4180 -4179 -4176 -4170 -4165 -4156 -4152 -4146 -4141 -4137 -4134 -4108 -4102 -4096 -4091 -4086 -4082 -4077 -4075 -4073 -4070 -4070 -4057 -4052 -4049 -4044 -4041
-4751 -4696 -4691 -4688 -4672 -4659 -4651 -4630 -4604 -4598 -4592 -4579 -4571 -4566 -4555 -4529 -4523 -4523 -4516 -4516 -4498 -4495 -4485 -4478 -4471 -4471 -4461 -4457 -4457 -4445 -4444 -4439 -4422 -4418 -4404 -4397 -4394 -4382 -4381 -4370 -4368 -4355 -4354 -4344 -4340 -4335 -4329 -4324 -4319 -4317 -4311 -4305 -4299 -4297 -4295 -4288 -4283 -4276 -4268 -4265 -4261 -4260 -4255 -4243 -4243 -4241 -4236 -4233 -4222 -4218 -4209 -4194 -4187 -4178 -4177 -4174 -4165 -4165 -4149 -4147 -4143 -4135 -4132 -4127 -4104 -4100 -4092 -4090 -4079 -4073 -4066 -4064 -4061 -4056 -4051 -4044 -4038 -4033 -4027 -4020
-4747 -4695 -4687 -4680 -4669 -4659 -4650 -4624 -4602 -4597 -4587 -4572 -4571 -4561 -4552 -4527 -4522 -4522 -4509 -4508 -4493 -4492 -4480 -4473 -4470 -4464 -4455 -4448 -4447 -4443 -4439 -4437 -4420 -4413 -4397 -4392 -4386 -4380 -4375 -4368 -4367 -4355 -4348 -4337 -4337 -4329 -4324 -4318 -4318 -4316 -4311 -4298 -4291 -4290 -4283 -4277 -4273 -4266 -4259 -4255 -4254 -4254 -4253 -4237 -4232 -4231 -4230 -4225 -4217 -4214 -4205 -4191 -4185 -4177 -4172 -4166 -4158 -4158 -4142 -4140 -4135 -4133 -4131 -4125 -4100 -4094 -4091 -4089 -4072 -4072 -4066 -4061 -4059 -4054 -4044 -4040 -4036 -4028 -4022 -4019
-4744 -4690 -4680 -4678 -4662 -4655 -4648 -4620 -4598 -4593 -4583 -4565 -4560 -4558 -4549 -4527 -4515 -4515 -4503 -4500 -4488 -4488 -4474 -4473 -4467 -4464 -4454 -4447 -4440 -4436 -4429 -4426 -4416 -4407 -4396 -4388 -4384 -4373 -4369 -4364 -4363 -4350 -4348 -4332 -4330 -4325 -4318 -4317 -4314 -4314 -4311 -4292 -4286 -4286 -4283 -4277 -4270 -4265 -4259 -4254 -4249 -4246 -4239 -4234 -4229 -4228 -4223 -4223 -4216 -4208 -4203 -4189 -4184 -4173 -4169 -4166 -4154 -4152 -4138 -4138 -4132 -4132 -4128 -4120 -4095 -4090 -4084 -4081 -4066 -4062 -4056 -4054 -4053 -4049 -4044 -4037 -4033 -4026 -4022 -4012
-4741 -4687 -4676 -4669 -4656 -4654 -4641 -4619 -4596 -4587 -4580 -4561 -4556 -4553 -4544 -4521 -4510 -4506 -4496 -4489 -4487 -4480 -4473 -4466 -4466 -4463 -4450 -4443 -4439 -4433 -4425 -4422 -4411 -4400 -4390 -4384 -4384 -4369 -4365 -4363 -4357 -4344 -4340 -4331 -4329 -4323 -4314 -4309 -4307 -4302 -4302 -4288 -4283 -4279 -4277 -4272 -4270 -4260 -4253 -4251 -4242 -4239 -4234 -4230 -4222 -4221 -4219 -4217 -4213 -4206 -4199 -4183 -4183 -4167 -4167 -4166 -4153 -4148 -4135 -4134 -4126 -4125 -4119 -4114 -4094 -4087 -4078 -4075 -4061 -4058 -4049 -4048 -4046 -4040 -4038 -4031 -4031 -4026 -4015 -4011
-4738 -4682 -4675 -4663 -4656 -4649 -4638 -4613 -4593 -4585 -4580 -4561 -4553 -4548 -4544 -4515 -4504 -4503 -4491 -4488 -4485 -4480 -4467 -4459 -4452 -4448 -4447 -4443 -4435 -4433 -4418 -4415 -4408 -4395 -4385 -4383 -4383 -4367 -4358 -4357 -4357 -4337 -4337 -4327 -4323 -4321 -4310 -4308 -4302 -4296 -4289 -4287 -4278 -4274 -4269 -4264 -4264 -4255 -4251 -4245 -4235 -4232 -4229 -4224 -4219 -4218 -4218 -4212 -4212 -4206 -4194 -4183 -4183 -4165 -4159 -4152 -4146 -4139 -4130 -4127 -4124 -4124 -4112 -4105 -4094 -4082 -4075 -4070 -4061 -4054 -4047 -4040 -4037 -4030 -4029 -4027 -4021 -4020 -4011 -4007
-4732 -4682 -4675 -4663 -4655 -4647 -4636 -4610 -4592 -4583 -4578 -4561 -4552 -4543 -4541 -4513 -4503 -4496 -4484 -4482 -4476 -4472 -4464 -4453 -4452 -4444 -4441 -4439 -4430 -4430 -4413 -4410 -4407 -4391 -4383 -4380 -4376 -4363 -4352 -4350 -4344 -4330 -4323 -4322 -4315 -4309 -4307 -4303 -4295 -4293 -4282 -4282 -4272 -4272 -4267 -4263 -4259 -4255 -4249 -4242 -4232 -4227 -4225 -4217 -4210 -4205 -4202 -4200 -4195 -4190 -4185 -4181 -4176 -4160 -4152 -4150 -4139 -4135 -4127 -4120 -4116 -4112 -4109 -4104 -4091 -4080 -4074 -4069 -4057 -4048 -4047 -4033 -4029 -4024 -4018 -4012 -4012 -4010 -4005 -4004
-4727 -4680 -4671 -4658 -4652 -4645 -4636 -4610 -4588 -4582 -4575 -4556 -4548 -4540 -4539 -4508 -4500 -4491 -4478 -4477 -4471 -4465 -4462 -4447 -4447 -4443 -4440 -4432 -4424 -4419 -4409 -4407 -4404 -4387 -4378 -4378 -4374 -4358 -4349 -4344 -4342 -4327 -4316 -4314 -4307 -4306 -4300 -4297 -4288 -4284 -4282 -4282 -4266 -4264 -4257 -4252 -4249 -4242 -4239 -4239 -4232 -4222 -4217 -4210 -4206 -4200 -4200 -4198 -4193 -4189 -4183 -4181 -4176 -4154 -4145 -4140 -4133 -4126 -4124 -4116 -4116 -4108 -4105 -4100 -4090 -4078 -4067 -4064 -4056 -4042 -4038 -4032 -4029 -4020 -4012 -4011 -4011 -4004 -3999 -3992
-4727 -4679 -4666 -4652 -4651 -4640 -4636 -4603 -4585 -4580 -4574 -4554 -4548 -4537 -4532 -4505 -4499 -4484 -4477 -4471 -4469 -4464 -4460 -4441 -4435 -4432 -4432 -4429 -4417 -4416 -4404 -4402 -4402 -4382 -4378 -4377 -4369 -4357 -4349 -4344 -4338 -4323 -4310 -4305 -4298 -4298 -4295 -4293 -4281 -4279 -4276 -4273 -4264 -4260 -4250 -4245 -4240 -4236 -4230 -4227 -4226 -4215 -4210 -4206 -4202 -4198 -4198 -4192 -4188 -4184 -4178 -4177 -4174 -4147 -4144 -4137 -4126 -4121 -4117 -4112 -4110 -4101 -4101 -4097 -4084 -4074 -4067 -4057 -4055 -4036 -4030 -4029 -4028 -4017 -4005 -4005 -4001 -3997 -3991 -3985
-4727 -4672 -4664 -4648 -4644 -4637 -4633 -4602 -4582 -4575 -4568 -4551 -4543 -4532 -4529 -4501 -4499 -4477 -4473 -4464 -4461 -4460 -4456 -4441 -4433 -4430 -4425 -4421 -4416 -4410 -4398 -4395 -4395 -4377 -4370 -4364 -4357 -4351 -4342 -4336 -4336 -4320 -4308 -4304 -4296 -4290 -4290 -4283 -4276 -4271 -4268 -4263 -4263 -4259 -4247 -4238 -4237 -4235 -4225 -4222 -4220 -4211 -4205 -4202 -4197 -4195 -4193 -4189 -4182 -4180 -4172 -4170 -4169 -4142 -4139 -4131 -4125 -4118 -4117 -4110 -4109 -4095 -4093 -4087 -4081 -4072 -4061 -4050 -4047 -4036 -4025 -4019 -4013 -4011 -4000 -3995 -3995 -3991 -3987 -3981
-4727 -4671 -4663 -4648 -4642 -4637 -4630 -4597 -4575 -4575 -4565 -4550 -4540 -4531 -4526 -4495 -4495 -4472 -4469 -4460 -4456 -4456 -4454 -4436 -4429 -4427 -4421 -4415 -4409 -4406 -4395 -4389 -4388 -4373 -4367 -4359 -4353 -4344 -4341 -4331 -4326 -4317 -4306 -4297 -4293 -4289 -4282 -4279 -4275 -4270 -4263 -4256 -4255 -4251 -4247 -4233 -4233 -4226 -4218 -4212 -4206 -4206 -4198 -4197 -4190 -4186 -4179 -4179 -4176 -4169 -4167 -4165 -4163 -4138 -4133 -4125 -4124 -4116 -4114 -4106 -4104 -4089 -4084 -4080 -4080 -4071 -4061 -4050 -4046 -4035 -4025 -4018 -4013 -4008 -3998 -3993 -3986 -3985 -3983 -3977
-4723 -4666 -4660 -4648 -4638 -4636 -4625 -4595 -4571 -4568 -4561 -4545 -4537 -4527 -4519 -4490 -4483 -4465 -4465 -4458 -4454 -4454 -4454 -4432 -4428 -4424 -4419 -4409 -4405 -4405 -4394 -4383 -4383 -4372 -4360 -4356 -4346 -4337 -4331 -4326 -4319 -4316 -4305 -4291 -4286 -4279 -4272 -4272 -4267 -4263 -4260 -4250 -4244 -4242 -4237 -4231 -4228 -4225 -4216 -4206 -4200 -4193 -4190 -4189 -4182 -4181 -4175 -4171 -4164 -4163 -4160 -4160 -4159 -4137 -4128 -4120 -4118 -4113 -4108 -4101 -4100 -4085 -4082 -4074 -4069 -4063 -4057 -4045 -4041 -4029 -4024 -4011 -4011 -4005 -3992 -3985 -3984 -3984 -3976 -3972
-4717 -4661 -4654 -4648 -4632 -4629 -4622 -4588 -4566 -4560 -4556 -4538 -4532 -4522 -4515 -4483 -4476 -4463 -4460 -4454 -4451 -4451 -4446 -4427 -4422 -4419 -4412 -4406 -4401 -4397 -4393 -4383 -4381 -4367 -4359 -4353 -4339 -4331 -4324 -4320 -4314 -4313 -4299 -4287 -4279 -4272 -4267 -4266 -4264 -4260 -4257 -4247 -4243 -4242 -4233 -4224 -4223 -4217 -4214 -4204 -4197 -4190 -4190 -4187 -4180 -4178 -4174 -4168 -4161 -4157 -4151 -4145 -4139 -4136 -4123 -4116 -4114 -4110 -4107 -4099 -4094 -4085 -4076 -4068 -4065 -4061 -4056 -4038 -4034 -4023 -4023 -4009 -4006 -4000 -3985 -3980 -3974 -3968 -3962 -3959
-4714 -4661 -4649 -4642 -4626 -4626 -4619 -4584 -4559 -4553 -4547 -4531 -4526 -4515 -4510 -4476 -4471 -4458 -4453 -4450 -4446 -4441 -4437 -4427 -4418 -4414 -4405 -4405 -4396 -4392 -4387 -4378 -4374 -4362 -4359 -4353 -4339 -4327 -4324 -4317 -4309 -4306 -4294 -4285 -4277 -4265 -4260 -4260 -4258 -4252 -4245 -4240 -4233 -4230 -4227 -4224 -4219 -4215 -4207 -4202 -4192 -4189 -4186 -4186 -4174 -4169 -4166 -4163 -4156 -4152 -4150 -4141 -4139 -4135 -4116 -4111 -4107 -4101 -4094 -4093 -4092 -4078 -4075 -4067 -4065 -4055 -4050 -4033 -4030 -4023 -4016 -4003 -3997 -3994 -3978 -3971 -3969 -3964 -3958 -3952
-4712 -4661 -4645 -4641 -4622 -4616 -4612 -4581 -4553 -4547 -4541 -4527 -4519 -4514 -4509 -4473 -4471 -4455 -4448 -4448 -4446 -4440 -4435 -4422 -4414 -4410 -4400 -4393 -4392 -4386 -4384 -4375 -4367 -4360 -4354 -4351 -4338 -4325 -4322 -4312 -4304 -4298 -4289 -4281 -4273 -4263 -4253 -4251 -4248 -4241 -4238 -4233 -4232 -4229 -4220 -4213 -4212 -4211 -4206 -4195 -4186 -4181 -4174 -4169 -4163 -4156 -4151 -4146 -4141 -4139 -4134 -4127 -4121 -4120 -4110 -4108 -4104 -4094 -4091 -4088 -4084 -4073 -4068 -4061 -4056 -4055 -4049 -4027 -4027 -4017 -4012 -4000 -3990 -3990 -3974 -3970 -3969 -3957 -3956 -3947
-4707 -4660 -4639 -4634 -4621 -4614 -4607 -4574 -4546 -4545 -4536 -4525 -4514 -4509 -4503 -4467 -4465 -4452 -4442 -4436 -4434 -4433 -4426 -4415 -4411 -4407 -4396 -4388 -4387 -4380 -4374 -4371 -4362 -4354 -4354 -4346 -4338 -4325 -4319 -4311 -4300 -4296 -4287 -4277 -4268 -4257 -4253 -4251 -4247 -4236 -4234 -4227 -4221 -4220 -4218 -4210 -4203 -4196 -4190 -4183 -4179 -4172 -4172 -4168 -4158 -4149 -4143 -4142 -4140 -4134 -4130 -4121 -4114 -4107 -4106 -4102 -4101 -4090 -4088 -4086 -4077 -4073 -4068 -4058 -4052 -4046 -4043 -4025 -4020 -4014 -4010 -3997 -3983 -3979 -3971 -3967 -3964 -3951 -3948 -3946
-4707 -4656 -4637 -4629 -4621 -4612 -4601 -4569 -4546 -4541 -4536 -4518 -4508 -4504 -4501 -4462 -4459 -4447 -4442 -4435 -4432 -4429 -4424 -4408 -4401 -4398 -4392 -4385 -4378 -4371 -4368 -4366 -4357 -4354 -4348 -4340 -4338 -4323 -4318 -4307 -4300 -4293 -4286 -4271 -4262 -4252 -4250 -4243 -4242 -4230 -4224 -4224 -4215 -4213 -4213 -4205 -4202 -4191 -4187 -4176 -4173 -4170 -4168 -4167 -4155 -4143 -4140 -4137 -4133 -4127 -4126 -4121 -4110 -4104 -4100 -4095 -4088 -4083 -4077 -4072 -4067 -4061 -4061 -4055 -4048 -4042 -4042 -4020 -4014 -4009 -4005 -3997 -3978 -3974 -3970 -3967 -3958 -3949 -3941 -3936
-4706 -4655 -4635 -4629 -4620 -4607 -4600 -4566 -4543 -4534 -4528 -4514 -4504 -4504 -4496 -4456 -4453 -4446 -4439 -4430 -4427 -4423 -4418 -4408 -4396 -4396 -4392 -4382 -4371 -4371 -4362 -4356 -4353 -4346 -4346 -4333 -4329 -4323 -4313 -4307 -4293 -4293 -4283 -4265 -4260 -4250 -4250 -4239 -4234 -4229 -4218 -4213 -4209 -4208 -4206 -4201 -4201 -4188 -4180 -4169 -4162 -4160 -4160 -4153 -4151 -4137 -4134 -4127 -4123 -4122 -4116 -4115 -4104 -4100 -4096 -4095 -4083 -4080 -4070 -4064 -4058 -4054 -4048 -4048 -4043 -4038 -4037 -4020 -4007 -4007 -4005 -3990 -3978 -3974 -3964 -3959 -3954 -3949 -3938 -3933
-4706 -4653 -4629 -4624 -4619 -4603 -4596 -4566 -4543 -4529 -4521 -4514 -4497 -4493 -4487 -4451 -4447 -4442 -4434 -4424 -4424 -4423 -4418 -4401 -4392 -4388 -4381 -4374 -4369 -4362 -4357 -4354 -4346 -4346 -4342 -4330 -4326 -4320 -4310 -4303 -4290 -4286 -4279 -4264 -4260 -4243 -4237 -4232 -4226 -4225 -4215 -4213 -4208 -4206 -4201 -4195 -4192 -4185 -4175 -4169 -4159 -4154 -4147 -4140 -4138 -4133 -4126 -4122 -4118 -4114 -4111 -4108 -4097 -4091 -4084 -4078 -4071 -4071 -4067 -4061 -4057 -4051 -4044 -4039 -4039 -4034 -4030 -4016 -4002 -4002 -4000 -3983 -3971 -3969 -3961 -3952 -3948 -3942 -3937 -3933
-4705 -4649 -4627 -4618 -4613 -4597 -4592 -4565 -4539 -4526 -4518 -4513 -4493 -4489 -4483 -4450 -4447 -4438 -4432 -4423 -4418 -4411 -4411 -4399 -4386 -4379 -4377 -4368 -4361 -4356 -4355 -4353 -4340 -4334 -4331 -4329 -4322 -4316 -4303 -4298 -4289 -4282 -4273 -4257 -4252 -4243 -4232 -4228 -4219 -4217 -4213 -4209 -4203 -4200 -4194 -4190 -4185 -4179 -4170 -4165 -4156 -4154 -4140 -4135 -4128 -4121 -4115 -4108 -4102 -4099 -4093 -4091 -4085 -4079 -4078 -4071 -4068 -4065 -4063 -4060 -4050 -4047 -4042 -4036 -4030 -4023 -4016 -4014 -4001 -3998 -3991 -3981 -3968 -3965 -3956 -3948 -3945 -3935 -3933 -3932
-4698 -4643 -4623 -4617 -4608 -4591 -4584 -4562 -4539 -4524 -4517 -4506 -4493 -4486 -4479 -4444 -4439 -4432 -4432 -4421 -4415 -4405 -4400 -4397 -4381 -4376 -4370 -4363 -4356 -4356 -4353 -4346 -4336 -4331 -4329 -4328 -4319 -4310 -4301 -4296 -4288 -4275 -4273 -4255 -4245 -4241 -4226 -4219 -4215 -4209 -4208 -4206 -4202 -4195 -4189 -4187 -4180 -4177 -4166 -4161 -4156 -4147 -4136 -4133 -4122 -4117 -4114 -4108 -4098 -4096 -4089 -4086 -4080 -4072 -4070 -4064 -4059 -4056 -4054 -4048 -4045 -4045 -4038 -4030 -4028 -4018 -4012 -4010 -3994 -3992 -3987 -3979 -3964 -3959 -3953 -3946 -3944 -3932 -3925 -3919
-4695 -4642 -4620 -4617 -4601 -4587 -4584 -4560 -4537 -4524 -4511 -4503 -4491 -4481 -4477 -4440 -4432 -4430 -4427 -4416 -4413 -4403 -4399 -4392 -4381 -4372 -4369 -4359 -4356 -4349 -4349 -4340 -4331 -4329 -4327 -4321 -4313 -4308 -4295 -4289 -4283 -4269 -4266 -4251 -4239 -4235 -4226 -4217 -4210 -4204 -4200 -4196 -4193 -4190 -4188 -4187 -4174 -4167 -4160 -4153 -4151 -4144 -4131 -4127 -4115 -4108 -4104 -4100 -4093 -4093 -4087 -4081 -4076 -4067 -4063 -4056 -4055 -4053 -4052 -4041 -4041 -4039 -4031 -4029 -4027 -4017 -4012 -4010 -3988 -3987 -3982 -3978 -3957 -3956 -3947 -3939 -3933 -3932 -3918 -3913
-4692 -4641 -4618 -4611 -4596 -4587 -4581 -4557 -4533 -4518 -4511 -4497 -4491 -4478 -4477 -4439 -4426 -4419 -4412 -4407 -4402 -4401 -4395 -4386 -4375 -4365 -4358 -4354 -4350 -4348 -4345 -4335 -4327 -4323 -4317 -4317 -4313 -4302 -4291 -4283 -4283 -4265 -4263 -4250 -4239 -4231 -4221 -4210 -4209 -4204 -4195 -4188 -4186 -4182 -4177 -4170 -4168 -4163 -4155 -4151 -4146 -4143 -4124 -4124 -4113 -4106 -4101 -4096 -4091 -4088 -4087 -4078 -4073 -4065 -4061 -4053 -4052 -4049 -4049 -4038 -4031 -4028 -4024 -4022 -4017 -4014 -4006 -4002 -3986 -3986 -3982 -3977 -3950 -3948 -3945 -3933 -3929 -3927 -3913 -3907
-4691 -4638 -4613 -4609 -4592 -4583 -4577 -4552 -4528 -4511 -4509 -4491 -4491 -4476 -4474 -4436 -4423 -4412 -4411 -4402 -4402 -4400 -4395 -4386 -4373 -4365 -4353 -4346 -4345 -4341 -4334 -4334 -4326 -4321 -4314 -4311 -4311 -4299 -4290 -4279 -4278 -4263 -4257 -4244 -4237 -4229 -4220 -4209 -4205 -4198 -4190 -4188 -4186 -4182 -4177 -4168 -4165 -4158 -4152 -4146 -4142 -4137 -4118 -4111 -4104 -4101 -4099 -4089 -4084 -4080 -4080 -4071 -4069 -4065 -4057 -4051 -4051 -4045 -4044 -4037 -4028 -4025 -4020 -4020 -4012 -4006 -4000 -3993 -3982 -3976 -3972 -3967 -3946 -3943 -3941 -3928 -3923 -3920 -3911 -3902
-4688 -4636 -4606 -4600 -4592 -4579 -4570 -4552 -4527 -4507 -4505 -4485 -4485 -4476 -4474 -4429 -4419 -4405 -4398 -4396 -4391 -4390 -4384 -4383 -4371 -4361 -4346 -4344 -4338 -4334 -4332 -4325 -4320 -4319 -4307 -4304 -4299 -4292 -4287 -4273 -4269 -4257 -4250 -4240 -4234 -4223 -4220 -4206 -4198 -4193 -4183 -4180 -4178 -4174 -4169 -4164 -4160 -4153 -4149 -4144 -4137 -4135 -4118 -4106 -4099 -4098 -4093 -4089 -4078 -4078 -4071 -4068 -4065 -4062 -4050 -4045 -4043 -4041 -4039 -4035 -4028 -4021 -4017 -4016 -4005 -4005 -4000 -3988 -3975 -3973 -3967 -3965 -3940 -3934 -3927 -3921 -3919 -3914 -3904 -3902
-4686 -4634 -4599 -4592 -4585 -4576 -4567 -4545 -4523 -4507 -4499 -4485 -4479 -4472 -4467 -4428 -4412 -4399 -4395 -4388 -4387 -4382 -4375 -4374 -4364 -4359 -4340 -4335 -4335 -4327 -4327 -4324 -4314 -4311 -4304 -4303 -4295 -4290 -4281 -4270 -4264 -4257 -4243 -4238 -4234 -4216 -4209 -4200 -4194 -4192 -4180 -4179 -4176 -4171 -4166 -4162 -4156 -4153 -4145 -4142 -4131 -4130 -4117 -4099 -4095 -4095 -4093 -4086 -4076 -4069 -4063 -4058 -4053 -4049 -4049 -4044 -4038 -4032 -4030 -4030 -4021 -4019 -4016 -4012 -4005 -4000 -3994 -3981 -3975 -3969 -3961 -3957 -3938 -3932 -3925 -3917 -3917 -3907 -3899 -3892
-4680 -4628 -4596 -4585 -4584 -4572 -4567 -4542 -4521 -4503 -4496 -4484 -4477 -4472 -4465 -4423 -4405 -4398 -4392 -4384 -4379 -4377 -4371 -4364 -4358 -4355 -4339 -4330 -4323 -4320 -4314 -4309 -4304 -4303 -4302 -4297 -4288 -4284 -4274 -4270 -4259 -4253 -4238 -4236 -4228 -4212 -4205 -4194 -4191 -4184 -4177 -4172 -4166 -4166 -4163 -4159 -4156 -4152 -4140 -4135 -4127 -4124 -4117 -4094 -4094 -4090 -4088 -4085 -4076 -4063 -4061 -4058 -4050 -4043 -4041 -4035 -4029 -4028 -4023 -4020 -4020 -4016 -4011 -4004 -4001 -3998 -3992 -3978 -3975 -3965 -3959 -3951 -3936 -3931 -3925 -3911 -3911 -3902 -3895 -3888
-4674 -4625 -4592 -4579 -4579 -4566 -4560 -4536 -4514 -4503 -4496 -4481 -4473 -4465 -4462 -4419 -4399 -4394 -4392 -4377 -4370 -4366 -4366 -4359 -4355 -4353 -4337 -4328 -4320 -4318 -4313 -4305 -4303 -4301 -4301 -4293 -4283 -4277 -4268 -4261 -4257 -4250 -4238 -4232 -4228 -4205 -4203 -4192 -4187 -4180 -4170 -4164 -4161 -4156 -4149 -4147 -4143 -4142 -4140 -4133 -4127 -4123 -4113 -4093 -4089 -4088 -4081 -4081 -4069 -4063 -4056 -4051 -4048 -4043 -4034 -4034 -4028 -4024 -4017 -4015 -4014 -4009 -4005 -3998 -3995 -3988 -3987 -3975 -3969 -3961 -3953 -3950 -3935 -3927 -3919 -3904 -3899 -3896 -3891 -3885
-4667 -4624 -4592 -4578 -4575 -4559 -4559 -4535 -4514 -4496 -4491 -4474 -4473 -4459 -4452 -4415 -4396 -4391 -4385 -4377 -4366 -4366 -4366 -4355 -4350 -4345 -4330 -4326 -4317 -4317 -4308 -4302 -4301 -4300 -4295 -4290 -4279 -4271 -4263 -4254 -4247 -4245 -4232 -4232 -4224 -4201 -4194 -4185 -4179 -4174 -4167 -4162 -4157 -4153 -4144 -4141 -4141 -4138 -4136 -4130 -4122 -4117 -4106 -4089 -4088 -4082 -4081 -4079 -4068 -4057 -4055 -4045 -4042 -4041 -4027 -4025 -4024 -4023 -4014 -4008 -4002 -4001 -3997 -3990 -3983 -3980 -3974 -3973 -3962 -3959 -3947 -3941 -3928 -3921 -3916 -3903 -3894 -3894 -3885 -3881
-4660 -4624 -4587 -4577 -4574 -4558 -4553 -4532 -4509 -4496 -4484 -4467 -4465 -4459 -4446 -4414 -4389 -4386 -4385 -4370 -4360 -4357 -4351 -4348 -4341 -4335 -4323 -4322 -4313 -4306 -4302 -4300 -4299 -4295 -4295 -4285 -4276 -4264 -4256 -4247 -4244 -4242 -4232 -4225 -4223 -4197 -4193 -4180 -4173 -4168 -4167 -4158 -4155 -4153 -4138 -4131 -4131 -4128 -4128 -4126 -4121 -4111 -4103 -4082 -4075 -4068 -4065 -4062 -4060 -4057 -4048 -4039 -4032 -4026 -4021 -4021 -4017 -4011 -4007 -4000 -3994 -3994 -3992 -3983 -3976 -3971 -3970 -3970 -3960 -3955 -3941 -3939 -3924 -3919 -3914 -3903 -3891 -3890 -3883 -3877
-4654 -4617 -4587 -4575 -4574 -4558 -4549 -4531 -4503 -4492 -4480 -4467 -4462 -4453 -4439 -4409 -4382 -4379 -4379 -4367 -4360 -4351 -4348 -4342 -4335 -4330 -4319 -4318 -4311 -4301 -4298 -4292 -4287 -4283 -4278 -4273 -4272 -4264 -4255 -4245 -4241 -4239 -4229 -4218 -4215 -4190 -4184 -4174 -4166 -4166 -4161 -4151 -4149 -4145 -4133 -4125 -4123 -4116 -4114 -4110 -4109 -4102 -4101 -4078 -4071 -4061 -4058 -4051 -4047 -4042 -4039 -4039 -4026 -4022 -4015 -4011 -4006 -4001 -4000 -3996 -3990 -3983 -3979 -3978 -3974 -3965 -3963 -3963 -3954 -3947 -3937 -3936 -3918 -3917 -3914 -3898 -3886 -3880 -3879 -3875
-4652 -4610 -4583 -4569 -4563 -4557 -4542 -4528 -4497 -4492 -4479 -4466 -4462 -4448 -4432 -4403 -4379 -4377 -4371 -4364 -4356 -4347 -4344 -4340 -4332 -4326 -4318 -4312 -4306 -4294 -4294 -4290 -4287 -4276 -4276 -4268 -4264 -4261 -4253 -4238 -4236 -4235 -4226 -4216 -4209 -4183 -4183 -4173 -4162 -4158 -4158 -4148 -4143 -4143 -4129 -4120 -4113 -4113 -4107 -4100 -4095 -4091 -4085 -4073 -4064 -4054 -4050 -4049 -4042 -4037 -4030 -4030 -4019 -4016 -4008 -4007 -4006 -3999 -3995 -3991 -3990 -3980 -3975 -3970 -3963 -3962 -3955 -3953 -3950 -3940 -3930 -3927 -3917 -3916 -3913 -3896 -3885 -3880 -3874 -3867
-4646 -4603 -4580 -4567 -4560 -4555 -4541 -4528 -4495 -4489 -4473 -4461 -4457 -4444 -4428 -4397 -4372 -4372 -4367 -4359 -4356 -4347 -4341 -4335 -4328 -4326 -4318 -4312 -4300 -4292 -4286 -4279 -4277 -4273 -4268 -4266 -4259 -4258 -4246 -4238 -4232 -4230 -4224 -4210 -4207 -4181 -4175 -4172 -4160 -4155 -4151 -4144 -4143 -4143 -4127 -4118 -4109 -4109 -4106 -4098 -4095 -4085 -4083 -4071 -4060 -4053 -4044 -4040 -4033 -4026 -4021 -4020 -4019 -4012 -4007 -4007 -4000 -3997 -3988 -3983 -3982 -3980 -3973 -3969 -3960 -3957 -3951 -3944 -3937 -3932 -3925 -3922 -3913 -3908 -3908 -3894 -3885 -3876 -3872 -3861
-4644 -4600 -4573 -4567 -4557 -4553 -4539 -4521 -4494 -4485 -4470 -4459 -4452 -4444 -4426 -4396 -4371 -4366 -4359 -4359 -4350 -4341 -4341 -4331 -4325 -4324 -4317 -4307 -4296 -4292 -4283 -4272 -4272 -4271 -4268 -4266 -4257 -4252 -4239 -4233 -4228 -4227 -4223 -4209 -4204 -4179 -4168 -4164 -4157 -4155 -4145 -4142 -4142 -4138 -4127 -4113 -4106 -4100 -4098 -4097 -4092 -4081 -4076 -4069 -4059 -4053 -4037 -4030 -4028 -4022 -4018 -4013 -4011 -4004 -4000 -3994 -3990 -3990 -3985 -3979 -3974 -3974 -3966 -3966 -3958 -3957 -3946 -3939 -3937 -3925 -3920 -3918 -3910 -3907 -3907 -3891 -3880 -3869 -3864 -3855
-4639 -4599 -4567 -4567 -4552 -4549 -4536 -4516 -4494 -4478 -4469 -4454 -4445 -4439 -4425 -4390 -4364 -4358 -4352 -4347 -4341 -4339 -4336 -4324 -4324 -4320 -4317 -4305 -4292 -4289 -4277 -4266 -4261 -4260 -4253 -4246 -4242 -4238 -4233 -4229 -4224 -4220 -4215 -4206 -4204 -4177 -4161 -4158 -4154 -4148 -4141 -4136 -4133 -4130 -4123 -4107 -4102 -4099 -4097 -4090 -4083 -4074 -4069 -4067 -4056 -4046 -4030 -4029 -4028 -4019 -4012 -4005 -3998 -3995 -3994 -3990 -3987 -3986 -3984 -3979 -3974 -3973 -3960 -3954 -3954 -3954 -3945 -3933 -3930 -3918 -3918 -3911 -3904 -3904 -3899 -3891 -3876 -3868 -3859 -3849
-4634 -4599 -4561 -4558 -4552 -4544 -4533 -4515 -4492 -4475 -4467 -4448 -4444 -4438 -4422 -4389 -4357 -4356 -4350 -4342 -4336 -4334 -4333 -4321 -4319 -4315 -4308 -4300 -4287 -4284 -4272 -4261 -4256 -4252 -4247 -4240 -4239 -4238 -4226 -4223 -4222 -4215 -4208 -4204 -4204 -4170 -4157 -4152 -4151 -4144 -4135 -4133 -4133 -4130 -4122 -4104 -4096 -4096 -4090 -4086 -4082 -4068 -4065 -4063 -4053 -4043 -4027 -4025 -4025 -4018 -4005 -4002 -3993 -3987 -3980 -3979 -3979 -3977 -3972 -3971 -3968 -3965 -3957 -3948 -3941 -3938 -3934 -3926 -3919 -3917 -3915 -3907 -3898 -3893 -3888 -3887 -3870 -3864 -3852 -3844
-4634 -4594 -4555 -4555 -4545 -4539 -4528 -4513 -4485 -4471 -4466 -4442 -4435 -4430 -4417 -4385 -4351 -4348 -4347 -4342 -4331 -4326 -4326 -4318 -4318 -4310 -4305 -4300 -4283 -4277 -4268 -4260 -4252 -4252 -4244 -4238 -4238 -4232 -4220 -4215 -4213 -4213 -4203 -4199 -4195 -4164 -4157 -4149 -4145 -4143 -4131 -4124 -4124 -4123 -4116 -4101 -4094 -4093 -4085 -4081 -4077 -4066 -4060 -4059 -4048 -4042 -4023 -4018 -4013 -4009 -4001 -3994 -3989 -3982 -3979 -3979 -3972 -3969 -3964 -3963 -3958 -3956 -3954 -3944 -3935 -3935 -3928 -3926 -3915 -3910 -3908 -3905 -3898 -3891 -3882 -3880 -3865 -3859 -3849 -3843
-4633 -4593 -4554 -4549 -4538 -4535 -4526 -4510 -4479 -4471 -4459 -4441 -4434 -4429 -4413 -4384 -4344 -4342 -4342 -4337 -4329 -4323 -4318 -4313 -4309 -4305 -4301 -4300 -4282 -4273 -4262 -4260 -4252 -4252 -4244 -4234 -4231 -4226 -4220 -4213 -4211 -4209 -4197 -4191 -4184 -4161 -4157 -4145 -4143 -4142 -4130 -4119 -4118 -4111 -4110 -4099 -4094 -4089 -4080 -4080 -4074 -4066 -4057 -4057 -4042 -4035 -4016 -4015 -4012 -4006 -3996 -3994 -3989 -3977 -3973 -3969 -3967 -3963 -3961 -3956 -3949 -3947 -3945 -3941 -3929 -3928 -3925 -3918 -3911 -3908 -3908 -3900 -3892 -3888 -3881 -3878 -3864 -3856 -3847 -3842
-4629 -4587 -4547 -4543 -4534 -4531 -4520 -4510 -4474 -4465 -4454 -4437 -4432 -4422 -4413 -4379 -4342 -4338 -4334 -4330 -4324 -4320 -4316 -4307 -4306 -4302 -4296 -4296 -4280 -4273 -4259 -4256 -4245 -4240 -4234 -4234 -4227 -4221 -4214 -4208 -4208 -4201 -4197 -4187 -4181 -4160 -4153 -4139 -4133 -4130 -4127 -4112 -4105 -4098 -4097 -4096 -4092 -4088 -4080 -4075 -4071 -4063 -4057 -4052 -4037 -4028 -4016 -4014 -4007 -4004 -3993 -3988 -3987 -3976 -3973 -3964 -3964 -3961 -3961 -3950 -3947 -3944 -3938 -3937 -3927 -3925 -3920 -3913 -3904 -3904 -3904 -3899 -3888 -3884 -3874 -3873 -3859 -3855 -3845 -3838
-4622 -4586 -4546 -4543 -4528 -4525 -4520 -4504 -4469 -4459 -4449 -4435 -4426 -4420 -4411 -4376 -4340 -4336 -4334 -4328 -4322 -4318 -4313 -4306 -4303 -4298 -4292 -4288 -4273 -4267 -4253 -4246 -4238 -4236 -4229 -4228 -4220 -4219 -4208 -4202 -4199 -4199 -4194 -4185 -4181 -4158 -4147 -4135 -4130 -4128 -4120 -4111 -4100 -4096 -4089 -4087 -4087 -4081 -4080 -4072 -4067 -4063 -4056 -4045 -4037 -4021 -4011 -4009 -4006 -3998 -3991 -3986 -3984 -3970 -3965 -3964 -3963 -3961 -3955 -3950 -3944 -3942 -3933 -3926 -3926 -3921 -3917 -3909 -3903 -3902 -3895 -3892 -3884 -3879 -3872 -3868 -3854 -3847 -3841 -3838
-4616 -4585 -4539 -4534 -4527 -4518 -4517 -4499 -4467 -4454 -4443 -4431 -4423 -4415 -4410 -4375 -4339 -4329 -4328 -4321 -4321 -4318 -4312 -4303 -4298 -4297 -4287 -4285 -4266 -4261 -4252 -4240 -4234 -4227 -4227 -4223 -4219 -4216 -4208 -4195 -4195 -4193 -4187 -4179 -4174 -4157 -4143 -4131 -4125 -4122 -4113 -4104 -4094 -4088 -4083 -4079 -4075 -4075 -4075 -4070 -4064 -4059 -4055 -4042 -4032 -4017 -4008 -4001 -4001 -3995 -3985 -3979 -3975 -3970 -3959 -3959 -3958 -3956 -3948 -3947 -3937 -3935 -3932 -3919 -3918 -3914 -3913 -3906 -3899 -3896 -3895 -3891 -3880 -3875 -3865 -3859 -3847 -3842 -3840 -3834
-4613 -4583 -4535 -4531 -4524 -4514 -4507 -4493 -4463 -4451 -4439 -4425 -4419 -4408 -4407 -4369 -4337 -4327 -4324 -4316 -4309 -4306 -4302 -4301 -4295 -4291 -4281 -4278 -4261 -4257 -4248 -4236 -4228 -4225 -4223 -4216 -4209 -4205 -4198 -4193 -4192 -4188 -4184 -4174 -4170 -4156 -4136 -4126 -4120 -4118 -4111 -4100 -4093 -4087 -4080 -4077 -4073 -4070 -4068 -4067 -4057 -4053 -4052 -4038 -4031 -4013 -4005 -3995 -3994 -3994 -3984 -3974 -3968 -3963 -3959 -3953 -3948 -3946 -3945 -3943 -3930 -3929 -3923 -3914 -3909 -3903 -3900 -3896 -3891 -3889 -3884 -3880 -3880 -3870 -3865 -3857 -3846 -3838 -3835 -3830
-4608 -4578 -4534 -4531 -4517 -4510 -4503 -4488 -4463 -4446 -4438 -4423 -4412 -4402 -4399 -4362 -4334 -4320 -4315 -4313 -4304 -4304 -4295 -4291 -4287 -4287 -4278 -4275 -4260 -4257 -4244 -4231 -4225 -4225 -4218 -4215 -4208 -4205 -4198 -4189 -4184 -4179 -4173 -4167 -4161 -4152 -4129 -4120 -4118 -4112 -4110 -4094 -4088 -4084 -4078 -4075 -4070 -4067 -4062 -4056 -4049 -4046 -4044 -4032 -4025 -4010 -4005 -3990 -3988 -3984 -3980 -3967 -3961 -3956 -3952 -3947 -3945 -3944 -3942 -3939 -3929 -3927 -3916 -3911 -3904 -3899 -3896 -3890 -3884 -3881 -3880 -3879 -3872 -3865 -3863 -3852 -3845 -3836 -3830 -3826
-4604 -4573 -4531 -4526 -4512 -4506 -4503 -4486 -4463 -4444 -4432 -4418 -4405 -4397 -4390 -4361 -4334 -4314 -4311 -4309 -4304 -4300 -4289 -4283 -4282 -4275 -4273 -4270 -4258 -4255 -4237 -4228 -4218 -4215 -4213 -4207 -4202 -4198 -4195 -4184 -4180 -4179 -4172 -4167 -4157 -4151 -4127 -4114 -4114 -4108 -4105 -4093 -4083 -4076 -4069 -4063 -4062 -4062 -4060 -4055 -4046 -4043 -4042 -4030 -4019 -4005 -4002 -3987 -3984 -3983 -3975 -3960 -3956 -3954 -3947 -3943 -3936 -3936 -3929 -3929 -3927 -3926 -3911 -3907 -3904 -3893 -3886 -3882 -3878 -3878 -3872 -3868 -3862 -3858 -3858 -3850 -3840 -3832 -3830 -3825
-4262 -4523 -4251 -4704 -3864 -4128 -4450 -4502 -4515 -3928 -4995 -3824 1234567$in$, $ex$YES
YES
YES
YES
YES
YES
YES
YES
YES
YES
NO
NO
NO$ex$),
    ('01H100000000000000021E0001', $sl$search-a-2d-matrix-ii$sl$, 'edge', 1, $in$1 1 4
42
42 0 -42 43$in$, $ex$YES
NO
NO
NO$ex$),
    ('01H100000000000000021E0002', $sl$search-a-2d-matrix-ii$sl$, 'edge', 2, $in$1 6 5
-1000000000 -5 0 0 7 1000000000
-1000000000 0 1000000000 1 -1$in$, $ex$YES
YES
YES
NO
NO$ex$),
    ('01H100000000000000021E0003', $sl$search-a-2d-matrix-ii$sl$, 'edge', 3, $in$5 1 5
-10
-3
0
4
1000000000
-10 4 1000000000 2 -100$in$, $ex$YES
YES
YES
NO
NO$ex$),
    ('01H100000000000000022S0001', $sl$intersection-of-two-linked-lists$sl$, 'sample', 1, $in$2 3 3
4 1
5 6 1
8 4 5$in$, $ex$8$ex$),
    ('01H100000000000000022S0002', $sl$intersection-of-two-linked-lists$sl$, 'sample', 2, $in$3 2 0
2 6 4
1 5$in$, $ex$NONE$ex$),
    ('01H100000000000000022H0001', $sl$intersection-of-two-linked-lists$sl$, 'hidden', 1, $in$3 1 2
1 9 1
3
2 4$in$, $ex$2$ex$),
    ('01H100000000000000022H0002', $sl$intersection-of-two-linked-lists$sl$, 'hidden', 2, $in$4 4 2
10 20 30 40
10 20 30 40
50 60$in$, $ex$50$ex$),
    ('01H100000000000000022H0003', $sl$intersection-of-two-linked-lists$sl$, 'hidden', 3, $in$3 2 0
5 5 5
5 5$in$, $ex$NONE$ex$),
    ('01H100000000000000022H0004', $sl$intersection-of-two-linked-lists$sl$, 'hidden', 4, $in$120 45 80
962 858 -713 -504 -952 255 -85 -623 437 -754 514 334 799 -293 623 821 -837 -526 -449 965 -899 -346 999 231 -634 908 130 403 501 892 -120 450 809 -901 181 805 -957 207 -460 -364 -137 -611 -631 740 -772 193 87 921 492 585 968 946 159 -875 430 -332 254 -315 -471 -623 959 -195 -361 844 599 783 955 958 332 55 -709 -428 690 -446 367 416 -622 -116 -900 -299 89 845 -934 -142 894 -485 36 -418 59 806 -162 -187 353 893 876 -622 -371 153 -235 -187 193 -949 -392 178 219 149 112 79 -113 551 378 841 81 -125 -820 -815 -92 -272 -799 -116
599 -176 -882 903 722 950 -597 48 -512 -180 -987 -803 -61 833 -604 -649 -939 119 -230 -285 -634 -328 863 -269 289 -609 -92 -925 -872 96 -725 630 595 325 513 -588 342 420 -794 -894 -601 -159 -751 695 -698
886 202 -57 -912 733 -755 20 449 73 -723 197 -418 400 523 757 -32 -25 489 -866 317 462 -276 955 605 -774 678 654 246 -470 930 -756 -963 -618 24 -283 299 -869 -303 -801 -650 288 417 222 -111 433 -450 -637 -915 -844 980 -610 -279 390 -759 -557 94 -478 -4 773 -861 -631 -953 -435 541 -801 189 -38 266 -575 -176 -296 -760 505 859 894 74 708 -631 -922 -514$in$, $ex$886$ex$),
    ('01H100000000000000022H0005', $sl$intersection-of-two-linked-lists$sl$, 'hidden', 5, $in$200 250 0
-974 63732 -91357 -46213 -46732 97586 28448 66468 252 -87120 96684 80571 88254 9938 21755 -33454 -34722 -39514 -70495 -30198 -82907 74523 48393 -58636 -53256 69332 -16419 -85114 -92142 30746 -58488 58247 -26596 -88924 27593 83612 -92177 -27367 -98934 -43552 65672 18739 73336 -38837 16143 40128 12669 -63341 -6893 -10271 -32098 80665 -97615 84260 -417 59474 67833 -71895 -53999 62807 44545 69680 -5086 -26900 34435 -31032 -50626 -32040 -27186 37735 -58286 -8799 33657 29965 82626 31039 -64405 41286 -50063 30843 6358 -10011 99671 -79658 1380 74590 71906 37985 -48886 85330 -57599 -77539 -86734 -463 -11327 -38149 -85761 35706 37473 -59927 -48396 46194 -5101 56867 -99839 38200 -15842 -94279 -70270 32834 79953 -86513 65762 -82928 -74160 49545 -82539 -53244 -32454 32325 -20535 -18052 7996 50734 63162 37778 93942 43924 -12865 -15533 77243 90567 -86304 -38575 34204 70975 -15764 78022 -26240 -99108 -37485 -36437 -84961 -69091 -17524 -21791 -93742 -17137 -70447 -72955 16693 -12910 -53999 -58106 24977 -25421 8749 3309 -7188 -63360 5784 -19580 -38453 41881 -40394 62827 -1761 -89386 21709 -26611 34780 42307 -42960 -75660 -66397 -37347 97001 -18609 45805 -63632 16588 -87151 -32582 -36034 -59953 -70294 46610 26020 -14429 -56365 32248 -1232 -81857 76883 -10964 -45974 -208 -65340 74859 52801
20319 13748 65325 41208 -87252 3447 79881 20307 75825 15405 -5399 -45296 -25033 80291 -97339 -78498 -69764 -59481 18822 97573 -79132 -43080 47691 23823 66695 -29907 65015 -67188 -94619 99789 -57646 53425 -20506 40940 -37265 53700 80608 -47995 -11570 93546 4352 17709 46044 87722 -54140 6398 74989 18279 45851 11468 -31356 -45433 -35956 -40905 68668 38935 -29091 78757 -23692 50173 -87920 57796 -37071 60127 45205 -36706 -7056 20674 -2297 -67661 52176 96197 -40296 -8696 8979 -1903 -66426 93038 -63789 -87958 44289 58579 32116 -19257 70744 -71501 -66760 78371 33413 87167 -38887 3826 -65856 -73220 -2343 32397 70130 94392 -31601 -96689 -97696 -56567 15718 -12041 -58631 26763 -57122 33229 56781 -57914 85090 -73770 -31486 -2799 -68269 24884 -55443 -53948 87325 -77954 82208 31402 75305 -33412 79849 16481 41002 18162 -14628 82799 51408 -15582 -40150 -52895 95069 67134 -86763 61001 -67718 -4789 -81677 -97380 38892 41813 8213 64173 -12076 12847 91985 -75270 -39387 6826 -30854 -88948 49261 -9909 60979 46876 -28322 -61576 90110 -14018 4453 34042 -74674 -92117 80864 -8140 41043 -80867 -58552 16208 -96688 18484 72579 889 11245 -80696 -5487 62314 -92763 26033 1941 -44240 -24303 -71216 60674 47341 -55513 -25984 68373 -71251 -89168 21664 -47004 -17283 5843 -52341 19239 -37844 -56601 -83130 -94916 -70304 -49415 -31762 10580 98594 69437 27777 65472 -26556 -19486 59353 74069 -6241 92020 -29306 -3698 -18628 -78622 46286 22921 -41807 -62824 -50547 10627 2384 -60188 -80418 -26402 97754 -4943 93297 -97169 20548 37731 60682 33942 25399 -50309 -93411 -44489 -60696 92480 -18588 -88355 -92551 29100 -69082$in$, $ex$NONE$ex$),
    ('01H100000000000000022E0001', $sl$intersection-of-two-linked-lists$sl$, 'edge', 1, $in$0 0 0$in$, $ex$NONE$ex$),
    ('01H100000000000000022E0002', $sl$intersection-of-two-linked-lists$sl$, 'edge', 2, $in$0 3 3
1 2 3
7 8 9$in$, $ex$7$ex$),
    ('01H100000000000000022E0003', $sl$intersection-of-two-linked-lists$sl$, 'edge', 3, $in$0 0 1
-1000000000$in$, $ex$-1000000000$ex$),
    ('01H100000000000000023S0001', $sl$reverse-linked-list$sl$, 'sample', 1, $in$5
1 2 3 4 5$in$, $ex$5 4 3 2 1$ex$),
    ('01H100000000000000023S0002', $sl$reverse-linked-list$sl$, 'sample', 2, $in$2
1 2$in$, $ex$2 1$ex$),
    ('01H100000000000000023H0001', $sl$reverse-linked-list$sl$, 'hidden', 1, $in$5
-5 0 5 10 -10$in$, $ex$-10 10 5 0 -5$ex$),
    ('01H100000000000000023H0002', $sl$reverse-linked-list$sl$, 'hidden', 2, $in$6
3 3 1 2 3 4$in$, $ex$4 3 2 1 3 3$ex$),
    ('01H100000000000000023H0003', $sl$reverse-linked-list$sl$, 'hidden', 3, $in$20
1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20$in$, $ex$20 19 18 17 16 15 14 13 12 11 10 9 8 7 6 5 4 3 2 1$ex$),
    ('01H100000000000000023H0004', $sl$reverse-linked-list$sl$, 'hidden', 4, $in$100
-251 -3632 -4721 4699 25 1942 1212 3684 866 -2866 -1855 -620 2283 -4770 -1379 2455 -4595 -3265 -3595 3163 1901 -4680 3398 2066 881 -4058 -1632 -4422 4652 1047 -2184 -1461 943 4265 1040 4372 -392 150 4387 -3596 2767 -2090 2914 4676 2331 -2320 -2018 -2075 3742 298 3520 -1796 4540 -3128 -3652 -3385 1981 -4363 4306 -486 4385 -403 4665 419 -3214 1056 -274 3882 -7 2450 3994 -1424 -767 -2551 -3245 -3044 3077 -1101 378 3937 -2667 4710 -3356 1275 -2260 2361 -4447 -4084 1819 1445 -4618 -2337 -1304 -4792 -1360 -4069 3824 2292 -3480 671$in$, $ex$671 -3480 2292 3824 -4069 -1360 -4792 -1304 -2337 -4618 1445 1819 -4084 -4447 2361 -2260 1275 -3356 4710 -2667 3937 378 -1101 3077 -3044 -3245 -2551 -767 -1424 3994 2450 -7 3882 -274 1056 -3214 419 4665 -403 4385 -486 4306 -4363 1981 -3385 -3652 -3128 4540 -1796 3520 298 3742 -2075 -2018 -2320 2331 4676 2914 -2090 2767 -3596 4387 150 -392 4372 1040 4265 943 -1461 -2184 1047 4652 -4422 -1632 -4058 881 2066 3398 -4680 1901 3163 -3595 -3265 -4595 2455 -1379 -4770 2283 -620 -1855 -2866 866 3684 1212 1942 25 4699 -4721 -3632 -251$ex$),
    ('01H100000000000000023H0005', $sl$reverse-linked-list$sl$, 'hidden', 5, $in$1000
-965708145 692706321 -190400475 53549348 -584861581 -920557191 -837055229 -432383936 636764 177409988 -577708275 621241337 -14335566 -365109790 -536248516 -803174564 -777728032 194731049 135954387 394797384 -635615094 483072661 167475918 198272588 745566528 -487527584 -456552722 -785227746 -94295317 -645814069 934603629 -974704760 -45030069 636219233 -263893665 410021574 916261649 -109955972 747527599 -645479699 922387981 325010566 476919716 740490081 -113900546 -850588538 488255436 782024049 927618072 373341874 601476035 -487987980 172093006 -365948629 -87086895 -120355454 -358213617 657139384 847795793 196343013 309533389 180981785 -889370131 774983148 -388273305 -767113402 -945653816 355574461 -701043897 -285956744 201206163 564961684 793899324 -75604229 -466667664 -644964903 418671742 -831260613 -274408893 206931504 478634199 163538681 -755964096 -495168287 904658140 204412361 10878468 716988644 -34502197 542709718 -415630134 -991534652 -273786206 -190018889 -949218868 687065192 -695350786 608848655 862707492 -137236406 -562792526 704202525 462709436 -935187660 -628130078 405779561 -35084071 601675138 -92580275 -824336426 -98123810 502393859 -404582257 31167821 282774086 479636877 157780080 547145100 193723551 -618506240 129848479 143393465 -360491097 -430001735 930058424 -814477574 -513601008 882518781 -866407099 854274975 911378550 69031280 -189657778 668483616 -961662646 446043924 -18958034 299385567 -115529433 -373736488 462956863 -313559286 -125195079 -249711799 728173967 -351091089 -412257104 997536530 -267113277 -655443999 -167742238 -908104883 -99002933 904567855 753407355 434307085 25979190 623322631 189174078 897070495 -451356629 157060037 -402849426 483965693 -808684971 -175324534 -533440557 918131645 -433304516 830237237 -685890310 79045900 -203174527 -762941107 332432825 -6310285 -740306237 -403999408 215533493 652867914 -50524359 -983699180 843151693 -920451289 -443215326 681070800 827212267 -760961518 -468277519 637295566 210963538 361890226 8209827 -908346200 -126278759 733396737 -828974495 -408053468 -569592183 -222083505 213887638 -685214221 335780964 798376644 675196615 -805923320 -612713381 585415369 93201280 -150186847 311770033 459091561 -224405820 -370645780 -831902131 341549108 965312478 495525818 406068630 299251249 -635609508 -911920108 -741728833 958113694 601320103 -607864566 -958983257 -707758753 312108013 466660512 -701174004 571721910 -367500731 6902744 925559909 522703703 -366405461 223617666 707058815 655080818 -898028640 764432749 -907503092 294725471 631748858 270017667 -780074890 -298075378 -937021108 -712043859 -247249255 -801381191 -656331295 840272881 -539874177 -557426033 -83959852 -319784080 626776142 330665802 -522224519 145352643 260509899 844773592 -63608278 424669066 -222813474 141713940 398480137 -528794865 599451337 204540240 987421054 592056802 -330348791 -19700656 903694030 416686720 370568743 -722555356 -234204099 -183716326 662129981 -333498206 784613291 980263485 -915140823 55581437 -151604633 -247806183 555113016 -548272600 628391786 397545568 149100876 -652584421 -547838719 -321690554 -126386992 -92263040 -874275503 -912652131 -322077840 580422577 -82232815 14743621 767250090 -655785635 265586493 999400422 -110156434 -212855433 -471862630 -322944285 -924694970 440425810 -363823768 -43385022 757676877 -628219579 -143608616 764657119 -211139994 236124320 69962210 -964957660 151877868 929610223 338028120 355703968 -81632674 747620654 306278879 -609801303 973182118 -54759560 -591406264 419388806 660447395 -76068111 -865394333 -19883274 804312926 -993220155 -159428693 368139293 -178699717 -453274555 -877349632 582861988 -926709652 -95167630 -161329486 -247840858 590374383 442452874 522146724 435477166 876676444 -414009357 544499515 -637818476 -691631965 293544147 -863502779 613193681 262884781 742887210 104836350 -3175087 165006270 612613759 -739435374 992531485 -854831159 -90555481 16259215 474226140 -687380207 377513562 715064198 -335276537 -747959030 332823282 -961919319 611064531 117022331 302312638 -552097414 141566269 386299211 -576255453 829514902 -254417074 681247257 -329598411 -423251991 511246930 -389409833 -75922536 59319454 959023283 172427139 698110636 163695606 -365970170 -273765579 586979992 -952268440 -527123760 697290595 436218259 223483612 691217825 935235829 207011963 -671294685 -864018860 480088631 676494302 -700070695 432491629 989886371 -758650660 495820809 977693665 -333247680 -461828516 -762050173 776544879 250905862 -829642947 780863305 -825425452 708054041 -927409252 546007937 24065507 357057021 -924205538 98863149 -432356690 -415737297 169576568 230197705 -94167933 364007434 388703737 -985253873 880218426 975566453 -575983273 976768592 578329040 417203508 571477565 454371569 -847840869 410850290 761364901 -717204869 -621890129 794029854 -533261597 49519655 -868547303 581489598 423073373 927541503 -694418341 -441692078 989658092 -999912378 288660706 738367129 -170723808 630299787 -902124838 222562367 628505202 228319117 -95319919 713645250 -901647627 366577669 -961534155 -700702542 -687454061 711214585 -969995706 -240052016 387125701 253629534 100445025 197727401 941400273 -110167138 -982011629 832704951 66496843 -824322909 -19684242 -299558005 -385543389 440047404 542111258 314148366 -925963006 787391710 -642535618 -553515673 -340372625 726989562 806521456 708581639 -753102128 -693070327 -661857002 -699718590 761393282 252600214 437020270 -761733282 317977933 800728535 -80977247 615315100 88487021 -577612866 738496431 -632101630 121602357 453833633 152681401 389760548 274068602 289804919 915993827 718841106 -557100250 802056685 -862147633 -428329223 410518803 288808782 -787479434 767563761 254823329 542229714 735024334 798039786 965400822 616902873 -725920079 -752733795 91354531 -76016464 -231712917 -862145884 -559473198 455312044 75459813 -187462562 -281761541 649852812 744459069 -787114551 527161121 -468003727 -682861315 -206161107 354894368 900844082 -87010643 -13236989 -533794044 -657430297 199757183 181536586 703409177 -469085710 -279908726 -917668709 210669464 272744188 -793350873 666267516 -720182332 580986452 855897720 -672217623 -849034681 206267939 -199568498 367787668 -932543395 630213213 -923425376 -40701570 754266238 -885523197 -649890370 992236655 911247870 -429759053 -250146226 585746193 -557305796 -3114660 515864402 673309151 446228871 -274733572 -354255991 -801439597 721783577 -80843574 955420157 30828913 695853125 702025523 -775766632 -132942927 142338344 431192473 -188803587 -191881016 377477228 573377192 -964037900 -625852514 214216437 889927087 393555602 -854312640 -949083620 -922895740 843394491 990620536 670880484 -294382426 488215583 -685134984 -772579232 828030634 573802061 435201486 657154834 404971868 344921032 823963129 -279424789 -158823970 360653480 986470104 502591361 -691217433 -120622803 -359420497 -725940444 137837712 -410407408 122439669 166633870 282740300 365671611 742908137 334252677 223188595 334167872 357733490 99365891 -140109307 449816044 587904045 -618059469 288825149 -422806455 -135787999 557022398 -271957893 561131569 -669988198 752829115 -976577736 914861286 -278433700 689655927 -355309040 178157782 -825579630 888471460 42557608 30118265 -246461432 537684914 988580228 -882888613 676149950 -112675165 428255748 625376454 818894582 -830557633 -410150686 -619527376 -750293332 -959051546 309310395 311783420 -511500095 938948541 -215796367 -87324117 922152737 902935382 787411473 -472261570 293705592 -798717530 748368443 346473092 124526637 487987300 -440158127 -450185149 990290612 -568508815 -540688872 475884478 -630245666 154717039 -681863841 56054804 568434296 -309882772 601955271 656721688 571699970 -123274016 -270831350 -205099017 166766565 -524716637 262864917 -84776769 825263361 599383320 -889473802 604360914 -194246997 928972327 -323817244 269580431 699857379 579503015 -749555959 -860390501 -867522112 -726378508 -752118128 -604747378 -750826534 863640550 -65440843 -389973975 859073423 -730008725 -237349057 -636910929 -782785983 945687664 438758295 -219650558 -285601599 -367117309 226583251 863557903 605516384 742149691 -20982345 970005350 574711405 330498790 -558668524 829192619 213762791 637133623 -147985468 935313168 285792299 602654699 286827946 -393938822 83613476 -920700996 658445379 405586139 685046611 -650185657 568420690 375495349 810492952 -918329657 770730882 -18382348 161880931 -149146284 375490285 400829403 -905940241 -729067356 25324178 -971282985 560727546 -223918557 961753097 679350688 821780882 375102490 -56602574 673497620 -506908730 166478438 901731082 -697674479 411522209 534666034 -588562206 511860244 -919054518 -397561746 885605474 715015756 238478278 -583236572 -764915746 -338304545 44143615 261091490 907451386 629168871 -993189071 731754311 -421527785 -450440352 40981485 121821321 32351401 -630206359 821787984 315185513 -66729693 -95442088 696521882 -569047698 -751322394 524334379 -558612943 -168853142 -996624390 865718196 -126900274 -740760432 580857313 859117249 -417236800 -613362387 -428130001 786115859 752173009 -516615111 -532492243 -485385924 -984664388 369215752 469436447 -368450732 104271235 -567794021 -109445029 -816111555 -620385057 -116027612 -586678212 -574675695 958227806 -909888162 728404722 159971188 931957530 -544291766 -847101696 546785092 -956990637 -993523276 -610916637 -202385861 -916535421 584180776 232292332 -944373448 106903186 -116675235 502196243 -299959865 237623803 39763987 881446140 350034208 644299588 -828357405 904033377 859555908 -518765673 -420095497 -869808250 657997070 945084282 -714559732 -991505465 -798518758 -870239586 -584072460 -767177975 -819890747 -467756942 -700310880 824450638 -814249102 491676702 829366179 -54574388 134832891 -427178144 66308648 48346475 91513348 539984334 740595272 717948497 -901413151 871242024 -902606345 189351791 430643042 -632717288 -984925020 -311327035 85957415 766952866 341980483 21154135 824291086 763804625 -998569152 225584545 -136811102 -480606042 -327934951 306301785 245889928 422911316 -929095834 -287143205 619257730 996491651 119010419 178281253 818899058 430689994 986721909 793422236 82806582 811992685 759580693 -617648858 46329471 -215531605 -811807943 -561806704 706020320 -384975503 811834380 985946366 505254484 774051762 -324309888 367501765 425188071 337534092 607376015 -329124977 -370044943 688163446 619592393 -518679880 -96479232 -483060291 399229899$in$, $ex$399229899 -483060291 -96479232 -518679880 619592393 688163446 -370044943 -329124977 607376015 337534092 425188071 367501765 -324309888 774051762 505254484 985946366 811834380 -384975503 706020320 -561806704 -811807943 -215531605 46329471 -617648858 759580693 811992685 82806582 793422236 986721909 430689994 818899058 178281253 119010419 996491651 619257730 -287143205 -929095834 422911316 245889928 306301785 -327934951 -480606042 -136811102 225584545 -998569152 763804625 824291086 21154135 341980483 766952866 85957415 -311327035 -984925020 -632717288 430643042 189351791 -902606345 871242024 -901413151 717948497 740595272 539984334 91513348 48346475 66308648 -427178144 134832891 -54574388 829366179 491676702 -814249102 824450638 -700310880 -467756942 -819890747 -767177975 -584072460 -870239586 -798518758 -991505465 -714559732 945084282 657997070 -869808250 -420095497 -518765673 859555908 904033377 -828357405 644299588 350034208 881446140 39763987 237623803 -299959865 502196243 -116675235 106903186 -944373448 232292332 584180776 -916535421 -202385861 -610916637 -993523276 -956990637 546785092 -847101696 -544291766 931957530 159971188 728404722 -909888162 958227806 -574675695 -586678212 -116027612 -620385057 -816111555 -109445029 -567794021 104271235 -368450732 469436447 369215752 -984664388 -485385924 -532492243 -516615111 752173009 786115859 -428130001 -613362387 -417236800 859117249 580857313 -740760432 -126900274 865718196 -996624390 -168853142 -558612943 524334379 -751322394 -569047698 696521882 -95442088 -66729693 315185513 821787984 -630206359 32351401 121821321 40981485 -450440352 -421527785 731754311 -993189071 629168871 907451386 261091490 44143615 -338304545 -764915746 -583236572 238478278 715015756 885605474 -397561746 -919054518 511860244 -588562206 534666034 411522209 -697674479 901731082 166478438 -506908730 673497620 -56602574 375102490 821780882 679350688 961753097 -223918557 560727546 -971282985 25324178 -729067356 -905940241 400829403 375490285 -149146284 161880931 -18382348 770730882 -918329657 810492952 375495349 568420690 -650185657 685046611 405586139 658445379 -920700996 83613476 -393938822 286827946 602654699 285792299 935313168 -147985468 637133623 213762791 829192619 -558668524 330498790 574711405 970005350 -20982345 742149691 605516384 863557903 226583251 -367117309 -285601599 -219650558 438758295 945687664 -782785983 -636910929 -237349057 -730008725 859073423 -389973975 -65440843 863640550 -750826534 -604747378 -752118128 -726378508 -867522112 -860390501 -749555959 579503015 699857379 269580431 -323817244 928972327 -194246997 604360914 -889473802 599383320 825263361 -84776769 262864917 -524716637 166766565 -205099017 -270831350 -123274016 571699970 656721688 601955271 -309882772 568434296 56054804 -681863841 154717039 -630245666 475884478 -540688872 -568508815 990290612 -450185149 -440158127 487987300 124526637 346473092 748368443 -798717530 293705592 -472261570 787411473 902935382 922152737 -87324117 -215796367 938948541 -511500095 311783420 309310395 -959051546 -750293332 -619527376 -410150686 -830557633 818894582 625376454 428255748 -112675165 676149950 -882888613 988580228 537684914 -246461432 30118265 42557608 888471460 -825579630 178157782 -355309040 689655927 -278433700 914861286 -976577736 752829115 -669988198 561131569 -271957893 557022398 -135787999 -422806455 288825149 -618059469 587904045 449816044 -140109307 99365891 357733490 334167872 223188595 334252677 742908137 365671611 282740300 166633870 122439669 -410407408 137837712 -725940444 -359420497 -120622803 -691217433 502591361 986470104 360653480 -158823970 -279424789 823963129 344921032 404971868 657154834 435201486 573802061 828030634 -772579232 -685134984 488215583 -294382426 670880484 990620536 843394491 -922895740 -949083620 -854312640 393555602 889927087 214216437 -625852514 -964037900 573377192 377477228 -191881016 -188803587 431192473 142338344 -132942927 -775766632 702025523 695853125 30828913 955420157 -80843574 721783577 -801439597 -354255991 -274733572 446228871 673309151 515864402 -3114660 -557305796 585746193 -250146226 -429759053 911247870 992236655 -649890370 -885523197 754266238 -40701570 -923425376 630213213 -932543395 367787668 -199568498 206267939 -849034681 -672217623 855897720 580986452 -720182332 666267516 -793350873 272744188 210669464 -917668709 -279908726 -469085710 703409177 181536586 199757183 -657430297 -533794044 -13236989 -87010643 900844082 354894368 -206161107 -682861315 -468003727 527161121 -787114551 744459069 649852812 -281761541 -187462562 75459813 455312044 -559473198 -862145884 -231712917 -76016464 91354531 -752733795 -725920079 616902873 965400822 798039786 735024334 542229714 254823329 767563761 -787479434 288808782 410518803 -428329223 -862147633 802056685 -557100250 718841106 915993827 289804919 274068602 389760548 152681401 453833633 121602357 -632101630 738496431 -577612866 88487021 615315100 -80977247 800728535 317977933 -761733282 437020270 252600214 761393282 -699718590 -661857002 -693070327 -753102128 708581639 806521456 726989562 -340372625 -553515673 -642535618 787391710 -925963006 314148366 542111258 440047404 -385543389 -299558005 -19684242 -824322909 66496843 832704951 -982011629 -110167138 941400273 197727401 100445025 253629534 387125701 -240052016 -969995706 711214585 -687454061 -700702542 -961534155 366577669 -901647627 713645250 -95319919 228319117 628505202 222562367 -902124838 630299787 -170723808 738367129 288660706 -999912378 989658092 -441692078 -694418341 927541503 423073373 581489598 -868547303 49519655 -533261597 794029854 -621890129 -717204869 761364901 410850290 -847840869 454371569 571477565 417203508 578329040 976768592 -575983273 975566453 880218426 -985253873 388703737 364007434 -94167933 230197705 169576568 -415737297 -432356690 98863149 -924205538 357057021 24065507 546007937 -927409252 708054041 -825425452 780863305 -829642947 250905862 776544879 -762050173 -461828516 -333247680 977693665 495820809 -758650660 989886371 432491629 -700070695 676494302 480088631 -864018860 -671294685 207011963 935235829 691217825 223483612 436218259 697290595 -527123760 -952268440 586979992 -273765579 -365970170 163695606 698110636 172427139 959023283 59319454 -75922536 -389409833 511246930 -423251991 -329598411 681247257 -254417074 829514902 -576255453 386299211 141566269 -552097414 302312638 117022331 611064531 -961919319 332823282 -747959030 -335276537 715064198 377513562 -687380207 474226140 16259215 -90555481 -854831159 992531485 -739435374 612613759 165006270 -3175087 104836350 742887210 262884781 613193681 -863502779 293544147 -691631965 -637818476 544499515 -414009357 876676444 435477166 522146724 442452874 590374383 -247840858 -161329486 -95167630 -926709652 582861988 -877349632 -453274555 -178699717 368139293 -159428693 -993220155 804312926 -19883274 -865394333 -76068111 660447395 419388806 -591406264 -54759560 973182118 -609801303 306278879 747620654 -81632674 355703968 338028120 929610223 151877868 -964957660 69962210 236124320 -211139994 764657119 -143608616 -628219579 757676877 -43385022 -363823768 440425810 -924694970 -322944285 -471862630 -212855433 -110156434 999400422 265586493 -655785635 767250090 14743621 -82232815 580422577 -322077840 -912652131 -874275503 -92263040 -126386992 -321690554 -547838719 -652584421 149100876 397545568 628391786 -548272600 555113016 -247806183 -151604633 55581437 -915140823 980263485 784613291 -333498206 662129981 -183716326 -234204099 -722555356 370568743 416686720 903694030 -19700656 -330348791 592056802 987421054 204540240 599451337 -528794865 398480137 141713940 -222813474 424669066 -63608278 844773592 260509899 145352643 -522224519 330665802 626776142 -319784080 -83959852 -557426033 -539874177 840272881 -656331295 -801381191 -247249255 -712043859 -937021108 -298075378 -780074890 270017667 631748858 294725471 -907503092 764432749 -898028640 655080818 707058815 223617666 -366405461 522703703 925559909 6902744 -367500731 571721910 -701174004 466660512 312108013 -707758753 -958983257 -607864566 601320103 958113694 -741728833 -911920108 -635609508 299251249 406068630 495525818 965312478 341549108 -831902131 -370645780 -224405820 459091561 311770033 -150186847 93201280 585415369 -612713381 -805923320 675196615 798376644 335780964 -685214221 213887638 -222083505 -569592183 -408053468 -828974495 733396737 -126278759 -908346200 8209827 361890226 210963538 637295566 -468277519 -760961518 827212267 681070800 -443215326 -920451289 843151693 -983699180 -50524359 652867914 215533493 -403999408 -740306237 -6310285 332432825 -762941107 -203174527 79045900 -685890310 830237237 -433304516 918131645 -533440557 -175324534 -808684971 483965693 -402849426 157060037 -451356629 897070495 189174078 623322631 25979190 434307085 753407355 904567855 -99002933 -908104883 -167742238 -655443999 -267113277 997536530 -412257104 -351091089 728173967 -249711799 -125195079 -313559286 462956863 -373736488 -115529433 299385567 -18958034 446043924 -961662646 668483616 -189657778 69031280 911378550 854274975 -866407099 882518781 -513601008 -814477574 930058424 -430001735 -360491097 143393465 129848479 -618506240 193723551 547145100 157780080 479636877 282774086 31167821 -404582257 502393859 -98123810 -824336426 -92580275 601675138 -35084071 405779561 -628130078 -935187660 462709436 704202525 -562792526 -137236406 862707492 608848655 -695350786 687065192 -949218868 -190018889 -273786206 -991534652 -415630134 542709718 -34502197 716988644 10878468 204412361 904658140 -495168287 -755964096 163538681 478634199 206931504 -274408893 -831260613 418671742 -644964903 -466667664 -75604229 793899324 564961684 201206163 -285956744 -701043897 355574461 -945653816 -767113402 -388273305 774983148 -889370131 180981785 309533389 196343013 847795793 657139384 -358213617 -120355454 -87086895 -365948629 172093006 -487987980 601476035 373341874 927618072 782024049 488255436 -850588538 -113900546 740490081 476919716 325010566 922387981 -645479699 747527599 -109955972 916261649 410021574 -263893665 636219233 -45030069 -974704760 934603629 -645814069 -94295317 -785227746 -456552722 -487527584 745566528 198272588 167475918 483072661 -635615094 394797384 135954387 194731049 -777728032 -803174564 -536248516 -365109790 -14335566 621241337 -577708275 177409988 636764 -432383936 -837055229 -920557191 -584861581 53549348 -190400475 692706321 -965708145$ex$),
    ('01H100000000000000023E0001', $sl$reverse-linked-list$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000023E0002', $sl$reverse-linked-list$sl$, 'edge', 2, $in$1
42$in$, $ex$42$ex$),
    ('01H100000000000000023E0003', $sl$reverse-linked-list$sl$, 'edge', 3, $in$2
-1000000000 1000000000$in$, $ex$1000000000 -1000000000$ex$),
    ('01H100000000000000024S0001', $sl$palindrome-linked-list$sl$, 'sample', 1, $in$4
1 2 2 1$in$, $ex$true$ex$),
    ('01H100000000000000024S0002', $sl$palindrome-linked-list$sl$, 'sample', 2, $in$2
1 2$in$, $ex$false$ex$),
    ('01H100000000000000024H0001', $sl$palindrome-linked-list$sl$, 'hidden', 1, $in$5
1 2 3 2 1$in$, $ex$true$ex$),
    ('01H100000000000000024H0002', $sl$palindrome-linked-list$sl$, 'hidden', 2, $in$6
1 2 3 4 2 1$in$, $ex$false$ex$),
    ('01H100000000000000024H0003', $sl$palindrome-linked-list$sl$, 'hidden', 3, $in$6
-5 0 7 7 0 -5$in$, $ex$true$ex$),
    ('01H100000000000000024H0004', $sl$palindrome-linked-list$sl$, 'hidden', 4, $in$301
458 -216 719 193 -627 -553 -658 -603 -654 373 396 -813 445 551 -691 651 447 -420 483 888 568 -974 -97 -43 773 476 300 -764 -943 58 -655 962 6 513 731 -91 396 -377 23 951 -826 407 557 -480 726 252 -678 395 -331 966 -375 -848 110 329 -249 353 830 -932 893 -563 -353 -306 832 521 -858 -364 -802 -497 362 221 636 -687 677 736 2 760 -419 -455 151 521 -440 893 -595 -809 180 12 607 -685 336 -707 -336 -18 -595 372 237 994 604 -731 -26 35 -469 42 566 -538 89 630 -504 -827 292 -721 -466 -359 318 110 328 -529 -199 -577 627 -374 -174 -864 -40 -258 703 -333 -487 586 -621 521 176 691 -110 -301 790 814 -491 853 -240 -931 -882 783 -77 439 -360 -102 -82 611 564 -817 9999 -817 564 611 -82 -102 -360 439 -77 783 -882 -931 -240 853 -491 814 790 -301 -110 691 176 521 -621 586 -487 -333 703 -258 -40 -864 -174 -374 627 -577 -199 -529 328 110 318 -359 -466 -721 292 -827 -504 630 89 -538 566 42 -469 35 -26 -731 604 994 237 372 -595 -18 -336 -707 336 -685 607 12 180 -809 -595 893 -440 521 151 -455 -419 760 2 736 677 -687 636 221 362 -497 -802 -364 -858 521 832 -306 -353 -563 893 -932 830 353 -249 329 110 -848 -375 966 -331 395 -678 252 726 -480 557 407 -826 951 23 -377 396 -91 731 513 6 962 -655 58 -943 -764 300 476 773 -43 -97 -974 568 888 483 -420 447 651 -691 551 445 -813 396 373 -654 -603 -658 -553 -627 193 719 -216 458$in$, $ex$true$ex$),
    ('01H100000000000000024H0005', $sl$palindrome-linked-list$sl$, 'hidden', 5, $in$300
458 -216 719 193 -627 -553 -658 -603 -654 373 396 -813 445 551 -691 651 447 -420 483 888 568 -974 -97 -43 773 476 300 -764 -943 58 -655 962 6 513 731 -91 396 -377 23 951 -826 407 557 -480 726 252 -678 395 -331 966 -375 -848 110 329 -249 353 830 -932 893 -563 -353 -306 832 521 -858 -364 -802 -497 362 221 636 -687 677 736 2 760 -419 -455 151 521 -440 893 -595 -809 180 12 607 -685 336 -707 -336 -18 -595 372 237 994 604 -731 -26 35 -469 42 566 -538 89 630 -504 -827 292 -721 -466 -359 318 110 328 -529 -199 -577 627 -374 -174 -864 -40 -258 703 -333 -487 586 -621 521 176 691 -110 -301 790 814 -491 853 -240 -931 -882 783 -77 439 -360 -102 -82 611 564 -817 -817 564 611 -82 -102 -360 439 -77 783 -882 -931 -240 853 -491 814 790 -301 -110 691 176 521 -621 586 -487 -333 703 -258 -40 -864 -174 -374 627 -577 -199 -529 328 110 318 -359 -466 -721 292 -827 -504 630 89 -538 566 42 -469 35 -26 -731 604 994 237 372 -595 -18 -336 -707 336 -685 607 12 180 -809 -595 893 -440 521 151 -455 -419 761 2 736 677 -687 636 221 362 -497 -802 -364 -858 521 832 -306 -353 -563 893 -932 830 353 -249 329 110 -848 -375 966 -331 395 -678 252 726 -480 557 407 -826 951 23 -377 396 -91 731 513 6 962 -655 58 -943 -764 300 476 773 -43 -97 -974 568 888 483 -420 447 651 -691 551 445 -813 396 373 -654 -603 -658 -553 -627 193 719 -216 458$in$, $ex$false$ex$),
    ('01H100000000000000024E0001', $sl$palindrome-linked-list$sl$, 'edge', 1, $in$0$in$, $ex$true$ex$),
    ('01H100000000000000024E0002', $sl$palindrome-linked-list$sl$, 'edge', 2, $in$1
7$in$, $ex$true$ex$),
    ('01H100000000000000024E0003', $sl$palindrome-linked-list$sl$, 'edge', 3, $in$2
5 5$in$, $ex$true$ex$),
    ('01H100000000000000025S0001', $sl$linked-list-cycle$sl$, 'sample', 1, $in$4 1
3 2 0 -4$in$, $ex$true$ex$),
    ('01H100000000000000025S0002', $sl$linked-list-cycle$sl$, 'sample', 2, $in$2 0
1 2$in$, $ex$true$ex$),
    ('01H100000000000000025H0001', $sl$linked-list-cycle$sl$, 'hidden', 1, $in$4 -1
1 2 3 4$in$, $ex$false$ex$),
    ('01H100000000000000025H0002', $sl$linked-list-cycle$sl$, 'hidden', 2, $in$5 4
10 20 30 40 50$in$, $ex$true$ex$),
    ('01H100000000000000025H0003', $sl$linked-list-cycle$sl$, 'hidden', 3, $in$5 -1
7 7 7 7 7$in$, $ex$false$ex$),
    ('01H100000000000000025H0004', $sl$linked-list-cycle$sl$, 'hidden', 4, $in$200 77
2352 -9498 -2987 -14 5517 -8611 -1622 -8863 23 8505 3896 -6850 9284 -5924 8871 -3541 6787 338 -4071 7982 1753 6834 5381 7191 -6593 -6782 9678 9096 1675 3579 1574 -3794 -4727 5097 -7626 -7695 3220 8450 -7728 6873 -5836 -8673 7762 -4362 -7467 9067 -2765 3900 8336 4644 4272 6191 6539 5818 4492 -8113 6215 -732 -4455 -8436 3378 2347 4982 -9396 5663 -2804 4064 8881 1483 -7897 -5737 -5914 -6965 -2334 -3860 -5574 -2809 -5181 2254 -3096 -4521 8724 7718 7134 4809 2100 -46 1886 6209 6259 4991 5295 3825 4688 2326 1629 6456 -6372 -1361 3672 419 -9084 8551 9992 -2479 8749 -9474 -4223 -1518 6888 -6360 -1475 9365 -8940 -7964 7021 -4641 -8931 -1121 -4304 439 -7434 -6674 3396 9607 -4925 7819 2055 -5841 -1031 -6940 9453 -6957 8469 -2895 8083 -4387 -7610 -7546 -9485 697 -4560 6505 -2459 -1343 -7557 -6941 -5979 -411 -9062 5107 9617 -517 1968 -694 -1691 -1028 -8201 -4821 -945 4306 -8708 6905 69 -9935 -603 -7747 9738 -5305 1199 5627 -8134 -2257 5992 4744 1787 6453 -8381 -216 4673 287 57 -4929 1798 3635 -7703 -2229 -8293 -6838 -5726 9092 2895 7073 -9602 -5743 -5443 -7410 283 -457 7766$in$, $ex$true$ex$),
    ('01H100000000000000025H0005', $sl$linked-list-cycle$sl$, 'hidden', 5, $in$300 -1
-8499 -7509 2286 -6502 -6323 8426 9528 -8944 -6223 6375 -8108 -7576 -7226 -3440 -7835 5763 -4154 2934 -1208 -4689 2660 2015 8360 -6212 -8041 -7371 69 6496 7694 7608 -3353 -4246 -7518 6470 2467 -6770 4680 -7841 -2760 2533 -4051 -5666 6434 -3624 -782 5673 4008 -3407 -7861 5159 2942 -5471 227 -2194 1324 -4205 -4702 3863 -8724 606 5948 -2421 -3147 1144 -1084 3957 9961 4606 1788 -8187 -3266 1294 5590 -8464 6797 -9283 -6285 -6225 7830 2828 -1442 -5222 -9297 1767 3709 3841 -1578 288 -8974 -7920 4101 6159 5197 -1809 -8688 8374 -1243 2635 -9734 3932 -9683 -7794 842 -2866 -7685 -8249 -9837 -6646 -8754 5881 -8829 9438 -5942 -6913 6808 -1053 -6559 7242 3096 5928 8536 4091 6982 -5675 9498 8837 -4857 6495 -8955 -1334 -9481 2294 3871 -8414 6575 2109 -5143 -6228 5502 1162 -1388 -9460 -8887 -1431 8457 7903 4425 7527 -859 1310 3996 9244 7878 -8022 6741 -6732 8887 -6661 -4465 -2643 9566 7508 356 7364 -8879 -5696 -372 -5308 1147 9029 7357 -1021 -907 4103 6315 -6149 5031 7525 8009 -3225 1580 -9182 -5601 3606 -9178 -2502 1488 -710 -6130 3095 1625 9706 252 -9245 -6661 9302 -7714 -8770 4082 6040 8922 8780 -3561 8527 -5298 -9082 7938 -4569 8673 -9156 9532 7771 8102 5349 2134 -490 -2559 -535 -8615 -2734 -9103 4478 3327 7543 4144 5440 6916 9182 9436 -7141 1224 6097 3921 8860 -1226 4468 762 -616 -876 -2709 2610 -9171 1182 -4400 -1464 -8387 9360 2980 -3233 1126 9940 -9509 -7499 -6974 -6448 -6286 5455 1561 -7103 6327 -7191 5812 -2111 2014 -1257 -3997 1230 -3564 -5588 -4862 -4638 7719 -2328 4078 301 -2662 -3162 8896 -7445 -1604 -6273 289 2539 4206 5787 6093 8601 8844 -9206 -701 -625 4817 -2700 -1870 -9273 -6392 -2048 -8432 2898 -7025$in$, $ex$false$ex$),
    ('01H100000000000000025E0001', $sl$linked-list-cycle$sl$, 'edge', 1, $in$0 -1$in$, $ex$false$ex$),
    ('01H100000000000000025E0002', $sl$linked-list-cycle$sl$, 'edge', 2, $in$1 -1
42$in$, $ex$false$ex$),
    ('01H100000000000000025E0003', $sl$linked-list-cycle$sl$, 'edge', 3, $in$1 0
42$in$, $ex$true$ex$),
    ('01H100000000000000026S0001', $sl$linked-list-cycle-ii$sl$, 'sample', 1, $in$4 1
3 2 0 -4$in$, $ex$1$ex$),
    ('01H100000000000000026S0002', $sl$linked-list-cycle-ii$sl$, 'sample', 2, $in$2 0
1 2$in$, $ex$0$ex$),
    ('01H100000000000000026H0001', $sl$linked-list-cycle-ii$sl$, 'hidden', 1, $in$4 -1
1 2 3 4$in$, $ex$-1$ex$),
    ('01H100000000000000026H0002', $sl$linked-list-cycle-ii$sl$, 'hidden', 2, $in$5 2
5 5 5 5 5$in$, $ex$2$ex$),
    ('01H100000000000000026H0003', $sl$linked-list-cycle-ii$sl$, 'hidden', 3, $in$6 5
10 20 30 40 50 60$in$, $ex$5$ex$),
    ('01H100000000000000026H0004', $sl$linked-list-cycle-ii$sl$, 'hidden', 4, $in$150 37
-3357 -3278 4170 9685 7826 -8141 -5810 5638 -8633 6473 -4377 4077 -2056 3406 -3383 -9057 -2717 -5275 -5760 -2906 9577 5832 2736 1936 -2017 9141 -8992 -9005 -384 7809 7586 -5926 6695 -8564 -9749 5215 9665 8386 276 459 3875 4156 -3423 -8159 -1791 -3533 2593 4026 9894 6984 -4889 -8070 -6743 -7546 -5877 7856 7978 -8534 -8460 3328 -2856 2123 9535 -7032 7815 708 -6587 3344 -8525 3778 4987 9055 -7548 -8673 1543 -6846 -2147 -7322 -5617 -941 1400 9825 4295 1391 7079 5390 9760 2781 -8942 -8556 -5022 8598 -9733 7129 -6346 5614 -8910 9071 -4003 -8884 -9373 4077 -8405 -426 4027 -4630 -7903 -441 -4466 -6775 -7814 9946 -8918 -9328 3870 7878 -9255 -934 6075 539 7921 2949 -9051 -6703 -6368 -3221 4406 -2206 31 -2321 -5233 9522 6389 2643 3167 364 -7330 6879 -7837 -4941 -8554 -9224 -5287 3011 -2059 598 -7796 -3433 -788 611$in$, $ex$37$ex$),
    ('01H100000000000000026H0005', $sl$linked-list-cycle-ii$sl$, 'hidden', 5, $in$200 -1
4266 5411 -2845 6365 -2153 -9780 7200 -6715 -6605 -9239 -3019 -3058 -6737 -5323 8196 -5599 -8762 7740 -4587 -4624 7159 -8188 -8259 2718 5878 7596 -6198 3666 -3254 1216 -4503 -2442 -8058 7944 -9490 -36 -1434 3668 -3602 7162 4340 9131 6141 625 -1611 -980 -432 9016 5494 -8391 -1423 3255 -8137 -8228 9748 80 -3904 9620 -282 -2386 -2798 8620 -1746 6521 3733 9870 -9079 9923 491 -3129 5334 -280 -6898 -9564 6889 -6739 -9965 -8023 9530 9199 -7635 -5588 2416 -7256 1595 -6124 5851 2969 6227 -3772 3681 -1748 9579 -1440 -6704 6123 -7747 2091 5303 -2735 -1269 -5340 -6423 -141 8065 -2786 8530 1514 -5535 6299 -8408 9293 5310 -6480 4646 5808 -231 -2692 4580 4484 5784 -3234 -4674 -7415 -942 -7493 9629 -2370 8668 -3617 -8944 -6524 -1164 -1942 8695 5065 -6112 -4187 1551 8881 3518 4432 3860 6662 -3552 -973 -2901 -6707 -5696 8079 3022 -234 5994 -7807 4760 7402 6490 -8922 -82 -5212 1970 6272 6656 1788 8792 1617 8537 -9471 1082 3605 -9110 -9628 1890 -4753 1412 2021 -2103 9358 -5431 6807 -8068 9213 6707 1597 3468 8210 -7440 -5312 -9516 -2352 7053 9990 5422 6168 -4764 -5321 9101 7533 -6545 2320$in$, $ex$-1$ex$),
    ('01H100000000000000026E0001', $sl$linked-list-cycle-ii$sl$, 'edge', 1, $in$0 -1$in$, $ex$-1$ex$),
    ('01H100000000000000026E0002', $sl$linked-list-cycle-ii$sl$, 'edge', 2, $in$1 -1
99$in$, $ex$-1$ex$),
    ('01H100000000000000026E0003', $sl$linked-list-cycle-ii$sl$, 'edge', 3, $in$1 0
99$in$, $ex$0$ex$),
    ('01H100000000000000027S0001', $sl$merge-two-sorted-lists$sl$, 'sample', 1, $in$3
1 2 4
3
1 3 4$in$, $ex$1 1 2 3 4 4$ex$),
    ('01H100000000000000027S0002', $sl$merge-two-sorted-lists$sl$, 'sample', 2, $in$0
0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000027H0001', $sl$merge-two-sorted-lists$sl$, 'hidden', 1, $in$4
-10 -3 0 5
5
-8 -3 2 10 12$in$, $ex$-10 -8 -3 -3 0 2 5 10 12$ex$),
    ('01H100000000000000027H0002', $sl$merge-two-sorted-lists$sl$, 'hidden', 2, $in$3
1 2 3
3
4 5 6$in$, $ex$1 2 3 4 5 6$ex$),
    ('01H100000000000000027H0003', $sl$merge-two-sorted-lists$sl$, 'hidden', 3, $in$3
5 5 5
2
5 5$in$, $ex$5 5 5 5 5$ex$),
    ('01H100000000000000027H0004', $sl$merge-two-sorted-lists$sl$, 'hidden', 4, $in$80
-976 -924 -896 -893 -867 -854 -849 -839 -827 -798 -719 -712 -690 -652 -625 -598 -535 -509 -493 -483 -482 -479 -458 -433 -415 -382 -318 -309 -284 -238 -198 -175 -145 -130 -100 -59 -21 -18 5 73 86 105 106 173 249 250 254 305 316 328 331 339 346 392 436 442 449 494 515 534 539 586 588 629 668 668 671 682 688 708 717 730 863 866 879 907 925 960 995 998
120
-993 -993 -975 -971 -970 -954 -935 -914 -883 -883 -875 -872 -872 -867 -840 -832 -813 -802 -766 -760 -753 -691 -679 -652 -646 -637 -630 -625 -612 -611 -608 -575 -557 -536 -490 -480 -457 -417 -417 -394 -386 -382 -370 -326 -315 -308 -297 -294 -291 -280 -278 -269 -261 -237 -220 -215 -195 -160 -149 -134 -104 -75 -65 -57 -51 -43 -22 -11 1 51 57 59 111 135 138 138 151 175 176 199 213 257 271 302 331 403 412 424 432 505 508 519 527 528 564 565 583 596 600 630 632 670 692 701 716 728 744 751 786 799 802 811 822 832 834 857 964 982 983 997$in$, $ex$-993 -993 -976 -975 -971 -970 -954 -935 -924 -914 -896 -893 -883 -883 -875 -872 -872 -867 -867 -854 -849 -840 -839 -832 -827 -813 -802 -798 -766 -760 -753 -719 -712 -691 -690 -679 -652 -652 -646 -637 -630 -625 -625 -612 -611 -608 -598 -575 -557 -536 -535 -509 -493 -490 -483 -482 -480 -479 -458 -457 -433 -417 -417 -415 -394 -386 -382 -382 -370 -326 -318 -315 -309 -308 -297 -294 -291 -284 -280 -278 -269 -261 -238 -237 -220 -215 -198 -195 -175 -160 -149 -145 -134 -130 -104 -100 -75 -65 -59 -57 -51 -43 -22 -21 -18 -11 1 5 51 57 59 73 86 105 106 111 135 138 138 151 173 175 176 199 213 249 250 254 257 271 302 305 316 328 331 331 339 346 392 403 412 424 432 436 442 449 494 505 508 515 519 527 528 534 539 564 565 583 586 588 596 600 629 630 632 668 668 670 671 682 688 692 701 708 716 717 728 730 744 751 786 799 802 811 822 832 834 857 863 866 879 907 925 960 964 982 983 995 997 998$ex$),
    ('01H100000000000000027H0005', $sl$merge-two-sorted-lists$sl$, 'hidden', 5, $in$300
-99233 -97790 -97266 -96124 -94991 -94679 -94198 -93905 -93578 -92593 -92551 -92039 -89306 -89214 -88553 -88216 -87701 -87427 -86753 -86707 -85397 -85120 -84784 -83384 -82920 -82652 -81624 -81409 -80721 -79219 -77673 -77630 -77238 -75434 -75431 -75292 -74930 -74066 -73457 -73136 -72876 -72845 -71670 -71293 -71088 -70950 -67706 -67641 -67575 -67466 -67233 -66921 -65891 -64801 -64470 -64026 -63379 -62759 -60649 -60618 -60589 -60352 -60051 -58007 -57713 -57588 -56767 -56654 -56505 -54397 -53750 -53217 -53040 -52890 -51771 -50875 -50693 -50675 -49987 -49471 -47539 -47457 -46871 -46663 -46495 -45346 -43942 -41990 -41837 -41564 -40545 -40324 -39061 -38991 -37076 -36913 -36764 -36008 -35993 -35946 -35840 -33313 -32789 -32165 -32129 -31358 -31129 -30160 -29734 -28095 -26518 -26501 -26409 -26254 -25859 -25197 -22812 -22597 -21930 -21094 -20313 -19739 -19483 -19184 -18136 -16663 -15629 -13869 -13571 -13061 -13004 -12953 -12593 -12352 -11908 -11794 -11504 -11380 -11028 -10580 -9408 -8465 -8351 -5200 -4148 -3405 -2391 -2095 -1852 -385 231 933 2093 2733 2826 5014 5704 7565 9810 10140 11562 12703 12973 13534 13698 14008 14039 14222 14600 16303 16358 16398 17006 17378 19684 20795 21007 21207 21915 22536 23039 23338 25183 26405 27416 27545 27824 28085 28406 28696 28706 29082 29422 29542 31040 31588 31719 32512 33470 33533 36310 36594 36609 37987 38482 38774 39618 39969 39984 40232 40236 40320 41509 41649 41651 42736 43080 43192 44515 45780 46073 46388 46849 48481 49046 50359 52109 52603 53727 54221 54966 55942 55961 56646 56858 57779 58547 58557 59392 59406 60288 60964 61207 61368 62402 63185 65291 65664 66424 67316 67516 68436 68988 69008 69207 69354 69970 70443 71438 72517 72675 72755 75717 76219 76225 79615 80078 81341 81341 82419 82489 82727 83302 83952 85822 86025 87537 88264 88399 89169 89192 90418 91163 91405 91785 92184 92394 93125 93481 93602 94564 94599 94850 94867 95452 96159 97504 97841 98576 99983
250
-99568 -99040 -98342 -97474 -96920 -95947 -95293 -94422 -94378 -91333 -91318 -90591 -88645 -88248 -87043 -86548 -86463 -85230 -84965 -84838 -84232 -82927 -82846 -82185 -81459 -79397 -78657 -76729 -74983 -74934 -74250 -72359 -71019 -70815 -70783 -69903 -69169 -69018 -68835 -67828 -66479 -66045 -64395 -62134 -62012 -61915 -58222 -58144 -56756 -55561 -55398 -52147 -50766 -49567 -49396 -49186 -48558 -45874 -45337 -45092 -43335 -43019 -42298 -42198 -39284 -38929 -38528 -36304 -35981 -35904 -34761 -33940 -33712 -32041 -31332 -29355 -27902 -26488 -26380 -25486 -24702 -22246 -21674 -19706 -19537 -19086 -15775 -15122 -14367 -14079 -13130 -12630 -9056 -7721 -4060 -3999 -1400 -1262 -850 -378 31 488 532 1923 2221 2852 3957 5307 6759 7295 7638 8705 9494 9778 10233 10324 10681 10683 11258 11348 14521 14838 15742 16178 16602 17361 17881 19019 19660 20205 21287 21440 22191 22645 24006 24218 24947 26245 26800 26974 27605 27713 27783 27937 28629 28633 28703 28875 28996 29305 29314 29819 30080 30553 30660 31307 31384 31781 33473 33850 35453 35717 35802 39259 39966 40462 41016 41666 42236 42911 43727 44144 44312 44491 45178 45458 45954 46072 47309 47344 47351 47843 48128 48905 53254 54049 54531 56506 56849 57518 57535 59265 62910 62978 63544 63695 64714 66633 66691 67645 71564 73191 73747 73752 74078 75055 75342 75589 75879 76005 76012 76064 76837 77002 77591 77693 77713 78169 79191 79721 81385 82125 82141 82168 82901 83832 84124 84739 85361 85942 86357 86730 87153 88280 88650 89151 90169 90859 91918 92229 92427 92861 93271 94798 95866 96301 97406 98384 98444 98561$in$, $ex$-99568 -99233 -99040 -98342 -97790 -97474 -97266 -96920 -96124 -95947 -95293 -94991 -94679 -94422 -94378 -94198 -93905 -93578 -92593 -92551 -92039 -91333 -91318 -90591 -89306 -89214 -88645 -88553 -88248 -88216 -87701 -87427 -87043 -86753 -86707 -86548 -86463 -85397 -85230 -85120 -84965 -84838 -84784 -84232 -83384 -82927 -82920 -82846 -82652 -82185 -81624 -81459 -81409 -80721 -79397 -79219 -78657 -77673 -77630 -77238 -76729 -75434 -75431 -75292 -74983 -74934 -74930 -74250 -74066 -73457 -73136 -72876 -72845 -72359 -71670 -71293 -71088 -71019 -70950 -70815 -70783 -69903 -69169 -69018 -68835 -67828 -67706 -67641 -67575 -67466 -67233 -66921 -66479 -66045 -65891 -64801 -64470 -64395 -64026 -63379 -62759 -62134 -62012 -61915 -60649 -60618 -60589 -60352 -60051 -58222 -58144 -58007 -57713 -57588 -56767 -56756 -56654 -56505 -55561 -55398 -54397 -53750 -53217 -53040 -52890 -52147 -51771 -50875 -50766 -50693 -50675 -49987 -49567 -49471 -49396 -49186 -48558 -47539 -47457 -46871 -46663 -46495 -45874 -45346 -45337 -45092 -43942 -43335 -43019 -42298 -42198 -41990 -41837 -41564 -40545 -40324 -39284 -39061 -38991 -38929 -38528 -37076 -36913 -36764 -36304 -36008 -35993 -35981 -35946 -35904 -35840 -34761 -33940 -33712 -33313 -32789 -32165 -32129 -32041 -31358 -31332 -31129 -30160 -29734 -29355 -28095 -27902 -26518 -26501 -26488 -26409 -26380 -26254 -25859 -25486 -25197 -24702 -22812 -22597 -22246 -21930 -21674 -21094 -20313 -19739 -19706 -19537 -19483 -19184 -19086 -18136 -16663 -15775 -15629 -15122 -14367 -14079 -13869 -13571 -13130 -13061 -13004 -12953 -12630 -12593 -12352 -11908 -11794 -11504 -11380 -11028 -10580 -9408 -9056 -8465 -8351 -7721 -5200 -4148 -4060 -3999 -3405 -2391 -2095 -1852 -1400 -1262 -850 -385 -378 31 231 488 532 933 1923 2093 2221 2733 2826 2852 3957 5014 5307 5704 6759 7295 7565 7638 8705 9494 9778 9810 10140 10233 10324 10681 10683 11258 11348 11562 12703 12973 13534 13698 14008 14039 14222 14521 14600 14838 15742 16178 16303 16358 16398 16602 17006 17361 17378 17881 19019 19660 19684 20205 20795 21007 21207 21287 21440 21915 22191 22536 22645 23039 23338 24006 24218 24947 25183 26245 26405 26800 26974 27416 27545 27605 27713 27783 27824 27937 28085 28406 28629 28633 28696 28703 28706 28875 28996 29082 29305 29314 29422 29542 29819 30080 30553 30660 31040 31307 31384 31588 31719 31781 32512 33470 33473 33533 33850 35453 35717 35802 36310 36594 36609 37987 38482 38774 39259 39618 39966 39969 39984 40232 40236 40320 40462 41016 41509 41649 41651 41666 42236 42736 42911 43080 43192 43727 44144 44312 44491 44515 45178 45458 45780 45954 46072 46073 46388 46849 47309 47344 47351 47843 48128 48481 48905 49046 50359 52109 52603 53254 53727 54049 54221 54531 54966 55942 55961 56506 56646 56849 56858 57518 57535 57779 58547 58557 59265 59392 59406 60288 60964 61207 61368 62402 62910 62978 63185 63544 63695 64714 65291 65664 66424 66633 66691 67316 67516 67645 68436 68988 69008 69207 69354 69970 70443 71438 71564 72517 72675 72755 73191 73747 73752 74078 75055 75342 75589 75717 75879 76005 76012 76064 76219 76225 76837 77002 77591 77693 77713 78169 79191 79615 79721 80078 81341 81341 81385 82125 82141 82168 82419 82489 82727 82901 83302 83832 83952 84124 84739 85361 85822 85942 86025 86357 86730 87153 87537 88264 88280 88399 88650 89151 89169 89192 90169 90418 90859 91163 91405 91785 91918 92184 92229 92394 92427 92861 93125 93271 93481 93602 94564 94599 94798 94850 94867 95452 95866 96159 96301 97406 97504 97841 98384 98444 98561 98576 99983$ex$),
    ('01H100000000000000027E0001', $sl$merge-two-sorted-lists$sl$, 'edge', 1, $in$0
1
0$in$, $ex$0$ex$),
    ('01H100000000000000027E0002', $sl$merge-two-sorted-lists$sl$, 'edge', 2, $in$3
-5 0 5
0$in$, $ex$-5 0 5$ex$),
    ('01H100000000000000027E0003', $sl$merge-two-sorted-lists$sl$, 'edge', 3, $in$1
-1000000000
1
1000000000$in$, $ex$-1000000000 1000000000$ex$),
    ('01H100000000000000028S0001', $sl$add-two-numbers$sl$, 'sample', 1, $in$3
2 4 3
3
5 6 4$in$, $ex$7 0 8$ex$),
    ('01H100000000000000028S0002', $sl$add-two-numbers$sl$, 'sample', 2, $in$7
9 9 9 9 9 9 9
4
9 9 9 9$in$, $ex$8 9 9 9 0 0 0 1$ex$),
    ('01H100000000000000028H0001', $sl$add-two-numbers$sl$, 'hidden', 1, $in$3
1 2 3
3
4 5 6$in$, $ex$5 7 9$ex$),
    ('01H100000000000000028H0002', $sl$add-two-numbers$sl$, 'hidden', 2, $in$1
0
3
7 8 9$in$, $ex$7 8 9$ex$),
    ('01H100000000000000028H0003', $sl$add-two-numbers$sl$, 'hidden', 3, $in$4
5 6 4 9
3
5 3 5$in$, $ex$0 0 0 0 1$ex$),
    ('01H100000000000000028H0004', $sl$add-two-numbers$sl$, 'hidden', 4, $in$50
1 2 8 9 2 3 2 7 6 3 3 2 6 2 2 9 3 3 0 6 3 1 1 6 5 2 2 8 8 4 9 3 7 2 3 0 4 4 1 8 8 4 1 9 6 2 3 5 1 1
50
6 7 5 2 6 4 6 8 2 3 2 4 9 3 8 6 0 3 3 0 5 5 6 1 7 2 7 8 3 8 7 9 6 2 6 3 7 4 7 3 3 0 0 6 6 8 4 7 2 9$in$, $ex$7 9 3 2 9 7 8 5 9 6 5 6 5 6 0 6 4 6 3 6 8 6 7 7 2 5 9 6 2 3 7 3 4 5 9 3 1 9 8 1 2 5 1 5 3 1 8 2 4 0 1$ex$),
    ('01H100000000000000028H0005', $sl$add-two-numbers$sl$, 'hidden', 5, $in$80
9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9 9
1
1$in$, $ex$0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1$ex$),
    ('01H100000000000000028E0001', $sl$add-two-numbers$sl$, 'edge', 1, $in$1
0
1
0$in$, $ex$0$ex$),
    ('01H100000000000000028E0002', $sl$add-two-numbers$sl$, 'edge', 2, $in$3
9 9 9
1
1$in$, $ex$0 0 0 1$ex$),
    ('01H100000000000000028E0003', $sl$add-two-numbers$sl$, 'edge', 3, $in$1
5
1
5$in$, $ex$0 1$ex$),
    ('01H100000000000000029S0001', $sl$remove-nth-node-from-end-of-list$sl$, 'sample', 1, $in$5 2
1 2 3 4 5$in$, $ex$1 2 3 5$ex$),
    ('01H100000000000000029S0002', $sl$remove-nth-node-from-end-of-list$sl$, 'sample', 2, $in$1 1
1$in$, $ex$EMPTY$ex$),
    ('01H100000000000000029H0001', $sl$remove-nth-node-from-end-of-list$sl$, 'hidden', 1, $in$4 4
10 20 30 40$in$, $ex$20 30 40$ex$),
    ('01H100000000000000029H0002', $sl$remove-nth-node-from-end-of-list$sl$, 'hidden', 2, $in$4 1
10 20 30 40$in$, $ex$10 20 30$ex$),
    ('01H100000000000000029H0003', $sl$remove-nth-node-from-end-of-list$sl$, 'hidden', 3, $in$5 3
-5 0 5 0 -5$in$, $ex$-5 0 0 -5$ex$),
    ('01H100000000000000029H0004', $sl$remove-nth-node-from-end-of-list$sl$, 'hidden', 4, $in$100 57
122 -845 -292 225 730 240 -409 -823 45 899 -296 -196 -150 -962 994 -934 -788 735 -90 335 -540 644 -285 -825 19 -326 878 244 110 -141 712 495 -592 -85 -651 -551 -112 605 -165 380 623 400 152 72 -598 113 380 -135 -389 -431 48 536 -550 676 -159 963 609 -33 56 -706 540 -372 549 -388 202 449 321 -35 -187 681 265 737 591 833 -797 497 920 822 -248 756 -716 -460 -693 410 -303 642 -859 130 -186 -666 -150 280 342 -128 -45 -424 915 264 350 -682$in$, $ex$122 -845 -292 225 730 240 -409 -823 45 899 -296 -196 -150 -962 994 -934 -788 735 -90 335 -540 644 -285 -825 19 -326 878 244 110 -141 712 495 -592 -85 -651 -551 -112 605 -165 380 623 400 152 -598 113 380 -135 -389 -431 48 536 -550 676 -159 963 609 -33 56 -706 540 -372 549 -388 202 449 321 -35 -187 681 265 737 591 833 -797 497 920 822 -248 756 -716 -460 -693 410 -303 642 -859 130 -186 -666 -150 280 342 -128 -45 -424 915 264 350 -682$ex$),
    ('01H100000000000000029H0005', $sl$remove-nth-node-from-end-of-list$sl$, 'hidden', 5, $in$300 1
-15847 95423 83251 66468 92503 91581 76774 -46204 76065 -27030 -96012 97930 -94266 4470 8619 43797 -64375 14408 -60476 -23921 -97514 -87334 89924 -89656 99172 69349 -19299 -68408 -98061 64595 35862 -84657 -89893 34956 -97809 -60333 -54293 87644 17729 -3113 -39549 -82755 -92744 91557 -49487 -32594 31039 -94148 -66741 -48892 -70441 94469 -56626 -91170 69795 -821 -41451 -47110 -46693 66196 39533 -36138 -12597 -40506 99726 -99714 62834 -69778 84782 50206 -33843 -17464 -39366 79625 8734 -85458 -15566 8019 -22846 50898 -57189 -24473 6829 76602 -69548 13995 -86206 -829 7666 31062 -92901 72534 -14820 2073 -64126 -60569 -55341 -9713 62777 23434 5851 69356 34633 -77422 -14829 -47991 24465 -88324 16113 -41763 54288 -38644 16826 -54479 69940 34367 71019 -10919 -56164 -53892 -91780 67313 19475 -86123 65325 43848 90404 21554 81267 -18199 -85748 -72163 -20860 -39097 -16048 -42606 -69302 -49992 84155 57902 -56847 88182 -47080 -71914 -34350 -16662 -5315 -97690 -60808 -3052 -50502 -40011 13461 -42310 67098 -34464 -34002 41986 -11901 -16215 2659 21004 -21699 -45063 72771 -70150 92574 -57455 99518 53629 47472 -80916 71924 -32715 -80894 -72897 99343 -41723 -46459 -66358 -89307 -27824 96736 -3804 72665 -16443 92739 -82279 -24867 66030 -72109 67450 85562 -11188 92637 94705 10558 -4204 -67663 71555 79471 -3841 -24381 -67523 62206 82604 40897 -9189 -65435 38289 84249 -54137 33598 -95903 15740 -38722 -17008 -44385 14330 85085 -45115 -44358 4993 16699 -1108 39646 34650 61563 -84298 -47190 -35868 19008 87217 -6501 -16819 32999 -22286 39229 45916 -43138 -33360 32085 93977 -39177 -39886 88336 -45014 -36311 -35191 64452 -46133 24107 68849 -20144 -88917 76908 -72079 11351 -62289 -97238 -28953 93975 51727 84188 58648 68527 -11118 4060 58244 51658 -19142 -81994 -34809 -76237 77458 -89566 -70839 63296 -21578 -53394 -55007 -141 77304 -16967 -60272 42165 20840 -57664 -70462 -3781 -59531 -93784 -88874 33483 5761 -57253 8017 -99384 -76667 33815$in$, $ex$-15847 95423 83251 66468 92503 91581 76774 -46204 76065 -27030 -96012 97930 -94266 4470 8619 43797 -64375 14408 -60476 -23921 -97514 -87334 89924 -89656 99172 69349 -19299 -68408 -98061 64595 35862 -84657 -89893 34956 -97809 -60333 -54293 87644 17729 -3113 -39549 -82755 -92744 91557 -49487 -32594 31039 -94148 -66741 -48892 -70441 94469 -56626 -91170 69795 -821 -41451 -47110 -46693 66196 39533 -36138 -12597 -40506 99726 -99714 62834 -69778 84782 50206 -33843 -17464 -39366 79625 8734 -85458 -15566 8019 -22846 50898 -57189 -24473 6829 76602 -69548 13995 -86206 -829 7666 31062 -92901 72534 -14820 2073 -64126 -60569 -55341 -9713 62777 23434 5851 69356 34633 -77422 -14829 -47991 24465 -88324 16113 -41763 54288 -38644 16826 -54479 69940 34367 71019 -10919 -56164 -53892 -91780 67313 19475 -86123 65325 43848 90404 21554 81267 -18199 -85748 -72163 -20860 -39097 -16048 -42606 -69302 -49992 84155 57902 -56847 88182 -47080 -71914 -34350 -16662 -5315 -97690 -60808 -3052 -50502 -40011 13461 -42310 67098 -34464 -34002 41986 -11901 -16215 2659 21004 -21699 -45063 72771 -70150 92574 -57455 99518 53629 47472 -80916 71924 -32715 -80894 -72897 99343 -41723 -46459 -66358 -89307 -27824 96736 -3804 72665 -16443 92739 -82279 -24867 66030 -72109 67450 85562 -11188 92637 94705 10558 -4204 -67663 71555 79471 -3841 -24381 -67523 62206 82604 40897 -9189 -65435 38289 84249 -54137 33598 -95903 15740 -38722 -17008 -44385 14330 85085 -45115 -44358 4993 16699 -1108 39646 34650 61563 -84298 -47190 -35868 19008 87217 -6501 -16819 32999 -22286 39229 45916 -43138 -33360 32085 93977 -39177 -39886 88336 -45014 -36311 -35191 64452 -46133 24107 68849 -20144 -88917 76908 -72079 11351 -62289 -97238 -28953 93975 51727 84188 58648 68527 -11118 4060 58244 51658 -19142 -81994 -34809 -76237 77458 -89566 -70839 63296 -21578 -53394 -55007 -141 77304 -16967 -60272 42165 20840 -57664 -70462 -3781 -59531 -93784 -88874 33483 5761 -57253 8017 -99384 -76667$ex$),
    ('01H100000000000000029E0001', $sl$remove-nth-node-from-end-of-list$sl$, 'edge', 1, $in$2 1
1 2$in$, $ex$1$ex$),
    ('01H100000000000000029E0002', $sl$remove-nth-node-from-end-of-list$sl$, 'edge', 2, $in$2 2
1 2$in$, $ex$2$ex$),
    ('01H100000000000000029E0003', $sl$remove-nth-node-from-end-of-list$sl$, 'edge', 3, $in$3 3
-1000000000 0 1000000000$in$, $ex$0 1000000000$ex$),
    ('01H100000000000000030S0001', $sl$swap-nodes-in-pairs$sl$, 'sample', 1, $in$4
1 2 3 4$in$, $ex$2 1 4 3$ex$),
    ('01H100000000000000030S0002', $sl$swap-nodes-in-pairs$sl$, 'sample', 2, $in$3
1 2 3$in$, $ex$2 1 3$ex$),
    ('01H100000000000000030H0001', $sl$swap-nodes-in-pairs$sl$, 'hidden', 1, $in$6
5 1 4 2 8 3$in$, $ex$1 5 2 4 3 8$ex$),
    ('01H100000000000000030H0002', $sl$swap-nodes-in-pairs$sl$, 'hidden', 2, $in$5
-3 0 -3 7 9$in$, $ex$0 -3 7 -3 9$ex$),
    ('01H100000000000000030H0003', $sl$swap-nodes-in-pairs$sl$, 'hidden', 3, $in$15
1 2 3 4 5 6 7 8 9 10 11 12 13 14 15$in$, $ex$2 1 4 3 6 5 8 7 10 9 12 11 14 13 15$ex$),
    ('01H100000000000000030H0004', $sl$swap-nodes-in-pairs$sl$, 'hidden', 4, $in$100
104 654 -408 251 -939 273 338 693 -570 1000 -474 -901 -187 -230 313 -726 -834 -55 -985 69 909 -504 -948 -852 -673 860 724 671 227 87 878 -178 991 703 340 -287 96 806 -862 -178 -952 -491 649 152 376 -427 562 -122 158 -805 380 -430 308 151 833 986 -772 256 12 912 -367 -736 698 -368 796 -362 -484 38 -836 -717 -502 432 -356 -758 576 -942 -161 876 535 35 -384 -634 72 316 -619 -34 321 -322 50 -76 766 345 942 -320 64 -309 -861 -959 919 343$in$, $ex$654 104 251 -408 273 -939 693 338 1000 -570 -901 -474 -230 -187 -726 313 -55 -834 69 -985 -504 909 -852 -948 860 -673 671 724 87 227 -178 878 703 991 -287 340 806 96 -178 -862 -491 -952 152 649 -427 376 -122 562 -805 158 -430 380 151 308 986 833 256 -772 912 12 -736 -367 -368 698 -362 796 38 -484 -717 -836 432 -502 -758 -356 -942 576 876 -161 35 535 -634 -384 316 72 -34 -619 -322 321 -76 50 345 766 -320 942 -309 64 -959 -861 343 919$ex$),
    ('01H100000000000000030H0005', $sl$swap-nodes-in-pairs$sl$, 'hidden', 5, $in$101
981481 -784576 -5418 841528 18483 -451520 955667 4229 -468019 217600 -463971 875610 458002 840390 415531 -643522 438771 -611562 736465 -607953 74620 -402684 -118895 395490 -527078 960297 -552604 222 -224362 960445 -94581 884259 551147 708923 300298 -372020 71087 -202750 387202 311657 927739 -198303 -367894 672068 703098 350171 743065 456929 -11487 -217297 -349181 86109 -709224 512556 -667275 -379372 108913 961190 -327265 -957091 445517 -604034 -749310 619741 -298270 179146 -931424 219610 159304 929926 -467672 776151 -178423 521386 651564 725446 332534 115045 -922466 475662 -71491 380118 -985935 -697637 726361 247877 41210 283168 783440 -217911 -444999 -81320 726098 83544 -709355 -720347 819114 928108 -182755 106109 -846377$in$, $ex$-784576 981481 841528 -5418 -451520 18483 4229 955667 217600 -468019 875610 -463971 840390 458002 -643522 415531 -611562 438771 -607953 736465 -402684 74620 395490 -118895 960297 -527078 222 -552604 960445 -224362 884259 -94581 708923 551147 -372020 300298 -202750 71087 311657 387202 -198303 927739 672068 -367894 350171 703098 456929 743065 -217297 -11487 86109 -349181 512556 -709224 -379372 -667275 961190 108913 -957091 -327265 -604034 445517 619741 -749310 179146 -298270 219610 -931424 929926 159304 776151 -467672 521386 -178423 725446 651564 115045 332534 475662 -922466 380118 -71491 -697637 -985935 247877 726361 283168 41210 -217911 783440 -81320 -444999 83544 726098 -720347 -709355 928108 819114 106109 -182755 -846377$ex$),
    ('01H100000000000000030E0001', $sl$swap-nodes-in-pairs$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000030E0002', $sl$swap-nodes-in-pairs$sl$, 'edge', 2, $in$1
1$in$, $ex$1$ex$),
    ('01H100000000000000030E0003', $sl$swap-nodes-in-pairs$sl$, 'edge', 3, $in$2
10 -10$in$, $ex$-10 10$ex$),
    ('01H100000000000000031S0001', $sl$reverse-nodes-in-k-group$sl$, 'sample', 1, $in$5 2
1 2 3 4 5$in$, $ex$2 1 4 3 5$ex$),
    ('01H100000000000000031S0002', $sl$reverse-nodes-in-k-group$sl$, 'sample', 2, $in$5 3
1 2 3 4 5$in$, $ex$3 2 1 4 5$ex$),
    ('01H100000000000000031H0001', $sl$reverse-nodes-in-k-group$sl$, 'hidden', 1, $in$6 2
10 20 30 40 50 60$in$, $ex$20 10 40 30 60 50$ex$),
    ('01H100000000000000031H0002', $sl$reverse-nodes-in-k-group$sl$, 'hidden', 2, $in$7 3
-5 0 5 -10 10 100 -100$in$, $ex$5 0 -5 100 10 -10 -100$ex$),
    ('01H100000000000000031H0003', $sl$reverse-nodes-in-k-group$sl$, 'hidden', 3, $in$8 4
1 1 2 2 3 3 4 4$in$, $ex$2 2 1 1 4 4 3 3$ex$),
    ('01H100000000000000031H0004', $sl$reverse-nodes-in-k-group$sl$, 'hidden', 4, $in$10 3
9 8 7 6 5 4 3 2 1 0$in$, $ex$7 8 9 4 5 6 1 2 3 0$ex$),
    ('01H100000000000000031E0001', $sl$reverse-nodes-in-k-group$sl$, 'edge', 1, $in$0 2$in$, $ex$EMPTY$ex$),
    ('01H100000000000000031E0002', $sl$reverse-nodes-in-k-group$sl$, 'edge', 2, $in$5 1
1 2 3 4 5$in$, $ex$1 2 3 4 5$ex$),
    ('01H100000000000000031E0003', $sl$reverse-nodes-in-k-group$sl$, 'edge', 3, $in$4 4
7 8 9 10$in$, $ex$10 9 8 7$ex$),
    ('01H100000000000000031E0004', $sl$reverse-nodes-in-k-group$sl$, 'edge', 4, $in$3 5
10 20 30$in$, $ex$10 20 30$ex$),
    ('01H100000000000000032S0001', $sl$copy-list-with-random-pointer$sl$, 'sample', 1, $in$5
7 -1
13 0
11 4
10 2
1 0$in$, $ex$7 -1
13 0
11 4
10 2
1 0$ex$),
    ('01H100000000000000032S0002', $sl$copy-list-with-random-pointer$sl$, 'sample', 2, $in$2
1 1
2 1$in$, $ex$1 1
2 1$ex$),
    ('01H100000000000000032H0001', $sl$copy-list-with-random-pointer$sl$, 'hidden', 1, $in$3
3 -1
3 0
3 -1$in$, $ex$3 -1
3 0
3 -1$ex$),
    ('01H100000000000000032H0002', $sl$copy-list-with-random-pointer$sl$, 'hidden', 2, $in$4
-10 3
0 -1
25 0
100 1$in$, $ex$-10 3
0 -1
25 0
100 1$ex$),
    ('01H100000000000000032H0003', $sl$copy-list-with-random-pointer$sl$, 'hidden', 3, $in$6
1 5
2 4
3 3
4 2
5 1
6 0$in$, $ex$1 5
2 4
3 3
4 2
5 1
6 0$ex$),
    ('01H100000000000000032H0004', $sl$copy-list-with-random-pointer$sl$, 'hidden', 4, $in$5
10 -1
20 -1
30 -1
40 -1
50 -1$in$, $ex$10 -1
20 -1
30 -1
40 -1
50 -1$ex$),
    ('01H100000000000000032H0005', $sl$copy-list-with-random-pointer$sl$, 'hidden', 5, $in$5
5 0
5 0
5 0
5 0
5 0$in$, $ex$5 0
5 0
5 0
5 0
5 0$ex$),
    ('01H100000000000000032E0001', $sl$copy-list-with-random-pointer$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000032E0002', $sl$copy-list-with-random-pointer$sl$, 'edge', 2, $in$1
42 -1$in$, $ex$42 -1$ex$),
    ('01H100000000000000032E0003', $sl$copy-list-with-random-pointer$sl$, 'edge', 3, $in$1
-99 0$in$, $ex$-99 0$ex$),
    ('01H100000000000000033S0001', $sl$sort-list$sl$, 'sample', 1, $in$4
4 2 1 3$in$, $ex$1 2 3 4$ex$),
    ('01H100000000000000033S0002', $sl$sort-list$sl$, 'sample', 2, $in$5
-1 5 3 4 0$in$, $ex$-1 0 3 4 5$ex$),
    ('01H100000000000000033H0001', $sl$sort-list$sl$, 'hidden', 1, $in$8
10 -3 7 7 0 -100 42 3$in$, $ex$-100 -3 0 3 7 7 10 42$ex$),
    ('01H100000000000000033H0002', $sl$sort-list$sl$, 'hidden', 2, $in$7
7 6 5 4 3 2 1$in$, $ex$1 2 3 4 5 6 7$ex$),
    ('01H100000000000000033H0003', $sl$sort-list$sl$, 'hidden', 3, $in$6
1 2 3 4 5 6$in$, $ex$1 2 3 4 5 6$ex$),
    ('01H100000000000000033H0004', $sl$sort-list$sl$, 'hidden', 4, $in$9
1000000000 -1000000000 0 5 -5 1000000000 -1000000000 1 -1$in$, $ex$-1000000000 -1000000000 -5 -1 0 1 5 1000000000 1000000000$ex$),
    ('01H100000000000000033E0001', $sl$sort-list$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000033E0002', $sl$sort-list$sl$, 'edge', 2, $in$1
-42$in$, $ex$-42$ex$),
    ('01H100000000000000033E0003', $sl$sort-list$sl$, 'edge', 3, $in$5
0 0 0 0 0$in$, $ex$0 0 0 0 0$ex$),
    ('01H100000000000000033E0004', $sl$sort-list$sl$, 'edge', 4, $in$2
9 -9$in$, $ex$-9 9$ex$),
    ('01H100000000000000034S0001', $sl$merge-k-sorted-lists$sl$, 'sample', 1, $in$3
3 1 4 5
3 1 3 4
2 2 6$in$, $ex$1 1 2 3 4 4 5 6$ex$),
    ('01H100000000000000034S0002', $sl$merge-k-sorted-lists$sl$, 'sample', 2, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000034H0001', $sl$merge-k-sorted-lists$sl$, 'hidden', 1, $in$4
3 -10 -5 0
0
3 -7 3 10
3 0 0 1$in$, $ex$-10 -7 -5 0 0 0 1 3 10$ex$),
    ('01H100000000000000034H0002', $sl$merge-k-sorted-lists$sl$, 'hidden', 2, $in$3
3 1 2 3
3 4 5 6
3 7 8 9$in$, $ex$1 2 3 4 5 6 7 8 9$ex$),
    ('01H100000000000000034H0003', $sl$merge-k-sorted-lists$sl$, 'hidden', 3, $in$5
1 10
1 2
1 8
1 4
1 6$in$, $ex$2 4 6 8 10$ex$),
    ('01H100000000000000034H0004', $sl$merge-k-sorted-lists$sl$, 'hidden', 4, $in$3
3 -1000000000 0 1000000000
2 -500 500
2 -1000000000 1000000000$in$, $ex$-1000000000 -1000000000 -500 0 500 1000000000 1000000000$ex$),
    ('01H100000000000000034H0005', $sl$merge-k-sorted-lists$sl$, 'hidden', 5, $in$4
4 1 3 5 7
4 2 4 6 8
2 0 9
2 1 8$in$, $ex$0 1 1 2 3 4 5 6 7 8 8 9$ex$),
    ('01H100000000000000034E0001', $sl$merge-k-sorted-lists$sl$, 'edge', 1, $in$3
0
0
0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000034E0002', $sl$merge-k-sorted-lists$sl$, 'edge', 2, $in$1
5 -1000000000 -1 0 1 1000000000$in$, $ex$-1000000000 -1 0 1 1000000000$ex$),
    ('01H100000000000000034E0003', $sl$merge-k-sorted-lists$sl$, 'edge', 3, $in$2
0
1 42$in$, $ex$42$ex$),
    ('01H100000000000000035S0001', $sl$lru-cache$sl$, 'sample', 1, $in$2 9
PUT 1 1
PUT 2 2
GET 1
PUT 3 3
GET 2
PUT 4 4
GET 1
GET 3
GET 4$in$, $ex$1
-1
-1
3
4$ex$),
    ('01H100000000000000035S0002', $sl$lru-cache$sl$, 'sample', 2, $in$2 5
PUT 1 10
PUT 1 20
GET 1
PUT 2 30
GET 2$in$, $ex$20
30$ex$),
    ('01H100000000000000035H0001', $sl$lru-cache$sl$, 'hidden', 1, $in$2 7
PUT 1 1
PUT 2 2
PUT 1 10
PUT 3 3
GET 1
GET 2
GET 3$in$, $ex$10
-1
3$ex$),
    ('01H100000000000000035H0002', $sl$lru-cache$sl$, 'hidden', 2, $in$2 7
PUT 1 1
PUT 2 2
GET 99
GET 1
PUT 3 3
GET 2
GET 1$in$, $ex$-1
1
-1
1$ex$),
    ('01H100000000000000035H0003', $sl$lru-cache$sl$, 'hidden', 3, $in$3 13
PUT 1 100
PUT 2 200
PUT 3 300
GET 2
PUT 4 400
GET 1
GET 3
PUT 2 222
PUT 5 500
GET 3
GET 2
GET 4
GET 5$in$, $ex$200
-1
300
300
222
-1
500$ex$),
    ('01H100000000000000035H0004', $sl$lru-cache$sl$, 'hidden', 4, $in$2 6
PUT 0 0
PUT 1 10
GET 0
PUT 2 20
GET 1
GET 0$in$, $ex$0
-1
0$ex$),
    ('01H100000000000000035H0005', $sl$lru-cache$sl$, 'hidden', 5, $in$3 10
PUT 5 5
PUT 6 6
PUT 7 7
GET 5
PUT 5 55
PUT 8 8
GET 6
GET 7
GET 5
GET 8$in$, $ex$5
-1
7
55
8$ex$),
    ('01H100000000000000035E0001', $sl$lru-cache$sl$, 'edge', 1, $in$1 7
PUT 2 1
GET 2
PUT 3 2
GET 2
GET 3
PUT 3 9
GET 3$in$, $ex$1
-1
2
9$ex$),
    ('01H100000000000000035E0002', $sl$lru-cache$sl$, 'edge', 2, $in$2 4
PUT 1 1
PUT 2 2
PUT 3 3
PUT 1 4$in$, $ex$EMPTY$ex$),
    ('01H100000000000000035E0003', $sl$lru-cache$sl$, 'edge', 3, $in$4 3
GET 1
GET 2
GET 0$in$, $ex$-1
-1
-1$ex$),
    ('01H100000000000000036S0001', $sl$binary-tree-inorder-traversal$sl$, 'sample', 1, $in$4
1 null 2 3$in$, $ex$1 3 2$ex$),
    ('01H100000000000000036S0002', $sl$binary-tree-inorder-traversal$sl$, 'sample', 2, $in$7
1 2 3 4 5 null 6$in$, $ex$4 2 5 1 3 6$ex$),
    ('01H100000000000000036H0001', $sl$binary-tree-inorder-traversal$sl$, 'hidden', 1, $in$7
5 4 null 3 null 2 null$in$, $ex$2 3 4 5$ex$),
    ('01H100000000000000036H0002', $sl$binary-tree-inorder-traversal$sl$, 'hidden', 2, $in$7
1 null 2 null 3 null 4$in$, $ex$1 2 3 4$ex$),
    ('01H100000000000000036H0003', $sl$binary-tree-inorder-traversal$sl$, 'hidden', 3, $in$9
0 -10 10 null -5 5 null -1 1$in$, $ex$-10 -1 -5 1 0 5 10$ex$),
    ('01H100000000000000036H0004', $sl$binary-tree-inorder-traversal$sl$, 'hidden', 4, $in$9
10 20 null null 30 40 null null 50$in$, $ex$20 40 50 30 10$ex$),
    ('01H100000000000000036H0005', $sl$binary-tree-inorder-traversal$sl$, 'hidden', 5, $in$7
4 2 6 1 3 5 7$in$, $ex$1 2 3 4 5 6 7$ex$),
    ('01H100000000000000036E0001', $sl$binary-tree-inorder-traversal$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000036E0002', $sl$binary-tree-inorder-traversal$sl$, 'edge', 2, $in$1
-1000$in$, $ex$-1000$ex$),
    ('01H100000000000000036E0003', $sl$binary-tree-inorder-traversal$sl$, 'edge', 3, $in$3
1 null null$in$, $ex$1$ex$),
    ('01H100000000000000037S0001', $sl$maximum-depth-of-binary-tree$sl$, 'sample', 1, $in$7
3 9 20 null null 15 7$in$, $ex$3$ex$),
    ('01H100000000000000037S0002', $sl$maximum-depth-of-binary-tree$sl$, 'sample', 2, $in$3
1 null 2$in$, $ex$2$ex$),
    ('01H100000000000000037H0001', $sl$maximum-depth-of-binary-tree$sl$, 'hidden', 1, $in$15
1 2 3 4 5 6 7 8 9 10 11 12 13 14 15$in$, $ex$4$ex$),
    ('01H100000000000000037H0002', $sl$maximum-depth-of-binary-tree$sl$, 'hidden', 2, $in$9
1 2 null 3 null 4 null 5 null$in$, $ex$5$ex$),
    ('01H100000000000000037H0003', $sl$maximum-depth-of-binary-tree$sl$, 'hidden', 3, $in$9
1 2 3 null null null 4 null 5$in$, $ex$4$ex$),
    ('01H100000000000000037H0004', $sl$maximum-depth-of-binary-tree$sl$, 'hidden', 4, $in$9
10 20 null null 30 40 null null 50$in$, $ex$5$ex$),
    ('01H100000000000000037H0005', $sl$maximum-depth-of-binary-tree$sl$, 'hidden', 5, $in$5
-1 -2 -3 -4 -5$in$, $ex$3$ex$),
    ('01H100000000000000037E0001', $sl$maximum-depth-of-binary-tree$sl$, 'edge', 1, $in$0$in$, $ex$0$ex$),
    ('01H100000000000000037E0002', $sl$maximum-depth-of-binary-tree$sl$, 'edge', 2, $in$1
42$in$, $ex$1$ex$),
    ('01H100000000000000037E0003', $sl$maximum-depth-of-binary-tree$sl$, 'edge', 3, $in$3
7 null null$in$, $ex$1$ex$),
    ('01H100000000000000038S0001', $sl$invert-binary-tree$sl$, 'sample', 1, $in$7
4 2 7 1 3 6 9$in$, $ex$4 7 9 6 2 3 1
9 7 6 4 3 2 1$ex$),
    ('01H100000000000000038S0002', $sl$invert-binary-tree$sl$, 'sample', 2, $in$3
2 1 3$in$, $ex$2 3 1
3 2 1$ex$),
    ('01H100000000000000038H0001', $sl$invert-binary-tree$sl$, 'hidden', 1, $in$6
1 2 null 3 4 null$in$, $ex$1 2 4 3
1 4 2 3$ex$),
    ('01H100000000000000038H0002', $sl$invert-binary-tree$sl$, 'hidden', 2, $in$5
1 null 2 null 3$in$, $ex$1 2 3
3 2 1$ex$),
    ('01H100000000000000038H0003', $sl$invert-binary-tree$sl$, 'hidden', 3, $in$9
0 -5 5 null -2 3 8 null 1$in$, $ex$0 5 8 3 -5 -2 1
8 5 3 0 1 -2 -5$ex$),
    ('01H100000000000000038H0004', $sl$invert-binary-tree$sl$, 'hidden', 4, $in$11
10 5 15 2 7 null 20 null null 6 8$in$, $ex$10 15 20 5 7 8 6 2
20 15 10 8 7 6 5 2$ex$),
    ('01H100000000000000038H0005', $sl$invert-binary-tree$sl$, 'hidden', 5, $in$7
1 2 2 3 4 4 3$in$, $ex$1 2 3 4 2 4 3
3 2 4 1 4 2 3$ex$),
    ('01H100000000000000038E0001', $sl$invert-binary-tree$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000038E0002', $sl$invert-binary-tree$sl$, 'edge', 2, $in$1
99$in$, $ex$99
99$ex$),
    ('01H100000000000000038E0003', $sl$invert-binary-tree$sl$, 'edge', 3, $in$2
1 2$in$, $ex$1 2
1 2$ex$),
    ('01H100000000000000039S0001', $sl$symmetric-tree$sl$, 'sample', 1, $in$7
1 2 2 3 4 4 3$in$, $ex$true$ex$),
    ('01H100000000000000039S0002', $sl$symmetric-tree$sl$, 'sample', 2, $in$7
1 2 2 null 3 null 3$in$, $ex$false$ex$),
    ('01H100000000000000039H0001', $sl$symmetric-tree$sl$, 'hidden', 1, $in$7
1 2 2 3 null null 3$in$, $ex$true$ex$),
    ('01H100000000000000039H0002', $sl$symmetric-tree$sl$, 'hidden', 2, $in$7
1 2 2 3 4 4 5$in$, $ex$false$ex$),
    ('01H100000000000000039H0003', $sl$symmetric-tree$sl$, 'hidden', 3, $in$11
0 -1 -1 2 null null 2 3 4 4 3$in$, $ex$true$ex$),
    ('01H100000000000000039H0004', $sl$symmetric-tree$sl$, 'hidden', 4, $in$5
1 2 2 2 null$in$, $ex$false$ex$),
    ('01H100000000000000039H0005', $sl$symmetric-tree$sl$, 'hidden', 5, $in$7
-100 50 50 -10 20 20 -10$in$, $ex$true$ex$),
    ('01H100000000000000039E0001', $sl$symmetric-tree$sl$, 'edge', 1, $in$0$in$, $ex$true$ex$),
    ('01H100000000000000039E0002', $sl$symmetric-tree$sl$, 'edge', 2, $in$1
1$in$, $ex$true$ex$),
    ('01H100000000000000039E0003', $sl$symmetric-tree$sl$, 'edge', 3, $in$2
1 2$in$, $ex$false$ex$),
    ('01H100000000000000040S0001', $sl$diameter-of-binary-tree$sl$, 'sample', 1, $in$5
1 2 3 4 5$in$, $ex$3$ex$),
    ('01H100000000000000040S0002', $sl$diameter-of-binary-tree$sl$, 'sample', 2, $in$2
1 2$in$, $ex$1$ex$),
    ('01H100000000000000040H0001', $sl$diameter-of-binary-tree$sl$, 'hidden', 1, $in$11
1 2 null 3 4 5 null null 6 7 null$in$, $ex$5$ex$),
    ('01H100000000000000040H0002', $sl$diameter-of-binary-tree$sl$, 'hidden', 2, $in$11
1 2 null 3 null 4 null 5 null 6 null$in$, $ex$5$ex$),
    ('01H100000000000000040H0003', $sl$diameter-of-binary-tree$sl$, 'hidden', 3, $in$7
1 2 3 4 5 6 7$in$, $ex$4$ex$),
    ('01H100000000000000040H0004', $sl$diameter-of-binary-tree$sl$, 'hidden', 4, $in$11
1 null 2 3 4 5 null null 6 7 null$in$, $ex$5$ex$),
    ('01H100000000000000040H0005', $sl$diameter-of-binary-tree$sl$, 'hidden', 5, $in$7
-10 -20 -30 -40 -50 null -60$in$, $ex$4$ex$),
    ('01H100000000000000040E0001', $sl$diameter-of-binary-tree$sl$, 'edge', 1, $in$0$in$, $ex$0$ex$),
    ('01H100000000000000040E0002', $sl$diameter-of-binary-tree$sl$, 'edge', 2, $in$1
100$in$, $ex$0$ex$),
    ('01H100000000000000040E0003', $sl$diameter-of-binary-tree$sl$, 'edge', 3, $in$3
1 2 3$in$, $ex$2$ex$),
    ('01H100000000000000041S0001', $sl$binary-tree-level-order-traversal$sl$, 'sample', 1, $in$7
3 9 20 null null 15 7$in$, $ex$3
9 20
15 7$ex$),
    ('01H100000000000000041S0002', $sl$binary-tree-level-order-traversal$sl$, 'sample', 2, $in$1
1$in$, $ex$1$ex$),
    ('01H100000000000000041H0001', $sl$binary-tree-level-order-traversal$sl$, 'hidden', 1, $in$7
-10 5 -3 1 2 8 9$in$, $ex$-10
5 -3
1 2 8 9$ex$),
    ('01H100000000000000041H0002', $sl$binary-tree-level-order-traversal$sl$, 'hidden', 2, $in$10
1 2 3 null 4 5 null 6 null 7$in$, $ex$1
2 3
4 5
6 7$ex$),
    ('01H100000000000000041H0003', $sl$binary-tree-level-order-traversal$sl$, 'hidden', 3, $in$14
1 2 null 3 null 4 null 5 null 6 null 7 null 8$in$, $ex$1
2
3
4
5
6
7
8$ex$),
    ('01H100000000000000041H0004', $sl$binary-tree-level-order-traversal$sl$, 'hidden', 4, $in$15
-5 null -4 null -3 null -2 null -1 null 0 null 1 null 2$in$, $ex$-5
-4
-3
-2
-1
0
1
2$ex$),
    ('01H100000000000000041H0005', $sl$binary-tree-level-order-traversal$sl$, 'hidden', 5, $in$79
-962 681 841 -835 null -853 -40 -803 -927 -556 526 791 666 385 -864 null -645 -577 null -20 -345 -38 -285 -389 721 null -674 null null null null null 205 null -346 338 null null null 881 -676 null null null null null null null null -179 -45 -129 null null null null null 667 null -567 -495 -640 null null null 642 244 null null null null -293 710 null null null null null 538$in$, $ex$-962
681 841
-835 -853 -40
-803 -927 -556 526 791 666
385 -864 -645 -577 -20 -345 -38 -285 -389 721
-674 205 -346 338 881 -676
-179 -45 -129
667 -567 -495 -640
642 244
-293 710
538$ex$),
    ('01H100000000000000041E0001', $sl$binary-tree-level-order-traversal$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000041E0002', $sl$binary-tree-level-order-traversal$sl$, 'edge', 2, $in$1
-1000000000$in$, $ex$-1000000000$ex$),
    ('01H100000000000000041E0003', $sl$binary-tree-level-order-traversal$sl$, 'edge', 3, $in$58
1 2 null null 3 4 null null 5 6 null null 7 8 null null 9 10 null null 11 12 null null 13 14 null null 15 16 null null 17 18 null null 19 20 null null 21 22 null null 23 24 null null 25 26 null null 27 28 null null 29 30$in$, $ex$1
2
3
4
5
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30$ex$),
    ('01H100000000000000042S0001', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'sample', 1, $in$5
-10 -3 0 5 9$in$, $ex$0 -10 -3 5 9$ex$),
    ('01H100000000000000042S0002', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'sample', 2, $in$2
1 3$in$, $ex$1 3$ex$),
    ('01H100000000000000042H0001', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'hidden', 1, $in$7
-10 -5 -2 0 3 7 12$in$, $ex$0 -5 -10 -2 7 3 12$ex$),
    ('01H100000000000000042H0002', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'hidden', 2, $in$6
1 2 3 4 5 6$in$, $ex$3 1 2 5 4 6$ex$),
    ('01H100000000000000042H0003', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'hidden', 3, $in$15
-15 -13 -11 -9 -7 -5 -3 -1 1 3 5 7 9 11 13$in$, $ex$-1 -9 -13 -15 -11 -5 -7 -3 7 3 1 5 11 9 13$ex$),
    ('01H100000000000000042H0004', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'hidden', 4, $in$16
1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16$in$, $ex$8 4 2 1 3 6 5 7 12 10 9 11 14 13 15 16$ex$),
    ('01H100000000000000042H0005', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'hidden', 5, $in$50
-9784 -9449 -8959 -8319 -7193 -7102 -6559 -6156 -6148 -4623 -4364 -4021 -2756 -2519 -2404 -2386 -2368 -2297 -1394 -813 -187 34 489 638 1076 1282 1620 1940 2619 2906 3355 5012 5242 5321 5548 6270 6342 6542 6654 6839 7067 7587 8483 8542 8657 8696 9097 9246 9479 9699$in$, $ex$1076 -4021 -7102 -8959 -9784 -9449 -8319 -7193 -6148 -6559 -6156 -4623 -4364 -2297 -2404 -2756 -2519 -2386 -2368 -187 -1394 -813 489 34 638 6542 3355 1940 1282 1620 2619 2906 5321 5012 5242 6270 5548 6342 8542 7067 6654 6839 7587 8483 9097 8657 8696 9479 9246 9699$ex$),
    ('01H100000000000000042E0001', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'edge', 1, $in$1
42$in$, $ex$42$ex$),
    ('01H100000000000000042E0002', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'edge', 2, $in$2
-1000000000 1000000000$in$, $ex$-1000000000 1000000000$ex$),
    ('01H100000000000000042E0003', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'edge', 3, $in$100
-989744 -934282 -931270 -914720 -905367 -892521 -889281 -872827 -871718 -753844 -717201 -614530 -610888 -610090 -571012 -569833 -550391 -508235 -418836 -415351 -413610 -383193 -378191 -368869 -338987 -321632 -314746 -287106 -283958 -277988 -270555 -249260 -249242 -248161 -190115 -184507 -117082 -69965 -67067 -66828 3711 5160 8676 11994 21900 49086 90011 93217 94631 104179 108613 132193 133599 137956 169593 173098 185389 201561 218053 225007 235964 252927 297718 298547 299130 313351 315456 341241 371548 416657 419055 540718 555544 556137 574454 601342 606548 607760 609007 612921 625371 701287 725396 753320 756081 762836 766163 789625 791251 795303 814700 827178 847960 882884 900491 917022 917538 930412 931731 983252$in$, $ex$104179 -338987 -614530 -892521 -931270 -989744 -934282 -914720 -905367 -871718 -889281 -872827 -753844 -717201 -508235 -571012 -610888 -610090 -569833 -550391 -413610 -418836 -415351 -378191 -383193 -368869 -117082 -270555 -287106 -321632 -314746 -283958 -277988 -248161 -249260 -249242 -190115 -184507 8676 -66828 -69965 -67067 3711 5160 49086 11994 21900 93217 90011 94631 574454 252927 173098 133599 108613 132193 137956 169593 218053 185389 201561 225007 235964 341241 299130 297718 298547 313351 315456 419055 371548 416657 555544 540718 556137 789625 625371 607760 601342 606548 609007 612921 753320 701287 725396 762836 756081 766163 882884 814700 791251 795303 827178 847960 917538 900491 917022 931731 930412 983252$ex$),
    ('01H100000000000000043S0001', $sl$validate-binary-search-tree$sl$, 'sample', 1, $in$3
2 1 3$in$, $ex$true$ex$),
    ('01H100000000000000043S0002', $sl$validate-binary-search-tree$sl$, 'sample', 2, $in$7
5 1 4 null null 3 6$in$, $ex$false$ex$),
    ('01H100000000000000043H0001', $sl$validate-binary-search-tree$sl$, 'hidden', 1, $in$7
5 4 6 null null 3 7$in$, $ex$false$ex$),
    ('01H100000000000000043H0002', $sl$validate-binary-search-tree$sl$, 'hidden', 2, $in$7
10 5 15 2 12 null 20$in$, $ex$false$ex$),
    ('01H100000000000000043H0003', $sl$validate-binary-search-tree$sl$, 'hidden', 3, $in$29
-55 -80 -54 -83 -58 null -9 -85 null -67 null -16 74 null null null null null null 67 93 10 null null null null 21 null 57$in$, $ex$true$ex$),
    ('01H100000000000000043H0004', $sl$validate-binary-search-tree$sl$, 'hidden', 4, $in$5
5 1 7 null 5$in$, $ex$false$ex$),
    ('01H100000000000000043H0005', $sl$validate-binary-search-tree$sl$, 'hidden', 5, $in$58
-935 null -161 -419 114 -616 -411 -18 775 -629 -557 null -238 -136 null 212 814 -787 null -587 -554 null -183 null -102 159 null 795 981 -871 null null null null null null null null -67 null 205 null null 900 989 -881 -801 null null null null 889 null null null null null -860$in$, $ex$true$ex$),
    ('01H100000000000000043E0001', $sl$validate-binary-search-tree$sl$, 'edge', 1, $in$0$in$, $ex$true$ex$),
    ('01H100000000000000043E0002', $sl$validate-binary-search-tree$sl$, 'edge', 2, $in$3
-9223372036854775808 null 9223372036854775807$in$, $ex$true$ex$),
    ('01H100000000000000043E0003', $sl$validate-binary-search-tree$sl$, 'edge', 3, $in$3
2147483647 null 2147483647$in$, $ex$false$ex$),
    ('01H100000000000000044S0001', $sl$kth-smallest-element-in-a-bst$sl$, 'sample', 1, $in$5
3 1 4 null 2
1$in$, $ex$1$ex$),
    ('01H100000000000000044S0002', $sl$kth-smallest-element-in-a-bst$sl$, 'sample', 2, $in$8
5 3 6 2 4 null null 1
3$in$, $ex$3$ex$),
    ('01H100000000000000044H0001', $sl$kth-smallest-element-in-a-bst$sl$, 'hidden', 1, $in$7
10 5 15 2 7 12 20
7$in$, $ex$20$ex$),
    ('01H100000000000000044H0002', $sl$kth-smallest-element-in-a-bst$sl$, 'hidden', 2, $in$24
-110 -169 -17 -472 -128 -50 58 null -339 null null null null 19 115 null -312 null null 100 377 null -243 91
1$in$, $ex$-472$ex$),
    ('01H100000000000000044H0003', $sl$kth-smallest-element-in-a-bst$sl$, 'hidden', 3, $in$37
119 -454 821 -962 -203 618 926 null -825 -297 -51 222 745 null 999 -903 null -354 null null 6 null 286 null null null null null null null -343 null null null 382 null -323
11$in$, $ex$6$ex$),
    ('01H100000000000000044H0004', $sl$kth-smallest-element-in-a-bst$sl$, 'hidden', 4, $in$19
1 null 2 null 3 null 4 null 5 null 6 null 7 null 8 null 9 null 10
6$in$, $ex$6$ex$),
    ('01H100000000000000044H0005', $sl$kth-smallest-element-in-a-bst$sl$, 'hidden', 5, $in$72
7934 -7140 9357 -9386 6590 9205 9470 null -8029 -305 7767 8734 null null null -8477 -7434 -748 6585 7077 null null 8863 null null null null -5695 null 5974 null null null null null -6612 -4125 4780 6279 null -6593 -4332 -3514 3023 5652 null null null -5798 null null -4088 -1638 1108 3663 null null null null null null null -1111 673 1938 3660 4038 null null 434 null 1772
23$in$, $ex$3023$ex$),
    ('01H100000000000000044E0001', $sl$kth-smallest-element-in-a-bst$sl$, 'edge', 1, $in$1
-1000000000
1$in$, $ex$-1000000000$ex$),
    ('01H100000000000000044E0002', $sl$kth-smallest-element-in-a-bst$sl$, 'edge', 2, $in$28
15 14 null 13 null 12 null 11 null 10 null 9 null 8 null 7 null 6 null 5 null 4 null 3 null 2 null 1
1$in$, $ex$1$ex$),
    ('01H100000000000000044E0003', $sl$kth-smallest-element-in-a-bst$sl$, 'edge', 3, $in$31
73353534 -483110514 815539898 -796511448 -441790310 555377122 973509788 -904782880 -581335450 -464607131 -62844698 494477937 772160616 963219929 988647215 -1000000000 -871004893 -728051560 -549429402 -466482681 -462914922 -334989142 -36511047 428852933 511510206 755240664 797141429 869045340 969419853 988040580 1000000000
31$in$, $ex$1000000000$ex$),
    ('01H100000000000000045S0001', $sl$binary-tree-right-side-view$sl$, 'sample', 1, $in$7
1 2 3 null 5 null 4$in$, $ex$1 3 4$ex$),
    ('01H100000000000000045S0002', $sl$binary-tree-right-side-view$sl$, 'sample', 2, $in$5
1 2 3 4 null$in$, $ex$1 3 4$ex$),
    ('01H100000000000000045H0001', $sl$binary-tree-right-side-view$sl$, 'hidden', 1, $in$8
1 2 3 null 5 null null 6$in$, $ex$1 3 5 6$ex$),
    ('01H100000000000000045H0002', $sl$binary-tree-right-side-view$sl$, 'hidden', 2, $in$15
-7 -6 -5 -4 -3 -2 -1 0 1 2 3 4 5 6 7$in$, $ex$-7 -5 -1 7$ex$),
    ('01H100000000000000045H0003', $sl$binary-tree-right-side-view$sl$, 'hidden', 3, $in$14
1 2 null 3 null 4 null 5 null 6 null 7 null 8$in$, $ex$1 2 3 4 5 6 7 8$ex$),
    ('01H100000000000000045H0004', $sl$binary-tree-right-side-view$sl$, 'hidden', 4, $in$15
10 null 11 null 12 null 13 null 14 null 15 null 16 null 17$in$, $ex$10 11 12 13 14 15 16 17$ex$),
    ('01H100000000000000045H0005', $sl$binary-tree-right-side-view$sl$, 'hidden', 5, $in$65
684 333 -986 160 535 -471 387 null null -813 494 null null 379 -348 -635 -454 -823 null 792 -694 null null -979 null null null 845 -972 -861 -737 282 53 null null null null null null null 811 818 null -182 null null null 211 null -892 null null 622 null -187 347 null null null 193 null null -472 75 -259$in$, $ex$684 -986 387 -348 -694 53 -182 622 347 -472 -259$ex$),
    ('01H100000000000000045E0001', $sl$binary-tree-right-side-view$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000045E0002', $sl$binary-tree-right-side-view$sl$, 'edge', 2, $in$1
-1000000000$in$, $ex$-1000000000$ex$),
    ('01H100000000000000045E0003', $sl$binary-tree-right-side-view$sl$, 'edge', 3, $in$38
-10 -9 null null -8 -7 null null -6 -5 null null -4 -3 null null -2 -1 null null 0 1 null null 2 3 null null 4 5 null null 6 7 null null 8 9$in$, $ex$-10 -9 -8 -7 -6 -5 -4 -3 -2 -1 0 1 2 3 4 5 6 7 8 9$ex$),
    ('01H100000000000000046S0001', $sl$flatten-binary-tree-to-linked-list$sl$, 'sample', 1, $in$7
1 2 5 3 4 null 6$in$, $ex$1 2 3 4 5 6$ex$),
    ('01H100000000000000046S0002', $sl$flatten-binary-tree-to-linked-list$sl$, 'sample', 2, $in$1
0$in$, $ex$0$ex$),
    ('01H100000000000000046H0001', $sl$flatten-binary-tree-to-linked-list$sl$, 'hidden', 1, $in$8
1 2 null 3 null 4 null 5$in$, $ex$1 2 3 4 5$ex$),
    ('01H100000000000000046H0002', $sl$flatten-binary-tree-to-linked-list$sl$, 'hidden', 2, $in$9
1 null 2 null 3 null 4 null 5$in$, $ex$1 2 3 4 5$ex$),
    ('01H100000000000000046H0003', $sl$flatten-binary-tree-to-linked-list$sl$, 'hidden', 3, $in$15
-7 -6 -5 -4 -3 -2 -1 0 1 2 3 4 5 6 7$in$, $ex$-7 -6 -4 0 1 -3 2 3 -5 -2 4 5 -1 6 7$ex$),
    ('01H100000000000000046H0004', $sl$flatten-binary-tree-to-linked-list$sl$, 'hidden', 4, $in$11
1 2 3 4 5 6 7 null 8 null 9$in$, $ex$1 2 4 8 5 9 3 6 7$ex$),
    ('01H100000000000000046H0005', $sl$flatten-binary-tree-to-linked-list$sl$, 'hidden', 5, $in$62
662 -509 463 -618 -71 -945 null null -601 -472 null null null -660 -569 363 -537 861 -164 null -685 435 951 -523 807 634 131 156 null 914 null null 154 null 902 null 28 2 null 447 null null null -520 -205 null 641 -180 null null null null null -471 -223 null null null null null null 778$in$, $ex$662 -509 -618 -601 -660 861 634 447 131 -164 156 -520 -205 -569 -685 914 641 778 -71 -472 363 435 154 -180 951 902 -537 -523 28 807 2 -471 -223 463 -945$ex$),
    ('01H100000000000000046E0001', $sl$flatten-binary-tree-to-linked-list$sl$, 'edge', 1, $in$0$in$, $ex$EMPTY$ex$),
    ('01H100000000000000046E0002', $sl$flatten-binary-tree-to-linked-list$sl$, 'edge', 2, $in$3
-1000000000 0 1000000000$in$, $ex$-1000000000 0 1000000000$ex$),
    ('01H100000000000000046E0003', $sl$flatten-binary-tree-to-linked-list$sl$, 'edge', 3, $in$38
1 2 null null 3 4 null null 5 6 null null 7 8 null null 9 10 null null 11 12 null null 13 14 null null 15 16 null null 17 18 null null 19 20$in$, $ex$1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20$ex$),
    ('01H100000000000000047S0001', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'sample', 1, $in$5
3 9 20 15 7
9 3 15 20 7$in$, $ex$9 15 7 20 3$ex$),
    ('01H100000000000000047S0002', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'sample', 2, $in$1
-1
-1$in$, $ex$-1$ex$),
    ('01H100000000000000047H0001', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'hidden', 1, $in$8
1 2 3 4 5 6 7 8
8 7 6 5 4 3 2 1$in$, $ex$8 7 6 5 4 3 2 1$ex$),
    ('01H100000000000000047H0002', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'hidden', 2, $in$8
8 7 6 5 4 3 2 1
8 7 6 5 4 3 2 1$in$, $ex$1 2 3 4 5 6 7 8$ex$),
    ('01H100000000000000047H0003', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'hidden', 3, $in$15
22 -72 2 -81 60 -21 -37 -78 -18 27 5 -53 -83 62 -34
2 -72 22 -81 -37 -78 -21 -18 27 5 60 -83 -53 62 -34$in$, $ex$2 -72 -78 -37 5 27 -18 -21 -83 -34 62 -53 60 -81 22$ex$),
    ('01H100000000000000047H0004', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'hidden', 4, $in$12
-6 -5 -4 -3 -2 -1 0 1 2 3 4 5
-5 -3 -1 1 3 5 4 2 0 -2 -4 -6$in$, $ex$5 4 3 2 1 0 -1 -2 -3 -4 -5 -6$ex$),
    ('01H100000000000000047H0005', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'hidden', 5, $in$45
-6003 -8488 -2347 2398 -3164 -3390 7361 -3172 -6387 -486 6499 3290 5504 -3831 -8336 6230 1336 1393 6567 3391 -9670 -2549 -8241 8186 -188 2466 1118 6585 9684 8882 -4295 -4624 -5998 -8138 -5687 -8550 -2862 -1574 324 -3856 8531 -3071 -5966 -4804 -2761
-3164 -3390 7361 2398 -3172 -2347 -486 3290 6499 -8336 -3831 5504 -6387 6230 -8488 3391 -2549 -9670 6567 8186 -8241 2466 -188 1393 8882 -4295 9684 6585 1118 -5998 -4624 -8138 -5687 1336 -2862 -8550 324 -3856 -1574 -6003 -3071 8531 -4804 -5966 -2761$in$, $ex$7361 -3390 -3164 -3172 2398 3290 -8336 -3831 5504 6499 -486 6230 -6387 -2347 -2549 -9670 3391 8186 2466 -188 -8241 6567 -4295 8882 9684 6585 -5998 -5687 -8138 -4624 1118 1393 -2862 -3856 324 -1574 -8550 1336 -8488 -3071 -4804 -2761 -5966 8531 -6003$ex$),
    ('01H100000000000000047E0001', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'edge', 1, $in$2
10 20
20 10$in$, $ex$20 10$ex$),
    ('01H100000000000000047E0002', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'edge', 2, $in$2
10 20
10 20$in$, $ex$20 10$ex$),
    ('01H100000000000000047E0003', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'edge', 3, $in$80
524855825 450667482 -536192574 -789553371 -851424626 319174692 -198828954 106290546 296791831 -787439264 -631509489 -876023304 968018358 941138353 815844832 947313543 12541596 382393261 -177377039 -301738709 -508478795 -522580608 -313803559 -118202980 -88436711 -5887023 755197514 484811394 870688107 -579247259 559133062 794827911 208275034 121627188 -157987652 144142863 -493886898 379871526 707521280 -838323917 561821862 989829538 132061300 -305675217 327978418 -336143496 -433752072 -398185029 912844769 457419940 -531642705 369988710 273134113 454024642 -174146617 -204115245 790753305 -566978123 25784192 -758749938 910135931 426153232 539972821 656953467 371138356 160403143 -86637731 789231535 -435913342 -583960765 727260858 -17571625 503118254 231888454 -847764595 309475203 -73943683 -623549606 845079563 381242640
-789553371 319174692 -851424626 -536192574 296791831 106290546 -787439264 -198828954 -631509489 -876023304 968018358 941138353 450667482 12541596 382393261 947313543 815844832 -301738709 -177377039 524855825 -313803559 -5887023 -88436711 -118202980 -522580608 794827911 121627188 -157987652 208275034 559133062 -579247259 144142863 870688107 -493886898 484811394 755197514 -838323917 561821862 707521280 -305675217 132061300 327978418 989829538 379871526 912844769 -398185029 -433752072 457419940 -336143496 -508478795 369988710 454024642 273134113 -174146617 -531642705 790753305 426153232 910135931 -758749938 160403143 -86637731 371138356 656953467 539972821 -435913342 789231535 727260858 -583960765 25784192 503118254 -17571625 231888454 -566978123 -847764595 -204115245 309475203 845079563 -623549606 -73943683 381242640$in$, $ex$319174692 -851424626 -789553371 296791831 -787439264 106290546 941138353 968018358 -876023304 -631509489 -198828954 -536192574 382393261 12541596 947313543 -301738709 -177377039 815844832 450667482 -5887023 -88436711 -118202980 -313803559 -157987652 121627188 208275034 794827911 559133062 144142863 -579247259 -493886898 870688107 484811394 561821862 -838323917 -305675217 327978418 132061300 989829538 707521280 912844769 -398185029 457419940 -433752072 -336143496 379871526 755197514 -522580608 454024642 -174146617 273134113 369988710 426153232 910135931 -86637731 160403143 371138356 656953467 -435913342 727260858 -583960765 789231535 539972821 -758749938 503118254 231888454 -17571625 25784192 -847764595 -566978123 790753305 845079563 -623549606 381242640 -73943683 309475203 -204115245 -531642705 -508478795 524855825$ex$),
    ('01H100000000000000048S0001', $sl$path-sum-iii$sl$, 'sample', 1, $in$11
10 5 -3 3 2 null 11 3 -2 null 1
8$in$, $ex$3$ex$),
    ('01H100000000000000048S0002', $sl$path-sum-iii$sl$, 'sample', 2, $in$13
5 4 8 11 null 13 4 7 2 null null 5 1
22$in$, $ex$3$ex$),
    ('01H100000000000000048H0001', $sl$path-sum-iii$sl$, 'hidden', 1, $in$8
1 -2 -3 1 3 -2 null -1
-1$in$, $ex$4$ex$),
    ('01H100000000000000048H0002', $sl$path-sum-iii$sl$, 'hidden', 2, $in$7
0 0 0 0 0 0 0
0$in$, $ex$17$ex$),
    ('01H100000000000000048H0003', $sl$path-sum-iii$sl$, 'hidden', 3, $in$14
5 -5 null 5 null -5 null 5 null -5 null 5 null -5
0$in$, $ex$16$ex$),
    ('01H100000000000000048H0004', $sl$path-sum-iii$sl$, 'hidden', 4, $in$64
-5 5 -4 1 -1 null -4 -5 -3 4 1 null -3 -1 2 3 4 null 4 -5 0 null null null -4 -4 0 null null 4 null -5 2 null -1 -1 null null null -3 3 4 null null 5 null null null null null null -1 null null null null 4 -5 null null null 0 null 5
3$in$, $ex$11$ex$),
    ('01H100000000000000048H0005', $sl$path-sum-iii$sl$, 'hidden', 5, $in$9
1000000000 null 1000000000 null -1000000000 null 1000000000 null 1000000000
2000000000$in$, $ex$4$ex$),
    ('01H100000000000000048E0001', $sl$path-sum-iii$sl$, 'edge', 1, $in$0
0$in$, $ex$0$ex$),
    ('01H100000000000000048E0002', $sl$path-sum-iii$sl$, 'edge', 2, $in$1
5
5$in$, $ex$1$ex$),
    ('01H100000000000000048E0003', $sl$path-sum-iii$sl$, 'edge', 3, $in$8
1000000000 1000000000 null 1000000000 null -1000000000 null 1000000000
3000000000$in$, $ex$2$ex$),
    ('01H100000000000000049S0001', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'sample', 1, $in$11
3 5 1 6 2 0 8 null null 7 4
5 1$in$, $ex$3$ex$),
    ('01H100000000000000049S0002', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'sample', 2, $in$11
3 5 1 6 2 0 8 null null 7 4
5 4$in$, $ex$5$ex$),
    ('01H100000000000000049H0001', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'hidden', 1, $in$11
3 5 1 6 2 0 8 null null 7 4
8 1$in$, $ex$1$ex$),
    ('01H100000000000000049H0002', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'hidden', 2, $in$11
10 5 15 2 8 12 20 1 3 6 9
1 9$in$, $ex$5$ex$),
    ('01H100000000000000049H0003', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'hidden', 3, $in$28
1 2 null 3 null 4 null 5 null 6 null 7 null 8 null 9 null 10 null 11 null 12 null 13 null 14 null 15
4 14$in$, $ex$4$ex$),
    ('01H100000000000000049H0004', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'hidden', 4, $in$36
-64 -19 -35 8 null 84 62 77 null null null 67 92 null null -16 29 null 47 90 null 72 null null -85 1 null -24 null null 3 33 null null null 91
67 47$in$, $ex$62$ex$),
    ('01H100000000000000049H0005', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'hidden', 5, $in$85
8341 -6811 -4374 7485 -7154 9430 -3119 2257 8591 null 4433 2109 null -5621 null 7946 6902 -5794 -2350 -5464 -2061 1578 -3578 null null 6686 null -8669 8127 -2790 -8951 -4657 null 9089 3779 null null null 1541 null null null null 6035 null null -6980 -9053 6267 null null -4151 null 280 null 1395 null 5101 null null -1563 null null null 4140 null null 4842 null null null null null null null null -8453 null 99 8803 null null 7948 null 6965
99 2109$in$, $ex$8341$ex$),
    ('01H100000000000000049E0001', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'edge', 1, $in$2
1 2
1 2$in$, $ex$1$ex$),
    ('01H100000000000000049E0002', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'edge', 2, $in$3
1 null 2
2 1$in$, $ex$1$ex$),
    ('01H100000000000000049E0003', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'edge', 3, $in$3
-1000000000 1000000000 0
1000000000 0$in$, $ex$-1000000000$ex$),
    ('01H100000000000000050S0001', $sl$binary-tree-maximum-path-sum$sl$, 'sample', 1, $in$3
1 2 3$in$, $ex$6$ex$),
    ('01H100000000000000050S0002', $sl$binary-tree-maximum-path-sum$sl$, 'sample', 2, $in$7
-10 9 20 null null 15 7$in$, $ex$42$ex$),
    ('01H100000000000000050H0001', $sl$binary-tree-maximum-path-sum$sl$, 'hidden', 1, $in$7
-100 -50 20 null null 30 40$in$, $ex$90$ex$),
    ('01H100000000000000050H0002', $sl$binary-tree-maximum-path-sum$sl$, 'hidden', 2, $in$7
-5 -10 -20 -30 50 -1 -2$in$, $ex$50$ex$),
    ('01H100000000000000050H0003', $sl$binary-tree-maximum-path-sum$sl$, 'hidden', 3, $in$3
0 -1 -2$in$, $ex$0$ex$),
    ('01H100000000000000050H0004', $sl$binary-tree-maximum-path-sum$sl$, 'hidden', 4, $in$49
62 -20 -74 -98 97 76 -15 -29 -62 null null -34 null 20 81 null null null null -45 null -4 95 64 null 33 97 null null null 66 -17 96 null 84 null null -57 null null -20 null null null null null null null -69$in$, $ex$407$ex$),
    ('01H100000000000000050H0005', $sl$binary-tree-maximum-path-sum$sl$, 'hidden', 5, $in$79
-39 227 -91 675 -538 101 652 44 677 -692 624 739 null -150 null -433 -483 873 446 null null -234 188 null 144 -762 null null null -148 -569 null 897 747 -337 171 672 71 null null -602 null null -335 null null null null null -628 null null -678 -452 null 245 null null null null -365 null null null null null 912 null null 645 224 null null null null null null null 125$in$, $ex$4763$ex$),
    ('01H100000000000000050E0001', $sl$binary-tree-maximum-path-sum$sl$, 'edge', 1, $in$1
-3$in$, $ex$-3$ex$),
    ('01H100000000000000050E0002', $sl$binary-tree-maximum-path-sum$sl$, 'edge', 2, $in$7
-10 -20 -5 -30 -40 -6 -7$in$, $ex$-5$ex$),
    ('01H100000000000000050E0003', $sl$binary-tree-maximum-path-sum$sl$, 'edge', 3, $in$5
1000000000 1000000000 1000000000 1000000000 1000000000$in$, $ex$4000000000$ex$),
    ('01H100000000000000051S0001', $sl$number-of-islands$sl$, 'sample', 1, $in$4 5
11110
11010
11000
00000
$in$, $ex$1$ex$),
    ('01H100000000000000051S0002', $sl$number-of-islands$sl$, 'sample', 2, $in$4 5
11000
11000
00100
00011
$in$, $ex$3$ex$),
    ('01H100000000000000051H0001', $sl$number-of-islands$sl$, 'hidden', 1, $in$5 5
11111
10001
10101
10001
11111
$in$, $ex$2$ex$),
    ('01H100000000000000051H0002', $sl$number-of-islands$sl$, 'hidden', 2, $in$3 6
101010
010101
101010
$in$, $ex$9$ex$),
    ('01H100000000000000051H0003', $sl$number-of-islands$sl$, 'hidden', 3, $in$6 6
111111
000001
111101
100101
101101
100001
$in$, $ex$2$ex$),
    ('01H100000000000000051H0004', $sl$number-of-islands$sl$, 'hidden', 4, $in$5 7
0101010
1110111
0100010
1011101
1010101
$in$, $ex$6$ex$),
    ('01H100000000000000051E0001', $sl$number-of-islands$sl$, 'edge', 1, $in$1 1
0
$in$, $ex$0$ex$),
    ('01H100000000000000051E0002', $sl$number-of-islands$sl$, 'edge', 2, $in$1 1
1
$in$, $ex$1$ex$),
    ('01H100000000000000051E0003', $sl$number-of-islands$sl$, 'edge', 3, $in$3 4
0000
0000
0000
$in$, $ex$0$ex$),
    ('01H100000000000000051E0004', $sl$number-of-islands$sl$, 'edge', 4, $in$3 4
1111
1111
1111
$in$, $ex$1$ex$),
    ('01H100000000000000052S0001', $sl$rotting-oranges$sl$, 'sample', 1, $in$3 3
2 1 1
1 1 0
0 1 1
$in$, $ex$4$ex$),
    ('01H100000000000000052S0002', $sl$rotting-oranges$sl$, 'sample', 2, $in$3 3
2 1 1
0 1 1
1 0 1
$in$, $ex$-1$ex$),
    ('01H100000000000000052H0001', $sl$rotting-oranges$sl$, 'hidden', 1, $in$1 5
2 1 1 1 2
$in$, $ex$2$ex$),
    ('01H100000000000000052H0002', $sl$rotting-oranges$sl$, 'hidden', 2, $in$4 5
2 1 0 1 2
1 1 0 1 1
1 0 1 1 0
1 1 1 0 2
$in$, $ex$5$ex$),
    ('01H100000000000000052H0003', $sl$rotting-oranges$sl$, 'hidden', 3, $in$4 4
2 1 1 0
1 1 0 0
0 0 0 1
0 0 1 1
$in$, $ex$-1$ex$),
    ('01H100000000000000052H0004', $sl$rotting-oranges$sl$, 'hidden', 4, $in$3 3
1 1 1
1 0 1
1 1 1
$in$, $ex$-1$ex$),
    ('01H100000000000000052E0001', $sl$rotting-oranges$sl$, 'edge', 1, $in$1 2
0 2
$in$, $ex$0$ex$),
    ('01H100000000000000052E0002', $sl$rotting-oranges$sl$, 'edge', 2, $in$1 1
0
$in$, $ex$0$ex$),
    ('01H100000000000000052E0003', $sl$rotting-oranges$sl$, 'edge', 3, $in$1 1
1
$in$, $ex$-1$ex$),
    ('01H100000000000000053S0001', $sl$course-schedule$sl$, 'sample', 1, $in$2 1
1 0
$in$, $ex$true$ex$),
    ('01H100000000000000053S0002', $sl$course-schedule$sl$, 'sample', 2, $in$2 2
1 0
0 1
$in$, $ex$false$ex$),
    ('01H100000000000000053H0001', $sl$course-schedule$sl$, 'hidden', 1, $in$5 5
1 0
2 0
3 1
3 2
4 3
$in$, $ex$true$ex$),
    ('01H100000000000000053H0002', $sl$course-schedule$sl$, 'hidden', 2, $in$6 5
1 0
2 1
4 3
5 4
3 5
$in$, $ex$false$ex$),
    ('01H100000000000000053H0003', $sl$course-schedule$sl$, 'hidden', 3, $in$4 5
1 0
1 0
2 1
3 2
3 0
$in$, $ex$true$ex$),
    ('01H100000000000000053H0004', $sl$course-schedule$sl$, 'hidden', 4, $in$7 6
1 0
2 1
3 2
4 3
6 5
5 6
$in$, $ex$false$ex$),
    ('01H100000000000000053E0001', $sl$course-schedule$sl$, 'edge', 1, $in$4 0
$in$, $ex$true$ex$),
    ('01H100000000000000053E0002', $sl$course-schedule$sl$, 'edge', 2, $in$3 1
2 2
$in$, $ex$false$ex$),
    ('01H100000000000000053E0003', $sl$course-schedule$sl$, 'edge', 3, $in$1 0
$in$, $ex$true$ex$),
    ('01H100000000000000054S0001', $sl$implement-trie-prefix-tree$sl$, 'sample', 1, $in$6
INSERT apple
SEARCH apple
SEARCH app
STARTSWITH app
INSERT app
SEARCH app
$in$, $ex$true
false
true
true$ex$),
    ('01H100000000000000054S0002', $sl$implement-trie-prefix-tree$sl$, 'sample', 2, $in$6
INSERT ab
INSERT abcd
SEARCH abc
STARTSWITH abc
SEARCH abcd
STARTSWITH abcde
$in$, $ex$false
true
true
false$ex$),
    ('01H100000000000000054H0001', $sl$implement-trie-prefix-tree$sl$, 'hidden', 1, $in$8
INSERT hello
INSERT hell
INSERT hello
SEARCH hel
SEARCH hell
SEARCH hello
STARTSWITH he
STARTSWITH heaven
$in$, $ex$false
true
true
true
false$ex$),
    ('01H100000000000000054H0002', $sl$implement-trie-prefix-tree$sl$, 'hidden', 2, $in$10
INSERT cat
INSERT car
INSERT cart
INSERT dog
SEARCH ca
STARTSWITH ca
SEARCH car
SEARCH cars
STARTSWITH do
SEARCH do
$in$, $ex$false
true
true
false
true
false$ex$),
    ('01H100000000000000054H0003', $sl$implement-trie-prefix-tree$sl$, 'hidden', 3, $in$9
INSERT trie
INSERT tree
INSERT trick
STARTSWITH tri
SEARCH trick
SEARCH tric
INSERT tric
SEARCH tric
STARTSWITH tz
$in$, $ex$true
true
false
true
false$ex$),
    ('01H100000000000000054H0004', $sl$implement-trie-prefix-tree$sl$, 'hidden', 4, $in$10
INSERT leetcode
INSERT leet
SEARCH lee
STARTSWITH lee
SEARCH leet
SEARCH leetcod
STARTSWITH leetcode
INSERT go
SEARCH go
STARTSWITH g
$in$, $ex$false
true
true
false
true
true
true$ex$),
    ('01H100000000000000054E0001', $sl$implement-trie-prefix-tree$sl$, 'edge', 1, $in$5
SEARCH a
STARTSWITH a
INSERT a
SEARCH a
STARTSWITH a
$in$, $ex$false
false
true
true$ex$),
    ('01H100000000000000054E0002', $sl$implement-trie-prefix-tree$sl$, 'edge', 2, $in$4
INSERT a
SEARCH aa
STARTSWITH aa
SEARCH a
$in$, $ex$false
false
true$ex$),
    ('01H100000000000000054E0003', $sl$implement-trie-prefix-tree$sl$, 'edge', 3, $in$6
INSERT z
INSERT z
SEARCH z
STARTSWITH z
SEARCH zz
STARTSWITH y
$in$, $ex$true
true
false
false$ex$),
    ('01H100000000000000055S0001', $sl$permutations$sl$, 'sample', 1, $in$3
1 2 3
$in$, $ex$1 2 3
1 3 2
2 1 3
2 3 1
3 1 2
3 2 1$ex$),
    ('01H100000000000000055S0002', $sl$permutations$sl$, 'sample', 2, $in$2
0 1
$in$, $ex$0 1
1 0$ex$),
    ('01H100000000000000055H0001', $sl$permutations$sl$, 'hidden', 1, $in$3
3 -1 2
$in$, $ex$-1 2 3
-1 3 2
2 -1 3
2 3 -1
3 -1 2
3 2 -1$ex$),
    ('01H100000000000000055H0002', $sl$permutations$sl$, 'hidden', 2, $in$4
10 2 -5 0
$in$, $ex$-5 0 2 10
-5 0 10 2
-5 2 0 10
-5 2 10 0
-5 10 0 2
-5 10 2 0
0 -5 2 10
0 -5 10 2
0 2 -5 10
0 2 10 -5
0 10 -5 2
0 10 2 -5
2 -5 0 10
2 -5 10 0
2 0 -5 10
2 0 10 -5
2 10 -5 0
2 10 0 -5
10 -5 0 2
10 -5 2 0
10 0 -5 2
10 0 2 -5
10 2 -5 0
10 2 0 -5$ex$),
    ('01H100000000000000055H0003', $sl$permutations$sl$, 'hidden', 3, $in$5
5 4 3 2 1
$in$, $ex$1 2 3 4 5
1 2 3 5 4
1 2 4 3 5
1 2 4 5 3
1 2 5 3 4
1 2 5 4 3
1 3 2 4 5
1 3 2 5 4
1 3 4 2 5
1 3 4 5 2
1 3 5 2 4
1 3 5 4 2
1 4 2 3 5
1 4 2 5 3
1 4 3 2 5
1 4 3 5 2
1 4 5 2 3
1 4 5 3 2
1 5 2 3 4
1 5 2 4 3
1 5 3 2 4
1 5 3 4 2
1 5 4 2 3
1 5 4 3 2
2 1 3 4 5
2 1 3 5 4
2 1 4 3 5
2 1 4 5 3
2 1 5 3 4
2 1 5 4 3
2 3 1 4 5
2 3 1 5 4
2 3 4 1 5
2 3 4 5 1
2 3 5 1 4
2 3 5 4 1
2 4 1 3 5
2 4 1 5 3
2 4 3 1 5
2 4 3 5 1
2 4 5 1 3
2 4 5 3 1
2 5 1 3 4
2 5 1 4 3
2 5 3 1 4
2 5 3 4 1
2 5 4 1 3
2 5 4 3 1
3 1 2 4 5
3 1 2 5 4
3 1 4 2 5
3 1 4 5 2
3 1 5 2 4
3 1 5 4 2
3 2 1 4 5
3 2 1 5 4
3 2 4 1 5
3 2 4 5 1
3 2 5 1 4
3 2 5 4 1
3 4 1 2 5
3 4 1 5 2
3 4 2 1 5
3 4 2 5 1
3 4 5 1 2
3 4 5 2 1
3 5 1 2 4
3 5 1 4 2
3 5 2 1 4
3 5 2 4 1
3 5 4 1 2
3 5 4 2 1
4 1 2 3 5
4 1 2 5 3
4 1 3 2 5
4 1 3 5 2
4 1 5 2 3
4 1 5 3 2
4 2 1 3 5
4 2 1 5 3
4 2 3 1 5
4 2 3 5 1
4 2 5 1 3
4 2 5 3 1
4 3 1 2 5
4 3 1 5 2
4 3 2 1 5
4 3 2 5 1
4 3 5 1 2
4 3 5 2 1
4 5 1 2 3
4 5 1 3 2
4 5 2 1 3
4 5 2 3 1
4 5 3 1 2
4 5 3 2 1
5 1 2 3 4
5 1 2 4 3
5 1 3 2 4
5 1 3 4 2
5 1 4 2 3
5 1 4 3 2
5 2 1 3 4
5 2 1 4 3
5 2 3 1 4
5 2 3 4 1
5 2 4 1 3
5 2 4 3 1
5 3 1 2 4
5 3 1 4 2
5 3 2 1 4
5 3 2 4 1
5 3 4 1 2
5 3 4 2 1
5 4 1 2 3
5 4 1 3 2
5 4 2 1 3
5 4 2 3 1
5 4 3 1 2
5 4 3 2 1$ex$),
    ('01H100000000000000055H0004', $sl$permutations$sl$, 'hidden', 4, $in$6
-3 -1 0 2 4 7
$in$, $ex$-3 -1 0 2 4 7
-3 -1 0 2 7 4
-3 -1 0 4 2 7
-3 -1 0 4 7 2
-3 -1 0 7 2 4
-3 -1 0 7 4 2
-3 -1 2 0 4 7
-3 -1 2 0 7 4
-3 -1 2 4 0 7
-3 -1 2 4 7 0
-3 -1 2 7 0 4
-3 -1 2 7 4 0
-3 -1 4 0 2 7
-3 -1 4 0 7 2
-3 -1 4 2 0 7
-3 -1 4 2 7 0
-3 -1 4 7 0 2
-3 -1 4 7 2 0
-3 -1 7 0 2 4
-3 -1 7 0 4 2
-3 -1 7 2 0 4
-3 -1 7 2 4 0
-3 -1 7 4 0 2
-3 -1 7 4 2 0
-3 0 -1 2 4 7
-3 0 -1 2 7 4
-3 0 -1 4 2 7
-3 0 -1 4 7 2
-3 0 -1 7 2 4
-3 0 -1 7 4 2
-3 0 2 -1 4 7
-3 0 2 -1 7 4
-3 0 2 4 -1 7
-3 0 2 4 7 -1
-3 0 2 7 -1 4
-3 0 2 7 4 -1
-3 0 4 -1 2 7
-3 0 4 -1 7 2
-3 0 4 2 -1 7
-3 0 4 2 7 -1
-3 0 4 7 -1 2
-3 0 4 7 2 -1
-3 0 7 -1 2 4
-3 0 7 -1 4 2
-3 0 7 2 -1 4
-3 0 7 2 4 -1
-3 0 7 4 -1 2
-3 0 7 4 2 -1
-3 2 -1 0 4 7
-3 2 -1 0 7 4
-3 2 -1 4 0 7
-3 2 -1 4 7 0
-3 2 -1 7 0 4
-3 2 -1 7 4 0
-3 2 0 -1 4 7
-3 2 0 -1 7 4
-3 2 0 4 -1 7
-3 2 0 4 7 -1
-3 2 0 7 -1 4
-3 2 0 7 4 -1
-3 2 4 -1 0 7
-3 2 4 -1 7 0
-3 2 4 0 -1 7
-3 2 4 0 7 -1
-3 2 4 7 -1 0
-3 2 4 7 0 -1
-3 2 7 -1 0 4
-3 2 7 -1 4 0
-3 2 7 0 -1 4
-3 2 7 0 4 -1
-3 2 7 4 -1 0
-3 2 7 4 0 -1
-3 4 -1 0 2 7
-3 4 -1 0 7 2
-3 4 -1 2 0 7
-3 4 -1 2 7 0
-3 4 -1 7 0 2
-3 4 -1 7 2 0
-3 4 0 -1 2 7
-3 4 0 -1 7 2
-3 4 0 2 -1 7
-3 4 0 2 7 -1
-3 4 0 7 -1 2
-3 4 0 7 2 -1
-3 4 2 -1 0 7
-3 4 2 -1 7 0
-3 4 2 0 -1 7
-3 4 2 0 7 -1
-3 4 2 7 -1 0
-3 4 2 7 0 -1
-3 4 7 -1 0 2
-3 4 7 -1 2 0
-3 4 7 0 -1 2
-3 4 7 0 2 -1
-3 4 7 2 -1 0
-3 4 7 2 0 -1
-3 7 -1 0 2 4
-3 7 -1 0 4 2
-3 7 -1 2 0 4
-3 7 -1 2 4 0
-3 7 -1 4 0 2
-3 7 -1 4 2 0
-3 7 0 -1 2 4
-3 7 0 -1 4 2
-3 7 0 2 -1 4
-3 7 0 2 4 -1
-3 7 0 4 -1 2
-3 7 0 4 2 -1
-3 7 2 -1 0 4
-3 7 2 -1 4 0
-3 7 2 0 -1 4
-3 7 2 0 4 -1
-3 7 2 4 -1 0
-3 7 2 4 0 -1
-3 7 4 -1 0 2
-3 7 4 -1 2 0
-3 7 4 0 -1 2
-3 7 4 0 2 -1
-3 7 4 2 -1 0
-3 7 4 2 0 -1
-1 -3 0 2 4 7
-1 -3 0 2 7 4
-1 -3 0 4 2 7
-1 -3 0 4 7 2
-1 -3 0 7 2 4
-1 -3 0 7 4 2
-1 -3 2 0 4 7
-1 -3 2 0 7 4
-1 -3 2 4 0 7
-1 -3 2 4 7 0
-1 -3 2 7 0 4
-1 -3 2 7 4 0
-1 -3 4 0 2 7
-1 -3 4 0 7 2
-1 -3 4 2 0 7
-1 -3 4 2 7 0
-1 -3 4 7 0 2
-1 -3 4 7 2 0
-1 -3 7 0 2 4
-1 -3 7 0 4 2
-1 -3 7 2 0 4
-1 -3 7 2 4 0
-1 -3 7 4 0 2
-1 -3 7 4 2 0
-1 0 -3 2 4 7
-1 0 -3 2 7 4
-1 0 -3 4 2 7
-1 0 -3 4 7 2
-1 0 -3 7 2 4
-1 0 -3 7 4 2
-1 0 2 -3 4 7
-1 0 2 -3 7 4
-1 0 2 4 -3 7
-1 0 2 4 7 -3
-1 0 2 7 -3 4
-1 0 2 7 4 -3
-1 0 4 -3 2 7
-1 0 4 -3 7 2
-1 0 4 2 -3 7
-1 0 4 2 7 -3
-1 0 4 7 -3 2
-1 0 4 7 2 -3
-1 0 7 -3 2 4
-1 0 7 -3 4 2
-1 0 7 2 -3 4
-1 0 7 2 4 -3
-1 0 7 4 -3 2
-1 0 7 4 2 -3
-1 2 -3 0 4 7
-1 2 -3 0 7 4
-1 2 -3 4 0 7
-1 2 -3 4 7 0
-1 2 -3 7 0 4
-1 2 -3 7 4 0
-1 2 0 -3 4 7
-1 2 0 -3 7 4
-1 2 0 4 -3 7
-1 2 0 4 7 -3
-1 2 0 7 -3 4
-1 2 0 7 4 -3
-1 2 4 -3 0 7
-1 2 4 -3 7 0
-1 2 4 0 -3 7
-1 2 4 0 7 -3
-1 2 4 7 -3 0
-1 2 4 7 0 -3
-1 2 7 -3 0 4
-1 2 7 -3 4 0
-1 2 7 0 -3 4
-1 2 7 0 4 -3
-1 2 7 4 -3 0
-1 2 7 4 0 -3
-1 4 -3 0 2 7
-1 4 -3 0 7 2
-1 4 -3 2 0 7
-1 4 -3 2 7 0
-1 4 -3 7 0 2
-1 4 -3 7 2 0
-1 4 0 -3 2 7
-1 4 0 -3 7 2
-1 4 0 2 -3 7
-1 4 0 2 7 -3
-1 4 0 7 -3 2
-1 4 0 7 2 -3
-1 4 2 -3 0 7
-1 4 2 -3 7 0
-1 4 2 0 -3 7
-1 4 2 0 7 -3
-1 4 2 7 -3 0
-1 4 2 7 0 -3
-1 4 7 -3 0 2
-1 4 7 -3 2 0
-1 4 7 0 -3 2
-1 4 7 0 2 -3
-1 4 7 2 -3 0
-1 4 7 2 0 -3
-1 7 -3 0 2 4
-1 7 -3 0 4 2
-1 7 -3 2 0 4
-1 7 -3 2 4 0
-1 7 -3 4 0 2
-1 7 -3 4 2 0
-1 7 0 -3 2 4
-1 7 0 -3 4 2
-1 7 0 2 -3 4
-1 7 0 2 4 -3
-1 7 0 4 -3 2
-1 7 0 4 2 -3
-1 7 2 -3 0 4
-1 7 2 -3 4 0
-1 7 2 0 -3 4
-1 7 2 0 4 -3
-1 7 2 4 -3 0
-1 7 2 4 0 -3
-1 7 4 -3 0 2
-1 7 4 -3 2 0
-1 7 4 0 -3 2
-1 7 4 0 2 -3
-1 7 4 2 -3 0
-1 7 4 2 0 -3
0 -3 -1 2 4 7
0 -3 -1 2 7 4
0 -3 -1 4 2 7
0 -3 -1 4 7 2
0 -3 -1 7 2 4
0 -3 -1 7 4 2
0 -3 2 -1 4 7
0 -3 2 -1 7 4
0 -3 2 4 -1 7
0 -3 2 4 7 -1
0 -3 2 7 -1 4
0 -3 2 7 4 -1
0 -3 4 -1 2 7
0 -3 4 -1 7 2
0 -3 4 2 -1 7
0 -3 4 2 7 -1
0 -3 4 7 -1 2
0 -3 4 7 2 -1
0 -3 7 -1 2 4
0 -3 7 -1 4 2
0 -3 7 2 -1 4
0 -3 7 2 4 -1
0 -3 7 4 -1 2
0 -3 7 4 2 -1
0 -1 -3 2 4 7
0 -1 -3 2 7 4
0 -1 -3 4 2 7
0 -1 -3 4 7 2
0 -1 -3 7 2 4
0 -1 -3 7 4 2
0 -1 2 -3 4 7
0 -1 2 -3 7 4
0 -1 2 4 -3 7
0 -1 2 4 7 -3
0 -1 2 7 -3 4
0 -1 2 7 4 -3
0 -1 4 -3 2 7
0 -1 4 -3 7 2
0 -1 4 2 -3 7
0 -1 4 2 7 -3
0 -1 4 7 -3 2
0 -1 4 7 2 -3
0 -1 7 -3 2 4
0 -1 7 -3 4 2
0 -1 7 2 -3 4
0 -1 7 2 4 -3
0 -1 7 4 -3 2
0 -1 7 4 2 -3
0 2 -3 -1 4 7
0 2 -3 -1 7 4
0 2 -3 4 -1 7
0 2 -3 4 7 -1
0 2 -3 7 -1 4
0 2 -3 7 4 -1
0 2 -1 -3 4 7
0 2 -1 -3 7 4
0 2 -1 4 -3 7
0 2 -1 4 7 -3
0 2 -1 7 -3 4
0 2 -1 7 4 -3
0 2 4 -3 -1 7
0 2 4 -3 7 -1
0 2 4 -1 -3 7
0 2 4 -1 7 -3
0 2 4 7 -3 -1
0 2 4 7 -1 -3
0 2 7 -3 -1 4
0 2 7 -3 4 -1
0 2 7 -1 -3 4
0 2 7 -1 4 -3
0 2 7 4 -3 -1
0 2 7 4 -1 -3
0 4 -3 -1 2 7
0 4 -3 -1 7 2
0 4 -3 2 -1 7
0 4 -3 2 7 -1
0 4 -3 7 -1 2
0 4 -3 7 2 -1
0 4 -1 -3 2 7
0 4 -1 -3 7 2
0 4 -1 2 -3 7
0 4 -1 2 7 -3
0 4 -1 7 -3 2
0 4 -1 7 2 -3
0 4 2 -3 -1 7
0 4 2 -3 7 -1
0 4 2 -1 -3 7
0 4 2 -1 7 -3
0 4 2 7 -3 -1
0 4 2 7 -1 -3
0 4 7 -3 -1 2
0 4 7 -3 2 -1
0 4 7 -1 -3 2
0 4 7 -1 2 -3
0 4 7 2 -3 -1
0 4 7 2 -1 -3
0 7 -3 -1 2 4
0 7 -3 -1 4 2
0 7 -3 2 -1 4
0 7 -3 2 4 -1
0 7 -3 4 -1 2
0 7 -3 4 2 -1
0 7 -1 -3 2 4
0 7 -1 -3 4 2
0 7 -1 2 -3 4
0 7 -1 2 4 -3
0 7 -1 4 -3 2
0 7 -1 4 2 -3
0 7 2 -3 -1 4
0 7 2 -3 4 -1
0 7 2 -1 -3 4
0 7 2 -1 4 -3
0 7 2 4 -3 -1
0 7 2 4 -1 -3
0 7 4 -3 -1 2
0 7 4 -3 2 -1
0 7 4 -1 -3 2
0 7 4 -1 2 -3
0 7 4 2 -3 -1
0 7 4 2 -1 -3
2 -3 -1 0 4 7
2 -3 -1 0 7 4
2 -3 -1 4 0 7
2 -3 -1 4 7 0
2 -3 -1 7 0 4
2 -3 -1 7 4 0
2 -3 0 -1 4 7
2 -3 0 -1 7 4
2 -3 0 4 -1 7
2 -3 0 4 7 -1
2 -3 0 7 -1 4
2 -3 0 7 4 -1
2 -3 4 -1 0 7
2 -3 4 -1 7 0
2 -3 4 0 -1 7
2 -3 4 0 7 -1
2 -3 4 7 -1 0
2 -3 4 7 0 -1
2 -3 7 -1 0 4
2 -3 7 -1 4 0
2 -3 7 0 -1 4
2 -3 7 0 4 -1
2 -3 7 4 -1 0
2 -3 7 4 0 -1
2 -1 -3 0 4 7
2 -1 -3 0 7 4
2 -1 -3 4 0 7
2 -1 -3 4 7 0
2 -1 -3 7 0 4
2 -1 -3 7 4 0
2 -1 0 -3 4 7
2 -1 0 -3 7 4
2 -1 0 4 -3 7
2 -1 0 4 7 -3
2 -1 0 7 -3 4
2 -1 0 7 4 -3
2 -1 4 -3 0 7
2 -1 4 -3 7 0
2 -1 4 0 -3 7
2 -1 4 0 7 -3
2 -1 4 7 -3 0
2 -1 4 7 0 -3
2 -1 7 -3 0 4
2 -1 7 -3 4 0
2 -1 7 0 -3 4
2 -1 7 0 4 -3
2 -1 7 4 -3 0
2 -1 7 4 0 -3
2 0 -3 -1 4 7
2 0 -3 -1 7 4
2 0 -3 4 -1 7
2 0 -3 4 7 -1
2 0 -3 7 -1 4
2 0 -3 7 4 -1
2 0 -1 -3 4 7
2 0 -1 -3 7 4
2 0 -1 4 -3 7
2 0 -1 4 7 -3
2 0 -1 7 -3 4
2 0 -1 7 4 -3
2 0 4 -3 -1 7
2 0 4 -3 7 -1
2 0 4 -1 -3 7
2 0 4 -1 7 -3
2 0 4 7 -3 -1
2 0 4 7 -1 -3
2 0 7 -3 -1 4
2 0 7 -3 4 -1
2 0 7 -1 -3 4
2 0 7 -1 4 -3
2 0 7 4 -3 -1
2 0 7 4 -1 -3
2 4 -3 -1 0 7
2 4 -3 -1 7 0
2 4 -3 0 -1 7
2 4 -3 0 7 -1
2 4 -3 7 -1 0
2 4 -3 7 0 -1
2 4 -1 -3 0 7
2 4 -1 -3 7 0
2 4 -1 0 -3 7
2 4 -1 0 7 -3
2 4 -1 7 -3 0
2 4 -1 7 0 -3
2 4 0 -3 -1 7
2 4 0 -3 7 -1
2 4 0 -1 -3 7
2 4 0 -1 7 -3
2 4 0 7 -3 -1
2 4 0 7 -1 -3
2 4 7 -3 -1 0
2 4 7 -3 0 -1
2 4 7 -1 -3 0
2 4 7 -1 0 -3
2 4 7 0 -3 -1
2 4 7 0 -1 -3
2 7 -3 -1 0 4
2 7 -3 -1 4 0
2 7 -3 0 -1 4
2 7 -3 0 4 -1
2 7 -3 4 -1 0
2 7 -3 4 0 -1
2 7 -1 -3 0 4
2 7 -1 -3 4 0
2 7 -1 0 -3 4
2 7 -1 0 4 -3
2 7 -1 4 -3 0
2 7 -1 4 0 -3
2 7 0 -3 -1 4
2 7 0 -3 4 -1
2 7 0 -1 -3 4
2 7 0 -1 4 -3
2 7 0 4 -3 -1
2 7 0 4 -1 -3
2 7 4 -3 -1 0
2 7 4 -3 0 -1
2 7 4 -1 -3 0
2 7 4 -1 0 -3
2 7 4 0 -3 -1
2 7 4 0 -1 -3
4 -3 -1 0 2 7
4 -3 -1 0 7 2
4 -3 -1 2 0 7
4 -3 -1 2 7 0
4 -3 -1 7 0 2
4 -3 -1 7 2 0
4 -3 0 -1 2 7
4 -3 0 -1 7 2
4 -3 0 2 -1 7
4 -3 0 2 7 -1
4 -3 0 7 -1 2
4 -3 0 7 2 -1
4 -3 2 -1 0 7
4 -3 2 -1 7 0
4 -3 2 0 -1 7
4 -3 2 0 7 -1
4 -3 2 7 -1 0
4 -3 2 7 0 -1
4 -3 7 -1 0 2
4 -3 7 -1 2 0
4 -3 7 0 -1 2
4 -3 7 0 2 -1
4 -3 7 2 -1 0
4 -3 7 2 0 -1
4 -1 -3 0 2 7
4 -1 -3 0 7 2
4 -1 -3 2 0 7
4 -1 -3 2 7 0
4 -1 -3 7 0 2
4 -1 -3 7 2 0
4 -1 0 -3 2 7
4 -1 0 -3 7 2
4 -1 0 2 -3 7
4 -1 0 2 7 -3
4 -1 0 7 -3 2
4 -1 0 7 2 -3
4 -1 2 -3 0 7
4 -1 2 -3 7 0
4 -1 2 0 -3 7
4 -1 2 0 7 -3
4 -1 2 7 -3 0
4 -1 2 7 0 -3
4 -1 7 -3 0 2
4 -1 7 -3 2 0
4 -1 7 0 -3 2
4 -1 7 0 2 -3
4 -1 7 2 -3 0
4 -1 7 2 0 -3
4 0 -3 -1 2 7
4 0 -3 -1 7 2
4 0 -3 2 -1 7
4 0 -3 2 7 -1
4 0 -3 7 -1 2
4 0 -3 7 2 -1
4 0 -1 -3 2 7
4 0 -1 -3 7 2
4 0 -1 2 -3 7
4 0 -1 2 7 -3
4 0 -1 7 -3 2
4 0 -1 7 2 -3
4 0 2 -3 -1 7
4 0 2 -3 7 -1
4 0 2 -1 -3 7
4 0 2 -1 7 -3
4 0 2 7 -3 -1
4 0 2 7 -1 -3
4 0 7 -3 -1 2
4 0 7 -3 2 -1
4 0 7 -1 -3 2
4 0 7 -1 2 -3
4 0 7 2 -3 -1
4 0 7 2 -1 -3
4 2 -3 -1 0 7
4 2 -3 -1 7 0
4 2 -3 0 -1 7
4 2 -3 0 7 -1
4 2 -3 7 -1 0
4 2 -3 7 0 -1
4 2 -1 -3 0 7
4 2 -1 -3 7 0
4 2 -1 0 -3 7
4 2 -1 0 7 -3
4 2 -1 7 -3 0
4 2 -1 7 0 -3
4 2 0 -3 -1 7
4 2 0 -3 7 -1
4 2 0 -1 -3 7
4 2 0 -1 7 -3
4 2 0 7 -3 -1
4 2 0 7 -1 -3
4 2 7 -3 -1 0
4 2 7 -3 0 -1
4 2 7 -1 -3 0
4 2 7 -1 0 -3
4 2 7 0 -3 -1
4 2 7 0 -1 -3
4 7 -3 -1 0 2
4 7 -3 -1 2 0
4 7 -3 0 -1 2
4 7 -3 0 2 -1
4 7 -3 2 -1 0
4 7 -3 2 0 -1
4 7 -1 -3 0 2
4 7 -1 -3 2 0
4 7 -1 0 -3 2
4 7 -1 0 2 -3
4 7 -1 2 -3 0
4 7 -1 2 0 -3
4 7 0 -3 -1 2
4 7 0 -3 2 -1
4 7 0 -1 -3 2
4 7 0 -1 2 -3
4 7 0 2 -3 -1
4 7 0 2 -1 -3
4 7 2 -3 -1 0
4 7 2 -3 0 -1
4 7 2 -1 -3 0
4 7 2 -1 0 -3
4 7 2 0 -3 -1
4 7 2 0 -1 -3
7 -3 -1 0 2 4
7 -3 -1 0 4 2
7 -3 -1 2 0 4
7 -3 -1 2 4 0
7 -3 -1 4 0 2
7 -3 -1 4 2 0
7 -3 0 -1 2 4
7 -3 0 -1 4 2
7 -3 0 2 -1 4
7 -3 0 2 4 -1
7 -3 0 4 -1 2
7 -3 0 4 2 -1
7 -3 2 -1 0 4
7 -3 2 -1 4 0
7 -3 2 0 -1 4
7 -3 2 0 4 -1
7 -3 2 4 -1 0
7 -3 2 4 0 -1
7 -3 4 -1 0 2
7 -3 4 -1 2 0
7 -3 4 0 -1 2
7 -3 4 0 2 -1
7 -3 4 2 -1 0
7 -3 4 2 0 -1
7 -1 -3 0 2 4
7 -1 -3 0 4 2
7 -1 -3 2 0 4
7 -1 -3 2 4 0
7 -1 -3 4 0 2
7 -1 -3 4 2 0
7 -1 0 -3 2 4
7 -1 0 -3 4 2
7 -1 0 2 -3 4
7 -1 0 2 4 -3
7 -1 0 4 -3 2
7 -1 0 4 2 -3
7 -1 2 -3 0 4
7 -1 2 -3 4 0
7 -1 2 0 -3 4
7 -1 2 0 4 -3
7 -1 2 4 -3 0
7 -1 2 4 0 -3
7 -1 4 -3 0 2
7 -1 4 -3 2 0
7 -1 4 0 -3 2
7 -1 4 0 2 -3
7 -1 4 2 -3 0
7 -1 4 2 0 -3
7 0 -3 -1 2 4
7 0 -3 -1 4 2
7 0 -3 2 -1 4
7 0 -3 2 4 -1
7 0 -3 4 -1 2
7 0 -3 4 2 -1
7 0 -1 -3 2 4
7 0 -1 -3 4 2
7 0 -1 2 -3 4
7 0 -1 2 4 -3
7 0 -1 4 -3 2
7 0 -1 4 2 -3
7 0 2 -3 -1 4
7 0 2 -3 4 -1
7 0 2 -1 -3 4
7 0 2 -1 4 -3
7 0 2 4 -3 -1
7 0 2 4 -1 -3
7 0 4 -3 -1 2
7 0 4 -3 2 -1
7 0 4 -1 -3 2
7 0 4 -1 2 -3
7 0 4 2 -3 -1
7 0 4 2 -1 -3
7 2 -3 -1 0 4
7 2 -3 -1 4 0
7 2 -3 0 -1 4
7 2 -3 0 4 -1
7 2 -3 4 -1 0
7 2 -3 4 0 -1
7 2 -1 -3 0 4
7 2 -1 -3 4 0
7 2 -1 0 -3 4
7 2 -1 0 4 -3
7 2 -1 4 -3 0
7 2 -1 4 0 -3
7 2 0 -3 -1 4
7 2 0 -3 4 -1
7 2 0 -1 -3 4
7 2 0 -1 4 -3
7 2 0 4 -3 -1
7 2 0 4 -1 -3
7 2 4 -3 -1 0
7 2 4 -3 0 -1
7 2 4 -1 -3 0
7 2 4 -1 0 -3
7 2 4 0 -3 -1
7 2 4 0 -1 -3
7 4 -3 -1 0 2
7 4 -3 -1 2 0
7 4 -3 0 -1 2
7 4 -3 0 2 -1
7 4 -3 2 -1 0
7 4 -3 2 0 -1
7 4 -1 -3 0 2
7 4 -1 -3 2 0
7 4 -1 0 -3 2
7 4 -1 0 2 -3
7 4 -1 2 -3 0
7 4 -1 2 0 -3
7 4 0 -3 -1 2
7 4 0 -3 2 -1
7 4 0 -1 -3 2
7 4 0 -1 2 -3
7 4 0 2 -3 -1
7 4 0 2 -1 -3
7 4 2 -3 -1 0
7 4 2 -3 0 -1
7 4 2 -1 -3 0
7 4 2 -1 0 -3
7 4 2 0 -3 -1
7 4 2 0 -1 -3$ex$),
    ('01H100000000000000055E0001', $sl$permutations$sl$, 'edge', 1, $in$1
42
$in$, $ex$42$ex$),
    ('01H100000000000000055E0002', $sl$permutations$sl$, 'edge', 2, $in$2
10 -10
$in$, $ex$-10 10
10 -10$ex$),
    ('01H100000000000000055E0003', $sl$permutations$sl$, 'edge', 3, $in$6
-100 100 -50 50 -1 1
$in$, $ex$-100 -50 -1 1 50 100
-100 -50 -1 1 100 50
-100 -50 -1 50 1 100
-100 -50 -1 50 100 1
-100 -50 -1 100 1 50
-100 -50 -1 100 50 1
-100 -50 1 -1 50 100
-100 -50 1 -1 100 50
-100 -50 1 50 -1 100
-100 -50 1 50 100 -1
-100 -50 1 100 -1 50
-100 -50 1 100 50 -1
-100 -50 50 -1 1 100
-100 -50 50 -1 100 1
-100 -50 50 1 -1 100
-100 -50 50 1 100 -1
-100 -50 50 100 -1 1
-100 -50 50 100 1 -1
-100 -50 100 -1 1 50
-100 -50 100 -1 50 1
-100 -50 100 1 -1 50
-100 -50 100 1 50 -1
-100 -50 100 50 -1 1
-100 -50 100 50 1 -1
-100 -1 -50 1 50 100
-100 -1 -50 1 100 50
-100 -1 -50 50 1 100
-100 -1 -50 50 100 1
-100 -1 -50 100 1 50
-100 -1 -50 100 50 1
-100 -1 1 -50 50 100
-100 -1 1 -50 100 50
-100 -1 1 50 -50 100
-100 -1 1 50 100 -50
-100 -1 1 100 -50 50
-100 -1 1 100 50 -50
-100 -1 50 -50 1 100
-100 -1 50 -50 100 1
-100 -1 50 1 -50 100
-100 -1 50 1 100 -50
-100 -1 50 100 -50 1
-100 -1 50 100 1 -50
-100 -1 100 -50 1 50
-100 -1 100 -50 50 1
-100 -1 100 1 -50 50
-100 -1 100 1 50 -50
-100 -1 100 50 -50 1
-100 -1 100 50 1 -50
-100 1 -50 -1 50 100
-100 1 -50 -1 100 50
-100 1 -50 50 -1 100
-100 1 -50 50 100 -1
-100 1 -50 100 -1 50
-100 1 -50 100 50 -1
-100 1 -1 -50 50 100
-100 1 -1 -50 100 50
-100 1 -1 50 -50 100
-100 1 -1 50 100 -50
-100 1 -1 100 -50 50
-100 1 -1 100 50 -50
-100 1 50 -50 -1 100
-100 1 50 -50 100 -1
-100 1 50 -1 -50 100
-100 1 50 -1 100 -50
-100 1 50 100 -50 -1
-100 1 50 100 -1 -50
-100 1 100 -50 -1 50
-100 1 100 -50 50 -1
-100 1 100 -1 -50 50
-100 1 100 -1 50 -50
-100 1 100 50 -50 -1
-100 1 100 50 -1 -50
-100 50 -50 -1 1 100
-100 50 -50 -1 100 1
-100 50 -50 1 -1 100
-100 50 -50 1 100 -1
-100 50 -50 100 -1 1
-100 50 -50 100 1 -1
-100 50 -1 -50 1 100
-100 50 -1 -50 100 1
-100 50 -1 1 -50 100
-100 50 -1 1 100 -50
-100 50 -1 100 -50 1
-100 50 -1 100 1 -50
-100 50 1 -50 -1 100
-100 50 1 -50 100 -1
-100 50 1 -1 -50 100
-100 50 1 -1 100 -50
-100 50 1 100 -50 -1
-100 50 1 100 -1 -50
-100 50 100 -50 -1 1
-100 50 100 -50 1 -1
-100 50 100 -1 -50 1
-100 50 100 -1 1 -50
-100 50 100 1 -50 -1
-100 50 100 1 -1 -50
-100 100 -50 -1 1 50
-100 100 -50 -1 50 1
-100 100 -50 1 -1 50
-100 100 -50 1 50 -1
-100 100 -50 50 -1 1
-100 100 -50 50 1 -1
-100 100 -1 -50 1 50
-100 100 -1 -50 50 1
-100 100 -1 1 -50 50
-100 100 -1 1 50 -50
-100 100 -1 50 -50 1
-100 100 -1 50 1 -50
-100 100 1 -50 -1 50
-100 100 1 -50 50 -1
-100 100 1 -1 -50 50
-100 100 1 -1 50 -50
-100 100 1 50 -50 -1
-100 100 1 50 -1 -50
-100 100 50 -50 -1 1
-100 100 50 -50 1 -1
-100 100 50 -1 -50 1
-100 100 50 -1 1 -50
-100 100 50 1 -50 -1
-100 100 50 1 -1 -50
-50 -100 -1 1 50 100
-50 -100 -1 1 100 50
-50 -100 -1 50 1 100
-50 -100 -1 50 100 1
-50 -100 -1 100 1 50
-50 -100 -1 100 50 1
-50 -100 1 -1 50 100
-50 -100 1 -1 100 50
-50 -100 1 50 -1 100
-50 -100 1 50 100 -1
-50 -100 1 100 -1 50
-50 -100 1 100 50 -1
-50 -100 50 -1 1 100
-50 -100 50 -1 100 1
-50 -100 50 1 -1 100
-50 -100 50 1 100 -1
-50 -100 50 100 -1 1
-50 -100 50 100 1 -1
-50 -100 100 -1 1 50
-50 -100 100 -1 50 1
-50 -100 100 1 -1 50
-50 -100 100 1 50 -1
-50 -100 100 50 -1 1
-50 -100 100 50 1 -1
-50 -1 -100 1 50 100
-50 -1 -100 1 100 50
-50 -1 -100 50 1 100
-50 -1 -100 50 100 1
-50 -1 -100 100 1 50
-50 -1 -100 100 50 1
-50 -1 1 -100 50 100
-50 -1 1 -100 100 50
-50 -1 1 50 -100 100
-50 -1 1 50 100 -100
-50 -1 1 100 -100 50
-50 -1 1 100 50 -100
-50 -1 50 -100 1 100
-50 -1 50 -100 100 1
-50 -1 50 1 -100 100
-50 -1 50 1 100 -100
-50 -1 50 100 -100 1
-50 -1 50 100 1 -100
-50 -1 100 -100 1 50
-50 -1 100 -100 50 1
-50 -1 100 1 -100 50
-50 -1 100 1 50 -100
-50 -1 100 50 -100 1
-50 -1 100 50 1 -100
-50 1 -100 -1 50 100
-50 1 -100 -1 100 50
-50 1 -100 50 -1 100
-50 1 -100 50 100 -1
-50 1 -100 100 -1 50
-50 1 -100 100 50 -1
-50 1 -1 -100 50 100
-50 1 -1 -100 100 50
-50 1 -1 50 -100 100
-50 1 -1 50 100 -100
-50 1 -1 100 -100 50
-50 1 -1 100 50 -100
-50 1 50 -100 -1 100
-50 1 50 -100 100 -1
-50 1 50 -1 -100 100
-50 1 50 -1 100 -100
-50 1 50 100 -100 -1
-50 1 50 100 -1 -100
-50 1 100 -100 -1 50
-50 1 100 -100 50 -1
-50 1 100 -1 -100 50
-50 1 100 -1 50 -100
-50 1 100 50 -100 -1
-50 1 100 50 -1 -100
-50 50 -100 -1 1 100
-50 50 -100 -1 100 1
-50 50 -100 1 -1 100
-50 50 -100 1 100 -1
-50 50 -100 100 -1 1
-50 50 -100 100 1 -1
-50 50 -1 -100 1 100
-50 50 -1 -100 100 1
-50 50 -1 1 -100 100
-50 50 -1 1 100 -100
-50 50 -1 100 -100 1
-50 50 -1 100 1 -100
-50 50 1 -100 -1 100
-50 50 1 -100 100 -1
-50 50 1 -1 -100 100
-50 50 1 -1 100 -100
-50 50 1 100 -100 -1
-50 50 1 100 -1 -100
-50 50 100 -100 -1 1
-50 50 100 -100 1 -1
-50 50 100 -1 -100 1
-50 50 100 -1 1 -100
-50 50 100 1 -100 -1
-50 50 100 1 -1 -100
-50 100 -100 -1 1 50
-50 100 -100 -1 50 1
-50 100 -100 1 -1 50
-50 100 -100 1 50 -1
-50 100 -100 50 -1 1
-50 100 -100 50 1 -1
-50 100 -1 -100 1 50
-50 100 -1 -100 50 1
-50 100 -1 1 -100 50
-50 100 -1 1 50 -100
-50 100 -1 50 -100 1
-50 100 -1 50 1 -100
-50 100 1 -100 -1 50
-50 100 1 -100 50 -1
-50 100 1 -1 -100 50
-50 100 1 -1 50 -100
-50 100 1 50 -100 -1
-50 100 1 50 -1 -100
-50 100 50 -100 -1 1
-50 100 50 -100 1 -1
-50 100 50 -1 -100 1
-50 100 50 -1 1 -100
-50 100 50 1 -100 -1
-50 100 50 1 -1 -100
-1 -100 -50 1 50 100
-1 -100 -50 1 100 50
-1 -100 -50 50 1 100
-1 -100 -50 50 100 1
-1 -100 -50 100 1 50
-1 -100 -50 100 50 1
-1 -100 1 -50 50 100
-1 -100 1 -50 100 50
-1 -100 1 50 -50 100
-1 -100 1 50 100 -50
-1 -100 1 100 -50 50
-1 -100 1 100 50 -50
-1 -100 50 -50 1 100
-1 -100 50 -50 100 1
-1 -100 50 1 -50 100
-1 -100 50 1 100 -50
-1 -100 50 100 -50 1
-1 -100 50 100 1 -50
-1 -100 100 -50 1 50
-1 -100 100 -50 50 1
-1 -100 100 1 -50 50
-1 -100 100 1 50 -50
-1 -100 100 50 -50 1
-1 -100 100 50 1 -50
-1 -50 -100 1 50 100
-1 -50 -100 1 100 50
-1 -50 -100 50 1 100
-1 -50 -100 50 100 1
-1 -50 -100 100 1 50
-1 -50 -100 100 50 1
-1 -50 1 -100 50 100
-1 -50 1 -100 100 50
-1 -50 1 50 -100 100
-1 -50 1 50 100 -100
-1 -50 1 100 -100 50
-1 -50 1 100 50 -100
-1 -50 50 -100 1 100
-1 -50 50 -100 100 1
-1 -50 50 1 -100 100
-1 -50 50 1 100 -100
-1 -50 50 100 -100 1
-1 -50 50 100 1 -100
-1 -50 100 -100 1 50
-1 -50 100 -100 50 1
-1 -50 100 1 -100 50
-1 -50 100 1 50 -100
-1 -50 100 50 -100 1
-1 -50 100 50 1 -100
-1 1 -100 -50 50 100
-1 1 -100 -50 100 50
-1 1 -100 50 -50 100
-1 1 -100 50 100 -50
-1 1 -100 100 -50 50
-1 1 -100 100 50 -50
-1 1 -50 -100 50 100
-1 1 -50 -100 100 50
-1 1 -50 50 -100 100
-1 1 -50 50 100 -100
-1 1 -50 100 -100 50
-1 1 -50 100 50 -100
-1 1 50 -100 -50 100
-1 1 50 -100 100 -50
-1 1 50 -50 -100 100
-1 1 50 -50 100 -100
-1 1 50 100 -100 -50
-1 1 50 100 -50 -100
-1 1 100 -100 -50 50
-1 1 100 -100 50 -50
-1 1 100 -50 -100 50
-1 1 100 -50 50 -100
-1 1 100 50 -100 -50
-1 1 100 50 -50 -100
-1 50 -100 -50 1 100
-1 50 -100 -50 100 1
-1 50 -100 1 -50 100
-1 50 -100 1 100 -50
-1 50 -100 100 -50 1
-1 50 -100 100 1 -50
-1 50 -50 -100 1 100
-1 50 -50 -100 100 1
-1 50 -50 1 -100 100
-1 50 -50 1 100 -100
-1 50 -50 100 -100 1
-1 50 -50 100 1 -100
-1 50 1 -100 -50 100
-1 50 1 -100 100 -50
-1 50 1 -50 -100 100
-1 50 1 -50 100 -100
-1 50 1 100 -100 -50
-1 50 1 100 -50 -100
-1 50 100 -100 -50 1
-1 50 100 -100 1 -50
-1 50 100 -50 -100 1
-1 50 100 -50 1 -100
-1 50 100 1 -100 -50
-1 50 100 1 -50 -100
-1 100 -100 -50 1 50
-1 100 -100 -50 50 1
-1 100 -100 1 -50 50
-1 100 -100 1 50 -50
-1 100 -100 50 -50 1
-1 100 -100 50 1 -50
-1 100 -50 -100 1 50
-1 100 -50 -100 50 1
-1 100 -50 1 -100 50
-1 100 -50 1 50 -100
-1 100 -50 50 -100 1
-1 100 -50 50 1 -100
-1 100 1 -100 -50 50
-1 100 1 -100 50 -50
-1 100 1 -50 -100 50
-1 100 1 -50 50 -100
-1 100 1 50 -100 -50
-1 100 1 50 -50 -100
-1 100 50 -100 -50 1
-1 100 50 -100 1 -50
-1 100 50 -50 -100 1
-1 100 50 -50 1 -100
-1 100 50 1 -100 -50
-1 100 50 1 -50 -100
1 -100 -50 -1 50 100
1 -100 -50 -1 100 50
1 -100 -50 50 -1 100
1 -100 -50 50 100 -1
1 -100 -50 100 -1 50
1 -100 -50 100 50 -1
1 -100 -1 -50 50 100
1 -100 -1 -50 100 50
1 -100 -1 50 -50 100
1 -100 -1 50 100 -50
1 -100 -1 100 -50 50
1 -100 -1 100 50 -50
1 -100 50 -50 -1 100
1 -100 50 -50 100 -1
1 -100 50 -1 -50 100
1 -100 50 -1 100 -50
1 -100 50 100 -50 -1
1 -100 50 100 -1 -50
1 -100 100 -50 -1 50
1 -100 100 -50 50 -1
1 -100 100 -1 -50 50
1 -100 100 -1 50 -50
1 -100 100 50 -50 -1
1 -100 100 50 -1 -50
1 -50 -100 -1 50 100
1 -50 -100 -1 100 50
1 -50 -100 50 -1 100
1 -50 -100 50 100 -1
1 -50 -100 100 -1 50
1 -50 -100 100 50 -1
1 -50 -1 -100 50 100
1 -50 -1 -100 100 50
1 -50 -1 50 -100 100
1 -50 -1 50 100 -100
1 -50 -1 100 -100 50
1 -50 -1 100 50 -100
1 -50 50 -100 -1 100
1 -50 50 -100 100 -1
1 -50 50 -1 -100 100
1 -50 50 -1 100 -100
1 -50 50 100 -100 -1
1 -50 50 100 -1 -100
1 -50 100 -100 -1 50
1 -50 100 -100 50 -1
1 -50 100 -1 -100 50
1 -50 100 -1 50 -100
1 -50 100 50 -100 -1
1 -50 100 50 -1 -100
1 -1 -100 -50 50 100
1 -1 -100 -50 100 50
1 -1 -100 50 -50 100
1 -1 -100 50 100 -50
1 -1 -100 100 -50 50
1 -1 -100 100 50 -50
1 -1 -50 -100 50 100
1 -1 -50 -100 100 50
1 -1 -50 50 -100 100
1 -1 -50 50 100 -100
1 -1 -50 100 -100 50
1 -1 -50 100 50 -100
1 -1 50 -100 -50 100
1 -1 50 -100 100 -50
1 -1 50 -50 -100 100
1 -1 50 -50 100 -100
1 -1 50 100 -100 -50
1 -1 50 100 -50 -100
1 -1 100 -100 -50 50
1 -1 100 -100 50 -50
1 -1 100 -50 -100 50
1 -1 100 -50 50 -100
1 -1 100 50 -100 -50
1 -1 100 50 -50 -100
1 50 -100 -50 -1 100
1 50 -100 -50 100 -1
1 50 -100 -1 -50 100
1 50 -100 -1 100 -50
1 50 -100 100 -50 -1
1 50 -100 100 -1 -50
1 50 -50 -100 -1 100
1 50 -50 -100 100 -1
1 50 -50 -1 -100 100
1 50 -50 -1 100 -100
1 50 -50 100 -100 -1
1 50 -50 100 -1 -100
1 50 -1 -100 -50 100
1 50 -1 -100 100 -50
1 50 -1 -50 -100 100
1 50 -1 -50 100 -100
1 50 -1 100 -100 -50
1 50 -1 100 -50 -100
1 50 100 -100 -50 -1
1 50 100 -100 -1 -50
1 50 100 -50 -100 -1
1 50 100 -50 -1 -100
1 50 100 -1 -100 -50
1 50 100 -1 -50 -100
1 100 -100 -50 -1 50
1 100 -100 -50 50 -1
1 100 -100 -1 -50 50
1 100 -100 -1 50 -50
1 100 -100 50 -50 -1
1 100 -100 50 -1 -50
1 100 -50 -100 -1 50
1 100 -50 -100 50 -1
1 100 -50 -1 -100 50
1 100 -50 -1 50 -100
1 100 -50 50 -100 -1
1 100 -50 50 -1 -100
1 100 -1 -100 -50 50
1 100 -1 -100 50 -50
1 100 -1 -50 -100 50
1 100 -1 -50 50 -100
1 100 -1 50 -100 -50
1 100 -1 50 -50 -100
1 100 50 -100 -50 -1
1 100 50 -100 -1 -50
1 100 50 -50 -100 -1
1 100 50 -50 -1 -100
1 100 50 -1 -100 -50
1 100 50 -1 -50 -100
50 -100 -50 -1 1 100
50 -100 -50 -1 100 1
50 -100 -50 1 -1 100
50 -100 -50 1 100 -1
50 -100 -50 100 -1 1
50 -100 -50 100 1 -1
50 -100 -1 -50 1 100
50 -100 -1 -50 100 1
50 -100 -1 1 -50 100
50 -100 -1 1 100 -50
50 -100 -1 100 -50 1
50 -100 -1 100 1 -50
50 -100 1 -50 -1 100
50 -100 1 -50 100 -1
50 -100 1 -1 -50 100
50 -100 1 -1 100 -50
50 -100 1 100 -50 -1
50 -100 1 100 -1 -50
50 -100 100 -50 -1 1
50 -100 100 -50 1 -1
50 -100 100 -1 -50 1
50 -100 100 -1 1 -50
50 -100 100 1 -50 -1
50 -100 100 1 -1 -50
50 -50 -100 -1 1 100
50 -50 -100 -1 100 1
50 -50 -100 1 -1 100
50 -50 -100 1 100 -1
50 -50 -100 100 -1 1
50 -50 -100 100 1 -1
50 -50 -1 -100 1 100
50 -50 -1 -100 100 1
50 -50 -1 1 -100 100
50 -50 -1 1 100 -100
50 -50 -1 100 -100 1
50 -50 -1 100 1 -100
50 -50 1 -100 -1 100
50 -50 1 -100 100 -1
50 -50 1 -1 -100 100
50 -50 1 -1 100 -100
50 -50 1 100 -100 -1
50 -50 1 100 -1 -100
50 -50 100 -100 -1 1
50 -50 100 -100 1 -1
50 -50 100 -1 -100 1
50 -50 100 -1 1 -100
50 -50 100 1 -100 -1
50 -50 100 1 -1 -100
50 -1 -100 -50 1 100
50 -1 -100 -50 100 1
50 -1 -100 1 -50 100
50 -1 -100 1 100 -50
50 -1 -100 100 -50 1
50 -1 -100 100 1 -50
50 -1 -50 -100 1 100
50 -1 -50 -100 100 1
50 -1 -50 1 -100 100
50 -1 -50 1 100 -100
50 -1 -50 100 -100 1
50 -1 -50 100 1 -100
50 -1 1 -100 -50 100
50 -1 1 -100 100 -50
50 -1 1 -50 -100 100
50 -1 1 -50 100 -100
50 -1 1 100 -100 -50
50 -1 1 100 -50 -100
50 -1 100 -100 -50 1
50 -1 100 -100 1 -50
50 -1 100 -50 -100 1
50 -1 100 -50 1 -100
50 -1 100 1 -100 -50
50 -1 100 1 -50 -100
50 1 -100 -50 -1 100
50 1 -100 -50 100 -1
50 1 -100 -1 -50 100
50 1 -100 -1 100 -50
50 1 -100 100 -50 -1
50 1 -100 100 -1 -50
50 1 -50 -100 -1 100
50 1 -50 -100 100 -1
50 1 -50 -1 -100 100
50 1 -50 -1 100 -100
50 1 -50 100 -100 -1
50 1 -50 100 -1 -100
50 1 -1 -100 -50 100
50 1 -1 -100 100 -50
50 1 -1 -50 -100 100
50 1 -1 -50 100 -100
50 1 -1 100 -100 -50
50 1 -1 100 -50 -100
50 1 100 -100 -50 -1
50 1 100 -100 -1 -50
50 1 100 -50 -100 -1
50 1 100 -50 -1 -100
50 1 100 -1 -100 -50
50 1 100 -1 -50 -100
50 100 -100 -50 -1 1
50 100 -100 -50 1 -1
50 100 -100 -1 -50 1
50 100 -100 -1 1 -50
50 100 -100 1 -50 -1
50 100 -100 1 -1 -50
50 100 -50 -100 -1 1
50 100 -50 -100 1 -1
50 100 -50 -1 -100 1
50 100 -50 -1 1 -100
50 100 -50 1 -100 -1
50 100 -50 1 -1 -100
50 100 -1 -100 -50 1
50 100 -1 -100 1 -50
50 100 -1 -50 -100 1
50 100 -1 -50 1 -100
50 100 -1 1 -100 -50
50 100 -1 1 -50 -100
50 100 1 -100 -50 -1
50 100 1 -100 -1 -50
50 100 1 -50 -100 -1
50 100 1 -50 -1 -100
50 100 1 -1 -100 -50
50 100 1 -1 -50 -100
100 -100 -50 -1 1 50
100 -100 -50 -1 50 1
100 -100 -50 1 -1 50
100 -100 -50 1 50 -1
100 -100 -50 50 -1 1
100 -100 -50 50 1 -1
100 -100 -1 -50 1 50
100 -100 -1 -50 50 1
100 -100 -1 1 -50 50
100 -100 -1 1 50 -50
100 -100 -1 50 -50 1
100 -100 -1 50 1 -50
100 -100 1 -50 -1 50
100 -100 1 -50 50 -1
100 -100 1 -1 -50 50
100 -100 1 -1 50 -50
100 -100 1 50 -50 -1
100 -100 1 50 -1 -50
100 -100 50 -50 -1 1
100 -100 50 -50 1 -1
100 -100 50 -1 -50 1
100 -100 50 -1 1 -50
100 -100 50 1 -50 -1
100 -100 50 1 -1 -50
100 -50 -100 -1 1 50
100 -50 -100 -1 50 1
100 -50 -100 1 -1 50
100 -50 -100 1 50 -1
100 -50 -100 50 -1 1
100 -50 -100 50 1 -1
100 -50 -1 -100 1 50
100 -50 -1 -100 50 1
100 -50 -1 1 -100 50
100 -50 -1 1 50 -100
100 -50 -1 50 -100 1
100 -50 -1 50 1 -100
100 -50 1 -100 -1 50
100 -50 1 -100 50 -1
100 -50 1 -1 -100 50
100 -50 1 -1 50 -100
100 -50 1 50 -100 -1
100 -50 1 50 -1 -100
100 -50 50 -100 -1 1
100 -50 50 -100 1 -1
100 -50 50 -1 -100 1
100 -50 50 -1 1 -100
100 -50 50 1 -100 -1
100 -50 50 1 -1 -100
100 -1 -100 -50 1 50
100 -1 -100 -50 50 1
100 -1 -100 1 -50 50
100 -1 -100 1 50 -50
100 -1 -100 50 -50 1
100 -1 -100 50 1 -50
100 -1 -50 -100 1 50
100 -1 -50 -100 50 1
100 -1 -50 1 -100 50
100 -1 -50 1 50 -100
100 -1 -50 50 -100 1
100 -1 -50 50 1 -100
100 -1 1 -100 -50 50
100 -1 1 -100 50 -50
100 -1 1 -50 -100 50
100 -1 1 -50 50 -100
100 -1 1 50 -100 -50
100 -1 1 50 -50 -100
100 -1 50 -100 -50 1
100 -1 50 -100 1 -50
100 -1 50 -50 -100 1
100 -1 50 -50 1 -100
100 -1 50 1 -100 -50
100 -1 50 1 -50 -100
100 1 -100 -50 -1 50
100 1 -100 -50 50 -1
100 1 -100 -1 -50 50
100 1 -100 -1 50 -50
100 1 -100 50 -50 -1
100 1 -100 50 -1 -50
100 1 -50 -100 -1 50
100 1 -50 -100 50 -1
100 1 -50 -1 -100 50
100 1 -50 -1 50 -100
100 1 -50 50 -100 -1
100 1 -50 50 -1 -100
100 1 -1 -100 -50 50
100 1 -1 -100 50 -50
100 1 -1 -50 -100 50
100 1 -1 -50 50 -100
100 1 -1 50 -100 -50
100 1 -1 50 -50 -100
100 1 50 -100 -50 -1
100 1 50 -100 -1 -50
100 1 50 -50 -100 -1
100 1 50 -50 -1 -100
100 1 50 -1 -100 -50
100 1 50 -1 -50 -100
100 50 -100 -50 -1 1
100 50 -100 -50 1 -1
100 50 -100 -1 -50 1
100 50 -100 -1 1 -50
100 50 -100 1 -50 -1
100 50 -100 1 -1 -50
100 50 -50 -100 -1 1
100 50 -50 -100 1 -1
100 50 -50 -1 -100 1
100 50 -50 -1 1 -100
100 50 -50 1 -100 -1
100 50 -50 1 -1 -100
100 50 -1 -100 -50 1
100 50 -1 -100 1 -50
100 50 -1 -50 -100 1
100 50 -1 -50 1 -100
100 50 -1 1 -100 -50
100 50 -1 1 -50 -100
100 50 1 -100 -50 -1
100 50 1 -100 -1 -50
100 50 1 -50 -100 -1
100 50 1 -50 -1 -100
100 50 1 -1 -100 -50
100 50 1 -1 -50 -100$ex$),
    ('01H100000000000000056S0001', $sl$subsets$sl$, 'sample', 1, $in$3
1 2 3
$in$, $ex$EMPTY
1
1 2
1 2 3
1 3
2
2 3
3$ex$),
    ('01H100000000000000056S0002', $sl$subsets$sl$, 'sample', 2, $in$1
0
$in$, $ex$EMPTY
0$ex$),
    ('01H100000000000000056H0001', $sl$subsets$sl$, 'hidden', 1, $in$3
3 -2 10
$in$, $ex$EMPTY
-2
-2 3
-2 3 10
-2 10
3
3 10
10$ex$),
    ('01H100000000000000056H0002', $sl$subsets$sl$, 'hidden', 2, $in$4
-10 -5 0 5
$in$, $ex$EMPTY
-10
-10 -5
-10 -5 0
-10 -5 0 5
-10 -5 5
-10 0
-10 0 5
-10 5
-5
-5 0
-5 0 5
-5 5
0
0 5
5$ex$),
    ('01H100000000000000056H0003', $sl$subsets$sl$, 'hidden', 3, $in$5
9 1 7 3 5
$in$, $ex$EMPTY
1
1 3
1 3 5
1 3 5 7
1 3 5 7 9
1 3 5 9
1 3 7
1 3 7 9
1 3 9
1 5
1 5 7
1 5 7 9
1 5 9
1 7
1 7 9
1 9
3
3 5
3 5 7
3 5 7 9
3 5 9
3 7
3 7 9
3 9
5
5 7
5 7 9
5 9
7
7 9
9$ex$),
    ('01H100000000000000056H0004', $sl$subsets$sl$, 'hidden', 4, $in$8
8 4 2 6 1 5 3 7
$in$, $ex$EMPTY
1
1 2
1 2 3
1 2 3 4
1 2 3 4 5
1 2 3 4 5 6
1 2 3 4 5 6 7
1 2 3 4 5 6 7 8
1 2 3 4 5 6 8
1 2 3 4 5 7
1 2 3 4 5 7 8
1 2 3 4 5 8
1 2 3 4 6
1 2 3 4 6 7
1 2 3 4 6 7 8
1 2 3 4 6 8
1 2 3 4 7
1 2 3 4 7 8
1 2 3 4 8
1 2 3 5
1 2 3 5 6
1 2 3 5 6 7
1 2 3 5 6 7 8
1 2 3 5 6 8
1 2 3 5 7
1 2 3 5 7 8
1 2 3 5 8
1 2 3 6
1 2 3 6 7
1 2 3 6 7 8
1 2 3 6 8
1 2 3 7
1 2 3 7 8
1 2 3 8
1 2 4
1 2 4 5
1 2 4 5 6
1 2 4 5 6 7
1 2 4 5 6 7 8
1 2 4 5 6 8
1 2 4 5 7
1 2 4 5 7 8
1 2 4 5 8
1 2 4 6
1 2 4 6 7
1 2 4 6 7 8
1 2 4 6 8
1 2 4 7
1 2 4 7 8
1 2 4 8
1 2 5
1 2 5 6
1 2 5 6 7
1 2 5 6 7 8
1 2 5 6 8
1 2 5 7
1 2 5 7 8
1 2 5 8
1 2 6
1 2 6 7
1 2 6 7 8
1 2 6 8
1 2 7
1 2 7 8
1 2 8
1 3
1 3 4
1 3 4 5
1 3 4 5 6
1 3 4 5 6 7
1 3 4 5 6 7 8
1 3 4 5 6 8
1 3 4 5 7
1 3 4 5 7 8
1 3 4 5 8
1 3 4 6
1 3 4 6 7
1 3 4 6 7 8
1 3 4 6 8
1 3 4 7
1 3 4 7 8
1 3 4 8
1 3 5
1 3 5 6
1 3 5 6 7
1 3 5 6 7 8
1 3 5 6 8
1 3 5 7
1 3 5 7 8
1 3 5 8
1 3 6
1 3 6 7
1 3 6 7 8
1 3 6 8
1 3 7
1 3 7 8
1 3 8
1 4
1 4 5
1 4 5 6
1 4 5 6 7
1 4 5 6 7 8
1 4 5 6 8
1 4 5 7
1 4 5 7 8
1 4 5 8
1 4 6
1 4 6 7
1 4 6 7 8
1 4 6 8
1 4 7
1 4 7 8
1 4 8
1 5
1 5 6
1 5 6 7
1 5 6 7 8
1 5 6 8
1 5 7
1 5 7 8
1 5 8
1 6
1 6 7
1 6 7 8
1 6 8
1 7
1 7 8
1 8
2
2 3
2 3 4
2 3 4 5
2 3 4 5 6
2 3 4 5 6 7
2 3 4 5 6 7 8
2 3 4 5 6 8
2 3 4 5 7
2 3 4 5 7 8
2 3 4 5 8
2 3 4 6
2 3 4 6 7
2 3 4 6 7 8
2 3 4 6 8
2 3 4 7
2 3 4 7 8
2 3 4 8
2 3 5
2 3 5 6
2 3 5 6 7
2 3 5 6 7 8
2 3 5 6 8
2 3 5 7
2 3 5 7 8
2 3 5 8
2 3 6
2 3 6 7
2 3 6 7 8
2 3 6 8
2 3 7
2 3 7 8
2 3 8
2 4
2 4 5
2 4 5 6
2 4 5 6 7
2 4 5 6 7 8
2 4 5 6 8
2 4 5 7
2 4 5 7 8
2 4 5 8
2 4 6
2 4 6 7
2 4 6 7 8
2 4 6 8
2 4 7
2 4 7 8
2 4 8
2 5
2 5 6
2 5 6 7
2 5 6 7 8
2 5 6 8
2 5 7
2 5 7 8
2 5 8
2 6
2 6 7
2 6 7 8
2 6 8
2 7
2 7 8
2 8
3
3 4
3 4 5
3 4 5 6
3 4 5 6 7
3 4 5 6 7 8
3 4 5 6 8
3 4 5 7
3 4 5 7 8
3 4 5 8
3 4 6
3 4 6 7
3 4 6 7 8
3 4 6 8
3 4 7
3 4 7 8
3 4 8
3 5
3 5 6
3 5 6 7
3 5 6 7 8
3 5 6 8
3 5 7
3 5 7 8
3 5 8
3 6
3 6 7
3 6 7 8
3 6 8
3 7
3 7 8
3 8
4
4 5
4 5 6
4 5 6 7
4 5 6 7 8
4 5 6 8
4 5 7
4 5 7 8
4 5 8
4 6
4 6 7
4 6 7 8
4 6 8
4 7
4 7 8
4 8
5
5 6
5 6 7
5 6 7 8
5 6 8
5 7
5 7 8
5 8
6
6 7
6 7 8
6 8
7
7 8
8$ex$),
    ('01H100000000000000056E0001', $sl$subsets$sl$, 'edge', 1, $in$1
-10
$in$, $ex$EMPTY
-10$ex$),
    ('01H100000000000000056E0002', $sl$subsets$sl$, 'edge', 2, $in$2
10 -10
$in$, $ex$EMPTY
-10
-10 10
10$ex$),
    ('01H100000000000000056E0003', $sl$subsets$sl$, 'edge', 3, $in$10
1 2 3 4 5 6 7 8 9 10
$in$, $ex$EMPTY
1
1 2
1 2 3
1 2 3 4
1 2 3 4 5
1 2 3 4 5 6
1 2 3 4 5 6 7
1 2 3 4 5 6 7 8
1 2 3 4 5 6 7 8 9
1 2 3 4 5 6 7 8 9 10
1 2 3 4 5 6 7 8 10
1 2 3 4 5 6 7 9
1 2 3 4 5 6 7 9 10
1 2 3 4 5 6 7 10
1 2 3 4 5 6 8
1 2 3 4 5 6 8 9
1 2 3 4 5 6 8 9 10
1 2 3 4 5 6 8 10
1 2 3 4 5 6 9
1 2 3 4 5 6 9 10
1 2 3 4 5 6 10
1 2 3 4 5 7
1 2 3 4 5 7 8
1 2 3 4 5 7 8 9
1 2 3 4 5 7 8 9 10
1 2 3 4 5 7 8 10
1 2 3 4 5 7 9
1 2 3 4 5 7 9 10
1 2 3 4 5 7 10
1 2 3 4 5 8
1 2 3 4 5 8 9
1 2 3 4 5 8 9 10
1 2 3 4 5 8 10
1 2 3 4 5 9
1 2 3 4 5 9 10
1 2 3 4 5 10
1 2 3 4 6
1 2 3 4 6 7
1 2 3 4 6 7 8
1 2 3 4 6 7 8 9
1 2 3 4 6 7 8 9 10
1 2 3 4 6 7 8 10
1 2 3 4 6 7 9
1 2 3 4 6 7 9 10
1 2 3 4 6 7 10
1 2 3 4 6 8
1 2 3 4 6 8 9
1 2 3 4 6 8 9 10
1 2 3 4 6 8 10
1 2 3 4 6 9
1 2 3 4 6 9 10
1 2 3 4 6 10
1 2 3 4 7
1 2 3 4 7 8
1 2 3 4 7 8 9
1 2 3 4 7 8 9 10
1 2 3 4 7 8 10
1 2 3 4 7 9
1 2 3 4 7 9 10
1 2 3 4 7 10
1 2 3 4 8
1 2 3 4 8 9
1 2 3 4 8 9 10
1 2 3 4 8 10
1 2 3 4 9
1 2 3 4 9 10
1 2 3 4 10
1 2 3 5
1 2 3 5 6
1 2 3 5 6 7
1 2 3 5 6 7 8
1 2 3 5 6 7 8 9
1 2 3 5 6 7 8 9 10
1 2 3 5 6 7 8 10
1 2 3 5 6 7 9
1 2 3 5 6 7 9 10
1 2 3 5 6 7 10
1 2 3 5 6 8
1 2 3 5 6 8 9
1 2 3 5 6 8 9 10
1 2 3 5 6 8 10
1 2 3 5 6 9
1 2 3 5 6 9 10
1 2 3 5 6 10
1 2 3 5 7
1 2 3 5 7 8
1 2 3 5 7 8 9
1 2 3 5 7 8 9 10
1 2 3 5 7 8 10
1 2 3 5 7 9
1 2 3 5 7 9 10
1 2 3 5 7 10
1 2 3 5 8
1 2 3 5 8 9
1 2 3 5 8 9 10
1 2 3 5 8 10
1 2 3 5 9
1 2 3 5 9 10
1 2 3 5 10
1 2 3 6
1 2 3 6 7
1 2 3 6 7 8
1 2 3 6 7 8 9
1 2 3 6 7 8 9 10
1 2 3 6 7 8 10
1 2 3 6 7 9
1 2 3 6 7 9 10
1 2 3 6 7 10
1 2 3 6 8
1 2 3 6 8 9
1 2 3 6 8 9 10
1 2 3 6 8 10
1 2 3 6 9
1 2 3 6 9 10
1 2 3 6 10
1 2 3 7
1 2 3 7 8
1 2 3 7 8 9
1 2 3 7 8 9 10
1 2 3 7 8 10
1 2 3 7 9
1 2 3 7 9 10
1 2 3 7 10
1 2 3 8
1 2 3 8 9
1 2 3 8 9 10
1 2 3 8 10
1 2 3 9
1 2 3 9 10
1 2 3 10
1 2 4
1 2 4 5
1 2 4 5 6
1 2 4 5 6 7
1 2 4 5 6 7 8
1 2 4 5 6 7 8 9
1 2 4 5 6 7 8 9 10
1 2 4 5 6 7 8 10
1 2 4 5 6 7 9
1 2 4 5 6 7 9 10
1 2 4 5 6 7 10
1 2 4 5 6 8
1 2 4 5 6 8 9
1 2 4 5 6 8 9 10
1 2 4 5 6 8 10
1 2 4 5 6 9
1 2 4 5 6 9 10
1 2 4 5 6 10
1 2 4 5 7
1 2 4 5 7 8
1 2 4 5 7 8 9
1 2 4 5 7 8 9 10
1 2 4 5 7 8 10
1 2 4 5 7 9
1 2 4 5 7 9 10
1 2 4 5 7 10
1 2 4 5 8
1 2 4 5 8 9
1 2 4 5 8 9 10
1 2 4 5 8 10
1 2 4 5 9
1 2 4 5 9 10
1 2 4 5 10
1 2 4 6
1 2 4 6 7
1 2 4 6 7 8
1 2 4 6 7 8 9
1 2 4 6 7 8 9 10
1 2 4 6 7 8 10
1 2 4 6 7 9
1 2 4 6 7 9 10
1 2 4 6 7 10
1 2 4 6 8
1 2 4 6 8 9
1 2 4 6 8 9 10
1 2 4 6 8 10
1 2 4 6 9
1 2 4 6 9 10
1 2 4 6 10
1 2 4 7
1 2 4 7 8
1 2 4 7 8 9
1 2 4 7 8 9 10
1 2 4 7 8 10
1 2 4 7 9
1 2 4 7 9 10
1 2 4 7 10
1 2 4 8
1 2 4 8 9
1 2 4 8 9 10
1 2 4 8 10
1 2 4 9
1 2 4 9 10
1 2 4 10
1 2 5
1 2 5 6
1 2 5 6 7
1 2 5 6 7 8
1 2 5 6 7 8 9
1 2 5 6 7 8 9 10
1 2 5 6 7 8 10
1 2 5 6 7 9
1 2 5 6 7 9 10
1 2 5 6 7 10
1 2 5 6 8
1 2 5 6 8 9
1 2 5 6 8 9 10
1 2 5 6 8 10
1 2 5 6 9
1 2 5 6 9 10
1 2 5 6 10
1 2 5 7
1 2 5 7 8
1 2 5 7 8 9
1 2 5 7 8 9 10
1 2 5 7 8 10
1 2 5 7 9
1 2 5 7 9 10
1 2 5 7 10
1 2 5 8
1 2 5 8 9
1 2 5 8 9 10
1 2 5 8 10
1 2 5 9
1 2 5 9 10
1 2 5 10
1 2 6
1 2 6 7
1 2 6 7 8
1 2 6 7 8 9
1 2 6 7 8 9 10
1 2 6 7 8 10
1 2 6 7 9
1 2 6 7 9 10
1 2 6 7 10
1 2 6 8
1 2 6 8 9
1 2 6 8 9 10
1 2 6 8 10
1 2 6 9
1 2 6 9 10
1 2 6 10
1 2 7
1 2 7 8
1 2 7 8 9
1 2 7 8 9 10
1 2 7 8 10
1 2 7 9
1 2 7 9 10
1 2 7 10
1 2 8
1 2 8 9
1 2 8 9 10
1 2 8 10
1 2 9
1 2 9 10
1 2 10
1 3
1 3 4
1 3 4 5
1 3 4 5 6
1 3 4 5 6 7
1 3 4 5 6 7 8
1 3 4 5 6 7 8 9
1 3 4 5 6 7 8 9 10
1 3 4 5 6 7 8 10
1 3 4 5 6 7 9
1 3 4 5 6 7 9 10
1 3 4 5 6 7 10
1 3 4 5 6 8
1 3 4 5 6 8 9
1 3 4 5 6 8 9 10
1 3 4 5 6 8 10
1 3 4 5 6 9
1 3 4 5 6 9 10
1 3 4 5 6 10
1 3 4 5 7
1 3 4 5 7 8
1 3 4 5 7 8 9
1 3 4 5 7 8 9 10
1 3 4 5 7 8 10
1 3 4 5 7 9
1 3 4 5 7 9 10
1 3 4 5 7 10
1 3 4 5 8
1 3 4 5 8 9
1 3 4 5 8 9 10
1 3 4 5 8 10
1 3 4 5 9
1 3 4 5 9 10
1 3 4 5 10
1 3 4 6
1 3 4 6 7
1 3 4 6 7 8
1 3 4 6 7 8 9
1 3 4 6 7 8 9 10
1 3 4 6 7 8 10
1 3 4 6 7 9
1 3 4 6 7 9 10
1 3 4 6 7 10
1 3 4 6 8
1 3 4 6 8 9
1 3 4 6 8 9 10
1 3 4 6 8 10
1 3 4 6 9
1 3 4 6 9 10
1 3 4 6 10
1 3 4 7
1 3 4 7 8
1 3 4 7 8 9
1 3 4 7 8 9 10
1 3 4 7 8 10
1 3 4 7 9
1 3 4 7 9 10
1 3 4 7 10
1 3 4 8
1 3 4 8 9
1 3 4 8 9 10
1 3 4 8 10
1 3 4 9
1 3 4 9 10
1 3 4 10
1 3 5
1 3 5 6
1 3 5 6 7
1 3 5 6 7 8
1 3 5 6 7 8 9
1 3 5 6 7 8 9 10
1 3 5 6 7 8 10
1 3 5 6 7 9
1 3 5 6 7 9 10
1 3 5 6 7 10
1 3 5 6 8
1 3 5 6 8 9
1 3 5 6 8 9 10
1 3 5 6 8 10
1 3 5 6 9
1 3 5 6 9 10
1 3 5 6 10
1 3 5 7
1 3 5 7 8
1 3 5 7 8 9
1 3 5 7 8 9 10
1 3 5 7 8 10
1 3 5 7 9
1 3 5 7 9 10
1 3 5 7 10
1 3 5 8
1 3 5 8 9
1 3 5 8 9 10
1 3 5 8 10
1 3 5 9
1 3 5 9 10
1 3 5 10
1 3 6
1 3 6 7
1 3 6 7 8
1 3 6 7 8 9
1 3 6 7 8 9 10
1 3 6 7 8 10
1 3 6 7 9
1 3 6 7 9 10
1 3 6 7 10
1 3 6 8
1 3 6 8 9
1 3 6 8 9 10
1 3 6 8 10
1 3 6 9
1 3 6 9 10
1 3 6 10
1 3 7
1 3 7 8
1 3 7 8 9
1 3 7 8 9 10
1 3 7 8 10
1 3 7 9
1 3 7 9 10
1 3 7 10
1 3 8
1 3 8 9
1 3 8 9 10
1 3 8 10
1 3 9
1 3 9 10
1 3 10
1 4
1 4 5
1 4 5 6
1 4 5 6 7
1 4 5 6 7 8
1 4 5 6 7 8 9
1 4 5 6 7 8 9 10
1 4 5 6 7 8 10
1 4 5 6 7 9
1 4 5 6 7 9 10
1 4 5 6 7 10
1 4 5 6 8
1 4 5 6 8 9
1 4 5 6 8 9 10
1 4 5 6 8 10
1 4 5 6 9
1 4 5 6 9 10
1 4 5 6 10
1 4 5 7
1 4 5 7 8
1 4 5 7 8 9
1 4 5 7 8 9 10
1 4 5 7 8 10
1 4 5 7 9
1 4 5 7 9 10
1 4 5 7 10
1 4 5 8
1 4 5 8 9
1 4 5 8 9 10
1 4 5 8 10
1 4 5 9
1 4 5 9 10
1 4 5 10
1 4 6
1 4 6 7
1 4 6 7 8
1 4 6 7 8 9
1 4 6 7 8 9 10
1 4 6 7 8 10
1 4 6 7 9
1 4 6 7 9 10
1 4 6 7 10
1 4 6 8
1 4 6 8 9
1 4 6 8 9 10
1 4 6 8 10
1 4 6 9
1 4 6 9 10
1 4 6 10
1 4 7
1 4 7 8
1 4 7 8 9
1 4 7 8 9 10
1 4 7 8 10
1 4 7 9
1 4 7 9 10
1 4 7 10
1 4 8
1 4 8 9
1 4 8 9 10
1 4 8 10
1 4 9
1 4 9 10
1 4 10
1 5
1 5 6
1 5 6 7
1 5 6 7 8
1 5 6 7 8 9
1 5 6 7 8 9 10
1 5 6 7 8 10
1 5 6 7 9
1 5 6 7 9 10
1 5 6 7 10
1 5 6 8
1 5 6 8 9
1 5 6 8 9 10
1 5 6 8 10
1 5 6 9
1 5 6 9 10
1 5 6 10
1 5 7
1 5 7 8
1 5 7 8 9
1 5 7 8 9 10
1 5 7 8 10
1 5 7 9
1 5 7 9 10
1 5 7 10
1 5 8
1 5 8 9
1 5 8 9 10
1 5 8 10
1 5 9
1 5 9 10
1 5 10
1 6
1 6 7
1 6 7 8
1 6 7 8 9
1 6 7 8 9 10
1 6 7 8 10
1 6 7 9
1 6 7 9 10
1 6 7 10
1 6 8
1 6 8 9
1 6 8 9 10
1 6 8 10
1 6 9
1 6 9 10
1 6 10
1 7
1 7 8
1 7 8 9
1 7 8 9 10
1 7 8 10
1 7 9
1 7 9 10
1 7 10
1 8
1 8 9
1 8 9 10
1 8 10
1 9
1 9 10
1 10
2
2 3
2 3 4
2 3 4 5
2 3 4 5 6
2 3 4 5 6 7
2 3 4 5 6 7 8
2 3 4 5 6 7 8 9
2 3 4 5 6 7 8 9 10
2 3 4 5 6 7 8 10
2 3 4 5 6 7 9
2 3 4 5 6 7 9 10
2 3 4 5 6 7 10
2 3 4 5 6 8
2 3 4 5 6 8 9
2 3 4 5 6 8 9 10
2 3 4 5 6 8 10
2 3 4 5 6 9
2 3 4 5 6 9 10
2 3 4 5 6 10
2 3 4 5 7
2 3 4 5 7 8
2 3 4 5 7 8 9
2 3 4 5 7 8 9 10
2 3 4 5 7 8 10
2 3 4 5 7 9
2 3 4 5 7 9 10
2 3 4 5 7 10
2 3 4 5 8
2 3 4 5 8 9
2 3 4 5 8 9 10
2 3 4 5 8 10
2 3 4 5 9
2 3 4 5 9 10
2 3 4 5 10
2 3 4 6
2 3 4 6 7
2 3 4 6 7 8
2 3 4 6 7 8 9
2 3 4 6 7 8 9 10
2 3 4 6 7 8 10
2 3 4 6 7 9
2 3 4 6 7 9 10
2 3 4 6 7 10
2 3 4 6 8
2 3 4 6 8 9
2 3 4 6 8 9 10
2 3 4 6 8 10
2 3 4 6 9
2 3 4 6 9 10
2 3 4 6 10
2 3 4 7
2 3 4 7 8
2 3 4 7 8 9
2 3 4 7 8 9 10
2 3 4 7 8 10
2 3 4 7 9
2 3 4 7 9 10
2 3 4 7 10
2 3 4 8
2 3 4 8 9
2 3 4 8 9 10
2 3 4 8 10
2 3 4 9
2 3 4 9 10
2 3 4 10
2 3 5
2 3 5 6
2 3 5 6 7
2 3 5 6 7 8
2 3 5 6 7 8 9
2 3 5 6 7 8 9 10
2 3 5 6 7 8 10
2 3 5 6 7 9
2 3 5 6 7 9 10
2 3 5 6 7 10
2 3 5 6 8
2 3 5 6 8 9
2 3 5 6 8 9 10
2 3 5 6 8 10
2 3 5 6 9
2 3 5 6 9 10
2 3 5 6 10
2 3 5 7
2 3 5 7 8
2 3 5 7 8 9
2 3 5 7 8 9 10
2 3 5 7 8 10
2 3 5 7 9
2 3 5 7 9 10
2 3 5 7 10
2 3 5 8
2 3 5 8 9
2 3 5 8 9 10
2 3 5 8 10
2 3 5 9
2 3 5 9 10
2 3 5 10
2 3 6
2 3 6 7
2 3 6 7 8
2 3 6 7 8 9
2 3 6 7 8 9 10
2 3 6 7 8 10
2 3 6 7 9
2 3 6 7 9 10
2 3 6 7 10
2 3 6 8
2 3 6 8 9
2 3 6 8 9 10
2 3 6 8 10
2 3 6 9
2 3 6 9 10
2 3 6 10
2 3 7
2 3 7 8
2 3 7 8 9
2 3 7 8 9 10
2 3 7 8 10
2 3 7 9
2 3 7 9 10
2 3 7 10
2 3 8
2 3 8 9
2 3 8 9 10
2 3 8 10
2 3 9
2 3 9 10
2 3 10
2 4
2 4 5
2 4 5 6
2 4 5 6 7
2 4 5 6 7 8
2 4 5 6 7 8 9
2 4 5 6 7 8 9 10
2 4 5 6 7 8 10
2 4 5 6 7 9
2 4 5 6 7 9 10
2 4 5 6 7 10
2 4 5 6 8
2 4 5 6 8 9
2 4 5 6 8 9 10
2 4 5 6 8 10
2 4 5 6 9
2 4 5 6 9 10
2 4 5 6 10
2 4 5 7
2 4 5 7 8
2 4 5 7 8 9
2 4 5 7 8 9 10
2 4 5 7 8 10
2 4 5 7 9
2 4 5 7 9 10
2 4 5 7 10
2 4 5 8
2 4 5 8 9
2 4 5 8 9 10
2 4 5 8 10
2 4 5 9
2 4 5 9 10
2 4 5 10
2 4 6
2 4 6 7
2 4 6 7 8
2 4 6 7 8 9
2 4 6 7 8 9 10
2 4 6 7 8 10
2 4 6 7 9
2 4 6 7 9 10
2 4 6 7 10
2 4 6 8
2 4 6 8 9
2 4 6 8 9 10
2 4 6 8 10
2 4 6 9
2 4 6 9 10
2 4 6 10
2 4 7
2 4 7 8
2 4 7 8 9
2 4 7 8 9 10
2 4 7 8 10
2 4 7 9
2 4 7 9 10
2 4 7 10
2 4 8
2 4 8 9
2 4 8 9 10
2 4 8 10
2 4 9
2 4 9 10
2 4 10
2 5
2 5 6
2 5 6 7
2 5 6 7 8
2 5 6 7 8 9
2 5 6 7 8 9 10
2 5 6 7 8 10
2 5 6 7 9
2 5 6 7 9 10
2 5 6 7 10
2 5 6 8
2 5 6 8 9
2 5 6 8 9 10
2 5 6 8 10
2 5 6 9
2 5 6 9 10
2 5 6 10
2 5 7
2 5 7 8
2 5 7 8 9
2 5 7 8 9 10
2 5 7 8 10
2 5 7 9
2 5 7 9 10
2 5 7 10
2 5 8
2 5 8 9
2 5 8 9 10
2 5 8 10
2 5 9
2 5 9 10
2 5 10
2 6
2 6 7
2 6 7 8
2 6 7 8 9
2 6 7 8 9 10
2 6 7 8 10
2 6 7 9
2 6 7 9 10
2 6 7 10
2 6 8
2 6 8 9
2 6 8 9 10
2 6 8 10
2 6 9
2 6 9 10
2 6 10
2 7
2 7 8
2 7 8 9
2 7 8 9 10
2 7 8 10
2 7 9
2 7 9 10
2 7 10
2 8
2 8 9
2 8 9 10
2 8 10
2 9
2 9 10
2 10
3
3 4
3 4 5
3 4 5 6
3 4 5 6 7
3 4 5 6 7 8
3 4 5 6 7 8 9
3 4 5 6 7 8 9 10
3 4 5 6 7 8 10
3 4 5 6 7 9
3 4 5 6 7 9 10
3 4 5 6 7 10
3 4 5 6 8
3 4 5 6 8 9
3 4 5 6 8 9 10
3 4 5 6 8 10
3 4 5 6 9
3 4 5 6 9 10
3 4 5 6 10
3 4 5 7
3 4 5 7 8
3 4 5 7 8 9
3 4 5 7 8 9 10
3 4 5 7 8 10
3 4 5 7 9
3 4 5 7 9 10
3 4 5 7 10
3 4 5 8
3 4 5 8 9
3 4 5 8 9 10
3 4 5 8 10
3 4 5 9
3 4 5 9 10
3 4 5 10
3 4 6
3 4 6 7
3 4 6 7 8
3 4 6 7 8 9
3 4 6 7 8 9 10
3 4 6 7 8 10
3 4 6 7 9
3 4 6 7 9 10
3 4 6 7 10
3 4 6 8
3 4 6 8 9
3 4 6 8 9 10
3 4 6 8 10
3 4 6 9
3 4 6 9 10
3 4 6 10
3 4 7
3 4 7 8
3 4 7 8 9
3 4 7 8 9 10
3 4 7 8 10
3 4 7 9
3 4 7 9 10
3 4 7 10
3 4 8
3 4 8 9
3 4 8 9 10
3 4 8 10
3 4 9
3 4 9 10
3 4 10
3 5
3 5 6
3 5 6 7
3 5 6 7 8
3 5 6 7 8 9
3 5 6 7 8 9 10
3 5 6 7 8 10
3 5 6 7 9
3 5 6 7 9 10
3 5 6 7 10
3 5 6 8
3 5 6 8 9
3 5 6 8 9 10
3 5 6 8 10
3 5 6 9
3 5 6 9 10
3 5 6 10
3 5 7
3 5 7 8
3 5 7 8 9
3 5 7 8 9 10
3 5 7 8 10
3 5 7 9
3 5 7 9 10
3 5 7 10
3 5 8
3 5 8 9
3 5 8 9 10
3 5 8 10
3 5 9
3 5 9 10
3 5 10
3 6
3 6 7
3 6 7 8
3 6 7 8 9
3 6 7 8 9 10
3 6 7 8 10
3 6 7 9
3 6 7 9 10
3 6 7 10
3 6 8
3 6 8 9
3 6 8 9 10
3 6 8 10
3 6 9
3 6 9 10
3 6 10
3 7
3 7 8
3 7 8 9
3 7 8 9 10
3 7 8 10
3 7 9
3 7 9 10
3 7 10
3 8
3 8 9
3 8 9 10
3 8 10
3 9
3 9 10
3 10
4
4 5
4 5 6
4 5 6 7
4 5 6 7 8
4 5 6 7 8 9
4 5 6 7 8 9 10
4 5 6 7 8 10
4 5 6 7 9
4 5 6 7 9 10
4 5 6 7 10
4 5 6 8
4 5 6 8 9
4 5 6 8 9 10
4 5 6 8 10
4 5 6 9
4 5 6 9 10
4 5 6 10
4 5 7
4 5 7 8
4 5 7 8 9
4 5 7 8 9 10
4 5 7 8 10
4 5 7 9
4 5 7 9 10
4 5 7 10
4 5 8
4 5 8 9
4 5 8 9 10
4 5 8 10
4 5 9
4 5 9 10
4 5 10
4 6
4 6 7
4 6 7 8
4 6 7 8 9
4 6 7 8 9 10
4 6 7 8 10
4 6 7 9
4 6 7 9 10
4 6 7 10
4 6 8
4 6 8 9
4 6 8 9 10
4 6 8 10
4 6 9
4 6 9 10
4 6 10
4 7
4 7 8
4 7 8 9
4 7 8 9 10
4 7 8 10
4 7 9
4 7 9 10
4 7 10
4 8
4 8 9
4 8 9 10
4 8 10
4 9
4 9 10
4 10
5
5 6
5 6 7
5 6 7 8
5 6 7 8 9
5 6 7 8 9 10
5 6 7 8 10
5 6 7 9
5 6 7 9 10
5 6 7 10
5 6 8
5 6 8 9
5 6 8 9 10
5 6 8 10
5 6 9
5 6 9 10
5 6 10
5 7
5 7 8
5 7 8 9
5 7 8 9 10
5 7 8 10
5 7 9
5 7 9 10
5 7 10
5 8
5 8 9
5 8 9 10
5 8 10
5 9
5 9 10
5 10
6
6 7
6 7 8
6 7 8 9
6 7 8 9 10
6 7 8 10
6 7 9
6 7 9 10
6 7 10
6 8
6 8 9
6 8 9 10
6 8 10
6 9
6 9 10
6 10
7
7 8
7 8 9
7 8 9 10
7 8 10
7 9
7 9 10
7 10
8
8 9
8 9 10
8 10
9
9 10
10$ex$),
    ('01H100000000000000057S0001', $sl$letter-combinations-of-a-phone-number$sl$, 'sample', 1, $in$23
$in$, $ex$ad
ae
af
bd
be
bf
cd
ce
cf$ex$),
    ('01H100000000000000057S0002', $sl$letter-combinations-of-a-phone-number$sl$, 'sample', 2, $in$2
$in$, $ex$a
b
c$ex$),
    ('01H100000000000000057H0001', $sl$letter-combinations-of-a-phone-number$sl$, 'hidden', 1, $in$79
$in$, $ex$pw
px
py
pz
qw
qx
qy
qz
rw
rx
ry
rz
sw
sx
sy
sz$ex$),
    ('01H100000000000000057H0002', $sl$letter-combinations-of-a-phone-number$sl$, 'hidden', 2, $in$234
$in$, $ex$adg
adh
adi
aeg
aeh
aei
afg
afh
afi
bdg
bdh
bdi
beg
beh
bei
bfg
bfh
bfi
cdg
cdh
cdi
ceg
ceh
cei
cfg
cfh
cfi$ex$),
    ('01H100000000000000057H0003', $sl$letter-combinations-of-a-phone-number$sl$, 'hidden', 3, $in$972
$in$, $ex$wpa
wpb
wpc
wqa
wqb
wqc
wra
wrb
wrc
wsa
wsb
wsc
xpa
xpb
xpc
xqa
xqb
xqc
xra
xrb
xrc
xsa
xsb
xsc
ypa
ypb
ypc
yqa
yqb
yqc
yra
yrb
yrc
ysa
ysb
ysc
zpa
zpb
zpc
zqa
zqb
zqc
zra
zrb
zrc
zsa
zsb
zsc$ex$),
    ('01H100000000000000057H0004', $sl$letter-combinations-of-a-phone-number$sl$, 'hidden', 4, $in$2793
$in$, $ex$apwd
apwe
apwf
apxd
apxe
apxf
apyd
apye
apyf
apzd
apze
apzf
aqwd
aqwe
aqwf
aqxd
aqxe
aqxf
aqyd
aqye
aqyf
aqzd
aqze
aqzf
arwd
arwe
arwf
arxd
arxe
arxf
aryd
arye
aryf
arzd
arze
arzf
aswd
aswe
aswf
asxd
asxe
asxf
asyd
asye
asyf
aszd
asze
aszf
bpwd
bpwe
bpwf
bpxd
bpxe
bpxf
bpyd
bpye
bpyf
bpzd
bpze
bpzf
bqwd
bqwe
bqwf
bqxd
bqxe
bqxf
bqyd
bqye
bqyf
bqzd
bqze
bqzf
brwd
brwe
brwf
brxd
brxe
brxf
bryd
brye
bryf
brzd
brze
brzf
bswd
bswe
bswf
bsxd
bsxe
bsxf
bsyd
bsye
bsyf
bszd
bsze
bszf
cpwd
cpwe
cpwf
cpxd
cpxe
cpxf
cpyd
cpye
cpyf
cpzd
cpze
cpzf
cqwd
cqwe
cqwf
cqxd
cqxe
cqxf
cqyd
cqye
cqyf
cqzd
cqze
cqzf
crwd
crwe
crwf
crxd
crxe
crxf
cryd
crye
cryf
crzd
crze
crzf
cswd
cswe
cswf
csxd
csxe
csxf
csyd
csye
csyf
cszd
csze
cszf$ex$),
    ('01H100000000000000057E0001', $sl$letter-combinations-of-a-phone-number$sl$, 'edge', 1, $in$-
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000057E0002', $sl$letter-combinations-of-a-phone-number$sl$, 'edge', 2, $in$9
$in$, $ex$w
x
y
z$ex$),
    ('01H100000000000000057E0003', $sl$letter-combinations-of-a-phone-number$sl$, 'edge', 3, $in$77799
$in$, $ex$pppww
pppwx
pppwy
pppwz
pppxw
pppxx
pppxy
pppxz
pppyw
pppyx
pppyy
pppyz
pppzw
pppzx
pppzy
pppzz
ppqww
ppqwx
ppqwy
ppqwz
ppqxw
ppqxx
ppqxy
ppqxz
ppqyw
ppqyx
ppqyy
ppqyz
ppqzw
ppqzx
ppqzy
ppqzz
pprww
pprwx
pprwy
pprwz
pprxw
pprxx
pprxy
pprxz
ppryw
ppryx
ppryy
ppryz
pprzw
pprzx
pprzy
pprzz
ppsww
ppswx
ppswy
ppswz
ppsxw
ppsxx
ppsxy
ppsxz
ppsyw
ppsyx
ppsyy
ppsyz
ppszw
ppszx
ppszy
ppszz
pqpww
pqpwx
pqpwy
pqpwz
pqpxw
pqpxx
pqpxy
pqpxz
pqpyw
pqpyx
pqpyy
pqpyz
pqpzw
pqpzx
pqpzy
pqpzz
pqqww
pqqwx
pqqwy
pqqwz
pqqxw
pqqxx
pqqxy
pqqxz
pqqyw
pqqyx
pqqyy
pqqyz
pqqzw
pqqzx
pqqzy
pqqzz
pqrww
pqrwx
pqrwy
pqrwz
pqrxw
pqrxx
pqrxy
pqrxz
pqryw
pqryx
pqryy
pqryz
pqrzw
pqrzx
pqrzy
pqrzz
pqsww
pqswx
pqswy
pqswz
pqsxw
pqsxx
pqsxy
pqsxz
pqsyw
pqsyx
pqsyy
pqsyz
pqszw
pqszx
pqszy
pqszz
prpww
prpwx
prpwy
prpwz
prpxw
prpxx
prpxy
prpxz
prpyw
prpyx
prpyy
prpyz
prpzw
prpzx
prpzy
prpzz
prqww
prqwx
prqwy
prqwz
prqxw
prqxx
prqxy
prqxz
prqyw
prqyx
prqyy
prqyz
prqzw
prqzx
prqzy
prqzz
prrww
prrwx
prrwy
prrwz
prrxw
prrxx
prrxy
prrxz
prryw
prryx
prryy
prryz
prrzw
prrzx
prrzy
prrzz
prsww
prswx
prswy
prswz
prsxw
prsxx
prsxy
prsxz
prsyw
prsyx
prsyy
prsyz
prszw
prszx
prszy
prszz
pspww
pspwx
pspwy
pspwz
pspxw
pspxx
pspxy
pspxz
pspyw
pspyx
pspyy
pspyz
pspzw
pspzx
pspzy
pspzz
psqww
psqwx
psqwy
psqwz
psqxw
psqxx
psqxy
psqxz
psqyw
psqyx
psqyy
psqyz
psqzw
psqzx
psqzy
psqzz
psrww
psrwx
psrwy
psrwz
psrxw
psrxx
psrxy
psrxz
psryw
psryx
psryy
psryz
psrzw
psrzx
psrzy
psrzz
pssww
psswx
psswy
psswz
pssxw
pssxx
pssxy
pssxz
pssyw
pssyx
pssyy
pssyz
psszw
psszx
psszy
psszz
qppww
qppwx
qppwy
qppwz
qppxw
qppxx
qppxy
qppxz
qppyw
qppyx
qppyy
qppyz
qppzw
qppzx
qppzy
qppzz
qpqww
qpqwx
qpqwy
qpqwz
qpqxw
qpqxx
qpqxy
qpqxz
qpqyw
qpqyx
qpqyy
qpqyz
qpqzw
qpqzx
qpqzy
qpqzz
qprww
qprwx
qprwy
qprwz
qprxw
qprxx
qprxy
qprxz
qpryw
qpryx
qpryy
qpryz
qprzw
qprzx
qprzy
qprzz
qpsww
qpswx
qpswy
qpswz
qpsxw
qpsxx
qpsxy
qpsxz
qpsyw
qpsyx
qpsyy
qpsyz
qpszw
qpszx
qpszy
qpszz
qqpww
qqpwx
qqpwy
qqpwz
qqpxw
qqpxx
qqpxy
qqpxz
qqpyw
qqpyx
qqpyy
qqpyz
qqpzw
qqpzx
qqpzy
qqpzz
qqqww
qqqwx
qqqwy
qqqwz
qqqxw
qqqxx
qqqxy
qqqxz
qqqyw
qqqyx
qqqyy
qqqyz
qqqzw
qqqzx
qqqzy
qqqzz
qqrww
qqrwx
qqrwy
qqrwz
qqrxw
qqrxx
qqrxy
qqrxz
qqryw
qqryx
qqryy
qqryz
qqrzw
qqrzx
qqrzy
qqrzz
qqsww
qqswx
qqswy
qqswz
qqsxw
qqsxx
qqsxy
qqsxz
qqsyw
qqsyx
qqsyy
qqsyz
qqszw
qqszx
qqszy
qqszz
qrpww
qrpwx
qrpwy
qrpwz
qrpxw
qrpxx
qrpxy
qrpxz
qrpyw
qrpyx
qrpyy
qrpyz
qrpzw
qrpzx
qrpzy
qrpzz
qrqww
qrqwx
qrqwy
qrqwz
qrqxw
qrqxx
qrqxy
qrqxz
qrqyw
qrqyx
qrqyy
qrqyz
qrqzw
qrqzx
qrqzy
qrqzz
qrrww
qrrwx
qrrwy
qrrwz
qrrxw
qrrxx
qrrxy
qrrxz
qrryw
qrryx
qrryy
qrryz
qrrzw
qrrzx
qrrzy
qrrzz
qrsww
qrswx
qrswy
qrswz
qrsxw
qrsxx
qrsxy
qrsxz
qrsyw
qrsyx
qrsyy
qrsyz
qrszw
qrszx
qrszy
qrszz
qspww
qspwx
qspwy
qspwz
qspxw
qspxx
qspxy
qspxz
qspyw
qspyx
qspyy
qspyz
qspzw
qspzx
qspzy
qspzz
qsqww
qsqwx
qsqwy
qsqwz
qsqxw
qsqxx
qsqxy
qsqxz
qsqyw
qsqyx
qsqyy
qsqyz
qsqzw
qsqzx
qsqzy
qsqzz
qsrww
qsrwx
qsrwy
qsrwz
qsrxw
qsrxx
qsrxy
qsrxz
qsryw
qsryx
qsryy
qsryz
qsrzw
qsrzx
qsrzy
qsrzz
qssww
qsswx
qsswy
qsswz
qssxw
qssxx
qssxy
qssxz
qssyw
qssyx
qssyy
qssyz
qsszw
qsszx
qsszy
qsszz
rppww
rppwx
rppwy
rppwz
rppxw
rppxx
rppxy
rppxz
rppyw
rppyx
rppyy
rppyz
rppzw
rppzx
rppzy
rppzz
rpqww
rpqwx
rpqwy
rpqwz
rpqxw
rpqxx
rpqxy
rpqxz
rpqyw
rpqyx
rpqyy
rpqyz
rpqzw
rpqzx
rpqzy
rpqzz
rprww
rprwx
rprwy
rprwz
rprxw
rprxx
rprxy
rprxz
rpryw
rpryx
rpryy
rpryz
rprzw
rprzx
rprzy
rprzz
rpsww
rpswx
rpswy
rpswz
rpsxw
rpsxx
rpsxy
rpsxz
rpsyw
rpsyx
rpsyy
rpsyz
rpszw
rpszx
rpszy
rpszz
rqpww
rqpwx
rqpwy
rqpwz
rqpxw
rqpxx
rqpxy
rqpxz
rqpyw
rqpyx
rqpyy
rqpyz
rqpzw
rqpzx
rqpzy
rqpzz
rqqww
rqqwx
rqqwy
rqqwz
rqqxw
rqqxx
rqqxy
rqqxz
rqqyw
rqqyx
rqqyy
rqqyz
rqqzw
rqqzx
rqqzy
rqqzz
rqrww
rqrwx
rqrwy
rqrwz
rqrxw
rqrxx
rqrxy
rqrxz
rqryw
rqryx
rqryy
rqryz
rqrzw
rqrzx
rqrzy
rqrzz
rqsww
rqswx
rqswy
rqswz
rqsxw
rqsxx
rqsxy
rqsxz
rqsyw
rqsyx
rqsyy
rqsyz
rqszw
rqszx
rqszy
rqszz
rrpww
rrpwx
rrpwy
rrpwz
rrpxw
rrpxx
rrpxy
rrpxz
rrpyw
rrpyx
rrpyy
rrpyz
rrpzw
rrpzx
rrpzy
rrpzz
rrqww
rrqwx
rrqwy
rrqwz
rrqxw
rrqxx
rrqxy
rrqxz
rrqyw
rrqyx
rrqyy
rrqyz
rrqzw
rrqzx
rrqzy
rrqzz
rrrww
rrrwx
rrrwy
rrrwz
rrrxw
rrrxx
rrrxy
rrrxz
rrryw
rrryx
rrryy
rrryz
rrrzw
rrrzx
rrrzy
rrrzz
rrsww
rrswx
rrswy
rrswz
rrsxw
rrsxx
rrsxy
rrsxz
rrsyw
rrsyx
rrsyy
rrsyz
rrszw
rrszx
rrszy
rrszz
rspww
rspwx
rspwy
rspwz
rspxw
rspxx
rspxy
rspxz
rspyw
rspyx
rspyy
rspyz
rspzw
rspzx
rspzy
rspzz
rsqww
rsqwx
rsqwy
rsqwz
rsqxw
rsqxx
rsqxy
rsqxz
rsqyw
rsqyx
rsqyy
rsqyz
rsqzw
rsqzx
rsqzy
rsqzz
rsrww
rsrwx
rsrwy
rsrwz
rsrxw
rsrxx
rsrxy
rsrxz
rsryw
rsryx
rsryy
rsryz
rsrzw
rsrzx
rsrzy
rsrzz
rssww
rsswx
rsswy
rsswz
rssxw
rssxx
rssxy
rssxz
rssyw
rssyx
rssyy
rssyz
rsszw
rsszx
rsszy
rsszz
sppww
sppwx
sppwy
sppwz
sppxw
sppxx
sppxy
sppxz
sppyw
sppyx
sppyy
sppyz
sppzw
sppzx
sppzy
sppzz
spqww
spqwx
spqwy
spqwz
spqxw
spqxx
spqxy
spqxz
spqyw
spqyx
spqyy
spqyz
spqzw
spqzx
spqzy
spqzz
sprww
sprwx
sprwy
sprwz
sprxw
sprxx
sprxy
sprxz
spryw
spryx
spryy
spryz
sprzw
sprzx
sprzy
sprzz
spsww
spswx
spswy
spswz
spsxw
spsxx
spsxy
spsxz
spsyw
spsyx
spsyy
spsyz
spszw
spszx
spszy
spszz
sqpww
sqpwx
sqpwy
sqpwz
sqpxw
sqpxx
sqpxy
sqpxz
sqpyw
sqpyx
sqpyy
sqpyz
sqpzw
sqpzx
sqpzy
sqpzz
sqqww
sqqwx
sqqwy
sqqwz
sqqxw
sqqxx
sqqxy
sqqxz
sqqyw
sqqyx
sqqyy
sqqyz
sqqzw
sqqzx
sqqzy
sqqzz
sqrww
sqrwx
sqrwy
sqrwz
sqrxw
sqrxx
sqrxy
sqrxz
sqryw
sqryx
sqryy
sqryz
sqrzw
sqrzx
sqrzy
sqrzz
sqsww
sqswx
sqswy
sqswz
sqsxw
sqsxx
sqsxy
sqsxz
sqsyw
sqsyx
sqsyy
sqsyz
sqszw
sqszx
sqszy
sqszz
srpww
srpwx
srpwy
srpwz
srpxw
srpxx
srpxy
srpxz
srpyw
srpyx
srpyy
srpyz
srpzw
srpzx
srpzy
srpzz
srqww
srqwx
srqwy
srqwz
srqxw
srqxx
srqxy
srqxz
srqyw
srqyx
srqyy
srqyz
srqzw
srqzx
srqzy
srqzz
srrww
srrwx
srrwy
srrwz
srrxw
srrxx
srrxy
srrxz
srryw
srryx
srryy
srryz
srrzw
srrzx
srrzy
srrzz
srsww
srswx
srswy
srswz
srsxw
srsxx
srsxy
srsxz
srsyw
srsyx
srsyy
srsyz
srszw
srszx
srszy
srszz
sspww
sspwx
sspwy
sspwz
sspxw
sspxx
sspxy
sspxz
sspyw
sspyx
sspyy
sspyz
sspzw
sspzx
sspzy
sspzz
ssqww
ssqwx
ssqwy
ssqwz
ssqxw
ssqxx
ssqxy
ssqxz
ssqyw
ssqyx
ssqyy
ssqyz
ssqzw
ssqzx
ssqzy
ssqzz
ssrww
ssrwx
ssrwy
ssrwz
ssrxw
ssrxx
ssrxy
ssrxz
ssryw
ssryx
ssryy
ssryz
ssrzw
ssrzx
ssrzy
ssrzz
sssww
ssswx
ssswy
ssswz
sssxw
sssxx
sssxy
sssxz
sssyw
sssyx
sssyy
sssyz
ssszw
ssszx
ssszy
ssszz$ex$),
    ('01H100000000000000058S0001', $sl$combination-sum$sl$, 'sample', 1, $in$4 7
2 3 6 7
$in$, $ex$2 2 3
7$ex$),
    ('01H100000000000000058S0002', $sl$combination-sum$sl$, 'sample', 2, $in$3 8
2 3 5
$in$, $ex$2 2 2 2
2 3 3
3 5$ex$),
    ('01H100000000000000058H0001', $sl$combination-sum$sl$, 'hidden', 1, $in$4 10
7 3 2 5
$in$, $ex$2 2 2 2 2
2 2 3 3
2 3 5
3 7
5 5$ex$),
    ('01H100000000000000058H0002', $sl$combination-sum$sl$, 'hidden', 2, $in$5 12
2 3 4 6 8
$in$, $ex$2 2 2 2 2 2
2 2 2 2 4
2 2 2 3 3
2 2 2 6
2 2 4 4
2 2 8
2 3 3 4
2 4 6
3 3 3 3
3 3 6
4 4 4
4 8
6 6$ex$),
    ('01H100000000000000058H0003', $sl$combination-sum$sl$, 'hidden', 3, $in$6 15
3 5 7 9 11 13
$in$, $ex$3 3 3 3 3
3 3 9
3 5 7
5 5 5$ex$),
    ('01H100000000000000058H0004', $sl$combination-sum$sl$, 'hidden', 4, $in$5 20
4 5 6 7 8
$in$, $ex$4 4 4 4 4
4 4 4 8
4 4 5 7
4 4 6 6
4 5 5 6
4 8 8
5 5 5 5
5 7 8
6 6 8
6 7 7$ex$),
    ('01H100000000000000058E0001', $sl$combination-sum$sl$, 'edge', 1, $in$1 1
2
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000058E0002', $sl$combination-sum$sl$, 'edge', 2, $in$3 7
2 4 6
$in$, $ex$EMPTY$ex$),
    ('01H100000000000000058E0003', $sl$combination-sum$sl$, 'edge', 3, $in$6 25
2 3 5 7 11 13
$in$, $ex$2 2 2 2 2 2 2 2 2 2 2 3
2 2 2 2 2 2 2 2 2 2 5
2 2 2 2 2 2 2 2 2 7
2 2 2 2 2 2 2 2 3 3 3
2 2 2 2 2 2 2 3 3 5
2 2 2 2 2 2 2 11
2 2 2 2 2 2 3 3 7
2 2 2 2 2 2 3 5 5
2 2 2 2 2 2 13
2 2 2 2 2 3 3 3 3 3
2 2 2 2 2 3 5 7
2 2 2 2 2 5 5 5
2 2 2 2 3 3 3 3 5
2 2 2 2 3 3 11
2 2 2 2 3 7 7
2 2 2 2 5 5 7
2 2 2 3 3 3 3 7
2 2 2 3 3 3 5 5
2 2 2 3 3 13
2 2 2 3 5 11
2 2 2 5 7 7
2 2 3 3 3 3 3 3 3
2 2 3 3 3 5 7
2 2 3 3 5 5 5
2 2 3 5 13
2 2 3 7 11
2 2 5 5 11
2 2 7 7 7
2 3 3 3 3 3 3 5
2 3 3 3 3 11
2 3 3 3 7 7
2 3 3 5 5 7
2 3 5 5 5 5
2 3 7 13
2 5 5 13
2 5 7 11
3 3 3 3 3 3 7
3 3 3 3 3 5 5
3 3 3 3 13
3 3 3 5 11
3 3 5 7 7
3 5 5 5 7
3 11 11
5 5 5 5 5
5 7 13
7 7 11$ex$),
    ('01H100000000000000059S0001', $sl$generate-parentheses$sl$, 'sample', 1, $in$3
$in$, $ex$((()))
(()())
(())()
()(())
()()()$ex$),
    ('01H100000000000000059S0002', $sl$generate-parentheses$sl$, 'sample', 2, $in$1
$in$, $ex$()$ex$),
    ('01H100000000000000059H0001', $sl$generate-parentheses$sl$, 'hidden', 1, $in$2
$in$, $ex$(())
()()$ex$),
    ('01H100000000000000059H0002', $sl$generate-parentheses$sl$, 'hidden', 2, $in$4
$in$, $ex$(((())))
((()()))
((())())
((()))()
(()(()))
(()()())
(()())()
(())(())
(())()()
()((()))
()(()())
()(())()
()()(())
()()()()$ex$),
    ('01H100000000000000059H0003', $sl$generate-parentheses$sl$, 'hidden', 3, $in$5
$in$, $ex$((((()))))
(((()())))
(((())()))
(((()))())
(((())))()
((()(())))
((()()()))
((()())())
((()()))()
((())(()))
((())()())
((())())()
((()))(())
((()))()()
(()((())))
(()(()()))
(()(())())
(()(()))()
(()()(()))
(()()()())
(()()())()
(()())(())
(()())()()
(())((()))
(())(()())
(())(())()
(())()(())
(())()()()
()(((())))
()((()()))
()((())())
()((()))()
()(()(()))
()(()()())
()(()())()
()(())(())
()(())()()
()()((()))
()()(()())
()()(())()
()()()(())
()()()()()$ex$),
    ('01H100000000000000059H0004', $sl$generate-parentheses$sl$, 'hidden', 4, $in$6
$in$, $ex$(((((())))))
((((()()))))
((((())())))
((((()))()))
((((())))())
((((()))))()
(((()(()))))
(((()()())))
(((()())()))
(((()()))())
(((()())))()
(((())(())))
(((())()()))
(((())())())
(((())()))()
(((()))(()))
(((()))()())
(((()))())()
(((())))(())
(((())))()()
((()((()))))
((()(()())))
((()(())()))
((()(()))())
((()(())))()
((()()(())))
((()()()()))
((()()())())
((()()()))()
((()())(()))
((()())()())
((()())())()
((()()))(())
((()()))()()
((())((())))
((())(()()))
((())(())())
((())(()))()
((())()(()))
((())()()())
((())()())()
((())())(())
((())())()()
((()))((()))
((()))(()())
((()))(())()
((()))()(())
((()))()()()
(()(((()))))
(()((()())))
(()((())()))
(()((()))())
(()((())))()
(()(()(())))
(()(()()()))
(()(()())())
(()(()()))()
(()(())(()))
(()(())()())
(()(())())()
(()(()))(())
(()(()))()()
(()()((())))
(()()(()()))
(()()(())())
(()()(()))()
(()()()(()))
(()()()()())
(()()()())()
(()()())(())
(()()())()()
(()())((()))
(()())(()())
(()())(())()
(()())()(())
(()())()()()
(())(((())))
(())((()()))
(())((())())
(())((()))()
(())(()(()))
(())(()()())
(())(()())()
(())(())(())
(())(())()()
(())()((()))
(())()(()())
(())()(())()
(())()()(())
(())()()()()
()((((()))))
()(((()())))
()(((())()))
()(((()))())
()(((())))()
()((()(())))
()((()()()))
()((()())())
()((()()))()
()((())(()))
()((())()())
()((())())()
()((()))(())
()((()))()()
()(()((())))
()(()(()()))
()(()(())())
()(()(()))()
()(()()(()))
()(()()()())
()(()()())()
()(()())(())
()(()())()()
()(())((()))
()(())(()())
()(())(())()
()(())()(())
()(())()()()
()()(((())))
()()((()()))
()()((())())
()()((()))()
()()(()(()))
()()(()()())
()()(()())()
()()(())(())
()()(())()()
()()()((()))
()()()(()())
()()()(())()
()()()()(())
()()()()()()$ex$),
    ('01H100000000000000059E0001', $sl$generate-parentheses$sl$, 'edge', 1, $in$7
$in$, $ex$((((((()))))))
(((((()())))))
(((((())()))))
(((((()))())))
(((((())))()))
(((((()))))())
(((((())))))()
((((()(())))))
((((()()()))))
((((()())())))
((((()()))()))
((((()())))())
((((()()))))()
((((())(()))))
((((())()())))
((((())())()))
((((())()))())
((((())())))()
((((()))(())))
((((()))()()))
((((()))())())
((((()))()))()
((((())))(()))
((((())))()())
((((())))())()
((((()))))(())
((((()))))()()
(((()((())))))
(((()(()()))))
(((()(())())))
(((()(()))()))
(((()(())))())
(((()(()))))()
(((()()(()))))
(((()()()())))
(((()()())()))
(((()()()))())
(((()()())))()
(((()())(())))
(((()())()()))
(((()())())())
(((()())()))()
(((()()))(()))
(((()()))()())
(((()()))())()
(((()())))(())
(((()())))()()
(((())((()))))
(((())(()())))
(((())(())()))
(((())(()))())
(((())(())))()
(((())()(())))
(((())()()()))
(((())()())())
(((())()()))()
(((())())(()))
(((())())()())
(((())())())()
(((())()))(())
(((())()))()()
(((()))((())))
(((()))(()()))
(((()))(())())
(((()))(()))()
(((()))()(()))
(((()))()()())
(((()))()())()
(((()))())(())
(((()))())()()
(((())))((()))
(((())))(()())
(((())))(())()
(((())))()(())
(((())))()()()
((()(((())))))
((()((()()))))
((()((())())))
((()((()))()))
((()((())))())
((()((()))))()
((()(()(()))))
((()(()()())))
((()(()())()))
((()(()()))())
((()(()())))()
((()(())(())))
((()(())()()))
((()(())())())
((()(())()))()
((()(()))(()))
((()(()))()())
((()(()))())()
((()(())))(())
((()(())))()()
((()()((()))))
((()()(()())))
((()()(())()))
((()()(()))())
((()()(())))()
((()()()(())))
((()()()()()))
((()()()())())
((()()()()))()
((()()())(()))
((()()())()())
((()()())())()
((()()()))(())
((()()()))()()
((()())((())))
((()())(()()))
((()())(())())
((()())(()))()
((()())()(()))
((()())()()())
((()())()())()
((()())())(())
((()())())()()
((()()))((()))
((()()))(()())
((()()))(())()
((()()))()(())
((()()))()()()
((())(((()))))
((())((()())))
((())((())()))
((())((()))())
((())((())))()
((())(()(())))
((())(()()()))
((())(()())())
((())(()()))()
((())(())(()))
((())(())()())
((())(())())()
((())(()))(())
((())(()))()()
((())()((())))
((())()(()()))
((())()(())())
((())()(()))()
((())()()(()))
((())()()()())
((())()()())()
((())()())(())
((())()())()()
((())())((()))
((())())(()())
((())())(())()
((())())()(())
((())())()()()
((()))(((())))
((()))((()()))
((()))((())())
((()))((()))()
((()))(()(()))
((()))(()()())
((()))(()())()
((()))(())(())
((()))(())()()
((()))()((()))
((()))()(()())
((()))()(())()
((()))()()(())
((()))()()()()
(()((((())))))
(()(((()()))))
(()(((())())))
(()(((()))()))
(()(((())))())
(()(((()))))()
(()((()(()))))
(()((()()())))
(()((()())()))
(()((()()))())
(()((()())))()
(()((())(())))
(()((())()()))
(()((())())())
(()((())()))()
(()((()))(()))
(()((()))()())
(()((()))())()
(()((())))(())
(()((())))()()
(()(()((()))))
(()(()(()())))
(()(()(())()))
(()(()(()))())
(()(()(())))()
(()(()()(())))
(()(()()()()))
(()(()()())())
(()(()()()))()
(()(()())(()))
(()(()())()())
(()(()())())()
(()(()()))(())
(()(()()))()()
(()(())((())))
(()(())(()()))
(()(())(())())
(()(())(()))()
(()(())()(()))
(()(())()()())
(()(())()())()
(()(())())(())
(()(())())()()
(()(()))((()))
(()(()))(()())
(()(()))(())()
(()(()))()(())
(()(()))()()()
(()()(((()))))
(()()((()())))
(()()((())()))
(()()((()))())
(()()((())))()
(()()(()(())))
(()()(()()()))
(()()(()())())
(()()(()()))()
(()()(())(()))
(()()(())()())
(()()(())())()
(()()(()))(())
(()()(()))()()
(()()()((())))
(()()()(()()))
(()()()(())())
(()()()(()))()
(()()()()(()))
(()()()()()())
(()()()()())()
(()()()())(())
(()()()())()()
(()()())((()))
(()()())(()())
(()()())(())()
(()()())()(())
(()()())()()()
(()())(((())))
(()())((()()))
(()())((())())
(()())((()))()
(()())(()(()))
(()())(()()())
(()())(()())()
(()())(())(())
(()())(())()()
(()())()((()))
(()())()(()())
(()())()(())()
(()())()()(())
(()())()()()()
(())((((()))))
(())(((()())))
(())(((())()))
(())(((()))())
(())(((())))()
(())((()(())))
(())((()()()))
(())((()())())
(())((()()))()
(())((())(()))
(())((())()())
(())((())())()
(())((()))(())
(())((()))()()
(())(()((())))
(())(()(()()))
(())(()(())())
(())(()(()))()
(())(()()(()))
(())(()()()())
(())(()()())()
(())(()())(())
(())(()())()()
(())(())((()))
(())(())(()())
(())(())(())()
(())(())()(())
(())(())()()()
(())()(((())))
(())()((()()))
(())()((())())
(())()((()))()
(())()(()(()))
(())()(()()())
(())()(()())()
(())()(())(())
(())()(())()()
(())()()((()))
(())()()(()())
(())()()(())()
(())()()()(())
(())()()()()()
()(((((())))))
()((((()()))))
()((((())())))
()((((()))()))
()((((())))())
()((((()))))()
()(((()(()))))
()(((()()())))
()(((()())()))
()(((()()))())
()(((()())))()
()(((())(())))
()(((())()()))
()(((())())())
()(((())()))()
()(((()))(()))
()(((()))()())
()(((()))())()
()(((())))(())
()(((())))()()
()((()((()))))
()((()(()())))
()((()(())()))
()((()(()))())
()((()(())))()
()((()()(())))
()((()()()()))
()((()()())())
()((()()()))()
()((()())(()))
()((()())()())
()((()())())()
()((()()))(())
()((()()))()()
()((())((())))
()((())(()()))
()((())(())())
()((())(()))()
()((())()(()))
()((())()()())
()((())()())()
()((())())(())
()((())())()()
()((()))((()))
()((()))(()())
()((()))(())()
()((()))()(())
()((()))()()()
()(()(((()))))
()(()((()())))
()(()((())()))
()(()((()))())
()(()((())))()
()(()(()(())))
()(()(()()()))
()(()(()())())
()(()(()()))()
()(()(())(()))
()(()(())()())
()(()(())())()
()(()(()))(())
()(()(()))()()
()(()()((())))
()(()()(()()))
()(()()(())())
()(()()(()))()
()(()()()(()))
()(()()()()())
()(()()()())()
()(()()())(())
()(()()())()()
()(()())((()))
()(()())(()())
()(()())(())()
()(()())()(())
()(()())()()()
()(())(((())))
()(())((()()))
()(())((())())
()(())((()))()
()(())(()(()))
()(())(()()())
()(())(()())()
()(())(())(())
()(())(())()()
()(())()((()))
()(())()(()())
()(())()(())()
()(())()()(())
()(())()()()()
()()((((()))))
()()(((()())))
()()(((())()))
()()(((()))())
()()(((())))()
()()((()(())))
()()((()()()))
()()((()())())
()()((()()))()
()()((())(()))
()()((())()())
()()((())())()
()()((()))(())
()()((()))()()
()()(()((())))
()()(()(()()))
()()(()(())())
()()(()(()))()
()()(()()(()))
()()(()()()())
()()(()()())()
()()(()())(())
()()(()())()()
()()(())((()))
()()(())(()())
()()(())(())()
()()(())()(())
()()(())()()()
()()()(((())))
()()()((()()))
()()()((())())
()()()((()))()
()()()(()(()))
()()()(()()())
()()()(()())()
()()()(())(())
()()()(())()()
()()()()((()))
()()()()(()())
()()()()(())()
()()()()()(())
()()()()()()()$ex$),
    ('01H100000000000000059E0002', $sl$generate-parentheses$sl$, 'edge', 2, $in$8
$in$, $ex$(((((((())))))))
((((((()()))))))
((((((())())))))
((((((()))()))))
((((((())))())))
((((((()))))()))
((((((())))))())
((((((()))))))()
(((((()(()))))))
(((((()()())))))
(((((()())()))))
(((((()()))())))
(((((()())))()))
(((((()()))))())
(((((()())))))()
(((((())(())))))
(((((())()()))))
(((((())())())))
(((((())()))()))
(((((())())))())
(((((())()))))()
(((((()))(()))))
(((((()))()())))
(((((()))())()))
(((((()))()))())
(((((()))())))()
(((((())))(())))
(((((())))()()))
(((((())))())())
(((((())))()))()
(((((()))))(()))
(((((()))))()())
(((((()))))())()
(((((())))))(())
(((((())))))()()
((((()((()))))))
((((()(()())))))
((((()(())()))))
((((()(()))())))
((((()(())))()))
((((()(()))))())
((((()(())))))()
((((()()(())))))
((((()()()()))))
((((()()())())))
((((()()()))()))
((((()()())))())
((((()()()))))()
((((()())(()))))
((((()())()())))
((((()())())()))
((((()())()))())
((((()())())))()
((((()()))(())))
((((()()))()()))
((((()()))())())
((((()()))()))()
((((()())))(()))
((((()())))()())
((((()())))())()
((((()()))))(())
((((()()))))()()
((((())((())))))
((((())(()()))))
((((())(())())))
((((())(()))()))
((((())(())))())
((((())(()))))()
((((())()(()))))
((((())()()())))
((((())()())()))
((((())()()))())
((((())()())))()
((((())())(())))
((((())())()()))
((((())())())())
((((())())()))()
((((())()))(()))
((((())()))()())
((((())()))())()
((((())())))(())
((((())())))()()
((((()))((()))))
((((()))(()())))
((((()))(())()))
((((()))(()))())
((((()))(())))()
((((()))()(())))
((((()))()()()))
((((()))()())())
((((()))()()))()
((((()))())(()))
((((()))())()())
((((()))())())()
((((()))()))(())
((((()))()))()()
((((())))((())))
((((())))(()()))
((((())))(())())
((((())))(()))()
((((())))()(()))
((((())))()()())
((((())))()())()
((((())))())(())
((((())))())()()
((((()))))((()))
((((()))))(()())
((((()))))(())()
((((()))))()(())
((((()))))()()()
(((()(((()))))))
(((()((()())))))
(((()((())()))))
(((()((()))())))
(((()((())))()))
(((()((()))))())
(((()((())))))()
(((()(()(())))))
(((()(()()()))))
(((()(()())())))
(((()(()()))()))
(((()(()())))())
(((()(()()))))()
(((()(())(()))))
(((()(())()())))
(((()(())())()))
(((()(())()))())
(((()(())())))()
(((()(()))(())))
(((()(()))()()))
(((()(()))())())
(((()(()))()))()
(((()(())))(()))
(((()(())))()())
(((()(())))())()
(((()(()))))(())
(((()(()))))()()
(((()()((())))))
(((()()(()()))))
(((()()(())())))
(((()()(()))()))
(((()()(())))())
(((()()(()))))()
(((()()()(()))))
(((()()()()())))
(((()()()())()))
(((()()()()))())
(((()()()())))()
(((()()())(())))
(((()()())()()))
(((()()())())())
(((()()())()))()
(((()()()))(()))
(((()()()))()())
(((()()()))())()
(((()()())))(())
(((()()())))()()
(((()())((()))))
(((()())(()())))
(((()())(())()))
(((()())(()))())
(((()())(())))()
(((()())()(())))
(((()())()()()))
(((()())()())())
(((()())()()))()
(((()())())(()))
(((()())())()())
(((()())())())()
(((()())()))(())
(((()())()))()()
(((()()))((())))
(((()()))(()()))
(((()()))(())())
(((()()))(()))()
(((()()))()(()))
(((()()))()()())
(((()()))()())()
(((()()))())(())
(((()()))())()()
(((()())))((()))
(((()())))(()())
(((()())))(())()
(((()())))()(())
(((()())))()()()
(((())(((())))))
(((())((()()))))
(((())((())())))
(((())((()))()))
(((())((())))())
(((())((()))))()
(((())(()(()))))
(((())(()()())))
(((())(()())()))
(((())(()()))())
(((())(()())))()
(((())(())(())))
(((())(())()()))
(((())(())())())
(((())(())()))()
(((())(()))(()))
(((())(()))()())
(((())(()))())()
(((())(())))(())
(((())(())))()()
(((())()((()))))
(((())()(()())))
(((())()(())()))
(((())()(()))())
(((())()(())))()
(((())()()(())))
(((())()()()()))
(((())()()())())
(((())()()()))()
(((())()())(()))
(((())()())()())
(((())()())())()
(((())()()))(())
(((())()()))()()
(((())())((())))
(((())())(()()))
(((())())(())())
(((())())(()))()
(((())())()(()))
(((())())()()())
(((())())()())()
(((())())())(())
(((())())())()()
(((())()))((()))
(((())()))(()())
(((())()))(())()
(((())()))()(())
(((())()))()()()
(((()))(((()))))
(((()))((()())))
(((()))((())()))
(((()))((()))())
(((()))((())))()
(((()))(()(())))
(((()))(()()()))
(((()))(()())())
(((()))(()()))()
(((()))(())(()))
(((()))(())()())
(((()))(())())()
(((()))(()))(())
(((()))(()))()()
(((()))()((())))
(((()))()(()()))
(((()))()(())())
(((()))()(()))()
(((()))()()(()))
(((()))()()()())
(((()))()()())()
(((()))()())(())
(((()))()())()()
(((()))())((()))
(((()))())(()())
(((()))())(())()
(((()))())()(())
(((()))())()()()
(((())))(((())))
(((())))((()()))
(((())))((())())
(((())))((()))()
(((())))(()(()))
(((())))(()()())
(((())))(()())()
(((())))(())(())
(((())))(())()()
(((())))()((()))
(((())))()(()())
(((())))()(())()
(((())))()()(())
(((())))()()()()
((()((((()))))))
((()(((()())))))
((()(((())()))))
((()(((()))())))
((()(((())))()))
((()(((()))))())
((()(((())))))()
((()((()(())))))
((()((()()()))))
((()((()())())))
((()((()()))()))
((()((()())))())
((()((()()))))()
((()((())(()))))
((()((())()())))
((()((())())()))
((()((())()))())
((()((())())))()
((()((()))(())))
((()((()))()()))
((()((()))())())
((()((()))()))()
((()((())))(()))
((()((())))()())
((()((())))())()
((()((()))))(())
((()((()))))()()
((()(()((())))))
((()(()(()()))))
((()(()(())())))
((()(()(()))()))
((()(()(())))())
((()(()(()))))()
((()(()()(()))))
((()(()()()())))
((()(()()())()))
((()(()()()))())
((()(()()())))()
((()(()())(())))
((()(()())()()))
((()(()())())())
((()(()())()))()
((()(()()))(()))
((()(()()))()())
((()(()()))())()
((()(()())))(())
((()(()())))()()
((()(())((()))))
((()(())(()())))
((()(())(())()))
((()(())(()))())
((()(())(())))()
((()(())()(())))
((()(())()()()))
((()(())()())())
((()(())()()))()
((()(())())(()))
((()(())())()())
((()(())())())()
((()(())()))(())
((()(())()))()()
((()(()))((())))
((()(()))(()()))
((()(()))(())())
((()(()))(()))()
((()(()))()(()))
((()(()))()()())
((()(()))()())()
((()(()))())(())
((()(()))())()()
((()(())))((()))
((()(())))(()())
((()(())))(())()
((()(())))()(())
((()(())))()()()
((()()(((())))))
((()()((()()))))
((()()((())())))
((()()((()))()))
((()()((())))())
((()()((()))))()
((()()(()(()))))
((()()(()()())))
((()()(()())()))
((()()(()()))())
((()()(()())))()
((()()(())(())))
((()()(())()()))
((()()(())())())
((()()(())()))()
((()()(()))(()))
((()()(()))()())
((()()(()))())()
((()()(())))(())
((()()(())))()()
((()()()((()))))
((()()()(()())))
((()()()(())()))
((()()()(()))())
((()()()(())))()
((()()()()(())))
((()()()()()()))
((()()()()())())
((()()()()()))()
((()()()())(()))
((()()()())()())
((()()()())())()
((()()()()))(())
((()()()()))()()
((()()())((())))
((()()())(()()))
((()()())(())())
((()()())(()))()
((()()())()(()))
((()()())()()())
((()()())()())()
((()()())())(())
((()()())())()()
((()()()))((()))
((()()()))(()())
((()()()))(())()
((()()()))()(())
((()()()))()()()
((()())(((()))))
((()())((()())))
((()())((())()))
((()())((()))())
((()())((())))()
((()())(()(())))
((()())(()()()))
((()())(()())())
((()())(()()))()
((()())(())(()))
((()())(())()())
((()())(())())()
((()())(()))(())
((()())(()))()()
((()())()((())))
((()())()(()()))
((()())()(())())
((()())()(()))()
((()())()()(()))
((()())()()()())
((()())()()())()
((()())()())(())
((()())()())()()
((()())())((()))
((()())())(()())
((()())())(())()
((()())())()(())
((()())())()()()
((()()))(((())))
((()()))((()()))
((()()))((())())
((()()))((()))()
((()()))(()(()))
((()()))(()()())
((()()))(()())()
((()()))(())(())
((()()))(())()()
((()()))()((()))
((()()))()(()())
((()()))()(())()
((()()))()()(())
((()()))()()()()
((())((((())))))
((())(((()()))))
((())(((())())))
((())(((()))()))
((())(((())))())
((())(((()))))()
((())((()(()))))
((())((()()())))
((())((()())()))
((())((()()))())
((())((()())))()
((())((())(())))
((())((())()()))
((())((())())())
((())((())()))()
((())((()))(()))
((())((()))()())
((())((()))())()
((())((())))(())
((())((())))()()
((())(()((()))))
((())(()(()())))
((())(()(())()))
((())(()(()))())
((())(()(())))()
((())(()()(())))
((())(()()()()))
((())(()()())())
((())(()()()))()
((())(()())(()))
((())(()())()())
((())(()())())()
((())(()()))(())
((())(()()))()()
((())(())((())))
((())(())(()()))
((())(())(())())
((())(())(()))()
((())(())()(()))
((())(())()()())
((())(())()())()
((())(())())(())
((())(())())()()
((())(()))((()))
((())(()))(()())
((())(()))(())()
((())(()))()(())
((())(()))()()()
((())()(((()))))
((())()((()())))
((())()((())()))
((())()((()))())
((())()((())))()
((())()(()(())))
((())()(()()()))
((())()(()())())
((())()(()()))()
((())()(())(()))
((())()(())()())
((())()(())())()
((())()(()))(())
((())()(()))()()
((())()()((())))
((())()()(()()))
((())()()(())())
((())()()(()))()
((())()()()(()))
((())()()()()())
((())()()()())()
((())()()())(())
((())()()())()()
((())()())((()))
((())()())(()())
((())()())(())()
((())()())()(())
((())()())()()()
((())())(((())))
((())())((()()))
((())())((())())
((())())((()))()
((())())(()(()))
((())())(()()())
((())())(()())()
((())())(())(())
((())())(())()()
((())())()((()))
((())())()(()())
((())())()(())()
((())())()()(())
((())())()()()()
((()))((((()))))
((()))(((()())))
((()))(((())()))
((()))(((()))())
((()))(((())))()
((()))((()(())))
((()))((()()()))
((()))((()())())
((()))((()()))()
((()))((())(()))
((()))((())()())
((()))((())())()
((()))((()))(())
((()))((()))()()
((()))(()((())))
((()))(()(()()))
((()))(()(())())
((()))(()(()))()
((()))(()()(()))
((()))(()()()())
((()))(()()())()
((()))(()())(())
((()))(()())()()
((()))(())((()))
((()))(())(()())
((()))(())(())()
((()))(())()(())
((()))(())()()()
((()))()(((())))
((()))()((()()))
((()))()((())())
((()))()((()))()
((()))()(()(()))
((()))()(()()())
((()))()(()())()
((()))()(())(())
((()))()(())()()
((()))()()((()))
((()))()()(()())
((()))()()(())()
((()))()()()(())
((()))()()()()()
(()(((((()))))))
(()((((()())))))
(()((((())()))))
(()((((()))())))
(()((((())))()))
(()((((()))))())
(()((((())))))()
(()(((()(())))))
(()(((()()()))))
(()(((()())())))
(()(((()()))()))
(()(((()())))())
(()(((()()))))()
(()(((())(()))))
(()(((())()())))
(()(((())())()))
(()(((())()))())
(()(((())())))()
(()(((()))(())))
(()(((()))()()))
(()(((()))())())
(()(((()))()))()
(()(((())))(()))
(()(((())))()())
(()(((())))())()
(()(((()))))(())
(()(((()))))()()
(()((()((())))))
(()((()(()()))))
(()((()(())())))
(()((()(()))()))
(()((()(())))())
(()((()(()))))()
(()((()()(()))))
(()((()()()())))
(()((()()())()))
(()((()()()))())
(()((()()())))()
(()((()())(())))
(()((()())()()))
(()((()())())())
(()((()())()))()
(()((()()))(()))
(()((()()))()())
(()((()()))())()
(()((()())))(())
(()((()())))()()
(()((())((()))))
(()((())(()())))
(()((())(())()))
(()((())(()))())
(()((())(())))()
(()((())()(())))
(()((())()()()))
(()((())()())())
(()((())()()))()
(()((())())(()))
(()((())())()())
(()((())())())()
(()((())()))(())
(()((())()))()()
(()((()))((())))
(()((()))(()()))
(()((()))(())())
(()((()))(()))()
(()((()))()(()))
(()((()))()()())
(()((()))()())()
(()((()))())(())
(()((()))())()()
(()((())))((()))
(()((())))(()())
(()((())))(())()
(()((())))()(())
(()((())))()()()
(()(()(((())))))
(()(()((()()))))
(()(()((())())))
(()(()((()))()))
(()(()((())))())
(()(()((()))))()
(()(()(()(()))))
(()(()(()()())))
(()(()(()())()))
(()(()(()()))())
(()(()(()())))()
(()(()(())(())))
(()(()(())()()))
(()(()(())())())
(()(()(())()))()
(()(()(()))(()))
(()(()(()))()())
(()(()(()))())()
(()(()(())))(())
(()(()(())))()()
(()(()()((()))))
(()(()()(()())))
(()(()()(())()))
(()(()()(()))())
(()(()()(())))()
(()(()()()(())))
(()(()()()()()))
(()(()()()())())
(()(()()()()))()
(()(()()())(()))
(()(()()())()())
(()(()()())())()
(()(()()()))(())
(()(()()()))()()
(()(()())((())))
(()(()())(()()))
(()(()())(())())
(()(()())(()))()
(()(()())()(()))
(()(()())()()())
(()(()())()())()
(()(()())())(())
(()(()())())()()
(()(()()))((()))
(()(()()))(()())
(()(()()))(())()
(()(()()))()(())
(()(()()))()()()
(()(())(((()))))
(()(())((()())))
(()(())((())()))
(()(())((()))())
(()(())((())))()
(()(())(()(())))
(()(())(()()()))
(()(())(()())())
(()(())(()()))()
(()(())(())(()))
(()(())(())()())
(()(())(())())()
(()(())(()))(())
(()(())(()))()()
(()(())()((())))
(()(())()(()()))
(()(())()(())())
(()(())()(()))()
(()(())()()(()))
(()(())()()()())
(()(())()()())()
(()(())()())(())
(()(())()())()()
(()(())())((()))
(()(())())(()())
(()(())())(())()
(()(())())()(())
(()(())())()()()
(()(()))(((())))
(()(()))((()()))
(()(()))((())())
(()(()))((()))()
(()(()))(()(()))
(()(()))(()()())
(()(()))(()())()
(()(()))(())(())
(()(()))(())()()
(()(()))()((()))
(()(()))()(()())
(()(()))()(())()
(()(()))()()(())
(()(()))()()()()
(()()((((())))))
(()()(((()()))))
(()()(((())())))
(()()(((()))()))
(()()(((())))())
(()()(((()))))()
(()()((()(()))))
(()()((()()())))
(()()((()())()))
(()()((()()))())
(()()((()())))()
(()()((())(())))
(()()((())()()))
(()()((())())())
(()()((())()))()
(()()((()))(()))
(()()((()))()())
(()()((()))())()
(()()((())))(())
(()()((())))()()
(()()(()((()))))
(()()(()(()())))
(()()(()(())()))
(()()(()(()))())
(()()(()(())))()
(()()(()()(())))
(()()(()()()()))
(()()(()()())())
(()()(()()()))()
(()()(()())(()))
(()()(()())()())
(()()(()())())()
(()()(()()))(())
(()()(()()))()()
(()()(())((())))
(()()(())(()()))
(()()(())(())())
(()()(())(()))()
(()()(())()(()))
(()()(())()()())
(()()(())()())()
(()()(())())(())
(()()(())())()()
(()()(()))((()))
(()()(()))(()())
(()()(()))(())()
(()()(()))()(())
(()()(()))()()()
(()()()(((()))))
(()()()((()())))
(()()()((())()))
(()()()((()))())
(()()()((())))()
(()()()(()(())))
(()()()(()()()))
(()()()(()())())
(()()()(()()))()
(()()()(())(()))
(()()()(())()())
(()()()(())())()
(()()()(()))(())
(()()()(()))()()
(()()()()((())))
(()()()()(()()))
(()()()()(())())
(()()()()(()))()
(()()()()()(()))
(()()()()()()())
(()()()()()())()
(()()()()())(())
(()()()()())()()
(()()()())((()))
(()()()())(()())
(()()()())(())()
(()()()())()(())
(()()()())()()()
(()()())(((())))
(()()())((()()))
(()()())((())())
(()()())((()))()
(()()())(()(()))
(()()())(()()())
(()()())(()())()
(()()())(())(())
(()()())(())()()
(()()())()((()))
(()()())()(()())
(()()())()(())()
(()()())()()(())
(()()())()()()()
(()())((((()))))
(()())(((()())))
(()())(((())()))
(()())(((()))())
(()())(((())))()
(()())((()(())))
(()())((()()()))
(()())((()())())
(()())((()()))()
(()())((())(()))
(()())((())()())
(()())((())())()
(()())((()))(())
(()())((()))()()
(()())(()((())))
(()())(()(()()))
(()())(()(())())
(()())(()(()))()
(()())(()()(()))
(()())(()()()())
(()())(()()())()
(()())(()())(())
(()())(()())()()
(()())(())((()))
(()())(())(()())
(()())(())(())()
(()())(())()(())
(()())(())()()()
(()())()(((())))
(()())()((()()))
(()())()((())())
(()())()((()))()
(()())()(()(()))
(()())()(()()())
(()())()(()())()
(()())()(())(())
(()())()(())()()
(()())()()((()))
(()())()()(()())
(()())()()(())()
(()())()()()(())
(()())()()()()()
(())(((((())))))
(())((((()()))))
(())((((())())))
(())((((()))()))
(())((((())))())
(())((((()))))()
(())(((()(()))))
(())(((()()())))
(())(((()())()))
(())(((()()))())
(())(((()())))()
(())(((())(())))
(())(((())()()))
(())(((())())())
(())(((())()))()
(())(((()))(()))
(())(((()))()())
(())(((()))())()
(())(((())))(())
(())(((())))()()
(())((()((()))))
(())((()(()())))
(())((()(())()))
(())((()(()))())
(())((()(())))()
(())((()()(())))
(())((()()()()))
(())((()()())())
(())((()()()))()
(())((()())(()))
(())((()())()())
(())((()())())()
(())((()()))(())
(())((()()))()()
(())((())((())))
(())((())(()()))
(())((())(())())
(())((())(()))()
(())((())()(()))
(())((())()()())
(())((())()())()
(())((())())(())
(())((())())()()
(())((()))((()))
(())((()))(()())
(())((()))(())()
(())((()))()(())
(())((()))()()()
(())(()(((()))))
(())(()((()())))
(())(()((())()))
(())(()((()))())
(())(()((())))()
(())(()(()(())))
(())(()(()()()))
(())(()(()())())
(())(()(()()))()
(())(()(())(()))
(())(()(())()())
(())(()(())())()
(())(()(()))(())
(())(()(()))()()
(())(()()((())))
(())(()()(()()))
(())(()()(())())
(())(()()(()))()
(())(()()()(()))
(())(()()()()())
(())(()()()())()
(())(()()())(())
(())(()()())()()
(())(()())((()))
(())(()())(()())
(())(()())(())()
(())(()())()(())
(())(()())()()()
(())(())(((())))
(())(())((()()))
(())(())((())())
(())(())((()))()
(())(())(()(()))
(())(())(()()())
(())(())(()())()
(())(())(())(())
(())(())(())()()
(())(())()((()))
(())(())()(()())
(())(())()(())()
(())(())()()(())
(())(())()()()()
(())()((((()))))
(())()(((()())))
(())()(((())()))
(())()(((()))())
(())()(((())))()
(())()((()(())))
(())()((()()()))
(())()((()())())
(())()((()()))()
(())()((())(()))
(())()((())()())
(())()((())())()
(())()((()))(())
(())()((()))()()
(())()(()((())))
(())()(()(()()))
(())()(()(())())
(())()(()(()))()
(())()(()()(()))
(())()(()()()())
(())()(()()())()
(())()(()())(())
(())()(()())()()
(())()(())((()))
(())()(())(()())
(())()(())(())()
(())()(())()(())
(())()(())()()()
(())()()(((())))
(())()()((()()))
(())()()((())())
(())()()((()))()
(())()()(()(()))
(())()()(()()())
(())()()(()())()
(())()()(())(())
(())()()(())()()
(())()()()((()))
(())()()()(()())
(())()()()(())()
(())()()()()(())
(())()()()()()()
()((((((()))))))
()(((((()())))))
()(((((())()))))
()(((((()))())))
()(((((())))()))
()(((((()))))())
()(((((())))))()
()((((()(())))))
()((((()()()))))
()((((()())())))
()((((()()))()))
()((((()())))())
()((((()()))))()
()((((())(()))))
()((((())()())))
()((((())())()))
()((((())()))())
()((((())())))()
()((((()))(())))
()((((()))()()))
()((((()))())())
()((((()))()))()
()((((())))(()))
()((((())))()())
()((((())))())()
()((((()))))(())
()((((()))))()()
()(((()((())))))
()(((()(()()))))
()(((()(())())))
()(((()(()))()))
()(((()(())))())
()(((()(()))))()
()(((()()(()))))
()(((()()()())))
()(((()()())()))
()(((()()()))())
()(((()()())))()
()(((()())(())))
()(((()())()()))
()(((()())())())
()(((()())()))()
()(((()()))(()))
()(((()()))()())
()(((()()))())()
()(((()())))(())
()(((()())))()()
()(((())((()))))
()(((())(()())))
()(((())(())()))
()(((())(()))())
()(((())(())))()
()(((())()(())))
()(((())()()()))
()(((())()())())
()(((())()()))()
()(((())())(()))
()(((())())()())
()(((())())())()
()(((())()))(())
()(((())()))()()
()(((()))((())))
()(((()))(()()))
()(((()))(())())
()(((()))(()))()
()(((()))()(()))
()(((()))()()())
()(((()))()())()
()(((()))())(())
()(((()))())()()
()(((())))((()))
()(((())))(()())
()(((())))(())()
()(((())))()(())
()(((())))()()()
()((()(((())))))
()((()((()()))))
()((()((())())))
()((()((()))()))
()((()((())))())
()((()((()))))()
()((()(()(()))))
()((()(()()())))
()((()(()())()))
()((()(()()))())
()((()(()())))()
()((()(())(())))
()((()(())()()))
()((()(())())())
()((()(())()))()
()((()(()))(()))
()((()(()))()())
()((()(()))())()
()((()(())))(())
()((()(())))()()
()((()()((()))))
()((()()(()())))
()((()()(())()))
()((()()(()))())
()((()()(())))()
()((()()()(())))
()((()()()()()))
()((()()()())())
()((()()()()))()
()((()()())(()))
()((()()())()())
()((()()())())()
()((()()()))(())
()((()()()))()()
()((()())((())))
()((()())(()()))
()((()())(())())
()((()())(()))()
()((()())()(()))
()((()())()()())
()((()())()())()
()((()())())(())
()((()())())()()
()((()()))((()))
()((()()))(()())
()((()()))(())()
()((()()))()(())
()((()()))()()()
()((())(((()))))
()((())((()())))
()((())((())()))
()((())((()))())
()((())((())))()
()((())(()(())))
()((())(()()()))
()((())(()())())
()((())(()()))()
()((())(())(()))
()((())(())()())
()((())(())())()
()((())(()))(())
()((())(()))()()
()((())()((())))
()((())()(()()))
()((())()(())())
()((())()(()))()
()((())()()(()))
()((())()()()())
()((())()()())()
()((())()())(())
()((())()())()()
()((())())((()))
()((())())(()())
()((())())(())()
()((())())()(())
()((())())()()()
()((()))(((())))
()((()))((()()))
()((()))((())())
()((()))((()))()
()((()))(()(()))
()((()))(()()())
()((()))(()())()
()((()))(())(())
()((()))(())()()
()((()))()((()))
()((()))()(()())
()((()))()(())()
()((()))()()(())
()((()))()()()()
()(()((((())))))
()(()(((()()))))
()(()(((())())))
()(()(((()))()))
()(()(((())))())
()(()(((()))))()
()(()((()(()))))
()(()((()()())))
()(()((()())()))
()(()((()()))())
()(()((()())))()
()(()((())(())))
()(()((())()()))
()(()((())())())
()(()((())()))()
()(()((()))(()))
()(()((()))()())
()(()((()))())()
()(()((())))(())
()(()((())))()()
()(()(()((()))))
()(()(()(()())))
()(()(()(())()))
()(()(()(()))())
()(()(()(())))()
()(()(()()(())))
()(()(()()()()))
()(()(()()())())
()(()(()()()))()
()(()(()())(()))
()(()(()())()())
()(()(()())())()
()(()(()()))(())
()(()(()()))()()
()(()(())((())))
()(()(())(()()))
()(()(())(())())
()(()(())(()))()
()(()(())()(()))
()(()(())()()())
()(()(())()())()
()(()(())())(())
()(()(())())()()
()(()(()))((()))
()(()(()))(()())
()(()(()))(())()
()(()(()))()(())
()(()(()))()()()
()(()()(((()))))
()(()()((()())))
()(()()((())()))
()(()()((()))())
()(()()((())))()
()(()()(()(())))
()(()()(()()()))
()(()()(()())())
()(()()(()()))()
()(()()(())(()))
()(()()(())()())
()(()()(())())()
()(()()(()))(())
()(()()(()))()()
()(()()()((())))
()(()()()(()()))
()(()()()(())())
()(()()()(()))()
()(()()()()(()))
()(()()()()()())
()(()()()()())()
()(()()()())(())
()(()()()())()()
()(()()())((()))
()(()()())(()())
()(()()())(())()
()(()()())()(())
()(()()())()()()
()(()())(((())))
()(()())((()()))
()(()())((())())
()(()())((()))()
()(()())(()(()))
()(()())(()()())
()(()())(()())()
()(()())(())(())
()(()())(())()()
()(()())()((()))
()(()())()(()())
()(()())()(())()
()(()())()()(())
()(()())()()()()
()(())((((()))))
()(())(((()())))
()(())(((())()))
()(())(((()))())
()(())(((())))()
()(())((()(())))
()(())((()()()))
()(())((()())())
()(())((()()))()
()(())((())(()))
()(())((())()())
()(())((())())()
()(())((()))(())
()(())((()))()()
()(())(()((())))
()(())(()(()()))
()(())(()(())())
()(())(()(()))()
()(())(()()(()))
()(())(()()()())
()(())(()()())()
()(())(()())(())
()(())(()())()()
()(())(())((()))
()(())(())(()())
()(())(())(())()
()(())(())()(())
()(())(())()()()
()(())()(((())))
()(())()((()()))
()(())()((())())
()(())()((()))()
()(())()(()(()))
()(())()(()()())
()(())()(()())()
()(())()(())(())
()(())()(())()()
()(())()()((()))
()(())()()(()())
()(())()()(())()
()(())()()()(())
()(())()()()()()
()()(((((())))))
()()((((()()))))
()()((((())())))
()()((((()))()))
()()((((())))())
()()((((()))))()
()()(((()(()))))
()()(((()()())))
()()(((()())()))
()()(((()()))())
()()(((()())))()
()()(((())(())))
()()(((())()()))
()()(((())())())
()()(((())()))()
()()(((()))(()))
()()(((()))()())
()()(((()))())()
()()(((())))(())
()()(((())))()()
()()((()((()))))
()()((()(()())))
()()((()(())()))
()()((()(()))())
()()((()(())))()
()()((()()(())))
()()((()()()()))
()()((()()())())
()()((()()()))()
()()((()())(()))
()()((()())()())
()()((()())())()
()()((()()))(())
()()((()()))()()
()()((())((())))
()()((())(()()))
()()((())(())())
()()((())(()))()
()()((())()(()))
()()((())()()())
()()((())()())()
()()((())())(())
()()((())())()()
()()((()))((()))
()()((()))(()())
()()((()))(())()
()()((()))()(())
()()((()))()()()
()()(()(((()))))
()()(()((()())))
()()(()((())()))
()()(()((()))())
()()(()((())))()
()()(()(()(())))
()()(()(()()()))
()()(()(()())())
()()(()(()()))()
()()(()(())(()))
()()(()(())()())
()()(()(())())()
()()(()(()))(())
()()(()(()))()()
()()(()()((())))
()()(()()(()()))
()()(()()(())())
()()(()()(()))()
()()(()()()(()))
()()(()()()()())
()()(()()()())()
()()(()()())(())
()()(()()())()()
()()(()())((()))
()()(()())(()())
()()(()())(())()
()()(()())()(())
()()(()())()()()
()()(())(((())))
()()(())((()()))
()()(())((())())
()()(())((()))()
()()(())(()(()))
()()(())(()()())
()()(())(()())()
()()(())(())(())
()()(())(())()()
()()(())()((()))
()()(())()(()())
()()(())()(())()
()()(())()()(())
()()(())()()()()
()()()((((()))))
()()()(((()())))
()()()(((())()))
()()()(((()))())
()()()(((())))()
()()()((()(())))
()()()((()()()))
()()()((()())())
()()()((()()))()
()()()((())(()))
()()()((())()())
()()()((())())()
()()()((()))(())
()()()((()))()()
()()()(()((())))
()()()(()(()()))
()()()(()(())())
()()()(()(()))()
()()()(()()(()))
()()()(()()()())
()()()(()()())()
()()()(()())(())
()()()(()())()()
()()()(())((()))
()()()(())(()())
()()()(())(())()
()()()(())()(())
()()()(())()()()
()()()()(((())))
()()()()((()()))
()()()()((())())
()()()()((()))()
()()()()(()(()))
()()()()(()()())
()()()()(()())()
()()()()(())(())
()()()()(())()()
()()()()()((()))
()()()()()(()())
()()()()()(())()
()()()()()()(())
()()()()()()()()$ex$),
    ('01H100000000000000060S0001', $sl$word-search$sl$, 'sample', 1, $in$3 4
ABCE
SFCS
ADEE
ABCCED
$in$, $ex$true$ex$),
    ('01H100000000000000060S0002', $sl$word-search$sl$, 'sample', 2, $in$3 4
ABCE
SFCS
ADEE
SEE
$in$, $ex$true$ex$),
    ('01H100000000000000060H0001', $sl$word-search$sl$, 'hidden', 1, $in$3 4
ABCE
SFCS
ADEE
ABCB
$in$, $ex$false$ex$),
    ('01H100000000000000060H0002', $sl$word-search$sl$, 'hidden', 2, $in$4 4
ABCD
HGFE
IJKL
PONM
ABCDEFGHIJKLMNO
$in$, $ex$true$ex$),
    ('01H100000000000000060H0003', $sl$word-search$sl$, 'hidden', 3, $in$5 5
AAAAA
AAAAA
AAAAA
AAAAA
AAAAB
AAAAAAAAAC
$in$, $ex$false$ex$),
    ('01H100000000000000060H0004', $sl$word-search$sl$, 'hidden', 4, $in$4 5
Hello
World
LeetG
oCode
HellldGedoCoL
$in$, $ex$true$ex$),
    ('01H100000000000000060E0001', $sl$word-search$sl$, 'edge', 1, $in$1 1
a
a
$in$, $ex$true$ex$),
    ('01H100000000000000060E0002', $sl$word-search$sl$, 'edge', 2, $in$1 1
a
b
$in$, $ex$false$ex$),
    ('01H100000000000000060E0003', $sl$word-search$sl$, 'edge', 3, $in$1 6
abcdef
fedcba
$in$, $ex$true$ex$),
    ('01H100000000000000061S0001', $sl$palindrome-partitioning$sl$, 'sample', 1, $in$aab$in$, $ex$a a b
aa b$ex$),
    ('01H100000000000000061S0002', $sl$palindrome-partitioning$sl$, 'sample', 2, $in$a$in$, $ex$a$ex$),
    ('01H100000000000000061H0001', $sl$palindrome-partitioning$sl$, 'hidden', 1, $in$aba$in$, $ex$a b a
aba$ex$),
    ('01H100000000000000061H0002', $sl$palindrome-partitioning$sl$, 'hidden', 2, $in$abba$in$, $ex$a b b a
a bb a
abba$ex$),
    ('01H100000000000000061H0003', $sl$palindrome-partitioning$sl$, 'hidden', 3, $in$aabb$in$, $ex$a a b b
a a bb
aa b b
aa bb$ex$),
    ('01H100000000000000061H0004', $sl$palindrome-partitioning$sl$, 'hidden', 4, $in$efe$in$, $ex$e f e
efe$ex$),
    ('01H100000000000000061H0005', $sl$palindrome-partitioning$sl$, 'hidden', 5, $in$ababa$in$, $ex$a b a b a
a b aba
a bab a
aba b a
ababa$ex$),
    ('01H100000000000000061E0001', $sl$palindrome-partitioning$sl$, 'edge', 1, $in$z$in$, $ex$z$ex$),
    ('01H100000000000000061E0002', $sl$palindrome-partitioning$sl$, 'edge', 2, $in$aaaaaaaaaa$in$, $ex$a a a a a a a a a a
a a a a a a a a aa
a a a a a a a aa a
a a a a a a a aaa
a a a a a a aa a a
a a a a a a aa aa
a a a a a a aaa a
a a a a a a aaaa
a a a a a aa a a a
a a a a a aa a aa
a a a a a aa aa a
a a a a a aa aaa
a a a a a aaa a a
a a a a a aaa aa
a a a a a aaaa a
a a a a a aaaaa
a a a a aa a a a a
a a a a aa a a aa
a a a a aa a aa a
a a a a aa a aaa
a a a a aa aa a a
a a a a aa aa aa
a a a a aa aaa a
a a a a aa aaaa
a a a a aaa a a a
a a a a aaa a aa
a a a a aaa aa a
a a a a aaa aaa
a a a a aaaa a a
a a a a aaaa aa
a a a a aaaaa a
a a a a aaaaaa
a a a aa a a a a a
a a a aa a a a aa
a a a aa a a aa a
a a a aa a a aaa
a a a aa a aa a a
a a a aa a aa aa
a a a aa a aaa a
a a a aa a aaaa
a a a aa aa a a a
a a a aa aa a aa
a a a aa aa aa a
a a a aa aa aaa
a a a aa aaa a a
a a a aa aaa aa
a a a aa aaaa a
a a a aa aaaaa
a a a aaa a a a a
a a a aaa a a aa
a a a aaa a aa a
a a a aaa a aaa
a a a aaa aa a a
a a a aaa aa aa
a a a aaa aaa a
a a a aaa aaaa
a a a aaaa a a a
a a a aaaa a aa
a a a aaaa aa a
a a a aaaa aaa
a a a aaaaa a a
a a a aaaaa aa
a a a aaaaaa a
a a a aaaaaaa
a a aa a a a a a a
a a aa a a a a aa
a a aa a a a aa a
a a aa a a a aaa
a a aa a a aa a a
a a aa a a aa aa
a a aa a a aaa a
a a aa a a aaaa
a a aa a aa a a a
a a aa a aa a aa
a a aa a aa aa a
a a aa a aa aaa
a a aa a aaa a a
a a aa a aaa aa
a a aa a aaaa a
a a aa a aaaaa
a a aa aa a a a a
a a aa aa a a aa
a a aa aa a aa a
a a aa aa a aaa
a a aa aa aa a a
a a aa aa aa aa
a a aa aa aaa a
a a aa aa aaaa
a a aa aaa a a a
a a aa aaa a aa
a a aa aaa aa a
a a aa aaa aaa
a a aa aaaa a a
a a aa aaaa aa
a a aa aaaaa a
a a aa aaaaaa
a a aaa a a a a a
a a aaa a a a aa
a a aaa a a aa a
a a aaa a a aaa
a a aaa a aa a a
a a aaa a aa aa
a a aaa a aaa a
a a aaa a aaaa
a a aaa aa a a a
a a aaa aa a aa
a a aaa aa aa a
a a aaa aa aaa
a a aaa aaa a a
a a aaa aaa aa
a a aaa aaaa a
a a aaa aaaaa
a a aaaa a a a a
a a aaaa a a aa
a a aaaa a aa a
a a aaaa a aaa
a a aaaa aa a a
a a aaaa aa aa
a a aaaa aaa a
a a aaaa aaaa
a a aaaaa a a a
a a aaaaa a aa
a a aaaaa aa a
a a aaaaa aaa
a a aaaaaa a a
a a aaaaaa aa
a a aaaaaaa a
a a aaaaaaaa
a aa a a a a a a a
a aa a a a a a aa
a aa a a a a aa a
a aa a a a a aaa
a aa a a a aa a a
a aa a a a aa aa
a aa a a a aaa a
a aa a a a aaaa
a aa a a aa a a a
a aa a a aa a aa
a aa a a aa aa a
a aa a a aa aaa
a aa a a aaa a a
a aa a a aaa aa
a aa a a aaaa a
a aa a a aaaaa
a aa a aa a a a a
a aa a aa a a aa
a aa a aa a aa a
a aa a aa a aaa
a aa a aa aa a a
a aa a aa aa aa
a aa a aa aaa a
a aa a aa aaaa
a aa a aaa a a a
a aa a aaa a aa
a aa a aaa aa a
a aa a aaa aaa
a aa a aaaa a a
a aa a aaaa aa
a aa a aaaaa a
a aa a aaaaaa
a aa aa a a a a a
a aa aa a a a aa
a aa aa a a aa a
a aa aa a a aaa
a aa aa a aa a a
a aa aa a aa aa
a aa aa a aaa a
a aa aa a aaaa
a aa aa aa a a a
a aa aa aa a aa
a aa aa aa aa a
a aa aa aa aaa
a aa aa aaa a a
a aa aa aaa aa
a aa aa aaaa a
a aa aa aaaaa
a aa aaa a a a a
a aa aaa a a aa
a aa aaa a aa a
a aa aaa a aaa
a aa aaa aa a a
a aa aaa aa aa
a aa aaa aaa a
a aa aaa aaaa
a aa aaaa a a a
a aa aaaa a aa
a aa aaaa aa a
a aa aaaa aaa
a aa aaaaa a a
a aa aaaaa aa
a aa aaaaaa a
a aa aaaaaaa
a aaa a a a a a a
a aaa a a a a aa
a aaa a a a aa a
a aaa a a a aaa
a aaa a a aa a a
a aaa a a aa aa
a aaa a a aaa a
a aaa a a aaaa
a aaa a aa a a a
a aaa a aa a aa
a aaa a aa aa a
a aaa a aa aaa
a aaa a aaa a a
a aaa a aaa aa
a aaa a aaaa a
a aaa a aaaaa
a aaa aa a a a a
a aaa aa a a aa
a aaa aa a aa a
a aaa aa a aaa
a aaa aa aa a a
a aaa aa aa aa
a aaa aa aaa a
a aaa aa aaaa
a aaa aaa a a a
a aaa aaa a aa
a aaa aaa aa a
a aaa aaa aaa
a aaa aaaa a a
a aaa aaaa aa
a aaa aaaaa a
a aaa aaaaaa
a aaaa a a a a a
a aaaa a a a aa
a aaaa a a aa a
a aaaa a a aaa
a aaaa a aa a a
a aaaa a aa aa
a aaaa a aaa a
a aaaa a aaaa
a aaaa aa a a a
a aaaa aa a aa
a aaaa aa aa a
a aaaa aa aaa
a aaaa aaa a a
a aaaa aaa aa
a aaaa aaaa a
a aaaa aaaaa
a aaaaa a a a a
a aaaaa a a aa
a aaaaa a aa a
a aaaaa a aaa
a aaaaa aa a a
a aaaaa aa aa
a aaaaa aaa a
a aaaaa aaaa
a aaaaaa a a a
a aaaaaa a aa
a aaaaaa aa a
a aaaaaa aaa
a aaaaaaa a a
a aaaaaaa aa
a aaaaaaaa a
a aaaaaaaaa
aa a a a a a a a a
aa a a a a a a aa
aa a a a a a aa a
aa a a a a a aaa
aa a a a a aa a a
aa a a a a aa aa
aa a a a a aaa a
aa a a a a aaaa
aa a a a aa a a a
aa a a a aa a aa
aa a a a aa aa a
aa a a a aa aaa
aa a a a aaa a a
aa a a a aaa aa
aa a a a aaaa a
aa a a a aaaaa
aa a a aa a a a a
aa a a aa a a aa
aa a a aa a aa a
aa a a aa a aaa
aa a a aa aa a a
aa a a aa aa aa
aa a a aa aaa a
aa a a aa aaaa
aa a a aaa a a a
aa a a aaa a aa
aa a a aaa aa a
aa a a aaa aaa
aa a a aaaa a a
aa a a aaaa aa
aa a a aaaaa a
aa a a aaaaaa
aa a aa a a a a a
aa a aa a a a aa
aa a aa a a aa a
aa a aa a a aaa
aa a aa a aa a a
aa a aa a aa aa
aa a aa a aaa a
aa a aa a aaaa
aa a aa aa a a a
aa a aa aa a aa
aa a aa aa aa a
aa a aa aa aaa
aa a aa aaa a a
aa a aa aaa aa
aa a aa aaaa a
aa a aa aaaaa
aa a aaa a a a a
aa a aaa a a aa
aa a aaa a aa a
aa a aaa a aaa
aa a aaa aa a a
aa a aaa aa aa
aa a aaa aaa a
aa a aaa aaaa
aa a aaaa a a a
aa a aaaa a aa
aa a aaaa aa a
aa a aaaa aaa
aa a aaaaa a a
aa a aaaaa aa
aa a aaaaaa a
aa a aaaaaaa
aa aa a a a a a a
aa aa a a a a aa
aa aa a a a aa a
aa aa a a a aaa
aa aa a a aa a a
aa aa a a aa aa
aa aa a a aaa a
aa aa a a aaaa
aa aa a aa a a a
aa aa a aa a aa
aa aa a aa aa a
aa aa a aa aaa
aa aa a aaa a a
aa aa a aaa aa
aa aa a aaaa a
aa aa a aaaaa
aa aa aa a a a a
aa aa aa a a aa
aa aa aa a aa a
aa aa aa a aaa
aa aa aa aa a a
aa aa aa aa aa
aa aa aa aaa a
aa aa aa aaaa
aa aa aaa a a a
aa aa aaa a aa
aa aa aaa aa a
aa aa aaa aaa
aa aa aaaa a a
aa aa aaaa aa
aa aa aaaaa a
aa aa aaaaaa
aa aaa a a a a a
aa aaa a a a aa
aa aaa a a aa a
aa aaa a a aaa
aa aaa a aa a a
aa aaa a aa aa
aa aaa a aaa a
aa aaa a aaaa
aa aaa aa a a a
aa aaa aa a aa
aa aaa aa aa a
aa aaa aa aaa
aa aaa aaa a a
aa aaa aaa aa
aa aaa aaaa a
aa aaa aaaaa
aa aaaa a a a a
aa aaaa a a aa
aa aaaa a aa a
aa aaaa a aaa
aa aaaa aa a a
aa aaaa aa aa
aa aaaa aaa a
aa aaaa aaaa
aa aaaaa a a a
aa aaaaa a aa
aa aaaaa aa a
aa aaaaa aaa
aa aaaaaa a a
aa aaaaaa aa
aa aaaaaaa a
aa aaaaaaaa
aaa a a a a a a a
aaa a a a a a aa
aaa a a a a aa a
aaa a a a a aaa
aaa a a a aa a a
aaa a a a aa aa
aaa a a a aaa a
aaa a a a aaaa
aaa a a aa a a a
aaa a a aa a aa
aaa a a aa aa a
aaa a a aa aaa
aaa a a aaa a a
aaa a a aaa aa
aaa a a aaaa a
aaa a a aaaaa
aaa a aa a a a a
aaa a aa a a aa
aaa a aa a aa a
aaa a aa a aaa
aaa a aa aa a a
aaa a aa aa aa
aaa a aa aaa a
aaa a aa aaaa
aaa a aaa a a a
aaa a aaa a aa
aaa a aaa aa a
aaa a aaa aaa
aaa a aaaa a a
aaa a aaaa aa
aaa a aaaaa a
aaa a aaaaaa
aaa aa a a a a a
aaa aa a a a aa
aaa aa a a aa a
aaa aa a a aaa
aaa aa a aa a a
aaa aa a aa aa
aaa aa a aaa a
aaa aa a aaaa
aaa aa aa a a a
aaa aa aa a aa
aaa aa aa aa a
aaa aa aa aaa
aaa aa aaa a a
aaa aa aaa aa
aaa aa aaaa a
aaa aa aaaaa
aaa aaa a a a a
aaa aaa a a aa
aaa aaa a aa a
aaa aaa a aaa
aaa aaa aa a a
aaa aaa aa aa
aaa aaa aaa a
aaa aaa aaaa
aaa aaaa a a a
aaa aaaa a aa
aaa aaaa aa a
aaa aaaa aaa
aaa aaaaa a a
aaa aaaaa aa
aaa aaaaaa a
aaa aaaaaaa
aaaa a a a a a a
aaaa a a a a aa
aaaa a a a aa a
aaaa a a a aaa
aaaa a a aa a a
aaaa a a aa aa
aaaa a a aaa a
aaaa a a aaaa
aaaa a aa a a a
aaaa a aa a aa
aaaa a aa aa a
aaaa a aa aaa
aaaa a aaa a a
aaaa a aaa aa
aaaa a aaaa a
aaaa a aaaaa
aaaa aa a a a a
aaaa aa a a aa
aaaa aa a aa a
aaaa aa a aaa
aaaa aa aa a a
aaaa aa aa aa
aaaa aa aaa a
aaaa aa aaaa
aaaa aaa a a a
aaaa aaa a aa
aaaa aaa aa a
aaaa aaa aaa
aaaa aaaa a a
aaaa aaaa aa
aaaa aaaaa a
aaaa aaaaaa
aaaaa a a a a a
aaaaa a a a aa
aaaaa a a aa a
aaaaa a a aaa
aaaaa a aa a a
aaaaa a aa aa
aaaaa a aaa a
aaaaa a aaaa
aaaaa aa a a a
aaaaa aa a aa
aaaaa aa aa a
aaaaa aa aaa
aaaaa aaa a a
aaaaa aaa aa
aaaaa aaaa a
aaaaa aaaaa
aaaaaa a a a a
aaaaaa a a aa
aaaaaa a aa a
aaaaaa a aaa
aaaaaa aa a a
aaaaaa aa aa
aaaaaa aaa a
aaaaaa aaaa
aaaaaaa a a a
aaaaaaa a aa
aaaaaaa aa a
aaaaaaa aaa
aaaaaaaa a a
aaaaaaaa aa
aaaaaaaaa a
aaaaaaaaaa$ex$),
    ('01H100000000000000062S0001', $sl$n-queens$sl$, 'sample', 1, $in$4$in$, $ex$1 3 0 2
2 0 3 1$ex$),
    ('01H100000000000000062S0002', $sl$n-queens$sl$, 'sample', 2, $in$1$in$, $ex$0$ex$),
    ('01H100000000000000062H0001', $sl$n-queens$sl$, 'hidden', 1, $in$5$in$, $ex$0 2 4 1 3
0 3 1 4 2
1 3 0 2 4
1 4 2 0 3
2 0 3 1 4
2 4 1 3 0
3 0 2 4 1
3 1 4 2 0
4 1 3 0 2
4 2 0 3 1$ex$),
    ('01H100000000000000062H0002', $sl$n-queens$sl$, 'hidden', 2, $in$6$in$, $ex$1 3 5 0 2 4
2 5 1 4 0 3
3 0 4 1 5 2
4 2 0 5 3 1$ex$),
    ('01H100000000000000062H0003', $sl$n-queens$sl$, 'hidden', 3, $in$7$in$, $ex$0 2 4 6 1 3 5
0 3 6 2 5 1 4
0 4 1 5 2 6 3
0 5 3 1 6 4 2
1 3 0 6 4 2 5
1 3 5 0 2 4 6
1 4 0 3 6 2 5
1 4 2 0 6 3 5
1 4 6 3 0 2 5
1 5 2 6 3 0 4
1 6 4 2 0 5 3
2 0 5 1 4 6 3
2 0 5 3 1 6 4
2 4 6 1 3 5 0
2 5 1 4 0 3 6
2 6 1 3 5 0 4
2 6 3 0 4 1 5
3 0 2 5 1 6 4
3 0 4 1 5 2 6
3 1 6 4 2 0 5
3 5 0 2 4 6 1
3 6 2 5 1 4 0
3 6 4 1 5 0 2
4 0 3 6 2 5 1
4 0 5 3 1 6 2
4 1 5 2 6 3 0
4 2 0 5 3 1 6
4 6 1 3 5 0 2
4 6 1 5 2 0 3
5 0 2 4 6 1 3
5 1 4 0 3 6 2
5 2 0 3 6 4 1
5 2 4 6 0 3 1
5 2 6 3 0 4 1
5 3 1 6 4 2 0
5 3 6 0 2 4 1
6 1 3 5 0 2 4
6 2 5 1 4 0 3
6 3 0 4 1 5 2
6 4 2 0 5 3 1$ex$),
    ('01H100000000000000062H0004', $sl$n-queens$sl$, 'hidden', 4, $in$8$in$, $ex$0 4 7 5 2 6 1 3
0 5 7 2 6 3 1 4
0 6 3 5 7 1 4 2
0 6 4 7 1 3 5 2
1 3 5 7 2 0 6 4
1 4 6 0 2 7 5 3
1 4 6 3 0 7 5 2
1 5 0 6 3 7 2 4
1 5 7 2 0 3 6 4
1 6 2 5 7 4 0 3
1 6 4 7 0 3 5 2
1 7 5 0 2 4 6 3
2 0 6 4 7 1 3 5
2 4 1 7 0 6 3 5
2 4 1 7 5 3 6 0
2 4 6 0 3 1 7 5
2 4 7 3 0 6 1 5
2 5 1 4 7 0 6 3
2 5 1 6 0 3 7 4
2 5 1 6 4 0 7 3
2 5 3 0 7 4 6 1
2 5 3 1 7 4 6 0
2 5 7 0 3 6 4 1
2 5 7 0 4 6 1 3
2 5 7 1 3 0 6 4
2 6 1 7 4 0 3 5
2 6 1 7 5 3 0 4
2 7 3 6 0 5 1 4
3 0 4 7 1 6 2 5
3 0 4 7 5 2 6 1
3 1 4 7 5 0 2 6
3 1 6 2 5 7 0 4
3 1 6 2 5 7 4 0
3 1 6 4 0 7 5 2
3 1 7 4 6 0 2 5
3 1 7 5 0 2 4 6
3 5 0 4 1 7 2 6
3 5 7 1 6 0 2 4
3 5 7 2 0 6 4 1
3 6 0 7 4 1 5 2
3 6 2 7 1 4 0 5
3 6 4 1 5 0 2 7
3 6 4 2 0 5 7 1
3 7 0 2 5 1 6 4
3 7 0 4 6 1 5 2
3 7 4 2 0 6 1 5
4 0 3 5 7 1 6 2
4 0 7 3 1 6 2 5
4 0 7 5 2 6 1 3
4 1 3 5 7 2 0 6
4 1 3 6 2 7 5 0
4 1 5 0 6 3 7 2
4 1 7 0 3 6 2 5
4 2 0 5 7 1 3 6
4 2 0 6 1 7 5 3
4 2 7 3 6 0 5 1
4 6 0 2 7 5 3 1
4 6 0 3 1 7 5 2
4 6 1 3 7 0 2 5
4 6 1 5 2 0 3 7
4 6 1 5 2 0 7 3
4 6 3 0 2 7 5 1
4 7 3 0 2 5 1 6
4 7 3 0 6 1 5 2
5 0 4 1 7 2 6 3
5 1 6 0 2 4 7 3
5 1 6 0 3 7 4 2
5 2 0 6 4 7 1 3
5 2 0 7 3 1 6 4
5 2 0 7 4 1 3 6
5 2 4 6 0 3 1 7
5 2 4 7 0 3 1 6
5 2 6 1 3 7 0 4
5 2 6 1 7 4 0 3
5 2 6 3 0 7 1 4
5 3 0 4 7 1 6 2
5 3 1 7 4 6 0 2
5 3 6 0 2 4 1 7
5 3 6 0 7 1 4 2
5 7 1 3 0 6 4 2
6 0 2 7 5 3 1 4
6 1 3 0 7 4 2 5
6 1 5 2 0 3 7 4
6 2 0 5 7 4 1 3
6 2 7 1 4 0 5 3
6 3 1 4 7 0 2 5
6 3 1 7 5 0 2 4
6 4 2 0 5 7 1 3
7 1 3 0 6 4 2 5
7 1 4 2 0 6 3 5
7 2 0 5 1 4 6 3
7 3 0 2 5 1 6 4$ex$),
    ('01H100000000000000062H0005', $sl$n-queens$sl$, 'hidden', 5, $in$9$in$, $ex$0 2 5 7 1 3 8 6 4
0 2 6 1 7 4 8 3 5
0 2 7 5 8 1 4 6 3
0 3 1 7 5 8 2 4 6
0 3 5 2 8 1 7 4 6
0 3 5 7 1 4 2 8 6
0 3 6 2 7 1 4 8 5
0 3 6 8 1 4 7 5 2
0 3 7 2 8 6 4 1 5
0 4 1 5 8 2 7 3 6
0 4 6 1 5 2 8 3 7
0 4 6 8 2 7 1 3 5
0 4 6 8 3 1 7 5 2
0 4 8 1 5 7 2 6 3
0 4 8 5 3 1 7 2 6
0 5 1 8 6 3 7 2 4
0 5 3 1 6 8 2 4 7
0 5 3 1 7 2 8 6 4
0 5 7 2 6 3 1 8 4
0 5 7 4 1 3 8 6 2
0 5 8 4 1 7 2 6 3
0 6 3 5 8 1 4 2 7
0 6 3 7 2 4 8 1 5
0 6 3 7 2 8 5 1 4
0 6 4 7 1 8 2 5 3
0 7 3 1 6 8 5 2 4
0 7 4 2 5 8 1 3 6
0 7 4 2 8 6 1 3 5
1 3 0 6 8 5 2 4 7
1 3 6 0 2 8 5 7 4
1 3 7 2 8 5 0 4 6
1 3 8 6 2 0 5 7 4
1 3 8 6 4 2 0 5 7
1 4 6 0 2 7 5 3 8
1 4 6 3 0 2 8 5 7
1 4 6 8 2 5 3 0 7
1 4 6 8 3 7 0 2 5
1 4 7 0 2 5 8 6 3
1 4 7 0 8 5 2 6 3
1 4 7 5 8 2 0 3 6
1 4 7 5 8 2 0 6 3
1 4 8 3 0 7 5 2 6
1 5 0 2 6 8 3 7 4
1 5 0 6 3 7 2 4 8
1 5 0 6 4 2 8 3 7
1 5 0 8 4 7 3 6 2
1 5 2 0 7 3 8 6 4
1 5 8 2 4 7 3 0 6
1 6 4 0 8 3 5 7 2
1 6 4 7 0 3 5 2 8
1 6 8 5 2 0 3 7 4
1 7 0 3 6 8 5 2 4
1 7 4 2 8 5 3 0 6
1 7 5 8 2 0 3 6 4
1 8 4 2 7 3 6 0 5
1 8 5 2 4 7 0 3 6
1 8 5 2 6 3 0 7 4
1 8 5 3 6 0 2 4 7
2 0 3 6 8 1 4 7 5
2 0 5 7 4 1 3 8 6
2 0 6 1 7 5 3 8 4
2 0 6 4 7 1 3 5 8
2 0 7 3 8 6 4 1 5
2 0 8 6 4 1 7 5 3
2 4 1 7 0 3 6 8 5
2 4 1 7 0 6 3 5 8
2 4 6 0 3 1 7 5 8
2 4 7 1 8 5 0 6 3
2 4 7 1 8 6 0 3 5
2 4 8 1 3 6 0 7 5
2 4 8 3 0 6 1 5 7
2 5 1 6 0 3 7 4 8
2 5 1 8 4 0 7 3 6
2 5 7 0 3 6 4 1 8
2 5 7 0 4 8 1 3 6
2 5 7 1 3 8 6 4 0
2 5 7 4 0 8 6 1 3
2 5 7 4 1 8 6 3 0
2 5 8 0 7 3 1 6 4
2 5 8 1 4 6 3 0 7
2 5 8 1 7 0 3 6 4
2 5 8 4 7 0 3 1 6
2 5 8 6 0 3 1 4 7
2 5 8 6 1 3 7 0 4
2 5 8 6 3 0 7 1 4
2 6 1 3 7 0 4 8 5
2 6 1 7 4 8 0 5 3
2 6 1 7 5 3 0 4 8
2 6 3 1 8 4 0 7 5
2 6 3 1 8 5 0 4 7
2 6 3 7 4 8 0 5 1
2 6 8 0 4 1 7 5 3
2 6 8 3 1 4 7 5 0
2 7 1 3 8 6 4 0 5
2 7 3 6 8 1 4 0 5
2 7 5 0 8 1 4 6 3
2 7 5 3 8 0 4 6 1
2 7 5 8 1 4 0 3 6
2 8 1 4 7 0 6 3 5
2 8 3 0 7 5 1 6 4
2 8 3 1 7 5 0 6 4
2 8 3 7 4 1 5 0 6
2 8 5 1 4 6 0 3 7
2 8 5 3 0 6 4 1 7
2 8 5 7 1 3 0 6 4
3 0 2 5 8 1 7 4 6
3 0 4 1 8 6 2 7 5
3 0 4 7 1 6 2 5 8
3 0 4 8 1 5 7 2 6
3 0 6 8 1 5 7 2 4
3 0 8 5 2 6 1 7 4
3 1 4 7 0 2 5 8 6
3 1 6 2 0 7 4 8 5
3 1 6 8 0 4 7 5 2
3 1 6 8 0 7 4 2 5
3 1 7 2 8 6 4 0 5
3 1 8 2 5 7 0 4 6
3 1 8 4 0 7 5 2 6
3 5 0 4 1 7 2 6 8
3 5 0 8 4 7 1 6 2
3 5 0 8 6 2 7 1 4
3 5 2 8 1 4 7 0 6
3 5 2 8 1 7 4 6 0
3 5 2 8 6 0 7 1 4
3 5 7 1 4 0 8 6 2
3 5 7 1 4 6 8 0 2
3 5 7 1 6 0 2 4 8
3 5 7 2 0 6 4 1 8
3 5 8 2 0 7 1 4 6
3 6 0 2 8 5 7 4 1
3 6 0 5 8 1 7 4 2
3 6 0 7 4 1 8 2 5
3 6 2 5 8 0 7 4 1
3 6 2 7 1 4 8 5 0
3 6 2 7 5 0 8 1 4
3 6 2 7 5 1 8 4 0
3 6 4 1 8 0 2 7 5
3 6 4 1 8 0 5 7 2
3 6 4 1 8 5 7 2 0
3 6 8 1 4 7 0 2 5
3 6 8 1 5 0 2 4 7
3 6 8 5 2 0 7 4 1
3 7 0 4 6 1 5 2 8
3 7 4 2 0 5 1 8 6
3 7 4 2 0 6 1 5 8
3 8 2 5 1 6 4 0 7
3 8 4 2 0 5 7 1 6
3 8 4 2 0 6 1 7 5
3 8 4 7 0 2 5 1 6
4 0 5 3 1 7 2 8 6
4 0 7 3 1 6 8 5 2
4 0 7 5 2 6 1 3 8
4 1 3 0 6 8 2 5 7
4 1 3 8 6 2 0 5 7
4 1 5 0 2 6 8 3 7
4 1 5 8 2 7 3 6 0
4 1 5 8 6 3 0 2 7
4 1 7 0 3 6 8 5 2
4 1 7 0 6 8 2 5 3
4 1 7 2 6 3 0 8 5
4 1 7 2 6 8 0 5 3
4 1 8 0 5 7 2 6 3
4 1 8 5 2 6 3 0 7
4 2 0 5 1 8 6 3 7
4 2 0 5 7 1 3 6 8
4 2 0 6 1 7 5 3 8
4 2 5 8 1 7 0 3 6
4 2 5 8 6 0 3 1 7
4 2 5 8 6 1 3 7 0
4 2 5 8 6 3 0 7 1
4 2 7 3 1 8 5 0 6
4 2 7 3 6 8 1 5 0
4 2 7 5 1 8 0 3 6
4 2 7 5 1 8 6 0 3
4 2 8 3 1 7 5 0 6
4 2 8 5 7 1 3 0 6
4 6 0 3 1 7 5 8 2
4 6 0 5 7 1 3 8 2
4 6 1 3 7 0 2 8 5
4 6 1 3 7 0 8 5 2
4 6 1 5 2 0 7 3 8
4 6 1 5 7 0 3 8 2
4 6 3 0 2 5 8 1 7
4 6 3 0 2 7 5 1 8
4 6 3 0 2 8 5 7 1
4 6 3 0 7 1 8 5 2
4 6 8 2 7 1 3 5 0
4 6 8 3 1 7 5 2 0
4 6 8 3 7 0 2 5 1
4 7 0 3 6 2 5 8 1
4 7 0 8 3 1 6 2 5
4 7 1 6 2 0 8 3 5
4 7 1 6 2 5 8 0 3
4 7 1 8 2 0 6 3 5
4 7 1 8 5 2 0 3 6
4 7 3 0 2 5 8 6 1
4 7 3 0 6 1 5 2 8
4 7 3 8 6 2 0 5 1
4 7 5 0 2 6 8 3 1
4 7 5 8 2 0 6 3 1
4 8 1 3 6 2 7 5 0
4 8 1 5 7 2 0 3 6
4 8 3 5 7 1 6 0 2
5 0 4 1 8 6 3 7 2
5 0 4 6 8 2 7 1 3
5 0 4 6 8 3 1 7 2
5 0 6 3 7 2 4 8 1
5 1 4 6 8 2 7 3 0
5 1 4 6 8 3 7 0 2
5 1 8 4 2 7 3 6 0
5 2 0 3 6 8 1 4 7
5 2 0 7 3 8 6 4 1
5 2 0 7 4 1 8 6 3
5 2 4 7 0 3 1 6 8
5 2 4 7 0 8 3 1 6
5 2 4 7 0 8 6 1 3
5 2 6 1 3 7 0 4 8
5 2 6 1 3 8 0 7 4
5 2 6 1 7 4 0 3 8
5 2 6 3 0 8 1 4 7
5 2 8 1 4 7 0 6 3
5 2 8 3 0 7 1 4 6
5 2 8 6 0 3 1 4 7
5 3 0 6 8 1 7 4 2
5 3 1 6 8 2 4 7 0
5 3 1 7 2 8 6 4 0
5 3 1 7 4 2 0 8 6
5 3 1 7 4 8 0 2 6
5 3 6 0 2 8 1 7 4
5 3 6 0 7 1 4 2 8
5 3 6 0 7 4 1 8 2
5 3 8 0 2 6 1 7 4
5 3 8 0 4 1 7 2 6
5 3 8 4 7 1 6 2 0
5 7 0 4 8 1 3 6 2
5 7 0 6 3 1 8 4 2
5 7 1 6 0 2 4 8 3
5 7 2 0 8 1 4 6 3
5 7 2 0 8 4 1 3 6
5 7 2 6 8 1 4 0 3
5 7 4 1 8 6 3 0 2
5 8 0 3 6 2 7 1 4
5 8 2 0 7 3 1 6 4
5 8 4 0 7 3 1 6 2
5 8 4 1 7 2 6 3 0
5 8 4 7 0 2 6 1 3
5 8 6 3 0 7 1 4 2
6 0 3 1 7 5 8 2 4
6 0 3 5 8 2 4 7 1
6 0 3 7 4 2 8 5 1
6 0 5 1 4 7 3 8 2
6 0 5 7 1 3 8 2 4
6 0 5 8 1 3 7 2 4
6 0 7 4 1 8 2 5 3
6 1 3 0 7 4 8 5 2
6 1 3 5 0 8 4 2 7
6 1 3 8 0 7 4 2 5
6 1 5 2 0 7 4 8 3
6 1 7 5 0 2 4 8 3
6 2 0 5 7 4 1 3 8
6 2 0 8 4 7 1 3 5
6 2 5 1 4 0 8 3 7
6 2 5 7 0 3 8 4 1
6 2 5 7 0 4 8 1 3
6 2 7 1 3 5 8 4 0
6 2 7 1 4 0 8 3 5
6 2 7 5 1 8 4 0 3
6 3 0 2 5 8 1 7 4
6 3 0 2 7 5 1 8 4
6 3 0 2 8 5 7 4 1
6 3 0 4 1 8 5 7 2
6 3 0 7 1 8 5 2 4
6 3 0 7 4 2 5 8 1
6 3 0 8 1 5 7 2 4
6 3 1 4 7 0 2 5 8
6 3 1 4 8 0 2 7 5
6 3 1 7 5 0 2 4 8
6 3 1 8 4 0 7 5 2
6 3 1 8 5 2 4 7 0
6 3 7 0 4 8 1 5 2
6 3 7 2 8 5 1 4 0
6 4 0 5 8 2 7 3 1
6 4 0 7 5 2 8 1 3
6 4 1 7 0 2 8 5 3
6 4 1 7 0 3 8 2 5
6 4 2 8 5 7 1 3 0
6 4 7 1 8 2 5 3 0
6 4 7 1 8 5 2 0 3
6 8 0 2 4 7 1 3 5
6 8 1 5 0 2 4 7 3
6 8 2 4 1 7 5 3 0
6 8 2 7 1 3 5 0 4
6 8 3 1 4 7 5 0 2
6 8 5 2 0 7 4 1 3
7 0 3 5 2 8 6 4 1
7 0 3 6 2 5 8 1 4
7 0 3 6 4 1 8 5 2
7 0 4 6 1 5 2 8 3
7 1 3 0 6 8 5 2 4
7 1 4 6 0 3 5 8 2
7 1 8 5 2 0 3 6 4
7 2 0 3 6 8 5 1 4
7 2 4 1 8 5 3 6 0
7 2 4 8 0 5 3 1 6
7 3 0 6 4 1 5 8 2
7 3 6 8 1 5 0 2 4
7 3 8 0 4 1 5 2 6
7 3 8 2 4 6 0 5 1
7 3 8 2 5 1 6 4 0
7 3 8 6 2 0 5 1 4
7 4 0 5 8 1 3 6 2
7 4 1 3 0 6 8 2 5
7 4 1 3 0 6 8 5 2
7 4 1 8 0 3 6 2 5
7 4 1 8 6 3 0 2 5
7 4 2 0 5 1 8 6 3
7 4 2 0 6 3 5 8 1
7 4 2 5 8 6 0 3 1
7 4 2 8 6 1 3 5 0
7 5 0 2 4 6 8 3 1
7 5 0 2 6 8 3 1 4
7 5 1 6 0 3 8 4 2
7 5 2 8 6 0 3 1 4
7 5 8 2 0 3 6 4 1
8 1 4 6 0 2 7 5 3
8 1 4 6 3 0 7 5 2
8 1 5 7 2 0 3 6 4
8 2 4 1 7 0 6 3 5
8 2 5 1 6 0 3 7 4
8 2 5 1 6 4 0 7 3
8 2 5 3 0 7 4 6 1
8 3 0 4 7 1 6 2 5
8 3 1 4 7 5 0 2 6
8 3 1 6 2 5 7 0 4
8 3 5 7 1 6 0 2 4
8 3 5 7 2 0 6 4 1
8 3 7 0 2 5 1 6 4
8 4 0 3 5 7 1 6 2
8 4 0 7 3 1 6 2 5
8 4 2 0 5 7 1 3 6
8 4 2 0 6 1 7 5 3
8 4 2 7 3 6 0 5 1
8 4 7 3 0 6 1 5 2
8 5 1 6 0 2 4 7 3
8 5 2 0 7 4 1 3 6
8 5 2 6 1 7 4 0 3
8 5 3 1 7 4 6 0 2
8 5 3 6 0 7 1 4 2
8 5 7 1 3 0 6 4 2
8 6 1 3 0 7 4 2 5
8 6 2 7 1 4 0 5 3
8 6 3 1 7 5 0 2 4$ex$),
    ('01H100000000000000062E0001', $sl$n-queens$sl$, 'edge', 1, $in$2$in$, $ex$EMPTY$ex$),
    ('01H100000000000000062E0002', $sl$n-queens$sl$, 'edge', 2, $in$3$in$, $ex$EMPTY$ex$),
    ('01H100000000000000063S0001', $sl$search-insert-position$sl$, 'sample', 1, $in$4 5
1 3 5 6$in$, $ex$2$ex$),
    ('01H100000000000000063S0002', $sl$search-insert-position$sl$, 'sample', 2, $in$4 2
1 3 5 6$in$, $ex$1$ex$),
    ('01H100000000000000063H0001', $sl$search-insert-position$sl$, 'hidden', 1, $in$4 7
1 3 5 6$in$, $ex$4$ex$),
    ('01H100000000000000063H0002', $sl$search-insert-position$sl$, 'hidden', 2, $in$4 0
1 3 5 6$in$, $ex$0$ex$),
    ('01H100000000000000063H0003', $sl$search-insert-position$sl$, 'hidden', 3, $in$6 -5
-10 -5 0 3 7 12$in$, $ex$1$ex$),
    ('01H100000000000000063H0004', $sl$search-insert-position$sl$, 'hidden', 4, $in$7 4
-8 -3 0 2 5 9 14$in$, $ex$4$ex$),
    ('01H100000000000000063E0001', $sl$search-insert-position$sl$, 'edge', 1, $in$1 5
5$in$, $ex$0$ex$),
    ('01H100000000000000063E0002', $sl$search-insert-position$sl$, 'edge', 2, $in$1 -1000000000
1000000000$in$, $ex$0$ex$),
    ('01H100000000000000063E0003', $sl$search-insert-position$sl$, 'edge', 3, $in$2 1000000000
-1000000000 999999999$in$, $ex$2$ex$),
    ('01H100000000000000064S0001', $sl$search-a-2d-matrix$sl$, 'sample', 1, $in$3 4 3
1 3 5 7
10 11 16 20
23 30 34 60$in$, $ex$true$ex$),
    ('01H100000000000000064S0002', $sl$search-a-2d-matrix$sl$, 'sample', 2, $in$3 4 13
1 3 5 7
10 11 16 20
23 30 34 60$in$, $ex$false$ex$),
    ('01H100000000000000064H0001', $sl$search-a-2d-matrix$sl$, 'hidden', 1, $in$3 4 1
1 3 5 7
10 11 16 20
23 30 34 60$in$, $ex$true$ex$),
    ('01H100000000000000064H0002', $sl$search-a-2d-matrix$sl$, 'hidden', 2, $in$3 4 60
1 3 5 7
10 11 16 20
23 30 34 60$in$, $ex$true$ex$),
    ('01H100000000000000064H0003', $sl$search-a-2d-matrix$sl$, 'hidden', 3, $in$3 4 9
1 3 5 7
10 11 16 20
23 30 34 60$in$, $ex$false$ex$),
    ('01H100000000000000064H0004', $sl$search-a-2d-matrix$sl$, 'hidden', 4, $in$4 3 -4
-20 -15 -10
-8 -4 0
2 5 9
12 18 25$in$, $ex$true$ex$),
    ('01H100000000000000064E0001', $sl$search-a-2d-matrix$sl$, 'edge', 1, $in$1 1 5
5$in$, $ex$true$ex$),
    ('01H100000000000000064E0002', $sl$search-a-2d-matrix$sl$, 'edge', 2, $in$1 1 -1000000000
1000000000$in$, $ex$false$ex$),
    ('01H100000000000000064E0003', $sl$search-a-2d-matrix$sl$, 'edge', 3, $in$1 5 10
-2 0 4 8 10$in$, $ex$true$ex$),
    ('01H100000000000000065S0001', $sl$find-first-and-last-position-in-sorted-array$sl$, 'sample', 1, $in$6 8
5 7 7 8 8 10$in$, $ex$3 4$ex$),
    ('01H100000000000000065S0002', $sl$find-first-and-last-position-in-sorted-array$sl$, 'sample', 2, $in$6 6
5 7 7 8 8 10$in$, $ex$-1 -1$ex$),
    ('01H100000000000000065H0001', $sl$find-first-and-last-position-in-sorted-array$sl$, 'hidden', 1, $in$7 2
2 2 2 5 6 7 9$in$, $ex$0 2$ex$),
    ('01H100000000000000065H0002', $sl$find-first-and-last-position-in-sorted-array$sl$, 'hidden', 2, $in$6 5
-10 -3 0 1 5 5$in$, $ex$4 5$ex$),
    ('01H100000000000000065H0003', $sl$find-first-and-last-position-in-sorted-array$sl$, 'hidden', 3, $in$5 0
-5 -2 0 3 7$in$, $ex$2 2$ex$),
    ('01H100000000000000065H0004', $sl$find-first-and-last-position-in-sorted-array$sl$, 'hidden', 4, $in$8 4
1 2 3 5 6 7 8 9$in$, $ex$-1 -1$ex$),
    ('01H100000000000000065E0001', $sl$find-first-and-last-position-in-sorted-array$sl$, 'edge', 1, $in$0 0$in$, $ex$-1 -1$ex$),
    ('01H100000000000000065E0002', $sl$find-first-and-last-position-in-sorted-array$sl$, 'edge', 2, $in$5 7
7 7 7 7 7$in$, $ex$0 4$ex$),
    ('01H100000000000000065E0003', $sl$find-first-and-last-position-in-sorted-array$sl$, 'edge', 3, $in$1 -1000000000
-1000000000$in$, $ex$0 0$ex$),
    ('01H100000000000000066S0001', $sl$search-in-rotated-sorted-array$sl$, 'sample', 1, $in$7 0
4 5 6 7 0 1 2$in$, $ex$4$ex$),
    ('01H100000000000000066S0002', $sl$search-in-rotated-sorted-array$sl$, 'sample', 2, $in$7 3
4 5 6 7 0 1 2$in$, $ex$-1$ex$),
    ('01H100000000000000066H0001', $sl$search-in-rotated-sorted-array$sl$, 'hidden', 1, $in$6 7
1 3 5 7 9 11$in$, $ex$3$ex$),
    ('01H100000000000000066H0002', $sl$search-in-rotated-sorted-array$sl$, 'hidden', 2, $in$6 10
10 -5 -2 0 3 7$in$, $ex$0$ex$),
    ('01H100000000000000066H0003', $sl$search-in-rotated-sorted-array$sl$, 'hidden', 3, $in$6 -5
10 -5 -2 0 3 7$in$, $ex$1$ex$),
    ('01H100000000000000066H0004', $sl$search-in-rotated-sorted-array$sl$, 'hidden', 4, $in$8 2
5 8 12 -4 -1 0 2 3$in$, $ex$6$ex$),
    ('01H100000000000000066E0001', $sl$search-in-rotated-sorted-array$sl$, 'edge', 1, $in$1 0
1$in$, $ex$-1$ex$),
    ('01H100000000000000066E0002', $sl$search-in-rotated-sorted-array$sl$, 'edge', 2, $in$1 42
42$in$, $ex$0$ex$),
    ('01H100000000000000066E0003', $sl$search-in-rotated-sorted-array$sl$, 'edge', 3, $in$2 -1000000000
1000000000 -1000000000$in$, $ex$1$ex$),
    ('01H100000000000000067S0001', $sl$find-minimum-in-rotated-sorted-array$sl$, 'sample', 1, $in$5
3 4 5 1 2$in$, $ex$1$ex$),
    ('01H100000000000000067S0002', $sl$find-minimum-in-rotated-sorted-array$sl$, 'sample', 2, $in$7
4 5 6 7 0 1 2$in$, $ex$0$ex$),
    ('01H100000000000000067H0001', $sl$find-minimum-in-rotated-sorted-array$sl$, 'hidden', 1, $in$5
11 13 15 17 19$in$, $ex$11$ex$),
    ('01H100000000000000067H0002', $sl$find-minimum-in-rotated-sorted-array$sl$, 'hidden', 2, $in$6
-5 -2 0 3 7 -10$in$, $ex$-10$ex$),
    ('01H100000000000000067H0003', $sl$find-minimum-in-rotated-sorted-array$sl$, 'hidden', 3, $in$8
20 30 -15 -10 -5 0 5 10$in$, $ex$-15$ex$),
    ('01H100000000000000067H0004', $sl$find-minimum-in-rotated-sorted-array$sl$, 'hidden', 4, $in$6
8 9 1 2 3 4$in$, $ex$1$ex$),
    ('01H100000000000000067E0001', $sl$find-minimum-in-rotated-sorted-array$sl$, 'edge', 1, $in$1
-1000000000$in$, $ex$-1000000000$ex$),
    ('01H100000000000000067E0002', $sl$find-minimum-in-rotated-sorted-array$sl$, 'edge', 2, $in$2
1000000000 -999999999$in$, $ex$-999999999$ex$),
    ('01H100000000000000067E0003', $sl$find-minimum-in-rotated-sorted-array$sl$, 'edge', 3, $in$2
-5 5$in$, $ex$-5$ex$),
    ('01H100000000000000068S0001', $sl$median-of-two-sorted-arrays$sl$, 'sample', 1, $in$2 1
1 3
2$in$, $ex$2.0$ex$),
    ('01H100000000000000068S0002', $sl$median-of-two-sorted-arrays$sl$, 'sample', 2, $in$2 2
1 2
3 4$in$, $ex$2.5$ex$),
    ('01H100000000000000068H0001', $sl$median-of-two-sorted-arrays$sl$, 'hidden', 1, $in$5 4
-10 -5 0 3 9
-8 -2 4 10$in$, $ex$0.0$ex$),
    ('01H100000000000000068H0002', $sl$median-of-two-sorted-arrays$sl$, 'hidden', 2, $in$4 4
1 2 2 8
2 3 5 9$in$, $ex$2.5$ex$),
    ('01H100000000000000068H0003', $sl$median-of-two-sorted-arrays$sl$, 'hidden', 3, $in$3 5
10 20 30
1 2 3 4 5$in$, $ex$4.5$ex$),
    ('01H100000000000000068H0004', $sl$median-of-two-sorted-arrays$sl$, 'hidden', 4, $in$2 3
-1000000000 1000000000
-500000000 0 500000000$in$, $ex$0.0$ex$),
    ('01H100000000000000068E0001', $sl$median-of-two-sorted-arrays$sl$, 'edge', 1, $in$0 1

7$in$, $ex$7.0$ex$),
    ('01H100000000000000068E0002', $sl$median-of-two-sorted-arrays$sl$, 'edge', 2, $in$2 0
-3 -2
$in$, $ex$-2.5$ex$),
    ('01H100000000000000068E0003', $sl$median-of-two-sorted-arrays$sl$, 'edge', 3, $in$1 1
1000000000
999999999$in$, $ex$999999999.5$ex$),
    ('01H100000000000000069S0001', $sl$valid-parentheses$sl$, 'sample', 1, $in$()[]{}$in$, $ex$true$ex$),
    ('01H100000000000000069S0002', $sl$valid-parentheses$sl$, 'sample', 2, $in$([)]$in$, $ex$false$ex$),
    ('01H100000000000000069H0001', $sl$valid-parentheses$sl$, 'hidden', 1, $in${[()()]()}$in$, $ex$true$ex$),
    ('01H100000000000000069H0002', $sl$valid-parentheses$sl$, 'hidden', 2, $in$((({{[]}})$in$, $ex$false$ex$),
    ('01H100000000000000069H0003', $sl$valid-parentheses$sl$, 'hidden', 3, $in${[]}()$in$, $ex$true$ex$),
    ('01H100000000000000069H0004', $sl$valid-parentheses$sl$, 'hidden', 4, $in$([]{})[()]$in$, $ex$true$ex$),
    ('01H100000000000000069E0001', $sl$valid-parentheses$sl$, 'edge', 1, $in$[$in$, $ex$false$ex$),
    ('01H100000000000000069E0002', $sl$valid-parentheses$sl$, 'edge', 2, $in$)($in$, $ex$false$ex$),
    ('01H100000000000000069E0003', $sl$valid-parentheses$sl$, 'edge', 3, $in$}}}}$in$, $ex$false$ex$),
    ('01H100000000000000070S0001', $sl$min-stack$sl$, 'sample', 1, $in$7
PUSH -2
PUSH 0
PUSH -3
GETMIN
POP
TOP
GETMIN$in$, $ex$-3
0
-2$ex$),
    ('01H100000000000000070S0002', $sl$min-stack$sl$, 'sample', 2, $in$9
PUSH 5
PUSH 3
PUSH 3
GETMIN
POP
GETMIN
POP
TOP
GETMIN$in$, $ex$3
3
5
5$ex$),
    ('01H100000000000000070H0001', $sl$min-stack$sl$, 'hidden', 1, $in$11
PUSH 10
PUSH 8
PUSH 5
PUSH 2
GETMIN
POP
GETMIN
POP
GETMIN
POP
GETMIN$in$, $ex$2
5
8
10$ex$),
    ('01H100000000000000070H0002', $sl$min-stack$sl$, 'hidden', 2, $in$10
PUSH 1
PUSH 2
PUSH 3
PUSH 4
GETMIN
TOP
POP
TOP
POP
GETMIN$in$, $ex$1
4
3
1$ex$),
    ('01H100000000000000070H0003', $sl$min-stack$sl$, 'hidden', 3, $in$13
PUSH 0
PUSH -10
TOP
GETMIN
PUSH 5
PUSH -20
GETMIN
POP
TOP
GETMIN
POP
POP
GETMIN$in$, $ex$-10
-10
-20
5
-10
0$ex$),
    ('01H100000000000000070H0004', $sl$min-stack$sl$, 'hidden', 4, $in$8
PUSH 10
GETMIN
POP
PUSH -5
PUSH -3
GETMIN
TOP
POP$in$, $ex$10
-5
-3$ex$),
    ('01H100000000000000070E0001', $sl$min-stack$sl$, 'edge', 1, $in$2
PUSH 42
GETMIN$in$, $ex$42$ex$),
    ('01H100000000000000070E0002', $sl$min-stack$sl$, 'edge', 2, $in$7
PUSH -7
PUSH -7
PUSH -7
GETMIN
POP
TOP
GETMIN$in$, $ex$-7
-7
-7$ex$),
    ('01H100000000000000070E0003', $sl$min-stack$sl$, 'edge', 3, $in$8
PUSH 1000000000
PUSH -1000000000
GETMIN
TOP
POP
GETMIN
PUSH -1000000000
GETMIN$in$, $ex$-1000000000
-1000000000
1000000000
-1000000000$ex$),
    ('01H100000000000000071S0001', $sl$decode-string$sl$, 'sample', 1, $in$3[a]2[bc]
$in$, $ex$aaabcbc$ex$),
    ('01H100000000000000071S0002', $sl$decode-string$sl$, 'sample', 2, $in$3[a2[c]]
$in$, $ex$accaccacc$ex$),
    ('01H100000000000000071H0001', $sl$decode-string$sl$, 'hidden', 1, $in$2[abc]3[cd]ef
$in$, $ex$abcabccdcdcdef$ex$),
    ('01H100000000000000071H0002', $sl$decode-string$sl$, 'hidden', 2, $in$10[a]
$in$, $ex$aaaaaaaaaa$ex$),
    ('01H100000000000000071H0003', $sl$decode-string$sl$, 'hidden', 3, $in$2[ab3[c2[d]]e]
$in$, $ex$abcddcddcddeabcddcddcdde$ex$),
    ('01H100000000000000071H0004', $sl$decode-string$sl$, 'hidden', 4, $in$abc12[xy]z
$in$, $ex$abcxyxyxyxyxyxyxyxyxyxyxyxyz$ex$),
    ('01H100000000000000071H0005', $sl$decode-string$sl$, 'hidden', 5, $in$2[3[a]b]c4[de]
$in$, $ex$aaabaaabcdededede$ex$),
    ('01H100000000000000071E0001', $sl$decode-string$sl$, 'edge', 1, $in$leetcode
$in$, $ex$leetcode$ex$),
    ('01H100000000000000071E0002', $sl$decode-string$sl$, 'edge', 2, $in$z
$in$, $ex$z$ex$),
    ('01H100000000000000071E0003', $sl$decode-string$sl$, 'edge', 3, $in$3[2[2[ab]]c]
$in$, $ex$ababababcababababcababababc$ex$),
    ('01H100000000000000072S0001', $sl$daily-temperatures$sl$, 'sample', 1, $in$8
73 74 75 71 69 72 76 73
$in$, $ex$1 1 4 2 1 1 0 0$ex$),
    ('01H100000000000000072S0002', $sl$daily-temperatures$sl$, 'sample', 2, $in$4
30 40 50 60
$in$, $ex$1 1 1 0$ex$),
    ('01H100000000000000072H0001', $sl$daily-temperatures$sl$, 'hidden', 1, $in$6
50 50 50 40 40 51
$in$, $ex$5 4 3 2 1 0$ex$),
    ('01H100000000000000072H0002', $sl$daily-temperatures$sl$, 'hidden', 2, $in$7
80 70 75 65 75 85 80
$in$, $ex$5 1 3 1 1 0 0$ex$),
    ('01H100000000000000072H0003', $sl$daily-temperatures$sl$, 'hidden', 3, $in$10
30 60 90 30 60 90 30 60 90 30
$in$, $ex$1 1 0 1 1 0 1 1 0 0$ex$),
    ('01H100000000000000072H0004', $sl$daily-temperatures$sl$, 'hidden', 4, $in$9
55 38 53 81 61 93 97 32 43
$in$, $ex$3 1 1 2 1 1 0 1 0$ex$),
    ('01H100000000000000072E0001', $sl$daily-temperatures$sl$, 'edge', 1, $in$1
100
$in$, $ex$0$ex$),
    ('01H100000000000000072E0002', $sl$daily-temperatures$sl$, 'edge', 2, $in$5
90 80 70 60 50
$in$, $ex$0 0 0 0 0$ex$),
    ('01H100000000000000072E0003', $sl$daily-temperatures$sl$, 'edge', 3, $in$5
42 42 42 42 42
$in$, $ex$0 0 0 0 0$ex$),
    ('01H100000000000000073S0001', $sl$largest-rectangle-in-histogram$sl$, 'sample', 1, $in$6
2 1 5 6 2 3
$in$, $ex$10$ex$),
    ('01H100000000000000073S0002', $sl$largest-rectangle-in-histogram$sl$, 'sample', 2, $in$2
2 4
$in$, $ex$4$ex$),
    ('01H100000000000000073H0001', $sl$largest-rectangle-in-histogram$sl$, 'hidden', 1, $in$7
1 3 5 7 5 3 1
$in$, $ex$15$ex$),
    ('01H100000000000000073H0002', $sl$largest-rectangle-in-histogram$sl$, 'hidden', 2, $in$8
6 2 5 0 4 5 1 6
$in$, $ex$8$ex$),
    ('01H100000000000000073H0003', $sl$largest-rectangle-in-histogram$sl$, 'hidden', 3, $in$6
1 2 3 4 5 6
$in$, $ex$12$ex$),
    ('01H100000000000000073H0004', $sl$largest-rectangle-in-histogram$sl$, 'hidden', 4, $in$6
6 5 4 3 2 1
$in$, $ex$12$ex$),
    ('01H100000000000000073E0001', $sl$largest-rectangle-in-histogram$sl$, 'edge', 1, $in$4
0 0 0 0
$in$, $ex$0$ex$),
    ('01H100000000000000073E0002', $sl$largest-rectangle-in-histogram$sl$, 'edge', 2, $in$1
1000000000
$in$, $ex$1000000000$ex$),
    ('01H100000000000000073E0003', $sl$largest-rectangle-in-histogram$sl$, 'edge', 3, $in$3
1000000000 1000000000 1000000000
$in$, $ex$3000000000$ex$),
    ('01H100000000000000074S0001', $sl$kth-largest-element$sl$, 'sample', 1, $in$6 2
3 2 1 5 6 4
$in$, $ex$5$ex$),
    ('01H100000000000000074S0002', $sl$kth-largest-element$sl$, 'sample', 2, $in$9 4
3 2 3 1 2 4 5 5 6
$in$, $ex$4$ex$),
    ('01H100000000000000074H0001', $sl$kth-largest-element$sl$, 'hidden', 1, $in$7 5
-1 -5 0 -1 3 3 -2
$in$, $ex$-1$ex$),
    ('01H100000000000000074H0002', $sl$kth-largest-element$sl$, 'hidden', 2, $in$5 5
10 20 30 40 50
$in$, $ex$10$ex$),
    ('01H100000000000000074H0003', $sl$kth-largest-element$sl$, 'hidden', 3, $in$8 1
-10 -20 -3 -5 -1 -99 -4 -2
$in$, $ex$-1$ex$),
    ('01H100000000000000074H0004', $sl$kth-largest-element$sl$, 'hidden', 4, $in$10 6
5 5 5 1 1 1 9 9 3 3
$in$, $ex$3$ex$),
    ('01H100000000000000074E0001', $sl$kth-largest-element$sl$, 'edge', 1, $in$1 1
-1000000000
$in$, $ex$-1000000000$ex$),
    ('01H100000000000000074E0002', $sl$kth-largest-element$sl$, 'edge', 2, $in$5 3
1000000000 1000000000 1000000000 1000000000 1000000000
$in$, $ex$1000000000$ex$),
    ('01H100000000000000074E0003', $sl$kth-largest-element$sl$, 'edge', 3, $in$6 6
-1000000000 1000000000 0 -1 1 500000000
$in$, $ex$-1000000000$ex$),
    ('01H100000000000000075S0001', $sl$top-k-frequent-elements$sl$, 'sample', 1, $in$6 2
1 1 1 2 2 3
$in$, $ex$1 2$ex$),
    ('01H100000000000000075S0002', $sl$top-k-frequent-elements$sl$, 'sample', 2, $in$1 1
1
$in$, $ex$1$ex$),
    ('01H100000000000000075H0001', $sl$top-k-frequent-elements$sl$, 'hidden', 1, $in$6 2
5 5 3 3 1 1
$in$, $ex$1 3$ex$),
    ('01H100000000000000075H0002', $sl$top-k-frequent-elements$sl$, 'hidden', 2, $in$8 3
-1 -1 2 2 0 0 3 -5
$in$, $ex$-1 0 2$ex$),
    ('01H100000000000000075H0003', $sl$top-k-frequent-elements$sl$, 'hidden', 3, $in$10 2
4 1 -1 2 -1 2 3 4 4 2
$in$, $ex$2 4$ex$),
    ('01H100000000000000075H0004', $sl$top-k-frequent-elements$sl$, 'hidden', 4, $in$7 4
10 20 10 30 40 20 10
$in$, $ex$10 20 30 40$ex$),
    ('01H100000000000000075E0001', $sl$top-k-frequent-elements$sl$, 'edge', 1, $in$5 1
7 7 7 7 7
$in$, $ex$7$ex$),
    ('01H100000000000000075E0002', $sl$top-k-frequent-elements$sl$, 'edge', 2, $in$5 3
100 -100 0 50 -50
$in$, $ex$-100 -50 0$ex$),
    ('01H100000000000000075E0003', $sl$top-k-frequent-elements$sl$, 'edge', 3, $in$4 2
1000000000 -1000000000 1000000000 -1000000000
$in$, $ex$-1000000000 1000000000$ex$),
    ('01H100000000000000076S0001', $sl$find-median-from-data-stream$sl$, 'sample', 1, $in$5
ADD 1
ADD 2
FIND
ADD 3
FIND
$in$, $ex$1.5
2.0$ex$),
    ('01H100000000000000076S0002', $sl$find-median-from-data-stream$sl$, 'sample', 2, $in$6
ADD -1
FIND
ADD -2
FIND
ADD -3
FIND
$in$, $ex$-1.0
-1.5
-2.0$ex$),
    ('01H100000000000000076H0001', $sl$find-median-from-data-stream$sl$, 'hidden', 1, $in$11
ADD 5
ADD 15
ADD 1
ADD 3
FIND
ADD 2
FIND
ADD 8
ADD 7
FIND
FIND
$in$, $ex$4.0
3.0
5.0
5.0$ex$),
    ('01H100000000000000076H0002', $sl$find-median-from-data-stream$sl$, 'hidden', 2, $in$10
ADD 10
ADD 8
ADD 6
ADD 4
ADD 2
FIND
ADD 0
FIND
ADD -2
FIND
$in$, $ex$6.0
5.0
4.0$ex$),
    ('01H100000000000000076H0003', $sl$find-median-from-data-stream$sl$, 'hidden', 3, $in$10
ADD 3
ADD 3
ADD 1
FIND
ADD 3
FIND
ADD -3
ADD -3
ADD 0
FIND
$in$, $ex$3.0
3.0
1.0$ex$),
    ('01H100000000000000076H0004', $sl$find-median-from-data-stream$sl$, 'hidden', 4, $in$16
ADD 12
ADD -4
FIND
ADD 7
ADD 7
FIND
ADD 0
ADD -10
FIND
ADD 20
ADD 5
FIND
ADD 5
ADD 6
ADD 100
FIND
$in$, $ex$4.0
7.0
3.5
6.0
6.0$ex$),
    ('01H100000000000000076E0001', $sl$find-median-from-data-stream$sl$, 'edge', 1, $in$2
ADD 42
FIND
$in$, $ex$42.0$ex$),
    ('01H100000000000000076E0002', $sl$find-median-from-data-stream$sl$, 'edge', 2, $in$5
ADD 5
ADD 5
FIND
ADD 5
FIND
$in$, $ex$5.0
5.0$ex$),
    ('01H100000000000000076E0003', $sl$find-median-from-data-stream$sl$, 'edge', 3, $in$6
ADD -1000000000
ADD 1000000000
FIND
ADD -999999999
ADD -1000000000
FIND
$in$, $ex$0.0
-999999999.5$ex$),
    ('01H100000000000000077S0001', $sl$best-time-to-buy-and-sell-stock$sl$, 'sample', 1, $in$6
7 1 5 3 6 4
$in$, $ex$5$ex$),
    ('01H100000000000000077S0002', $sl$best-time-to-buy-and-sell-stock$sl$, 'sample', 2, $in$5
7 6 4 3 1
$in$, $ex$0$ex$),
    ('01H100000000000000077H0001', $sl$best-time-to-buy-and-sell-stock$sl$, 'hidden', 1, $in$7
2 4 1 7 5 3 8
$in$, $ex$7$ex$),
    ('01H100000000000000077H0002', $sl$best-time-to-buy-and-sell-stock$sl$, 'hidden', 2, $in$6
1 2 3 4 5 6
$in$, $ex$5$ex$),
    ('01H100000000000000077H0003', $sl$best-time-to-buy-and-sell-stock$sl$, 'hidden', 3, $in$8
10 7 5 8 11 9 1 4
$in$, $ex$6$ex$),
    ('01H100000000000000077H0004', $sl$best-time-to-buy-and-sell-stock$sl$, 'hidden', 4, $in$5
0 100 0 200 50
$in$, $ex$200$ex$),
    ('01H100000000000000077E0001', $sl$best-time-to-buy-and-sell-stock$sl$, 'edge', 1, $in$1
5
$in$, $ex$0$ex$),
    ('01H100000000000000077E0002', $sl$best-time-to-buy-and-sell-stock$sl$, 'edge', 2, $in$5
42 42 42 42 42
$in$, $ex$0$ex$),
    ('01H100000000000000077E0003', $sl$best-time-to-buy-and-sell-stock$sl$, 'edge', 3, $in$3
0 1000000000 0
$in$, $ex$1000000000$ex$),
    ('01H100000000000000078S0001', $sl$jump-game$sl$, 'sample', 1, $in$5
2 3 1 1 4
$in$, $ex$true$ex$),
    ('01H100000000000000078S0002', $sl$jump-game$sl$, 'sample', 2, $in$5
3 2 1 0 4
$in$, $ex$false$ex$),
    ('01H100000000000000078H0001', $sl$jump-game$sl$, 'hidden', 1, $in$6
2 0 1 0 1 0
$in$, $ex$false$ex$),
    ('01H100000000000000078H0002', $sl$jump-game$sl$, 'hidden', 2, $in$6
2 0 2 0 1 0
$in$, $ex$true$ex$),
    ('01H100000000000000078H0003', $sl$jump-game$sl$, 'hidden', 3, $in$8
1 1 1 1 1 1 1 0
$in$, $ex$true$ex$),
    ('01H100000000000000078H0004', $sl$jump-game$sl$, 'hidden', 4, $in$7
4 2 0 0 1 0 5
$in$, $ex$false$ex$),
    ('01H100000000000000078E0001', $sl$jump-game$sl$, 'edge', 1, $in$1
0
$in$, $ex$true$ex$),
    ('01H100000000000000078E0002', $sl$jump-game$sl$, 'edge', 2, $in$2
0 1
$in$, $ex$false$ex$),
    ('01H100000000000000078E0003', $sl$jump-game$sl$, 'edge', 3, $in$5
0 2 3 4 5
$in$, $ex$false$ex$),
    ('01H100000000000000079S0001', $sl$jump-game-ii$sl$, 'sample', 1, $in$5
2 3 1 1 4
$in$, $ex$2$ex$),
    ('01H100000000000000079S0002', $sl$jump-game-ii$sl$, 'sample', 2, $in$5
2 3 0 1 4
$in$, $ex$2$ex$),
    ('01H100000000000000079H0001', $sl$jump-game-ii$sl$, 'hidden', 1, $in$8
2 4 1 2 0 2 1 0
$in$, $ex$3$ex$),
    ('01H100000000000000079H0002', $sl$jump-game-ii$sl$, 'hidden', 2, $in$6
1 1 1 1 1 0
$in$, $ex$5$ex$),
    ('01H100000000000000079H0003', $sl$jump-game-ii$sl$, 'hidden', 3, $in$10
3 4 3 2 5 4 3 1 2 0
$in$, $ex$3$ex$),
    ('01H100000000000000079H0004', $sl$jump-game-ii$sl$, 'hidden', 4, $in$7
5 1 1 1 1 1 0
$in$, $ex$2$ex$),
    ('01H100000000000000079E0001', $sl$jump-game-ii$sl$, 'edge', 1, $in$1
0
$in$, $ex$0$ex$),
    ('01H100000000000000079E0002', $sl$jump-game-ii$sl$, 'edge', 2, $in$4
10 0 0 0
$in$, $ex$1$ex$),
    ('01H100000000000000079E0003', $sl$jump-game-ii$sl$, 'edge', 3, $in$2
1 0
$in$, $ex$1$ex$),
    ('01H100000000000000080S0001', $sl$partition-labels$sl$, 'sample', 1, $in$ababcbacadefegdehijhklij
$in$, $ex$9 7 8$ex$),
    ('01H100000000000000080S0002', $sl$partition-labels$sl$, 'sample', 2, $in$eccbbbbdec
$in$, $ex$10$ex$),
    ('01H100000000000000080H0001', $sl$partition-labels$sl$, 'hidden', 1, $in$caedbdedda
$in$, $ex$1 9$ex$),
    ('01H100000000000000080H0002', $sl$partition-labels$sl$, 'hidden', 2, $in$abacbcdefefe
$in$, $ex$6 1 5$ex$),
    ('01H100000000000000080H0003', $sl$partition-labels$sl$, 'hidden', 3, $in$xyzxyzwuvwu
$in$, $ex$6 5$ex$),
    ('01H100000000000000080H0004', $sl$partition-labels$sl$, 'hidden', 4, $in$aaabbbcccdddeee
$in$, $ex$3 3 3 3 3$ex$),
    ('01H100000000000000080E0001', $sl$partition-labels$sl$, 'edge', 1, $in$a
$in$, $ex$1$ex$),
    ('01H100000000000000080E0002', $sl$partition-labels$sl$, 'edge', 2, $in$abcdefghij
$in$, $ex$1 1 1 1 1 1 1 1 1 1$ex$),
    ('01H100000000000000080E0003', $sl$partition-labels$sl$, 'edge', 3, $in$abbbbbbbbbba
$in$, $ex$12$ex$),
    ('01H100000000000000081S0001', $sl$climbing-stairs$sl$, 'sample', 1, $in$2
$in$, $ex$2$ex$),
    ('01H100000000000000081S0002', $sl$climbing-stairs$sl$, 'sample', 2, $in$3
$in$, $ex$3$ex$),
    ('01H100000000000000081H0001', $sl$climbing-stairs$sl$, 'hidden', 1, $in$5
$in$, $ex$8$ex$),
    ('01H100000000000000081H0002', $sl$climbing-stairs$sl$, 'hidden', 2, $in$10
$in$, $ex$89$ex$),
    ('01H100000000000000081H0003', $sl$climbing-stairs$sl$, 'hidden', 3, $in$45
$in$, $ex$836311896$ex$),
    ('01H100000000000000081H0004', $sl$climbing-stairs$sl$, 'hidden', 4, $in$1000
$in$, $ex$107579939$ex$),
    ('01H100000000000000081H0005', $sl$climbing-stairs$sl$, 'hidden', 5, $in$50000
$in$, $ex$441423758$ex$),
    ('01H100000000000000081E0001', $sl$climbing-stairs$sl$, 'edge', 1, $in$1
$in$, $ex$1$ex$),
    ('01H100000000000000081E0002', $sl$climbing-stairs$sl$, 'edge', 2, $in$100000
$in$, $ex$967618232$ex$),
    ('01H100000000000000082S0001', $sl$pascals-triangle$sl$, 'sample', 1, $in$5
$in$, $ex$1
1 1
1 2 1
1 3 3 1
1 4 6 4 1$ex$),
    ('01H100000000000000082S0002', $sl$pascals-triangle$sl$, 'sample', 2, $in$3
$in$, $ex$1
1 1
1 2 1$ex$),
    ('01H100000000000000082H0001', $sl$pascals-triangle$sl$, 'hidden', 1, $in$2
$in$, $ex$1
1 1$ex$),
    ('01H100000000000000082H0002', $sl$pascals-triangle$sl$, 'hidden', 2, $in$6
$in$, $ex$1
1 1
1 2 1
1 3 3 1
1 4 6 4 1
1 5 10 10 5 1$ex$),
    ('01H100000000000000082H0003', $sl$pascals-triangle$sl$, 'hidden', 3, $in$10
$in$, $ex$1
1 1
1 2 1
1 3 3 1
1 4 6 4 1
1 5 10 10 5 1
1 6 15 20 15 6 1
1 7 21 35 35 21 7 1
1 8 28 56 70 56 28 8 1
1 9 36 84 126 126 84 36 9 1$ex$),
    ('01H100000000000000082H0004', $sl$pascals-triangle$sl$, 'hidden', 4, $in$15
$in$, $ex$1
1 1
1 2 1
1 3 3 1
1 4 6 4 1
1 5 10 10 5 1
1 6 15 20 15 6 1
1 7 21 35 35 21 7 1
1 8 28 56 70 56 28 8 1
1 9 36 84 126 126 84 36 9 1
1 10 45 120 210 252 210 120 45 10 1
1 11 55 165 330 462 462 330 165 55 11 1
1 12 66 220 495 792 924 792 495 220 66 12 1
1 13 78 286 715 1287 1716 1716 1287 715 286 78 13 1
1 14 91 364 1001 2002 3003 3432 3003 2002 1001 364 91 14 1$ex$),
    ('01H100000000000000082E0001', $sl$pascals-triangle$sl$, 'edge', 1, $in$1
$in$, $ex$1$ex$),
    ('01H100000000000000082E0002', $sl$pascals-triangle$sl$, 'edge', 2, $in$30
$in$, $ex$1
1 1
1 2 1
1 3 3 1
1 4 6 4 1
1 5 10 10 5 1
1 6 15 20 15 6 1
1 7 21 35 35 21 7 1
1 8 28 56 70 56 28 8 1
1 9 36 84 126 126 84 36 9 1
1 10 45 120 210 252 210 120 45 10 1
1 11 55 165 330 462 462 330 165 55 11 1
1 12 66 220 495 792 924 792 495 220 66 12 1
1 13 78 286 715 1287 1716 1716 1287 715 286 78 13 1
1 14 91 364 1001 2002 3003 3432 3003 2002 1001 364 91 14 1
1 15 105 455 1365 3003 5005 6435 6435 5005 3003 1365 455 105 15 1
1 16 120 560 1820 4368 8008 11440 12870 11440 8008 4368 1820 560 120 16 1
1 17 136 680 2380 6188 12376 19448 24310 24310 19448 12376 6188 2380 680 136 17 1
1 18 153 816 3060 8568 18564 31824 43758 48620 43758 31824 18564 8568 3060 816 153 18 1
1 19 171 969 3876 11628 27132 50388 75582 92378 92378 75582 50388 27132 11628 3876 969 171 19 1
1 20 190 1140 4845 15504 38760 77520 125970 167960 184756 167960 125970 77520 38760 15504 4845 1140 190 20 1
1 21 210 1330 5985 20349 54264 116280 203490 293930 352716 352716 293930 203490 116280 54264 20349 5985 1330 210 21 1
1 22 231 1540 7315 26334 74613 170544 319770 497420 646646 705432 646646 497420 319770 170544 74613 26334 7315 1540 231 22 1
1 23 253 1771 8855 33649 100947 245157 490314 817190 1144066 1352078 1352078 1144066 817190 490314 245157 100947 33649 8855 1771 253 23 1
1 24 276 2024 10626 42504 134596 346104 735471 1307504 1961256 2496144 2704156 2496144 1961256 1307504 735471 346104 134596 42504 10626 2024 276 24 1
1 25 300 2300 12650 53130 177100 480700 1081575 2042975 3268760 4457400 5200300 5200300 4457400 3268760 2042975 1081575 480700 177100 53130 12650 2300 300 25 1
1 26 325 2600 14950 65780 230230 657800 1562275 3124550 5311735 7726160 9657700 10400600 9657700 7726160 5311735 3124550 1562275 657800 230230 65780 14950 2600 325 26 1
1 27 351 2925 17550 80730 296010 888030 2220075 4686825 8436285 13037895 17383860 20058300 20058300 17383860 13037895 8436285 4686825 2220075 888030 296010 80730 17550 2925 351 27 1
1 28 378 3276 20475 98280 376740 1184040 3108105 6906900 13123110 21474180 30421755 37442160 40116600 37442160 30421755 21474180 13123110 6906900 3108105 1184040 376740 98280 20475 3276 378 28 1
1 29 406 3654 23751 118755 475020 1560780 4292145 10015005 20030010 34597290 51895935 67863915 77558760 77558760 67863915 51895935 34597290 20030010 10015005 4292145 1560780 475020 118755 23751 3654 406 29 1$ex$),
    ('01H100000000000000083S0001', $sl$house-robber$sl$, 'sample', 1, $in$4
1 2 3 1
$in$, $ex$4$ex$),
    ('01H100000000000000083S0002', $sl$house-robber$sl$, 'sample', 2, $in$5
2 7 9 3 1
$in$, $ex$12$ex$),
    ('01H100000000000000083H0001', $sl$house-robber$sl$, 'hidden', 1, $in$8
4 1 1 9 1 1 8 2
$in$, $ex$21$ex$),
    ('01H100000000000000083H0002', $sl$house-robber$sl$, 'hidden', 2, $in$6
10 5 1 5 10 5
$in$, $ex$21$ex$),
    ('01H100000000000000083H0003', $sl$house-robber$sl$, 'hidden', 3, $in$7
6 7 1 3 8 2 4
$in$, $ex$19$ex$),
    ('01H100000000000000083H0004', $sl$house-robber$sl$, 'hidden', 4, $in$10
100 1 1 100 1 1 100 1 1 100
$in$, $ex$400$ex$),
    ('01H100000000000000083E0001', $sl$house-robber$sl$, 'edge', 1, $in$1
0
$in$, $ex$0$ex$),
    ('01H100000000000000083E0002', $sl$house-robber$sl$, 'edge', 2, $in$2
1000000000 999999999
$in$, $ex$1000000000$ex$),
    ('01H100000000000000083E0003', $sl$house-robber$sl$, 'edge', 3, $in$5
1000000000 1000000000 1000000000 1000000000 1000000000
$in$, $ex$3000000000$ex$),
    ('01H100000000000000084S0001', $sl$perfect-squares$sl$, 'sample', 1, $in$12
$in$, $ex$3$ex$),
    ('01H100000000000000084S0002', $sl$perfect-squares$sl$, 'sample', 2, $in$13
$in$, $ex$2$ex$),
    ('01H100000000000000084H0001', $sl$perfect-squares$sl$, 'hidden', 1, $in$7
$in$, $ex$4$ex$),
    ('01H100000000000000084H0002', $sl$perfect-squares$sl$, 'hidden', 2, $in$15
$in$, $ex$4$ex$),
    ('01H100000000000000084H0003', $sl$perfect-squares$sl$, 'hidden', 3, $in$43
$in$, $ex$3$ex$),
    ('01H100000000000000084H0004', $sl$perfect-squares$sl$, 'hidden', 4, $in$9999
$in$, $ex$4$ex$),
    ('01H100000000000000084E0001', $sl$perfect-squares$sl$, 'edge', 1, $in$1
$in$, $ex$1$ex$),
    ('01H100000000000000084E0002', $sl$perfect-squares$sl$, 'edge', 2, $in$10000
$in$, $ex$1$ex$),
    ('01H100000000000000084E0003', $sl$perfect-squares$sl$, 'edge', 3, $in$100000
$in$, $ex$2$ex$),
    ('01H100000000000000085S0001', $sl$coin-change$sl$, 'sample', 1, $in$3 11
1 2 5
$in$, $ex$3$ex$),
    ('01H100000000000000085S0002', $sl$coin-change$sl$, 'sample', 2, $in$1 3
2
$in$, $ex$-1$ex$),
    ('01H100000000000000085H0001', $sl$coin-change$sl$, 'hidden', 1, $in$3 6
1 3 4
$in$, $ex$2$ex$),
    ('01H100000000000000085H0002', $sl$coin-change$sl$, 'hidden', 2, $in$4 27
2 5 7 10
$in$, $ex$3$ex$),
    ('01H100000000000000085H0003', $sl$coin-change$sl$, 'hidden', 3, $in$5 100
3 7 11 19 23
$in$, $ex$8$ex$),
    ('01H100000000000000085H0004', $sl$coin-change$sl$, 'hidden', 4, $in$12 9999
2 4 6 8 10 12 14 16 18 20 22 24
$in$, $ex$-1$ex$),
    ('01H100000000000000085E0001', $sl$coin-change$sl$, 'edge', 1, $in$3 0
1 2 5
$in$, $ex$0$ex$),
    ('01H100000000000000085E0002', $sl$coin-change$sl$, 'edge', 2, $in$2 5
1000000000 6
$in$, $ex$-1$ex$),
    ('01H100000000000000085E0003', $sl$coin-change$sl$, 'edge', 3, $in$1 10000
1
$in$, $ex$10000$ex$),
    ('01H100000000000000086S0001', $sl$word-break$sl$, 'sample', 1, $in$leetcode
2
leet code
$in$, $ex$true$ex$),
    ('01H100000000000000086S0002', $sl$word-break$sl$, 'sample', 2, $in$catsandog
5
cats dog sand and cat
$in$, $ex$false$ex$),
    ('01H100000000000000086H0001', $sl$word-break$sl$, 'hidden', 1, $in$applepenapple
2
apple pen
$in$, $ex$true$ex$),
    ('01H100000000000000086H0002', $sl$word-break$sl$, 'hidden', 2, $in$aaaaaaa
2
aaaa aaa
$in$, $ex$true$ex$),
    ('01H100000000000000086H0003', $sl$word-break$sl$, 'hidden', 3, $in$aaaaaab
3
a aa aaaa
$in$, $ex$false$ex$),
    ('01H100000000000000086H0004', $sl$word-break$sl$, 'hidden', 4, $in$goalspecial
4
go goal goals special
$in$, $ex$true$ex$),
    ('01H100000000000000086E0001', $sl$word-break$sl$, 'edge', 1, $in$a
1
a
$in$, $ex$true$ex$),
    ('01H100000000000000086E0002', $sl$word-break$sl$, 'edge', 2, $in$a
1
b
$in$, $ex$false$ex$),
    ('01H100000000000000086E0003', $sl$word-break$sl$, 'edge', 3, $in$aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaab
5
a aa aaa aaaa aaaaa
$in$, $ex$false$ex$),
    ('01H100000000000000087S0001', $sl$longest-increasing-subsequence$sl$, 'sample', 1, $in$8
10 9 2 5 3 7 101 18
$in$, $ex$4$ex$),
    ('01H100000000000000087S0002', $sl$longest-increasing-subsequence$sl$, 'sample', 2, $in$6
0 1 0 3 2 3
$in$, $ex$4$ex$),
    ('01H100000000000000087H0001', $sl$longest-increasing-subsequence$sl$, 'hidden', 1, $in$9
-5 -2 -2 0 -1 3 2 5 4
$in$, $ex$5$ex$),
    ('01H100000000000000087H0002', $sl$longest-increasing-subsequence$sl$, 'hidden', 2, $in$10
3 10 2 1 20 4 5 6 7 8
$in$, $ex$6$ex$),
    ('01H100000000000000087H0003', $sl$longest-increasing-subsequence$sl$, 'hidden', 3, $in$12
-100 50 -50 0 50 100 -10 20 30 40 50 60
$in$, $ex$8$ex$),
    ('01H100000000000000087H0004', $sl$longest-increasing-subsequence$sl$, 'hidden', 4, $in$200
-35 2 39 -21 16 -44 -7 30 -30 7 44 -16 21 -39 -2 35 -25 12 -48 -11 26 -34 3 40 -20 17 -43 -6 31 -29 8 45 -15 22 -38 -1 36 -24 13 -47 -10 27 -33 4 41 -19 18 -42 -5 32 -28 9 46 -14 23 -37 0 37 -23 14 -46 -9 28 -32 5 42 -18 19 -41 -4 33 -27 10 47 -13 24 -36 1 38 -22 15 -45 -8 29 -31 6 43 -17 20 -40 -3 34 -26 11 48 -12 25 -35 2 39 -21 16 -44 -7 30 -30 7 44 -16 21 -39 -2 35 -25 12 -48 -11 26 -34 3 40 -20 17 -43 -6 31 -29 8 45 -15 22 -38 -1 36 -24 13 -47 -10 27 -33 4 41 -19 18 -42 -5 32 -28 9 46 -14 23 -37 0 37 -23 14 -46 -9 28 -32 5 42 -18 19 -41 -4 33 -27 10 47 -13 24 -36 1 38 -22 15 -45 -8 29 -31 6 43 -17 20 -40 -3 34 -26 11 48 -12 25 -35 2 39 -21 16 -44
$in$, $ex$21$ex$),
    ('01H100000000000000087E0001', $sl$longest-increasing-subsequence$sl$, 'edge', 1, $in$1
-1000000000
$in$, $ex$1$ex$),
    ('01H100000000000000087E0002', $sl$longest-increasing-subsequence$sl$, 'edge', 2, $in$5
7 7 7 7 7
$in$, $ex$1$ex$),
    ('01H100000000000000087E0003', $sl$longest-increasing-subsequence$sl$, 'edge', 3, $in$6
1000000000 5 0 -3 -100 -1000000000
$in$, $ex$1$ex$),
    ('01H100000000000000088S0001', $sl$maximum-product-subarray$sl$, 'sample', 1, $in$4
2 3 -2 4
$in$, $ex$6$ex$),
    ('01H100000000000000088S0002', $sl$maximum-product-subarray$sl$, 'sample', 2, $in$3
-2 0 -1
$in$, $ex$0$ex$),
    ('01H100000000000000088H0001', $sl$maximum-product-subarray$sl$, 'hidden', 1, $in$5
-2 3 -4 2 -1
$in$, $ex$48$ex$),
    ('01H100000000000000088H0002', $sl$maximum-product-subarray$sl$, 'hidden', 2, $in$6
2 -5 -2 -4 3 0
$in$, $ex$24$ex$),
    ('01H100000000000000088H0003', $sl$maximum-product-subarray$sl$, 'hidden', 3, $in$8
-1 -2 -3 0 4 -5 -6 -2
$in$, $ex$120$ex$),
    ('01H100000000000000088H0004', $sl$maximum-product-subarray$sl$, 'hidden', 4, $in$15
10 -10 10 -10 10 -10 10 -10 10 -10 10 -10 10 -10 10
$in$, $ex$10000000000000$ex$),
    ('01H100000000000000088E0001', $sl$maximum-product-subarray$sl$, 'edge', 1, $in$1
-7
$in$, $ex$-7$ex$),
    ('01H100000000000000088E0002', $sl$maximum-product-subarray$sl$, 'edge', 2, $in$4
-3 -1 -5 -2
$in$, $ex$30$ex$),
    ('01H100000000000000088E0003', $sl$maximum-product-subarray$sl$, 'edge', 3, $in$5
0 0 0 0 0
$in$, $ex$0$ex$),
    ('01H100000000000000089S0001', $sl$partition-equal-subset-sum$sl$, 'sample', 1, $in$4
1 5 11 5
$in$, $ex$true$ex$),
    ('01H100000000000000089S0002', $sl$partition-equal-subset-sum$sl$, 'sample', 2, $in$4
1 2 3 5
$in$, $ex$false$ex$),
    ('01H100000000000000089H0001', $sl$partition-equal-subset-sum$sl$, 'hidden', 1, $in$6
2 2 3 5 4 4
$in$, $ex$true$ex$),
    ('01H100000000000000089H0002', $sl$partition-equal-subset-sum$sl$, 'hidden', 2, $in$5
1 2 5 10 20
$in$, $ex$false$ex$),
    ('01H100000000000000089H0003', $sl$partition-equal-subset-sum$sl$, 'hidden', 3, $in$8
3 3 3 4 5 2 2 2
$in$, $ex$true$ex$),
    ('01H100000000000000089H0004', $sl$partition-equal-subset-sum$sl$, 'hidden', 4, $in$10
10 20 30 40 50 60 70 80 90 100
$in$, $ex$false$ex$),
    ('01H100000000000000089E0001', $sl$partition-equal-subset-sum$sl$, 'edge', 1, $in$1
5
$in$, $ex$false$ex$),
    ('01H100000000000000089E0002', $sl$partition-equal-subset-sum$sl$, 'edge', 2, $in$2
100 100
$in$, $ex$true$ex$),
    ('01H100000000000000089E0003', $sl$partition-equal-subset-sum$sl$, 'edge', 3, $in$3
1 1 1
$in$, $ex$false$ex$),
    ('01H100000000000000090S0001', $sl$longest-valid-parentheses$sl$, 'sample', 1, $in$(()
$in$, $ex$2$ex$),
    ('01H100000000000000090S0002', $sl$longest-valid-parentheses$sl$, 'sample', 2, $in$)()())
$in$, $ex$4$ex$),
    ('01H100000000000000090H0001', $sl$longest-valid-parentheses$sl$, 'hidden', 1, $in$()(())
$in$, $ex$6$ex$),
    ('01H100000000000000090H0002', $sl$longest-valid-parentheses$sl$, 'hidden', 2, $in$(()(((()
$in$, $ex$2$ex$),
    ('01H100000000000000090H0003', $sl$longest-valid-parentheses$sl$, 'hidden', 3, $in$)(((((()())()()))()(()))(
$in$, $ex$22$ex$),
    ('01H100000000000000090H0004', $sl$longest-valid-parentheses$sl$, 'hidden', 4, $in$()(()))))(()())(())
$in$, $ex$10$ex$),
    ('01H100000000000000090E0001', $sl$longest-valid-parentheses$sl$, 'edge', 1, $in$
$in$, $ex$0$ex$),
    ('01H100000000000000090E0002', $sl$longest-valid-parentheses$sl$, 'edge', 2, $in$(((((
$in$, $ex$0$ex$),
    ('01H100000000000000090E0003', $sl$longest-valid-parentheses$sl$, 'edge', 3, $in$)))))
$in$, $ex$0$ex$),
    ('01H100000000000000091S0001', $sl$unique-paths$sl$, 'sample', 1, $in$3 7
$in$, $ex$28$ex$),
    ('01H100000000000000091S0002', $sl$unique-paths$sl$, 'sample', 2, $in$3 2
$in$, $ex$3$ex$),
    ('01H100000000000000091H0001', $sl$unique-paths$sl$, 'hidden', 1, $in$7 3
$in$, $ex$28$ex$),
    ('01H100000000000000091H0002', $sl$unique-paths$sl$, 'hidden', 2, $in$10 10
$in$, $ex$48620$ex$),
    ('01H100000000000000091H0003', $sl$unique-paths$sl$, 'hidden', 3, $in$51 9
$in$, $ex$916797304$ex$),
    ('01H100000000000000091H0004', $sl$unique-paths$sl$, 'hidden', 4, $in$200 300
$in$, $ex$519985756$ex$),
    ('01H100000000000000091E0001', $sl$unique-paths$sl$, 'edge', 1, $in$1 1
$in$, $ex$1$ex$),
    ('01H100000000000000091E0002', $sl$unique-paths$sl$, 'edge', 2, $in$1 1000
$in$, $ex$1$ex$),
    ('01H100000000000000091E0003', $sl$unique-paths$sl$, 'edge', 3, $in$1000 1
$in$, $ex$1$ex$),
    ('01H100000000000000091E0004', $sl$unique-paths$sl$, 'edge', 4, $in$1000 1000
$in$, $ex$965601742$ex$),
    ('01H100000000000000092S0001', $sl$minimum-path-sum$sl$, 'sample', 1, $in$3 3
1 3 1
1 5 1
4 2 1
$in$, $ex$7$ex$),
    ('01H100000000000000092S0002', $sl$minimum-path-sum$sl$, 'sample', 2, $in$2 3
1 2 3
4 5 6
$in$, $ex$12$ex$),
    ('01H100000000000000092H0001', $sl$minimum-path-sum$sl$, 'hidden', 1, $in$3 4
5 1 9 2
3 8 1 4
7 2 1 3
$in$, $ex$19$ex$),
    ('01H100000000000000092H0002', $sl$minimum-path-sum$sl$, 'hidden', 2, $in$4 4
1 2 1 1
9 1 8 1
2 1 1 9
5 9 1 1
$in$, $ex$8$ex$),
    ('01H100000000000000092H0003', $sl$minimum-path-sum$sl$, 'hidden', 3, $in$3 3
1000000000 1000000000 1000000000
1000000000 0 1000000000
1000000000 1000000000 1000000000
$in$, $ex$4000000000$ex$),
    ('01H100000000000000092H0004', $sl$minimum-path-sum$sl$, 'hidden', 4, $in$2 5
0 100 1 1 1
0 0 0 100 1
$in$, $ex$101$ex$),
    ('01H100000000000000092E0001', $sl$minimum-path-sum$sl$, 'edge', 1, $in$1 1
42
$in$, $ex$42$ex$),
    ('01H100000000000000092E0002', $sl$minimum-path-sum$sl$, 'edge', 2, $in$1 5
3 0 7 2 8
$in$, $ex$20$ex$),
    ('01H100000000000000092E0003', $sl$minimum-path-sum$sl$, 'edge', 3, $in$5 1
4
1
0
9
2
$in$, $ex$16$ex$),
    ('01H100000000000000092E0004', $sl$minimum-path-sum$sl$, 'edge', 4, $in$3 3
0 0 0
0 0 0
0 0 0
$in$, $ex$0$ex$),
    ('01H100000000000000093S0001', $sl$longest-palindromic-substring$sl$, 'sample', 1, $in$babad
$in$, $ex$bab$ex$),
    ('01H100000000000000093S0002', $sl$longest-palindromic-substring$sl$, 'sample', 2, $in$cbbd
$in$, $ex$bb$ex$),
    ('01H100000000000000093H0001', $sl$longest-palindromic-substring$sl$, 'hidden', 1, $in$abacdfgdcaba
$in$, $ex$aba$ex$),
    ('01H100000000000000093H0002', $sl$longest-palindromic-substring$sl$, 'hidden', 2, $in$a12321b
$in$, $ex$12321$ex$),
    ('01H100000000000000093H0003', $sl$longest-palindromic-substring$sl$, 'hidden', 3, $in$abcba12321
$in$, $ex$abcba$ex$),
    ('01H100000000000000093H0004', $sl$longest-palindromic-substring$sl$, 'hidden', 4, $in$xyabccba12344321
$in$, $ex$12344321$ex$),
    ('01H100000000000000093H0005', $sl$longest-palindromic-substring$sl$, 'hidden', 5, $in$forgeeksskeegfor
$in$, $ex$geeksskeeg$ex$),
    ('01H100000000000000093E0001', $sl$longest-palindromic-substring$sl$, 'edge', 1, $in$a
$in$, $ex$a$ex$),
    ('01H100000000000000093E0002', $sl$longest-palindromic-substring$sl$, 'edge', 2, $in$zzzzzz
$in$, $ex$zzzzzz$ex$),
    ('01H100000000000000093E0003', $sl$longest-palindromic-substring$sl$, 'edge', 3, $in$abcd
$in$, $ex$a$ex$),
    ('01H100000000000000094S0001', $sl$longest-common-subsequence$sl$, 'sample', 1, $in$abcde
ace
$in$, $ex$3$ex$),
    ('01H100000000000000094S0002', $sl$longest-common-subsequence$sl$, 'sample', 2, $in$abc
def
$in$, $ex$0$ex$),
    ('01H100000000000000094H0001', $sl$longest-common-subsequence$sl$, 'hidden', 1, $in$abc
abc
$in$, $ex$3$ex$),
    ('01H100000000000000094H0002', $sl$longest-common-subsequence$sl$, 'hidden', 2, $in$abcbdab
bdcaba
$in$, $ex$4$ex$),
    ('01H100000000000000094H0003', $sl$longest-common-subsequence$sl$, 'hidden', 3, $in$aggtab
gxtxayb
$in$, $ex$4$ex$),
    ('01H100000000000000094H0004', $sl$longest-common-subsequence$sl$, 'hidden', 4, $in$oxcpqrsvwf
shmtulqrypy
$in$, $ex$2$ex$),
    ('01H100000000000000094H0005', $sl$longest-common-subsequence$sl$, 'hidden', 5, $in$pmjghexybyrgzczy
hafcdqbgncrcbihkd
$in$, $ex$4$ex$),
    ('01H100000000000000094E0001', $sl$longest-common-subsequence$sl$, 'edge', 1, $in$a
a
$in$, $ex$1$ex$),
    ('01H100000000000000094E0002', $sl$longest-common-subsequence$sl$, 'edge', 2, $in$a
b
$in$, $ex$0$ex$),
    ('01H100000000000000094E0003', $sl$longest-common-subsequence$sl$, 'edge', 3, $in$aaaaaa
baabaa
$in$, $ex$4$ex$),
    ('01H100000000000000095S0001', $sl$edit-distance$sl$, 'sample', 1, $in$horse
ros
$in$, $ex$3$ex$),
    ('01H100000000000000095S0002', $sl$edit-distance$sl$, 'sample', 2, $in$intention
execution
$in$, $ex$5$ex$),
    ('01H100000000000000095H0001', $sl$edit-distance$sl$, 'hidden', 1, $in$algorithm
altruistic
$in$, $ex$6$ex$),
    ('01H100000000000000095H0002', $sl$edit-distance$sl$, 'hidden', 2, $in$saturday
sunday
$in$, $ex$3$ex$),
    ('01H100000000000000095H0003', $sl$edit-distance$sl$, 'hidden', 3, $in$kitten
sitting
$in$, $ex$3$ex$),
    ('01H100000000000000095H0004', $sl$edit-distance$sl$, 'hidden', 4, $in$abcdef
fedcba
$in$, $ex$6$ex$),
    ('01H100000000000000095E0001', $sl$edit-distance$sl$, 'edge', 1, $in$a
a
$in$, $ex$0$ex$),
    ('01H100000000000000095E0002', $sl$edit-distance$sl$, 'edge', 2, $in$a
b
$in$, $ex$1$ex$),
    ('01H100000000000000095E0003', $sl$edit-distance$sl$, 'edge', 3, $in$aaaa
bbbbbbb
$in$, $ex$7$ex$),
    ('01H100000000000000095E0004', $sl$edit-distance$sl$, 'edge', 4, $in$sea
eat
$in$, $ex$2$ex$),
    ('01H100000000000000096S0001', $sl$single-number$sl$, 'sample', 1, $in$3
2 2 1
$in$, $ex$1$ex$),
    ('01H100000000000000096S0002', $sl$single-number$sl$, 'sample', 2, $in$5
4 1 2 1 2
$in$, $ex$4$ex$),
    ('01H100000000000000096H0001', $sl$single-number$sl$, 'hidden', 1, $in$7
-3 5 -3 7 5 9 9
$in$, $ex$7$ex$),
    ('01H100000000000000096H0002', $sl$single-number$sl$, 'hidden', 2, $in$9
0 100 -50 100 0 42 -50 88 88
$in$, $ex$42$ex$),
    ('01H100000000000000096H0003', $sl$single-number$sl$, 'hidden', 3, $in$5
-1 -1 -2 -2 0
$in$, $ex$0$ex$),
    ('01H100000000000000096H0004', $sl$single-number$sl$, 'hidden', 4, $in$7
1000000000 -1000000000 1000000000 123456 -1000000000 7 7
$in$, $ex$123456$ex$),
    ('01H100000000000000096E0001', $sl$single-number$sl$, 'edge', 1, $in$1
1
$in$, $ex$1$ex$),
    ('01H100000000000000096E0002', $sl$single-number$sl$, 'edge', 2, $in$1
0
$in$, $ex$0$ex$),
    ('01H100000000000000096E0003', $sl$single-number$sl$, 'edge', 3, $in$3
-999999999 0 0
$in$, $ex$-999999999$ex$),
    ('01H100000000000000097S0001', $sl$majority-element$sl$, 'sample', 1, $in$3
3 2 3
$in$, $ex$3$ex$),
    ('01H100000000000000097S0002', $sl$majority-element$sl$, 'sample', 2, $in$7
2 2 1 1 1 2 2
$in$, $ex$2$ex$),
    ('01H100000000000000097H0001', $sl$majority-element$sl$, 'hidden', 1, $in$9
-1 2 -1 3 -1 4 -1 5 -1
$in$, $ex$-1$ex$),
    ('01H100000000000000097H0002', $sl$majority-element$sl$, 'hidden', 2, $in$6
10 20 10 10 30 10
$in$, $ex$10$ex$),
    ('01H100000000000000097H0003', $sl$majority-element$sl$, 'hidden', 3, $in$5
0 0 -5 0 7
$in$, $ex$0$ex$),
    ('01H100000000000000097H0004', $sl$majority-element$sl$, 'hidden', 4, $in$8
-1000000000 5 -1000000000 6 -1000000000 -1000000000 7 -1000000000
$in$, $ex$-1000000000$ex$),
    ('01H100000000000000097E0001', $sl$majority-element$sl$, 'edge', 1, $in$1
-1000000000
$in$, $ex$-1000000000$ex$),
    ('01H100000000000000097E0002', $sl$majority-element$sl$, 'edge', 2, $in$2
42 42
$in$, $ex$42$ex$),
    ('01H100000000000000097E0003', $sl$majority-element$sl$, 'edge', 3, $in$5
9 9 9 9 9
$in$, $ex$9$ex$),
    ('01H100000000000000098S0001', $sl$sort-colors$sl$, 'sample', 1, $in$6
2 0 2 1 1 0
$in$, $ex$0 0 1 1 2 2$ex$),
    ('01H100000000000000098S0002', $sl$sort-colors$sl$, 'sample', 2, $in$3
2 0 1
$in$, $ex$0 1 2$ex$),
    ('01H100000000000000098H0001', $sl$sort-colors$sl$, 'hidden', 1, $in$8
2 2 1 1 0 0 2 0
$in$, $ex$0 0 0 1 1 2 2 2$ex$),
    ('01H100000000000000098H0002', $sl$sort-colors$sl$, 'hidden', 2, $in$6
2 0 2 0 2 0
$in$, $ex$0 0 0 2 2 2$ex$),
    ('01H100000000000000098H0003', $sl$sort-colors$sl$, 'hidden', 3, $in$5
1 2 1 2 1
$in$, $ex$1 1 1 2 2$ex$),
    ('01H100000000000000098H0004', $sl$sort-colors$sl$, 'hidden', 4, $in$6
0 0 1 1 2 2
$in$, $ex$0 0 1 1 2 2$ex$),
    ('01H100000000000000098E0001', $sl$sort-colors$sl$, 'edge', 1, $in$1
0
$in$, $ex$0$ex$),
    ('01H100000000000000098E0002', $sl$sort-colors$sl$, 'edge', 2, $in$1
2
$in$, $ex$2$ex$),
    ('01H100000000000000098E0003', $sl$sort-colors$sl$, 'edge', 3, $in$4
1 1 1 1
$in$, $ex$1 1 1 1$ex$),
    ('01H100000000000000098E0004', $sl$sort-colors$sl$, 'edge', 4, $in$4
2 2 2 2
$in$, $ex$2 2 2 2$ex$),
    ('01H100000000000000099S0001', $sl$next-permutation$sl$, 'sample', 1, $in$3
1 2 3
$in$, $ex$1 3 2$ex$),
    ('01H100000000000000099S0002', $sl$next-permutation$sl$, 'sample', 2, $in$3
3 2 1
$in$, $ex$1 2 3$ex$),
    ('01H100000000000000099H0001', $sl$next-permutation$sl$, 'hidden', 1, $in$3
1 1 5
$in$, $ex$1 5 1$ex$),
    ('01H100000000000000099H0002', $sl$next-permutation$sl$, 'hidden', 2, $in$3
1 3 2
$in$, $ex$2 1 3$ex$),
    ('01H100000000000000099H0003', $sl$next-permutation$sl$, 'hidden', 3, $in$5
2 3 1 3 3
$in$, $ex$2 3 3 1 3$ex$),
    ('01H100000000000000099H0004', $sl$next-permutation$sl$, 'hidden', 4, $in$6
1 5 8 4 7 6
$in$, $ex$1 5 8 6 4 7$ex$),
    ('01H100000000000000099H0005', $sl$next-permutation$sl$, 'hidden', 5, $in$4
-5 -1 -3 -4
$in$, $ex$-4 -5 -3 -1$ex$),
    ('01H100000000000000099E0001', $sl$next-permutation$sl$, 'edge', 1, $in$1
42
$in$, $ex$42$ex$),
    ('01H100000000000000099E0002', $sl$next-permutation$sl$, 'edge', 2, $in$4
5 5 5 5
$in$, $ex$5 5 5 5$ex$),
    ('01H100000000000000099E0003', $sl$next-permutation$sl$, 'edge', 3, $in$5
10 8 6 4 2
$in$, $ex$2 4 6 8 10$ex$),
    ('01H100000000000000100S0001', $sl$find-the-duplicate-number$sl$, 'sample', 1, $in$4
1 3 4 2 2
$in$, $ex$2$ex$),
    ('01H100000000000000100S0002', $sl$find-the-duplicate-number$sl$, 'sample', 2, $in$4
3 1 3 4 2
$in$, $ex$3$ex$),
    ('01H100000000000000100H0001', $sl$find-the-duplicate-number$sl$, 'hidden', 1, $in$4
3 3 3 3 3
$in$, $ex$3$ex$),
    ('01H100000000000000100H0002', $sl$find-the-duplicate-number$sl$, 'hidden', 2, $in$5
2 5 1 1 4 3
$in$, $ex$1$ex$),
    ('01H100000000000000100H0003', $sl$find-the-duplicate-number$sl$, 'hidden', 3, $in$6
4 3 1 4 2 6 5
$in$, $ex$4$ex$),
    ('01H100000000000000100H0004', $sl$find-the-duplicate-number$sl$, 'hidden', 4, $in$7
7 1 2 3 4 5 6 7
$in$, $ex$7$ex$),
    ('01H100000000000000100E0001', $sl$find-the-duplicate-number$sl$, 'edge', 1, $in$1
1 1
$in$, $ex$1$ex$),
    ('01H100000000000000100E0002', $sl$find-the-duplicate-number$sl$, 'edge', 2, $in$5
2 2 2 2 2 2
$in$, $ex$2$ex$),
    ('01H100000000000000100E0003', $sl$find-the-duplicate-number$sl$, 'edge', 3, $in$2
1 2 1
$in$, $ex$1$ex$)
) AS tc(id, slug, kind, ordinal, input, expected)
JOIN hot100_seed seed ON seed.slug = tc.slug
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
JOIN problem_version v ON v.id = seed.version_id AND v.problem_id = p.id
WHERE p.status = 'staging' AND p.current_version_id IS NULL
ON CONFLICT DO NOTHING;

UPDATE problem p
SET current_version_id = v.id, status = 'published'
FROM hot100_seed seed
JOIN problem_version v ON v.id = seed.version_id
WHERE p.id = seed.id AND p.slug = seed.slug AND v.problem_id = p.id AND p.status = 'staging' AND p.current_version_id IS NULL;

-- 仅为本种子写入的题目版本幂等写入最优参考标程，避免与旧种子版本 I/O 契约错配。
INSERT INTO reference_solution (id, problem_version_id, kind, lang, code, approved)
SELECT rs.id, seed.version_id, rs.kind, rs.lang, rs.code, true
FROM (VALUES
    ('01H10000000000000000RG0001', $sl$two-sum$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	var target int64
	if _, err := fmt.Fscan(in, &n, &target); err != nil {
		return
	}
	nums := make([]int64, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &nums[i])
	}
	seen := make(map[int64]int, n)
	bestI, bestJ := -1, -1
	for i := n - 1; i >= 0; i-- {
		if j, ok := seen[target-nums[i]]; ok {
			bestI, bestJ = i, j
		}
		seen[nums[i]] = i
	}
	if bestI == -1 {
		fmt.Println(-1)
	} else {
		fmt.Println(bestI, bestJ)
	}
}
$go$),
    ('01H10000000000000000RP0001', $sl$two-sum$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    target = int(tokens[1])
    nums = [int(tokens[2 + i]) for i in range(n)]
    seen = {}
    best = None
    for i in range(n - 1, -1, -1):
        need = target - nums[i]
        if need in seen:
            best = (i, seen[need])
        seen[nums[i]] = i
    if best is None:
        print(-1)
    else:
        print(best[0], best[1])


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0002', $sl$group-anagrams$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	if n == 0 {
		fmt.Println("EMPTY")
		return
	}
	groupsMap := make(map[[26]int][]string)
	for i := 0; i < n; i++ {
		var s string
		fmt.Fscan(in, &s)
		var key [26]int
		for j := 0; j < len(s); j++ {
			key[s[j]-'a']++
		}
		groupsMap[key] = append(groupsMap[key], s)
	}
	groups := make([][]string, 0, len(groupsMap))
	for _, g := range groupsMap {
		sort.Strings(g)
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool {
		return groups[i][0] < groups[j][0]
	})
	out := bufio.NewWriter(os.Stdout)
	for _, g := range groups {
		fmt.Fprintln(out, strings.Join(g, " "))
	}
	out.Flush()
}
$go$),
    ('01H10000000000000000RP0002', $sl$group-anagrams$sl$, 'optimal', 'python', $py$from collections import defaultdict
import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    if n == 0:
        print("EMPTY")
        return
    groups = defaultdict(list)
    for s in tokens[1 : 1 + n]:
        cnt = [0] * 26
        for ch in s:
            cnt[ord(ch) - 97] += 1
        groups[tuple(cnt)].append(s)
    ordered = [sorted(g) for g in groups.values()]
    ordered.sort(key=lambda g: g[0])
    print("\n".join(" ".join(g) for g in ordered))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0003', $sl$longest-consecutive-sequence$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	set := make(map[int]struct{}, n)
	for i := 0; i < n; i++ {
		var x int
		fmt.Fscan(in, &x)
		set[x] = struct{}{}
	}
	best := 0
	for x := range set {
		if _, hasPrev := set[x-1]; !hasPrev {
			y := x + 1
			for {
				if _, ok := set[y]; !ok {
					break
				}
				y++
			}
			if y-x > best {
				best = y - x
			}
		}
	}
	fmt.Println(best)
}
$go$),
    ('01H10000000000000000RP0003', $sl$longest-consecutive-sequence$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    s = {int(tokens[1 + i]) for i in range(n)}
    best = 0
    for x in s:
        if x - 1 not in s:
            y = x + 1
            while y in s:
                y += 1
            if y - x > best:
                best = y - x
    print(best)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0004', $sl$move-zeroes$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &nums[i])
	}
	slow := 0
	for fast := 0; fast < n; fast++ {
		if nums[fast] != 0 {
			nums[slow], nums[fast] = nums[fast], nums[slow]
			slow++
		}
	}
	out := make([]string, n)
	for i, v := range nums {
		out[i] = strconv.Itoa(v)
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0004', $sl$move-zeroes$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    nums = [int(tokens[1 + i]) for i in range(n)]
    slow = 0
    for fast in range(n):
        if nums[fast] != 0:
            nums[slow], nums[fast] = nums[fast], nums[slow]
            slow += 1
    print(" ".join(str(x) for x in nums))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0005', $sl$container-with-most-water$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	h := make([]int64, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &h[i])
	}
	l, r := 0, n-1
	var best int64
	for l < r {
		var area int64
		if h[l] < h[r] {
			area = h[l] * int64(r-l)
			l++
		} else {
			area = h[r] * int64(r-l)
			r--
		}
		if area > best {
			best = area
		}
	}
	fmt.Println(best)
}
$go$),
    ('01H10000000000000000RP0005', $sl$container-with-most-water$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    h = [int(tokens[1 + i]) for i in range(n)]
    l, r = 0, n - 1
    best = 0
    while l < r:
        if h[l] < h[r]:
            area = h[l] * (r - l)
            l += 1
        else:
            area = h[r] * (r - l)
            r -= 1
        if area > best:
            best = area
    print(best)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0006', $sl$three-sum$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &nums[i])
	}
	sort.Ints(nums)
	out := bufio.NewWriter(os.Stdout)
	count := 0
	for i := 0; i < n-2; i++ {
		if nums[i] > 0 {
			break
		}
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		l, r := i+1, n-1
		for l < r {
			s := int64(nums[i]) + int64(nums[l]) + int64(nums[r])
			if s < 0 {
				l++
			} else if s > 0 {
				r--
			} else {
				fmt.Fprintf(out, "%d %d %d\n", nums[i], nums[l], nums[r])
				count++
				l++
				r--
				for l < r && nums[l] == nums[l-1] {
					l++
				}
				for l < r && nums[r] == nums[r+1] {
					r--
				}
			}
		}
	}
	if count == 0 {
		fmt.Fprintln(out, "EMPTY")
	}
	out.Flush()
}
$go$),
    ('01H10000000000000000RP0006', $sl$three-sum$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    nums = sorted(int(tokens[1 + i]) for i in range(n))
    res = []
    for i in range(n - 2):
        if nums[i] > 0:
            break
        if i > 0 and nums[i] == nums[i - 1]:
            continue
        l, r = i + 1, n - 1
        while l < r:
            s = nums[i] + nums[l] + nums[r]
            if s < 0:
                l += 1
            elif s > 0:
                r -= 1
            else:
                res.append(f"{nums[i]} {nums[l]} {nums[r]}")
                l += 1
                r -= 1
                while l < r and nums[l] == nums[l - 1]:
                    l += 1
                while l < r and nums[r] == nums[r + 1]:
                    r -= 1
    if not res:
        print("EMPTY")
    else:
        print("\n".join(res))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0007', $sl$trapping-rain-water$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	h := make([]int64, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &h[i])
	}
	l, r := 0, n-1
	var leftMax, rightMax, ans int64
	for l < r {
		if h[l] <= h[r] {
			if h[l] >= leftMax {
				leftMax = h[l]
			} else {
				ans += leftMax - h[l]
			}
			l++
		} else {
			if h[r] >= rightMax {
				rightMax = h[r]
			} else {
				ans += rightMax - h[r]
			}
			r--
		}
	}
	fmt.Println(ans)
}
$go$),
    ('01H10000000000000000RP0007', $sl$trapping-rain-water$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    h = [int(tokens[1 + i]) for i in range(n)]
    l, r = 0, n - 1
    left_max, right_max = 0, 0
    ans = 0
    while l < r:
        if h[l] <= h[r]:
            if h[l] >= left_max:
                left_max = h[l]
            else:
                ans += left_max - h[l]
            l += 1
        else:
            if h[r] >= right_max:
                right_max = h[r]
            else:
                ans += right_max - h[r]
            r -= 1
    print(ans)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0008', $sl$longest-substring-without-repeating$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var s string
	if _, err := fmt.Fscan(in, &s); err != nil {
		return
	}
	var last [128]int
	for i := range last {
		last[i] = -1
	}
	left := 0
	best := 0
	for right := 0; right < len(s); right++ {
		c := s[right]
		if last[c] >= left {
			left = last[c] + 1
		}
		last[c] = right
		if right-left+1 > best {
			best = right - left + 1
		}
	}
	fmt.Println(best)
}
$go$),
    ('01H10000000000000000RP0008', $sl$longest-substring-without-repeating$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    s = tokens[0]
    last = {}
    left = 0
    best = 0
    for right, ch in enumerate(s):
        if ch in last and last[ch] >= left:
            left = last[ch] + 1
        last[ch] = right
        cur = right - left + 1
        if cur > best:
            best = cur
    print(best)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0009', $sl$find-all-anagrams-in-a-string$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var s, p string
	if _, err := fmt.Fscan(in, &s, &p); err != nil {
		return
	}
	n, m := len(s), len(p)
	if n < m {
		fmt.Println("EMPTY")
		return
	}
	var need, win [26]int
	for i := 0; i < m; i++ {
		need[p[i]-'a']++
		win[s[i]-'a']++
	}
	var res []string
	if win == need {
		res = append(res, "0")
	}
	for i := m; i < n; i++ {
		win[s[i]-'a']++
		win[s[i-m]-'a']--
		if win == need {
			res = append(res, strconv.Itoa(i-m+1))
		}
	}
	if len(res) == 0 {
		fmt.Println("EMPTY")
	} else {
		fmt.Println(strings.Join(res, " "))
	}
}
$go$),
    ('01H10000000000000000RP0009', $sl$find-all-anagrams-in-a-string$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if len(tokens) < 2:
        return
    s, p = tokens[0], tokens[1]
    n, m = len(s), len(p)
    if n < m:
        print("EMPTY")
        return
    need = [0] * 26
    win = [0] * 26
    for ch in p:
        need[ord(ch) - 97] += 1
    for i in range(m):
        win[ord(s[i]) - 97] += 1
    res = []
    if win == need:
        res.append(0)
    for i in range(m, n):
        win[ord(s[i]) - 97] += 1
        win[ord(s[i - m]) - 97] -= 1
        if win == need:
            res.append(i - m + 1)
    if not res:
        print("EMPTY")
    else:
        print(" ".join(str(x) for x in res))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0010', $sl$subarray-sum-equals-k$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	var k int64
	if _, err := fmt.Fscan(in, &n, &k); err != nil {
		return
	}
	cnt := make(map[int64]int64, n+1)
	cnt[0] = 1
	var pref, ans int64
	for i := 0; i < n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		pref += x
		ans += cnt[pref-k]
		cnt[pref]++
	}
	fmt.Println(ans)
}
$go$),
    ('01H10000000000000000RP0010', $sl$subarray-sum-equals-k$sl$, 'optimal', 'python', $py$from collections import defaultdict
import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    k = int(tokens[1])
    cnt = defaultdict(int)
    cnt[0] = 1
    pref = 0
    ans = 0
    for i in range(n):
        pref += int(tokens[2 + i])
        ans += cnt[pref - k]
        cnt[pref] += 1
    print(ans)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0011', $sl$sliding-window-maximum$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n, k int
	if _, err := fmt.Fscan(in, &n, &k); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	dq := make([]int, 0, n)
	head := 0
	first := true
	for i, x := range nums {
		for len(dq) > head && nums[dq[len(dq)-1]] <= x {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, i)
		if dq[head] <= i-k {
			head++
		}
		if i >= k-1 {
			if !first {
				out.WriteByte(' ')
			}
			first = false
			fmt.Fprint(out, nums[dq[head]])
		}
	}
	out.WriteByte('\n')
}
$go$),
    ('01H10000000000000000RP0011', $sl$sliding-window-maximum$sl$, 'optimal', 'python', $py$from collections import deque
import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, k = data[0], data[1]
    nums = data[2 : 2 + n]
    dq = deque()
    out = []
    for i, x in enumerate(nums):
        while dq and nums[dq[-1]] <= x:
            dq.pop()
        dq.append(i)
        if dq[0] <= i - k:
            dq.popleft()
        if i >= k - 1:
            out.append(str(nums[dq[0]]))
    sys.stdout.write(" ".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0012', $sl$minimum-window-substring$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func minWindow(s string, t string) string {
	if len(s) < len(t) {
		return ""
	}
	var need, window [128]int
	required := 0
	for i := 0; i < len(t); i++ {
		c := t[i]
		if need[c] == 0 {
			required++
		}
		need[c]++
	}
	formed := 0
	left := 0
	bestLen := len(s) + 1
	bestL := 0
	for right := 0; right < len(s); right++ {
		c := s[right]
		window[c]++
		if need[c] > 0 && window[c] == need[c] {
			formed++
		}
		for formed == required {
			curLen := right - left + 1
			if curLen < bestLen {
				bestLen = curLen
				bestL = left
			}
			lc := s[left]
			if need[lc] > 0 && window[lc] == need[lc] {
				formed--
			}
			window[lc]--
			left++
		}
	}
	if bestLen > len(s) {
		return ""
	}
	return s[bestL : bestL+bestLen]
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var s, t string
	if _, err := fmt.Fscan(in, &s, &t); err != nil {
		return
	}
	ans := minWindow(s, t)
	if ans == "" {
		fmt.Println("EMPTY")
	} else {
		fmt.Println(ans)
	}
}
$go$),
    ('01H10000000000000000RP0012', $sl$minimum-window-substring$sl$, 'optimal', 'python', $py$import sys


def min_window(s: str, t: str) -> str:
    if len(s) < len(t):
        return ""
    need = [0] * 128
    required = 0
    for ch in t:
        code = ord(ch)
        if need[code] == 0:
            required += 1
        need[code] += 1

    window = [0] * 128
    formed = 0
    left = 0
    best_len = len(s) + 1
    best_l = 0

    for right, ch in enumerate(s):
        code = ord(ch)
        window[code] += 1
        if need[code] > 0 and window[code] == need[code]:
            formed += 1
        while formed == required:
            cur_len = right - left + 1
            if cur_len < best_len:
                best_len = cur_len
                best_l = left
            lcode = ord(s[left])
            if need[lcode] > 0 and window[lcode] == need[lcode]:
                formed -= 1
            window[lcode] -= 1
            left += 1

    if best_len > len(s):
        return ""
    return s[best_l : best_l + best_len]


def main() -> None:
    tokens = sys.stdin.read().split()
    if len(tokens) < 2:
        return
    ans = min_window(tokens[0], tokens[1])
    sys.stdout.write((ans if ans else "EMPTY") + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0013', $sl$maximum-subarray$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil || n <= 0 {
		return
	}
	var cur, best, x int64
	fmt.Fscan(in, &x)
	cur = x
	best = x
	for i := 1; i < n; i++ {
		fmt.Fscan(in, &x)
		if cur < 0 {
			cur = x
		} else {
			cur += x
		}
		if cur > best {
			best = cur
		}
	}
	fmt.Println(best)
}
$go$),
    ('01H10000000000000000RP0013', $sl$maximum-subarray$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    nums = data[1 : 1 + n]
    cur = best = nums[0]
    for x in nums[1:]:
        cur = x if cur < 0 else cur + x
        if cur > best:
            best = cur
    sys.stdout.write(f"{best}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0014', $sl$merge-intervals$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type interval struct {
	l, r int
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil || n <= 0 {
		return
	}
	ivs := make([]interval, n)
	for i := range n {
		fmt.Fscan(in, &ivs[i].l, &ivs[i].r)
	}
	sort.Slice(ivs, func(i, j int) bool {
		if ivs[i].l != ivs[j].l {
			return ivs[i].l < ivs[j].l
		}
		return ivs[i].r < ivs[j].r
	})
	merged := make([]interval, 0, n)
	merged = append(merged, ivs[0])
	for i := 1; i < n; i++ {
		last := &merged[len(merged)-1]
		if ivs[i].l <= last.r {
			if ivs[i].r > last.r {
				last.r = ivs[i].r
			}
		} else {
			merged = append(merged, ivs[i])
		}
	}
	fmt.Fprintln(out, len(merged))
	for _, iv := range merged {
		fmt.Fprintln(out, iv.l, iv.r)
	}
}
$go$),
    ('01H10000000000000000RP0014', $sl$merge-intervals$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    intervals = [(data[1 + 2 * i], data[2 + 2 * i]) for i in range(n)]
    intervals.sort()
    merged = [list(intervals[0])]
    for l, r in intervals[1:]:
        if l <= merged[-1][1]:
            if r > merged[-1][1]:
                merged[-1][1] = r
        else:
            merged.append([l, r])
    out = [str(len(merged))]
    for l, r in merged:
        out.append(f"{l} {r}")
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0015', $sl$rotate-array$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func reverse(nums []int, l, r int) {
	for l < r {
		nums[l], nums[r] = nums[r], nums[l]
		l++
		r--
	}
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n, k int
	if _, err := fmt.Fscan(in, &n, &k); err != nil || n <= 0 {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	k %= n
	if k > 0 {
		reverse(nums, 0, n-1)
		reverse(nums, 0, k-1)
		reverse(nums, k, n-1)
	}
	for i, v := range nums {
		if i > 0 {
			out.WriteByte(' ')
		}
		fmt.Fprint(out, v)
	}
	out.WriteByte('\n')
}
$go$),
    ('01H10000000000000000RP0015', $sl$rotate-array$sl$, 'optimal', 'python', $py$import sys


def _reverse(nums: list[int], l: int, r: int) -> None:
    while l < r:
        nums[l], nums[r] = nums[r], nums[l]
        l += 1
        r -= 1


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, k = data[0], data[1]
    nums = data[2 : 2 + n]
    k %= n
    if k > 0:
        _reverse(nums, 0, n - 1)
        _reverse(nums, 0, k - 1)
        _reverse(nums, k, n - 1)
    sys.stdout.write(" ".join(map(str, nums)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0016', $sl$product-of-array-except-self$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

const mod int64 = 1000000007

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil || n <= 0 {
		return
	}
	nums := make([]int64, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	ans := make([]int64, n)
	var pref int64 = 1
	for i := range n {
		ans[i] = pref
		v := ((nums[i] % mod) + mod) % mod
		pref = (pref * v) % mod
	}
	var suff int64 = 1
	for i := n - 1; i >= 0; i-- {
		ans[i] = (ans[i] * suff) % mod
		v := ((nums[i] % mod) + mod) % mod
		suff = (suff * v) % mod
	}
	for i, v := range ans {
		if i > 0 {
			out.WriteByte(' ')
		}
		fmt.Fprint(out, v)
	}
	out.WriteByte('\n')
}
$go$),
    ('01H10000000000000000RP0016', $sl$product-of-array-except-self$sl$, 'optimal', 'python', $py$import sys

MOD = 1000000007


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    nums = data[1 : 1 + n]
    ans = [1] * n
    pref = 1
    for i in range(n):
        ans[i] = pref
        pref = (pref * (nums[i] % MOD)) % MOD
    suff = 1
    for i in range(n - 1, -1, -1):
        ans[i] = (ans[i] * suff) % MOD
        suff = (suff * (nums[i] % MOD)) % MOD
    sys.stdout.write(" ".join(map(str, ans)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0017', $sl$first-missing-positive$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil || n <= 0 {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	for i := range n {
		for nums[i] >= 1 && nums[i] <= n && nums[nums[i]-1] != nums[i] {
			t := nums[i] - 1
			nums[i], nums[t] = nums[t], nums[i]
		}
	}
	for i := range n {
		if nums[i] != i+1 {
			fmt.Println(i + 1)
			return
		}
	}
	fmt.Println(n + 1)
}
$go$),
    ('01H10000000000000000RP0017', $sl$first-missing-positive$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    nums = data[1 : 1 + n]
    for i in range(n):
        while 1 <= nums[i] <= n and nums[nums[i] - 1] != nums[i]:
            target = nums[i] - 1
            nums[i], nums[target] = nums[target], nums[i]
    for i in range(n):
        if nums[i] != i + 1:
            sys.stdout.write(f"{i + 1}\n")
            return
    sys.stdout.write(f"{n + 1}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0018', $sl$set-matrix-zeroes$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil || m <= 0 || n <= 0 {
		return
	}
	matrix := make([][]int, m)
	for i := range m {
		matrix[i] = make([]int, n)
		for j := range n {
			fmt.Fscan(in, &matrix[i][j])
		}
	}
	row0, col0 := false, false
	for j := range n {
		if matrix[0][j] == 0 {
			row0 = true
			break
		}
	}
	for i := range m {
		if matrix[i][0] == 0 {
			col0 = true
			break
		}
	}
	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			if matrix[i][j] == 0 {
				matrix[i][0] = 0
				matrix[0][j] = 0
			}
		}
	}
	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			if matrix[i][0] == 0 || matrix[0][j] == 0 {
				matrix[i][j] = 0
			}
		}
	}
	if row0 {
		for j := range n {
			matrix[0][j] = 0
		}
	}
	if col0 {
		for i := range m {
			matrix[i][0] = 0
		}
	}
	for i := range m {
		for j := range n {
			if j > 0 {
				out.WriteByte(' ')
			}
			fmt.Fprint(out, matrix[i][j])
		}
		out.WriteByte('\n')
	}
}
$go$),
    ('01H10000000000000000RP0018', $sl$set-matrix-zeroes$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    m, n = data[0], data[1]
    matrix = [data[2 + i * n : 2 + (i + 1) * n] for i in range(m)]
    row0 = any(matrix[0][j] == 0 for j in range(n))
    col0 = any(matrix[i][0] == 0 for i in range(m))
    for i in range(1, m):
        for j in range(1, n):
            if matrix[i][j] == 0:
                matrix[i][0] = 0
                matrix[0][j] = 0
    for i in range(1, m):
        for j in range(1, n):
            if matrix[i][0] == 0 or matrix[0][j] == 0:
                matrix[i][j] = 0
    if row0:
        for j in range(n):
            matrix[0][j] = 0
    if col0:
        for i in range(m):
            matrix[i][0] = 0
    sys.stdout.write("\n".join(" ".join(map(str, row)) for row in matrix) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0019', $sl$spiral-matrix$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil || m <= 0 || n <= 0 {
		return
	}
	matrix := make([][]int, m)
	for i := range m {
		matrix[i] = make([]int, n)
		for j := range n {
			fmt.Fscan(in, &matrix[i][j])
		}
	}
	res := make([]int, 0, m*n)
	top, bottom, left, right := 0, m-1, 0, n-1
	for top <= bottom && left <= right {
		for j := left; j <= right; j++ {
			res = append(res, matrix[top][j])
		}
		top++
		for i := top; i <= bottom; i++ {
			res = append(res, matrix[i][right])
		}
		right--
		if top <= bottom {
			for j := right; j >= left; j-- {
				res = append(res, matrix[bottom][j])
			}
			bottom--
		}
		if left <= right {
			for i := bottom; i >= top; i-- {
				res = append(res, matrix[i][left])
			}
			left++
		}
	}
	for i, v := range res {
		if i > 0 {
			out.WriteByte(' ')
		}
		fmt.Fprint(out, v)
	}
	out.WriteByte('\n')
}
$go$),
    ('01H10000000000000000RP0019', $sl$spiral-matrix$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    m, n = data[0], data[1]
    matrix = [data[2 + i * n : 2 + (i + 1) * n] for i in range(m)]
    top, bottom, left, right = 0, m - 1, 0, n - 1
    res = []
    while top <= bottom and left <= right:
        for j in range(left, right + 1):
            res.append(matrix[top][j])
        top += 1
        for i in range(top, bottom + 1):
            res.append(matrix[i][right])
        right -= 1
        if top <= bottom:
            for j in range(right, left - 1, -1):
                res.append(matrix[bottom][j])
            bottom -= 1
        if left <= right:
            for i in range(bottom, top - 1, -1):
                res.append(matrix[i][left])
            left += 1
    sys.stdout.write(" ".join(map(str, res)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0020', $sl$rotate-image$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil || n <= 0 {
		return
	}
	matrix := make([][]int, n)
	for i := range n {
		matrix[i] = make([]int, n)
		for j := range n {
			fmt.Fscan(in, &matrix[i][j])
		}
	}
	for i := range n {
		for j := i + 1; j < n; j++ {
			matrix[i][j], matrix[j][i] = matrix[j][i], matrix[i][j]
		}
	}
	for i := range n {
		for l, r := 0, n-1; l < r; l, r = l+1, r-1 {
			matrix[i][l], matrix[i][r] = matrix[i][r], matrix[i][l]
		}
	}
	for i := range n {
		for j := range n {
			if j > 0 {
				out.WriteByte(' ')
			}
			fmt.Fprint(out, matrix[i][j])
		}
		out.WriteByte('\n')
	}
}
$go$),
    ('01H10000000000000000RP0020', $sl$rotate-image$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    matrix = [data[1 + i * n : 1 + (i + 1) * n] for i in range(n)]
    for i in range(n):
        for j in range(i + 1, n):
            matrix[i][j], matrix[j][i] = matrix[j][i], matrix[i][j]
    for row in matrix:
        row.reverse()
    sys.stdout.write("\n".join(" ".join(map(str, row)) for row in matrix) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0021', $sl$search-a-2d-matrix-ii$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func searchMatrix(matrix [][]int, target int) bool {
	m := len(matrix)
	if m == 0 {
		return false
	}
	n := len(matrix[0])
	r, c := 0, n-1
	for r < m && c >= 0 {
		if matrix[r][c] == target {
			return true
		}
		if matrix[r][c] > target {
			c--
		} else {
			r++
		}
	}
	return false
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) < 3 {
		return
	}
	m, _ := strconv.Atoi(fields[0])
	n, _ := strconv.Atoi(fields[1])
	q, _ := strconv.Atoi(fields[2])
	idx := 3
	matrix := make([][]int, m)
	for i := 0; i < m; i++ {
		row := make([]int, n)
		for j := 0; j < n; j++ {
			row[j], _ = strconv.Atoi(fields[idx])
			idx++
		}
		matrix[i] = row
	}
	var out strings.Builder
	for k := 0; k < q; k++ {
		target, _ := strconv.Atoi(fields[idx+k])
		if k > 0 {
			out.WriteByte('\n')
		}
		if searchMatrix(matrix, target) {
			out.WriteString("YES")
		} else {
			out.WriteString("NO")
		}
	}
	fmt.Print(out.String())
}
$go$),
    ('01H10000000000000000RP0021', $sl$search-a-2d-matrix-ii$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    m, n, q = int(tokens[0]), int(tokens[1]), int(tokens[2])
    idx = 3
    matrix = []
    for _ in range(m):
        matrix.append([int(tokens[idx + j]) for j in range(n)])
        idx += n

    out = []
    for k in range(q):
        target = int(tokens[idx + k])
        r, c = 0, n - 1
        found = False
        while r < m and c >= 0:
            val = matrix[r][c]
            if val == target:
                found = True
                break
            if val > target:
                c -= 1
            else:
                r += 1
        out.append("YES" if found else "NO")
    sys.stdout.write("\n".join(out))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0022', $sl$intersection-of-two-linked-lists$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func buildSeg(vals []int, tail *ListNode) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	cur.Next = tail
	return dummy.Next
}

func getIntersectionNode(headA, headB *ListNode) *ListNode {
	pa, pb := headA, headB
	for pa != pb {
		if pa == nil {
			pa = headB
		} else {
			pa = pa.Next
		}
		if pb == nil {
			pb = headA
		} else {
			pb = pb.Next
		}
	}
	return pa
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) < 3 {
		return
	}
	lenA, _ := strconv.Atoi(fields[0])
	lenB, _ := strconv.Atoi(fields[1])
	lenC, _ := strconv.Atoi(fields[2])
	readInts := func(start, n int) []int {
		res := make([]int, n)
		for i := 0; i < n; i++ {
			res[i], _ = strconv.Atoi(fields[start+i])
		}
		return res
	}
	headC := buildSeg(readInts(3+lenA+lenB, lenC), nil)
	headA := buildSeg(readInts(3, lenA), headC)
	headB := buildSeg(readInts(3+lenA, lenB), headC)
	ans := getIntersectionNode(headA, headB)
	if ans == nil {
		fmt.Print("NONE")
	} else {
		fmt.Print(ans.Val)
	}
}
$go$),
    ('01H10000000000000000RP0022', $sl$intersection-of-two-linked-lists$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def build_seg(vals, tail=None):
    dummy = ListNode(0)
    cur = dummy
    for v in vals:
        cur.next = ListNode(v)
        cur = cur.next
    cur.next = tail
    return dummy.next


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    len_a, len_b, len_c = int(tokens[0]), int(tokens[1]), int(tokens[2])
    idx = 3
    vals_a = [int(tokens[idx + i]) for i in range(len_a)]
    idx += len_a
    vals_b = [int(tokens[idx + i]) for i in range(len_b)]
    idx += len_b
    vals_c = [int(tokens[idx + i]) for i in range(len_c)]

    head_c = build_seg(vals_c)
    head_a = build_seg(vals_a, head_c)
    head_b = build_seg(vals_b, head_c)

    pa, pb = head_a, head_b
    while pa is not pb:
        pa = head_b if pa is None else pa.next
        pb = head_a if pb is None else pb.next
    sys.stdout.write(str(pa.val) if pa is not None else "NONE")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0023', $sl$reverse-linked-list$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	cur := head
	for cur != nil {
		nxt := cur.Next
		cur.Next = prev
		prev = cur
		cur = nxt
	}
	return prev
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return
	}
	n, _ := strconv.Atoi(fields[0])
	if n == 0 {
		fmt.Print("EMPTY")
		return
	}
	dummy := &ListNode{}
	cur := dummy
	for i := 0; i < n; i++ {
		v, _ := strconv.Atoi(fields[1+i])
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	head := reverseList(dummy.Next)
	out := make([]string, 0, n)
	for p := head; p != nil; p = p.Next {
		out = append(out, strconv.Itoa(p.Val))
	}
	fmt.Print(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0023', $sl$reverse-linked-list$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    if n == 0:
        sys.stdout.write("EMPTY")
        return
    dummy = ListNode(0)
    cur = dummy
    for i in range(n):
        cur.next = ListNode(int(tokens[1 + i]))
        cur = cur.next

    prev = None
    cur = dummy.next
    while cur is not None:
        nxt = cur.next
        cur.next = prev
        prev = cur
        cur = nxt

    out = []
    cur = prev
    while cur is not None:
        out.append(str(cur.val))
        cur = cur.next
    sys.stdout.write(" ".join(out))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0024', $sl$palindrome-linked-list$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func isPalindrome(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return true
	}
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	var prev *ListNode
	cur := slow.Next
	for cur != nil {
		nxt := cur.Next
		cur.Next = prev
		prev = cur
		cur = nxt
	}
	p1, p2 := head, prev
	for p2 != nil {
		if p1.Val != p2.Val {
			return false
		}
		p1 = p1.Next
		p2 = p2.Next
	}
	return true
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return
	}
	n, _ := strconv.Atoi(fields[0])
	dummy := &ListNode{}
	cur := dummy
	for i := 0; i < n; i++ {
		v, _ := strconv.Atoi(fields[1+i])
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	if isPalindrome(dummy.Next) {
		fmt.Print("true")
	} else {
		fmt.Print("false")
	}
}
$go$),
    ('01H10000000000000000RP0024', $sl$palindrome-linked-list$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def is_palindrome(head) -> bool:
    if head is None or head.next is None:
        return True
    slow = fast = head
    while fast.next is not None and fast.next.next is not None:
        slow = slow.next
        fast = fast.next.next
    prev = None
    cur = slow.next
    while cur is not None:
        nxt = cur.next
        cur.next = prev
        prev = cur
        cur = nxt
    p1, p2 = head, prev
    while p2 is not None:
        if p1.val != p2.val:
            return False
        p1 = p1.next
        p2 = p2.next
    return True


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    dummy = ListNode(0)
    cur = dummy
    for i in range(n):
        cur.next = ListNode(int(tokens[1 + i]))
        cur = cur.next
    sys.stdout.write("true" if is_palindrome(dummy.next) else "false")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0025', $sl$linked-list-cycle$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func hasCycle(head *ListNode) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) < 2 {
		return
	}
	n, _ := strconv.Atoi(fields[0])
	pos, _ := strconv.Atoi(fields[1])
	if n == 0 {
		fmt.Print("false")
		return
	}
	nodes := make([]*ListNode, n)
	for i := 0; i < n; i++ {
		v, _ := strconv.Atoi(fields[2+i])
		nodes[i] = &ListNode{Val: v}
	}
	for i := 0; i < n-1; i++ {
		nodes[i].Next = nodes[i+1]
	}
	if pos >= 0 && pos < n {
		nodes[n-1].Next = nodes[pos]
	}
	if hasCycle(nodes[0]) {
		fmt.Print("true")
	} else {
		fmt.Print("false")
	}
}
$go$),
    ('01H10000000000000000RP0025', $sl$linked-list-cycle$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def has_cycle(head) -> bool:
    slow = fast = head
    while fast is not None and fast.next is not None:
        slow = slow.next
        fast = fast.next.next
        if slow is fast:
            return True
    return False


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n, pos = int(tokens[0]), int(tokens[1])
    if n == 0:
        sys.stdout.write("false")
        return
    nodes = [ListNode(int(tokens[2 + i])) for i in range(n)]
    for i in range(n - 1):
        nodes[i].next = nodes[i + 1]
    if 0 <= pos < n:
        nodes[-1].next = nodes[pos]
    sys.stdout.write("true" if has_cycle(nodes[0]) else "false")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0026', $sl$linked-list-cycle-ii$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func detectCycle(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			ptr := head
			for ptr != slow {
				ptr = ptr.Next
				slow = slow.Next
			}
			return ptr
		}
	}
	return nil
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) < 2 {
		return
	}
	n, _ := strconv.Atoi(fields[0])
	pos, _ := strconv.Atoi(fields[1])
	if n == 0 {
		fmt.Print("-1")
		return
	}
	nodes := make([]*ListNode, n)
	idxMap := make(map[*ListNode]int, n)
	for i := 0; i < n; i++ {
		v, _ := strconv.Atoi(fields[2+i])
		nodes[i] = &ListNode{Val: v}
		idxMap[nodes[i]] = i
	}
	for i := 0; i < n-1; i++ {
		nodes[i].Next = nodes[i+1]
	}
	if pos >= 0 && pos < n {
		nodes[n-1].Next = nodes[pos]
	}
	entry := detectCycle(nodes[0])
	if entry == nil {
		fmt.Print("-1")
	} else {
		fmt.Print(idxMap[entry])
	}
}
$go$),
    ('01H10000000000000000RP0026', $sl$linked-list-cycle-ii$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def detect_cycle(head):
    slow = fast = head
    while fast is not None and fast.next is not None:
        slow = slow.next
        fast = fast.next.next
        if slow is fast:
            ptr = head
            while ptr is not slow:
                ptr = ptr.next
                slow = slow.next
            return ptr
    return None


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n, pos = int(tokens[0]), int(tokens[1])
    if n == 0:
        sys.stdout.write("-1")
        return
    nodes = [ListNode(int(tokens[2 + i])) for i in range(n)]
    for i in range(n - 1):
        nodes[i].next = nodes[i + 1]
    if 0 <= pos < n:
        nodes[-1].next = nodes[pos]
    idx_map = {id(node): i for i, node in enumerate(nodes)}
    entry = detect_cycle(nodes[0])
    sys.stdout.write(str(idx_map[id(entry)]) if entry is not None else "-1")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0027', $sl$merge-two-sorted-lists$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func buildList(vals []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

func mergeTwoLists(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for l1 != nil && l2 != nil {
		if l1.Val <= l2.Val {
			tail.Next = l1
			l1 = l1.Next
		} else {
			tail.Next = l2
			l2 = l2.Next
		}
		tail = tail.Next
	}
	if l1 != nil {
		tail.Next = l1
	} else {
		tail.Next = l2
	}
	return dummy.Next
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return
	}
	n1, _ := strconv.Atoi(fields[0])
	vals1 := make([]int, n1)
	for i := 0; i < n1; i++ {
		vals1[i], _ = strconv.Atoi(fields[1+i])
	}
	n2, _ := strconv.Atoi(fields[1+n1])
	vals2 := make([]int, n2)
	for i := 0; i < n2; i++ {
		vals2[i], _ = strconv.Atoi(fields[2+n1+i])
	}
	head := mergeTwoLists(buildList(vals1), buildList(vals2))
	if head == nil {
		fmt.Print("EMPTY")
		return
	}
	out := make([]string, 0, n1+n2)
	for p := head; p != nil; p = p.Next {
		out = append(out, strconv.Itoa(p.Val))
	}
	fmt.Print(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0027', $sl$merge-two-sorted-lists$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def build_list(vals):
    dummy = ListNode(0)
    cur = dummy
    for v in vals:
        cur.next = ListNode(v)
        cur = cur.next
    return dummy.next


def merge_two_lists(l1, l2):
    dummy = ListNode(0)
    tail = dummy
    while l1 is not None and l2 is not None:
        if l1.val <= l2.val:
            tail.next = l1
            l1 = l1.next
        else:
            tail.next = l2
            l2 = l2.next
        tail = tail.next
    tail.next = l1 if l1 is not None else l2
    return dummy.next


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n1 = int(tokens[0])
    vals1 = [int(tokens[1 + i]) for i in range(n1)]
    n2 = int(tokens[1 + n1])
    vals2 = [int(tokens[2 + n1 + i]) for i in range(n2)]
    head = merge_two_lists(build_list(vals1), build_list(vals2))
    if head is None:
        sys.stdout.write("EMPTY")
        return
    out = []
    while head is not None:
        out.append(str(head.val))
        head = head.next
    sys.stdout.write(" ".join(out))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0028', $sl$add-two-numbers$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func buildList(vals []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

func addTwoNumbers(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	carry := 0
	for l1 != nil || l2 != nil || carry > 0 {
		sum := carry
		if l1 != nil {
			sum += l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			sum += l2.Val
			l2 = l2.Next
		}
		tail.Next = &ListNode{Val: sum % 10}
		tail = tail.Next
		carry = sum / 10
	}
	return dummy.Next
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return
	}
	n1, _ := strconv.Atoi(fields[0])
	vals1 := make([]int, n1)
	for i := 0; i < n1; i++ {
		vals1[i], _ = strconv.Atoi(fields[1+i])
	}
	n2, _ := strconv.Atoi(fields[1+n1])
	vals2 := make([]int, n2)
	for i := 0; i < n2; i++ {
		vals2[i], _ = strconv.Atoi(fields[2+n1+i])
	}
	head := addTwoNumbers(buildList(vals1), buildList(vals2))
	out := make([]string, 0)
	for p := head; p != nil; p = p.Next {
		out = append(out, strconv.Itoa(p.Val))
	}
	fmt.Print(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0028', $sl$add-two-numbers$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def build_list(vals):
    dummy = ListNode(0)
    cur = dummy
    for v in vals:
        cur.next = ListNode(v)
        cur = cur.next
    return dummy.next


def add_two_numbers(l1, l2):
    dummy = ListNode(0)
    tail = dummy
    carry = 0
    while l1 is not None or l2 is not None or carry:
        total = carry
        if l1 is not None:
            total += l1.val
            l1 = l1.next
        if l2 is not None:
            total += l2.val
            l2 = l2.next
        tail.next = ListNode(total % 10)
        tail = tail.next
        carry = total // 10
    return dummy.next


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n1 = int(tokens[0])
    vals1 = [int(tokens[1 + i]) for i in range(n1)]
    n2 = int(tokens[1 + n1])
    vals2 = [int(tokens[2 + n1 + i]) for i in range(n2)]
    head = add_two_numbers(build_list(vals1), build_list(vals2))
    out = []
    while head is not None:
        out.append(str(head.val))
        head = head.next
    sys.stdout.write(" ".join(out))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0029', $sl$remove-nth-node-from-end-of-list$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Next: head}
	fast, slow := dummy, dummy
	for i := 0; i <= n; i++ {
		fast = fast.Next
	}
	for fast != nil {
		fast = fast.Next
		slow = slow.Next
	}
	slow.Next = slow.Next.Next
	return dummy.Next
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) < 2 {
		return
	}
	length, _ := strconv.Atoi(fields[0])
	k, _ := strconv.Atoi(fields[1])
	dummy := &ListNode{}
	cur := dummy
	for i := 0; i < length; i++ {
		v, _ := strconv.Atoi(fields[2+i])
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	head := removeNthFromEnd(dummy.Next, k)
	if head == nil {
		fmt.Print("EMPTY")
		return
	}
	out := make([]string, 0, length)
	for p := head; p != nil; p = p.Next {
		out = append(out, strconv.Itoa(p.Val))
	}
	fmt.Print(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0029', $sl$remove-nth-node-from-end-of-list$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def remove_nth_from_end(head, n: int):
    dummy = ListNode(0, head)
    fast = slow = dummy
    for _ in range(n + 1):
        fast = fast.next
    while fast is not None:
        fast = fast.next
        slow = slow.next
    slow.next = slow.next.next
    return dummy.next


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    length, k = int(tokens[0]), int(tokens[1])
    dummy = ListNode(0)
    cur = dummy
    for i in range(length):
        cur.next = ListNode(int(tokens[2 + i]))
        cur = cur.next
    head = remove_nth_from_end(dummy.next, k)
    if head is None:
        sys.stdout.write("EMPTY")
        return
    out = []
    while head is not None:
        out.append(str(head.val))
        head = head.next
    sys.stdout.write(" ".join(out))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0030', $sl$swap-nodes-in-pairs$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func swapPairs(head *ListNode) *ListNode {
	dummy := &ListNode{Next: head}
	prev := dummy
	for prev.Next != nil && prev.Next.Next != nil {
		first := prev.Next
		second := first.Next
		first.Next = second.Next
		second.Next = first
		prev.Next = second
		prev = first
	}
	return dummy.Next
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return
	}
	n, _ := strconv.Atoi(fields[0])
	if n == 0 {
		fmt.Print("EMPTY")
		return
	}
	dummy := &ListNode{}
	cur := dummy
	for i := 0; i < n; i++ {
		v, _ := strconv.Atoi(fields[1+i])
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	head := swapPairs(dummy.Next)
	out := make([]string, 0, n)
	for p := head; p != nil; p = p.Next {
		out = append(out, strconv.Itoa(p.Val))
	}
	fmt.Print(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0030', $sl$swap-nodes-in-pairs$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def swap_pairs(head):
    dummy = ListNode(0, head)
    prev = dummy
    while prev.next is not None and prev.next.next is not None:
        first = prev.next
        second = first.next
        first.next = second.next
        second.next = first
        prev.next = second
        prev = first
    return dummy.next


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    if n == 0:
        sys.stdout.write("EMPTY")
        return
    dummy = ListNode(0)
    cur = dummy
    for i in range(n):
        cur.next = ListNode(int(tokens[1 + i]))
        cur = cur.next
    head = swap_pairs(dummy.next)
    out = []
    while head is not None:
        out.append(str(head.val))
        head = head.next
    sys.stdout.write(" ".join(out))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0031', $sl$reverse-nodes-in-k-group$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseKGroup(head *ListNode, k int) *ListNode {
	if head == nil || k <= 1 {
		return head
	}
	dummy := &ListNode{Next: head}
	groupPrev := dummy
	for {
		kth := groupPrev
		for i := 0; i < k && kth != nil; i++ {
			kth = kth.Next
		}
		if kth == nil {
			break
		}
		groupNext := kth.Next
		prev := groupNext
		cur := groupPrev.Next
		for cur != groupNext {
			nxt := cur.Next
			cur.Next = prev
			prev = cur
			cur = nxt
		}
		tail := groupPrev.Next
		groupPrev.Next = kth
		groupPrev = tail
	}
	return dummy.Next
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, k int
	if _, err := fmt.Fscan(in, &n, &k); err != nil {
		return
	}
	if n == 0 {
		fmt.Println("EMPTY")
		return
	}
	dummy := &ListNode{}
	cur := dummy
	for i := 0; i < n; i++ {
		var v int
		fmt.Fscan(in, &v)
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	head := reverseKGroup(dummy.Next, k)
	out := make([]string, 0, n)
	for head != nil {
		out = append(out, strconv.Itoa(head.Val))
		head = head.Next
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0031', $sl$reverse-nodes-in-k-group$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def reverse_k_group(head, k: int):
    if head is None or k <= 1:
        return head
    dummy = ListNode(0, head)
    group_prev = dummy
    while True:
        kth = group_prev
        for _ in range(k):
            kth = kth.next
            if kth is None:
                return dummy.next
        group_next = kth.next
        prev = group_next
        cur = group_prev.next
        while cur is not group_next:
            nxt = cur.next
            cur.next = prev
            prev = cur
            cur = nxt
        tail = group_prev.next
        group_prev.next = kth
        group_prev = tail


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    if len(tokens) < 2:
        return
    n = int(tokens[0])
    k = int(tokens[1])
    if n == 0:
        sys.stdout.write("EMPTY\n")
        return
    dummy = ListNode(0)
    cur = dummy
    for i in range(n):
        cur.next = ListNode(int(tokens[2 + i]))
        cur = cur.next
    head = reverse_k_group(dummy.next, k)
    out = []
    while head is not None:
        out.append(str(head.val))
        head = head.next
    sys.stdout.write(" ".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0032', $sl$copy-list-with-random-pointer$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

type Node struct {
	Val    int
	Next   *Node
	Random *Node
}

func copyRandomList(head *Node) *Node {
	if head == nil {
		return nil
	}
	for cur := head; cur != nil; {
		nxt := cur.Next
		cur.Next = &Node{Val: cur.Val, Next: nxt}
		cur = nxt
	}
	for cur := head; cur != nil; cur = cur.Next.Next {
		if cur.Random != nil {
			cur.Next.Random = cur.Random.Next
		}
	}
	copyHead := head.Next
	for cur := head; cur != nil; cur = cur.Next {
		cloned := cur.Next
		cur.Next = cloned.Next
		if cloned.Next != nil {
			cloned.Next = cloned.Next.Next
		}
	}
	return copyHead
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	if n == 0 {
		fmt.Fprintln(out, "EMPTY")
		return
	}
	nodes := make([]*Node, n)
	randIdxs := make([]int, n)
	for i := 0; i < n; i++ {
		var v, r int
		fmt.Fscan(in, &v, &r)
		nodes[i] = &Node{Val: v}
		randIdxs[i] = r
	}
	for i := 0; i < n; i++ {
		if i+1 < n {
			nodes[i].Next = nodes[i+1]
		}
		if randIdxs[i] != -1 {
			nodes[i].Random = nodes[randIdxs[i]]
		}
	}
	ans := copyRandomList(nodes[0])
	idxMap := make(map[*Node]int, n)
	copied := make([]*Node, 0, n)
	for cur := ans; cur != nil; cur = cur.Next {
		idxMap[cur] = len(copied)
		copied = append(copied, cur)
	}
	for _, nd := range copied {
		rIdx := -1
		if nd.Random != nil {
			rIdx = idxMap[nd.Random]
		}
		fmt.Fprintf(out, "%d %d\n", nd.Val, rIdx)
	}
}
$go$),
    ('01H10000000000000000RP0032', $sl$copy-list-with-random-pointer$sl$, 'optimal', 'python', $py$import sys


class Node:
    def __init__(self, val: int = 0, next=None, random=None):
        self.val = val
        self.next = next
        self.random = random


def copy_random_list(head):
    if head is None:
        return None
    cur = head
    while cur is not None:
        nxt = cur.next
        cur.next = Node(cur.val, nxt, None)
        cur = nxt
    cur = head
    while cur is not None:
        if cur.random is not None:
            cur.next.random = cur.random.next
        cur = cur.next.next
    copy_head = head.next
    cur = head
    while cur is not None:
        cloned = cur.next
        cur.next = cloned.next
        if cloned.next is not None:
            cloned.next = cloned.next.next
        cur = cur.next
    return copy_head


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    if n == 0:
        sys.stdout.write("EMPTY\n")
        return
    nodes = [Node(int(tokens[1 + 2 * i])) for i in range(n)]
    for i in range(n):
        if i + 1 < n:
            nodes[i].next = nodes[i + 1]
        r = int(tokens[2 + 2 * i])
        if r != -1:
            nodes[i].random = nodes[r]
    ans = copy_random_list(nodes[0])
    copied = []
    idx_map = {}
    cur = ans
    while cur is not None:
        idx_map[id(cur)] = len(copied)
        copied.append(cur)
        cur = cur.next
    out = []
    for nd in copied:
        r_idx = -1 if nd.random is None else idx_map[id(nd.random)]
        out.append(f"{nd.val} {r_idx}")
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0033', $sl$sort-list$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeTwo(l1, l2 *ListNode) (*ListNode, *ListNode) {
	dummy := &ListNode{}
	tail := dummy
	for l1 != nil && l2 != nil {
		if l1.Val <= l2.Val {
			tail.Next = l1
			l1 = l1.Next
		} else {
			tail.Next = l2
			l2 = l2.Next
		}
		tail = tail.Next
	}
	if l1 != nil {
		tail.Next = l1
	} else {
		tail.Next = l2
	}
	for tail.Next != nil {
		tail = tail.Next
	}
	return dummy.Next, tail
}

func splitAt(head *ListNode, step int) *ListNode {
	for i := 1; i < step && head != nil; i++ {
		head = head.Next
	}
	if head == nil {
		return nil
	}
	rest := head.Next
	head.Next = nil
	return rest
}

func sortList(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	n := 0
	for cur := head; cur != nil; cur = cur.Next {
		n++
	}
	dummy := &ListNode{Next: head}
	for step := 1; step < n; step <<= 1 {
		prev := dummy
		cur := dummy.Next
		for cur != nil {
			left := cur
			right := splitAt(left, step)
			cur = splitAt(right, step)
			mHead, mTail := mergeTwo(left, right)
			prev.Next = mHead
			prev = mTail
		}
	}
	return dummy.Next
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	if n == 0 {
		fmt.Println("EMPTY")
		return
	}
	dummy := &ListNode{}
	cur := dummy
	for i := 0; i < n; i++ {
		var v int
		fmt.Fscan(in, &v)
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	head := sortList(dummy.Next)
	out := make([]string, 0, n)
	for head != nil {
		out = append(out, strconv.Itoa(head.Val))
		head = head.Next
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0033', $sl$sort-list$sl$, 'optimal', 'python', $py$import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def merge_two(l1, l2):
    dummy = ListNode(0)
    tail = dummy
    while l1 is not None and l2 is not None:
        if l1.val <= l2.val:
            tail.next = l1
            l1 = l1.next
        else:
            tail.next = l2
            l2 = l2.next
        tail = tail.next
    tail.next = l1 if l1 is not None else l2
    return dummy.next


def split_at(head, step: int):
    for _ in range(step - 1):
        if head is None:
            break
        head = head.next
    if head is None:
        return None
    rest = head.next
    head.next = None
    return rest


def sort_list(head):
    if head is None or head.next is None:
        return head
    n = 0
    cur = head
    while cur is not None:
        n += 1
        cur = cur.next
    dummy = ListNode(0, head)
    step = 1
    while step < n:
        prev = dummy
        cur = dummy.next
        while cur is not None:
            left = cur
            right = split_at(left, step)
            cur = split_at(right, step)
            merged = merge_two(left, right)
            prev.next = merged
            while prev.next is not None:
                prev = prev.next
        step <<= 1
    return dummy.next


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    if n == 0:
        sys.stdout.write("EMPTY\n")
        return
    dummy = ListNode(0)
    cur = dummy
    for i in range(n):
        cur.next = ListNode(int(tokens[1 + i]))
        cur = cur.next
    head = sort_list(dummy.next)
    out = []
    while head is not None:
        out.append(str(head.val))
        head = head.next
    sys.stdout.write(" ".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0034', $sl$merge-k-sorted-lists$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeTwoLists(a, b *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for a != nil && b != nil {
		if a.Val <= b.Val {
			tail.Next = a
			a = a.Next
		} else {
			tail.Next = b
			b = b.Next
		}
		tail = tail.Next
	}
	if a != nil {
		tail.Next = a
	} else {
		tail.Next = b
	}
	return dummy.Next
}

func mergeKLists(lists []*ListNode) *ListNode {
	n := len(lists)
	if n == 0 {
		return nil
	}
	for interval := 1; interval < n; interval <<= 1 {
		for i := 0; i+interval < n; i += interval << 1 {
			lists[i] = mergeTwoLists(lists[i], lists[i+interval])
		}
	}
	return lists[0]
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var k int
	if _, err := fmt.Fscan(in, &k); err != nil {
		return
	}
	lists := make([]*ListNode, k)
	for i := 0; i < k; i++ {
		var sz int
		fmt.Fscan(in, &sz)
		dummy := &ListNode{}
		cur := dummy
		for j := 0; j < sz; j++ {
			var v int
			fmt.Fscan(in, &v)
			cur.Next = &ListNode{Val: v}
			cur = cur.Next
		}
		lists[i] = dummy.Next
	}
	head := mergeKLists(lists)
	if head == nil {
		fmt.Println("EMPTY")
		return
	}
	out := []string{}
	for head != nil {
		out = append(out, strconv.Itoa(head.Val))
		head = head.Next
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0034', $sl$merge-k-sorted-lists$sl$, 'optimal', 'python', $py$import heapq
import sys


class ListNode:
    def __init__(self, val: int = 0, next=None):
        self.val = val
        self.next = next


def merge_k_lists(lists):
    heap = []
    for idx, node in enumerate(lists):
        if node is not None:
            heapq.heappush(heap, (node.val, idx, node))
    dummy = ListNode(0)
    tail = dummy
    while heap:
        _, idx, node = heapq.heappop(heap)
        tail.next = node
        tail = tail.next
        if node.next is not None:
            heapq.heappush(heap, (node.next.val, idx, node.next))
    return dummy.next


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    if not tokens:
        return
    k = int(tokens[0])
    idx = 1
    lists = []
    for _ in range(k):
        sz = int(tokens[idx])
        idx += 1
        dummy = ListNode(0)
        cur = dummy
        for j in range(sz):
            cur.next = ListNode(int(tokens[idx + j]))
            cur = cur.next
        idx += sz
        lists.append(dummy.next)
    head = merge_k_lists(lists)
    if head is None:
        sys.stdout.write("EMPTY\n")
        return
    out = []
    while head is not None:
        out.append(str(head.val))
        head = head.next
    sys.stdout.write(" ".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0035', $sl$lru-cache$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

type lruNode struct {
	key, val   int
	prev, next *lruNode
}

type LRUCache struct {
	cap        int
	m          map[int]*lruNode
	head, tail *lruNode
}

func Constructor(capacity int) LRUCache {
	h := &lruNode{}
	t := &lruNode{}
	h.next = t
	t.prev = h
	return LRUCache{
		cap:  capacity,
		m:    make(map[int]*lruNode, capacity),
		head: h,
		tail: t,
	}
}

func (c *LRUCache) remove(node *lruNode) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (c *LRUCache) insertFront(node *lruNode) {
	nxt := c.head.next
	node.prev = c.head
	node.next = nxt
	c.head.next = node
	nxt.prev = node
}

func (c *LRUCache) Get(key int) int {
	node, ok := c.m[key]
	if !ok {
		return -1
	}
	c.remove(node)
	c.insertFront(node)
	return node.val
}

func (c *LRUCache) Put(key int, value int) {
	if node, ok := c.m[key]; ok {
		node.val = value
		c.remove(node)
		c.insertFront(node)
		return
	}
	if len(c.m) == c.cap {
		lru := c.tail.prev
		c.remove(lru)
		delete(c.m, lru.key)
	}
	node := &lruNode{key: key, val: value}
	c.m[key] = node
	c.insertFront(node)
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var capVal, q int
	if _, err := fmt.Fscan(in, &capVal, &q); err != nil {
		return
	}
	cache := Constructor(capVal)
	hasGet := false
	for i := 0; i < q; i++ {
		var op string
		fmt.Fscan(in, &op)
		if op == "GET" {
			var k int
			fmt.Fscan(in, &k)
			fmt.Fprintln(out, cache.Get(k))
			hasGet = true
		} else {
			var k, v int
			fmt.Fscan(in, &k, &v)
			cache.Put(k, v)
		}
	}
	if !hasGet {
		fmt.Fprintln(out, "EMPTY")
	}
}
$go$),
    ('01H10000000000000000RP0035', $sl$lru-cache$sl$, 'optimal', 'python', $py$import sys


class _Node:
    __slots__ = ("key", "val", "prev", "next")

    def __init__(self, key: int = 0, val: int = 0):
        self.key = key
        self.val = val
        self.prev = None
        self.next = None


class LRUCache:
    def __init__(self, capacity: int):
        self.cap = capacity
        self.map = {}
        self.head = _Node()
        self.tail = _Node()
        self.head.next = self.tail
        self.tail.prev = self.head

    def _remove(self, node: _Node) -> None:
        node.prev.next = node.next
        node.next.prev = node.prev

    def _insert_front(self, node: _Node) -> None:
        nxt = self.head.next
        node.prev = self.head
        node.next = nxt
        self.head.next = node
        nxt.prev = node

    def get(self, key: int) -> int:
        node = self.map.get(key)
        if node is None:
            return -1
        self._remove(node)
        self._insert_front(node)
        return node.val

    def put(self, key: int, value: int) -> None:
        node = self.map.get(key)
        if node is not None:
            node.val = value
            self._remove(node)
            self._insert_front(node)
            return
        if len(self.map) == self.cap:
            lru = self.tail.prev
            self._remove(lru)
            del self.map[lru.key]
        node = _Node(key, value)
        self.map[key] = node
        self._insert_front(node)


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    if len(tokens) < 2:
        return
    cap = int(tokens[0])
    q = int(tokens[1])
    cache = LRUCache(cap)
    idx = 2
    out = []
    for _ in range(q):
        op = tokens[idx]
        idx += 1
        if op == b"GET":
            k = int(tokens[idx])
            idx += 1
            out.append(str(cache.get(k)))
        else:
            k = int(tokens[idx])
            v = int(tokens[idx + 1])
            idx += 2
            cache.put(k, v)
    if not out:
        sys.stdout.write("EMPTY\n")
    else:
        sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0036', $sl$binary-tree-inorder-traversal$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	if m == 0 {
		fmt.Println("EMPTY")
		return
	}
	tokens := make([]string, m)
	for i := 0; i < m; i++ {
		fmt.Fscan(in, &tokens[i])
	}
	if tokens[0] == "null" {
		fmt.Println("EMPTY")
		return
	}
	rv, _ := strconv.Atoi(tokens[0])
	root := &TreeNode{Val: rv}
	q := []*TreeNode{root}
	i := 1
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Left = &TreeNode{Val: v}
				q = append(q, node.Left)
			}
			i++
		}
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Right = &TreeNode{Val: v}
				q = append(q, node.Right)
			}
			i++
		}
	}
	res := []string{}
	stack := []*TreeNode{}
	cur := root
	for cur != nil || len(stack) > 0 {
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.Left
		}
		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		res = append(res, strconv.Itoa(cur.Val))
		cur = cur.Right
	}
	fmt.Println(strings.Join(res, " "))
}
$go$),
    ('01H10000000000000000RP0036', $sl$binary-tree-inorder-traversal$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens:
        return None
    m = int(tokens[0])
    if m == 0 or tokens[1] == b"null":
        return None
    root = TreeNode(int(tokens[1]))
    q = deque([root])
    i = 2
    end = 1 + m
    while q and i < end:
        node = q.popleft()
        if i < end:
            if tokens[i] != b"null":
                node.left = TreeNode(int(tokens[i]))
                q.append(node.left)
            i += 1
        if i < end:
            if tokens[i] != b"null":
                node.right = TreeNode(int(tokens[i]))
                q.append(node.right)
            i += 1
    return root


def inorder(root):
    res = []
    stack = []
    cur = root
    while cur is not None or stack:
        while cur is not None:
            stack.append(cur)
            cur = cur.left
        cur = stack.pop()
        res.append(str(cur.val))
        cur = cur.right
    return res


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    root = build_tree(tokens)
    res = inorder(root)
    if not res:
        sys.stdout.write("EMPTY\n")
    else:
        sys.stdout.write(" ".join(res) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0037', $sl$maximum-depth-of-binary-tree$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	q := []*TreeNode{root}
	depth := 0
	for len(q) > 0 {
		depth++
		sz := len(q)
		for i := 0; i < sz; i++ {
			node := q[i]
			if node.Left != nil {
				q = append(q, node.Left)
			}
			if node.Right != nil {
				q = append(q, node.Right)
			}
		}
		q = q[sz:]
	}
	return depth
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	if m == 0 {
		fmt.Println(0)
		return
	}
	tokens := make([]string, m)
	for i := 0; i < m; i++ {
		fmt.Fscan(in, &tokens[i])
	}
	if tokens[0] == "null" {
		fmt.Println(0)
		return
	}
	rv, _ := strconv.Atoi(tokens[0])
	root := &TreeNode{Val: rv}
	q := []*TreeNode{root}
	i := 1
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Left = &TreeNode{Val: v}
				q = append(q, node.Left)
			}
			i++
		}
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Right = &TreeNode{Val: v}
				q = append(q, node.Right)
			}
			i++
		}
	}
	fmt.Println(maxDepth(root))
}
$go$),
    ('01H10000000000000000RP0037', $sl$maximum-depth-of-binary-tree$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens:
        return None
    m = int(tokens[0])
    if m == 0 or tokens[1] == b"null":
        return None
    root = TreeNode(int(tokens[1]))
    q = deque([root])
    i = 2
    end = 1 + m
    while q and i < end:
        node = q.popleft()
        if i < end:
            if tokens[i] != b"null":
                node.left = TreeNode(int(tokens[i]))
                q.append(node.left)
            i += 1
        if i < end:
            if tokens[i] != b"null":
                node.right = TreeNode(int(tokens[i]))
                q.append(node.right)
            i += 1
    return root


def max_depth(root) -> int:
    if root is None:
        return 0
    q = deque([root])
    depth = 0
    while q:
        depth += 1
        for _ in range(len(q)):
            node = q.popleft()
            if node.left is not None:
                q.append(node.left)
            if node.right is not None:
                q.append(node.right)
    return depth


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    root = build_tree(tokens)
    sys.stdout.write(f"{max_depth(root)}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0038', $sl$invert-binary-tree$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func invertTree(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	q := []*TreeNode{root}
	for len(q) > 0 {
		node := q[0]
		q = q[1:]
		node.Left, node.Right = node.Right, node.Left
		if node.Left != nil {
			q = append(q, node.Left)
		}
		if node.Right != nil {
			q = append(q, node.Right)
		}
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	if m == 0 {
		fmt.Println("EMPTY")
		return
	}
	tokens := make([]string, m)
	for i := 0; i < m; i++ {
		fmt.Fscan(in, &tokens[i])
	}
	if tokens[0] == "null" {
		fmt.Println("EMPTY")
		return
	}
	rv, _ := strconv.Atoi(tokens[0])
	root := &TreeNode{Val: rv}
	q := []*TreeNode{root}
	i := 1
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Left = &TreeNode{Val: v}
				q = append(q, node.Left)
			}
			i++
		}
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Right = &TreeNode{Val: v}
				q = append(q, node.Right)
			}
			i++
		}
	}
	root = invertTree(root)

	pre := []string{}
	st := []*TreeNode{root}
	for len(st) > 0 {
		nd := st[len(st)-1]
		st = st[:len(st)-1]
		pre = append(pre, strconv.Itoa(nd.Val))
		if nd.Right != nil {
			st = append(st, nd.Right)
		}
		if nd.Left != nil {
			st = append(st, nd.Left)
		}
	}

	ino := []string{}
	st = st[:0]
	cur := root
	for cur != nil || len(st) > 0 {
		for cur != nil {
			st = append(st, cur)
			cur = cur.Left
		}
		cur = st[len(st)-1]
		st = st[:len(st)-1]
		ino = append(ino, strconv.Itoa(cur.Val))
		cur = cur.Right
	}

	fmt.Println(strings.Join(pre, " "))
	fmt.Println(strings.Join(ino, " "))
}
$go$),
    ('01H10000000000000000RP0038', $sl$invert-binary-tree$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens:
        return None
    m = int(tokens[0])
    if m == 0 or tokens[1] == b"null":
        return None
    root = TreeNode(int(tokens[1]))
    q = deque([root])
    i = 2
    end = 1 + m
    while q and i < end:
        node = q.popleft()
        if i < end:
            if tokens[i] != b"null":
                node.left = TreeNode(int(tokens[i]))
                q.append(node.left)
            i += 1
        if i < end:
            if tokens[i] != b"null":
                node.right = TreeNode(int(tokens[i]))
                q.append(node.right)
            i += 1
    return root


def invert_tree(root):
    if root is None:
        return None
    q = deque([root])
    while q:
        node = q.popleft()
        node.left, node.right = node.right, node.left
        if node.left is not None:
            q.append(node.left)
        if node.right is not None:
            q.append(node.right)
    return root


def preorder(root):
    res = []
    stack = [root]
    while stack:
        node = stack.pop()
        res.append(str(node.val))
        if node.right is not None:
            stack.append(node.right)
        if node.left is not None:
            stack.append(node.left)
    return res


def inorder(root):
    res = []
    stack = []
    cur = root
    while cur is not None or stack:
        while cur is not None:
            stack.append(cur)
            cur = cur.left
        cur = stack.pop()
        res.append(str(cur.val))
        cur = cur.right
    return res


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    root = build_tree(tokens)
    if root is None:
        sys.stdout.write("EMPTY\n")
        return
    root = invert_tree(root)
    sys.stdout.write(" ".join(preorder(root)) + "\n" + " ".join(inorder(root)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0039', $sl$symmetric-tree$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func isSymmetric(root *TreeNode) bool {
	if root == nil {
		return true
	}
	type pair struct {
		a, b *TreeNode
	}
	q := []pair{{root.Left, root.Right}}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		if cur.a == nil && cur.b == nil {
			continue
		}
		if cur.a == nil || cur.b == nil || cur.a.Val != cur.b.Val {
			return false
		}
		q = append(q, pair{cur.a.Left, cur.b.Right}, pair{cur.a.Right, cur.b.Left})
	}
	return true
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	if m == 0 {
		fmt.Println("true")
		return
	}
	tokens := make([]string, m)
	for i := 0; i < m; i++ {
		fmt.Fscan(in, &tokens[i])
	}
	if tokens[0] == "null" {
		fmt.Println("true")
		return
	}
	rv, _ := strconv.Atoi(tokens[0])
	root := &TreeNode{Val: rv}
	q := []*TreeNode{root}
	i := 1
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Left = &TreeNode{Val: v}
				q = append(q, node.Left)
			}
			i++
		}
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Right = &TreeNode{Val: v}
				q = append(q, node.Right)
			}
			i++
		}
	}
	if isSymmetric(root) {
		fmt.Println("true")
	} else {
		fmt.Println("false")
	}
}
$go$),
    ('01H10000000000000000RP0039', $sl$symmetric-tree$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens:
        return None
    m = int(tokens[0])
    if m == 0 or tokens[1] == b"null":
        return None
    root = TreeNode(int(tokens[1]))
    q = deque([root])
    i = 2
    end = 1 + m
    while q and i < end:
        node = q.popleft()
        if i < end:
            if tokens[i] != b"null":
                node.left = TreeNode(int(tokens[i]))
                q.append(node.left)
            i += 1
        if i < end:
            if tokens[i] != b"null":
                node.right = TreeNode(int(tokens[i]))
                q.append(node.right)
            i += 1
    return root


def is_symmetric(root) -> bool:
    if root is None:
        return True
    q = deque([(root.left, root.right)])
    while q:
        a, b = q.popleft()
        if a is None and b is None:
            continue
        if a is None or b is None or a.val != b.val:
            return False
        q.append((a.left, b.right))
        q.append((a.right, b.left))
    return True


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    root = build_tree(tokens)
    sys.stdout.write("true\n" if is_symmetric(root) else "false\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0040', $sl$diameter-of-binary-tree$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func diameterOfBinaryTree(root *TreeNode) int {
	if root == nil {
		return 0
	}
	type frame struct {
		node    *TreeNode
		visited bool
	}
	best := 0
	height := make(map[*TreeNode]int)
	stack := []frame{{root, false}}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur.node == nil {
			continue
		}
		if cur.visited {
			lh := height[cur.node.Left]
			rh := height[cur.node.Right]
			if lh+rh > best {
				best = lh + rh
			}
			if lh > rh {
				height[cur.node] = lh + 1
			} else {
				height[cur.node] = rh + 1
			}
		} else {
			stack = append(stack, frame{cur.node, true}, frame{cur.node.Right, false}, frame{cur.node.Left, false})
		}
	}
	return best
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	if m == 0 {
		fmt.Println(0)
		return
	}
	tokens := make([]string, m)
	for i := 0; i < m; i++ {
		fmt.Fscan(in, &tokens[i])
	}
	if tokens[0] == "null" {
		fmt.Println(0)
		return
	}
	rv, _ := strconv.Atoi(tokens[0])
	root := &TreeNode{Val: rv}
	q := []*TreeNode{root}
	i := 1
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Left = &TreeNode{Val: v}
				q = append(q, node.Left)
			}
			i++
		}
		if i < m {
			if tokens[i] != "null" {
				v, _ := strconv.Atoi(tokens[i])
				node.Right = &TreeNode{Val: v}
				q = append(q, node.Right)
			}
			i++
		}
	}
	fmt.Println(diameterOfBinaryTree(root))
}
$go$),
    ('01H10000000000000000RP0040', $sl$diameter-of-binary-tree$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens:
        return None
    m = int(tokens[0])
    if m == 0 or tokens[1] == b"null":
        return None
    root = TreeNode(int(tokens[1]))
    q = deque([root])
    i = 2
    end = 1 + m
    while q and i < end:
        node = q.popleft()
        if i < end:
            if tokens[i] != b"null":
                node.left = TreeNode(int(tokens[i]))
                q.append(node.left)
            i += 1
        if i < end:
            if tokens[i] != b"null":
                node.right = TreeNode(int(tokens[i]))
                q.append(node.right)
            i += 1
    return root


def diameter_of_binary_tree(root) -> int:
    if root is None:
        return 0
    best = 0
    height = {}
    stack = [(root, False)]
    while stack:
        node, visited = stack.pop()
        if node is None:
            continue
        if visited:
            lh = height.get(id(node.left), 0)
            rh = height.get(id(node.right), 0)
            if lh + rh > best:
                best = lh + rh
            height[id(node)] = 1 + (lh if lh > rh else rh)
        else:
            stack.append((node, True))
            stack.append((node.right, False))
            stack.append((node.left, False))
    return best


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    root = build_tree(tokens)
    sys.stdout.write(f"{diameter_of_binary_tree(root)}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0041', $sl$binary-tree-level-order-traversal$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(tokens []string) *TreeNode {
	if len(tokens) == 0 || tokens[0] == "null" {
		return nil
	}
	v0, _ := strconv.ParseInt(tokens[0], 10, 64)
	root := &TreeNode{Val: v0}
	q := []*TreeNode{root}
	i := 1
	m := len(tokens)
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Left = &TreeNode{Val: v}
			q = append(q, node.Left)
		}
		i++
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Right = &TreeNode{Val: v}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	tokens := make([]string, m)
	for i := range m {
		fmt.Fscan(in, &tokens[i])
	}
	root := buildTree(tokens)
	if root == nil {
		fmt.Fprintln(out, "EMPTY")
		return
	}
	q := []*TreeNode{root}
	for len(q) > 0 {
		sz := len(q)
		parts := make([]string, 0, sz)
		for range sz {
			node := q[0]
			q = q[1:]
			parts = append(parts, strconv.FormatInt(node.Val, 10))
			if node.Left != nil {
				q = append(q, node.Left)
			}
			if node.Right != nil {
				q = append(q, node.Right)
			}
		}
		fmt.Fprintln(out, strings.Join(parts, " "))
	}
}
$go$),
    ('01H10000000000000000RP0041', $sl$binary-tree-level-order-traversal$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens or tokens[0] == "null":
        return None
    root = TreeNode(int(tokens[0]))
    q = deque([root])
    i = 1
    m = len(tokens)
    while q and i < m:
        node = q.popleft()
        if i < m and tokens[i] != "null":
            node.left = TreeNode(int(tokens[i]))
            q.append(node.left)
        i += 1
        if i < m and tokens[i] != "null":
            node.right = TreeNode(int(tokens[i]))
            q.append(node.right)
        i += 1
    return root


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    m = int(tokens[0])
    root = build_tree(tokens[1 : 1 + m])
    if root is None:
        sys.stdout.write("EMPTY\n")
        return
    q = deque([root])
    lines = []
    while q:
        sz = len(q)
        level = []
        for _ in range(sz):
            node = q.popleft()
            level.append(str(node.val))
            if node.left is not None:
                q.append(node.left)
            if node.right is not None:
                q.append(node.right)
        lines.append(" ".join(level))
    sys.stdout.write("\n".join(lines) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0042', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int64, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	if n == 0 {
		fmt.Fprintln(out, "EMPTY")
		return
	}
	type seg struct{ l, r int }
	stack := []seg{{0, n - 1}}
	res := make([]string, 0, n)
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur.l > cur.r {
			continue
		}
		mid := cur.l + (cur.r-cur.l)/2
		res = append(res, strconv.FormatInt(nums[mid], 10))
		stack = append(stack, seg{mid + 1, cur.r})
		stack = append(stack, seg{cur.l, mid - 1})
	}
	fmt.Fprintln(out, strings.Join(res, " "))
}
$go$),
    ('01H10000000000000000RP0042', $sl$convert-sorted-array-to-binary-search-tree$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    nums = [int(tokens[1 + i]) for i in range(n)]
    if n == 0:
        sys.stdout.write("EMPTY\n")
        return
    out = []
    stack = [(0, n - 1)]
    while stack:
        l, r = stack.pop()
        if l > r:
            continue
        mid = (l + r) // 2
        out.append(str(nums[mid]))
        stack.append((mid + 1, r))
        stack.append((l, mid - 1))
    sys.stdout.write(" ".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0043', $sl$validate-binary-search-tree$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(tokens []string) *TreeNode {
	if len(tokens) == 0 || tokens[0] == "null" {
		return nil
	}
	v0, _ := strconv.ParseInt(tokens[0], 10, 64)
	root := &TreeNode{Val: v0}
	q := []*TreeNode{root}
	i := 1
	m := len(tokens)
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Left = &TreeNode{Val: v}
			q = append(q, node.Left)
		}
		i++
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Right = &TreeNode{Val: v}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	tokens := make([]string, m)
	for i := range m {
		fmt.Fscan(in, &tokens[i])
	}
	root := buildTree(tokens)
	stack := []*TreeNode{}
	cur := root
	var prev *int64
	for len(stack) > 0 || cur != nil {
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.Left
		}
		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if prev != nil && cur.Val <= *prev {
			fmt.Fprintln(out, "false")
			return
		}
		v := cur.Val
		prev = &v
		cur = cur.Right
	}
	fmt.Fprintln(out, "true")
}
$go$),
    ('01H10000000000000000RP0043', $sl$validate-binary-search-tree$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens or tokens[0] == "null":
        return None
    root = TreeNode(int(tokens[0]))
    q = deque([root])
    i = 1
    m = len(tokens)
    while q and i < m:
        node = q.popleft()
        if i < m and tokens[i] != "null":
            node.left = TreeNode(int(tokens[i]))
            q.append(node.left)
        i += 1
        if i < m and tokens[i] != "null":
            node.right = TreeNode(int(tokens[i]))
            q.append(node.right)
        i += 1
    return root


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    m = int(tokens[0])
    root = build_tree(tokens[1 : 1 + m])
    stack = []
    cur = root
    prev = None
    while stack or cur is not None:
        while cur is not None:
            stack.append(cur)
            cur = cur.left
        cur = stack.pop()
        if prev is not None and cur.val <= prev:
            sys.stdout.write("false\n")
            return
        prev = cur.val
        cur = cur.right
    sys.stdout.write("true\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0044', $sl$kth-smallest-element-in-a-bst$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(tokens []string) *TreeNode {
	if len(tokens) == 0 || tokens[0] == "null" {
		return nil
	}
	v0, _ := strconv.ParseInt(tokens[0], 10, 64)
	root := &TreeNode{Val: v0}
	q := []*TreeNode{root}
	i := 1
	m := len(tokens)
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Left = &TreeNode{Val: v}
			q = append(q, node.Left)
		}
		i++
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Right = &TreeNode{Val: v}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	tokens := make([]string, m)
	for i := range m {
		fmt.Fscan(in, &tokens[i])
	}
	var k int
	fmt.Fscan(in, &k)
	root := buildTree(tokens)
	stack := []*TreeNode{}
	cur := root
	for len(stack) > 0 || cur != nil {
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.Left
		}
		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		k--
		if k == 0 {
			fmt.Fprintln(out, cur.Val)
			return
		}
		cur = cur.Right
	}
}
$go$),
    ('01H10000000000000000RP0044', $sl$kth-smallest-element-in-a-bst$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens or tokens[0] == "null":
        return None
    root = TreeNode(int(tokens[0]))
    q = deque([root])
    i = 1
    m = len(tokens)
    while q and i < m:
        node = q.popleft()
        if i < m and tokens[i] != "null":
            node.left = TreeNode(int(tokens[i]))
            q.append(node.left)
        i += 1
        if i < m and tokens[i] != "null":
            node.right = TreeNode(int(tokens[i]))
            q.append(node.right)
        i += 1
    return root


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    m = int(tokens[0])
    root = build_tree(tokens[1 : 1 + m])
    k = int(tokens[1 + m])
    stack = []
    cur = root
    while stack or cur is not None:
        while cur is not None:
            stack.append(cur)
            cur = cur.left
        cur = stack.pop()
        k -= 1
        if k == 0:
            sys.stdout.write(f"{cur.val}\n")
            return
        cur = cur.right


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0045', $sl$binary-tree-right-side-view$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(tokens []string) *TreeNode {
	if len(tokens) == 0 || tokens[0] == "null" {
		return nil
	}
	v0, _ := strconv.ParseInt(tokens[0], 10, 64)
	root := &TreeNode{Val: v0}
	q := []*TreeNode{root}
	i := 1
	m := len(tokens)
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Left = &TreeNode{Val: v}
			q = append(q, node.Left)
		}
		i++
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Right = &TreeNode{Val: v}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	tokens := make([]string, m)
	for i := range m {
		fmt.Fscan(in, &tokens[i])
	}
	root := buildTree(tokens)
	if root == nil {
		fmt.Fprintln(out, "EMPTY")
		return
	}
	q := []*TreeNode{root}
	var ans []string
	for len(q) > 0 {
		sz := len(q)
		for i := range sz {
			node := q[0]
			q = q[1:]
			if i == sz-1 {
				ans = append(ans, strconv.FormatInt(node.Val, 10))
			}
			if node.Left != nil {
				q = append(q, node.Left)
			}
			if node.Right != nil {
				q = append(q, node.Right)
			}
		}
	}
	fmt.Fprintln(out, strings.Join(ans, " "))
}
$go$),
    ('01H10000000000000000RP0045', $sl$binary-tree-right-side-view$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens or tokens[0] == "null":
        return None
    root = TreeNode(int(tokens[0]))
    q = deque([root])
    i = 1
    m = len(tokens)
    while q and i < m:
        node = q.popleft()
        if i < m and tokens[i] != "null":
            node.left = TreeNode(int(tokens[i]))
            q.append(node.left)
        i += 1
        if i < m and tokens[i] != "null":
            node.right = TreeNode(int(tokens[i]))
            q.append(node.right)
        i += 1
    return root


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    m = int(tokens[0])
    root = build_tree(tokens[1 : 1 + m])
    if root is None:
        sys.stdout.write("EMPTY\n")
        return
    q = deque([root])
    ans = []
    while q:
        sz = len(q)
        for i in range(sz):
            node = q.popleft()
            if i == sz - 1:
                ans.append(str(node.val))
            if node.left is not None:
                q.append(node.left)
            if node.right is not None:
                q.append(node.right)
    sys.stdout.write(" ".join(ans) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0046', $sl$flatten-binary-tree-to-linked-list$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(tokens []string) *TreeNode {
	if len(tokens) == 0 || tokens[0] == "null" {
		return nil
	}
	v0, _ := strconv.ParseInt(tokens[0], 10, 64)
	root := &TreeNode{Val: v0}
	q := []*TreeNode{root}
	i := 1
	m := len(tokens)
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Left = &TreeNode{Val: v}
			q = append(q, node.Left)
		}
		i++
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Right = &TreeNode{Val: v}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	tokens := make([]string, m)
	for i := range m {
		fmt.Fscan(in, &tokens[i])
	}
	root := buildTree(tokens)
	if root == nil {
		fmt.Fprintln(out, "EMPTY")
		return
	}
	for cur := root; cur != nil; cur = cur.Right {
		if cur.Left != nil {
			pred := cur.Left
			for pred.Right != nil {
				pred = pred.Right
			}
			pred.Right = cur.Right
			cur.Right = cur.Left
			cur.Left = nil
		}
	}
	var res []string
	for cur := root; cur != nil; cur = cur.Right {
		res = append(res, strconv.FormatInt(cur.Val, 10))
	}
	fmt.Fprintln(out, strings.Join(res, " "))
}
$go$),
    ('01H10000000000000000RP0046', $sl$flatten-binary-tree-to-linked-list$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens or tokens[0] == "null":
        return None
    root = TreeNode(int(tokens[0]))
    q = deque([root])
    i = 1
    m = len(tokens)
    while q and i < m:
        node = q.popleft()
        if i < m and tokens[i] != "null":
            node.left = TreeNode(int(tokens[i]))
            q.append(node.left)
        i += 1
        if i < m and tokens[i] != "null":
            node.right = TreeNode(int(tokens[i]))
            q.append(node.right)
        i += 1
    return root


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    m = int(tokens[0])
    root = build_tree(tokens[1 : 1 + m])
    if root is None:
        sys.stdout.write("EMPTY\n")
        return
    cur = root
    while cur is not None:
        if cur.left is not None:
            pred = cur.left
            while pred.right is not None:
                pred = pred.right
            pred.right = cur.right
            cur.right = cur.left
            cur.left = None
        cur = cur.right
    out = []
    cur = root
    while cur is not None:
        out.append(str(cur.val))
        cur = cur.right
    sys.stdout.write(" ".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0047', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	if n == 0 {
		fmt.Fprintln(out, "EMPTY")
		return
	}
	preorder := make([]int64, n)
	inorder := make([]int64, n)
	for i := range n {
		fmt.Fscan(in, &preorder[i])
	}
	for i := range n {
		fmt.Fscan(in, &inorder[i])
	}
	root := &TreeNode{Val: preorder[0]}
	stack := []*TreeNode{root}
	inIdx := 0
	for _, val := range preorder[1:] {
		node := stack[len(stack)-1]
		if node.Val != inorder[inIdx] {
			node.Left = &TreeNode{Val: val}
			stack = append(stack, node.Left)
		} else {
			for len(stack) > 0 && stack[len(stack)-1].Val == inorder[inIdx] {
				node = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				inIdx++
			}
			node.Right = &TreeNode{Val: val}
			stack = append(stack, node.Right)
		}
	}
	var res []string
	pstack := []*TreeNode{root}
	for len(pstack) > 0 {
		cur := pstack[len(pstack)-1]
		pstack = pstack[:len(pstack)-1]
		res = append(res, strconv.FormatInt(cur.Val, 10))
		if cur.Left != nil {
			pstack = append(pstack, cur.Left)
		}
		if cur.Right != nil {
			pstack = append(pstack, cur.Right)
		}
	}
	for l, r := 0, len(res)-1; l < r; l, r = l+1, r-1 {
		res[l], res[r] = res[r], res[l]
	}
	fmt.Fprintln(out, strings.Join(res, " "))
}
$go$),
    ('01H10000000000000000RP0047', $sl$construct-binary-tree-from-preorder-and-inorder$sl$, 'optimal', 'python', $py$import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def main() -> None:
    tokens = sys.stdin.buffer.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    if n == 0:
        sys.stdout.write("EMPTY\n")
        return
    preorder = [int(tokens[1 + i]) for i in range(n)]
    inorder = [int(tokens[1 + n + i]) for i in range(n)]
    root = TreeNode(preorder[0])
    stack = [root]
    in_idx = 0
    for val in preorder[1:]:
        node = stack[-1]
        if node.val != inorder[in_idx]:
            node.left = TreeNode(val)
            stack.append(node.left)
        else:
            while stack and stack[-1].val == inorder[in_idx]:
                node = stack.pop()
                in_idx += 1
            node.right = TreeNode(val)
            stack.append(node.right)
    out = []
    pstack = [root]
    while pstack:
        cur = pstack.pop()
        out.append(str(cur.val))
        if cur.left is not None:
            pstack.append(cur.left)
        if cur.right is not None:
            pstack.append(cur.right)
    out.reverse()
    sys.stdout.write(" ".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0048', $sl$path-sum-iii$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(tokens []string) *TreeNode {
	if len(tokens) == 0 || tokens[0] == "null" {
		return nil
	}
	v0, _ := strconv.ParseInt(tokens[0], 10, 64)
	root := &TreeNode{Val: v0}
	q := []*TreeNode{root}
	i := 1
	m := len(tokens)
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Left = &TreeNode{Val: v}
			q = append(q, node.Left)
		}
		i++
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Right = &TreeNode{Val: v}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	tokens := make([]string, m)
	for i := range m {
		fmt.Fscan(in, &tokens[i])
	}
	var targetSum int64
	fmt.Fscan(in, &targetSum)
	root := buildTree(tokens)
	cnt := map[int64]int64{0: 1}
	var dfs func(node *TreeNode, cur int64) int64
	dfs = func(node *TreeNode, cur int64) int64 {
		if node == nil {
			return 0
		}
		cur += node.Val
		res := cnt[cur-targetSum]
		cnt[cur]++
		res += dfs(node.Left, cur)
		res += dfs(node.Right, cur)
		cnt[cur]--
		return res
	}
	fmt.Fprintln(out, dfs(root, 0))
}
$go$),
    ('01H10000000000000000RP0048', $sl$path-sum-iii$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens or tokens[0] == "null":
        return None
    root = TreeNode(int(tokens[0]))
    q = deque([root])
    i = 1
    m = len(tokens)
    while q and i < m:
        node = q.popleft()
        if i < m and tokens[i] != "null":
            node.left = TreeNode(int(tokens[i]))
            q.append(node.left)
        i += 1
        if i < m and tokens[i] != "null":
            node.right = TreeNode(int(tokens[i]))
            q.append(node.right)
        i += 1
    return root


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    m = int(tokens[0])
    root = build_tree(tokens[1 : 1 + m])
    target = int(tokens[1 + m])
    if root is None:
        sys.stdout.write("0\n")
        return
    cnt = {0: 1}
    ans = 0
    stack = [(root, 0, False)]
    while stack:
        node, cur_sum, exiting = stack.pop()
        if exiting:
            cnt[cur_sum] -= 1
            continue
        cur_sum += node.val
        ans += cnt.get(cur_sum - target, 0)
        cnt[cur_sum] = cnt.get(cur_sum, 0) + 1
        stack.append((node, cur_sum, True))
        if node.right is not None:
            stack.append((node.right, cur_sum, False))
        if node.left is not None:
            stack.append((node.left, cur_sum, False))
    sys.stdout.write(f"{ans}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0049', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(tokens []string) *TreeNode {
	if len(tokens) == 0 || tokens[0] == "null" {
		return nil
	}
	v0, _ := strconv.ParseInt(tokens[0], 10, 64)
	root := &TreeNode{Val: v0}
	q := []*TreeNode{root}
	i := 1
	m := len(tokens)
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Left = &TreeNode{Val: v}
			q = append(q, node.Left)
		}
		i++
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Right = &TreeNode{Val: v}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	tokens := make([]string, m)
	for i := range m {
		fmt.Fscan(in, &tokens[i])
	}
	var pVal, qVal int64
	fmt.Fscan(in, &pVal, &qVal)
	root := buildTree(tokens)

	var dfs func(node *TreeNode) *TreeNode
	dfs = func(node *TreeNode) *TreeNode {
		if node == nil || node.Val == pVal || node.Val == qVal {
			return node
		}
		left := dfs(node.Left)
		right := dfs(node.Right)
		if left != nil && right != nil {
			return node
		}
		if left != nil {
			return left
		}
		return right
	}
	ans := dfs(root)
	fmt.Fprintln(out, ans.Val)
}
$go$),
    ('01H10000000000000000RP0049', $sl$lowest-common-ancestor-of-a-binary-tree$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens or tokens[0] == "null":
        return None
    root = TreeNode(int(tokens[0]))
    q = deque([root])
    i = 1
    m = len(tokens)
    while q and i < m:
        node = q.popleft()
        if i < m and tokens[i] != "null":
            node.left = TreeNode(int(tokens[i]))
            q.append(node.left)
        i += 1
        if i < m and tokens[i] != "null":
            node.right = TreeNode(int(tokens[i]))
            q.append(node.right)
        i += 1
    return root


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    m = int(tokens[0])
    root = build_tree(tokens[1 : 1 + m])
    p_val = int(tokens[1 + m])
    q_val = int(tokens[2 + m])
    parent = {root: None}
    stack = [root]
    p_node = None
    q_node = None
    while stack and (p_node is None or q_node is None):
        node = stack.pop()
        if node.val == p_val:
            p_node = node
        if node.val == q_val:
            q_node = node
        if node.left is not None:
            parent[node.left] = node
            stack.append(node.left)
        if node.right is not None:
            parent[node.right] = node
            stack.append(node.right)
    ancestors = set()
    cur = p_node
    while cur is not None:
        ancestors.add(cur)
        cur = parent[cur]
    cur = q_node
    while cur not in ancestors:
        cur = parent[cur]
    sys.stdout.write(f"{cur.val}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0050', $sl$binary-tree-maximum-path-sum$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

type TreeNode struct {
	Val   int64
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(tokens []string) *TreeNode {
	if len(tokens) == 0 || tokens[0] == "null" {
		return nil
	}
	v0, _ := strconv.ParseInt(tokens[0], 10, 64)
	root := &TreeNode{Val: v0}
	q := []*TreeNode{root}
	i := 1
	m := len(tokens)
	for len(q) > 0 && i < m {
		node := q[0]
		q = q[1:]
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Left = &TreeNode{Val: v}
			q = append(q, node.Left)
		}
		i++
		if i < m && tokens[i] != "null" {
			v, _ := strconv.ParseInt(tokens[i], 10, 64)
			node.Right = &TreeNode{Val: v}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	tokens := make([]string, m)
	for i := range m {
		fmt.Fscan(in, &tokens[i])
	}
	root := buildTree(tokens)
	ans := int64(math.MinInt64)
	var dfs func(node *TreeNode) int64
	dfs = func(node *TreeNode) int64 {
		if node == nil {
			return 0
		}
		lg := dfs(node.Left)
		if lg < 0 {
			lg = 0
		}
		rg := dfs(node.Right)
		if rg < 0 {
			rg = 0
		}
		if cur := node.Val + lg + rg; cur > ans {
			ans = cur
		}
		best := node.Val + lg
		if node.Val+rg > best {
			best = node.Val + rg
		}
		if best < 0 {
			return 0
		}
		return best
	}
	dfs(root)
	fmt.Fprintln(out, ans)
}
$go$),
    ('01H10000000000000000RP0050', $sl$binary-tree-maximum-path-sum$sl$, 'optimal', 'python', $py$from collections import deque
import sys


class TreeNode:
    def __init__(self, val: int = 0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree(tokens):
    if not tokens or tokens[0] == "null":
        return None
    root = TreeNode(int(tokens[0]))
    q = deque([root])
    i = 1
    m = len(tokens)
    while q and i < m:
        node = q.popleft()
        if i < m and tokens[i] != "null":
            node.left = TreeNode(int(tokens[i]))
            q.append(node.left)
        i += 1
        if i < m and tokens[i] != "null":
            node.right = TreeNode(int(tokens[i]))
            q.append(node.right)
        i += 1
    return root


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    m = int(tokens[0])
    root = build_tree(tokens[1 : 1 + m])
    assert root is not None
    gain = {}
    ans = -(10**30)
    stack = [(root, False)]
    while stack:
        node, visited = stack.pop()
        if visited:
            lg = gain.get(node.left, 0) if node.left is not None else 0
            rg = gain.get(node.right, 0) if node.right is not None else 0
            ans = max(ans, node.val + lg + rg)
            gain[node] = max(0, node.val + max(lg, rg))
        else:
            stack.append((node, True))
            if node.right is not None:
                stack.append((node.right, False))
            if node.left is not None:
                stack.append((node.left, False))
    sys.stdout.write(f"{ans}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0051', $sl$number-of-islands$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil {
		return
	}
	grid := make([][]byte, m)
	for i := 0; i < m; i++ {
		var s string
		fmt.Fscan(in, &s)
		grid[i] = []byte(s)
	}
	type pos struct{ r, c int }
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	ans := 0
	q := make([]pos, 0)
	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			if grid[r][c] != '1' {
				continue
			}
			ans++
			grid[r][c] = '0'
			q = append(q[:0], pos{r, c})
			for head := 0; head < len(q); head++ {
				cur := q[head]
				for _, d := range dirs {
					nr, nc := cur.r+d[0], cur.c+d[1]
					if nr >= 0 && nr < m && nc >= 0 && nc < n && grid[nr][nc] == '1' {
						grid[nr][nc] = '0'
						q = append(q, pos{nr, nc})
					}
				}
			}
		}
	}
	fmt.Println(ans)
}
$go$),
    ('01H10000000000000000RP0051', $sl$number-of-islands$sl$, 'optimal', 'python', $py$from collections import deque
import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    m, n = int(tokens[0]), int(tokens[1])
    grid = [list(tokens[2 + i]) for i in range(m)]
    ans = 0
    for r in range(m):
        for c in range(n):
            if grid[r][c] == "1":
                ans += 1
                grid[r][c] = "0"
                q = deque([(r, c)])
                while q:
                    x, y = q.popleft()
                    for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                        nx, ny = x + dx, y + dy
                        if 0 <= nx < m and 0 <= ny < n and grid[nx][ny] == "1":
                            grid[nx][ny] = "0"
                            q.append((nx, ny))
    sys.stdout.write(f"{ans}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0052', $sl$rotting-oranges$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil {
		return
	}
	grid := make([][]int, m)
	type pos struct{ r, c int }
	q := make([]pos, 0)
	fresh := 0
	for i := 0; i < m; i++ {
		grid[i] = make([]int, n)
		for j := 0; j < n; j++ {
			fmt.Fscan(in, &grid[i][j])
			if grid[i][j] == 2 {
				q = append(q, pos{i, j})
			} else if grid[i][j] == 1 {
				fresh++
			}
		}
	}
	if fresh == 0 {
		fmt.Println(0)
		return
	}
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	minutes := 0
	head := 0
	for head < len(q) && fresh > 0 {
		minutes++
		end := len(q)
		for ; head < end; head++ {
			cur := q[head]
			for _, d := range dirs {
				nr, nc := cur.r+d[0], cur.c+d[1]
				if nr >= 0 && nr < m && nc >= 0 && nc < n && grid[nr][nc] == 1 {
					grid[nr][nc] = 2
					fresh--
					q = append(q, pos{nr, nc})
				}
			}
		}
	}
	if fresh > 0 {
		fmt.Println(-1)
	} else {
		fmt.Println(minutes)
	}
}
$go$),
    ('01H10000000000000000RP0052', $sl$rotting-oranges$sl$, 'optimal', 'python', $py$from collections import deque
import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.read().split()))
    if not tokens:
        return
    m, n = tokens[0], tokens[1]
    grid = [tokens[2 + i * n : 2 + (i + 1) * n] for i in range(m)]
    q = deque()
    fresh = 0
    for r in range(m):
        for c in range(n):
            if grid[r][c] == 2:
                q.append((r, c))
            elif grid[r][c] == 1:
                fresh += 1
    if fresh == 0:
        sys.stdout.write("0\n")
        return
    minutes = 0
    while q and fresh > 0:
        minutes += 1
        for _ in range(len(q)):
            r, c = q.popleft()
            for dr, dc in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                nr, nc = r + dr, c + dc
                if 0 <= nr < m and 0 <= nc < n and grid[nr][nc] == 1:
                    grid[nr][nc] = 2
                    fresh -= 1
                    q.append((nr, nc))
    sys.stdout.write(f"{minutes if fresh == 0 else -1}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0053', $sl$course-schedule$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, m int
	if _, err := fmt.Fscan(in, &n, &m); err != nil {
		return
	}
	adj := make([][]int, n)
	indeg := make([]int, n)
	for i := 0; i < m; i++ {
		var a, b int
		fmt.Fscan(in, &a, &b)
		adj[b] = append(adj[b], a)
		indeg[a]++
	}
	q := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if indeg[i] == 0 {
			q = append(q, i)
		}
	}
	visited := 0
	for head := 0; head < len(q); head++ {
		u := q[head]
		visited++
		for _, v := range adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				q = append(q, v)
			}
		}
	}
	if visited == n {
		fmt.Println("true")
	} else {
		fmt.Println("false")
	}
}
$go$),
    ('01H10000000000000000RP0053', $sl$course-schedule$sl$, 'optimal', 'python', $py$from collections import deque
import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.read().split()))
    if not tokens:
        return
    n, m = tokens[0], tokens[1]
    adj = [[] for _ in range(n)]
    indeg = [0] * n
    idx = 2
    for _ in range(m):
        a, b = tokens[idx], tokens[idx + 1]
        idx += 2
        adj[b].append(a)
        indeg[a] += 1
    q = deque(i for i in range(n) if indeg[i] == 0)
    visited = 0
    while q:
        u = q.popleft()
        visited += 1
        for v in adj[u]:
            indeg[v] -= 1
            if indeg[v] == 0:
                q.append(v)
    sys.stdout.write("true\n" if visited == n else "false\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0054', $sl$implement-trie-prefix-tree$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type trieNode struct {
	children [26]*trieNode
	isEnd    bool
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var q int
	if _, err := fmt.Fscan(in, &q); err != nil {
		return
	}
	root := &trieNode{}
	var out strings.Builder
	for i := 0; i < q; i++ {
		var op, arg string
		fmt.Fscan(in, &op, &arg)
		if op == "INSERT" {
			cur := root
			for j := 0; j < len(arg); j++ {
				idx := arg[j] - 'a'
				if cur.children[idx] == nil {
					cur.children[idx] = &trieNode{}
				}
				cur = cur.children[idx]
			}
			cur.isEnd = true
		} else {
			cur := root
			ok := true
			for j := 0; j < len(arg); j++ {
				idx := arg[j] - 'a'
				if cur.children[idx] == nil {
					ok = false
					break
				}
				cur = cur.children[idx]
			}
			if op == "SEARCH" {
				if ok && cur.isEnd {
					out.WriteString("true\n")
				} else {
					out.WriteString("false\n")
				}
			} else {
				if ok {
					out.WriteString("true\n")
				} else {
					out.WriteString("false\n")
				}
			}
		}
	}
	fmt.Print(out.String())
}
$go$),
    ('01H10000000000000000RP0054', $sl$implement-trie-prefix-tree$sl$, 'optimal', 'python', $py$import sys


class TrieNode:
    __slots__ = ("children", "is_end")

    def __init__(self) -> None:
        self.children = {}
        self.is_end = False


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    q = int(tokens[0])
    root = TrieNode()
    out = []
    idx = 1
    for _ in range(q):
        op, arg = tokens[idx], tokens[idx + 1]
        idx += 2
        if op == "INSERT":
            cur = root
            for ch in arg:
                nxt = cur.children.get(ch)
                if nxt is None:
                    nxt = TrieNode()
                    cur.children[ch] = nxt
                cur = nxt
            cur.is_end = True
        else:
            cur = root
            ok = True
            for ch in arg:
                cur = cur.children.get(ch)
                if cur is None:
                    ok = False
                    break
            if op == "SEARCH":
                out.append("true" if (ok and cur.is_end) else "false")
            else:
                out.append("true" if ok else "false")
    if out:
        sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0055', $sl$permutations$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &nums[i])
	}
	sort.Ints(nums)
	used := make([]bool, n)
	path := make([]int, n)
	var out strings.Builder
	var dfs func(depth int)
	dfs = func(depth int) {
		if depth == n {
			for i := 0; i < n; i++ {
				if i > 0 {
					out.WriteByte(' ')
				}
				out.WriteString(strconv.Itoa(path[i]))
			}
			out.WriteByte('\n')
			return
		}
		for i := 0; i < n; i++ {
			if !used[i] {
				used[i] = true
				path[depth] = nums[i]
				dfs(depth + 1)
				used[i] = false
			}
		}
	}
	dfs(0)
	fmt.Print(out.String())
}
$go$),
    ('01H10000000000000000RP0055', $sl$permutations$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.read().split()))
    if not tokens:
        return
    n = tokens[0]
    nums = sorted(tokens[1 : 1 + n])
    used = [False] * n
    path = []
    out = []

    def dfs() -> None:
        if len(path) == n:
            out.append(" ".join(map(str, path)))
            return
        for i in range(n):
            if not used[i]:
                used[i] = True
                path.append(nums[i])
                dfs()
                path.pop()
                used[i] = False

    dfs()
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0056', $sl$subsets$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &nums[i])
	}
	sort.Ints(nums)
	path := make([]int, 0, n)
	var out strings.Builder
	var dfs func(start int)
	dfs = func(start int) {
		if len(path) == 0 {
			out.WriteString("EMPTY\n")
		} else {
			for i, v := range path {
				if i > 0 {
					out.WriteByte(' ')
				}
				out.WriteString(strconv.Itoa(v))
			}
			out.WriteByte('\n')
		}
		for i := start; i < n; i++ {
			path = append(path, nums[i])
			dfs(i + 1)
			path = path[:len(path)-1]
		}
	}
	dfs(0)
	fmt.Print(out.String())
}
$go$),
    ('01H10000000000000000RP0056', $sl$subsets$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.read().split()))
    if not tokens:
        return
    n = tokens[0]
    nums = sorted(tokens[1 : 1 + n])
    path = []
    out = []

    def dfs(start: int) -> None:
        if not path:
            out.append("EMPTY")
        else:
            out.append(" ".join(map(str, path)))
        for i in range(start, n):
            path.append(nums[i])
            dfs(i + 1)
            path.pop()

    dfs(0)
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0057', $sl$letter-combinations-of-a-phone-number$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var phoneMap = map[byte]string{
	'2': "abc",
	'3': "def",
	'4': "ghi",
	'5': "jkl",
	'6': "mno",
	'7': "pqrs",
	'8': "tuv",
	'9': "wxyz",
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var digits string
	if _, err := fmt.Fscan(in, &digits); err != nil || digits == "-" {
		fmt.Println("EMPTY")
		return
	}
	n := len(digits)
	buf := make([]byte, n)
	var out strings.Builder
	var dfs func(idx int)
	dfs = func(idx int) {
		if idx == n {
			out.Write(buf)
			out.WriteByte('\n')
			return
		}
		letters := phoneMap[digits[idx]]
		for i := 0; i < len(letters); i++ {
			buf[idx] = letters[i]
			dfs(idx + 1)
		}
	}
	dfs(0)
	fmt.Print(out.String())
}
$go$),
    ('01H10000000000000000RP0057', $sl$letter-combinations-of-a-phone-number$sl$, 'optimal', 'python', $py$import sys

MAPPING = {
    "2": "abc",
    "3": "def",
    "4": "ghi",
    "5": "jkl",
    "6": "mno",
    "7": "pqrs",
    "8": "tuv",
    "9": "wxyz",
}


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens or tokens[0] == "-":
        sys.stdout.write("EMPTY\n")
        return
    digits = tokens[0]
    n = len(digits)
    buf = [""] * n
    out = []

    def dfs(idx: int) -> None:
        if idx == n:
            out.append("".join(buf))
            return
        for ch in MAPPING[digits[idx]]:
            buf[idx] = ch
            dfs(idx + 1)

    dfs(0)
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0058', $sl$combination-sum$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, target int
	if _, err := fmt.Fscan(in, &n, &target); err != nil {
		return
	}
	candidates := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &candidates[i])
	}
	sort.Ints(candidates)
	var path []int
	var out strings.Builder
	var dfs func(start, rem int)
	dfs = func(start, rem int) {
		if rem == 0 {
			for i, v := range path {
				if i > 0 {
					out.WriteByte(' ')
				}
				out.WriteString(strconv.Itoa(v))
			}
			out.WriteByte('\n')
			return
		}
		for i := start; i < n; i++ {
			v := candidates[i]
			if v > rem {
				break
			}
			path = append(path, v)
			dfs(i, rem-v)
			path = path[:len(path)-1]
		}
	}
	dfs(0, target)
	if out.Len() == 0 {
		fmt.Println("EMPTY")
	} else {
		fmt.Print(out.String())
	}
}
$go$),
    ('01H10000000000000000RP0058', $sl$combination-sum$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.read().split()))
    if not tokens:
        return
    n, target = tokens[0], tokens[1]
    candidates = sorted(tokens[2 : 2 + n])
    path = []
    out = []

    def dfs(start: int, rem: int) -> None:
        if rem == 0:
            out.append(" ".join(map(str, path)))
            return
        for i in range(start, n):
            val = candidates[i]
            if val > rem:
                break
            path.append(val)
            dfs(i, rem - val)
            path.pop()

    dfs(0, target)
    if not out:
        sys.stdout.write("EMPTY\n")
    else:
        sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0059', $sl$generate-parentheses$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<16)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	buf := make([]byte, 2*n)
	var out strings.Builder
	var dfs func(idx, left, right int)
	dfs = func(idx, left, right int) {
		if idx == 2*n {
			out.Write(buf)
			out.WriteByte('\n')
			return
		}
		if left < n {
			buf[idx] = '('
			dfs(idx+1, left+1, right)
		}
		if right < left {
			buf[idx] = ')'
			dfs(idx+1, left, right+1)
		}
	}
	dfs(0, 0, 0)
	fmt.Print(out.String())
}
$go$),
    ('01H10000000000000000RP0059', $sl$generate-parentheses$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    buf = [""] * (2 * n)
    out = []

    def dfs(idx: int, left: int, right: int) -> None:
        if idx == 2 * n:
            out.append("".join(buf))
            return
        if left < n:
            buf[idx] = "("
            dfs(idx + 1, left + 1, right)
        if right < left:
            buf[idx] = ")"
            dfs(idx + 1, left, right + 1)

    dfs(0, 0, 0)
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0060', $sl$word-search$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func existWord(board [][]byte, word string) bool {
	m, n := len(board), len(board[0])
	if len(word) > m*n {
		return false
	}
	var bCnt [128]int
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			bCnt[board[i][j]]++
		}
	}
	var wCnt [128]int
	for i := 0; i < len(word); i++ {
		c := word[i]
		wCnt[c]++
		if wCnt[c] > bCnt[c] {
			return false
		}
	}
	w := []byte(word)
	if bCnt[w[0]] > bCnt[w[len(w)-1]] {
		for l, r := 0, len(w)-1; l < r; l, r = l+1, r-1 {
			w[l], w[r] = w[r], w[l]
		}
	}
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	var dfs func(r, c, idx int) bool
	dfs = func(r, c, idx int) bool {
		if board[r][c] != w[idx] {
			return false
		}
		if idx == len(w)-1 {
			return true
		}
		ch := board[r][c]
		board[r][c] = '#'
		for _, d := range dirs {
			nr, nc := r+d[0], c+d[1]
			if nr >= 0 && nr < m && nc >= 0 && nc < n && board[nr][nc] != '#' {
				if dfs(nr, nc, idx+1) {
					board[r][c] = ch
					return true
				}
			}
		}
		board[r][c] = ch
		return false
	}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if board[i][j] == w[0] && dfs(i, j, 0) {
				return true
			}
		}
	}
	return false
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<16)
	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil {
		return
	}
	board := make([][]byte, m)
	for i := 0; i < m; i++ {
		var s string
		fmt.Fscan(in, &s)
		board[i] = []byte(s)
	}
	var word string
	fmt.Fscan(in, &word)
	if existWord(board, word) {
		fmt.Println("true")
	} else {
		fmt.Println("false")
	}
}
$go$),
    ('01H10000000000000000RP0060', $sl$word-search$sl$, 'optimal', 'python', $py$from collections import Counter
import sys


def solve(board: list[list[str]], word: str) -> bool:
    m, n = len(board), len(board[0])
    if len(word) > m * n:
        return False
    board_cnt = Counter(ch for row in board for ch in row)
    word_cnt = Counter(word)
    for ch, cnt in word_cnt.items():
        if board_cnt[ch] < cnt:
            return False
    if board_cnt[word[0]] > board_cnt[word[-1]]:
        word = word[::-1]
    k = len(word)

    def dfs(r: int, c: int, idx: int) -> bool:
        if board[r][c] != word[idx]:
            return False
        if idx == k - 1:
            return True
        ch = board[r][c]
        board[r][c] = "#"
        for dr, dc in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            nr, nc = r + dr, c + dc
            if 0 <= nr < m and 0 <= nc < n and board[nr][nc] != "#":
                if dfs(nr, nc, idx + 1):
                    board[r][c] = ch
                    return True
        board[r][c] = ch
        return False

    for r in range(m):
        for c in range(n):
            if board[r][c] == word[0] and dfs(r, c, 0):
                return True
    return False


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    m, n = int(tokens[0]), int(tokens[1])
    board = [list(tokens[2 + i]) for i in range(m)]
    word = tokens[2 + m]
    sys.stdout.write("true\n" if solve(board, word) else "false\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0061', $sl$palindrome-partitioning$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var s string
	if _, err := fmt.Fscan(in, &s); err != nil {
		return
	}
	n := len(s)
	dp := make([][]bool, n)
	for i := range n {
		dp[i] = make([]bool, n)
	}
	for i := n - 1; i >= 0; i-- {
		for j := i; j < n; j++ {
			if s[i] == s[j] && (j-i <= 2 || dp[i+1][j-1]) {
				dp[i][j] = true
			}
		}
	}

	var res []string
	var path []string
	var dfs func(start int)
	dfs = func(start int) {
		if start == n {
			res = append(res, strings.Join(path, " "))
			return
		}
		for end := start; end < n; end++ {
			if dp[start][end] {
				path = append(path, s[start:end+1])
				dfs(end + 1)
				path = path[:len(path)-1]
			}
		}
	}
	dfs(0)
	sort.Strings(res)
	for _, line := range res {
		fmt.Fprintln(out, line)
	}
}
$go$),
    ('01H10000000000000000RP0061', $sl$palindrome-partitioning$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    s = sys.stdin.read().strip()
    if not s:
        return
    n = len(s)
    dp = [[False] * n for _ in range(n)]
    for i in range(n - 1, -1, -1):
        for j in range(i, n):
            if s[i] == s[j] and (j - i <= 2 or dp[i + 1][j - 1]):
                dp[i][j] = True

    res = []
    path = []

    def dfs(start: int) -> None:
        if start == n:
            res.append(" ".join(path))
            return
        for end in range(start, n):
            if dp[start][end]:
                path.append(s[start : end + 1])
                dfs(end + 1)
                path.pop()

    dfs(0)
    res.sort()
    sys.stdout.write("\n".join(res) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0062', $sl$n-queens$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	cols := make([]int, n)
	usedCol := make([]bool, n)
	usedD1 := make([]bool, 2*n)
	usedD2 := make([]bool, 2*n)
	var res []string

	var dfs func(r int)
	dfs = func(r int) {
		if r == n {
			parts := make([]string, n)
			for i, c := range cols {
				parts[i] = strconv.Itoa(c)
			}
			res = append(res, strings.Join(parts, " "))
			return
		}
		for c := range n {
			d1 := r - c + n
			d2 := r + c
			if !usedCol[c] && !usedD1[d1] && !usedD2[d2] {
				usedCol[c], usedD1[d1], usedD2[d2] = true, true, true
				cols[r] = c
				dfs(r + 1)
				usedCol[c], usedD1[d1], usedD2[d2] = false, false, false
			}
		}
	}
	dfs(0)
	if len(res) == 0 {
		fmt.Fprintln(out, "EMPTY")
		return
	}
	for _, line := range res {
		fmt.Fprintln(out, line)
	}
}
$go$),
    ('01H10000000000000000RP0062', $sl$n-queens$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    raw = sys.stdin.read().strip()
    if not raw:
        return
    n = int(raw)
    res = []
    cols = [-1] * n
    used_col = [False] * n
    used_d1 = [False] * (2 * n)
    used_d2 = [False] * (2 * n)

    def dfs(r: int) -> None:
        if r == n:
            res.append(" ".join(str(c) for c in cols))
            return
        for c in range(n):
            d1 = r - c + n
            d2 = r + c
            if not used_col[c] and not used_d1[d1] and not used_d2[d2]:
                used_col[c] = used_d1[d1] = used_d2[d2] = True
                cols[r] = c
                dfs(r + 1)
                used_col[c] = used_d1[d1] = used_d2[d2] = False

    dfs(0)
    if not res:
        sys.stdout.write("EMPTY\n")
    else:
        sys.stdout.write("\n".join(res) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0063', $sl$search-insert-position$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, target int
	if _, err := fmt.Fscan(in, &n, &target); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	lo, hi := 0, n
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	fmt.Fprintln(out, lo)
}
$go$),
    ('01H10000000000000000RP0063', $sl$search-insert-position$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, target = data[0], data[1]
    nums = data[2 : 2 + n]
    lo, hi = 0, n
    while lo < hi:
        mid = (lo + hi) >> 1
        if nums[mid] < target:
            lo = mid + 1
        else:
            hi = mid
    sys.stdout.write(f"{lo}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0064', $sl$search-a-2d-matrix$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var m, n, target int
	if _, err := fmt.Fscan(in, &m, &n, &target); err != nil {
		return
	}
	total := m * n
	arr := make([]int, total)
	for i := range total {
		fmt.Fscan(in, &arr[i])
	}
	lo, hi := 0, total-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if arr[mid] == target {
			fmt.Fprintln(out, "true")
			return
		}
		if arr[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	fmt.Fprintln(out, "false")
}
$go$),
    ('01H10000000000000000RP0064', $sl$search-a-2d-matrix$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 3:
        return
    m, n, target = data[0], data[1], data[2]
    arr = data[3 : 3 + m * n]
    lo, hi = 0, m * n - 1
    while lo <= hi:
        mid = (lo + hi) >> 1
        if arr[mid] == target:
            sys.stdout.write("true\n")
            return
        if arr[mid] < target:
            lo = mid + 1
        else:
            hi = mid - 1
    sys.stdout.write("false\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0065', $sl$find-first-and-last-position-in-sorted-array$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func lowerBound(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func upperBound(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] <= target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, target int
	if _, err := fmt.Fscan(in, &n, &target); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	left := lowerBound(nums, target)
	if left == n || nums[left] != target {
		fmt.Fprintln(out, "-1 -1")
		return
	}
	right := upperBound(nums, target) - 1
	fmt.Fprintln(out, left, right)
}
$go$),
    ('01H10000000000000000RP0065', $sl$find-first-and-last-position-in-sorted-array$sl$, 'optimal', 'python', $py$import sys


def lower_bound(nums: list[int], target: int) -> int:
    lo, hi = 0, len(nums)
    while lo < hi:
        mid = (lo + hi) >> 1
        if nums[mid] < target:
            lo = mid + 1
        else:
            hi = mid
    return lo


def upper_bound(nums: list[int], target: int) -> int:
    lo, hi = 0, len(nums)
    while lo < hi:
        mid = (lo + hi) >> 1
        if nums[mid] <= target:
            lo = mid + 1
        else:
            hi = mid
    return lo


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, target = data[0], data[1]
    nums = data[2 : 2 + n]
    left = lower_bound(nums, target)
    if left == n or nums[left] != target:
        sys.stdout.write("-1 -1\n")
        return
    right = upper_bound(nums, target) - 1
    sys.stdout.write(f"{left} {right}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0066', $sl$search-in-rotated-sorted-array$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, target int
	if _, err := fmt.Fscan(in, &n, &target); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	lo, hi := 0, n-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			fmt.Fprintln(out, mid)
			return
		}
		if nums[lo] <= nums[mid] {
			if nums[lo] <= target && target < nums[mid] {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		} else {
			if nums[mid] < target && target <= nums[hi] {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
	}
	fmt.Fprintln(out, -1)
}
$go$),
    ('01H10000000000000000RP0066', $sl$search-in-rotated-sorted-array$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, target = data[0], data[1]
    nums = data[2 : 2 + n]
    lo, hi = 0, n - 1
    while lo <= hi:
        mid = (lo + hi) >> 1
        if nums[mid] == target:
            sys.stdout.write(f"{mid}\n")
            return
        if nums[lo] <= nums[mid]:
            if nums[lo] <= target < nums[mid]:
                hi = mid - 1
            else:
                lo = mid + 1
        else:
            if nums[mid] < target <= nums[hi]:
                lo = mid + 1
            else:
                hi = mid - 1
    sys.stdout.write("-1\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0067', $sl$find-minimum-in-rotated-sorted-array$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	lo, hi := 0, n-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > nums[hi] {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	fmt.Fprintln(out, nums[lo])
}
$go$),
    ('01H10000000000000000RP0067', $sl$find-minimum-in-rotated-sorted-array$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    nums = data[1 : 1 + n]
    lo, hi = 0, n - 1
    while lo < hi:
        mid = (lo + hi) >> 1
        if nums[mid] > nums[hi]:
            lo = mid + 1
        else:
            hi = mid
    sys.stdout.write(f"{nums[lo]}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0068', $sl$median-of-two-sorted-arrays$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func findMedian(nums1, nums2 []int) float64 {
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}
	m, n := len(nums1), len(nums2)
	half := (m + n + 1) / 2
	lo, hi := 0, m
	for lo <= hi {
		i := lo + (hi-lo)/2
		j := half - i
		aLeft, aRight := math.MinInt64, math.MaxInt64
		if i > 0 {
			aLeft = nums1[i-1]
		}
		if i < m {
			aRight = nums1[i]
		}
		bLeft, bRight := math.MinInt64, math.MaxInt64
		if j > 0 {
			bLeft = nums2[j-1]
		}
		if j < n {
			bRight = nums2[j]
		}
		if aLeft <= bRight && bLeft <= aRight {
			leftMax := max(aLeft, bLeft)
			if (m+n)%2 == 1 {
				return float64(leftMax)
			}
			rightMin := min(aRight, bRight)
			return float64(leftMax+rightMin) / 2.0
		}
		if aLeft > bRight {
			hi = i - 1
		} else {
			lo = i + 1
		}
	}
	return 0
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil {
		return
	}
	nums1 := make([]int, m)
	for i := range m {
		fmt.Fscan(in, &nums1[i])
	}
	nums2 := make([]int, n)
	for j := range n {
		fmt.Fscan(in, &nums2[j])
	}
	ans := findMedian(nums1, nums2)
	if ans == 0 {
		ans = 0
	}
	fmt.Fprintf(out, "%.1f\n", ans)
}
$go$),
    ('01H10000000000000000RP0068', $sl$median-of-two-sorted-arrays$sl$, 'optimal', 'python', $py$import sys


def find_median(nums1: list[int], nums2: list[int]) -> float:
    if len(nums1) > len(nums2):
        nums1, nums2 = nums2, nums1
    m, n = len(nums1), len(nums2)
    half = (m + n + 1) // 2
    lo, hi = 0, m
    inf = 10**18
    while lo <= hi:
        i = (lo + hi) >> 1
        j = half - i
        a_left = nums1[i - 1] if i > 0 else -inf
        a_right = nums1[i] if i < m else inf
        b_left = nums2[j - 1] if j > 0 else -inf
        b_right = nums2[j] if j < n else inf
        if a_left <= b_right and b_left <= a_right:
            left_max = max(a_left, b_left)
            if (m + n) % 2 == 1:
                return float(left_max)
            right_min = min(a_right, b_right)
            return (left_max + right_min) / 2.0
        if a_left > b_right:
            hi = i - 1
        else:
            lo = i + 1
    return 0.0


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    m, n = data[0], data[1]
    nums1 = data[2 : 2 + m]
    nums2 = data[2 + m : 2 + m + n]
    ans = find_median(nums1, nums2)
    if ans == 0.0:
        ans = 0.0
    sys.stdout.write(f"{ans:.1f}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0069', $sl$valid-parentheses$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var s string
	if _, err := fmt.Fscan(in, &s); err != nil {
		return
	}
	if len(s)%2 == 1 {
		fmt.Fprintln(out, "false")
		return
	}
	stack := make([]byte, 0, len(s))
	for i := range len(s) {
		ch := s[i]
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')':
			if len(stack) == 0 || stack[len(stack)-1] != '(' {
				fmt.Fprintln(out, "false")
				return
			}
			stack = stack[:len(stack)-1]
		case ']':
			if len(stack) == 0 || stack[len(stack)-1] != '[' {
				fmt.Fprintln(out, "false")
				return
			}
			stack = stack[:len(stack)-1]
		case '}':
			if len(stack) == 0 || stack[len(stack)-1] != '{' {
				fmt.Fprintln(out, "false")
				return
			}
			stack = stack[:len(stack)-1]
		}
	}
	if len(stack) == 0 {
		fmt.Fprintln(out, "true")
	} else {
		fmt.Fprintln(out, "false")
	}
}
$go$),
    ('01H10000000000000000RP0069', $sl$valid-parentheses$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    s = sys.stdin.read().strip()
    if not s:
        return
    if len(s) % 2 == 1:
        sys.stdout.write("false\n")
        return
    pairs = {")": "(", "]": "[", "}": "{"}
    stack = []
    for ch in s:
        if ch in pairs:
            if not stack or stack[-1] != pairs[ch]:
                sys.stdout.write("false\n")
                return
            stack.pop()
        else:
            stack.append(ch)
    sys.stdout.write("true\n" if not stack else "false\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0070', $sl$min-stack$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var q int
	if _, err := fmt.Fscan(in, &q); err != nil {
		return
	}
	st := make([]int, 0, q)
	mins := make([]int, 0, q)
	for range q {
		var op string
		fmt.Fscan(in, &op)
		switch op {
		case "PUSH":
			var x int
			fmt.Fscan(in, &x)
			st = append(st, x)
			if len(mins) == 0 || x < mins[len(mins)-1] {
				mins = append(mins, x)
			} else {
				mins = append(mins, mins[len(mins)-1])
			}
		case "POP":
			st = st[:len(st)-1]
			mins = mins[:len(mins)-1]
		case "TOP":
			fmt.Fprintln(out, st[len(st)-1])
		case "GETMIN":
			fmt.Fprintln(out, mins[len(mins)-1])
		}
	}
}
$go$),
    ('01H10000000000000000RP0070', $sl$min-stack$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    q = int(tokens[0])
    idx = 1
    st = []
    mins = []
    out = []
    for _ in range(q):
        op = tokens[idx]
        idx += 1
        if op == "PUSH":
            x = int(tokens[idx])
            idx += 1
            st.append(x)
            mins.append(x if not mins or x < mins[-1] else mins[-1])
        elif op == "POP":
            st.pop()
            mins.pop()
        elif op == "TOP":
            out.append(str(st[-1]))
        elif op == "GETMIN":
            out.append(str(mins[-1]))
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0071', $sl$decode-string$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func decodeString(s string) string {
	type frame struct {
		prev string
		k    int
	}
	var stack []frame
	var cur strings.Builder
	num := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= '0' && ch <= '9' {
			num = num*10 + int(ch-'0')
		} else if ch == '[' {
			stack = append(stack, frame{prev: cur.String(), k: num})
			cur.Reset()
			num = 0
		} else if ch == ']' {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			inner := cur.String()
			cur.Reset()
			cur.WriteString(top.prev)
			for range top.k {
				cur.WriteString(inner)
			}
		} else {
			cur.WriteByte(ch)
		}
	}
	return cur.String()
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var s string
	if _, err := fmt.Fscan(in, &s); err != nil {
		return
	}
	fmt.Println(decodeString(s))
}
$go$),
    ('01H10000000000000000RP0071', $sl$decode-string$sl$, 'optimal', 'python', $py$import sys


def decode_string(s: str) -> str:
    stack = []
    cur_str = []
    num = 0
    for ch in s:
        if '0' <= ch <= '9':
            num = num * 10 + (ord(ch) - ord('0'))
        elif ch == '[':
            stack.append(("".join(cur_str), num))
            cur_str = []
            num = 0
        elif ch == ']':
            prev_str, k = stack.pop()
            cur_str = [prev_str + "".join(cur_str) * k]
        else:
            cur_str.append(ch)
    return "".join(cur_str)


def main() -> None:
    data = sys.stdin.read().split()
    if not data:
        return
    sys.stdout.write(decode_string(data[0]) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0072', $sl$daily-temperatures$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func dailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	ans := make([]int, n)
	stack := make([]int, 0, n)
	for i, t := range temperatures {
		for len(stack) > 0 && temperatures[stack[len(stack)-1]] < t {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			ans[j] = i - j
		}
		stack = append(stack, i)
	}
	return ans
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	temps := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &temps[i])
	}
	ans := dailyTemperatures(temps)
	out := make([]string, n)
	for i, v := range ans {
		out[i] = strconv.Itoa(v)
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0072', $sl$daily-temperatures$sl$, 'optimal', 'python', $py$import sys


def daily_temperatures(temperatures: list[int]) -> list[int]:
    n = len(temperatures)
    ans = [0] * n
    stack = []
    for i, t in enumerate(temperatures):
        while stack and temperatures[stack[-1]] < t:
            j = stack.pop()
            ans[j] = i - j
        stack.append(i)
    return ans


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    temps = data[1:1 + n]
    ans = daily_temperatures(temps)
    sys.stdout.write(" ".join(map(str, ans)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0073', $sl$largest-rectangle-in-histogram$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func largestRectangleArea(heights []int) int64 {
	n := len(heights)
	stack := make([]int, 0, n+1)
	stack = append(stack, -1)
	var best int64
	for i := 0; i <= n; i++ {
		cur := 0
		if i < n {
			cur = heights[i]
		}
		for stack[len(stack)-1] != -1 && heights[stack[len(stack)-1]] >= cur {
			h := int64(heights[stack[len(stack)-1]])
			stack = stack[:len(stack)-1]
			w := int64(i - stack[len(stack)-1] - 1)
			if h*w > best {
				best = h * w
			}
		}
		stack = append(stack, i)
	}
	return best
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	heights := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &heights[i])
	}
	fmt.Println(largestRectangleArea(heights))
}
$go$),
    ('01H10000000000000000RP0073', $sl$largest-rectangle-in-histogram$sl$, 'optimal', 'python', $py$import sys


def largest_rectangle_area(heights: list[int]) -> int:
    stack = [-1]
    best = 0
    for i, h in enumerate(heights):
        while stack[-1] != -1 and heights[stack[-1]] >= h:
            height = heights[stack.pop()]
            width = i - stack[-1] - 1
            area = height * width
            if area > best:
                best = area
        stack.append(i)
    n = len(heights)
    while stack[-1] != -1:
        height = heights[stack.pop()]
        width = n - stack[-1] - 1
        area = height * width
        if area > best:
            best = area
    return best


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    heights = data[1:1 + n]
    sys.stdout.write(str(largest_rectangle_area(heights)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0074', $sl$kth-largest-element$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
)

type minIntHeap []int

func (h minIntHeap) Len() int           { return len(h) }
func (h minIntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minIntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minIntHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *minIntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func findKthLargest(nums []int, k int) int {
	h := make(minIntHeap, k)
	copy(h, nums[:k])
	heap.Init(&h)
	for _, x := range nums[k:] {
		if x > h[0] {
			h[0] = x
			heap.Fix(&h, 0)
		}
	}
	return h[0]
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, k int
	if _, err := fmt.Fscan(in, &n, &k); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	fmt.Println(findKthLargest(nums, k))
}
$go$),
    ('01H10000000000000000RP0074', $sl$kth-largest-element$sl$, 'optimal', 'python', $py$import heapq
import sys


def find_kth_largest(nums: list[int], k: int) -> int:
    heap = nums[:k]
    heapq.heapify(heap)
    for x in nums[k:]:
        if x > heap[0]:
            heapq.heapreplace(heap, x)
    return heap[0]


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, k = data[0], data[1]
    nums = data[2:2 + n]
    sys.stdout.write(str(find_kth_largest(nums, k)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0075', $sl$top-k-frequent-elements$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type freqItem struct {
	val int
	cnt int
}

type freqMinHeap []freqItem

func (h freqMinHeap) Len() int { return len(h) }
func (h freqMinHeap) Less(i, j int) bool {
	if h[i].cnt != h[j].cnt {
		return h[i].cnt < h[j].cnt
	}
	return h[i].val > h[j].val
}
func (h freqMinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *freqMinHeap) Push(x any)   { *h = append(*h, x.(freqItem)) }
func (h *freqMinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)
	for _, x := range nums {
		freq[x]++
	}
	h := make(freqMinHeap, 0, k)
	for val, cnt := range freq {
		item := freqItem{val: val, cnt: cnt}
		if len(h) < k {
			heap.Push(&h, item)
		} else if cnt > h[0].cnt || (cnt == h[0].cnt && val < h[0].val) {
			h[0] = item
			heap.Fix(&h, 0)
		}
	}
	ans := make([]int, len(h))
	for i, it := range h {
		ans[i] = it.val
	}
	sort.Ints(ans)
	return ans
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, k int
	if _, err := fmt.Fscan(in, &n, &k); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	ans := topKFrequent(nums, k)
	out := make([]string, len(ans))
	for i, v := range ans {
		out[i] = strconv.Itoa(v)
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0075', $sl$top-k-frequent-elements$sl$, 'optimal', 'python', $py$from collections import Counter
import heapq
import sys


def top_k_frequent(nums: list[int], k: int) -> list[int]:
    freq = Counter(nums)
    heap = []
    for val, cnt in freq.items():
        item = (cnt, -val)
        if len(heap) < k:
            heapq.heappush(heap, item)
        elif item > heap[0]:
            heapq.heapreplace(heap, item)
    return sorted(-neg_val for _, neg_val in heap)


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if len(data) < 2:
        return
    n, k = data[0], data[1]
    nums = data[2:2 + n]
    ans = top_k_frequent(nums, k)
    sys.stdout.write(" ".join(map(str, ans)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0076', $sl$find-median-from-data-stream$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
)

type maxH []int

func (h maxH) Len() int           { return len(h) }
func (h maxH) Less(i, j int) bool { return h[i] > h[j] }
func (h maxH) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *maxH) Push(x any)        { *h = append(*h, x.(int)) }
func (h *maxH) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

type minH []int

func (h minH) Len() int           { return len(h) }
func (h minH) Less(i, j int) bool { return h[i] < h[j] }
func (h minH) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minH) Push(x any)        { *h = append(*h, x.(int)) }
func (h *minH) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

type MedianFinder struct {
	low  maxH
	high minH
}

func Constructor() MedianFinder {
	return MedianFinder{}
}

func (this *MedianFinder) AddNum(num int) {
	heap.Push(&this.low, num)
	heap.Push(&this.high, heap.Pop(&this.low))
	if this.high.Len() > this.low.Len() {
		heap.Push(&this.low, heap.Pop(&this.high))
	}
}

func (this *MedianFinder) FindMedian() float64 {
	if this.low.Len() > this.high.Len() {
		return float64(this.low[0])
	}
	return (float64(this.low[0]) + float64(this.high[0])) / 2.0
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var q int
	if _, err := fmt.Fscan(in, &q); err != nil {
		return
	}
	mf := Constructor()
	for range q {
		var op string
		fmt.Fscan(in, &op)
		if op == "ADD" {
			var x int
			fmt.Fscan(in, &x)
			mf.AddNum(x)
		} else {
			val := mf.FindMedian()
			if val == 0 {
				val = 0
			}
			fmt.Fprintf(out, "%.1f\n", val)
		}
	}
}
$go$),
    ('01H10000000000000000RP0076', $sl$find-median-from-data-stream$sl$, 'optimal', 'python', $py$import heapq
import sys


class MedianFinder:
    def __init__(self):
        self.low = []   # max-heap (negated)
        self.high = []  # min-heap

    def add_num(self, num: int) -> None:
        heapq.heappush(self.low, -num)
        heapq.heappush(self.high, -heapq.heappop(self.low))
        if len(self.high) > len(self.low):
            heapq.heappush(self.low, -heapq.heappop(self.high))

    def find_median(self) -> float:
        if len(self.low) > len(self.high):
            return float(-self.low[0])
        return (-self.low[0] + self.high[0]) / 2.0


def main() -> None:
    tokens = sys.stdin.buffer.read().decode().split()
    if not tokens:
        return
    q = int(tokens[0])
    mf = MedianFinder()
    out = []
    pos = 1
    for _ in range(q):
        op = tokens[pos]
        pos += 1
        if op == "ADD":
            mf.add_num(int(tokens[pos]))
            pos += 1
        else:
            val = mf.find_median()
            if val == 0.0:
                val = 0.0
            out.append(f"{val:.1f}")
    if out:
        sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0077', $sl$best-time-to-buy-and-sell-stock$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func maxProfit(prices []int) int {
	minPrice := prices[0]
	best := 0
	for _, p := range prices {
		if p < minPrice {
			minPrice = p
		} else if p-minPrice > best {
			best = p - minPrice
		}
	}
	return best
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	prices := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &prices[i])
	}
	fmt.Println(maxProfit(prices))
}
$go$),
    ('01H10000000000000000RP0077', $sl$best-time-to-buy-and-sell-stock$sl$, 'optimal', 'python', $py$import sys


def max_profit(prices: list[int]) -> int:
    min_price = prices[0]
    best = 0
    for p in prices:
        if p < min_price:
            min_price = p
        elif p - min_price > best:
            best = p - min_price
    return best


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    prices = data[1:1 + n]
    sys.stdout.write(str(max_profit(prices)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0078', $sl$jump-game$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func canJump(nums []int) bool {
	farthest := 0
	n := len(nums)
	for i, step := range nums {
		if i > farthest {
			return false
		}
		if i+step > farthest {
			farthest = i + step
		}
		if farthest >= n-1 {
			return true
		}
	}
	return true
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	if canJump(nums) {
		fmt.Println("true")
	} else {
		fmt.Println("false")
	}
}
$go$),
    ('01H10000000000000000RP0078', $sl$jump-game$sl$, 'optimal', 'python', $py$import sys


def can_jump(nums: list[int]) -> bool:
    farthest = 0
    n = len(nums)
    for i, step in enumerate(nums):
        if i > farthest:
            return False
        if i + step > farthest:
            farthest = i + step
        if farthest >= n - 1:
            return True
    return True


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    nums = data[1:1 + n]
    sys.stdout.write(("true" if can_jump(nums) else "false") + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0079', $sl$jump-game-ii$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func jump(nums []int) int {
	jumps := 0
	end := 0
	farthest := 0
	for i := 0; i < len(nums)-1; i++ {
		if i+nums[i] > farthest {
			farthest = i + nums[i]
		}
		if i == end {
			jumps++
			end = farthest
		}
	}
	return jumps
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	fmt.Println(jump(nums))
}
$go$),
    ('01H10000000000000000RP0079', $sl$jump-game-ii$sl$, 'optimal', 'python', $py$import sys


def jump(nums: list[int]) -> int:
    jumps = 0
    end = 0
    farthest = 0
    for i in range(len(nums) - 1):
        if i + nums[i] > farthest:
            farthest = i + nums[i]
        if i == end:
            jumps += 1
            end = farthest
    return jumps


def main() -> None:
    data = list(map(int, sys.stdin.buffer.read().split()))
    if not data:
        return
    n = data[0]
    nums = data[1:1 + n]
    sys.stdout.write(str(jump(nums)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0080', $sl$partition-labels$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func partitionLabels(s string) []int {
	var last [26]int
	for i := 0; i < len(s); i++ {
		last[s[i]-'a'] = i
	}
	var res []int
	start, end := 0, 0
	for i := 0; i < len(s); i++ {
		if last[s[i]-'a'] > end {
			end = last[s[i]-'a']
		}
		if i == end {
			res = append(res, end-start+1)
			start = i + 1
		}
	}
	return res
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var s string
	if _, err := fmt.Fscan(in, &s); err != nil {
		return
	}
	ans := partitionLabels(s)
	out := make([]string, len(ans))
	for i, v := range ans {
		out[i] = strconv.Itoa(v)
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0080', $sl$partition-labels$sl$, 'optimal', 'python', $py$import sys


def partition_labels(s: str) -> list[int]:
    last = {ch: i for i, ch in enumerate(s)}
    res = []
    start = 0
    end = 0
    for i, ch in enumerate(s):
        if last[ch] > end:
            end = last[ch]
        if i == end:
            res.append(end - start + 1)
            start = i + 1
    return res


def main() -> None:
    data = sys.stdin.read().split()
    if not data:
        return
    ans = partition_labels(data[0])
    sys.stdout.write(" ".join(map(str, ans)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0081', $sl$climbing-stairs$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"os"
)

const mod = 1000000007

func main() {
	var n int
	if _, err := fmt.Fscan(os.Stdin, &n); err != nil {
		return
	}
	if n <= 1 {
		fmt.Println(1)
		return
	}
	prev2, prev1 := 1, 1
	for i := 2; i <= n; i++ {
		prev2, prev1 = prev1, (prev2+prev1)%mod
	}
	fmt.Println(prev1)
}
$go$),
    ('01H10000000000000000RP0081', $sl$climbing-stairs$sl$, 'optimal', 'python', $py$import sys

MOD = 1000000007


def main() -> None:
    data = sys.stdin.read().split()
    if not data:
        return
    n = int(data[0])
    if n <= 1:
        print(1)
        return
    prev2, prev1 = 1, 1
    for _ in range(2, n + 1):
        prev2, prev1 = prev1, (prev2 + prev1) % MOD
    print(prev1)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0082', $sl$pascals-triangle$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var numRows int
	if _, err := fmt.Fscan(os.Stdin, &numRows); err != nil {
		return
	}
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	triangle := make([][]int, numRows)
	for i := 0; i < numRows; i++ {
		row := make([]int, i+1)
		row[0], row[i] = 1, 1
		for j := 1; j < i; j++ {
			row[j] = triangle[i-1][j-1] + triangle[i-1][j]
		}
		triangle[i] = row
		for j, v := range row {
			if j > 0 {
				fmt.Fprint(out, " ")
			}
			fmt.Fprint(out, v)
		}
		fmt.Fprintln(out)
	}
}
$go$),
    ('01H10000000000000000RP0082', $sl$pascals-triangle$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    data = sys.stdin.read().split()
    if not data:
        return
    num_rows = int(data[0])
    triangle = []
    for i in range(num_rows):
        row = [1] * (i + 1)
        for j in range(1, i):
            row[j] = triangle[i - 1][j - 1] + triangle[i - 1][j]
        triangle.append(row)
    sys.stdout.write("\n".join(" ".join(map(str, r)) for r in triangle) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0083', $sl$house-robber$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	var prev2, prev1 int64
	for i := 0; i < n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		cur := prev1
		if prev2+x > cur {
			cur = prev2 + x
		}
		prev2, prev1 = prev1, cur
	}
	fmt.Println(prev1)
}
$go$),
    ('01H10000000000000000RP0083', $sl$house-robber$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.buffer.read().split()))
    if not tokens:
        return
    n = tokens[0]
    prev2, prev1 = 0, 0
    for x in tokens[1 : 1 + n]:
        prev2, prev1 = prev1, max(prev1, prev2 + x)
    print(prev1)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0084', $sl$perfect-squares$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"math"
	"os"
)

func isSquare(x int) bool {
	r := int(math.Sqrt(float64(x)))
	return r*r == x
}

func numSquares(n int) int {
	if isSquare(n) {
		return 1
	}
	m := n
	for m%4 == 0 {
		m /= 4
	}
	if m%8 == 7 {
		return 4
	}
	for i := 1; i*i <= n; i++ {
		if isSquare(n - i*i) {
			return 2
		}
	}
	return 3
}

func main() {
	var n int
	if _, err := fmt.Fscan(os.Stdin, &n); err != nil {
		return
	}
	fmt.Println(numSquares(n))
}
$go$),
    ('01H10000000000000000RP0084', $sl$perfect-squares$sl$, 'optimal', 'python', $py$import math
import sys


def is_square(x: int) -> bool:
    r = math.isqrt(x)
    return r * r == x


def solve(n: int) -> int:
    if is_square(n):
        return 1
    m = n
    while m % 4 == 0:
        m //= 4
    if m % 8 == 7:
        return 4
    i = 1
    while i * i <= n:
        if is_square(n - i * i):
            return 2
        i += 1
    return 3


def main() -> None:
    data = sys.stdin.read().split()
    if not data:
        return
    print(solve(int(data[0])))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0085', $sl$coin-change$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m, amount int
	if _, err := fmt.Fscan(in, &m, &amount); err != nil {
		return
	}
	coins := make([]int, m)
	for i := 0; i < m; i++ {
		fmt.Fscan(in, &coins[i])
	}
	inf := amount + 1
	dp := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		dp[i] = inf
	}
	for _, c := range coins {
		if c > amount {
			continue
		}
		for x := c; x <= amount; x++ {
			if dp[x-c]+1 < dp[x] {
				dp[x] = dp[x-c] + 1
			}
		}
	}
	if dp[amount] >= inf {
		fmt.Println(-1)
		return
	}
	fmt.Println(dp[amount])
}
$go$),
    ('01H10000000000000000RP0085', $sl$coin-change$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.buffer.read().split()))
    if not tokens:
        return
    m, amount = tokens[0], tokens[1]
    coins = tokens[2 : 2 + m]
    inf = amount + 1
    dp = [inf] * (amount + 1)
    dp[0] = 0
    for c in coins:
        if c > amount:
            continue
        for x in range(c, amount + 1):
            cand = dp[x - c] + 1
            if cand < dp[x]:
                dp[x] = cand
    print(dp[amount] if dp[amount] < inf else -1)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0086', $sl$word-break$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var s string
	var m int
	if _, err := fmt.Fscan(in, &s, &m); err != nil {
		return
	}
	words := make(map[string]struct{}, m)
	maxLen := 0
	for i := 0; i < m; i++ {
		var w string
		fmt.Fscan(in, &w)
		words[w] = struct{}{}
		if len(w) > maxLen {
			maxLen = len(w)
		}
	}
	n := len(s)
	dp := make([]bool, n+1)
	dp[0] = true
	for i := 1; i <= n; i++ {
		start := i - maxLen
		if start < 0 {
			start = 0
		}
		for j := start; j < i; j++ {
			if dp[j] {
				if _, ok := words[s[j:i]]; ok {
					dp[i] = true
					break
				}
			}
		}
	}
	if dp[n] {
		fmt.Println("true")
	} else {
		fmt.Println("false")
	}
}
$go$),
    ('01H10000000000000000RP0086', $sl$word-break$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    s = tokens[0]
    m = int(tokens[1])
    words = set(tokens[2 : 2 + m])
    max_len = max((len(w) for w in words), default=0)
    n = len(s)
    dp = [False] * (n + 1)
    dp[0] = True
    for i in range(1, n + 1):
        start = max(0, i - max_len)
        for j in range(start, i):
            if dp[j] and s[j:i] in words:
                dp[i] = True
                break
    print("true" if dp[n] else "false")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0087', $sl$longest-increasing-subsequence$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	tails := make([]int, 0, n)
	for i := 0; i < n; i++ {
		var x int
		fmt.Fscan(in, &x)
		idx := sort.SearchInts(tails, x)
		if idx == len(tails) {
			tails = append(tails, x)
		} else {
			tails[idx] = x
		}
	}
	fmt.Println(len(tails))
}
$go$),
    ('01H10000000000000000RP0087', $sl$longest-increasing-subsequence$sl$, 'optimal', 'python', $py$import bisect
import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.buffer.read().split()))
    if not tokens:
        return
    n = tokens[0]
    tails = []
    for x in tokens[1 : 1 + n]:
        idx = bisect.bisect_left(tails, x)
        if idx == len(tails):
            tails.append(x)
        else:
            tails[idx] = x
    print(len(tails))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0088', $sl$maximum-product-subarray$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil || n == 0 {
		return
	}
	var first int64
	fmt.Fscan(in, &first)
	curMax, curMin, ans := first, first, first
	for i := 1; i < n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		if x < 0 {
			curMax, curMin = curMin, curMax
		}
		if x > curMax*x {
			curMax = x
		} else {
			curMax = curMax * x
		}
		if x < curMin*x {
			curMin = x
		} else {
			curMin = curMin * x
		}
		if curMax > ans {
			ans = curMax
		}
	}
	fmt.Println(ans)
}
$go$),
    ('01H10000000000000000RP0088', $sl$maximum-product-subarray$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = list(map(int, sys.stdin.buffer.read().split()))
    if not tokens:
        return
    n = tokens[0]
    nums = tokens[1 : 1 + n]
    cur_max = cur_min = ans = nums[0]
    for x in nums[1:]:
        if x < 0:
            cur_max, cur_min = cur_min, cur_max
        cur_max = max(x, cur_max * x)
        cur_min = min(x, cur_min * x)
        if cur_max > ans:
            ans = cur_max
    print(ans)


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0089', $sl$partition-equal-subset-sum$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func canPartition(nums []int) bool {
	total, maxVal := 0, 0
	for _, x := range nums {
		total += x
		if x > maxVal {
			maxVal = x
		}
	}
	if total%2 != 0 {
		return false
	}
	target := total / 2
	if maxVal > target {
		return false
	}
	dp := make([]bool, target+1)
	dp[0] = true
	for _, x := range nums {
		for s := target; s >= x; s-- {
			if dp[s-x] {
				dp[s] = true
			}
		}
		if dp[target] {
			return true
		}
	}
	return dp[target]
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &nums[i])
	}
	if canPartition(nums) {
		fmt.Println("true")
	} else {
		fmt.Println("false")
	}
}
$go$),
    ('01H10000000000000000RP0089', $sl$partition-equal-subset-sum$sl$, 'optimal', 'python', $py$import sys


def can_partition(nums) -> bool:
    total = sum(nums)
    if total % 2 != 0:
        return False
    target = total // 2
    if max(nums) > target:
        return False
    bits = 1
    mask = (1 << (target + 1)) - 1
    for x in nums:
        bits = (bits | (bits << x)) & mask
    return bool((bits >> target) & 1)


def main() -> None:
    tokens = list(map(int, sys.stdin.buffer.read().split()))
    if not tokens:
        return
    n = tokens[0]
    nums = tokens[1 : 1 + n]
    print("true" if can_partition(nums) else "false")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0090', $sl$longest-valid-parentheses$sl$, 'optimal', 'go', $go$package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func longestValidParentheses(s string) int {
	n := len(s)
	dp := make([]int, n)
	ans := 0
	for i := 1; i < n; i++ {
		if s[i] == ')' {
			if s[i-1] == '(' {
				dp[i] = 2
				if i >= 2 {
					dp[i] += dp[i-2]
				}
			} else {
				prev := i - dp[i-1] - 1
				if prev >= 0 && s[prev] == '(' {
					dp[i] = dp[i-1] + 2
					if prev >= 1 {
						dp[i] += dp[prev-1]
					}
				}
			}
			if dp[i] > ans {
				ans = dp[i]
			}
		}
	}
	return ans
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	s := strings.TrimSpace(string(raw))
	fmt.Println(longestValidParentheses(s))
}
$go$),
    ('01H10000000000000000RP0090', $sl$longest-valid-parentheses$sl$, 'optimal', 'python', $py$import sys


def longest_valid_parentheses(s: str) -> int:
    n = len(s)
    dp = [0] * n
    ans = 0
    for i in range(1, n):
        if s[i] == ")":
            if s[i - 1] == "(":
                dp[i] = (dp[i - 2] if i >= 2 else 0) + 2
            else:
                prev = i - dp[i - 1] - 1
                if prev >= 0 and s[prev] == "(":
                    dp[i] = dp[i - 1] + 2 + (dp[prev - 1] if prev >= 1 else 0)
            if dp[i] > ans:
                ans = dp[i]
    return ans


def main() -> None:
    s = sys.stdin.read().strip()
    print(longest_valid_parentheses(s))


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0091', $sl$unique-paths$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

const mod = 1000000007

func main() {
	in := bufio.NewReader(os.Stdin)
	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil {
		return
	}
	if m < n {
		m, n = n, m
	}
	dp := make([]int, n)
	for j := range n {
		dp[j] = 1
	}
	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			dp[j] = (dp[j] + dp[j-1]) % mod
		}
	}
	fmt.Println(dp[n-1])
}
$go$),
    ('01H10000000000000000RP0091', $sl$unique-paths$sl$, 'optimal', 'python', $py$import sys

MOD = 1000000007


def main() -> None:
    tokens = sys.stdin.read().split()
    if len(tokens) < 2:
        return
    m, n = int(tokens[0]), int(tokens[1])
    if m < n:
        m, n = n, m
    dp = [1] * n
    for _ in range(1, m):
        for j in range(1, n):
            dp[j] = (dp[j] + dp[j - 1]) % MOD
    sys.stdout.write(f"{dp[n - 1]}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0092', $sl$minimum-path-sum$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil {
		return
	}
	dp := make([]int64, n)
	for i := range m {
		for j := range n {
			var v int64
			fmt.Fscan(in, &v)
			if i == 0 && j == 0 {
				dp[0] = v
			} else if i == 0 {
				dp[j] = dp[j-1] + v
			} else if j == 0 {
				dp[0] += v
			} else {
				best := dp[j]
				if dp[j-1] < best {
					best = dp[j-1]
				}
				dp[j] = best + v
			}
		}
	}
	fmt.Println(dp[n-1])
}
$go$),
    ('01H10000000000000000RP0092', $sl$minimum-path-sum$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if len(tokens) < 2:
        return
    m, n = int(tokens[0]), int(tokens[1])
    dp = [0] * n
    idx = 2
    for i in range(m):
        for j in range(n):
            val = int(tokens[idx])
            idx += 1
            if i == 0 and j == 0:
                dp[0] = val
            elif i == 0:
                dp[j] = dp[j - 1] + val
            elif j == 0:
                dp[0] = dp[0] + val
            else:
                dp[j] = (dp[j] if dp[j] < dp[j - 1] else dp[j - 1]) + val
    sys.stdout.write(f"{dp[n - 1]}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0093', $sl$longest-palindromic-substring$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func longestPalindromeACM(s string) string {
	n := len(s)
	bestStart, bestLen := 0, 1
	expand := func(l, r int) {
		for l >= 0 && r < n && s[l] == s[r] {
			l--
			r++
		}
		start := l + 1
		length := r - l - 1
		if length > bestLen || (length == bestLen && start < bestStart) {
			bestLen = length
			bestStart = start
		}
	}
	for i := range n {
		expand(i, i)
		expand(i, i+1)
	}
	return s[bestStart : bestStart+bestLen]
}

func main() {
	in := bufio.NewReader(os.Stdin)
	var s string
	if _, err := fmt.Fscan(in, &s); err != nil {
		return
	}
	fmt.Println(longestPalindromeACM(s))
}
$go$),
    ('01H10000000000000000RP0093', $sl$longest-palindromic-substring$sl$, 'optimal', 'python', $py$import sys


def longest_palindrome(s: str) -> str:
    n = len(s)
    best_start = 0
    best_len = 1

    def expand(l: int, r: int) -> None:
        nonlocal best_start, best_len
        while l >= 0 and r < n and s[l] == s[r]:
            l -= 1
            r += 1
        start = l + 1
        length = r - l - 1
        if length > best_len or (length == best_len and start < best_start):
            best_len = length
            best_start = start

    for i in range(n):
        expand(i, i)
        expand(i, i + 1)
    return s[best_start : best_start + best_len]


def main() -> None:
    s = sys.stdin.read().strip()
    if not s:
        return
    sys.stdout.write(longest_palindrome(s) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0094', $sl$longest-common-subsequence$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var s1, s2 string
	if _, err := fmt.Fscan(in, &s1, &s2); err != nil {
		return
	}
	if len(s1) < len(s2) {
		s1, s2 = s2, s1
	}
	n := len(s2)
	dp := make([]int, n+1)
	for i := range len(s1) {
		prev := 0
		for j := 1; j <= n; j++ {
			cur := dp[j]
			if s1[i] == s2[j-1] {
				dp[j] = prev + 1
			} else if dp[j-1] > dp[j] {
				dp[j] = dp[j-1]
			}
			prev = cur
		}
	}
	fmt.Println(dp[n])
}
$go$),
    ('01H10000000000000000RP0094', $sl$longest-common-subsequence$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if len(tokens) < 2:
        return
    s1, s2 = tokens[0], tokens[1]
    if len(s1) < len(s2):
        s1, s2 = s2, s1
    n = len(s2)
    dp = [0] * (n + 1)
    for c1 in s1:
        prev = 0
        for j, c2 in enumerate(s2, 1):
            cur = dp[j]
            if c1 == c2:
                dp[j] = prev + 1
            elif dp[j - 1] > dp[j]:
                dp[j] = dp[j - 1]
            prev = cur
    sys.stdout.write(f"{dp[n]}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0095', $sl$edit-distance$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var w1, w2 string
	if _, err := fmt.Fscan(in, &w1, &w2); err != nil {
		return
	}
	n := len(w2)
	dp := make([]int, n+1)
	for j := range n + 1 {
		dp[j] = j
	}
	for i := 1; i <= len(w1); i++ {
		prev := dp[0]
		dp[0] = i
		for j := 1; j <= n; j++ {
			cur := dp[j]
			if w1[i-1] == w2[j-1] {
				dp[j] = prev
			} else {
				best := dp[j]
				if dp[j-1] < best {
					best = dp[j-1]
				}
				if prev < best {
					best = prev
				}
				dp[j] = best + 1
			}
			prev = cur
		}
	}
	fmt.Println(dp[n])
}
$go$),
    ('01H10000000000000000RP0095', $sl$edit-distance$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if len(tokens) < 2:
        return
    w1, w2 = tokens[0], tokens[1]
    n = len(w2)
    dp = list(range(n + 1))
    for i, c1 in enumerate(w1, 1):
        prev = dp[0]
        dp[0] = i
        for j, c2 in enumerate(w2, 1):
            cur = dp[j]
            if c1 == c2:
                dp[j] = prev
            else:
                best = dp[j] if dp[j] < dp[j - 1] else dp[j - 1]
                if prev < best:
                    best = prev
                dp[j] = best + 1
            prev = cur
    sys.stdout.write(f"{dp[n]}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0096', $sl$single-number$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	ans := 0
	for range n {
		var x int
		fmt.Fscan(in, &x)
		ans ^= x
	}
	fmt.Println(ans)
}
$go$),
    ('01H10000000000000000RP0096', $sl$single-number$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    ans = 0
    for i in range(1, 1 + n):
        ans ^= int(tokens[i])
    sys.stdout.write(f"{ans}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0097', $sl$majority-element$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	cand, count := 0, 0
	for range n {
		var x int
		fmt.Fscan(in, &x)
		if count == 0 {
			cand = x
			count = 1
		} else if x == cand {
			count++
		} else {
			count--
		}
	}
	fmt.Println(cand)
}
$go$),
    ('01H10000000000000000RP0097', $sl$majority-element$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    cand = 0
    count = 0
    for i in range(1, 1 + n):
        x = int(tokens[i])
        if count == 0:
            cand = x
            count = 1
        elif x == cand:
            count += 1
        else:
            count -= 1
    sys.stdout.write(f"{cand}\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0098', $sl$sort-colors$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	low, mid, high := 0, 0, n-1
	for mid <= high {
		if nums[mid] == 0 {
			nums[low], nums[mid] = nums[mid], nums[low]
			low++
			mid++
		} else if nums[mid] == 1 {
			mid++
		} else {
			nums[mid], nums[high] = nums[high], nums[mid]
			high--
		}
	}
	out := make([]string, n)
	for i, v := range nums {
		out[i] = strconv.Itoa(v)
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0098', $sl$sort-colors$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    nums = [int(tokens[1 + i]) for i in range(n)]
    low, mid, high = 0, 0, n - 1
    while mid <= high:
        if nums[mid] == 0:
            nums[low], nums[mid] = nums[mid], nums[low]
            low += 1
            mid += 1
        elif nums[mid] == 1:
            mid += 1
        else:
            nums[mid], nums[high] = nums[high], nums[mid]
            high -= 1
    sys.stdout.write(" ".join(map(str, nums)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0099', $sl$next-permutation$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n)
	for i := range n {
		fmt.Fscan(in, &nums[i])
	}
	i := n - 2
	for i >= 0 && nums[i] >= nums[i+1] {
		i--
	}
	if i >= 0 {
		j := n - 1
		for nums[j] <= nums[i] {
			j--
		}
		nums[i], nums[j] = nums[j], nums[i]
	}
	for l, r := i+1, n-1; l < r; l, r = l+1, r-1 {
		nums[l], nums[r] = nums[r], nums[l]
	}
	out := make([]string, n)
	for idx, v := range nums {
		out[idx] = strconv.Itoa(v)
	}
	fmt.Println(strings.Join(out, " "))
}
$go$),
    ('01H10000000000000000RP0099', $sl$next-permutation$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    nums = [int(tokens[1 + i]) for i in range(n)]
    i = n - 2
    while i >= 0 and nums[i] >= nums[i + 1]:
        i -= 1
    if i >= 0:
        j = n - 1
        while nums[j] <= nums[i]:
            j -= 1
        nums[i], nums[j] = nums[j], nums[i]
    l, r = i + 1, n - 1
    while l < r:
        nums[l], nums[r] = nums[r], nums[l]
        l += 1
        r -= 1
    sys.stdout.write(" ".join(map(str, nums)) + "\n")


if __name__ == "__main__":
    main()
$py$),
    ('01H10000000000000000RG0100', $sl$find-the-duplicate-number$sl$, 'optimal', 'go', $go$package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	nums := make([]int, n+1)
	for i := range n + 1 {
		fmt.Fscan(in, &nums[i])
	}
	slow, fast := nums[0], nums[nums[0]]
	for slow != fast {
		slow = nums[slow]
		fast = nums[nums[fast]]
	}
	slow = 0
	for slow != fast {
		slow = nums[slow]
		fast = nums[fast]
	}
	fmt.Println(slow)
}
$go$),
    ('01H10000000000000000RP0100', $sl$find-the-duplicate-number$sl$, 'optimal', 'python', $py$import sys


def main() -> None:
    tokens = sys.stdin.read().split()
    if not tokens:
        return
    n = int(tokens[0])
    nums = [int(tokens[1 + i]) for i in range(n + 1)]
    slow = nums[0]
    fast = nums[nums[0]]
    while slow != fast:
        slow = nums[slow]
        fast = nums[nums[fast]]
    slow = 0
    while slow != fast:
        slow = nums[slow]
        fast = nums[fast]
    sys.stdout.write(f"{slow}\n")


if __name__ == "__main__":
    main()
$py$)
) AS rs(id, slug, kind, lang, code)
JOIN hot100_seed seed ON seed.slug = rs.slug
JOIN problem p ON p.id = seed.id AND p.current_version_id = seed.version_id
ON CONFLICT DO NOTHING;

-- 为所有匹配 slug 的已发布版本幂等写入 L1/L2/L4 静态渐进提示。
INSERT INTO problem_hint (problem_version_id, level, content)
SELECT p.current_version_id, h.level, h.content
FROM (VALUES
    ($sl$two-sum$sl$, 1, $ht$考点是哈希表查补数，目标时间复杂度 $O(n)$、空间复杂度 $O(n)$。$ht$),
    ($sl$two-sum$sl$, 2, $ht$确定一个元素 $a_i$ 时，合法搭档必须是值为 $\text{target} - a_i$ 的下标 $j > i$；为保证 $(i, j)$ 字典序最小，可从右向左遍历，使哈希表始终记录每个值在右侧出现的最小下标。$ht$),
    ($sl$two-sum$sl$, 4, $ht$1. 初始化空哈希表 `seen` 记录数值到最小右侧下标的映射；2. 下标 `i` 从 `n-1` 倒序遍历到 `0`，若 `target - nums[i]` 在 `seen` 中则更新答案 `(i, seen[target - nums[i]])`；3. 将 `seen[nums[i]]` 更新为 `i`，遍历结束后输出最小的一对或 `-1`。$ht$),
    ($sl$group-anagrams$sl$, 1, $ht$考点是哈希表分组与字符频次签名，目标时间复杂度 $O(n \cdot L + n \log n)$（$L$ 为字符串平均长度）。$ht$),
    ($sl$group-anagrams$sl$, 2, $ht$两个小写字符串互为字母异位词，当且仅当它们长度为 $26$ 的字母频次向量完全相同（或排序后的字符串相等）；将该签名作为哈希表键即可聚拢同组字符串。$ht$),
    ($sl$group-anagrams$sl$, 4, $ht$1. 为每个字符串统计 $26$ 个小写字母的出现次数，生成不可变键（元组或定长数组）；2. 将原字符串追加到哈希表对应键的列表中；3. 对每组内字符串排序，再按各组首串字典序排序后输出。$ht$),
    ($sl$longest-consecutive-sequence$sl$, 1, $ht$考点是哈希集合与序列起点判定，目标时间复杂度 $O(n)$、空间复杂度 $O(n)$。$ht$),
    ($sl$longest-consecutive-sequence$sl$, 2, $ht$只有在集合中不存在 `x - 1` 的元素 `x` 才是某段极长连续序列的左端点；遍历去重后的集合并只从左端点向右统计长度，每个元素至多被访问两次。$ht$),
    ($sl$longest-consecutive-sequence$sl$, 4, $ht$1. 将全部数字放入哈希集合 `s` 自动去重；2. 遍历 `s` 中每个元素 `x`，若 `x - 1` 在 `s` 中则跳过；3. 否则不断递增 `y = x + 1` 直到 `y` 不在 `s` 中，用 `y - x` 更新最大长度。$ht$),
    ($sl$move-zeroes$sl$, 1, $ht$考点是同向快慢双指针与原地保序交换，目标时间复杂度 $O(n)$、额外空间复杂度 $O(1)$。$ht$),
    ($sl$move-zeroes$sl$, 2, $ht$维护不变量：区间 `[0, slow)` 内全部是已就位的非零元素（保持原相对顺序），`[slow, fast)` 内全部是 `0`。每当 `fast` 遇到非零元素，就与 `slow` 交换并右移 `slow`。$ht$),
    ($sl$move-zeroes$sl$, 4, $ht$1. 初始化 `slow = 0`；2. `fast` 从 `0` 遍历到 `n - 1`，若 `nums[fast] != 0`，则交换 `nums[slow]` 与 `nums[fast]` 并令 `slow += 1`；3. 遍历结束后所有 `0` 自然归集到数组末尾。$ht$),
    ($sl$container-with-most-water$sl$, 1, $ht$考点是相向双指针与贪心缩减搜索空间，目标时间复杂度 $O(n)$、空间复杂度 $O(1)$。$ht$),
    ($sl$container-with-most-water$sl$, 2, $ht$容器水量由较短边决定：若固定较短边而向内移动较长边，宽度减小且高度上限不会增加，面积必然变小；因此每次只需舍弃较短一侧并向内移动指针，不会漏掉最优解。$ht$),
    ($sl$container-with-most-water$sl$, 4, $ht$1. 初始化双指针 `l = 0, r = n - 1` 与 `best = 0`；2. 循环计算当前面积 `min(h[l], h[r]) * (r - l)` 并更新 `best`；3. 若 `h[l] < h[r]` 则 `l += 1`，否则 `r -= 1`，直到 `l >= r`。$ht$),
    ($sl$three-sum$sl$, 1, $ht$考点是排序 + 固定首元素后的相向双指针去重，目标时间复杂度 $O(n^2)$、辅助空间复杂度 $O(1)$（不计返回结果）。$ht$),
    ($sl$three-sum$sl$, 2, $ht$先将数组升序排序，再枚举最小元素 `nums[i]`；由于数组有序，剩余两数和只需在 `(i, n - 1]` 区间用相向双指针查找，并通过跳过相邻相等元素同时完成三元组内部和跨组去重。$ht$),
    ($sl$three-sum$sl$, 4, $ht$1. 对 `nums` 升序排序；2. 外层枚举 `i`（跳过 `nums[i] == nums[i-1]`，若 `nums[i] > 0` 提前结束）；3. 内层设 `l = i+1, r = n-1`，依三数之和与 `0` 的大小关系移动指针，命中时记录三元组并跳过左右重复值。$ht$),
    ($sl$trapping-rain-water$sl$, 1, $ht$考点是相向双指针（或单调栈/前后缀最大值），最优空间解法时间复杂度 $O(n)$、空间复杂度 $O(1)$。$ht$),
    ($sl$trapping-rain-water$sl$, 2, $ht$每个位置能接的水量等于左右两侧最高柱子的较小值减去自身高度；当 `height[l] <= height[r]` 时，位置 `l` 的瓶颈必然由 `left_max` 决定（因右侧已有不低于 `height[l]` 的柱子兜底）。$ht$),
    ($sl$trapping-rain-water$sl$, 4, $ht$1. 维护双指针 `l = 0, r = n - 1` 及当前左、右最大高度 `left_max, right_max`；2. 若 `height[l] <= height[r]`，用 `left_max` 结算 `l` 处积水并右移 `l`；3. 否则用 `right_max` 结算 `r` 处积水并左移 `r`，直到两指针相遇。$ht$),
    ($sl$longest-substring-without-repeating$sl$, 1, $ht$考点是滑动窗口与字符最近位置哈希映射，目标时间复杂度 $O(|s|)$、空间复杂度 $O(|\Sigma|)$。$ht$),
    ($sl$longest-substring-without-repeating$sl$, 2, $ht$维护无重复字符的滑动窗口 `[left, right]`；当右端点字符 `s[right]` 上次出现在当前窗口内部（即 `last[s[right]] >= left`）时，只需将 `left` 直接跳到 `last[s[right]] + 1`。$ht$),
    ($sl$longest-substring-without-repeating$sl$, 4, $ht$1. 初始化所有字符上次出现下标为 `-1`，设 `left = 0, best = 0`；2. 右指针 `right` 从 `0` 扫到末尾，若当前字符上次位置 `>= left`，则令 `left = last[c] + 1`；3. 更新 `last[c] = right` 并用 `right - left + 1` 更新 `best`。$ht$),
    ($sl$find-all-anagrams-in-a-string$sl$, 1, $ht$考点是定长滑动窗口与 $26$ 维字符频次数组比较，目标时间复杂度 $O(|s| + |p|)$、空间复杂度 $O(1)$。$ht$),
    ($sl$find-all-anagrams-in-a-string$sl$, 2, $ht$长度固定为 $|p|$ 的子串是否为 $p$ 的异位词，等价于两者长度为 $26$ 的小写字母计数数组是否完全相等；窗口向右移动一格时只需加一个新字符、减一个旧字符。$ht$),
    ($sl$find-all-anagrams-in-a-string$sl$, 4, $ht$1. 若 $|s| < |p|$ 直接返回空；2. 统计 `p` 的频次 `need` 及 `s` 前 $|p|$ 个字符的频次 `win`；3. 窗口右滑时增量更新 `win`，每次 `win == need` 时记录左端点下标 `i - |p| + 1`。$ht$),
    ($sl$subarray-sum-equals-k$sl$, 1, $ht$考点是前缀和与哈希表频次统计，目标时间复杂度 $O(n)$、空间复杂度 $O(n)$。$ht$),
    ($sl$subarray-sum-equals-k$sl$, 2, $ht$子数组 `[l, r]` 的和等于 `pref[r] - pref[l - 1]`；固定右端点 `r` 时，只需统计在 `r` 之前有多少个前缀和恰好等于 `pref[r] - k`，注意初始需预置 `cnt[0] = 1`。$ht$),
    ($sl$subarray-sum-equals-k$sl$, 4, $ht$1. 初始化哈希表 `cnt = {0: 1}`，前缀和 `pref = 0` 与答案 `ans = 0`；2. 遍历每个元素累加 `pref`，将 `cnt[pref - k]` 计入 `ans`；3. 再将 `cnt[pref]` 加 `1`（确保统计的是非空子数组）。$ht$),
    ($sl$sliding-window-maximum$sl$, 1, $ht$暴力枚举每个窗口需 O(nk) 时间。思考窗口右移一格时，哪些旧元素永远不可能再成为当前或后续窗口的最大值。$ht$),
    ($sl$sliding-window-maximum$sl$, 2, $ht$如果窗口内下标 i < j 且 nums[i] <= nums[j]，那么只要 nums[i] 还在窗口里，nums[j] 也一定在，nums[i] 就绝无机会成为最大值，可以直接淘汰。$ht$),
    ($sl$sliding-window-maximum$sl$, 4, $ht$维护一个存储下标的双端队列，保持队列对应元素严格单调递减。每次加入新下标前弹出队尾所有小于等于当前值的下标，检查队首是否滑出窗口左边界，窗口形成后队首即为当前最大值。$ht$),
    ($sl$minimum-window-substring$sl$, 1, $ht$问题要求在字符串 s 中寻找包含 t 全部字符（含重复次数）的最短连续区间，具有明显的单调窗口扩张与收缩特性。$ht$),
    ($sl$minimum-window-substring$sl$, 2, $ht$先右移右指针扩大窗口直到覆盖 t 的全部字符需求；一旦满足条件，就不断右移左指针尽量缩短窗口，同时记录合法窗口的最短长度。$ht$),
    ($sl$minimum-window-substring$sl$, 4, $ht$用定长数组统计 t 中每个字符的目标次数以及当前窗口内的出现次数，并用一个变量记录已达标的字符种类数。当达标种类数等于 t 的不同字符数时尝试收缩左边界，仅当新长度严格小于历史最优长度时更新答案，即可确保平局时保留起始下标最小的子串。$ht$),
    ($sl$maximum-subarray$sl$, 1, $ht$考虑以每个位置 i 结尾的所有连续子数组，它们的和只取决于前面一段的最大前缀贡献。$ht$),
    ($sl$maximum-subarray$sl$, 2, $ht$设 dp[i] 表示以 nums[i] 结尾的最大连续子数组和。如果 dp[i-1] 是负数，加上它只会拖累当前元素，不如直接从 nums[i] 重新开始。$ht$),
    ($sl$maximum-subarray$sl$, 4, $ht$维护状态 cur = max(nums[i], cur + nums[i])，并用 best 实时取最大值。初始化 cur = best = nums[0]，这样可以自然处理全为负数和 n=1 的情况，同时注意用 64 位整数累加。$ht$),
    ($sl$merge-intervals$sl$, 1, $ht$如果区间是无序的，判断任意两个区间是否重叠会很麻烦。先把区间按左端点排好序会发生什么？$ht$),
    ($sl$merge-intervals$sl$, 2, $ht$按左端点升序排序后，所有能和当前合并区间重叠的区间必然连续出现。只需比较下一个区间的左端点与当前已合并区间的右端点即可。$ht$),
    ($sl$merge-intervals$sl$, 4, $ht$排序后维护结果列表 merged。遍历每个区间 [l, r]，若 l <= merged[-1][1]（包含端点相等和完全被包含的情况），将 merged[-1][1] 更新为 max(merged[-1][1], r)；否则将 [l, r] 作为新区间追加到末尾。$ht$),
    ($sl$rotate-array$sl$, 1, $ht$向右轮转 n 步会让数组恢复原样，因此真正有效的位移步数是 k mod n。$ht$),
    ($sl$rotate-array$sl$, 2, $ht$整体将数组逆序后，原本位于末尾的 k 个元素会来到数组最前面，只是它们内部顺序也颠倒了；前后两段内部各自再翻转一次即可复原。$ht$),
    ($sl$rotate-array$sl$, 4, $ht$令 k %= len(nums)。若 k > 0，依次对闭区间 [0, n-1]、[0, k-1]、[k, n-1] 使用双指针原地交换元素进行翻转，即可做到 O(n) 时间与 O(1) 额外空间。$ht$),
    ($sl$product-of-array-except-self$sl$, 1, $ht$除 nums[i] 之外所有元素的乘积，可以拆成 i 左侧所有元素之积与 i 右侧所有元素之积的乘积。$ht$),
    ($sl$product-of-array-except-self$sl$, 2, $ht$先从左到右遍历一次把每个位置左侧的前缀积写入答案数组，再从右到左遍历一次用一个变量累乘后缀积并乘到答案数组对应位置上。$ht$),
    ($sl$product-of-array-except-self$sl$, 4, $ht$对每次乘法和初始元素都先规范化到 [0, 10^9 + 6] 并在 64 位整数下取模 (x % mod + mod) % mod，这样既避免了除零和负模问题，也满足 O(n) 时间与 O(1) 额外空间要求。$ht$),
    ($sl$first-missing-positive$sl$, 1, $ht$对于长度为 n 的数组，如果 1 到 n 全部出现，答案是 n+1；否则答案一定在 1 到 n 之间。大于 n 或非正的数都不会成为直接的占位候选。$ht$),
    ($sl$first-missing-positive$sl$, 2, $ht$把原数组本身当作哈希表：凡是满足 1 <= x <= n 的元素 x，它理应坐落在下标 x-1 的位置上。$ht$),
    ($sl$first-missing-positive$sl$, 4, $ht$遍历每个位置 i，当 1 <= nums[i] <= n 且 nums[nums[i]-1] != nums[i] 时不断交换 nums[i] 与 nums[nums[i]-1]。最后再扫一遍，首个满足 nums[i] != i+1 的位置即对应缺失的最小正数 i+1，若全部对齐则返回 n+1。$ht$),
    ($sl$set-matrix-zeroes$sl$, 1, $ht$如果边扫描边清零，新清出来的 0 会干扰后续判断哪些行列原本就有 0；因此需要先记录标记，再统一清零。$ht$),
    ($sl$set-matrix-zeroes$sl$, 2, $ht$可以用 O(m+n) 的布尔数组记录每行每列是否含 0；如果想把额外空间降到 O(1)，可以借用矩阵自身的第一行和第一列来存这些标记。$ht$),
    ($sl$set-matrix-zeroes$sl$, 4, $ht$先用两个布尔变量 row0 和 col0 记录首行和首列原本是否含 0，再扫描子矩阵 [1..m-1][1..n-1]，遇到 0 就把 matrix[i][0] 和 matrix[0][j] 设为 0。随后依据首行首列标记清零子矩阵，最后按 row0、col0 处理首行首列。$ht$),
    ($sl$spiral-matrix$sl$, 1, $ht$把螺旋遍历拆成由外向内的一圈圈矩形边框，每一圈都按“上行左到右、右列上到下、下行右到左、左列下到上”四个方向前进。$ht$),
    ($sl$spiral-matrix$sl$, 2, $ht$每走完一条边就把对应边界向内收缩一格。最内层可能只剩单行或单列，因此走下行和左列之前要先检查上下、左右边界是否仍未交错。$ht$),
    ($sl$spiral-matrix$sl$, 4, $ht$初始化 top=0, bottom=m-1, left=0, right=n-1。循环条件为 top <= bottom 且 left <= right：先扫 top 行并 top++，再扫 right 列并 right--；若仍有 top <= bottom 才扫 bottom 行并 bottom--，若仍有 left <= right 才扫 left 列并 left++。$ht$),
    ($sl$rotate-image$sl$, 1, $ht$顺时针旋转 90 度后，原来的第 i 行第 j 列元素会落到第 j 行第 n-1-i 列。直接做四元组轮换容易写错下标，有没有更简单的两步分解？$ht$),
    ($sl$rotate-image$sl$, 2, $ht$矩阵先沿主对角线转置（(i, j) 变成 (j, i)），再把每一行左右翻转（(j, i) 变成 (j, n-1-i)），恰好就是顺时针旋转 90 度的坐标变换。$ht$),
    ($sl$rotate-image$sl$, 4, $ht$第一遍只遍历上三角 i < j，交换 matrix[i][j] 与 matrix[j][i] 完成原地转置；第二遍对每一行用双指针从两端向中间交换完成水平翻转。$ht$),
    ($sl$search-a-2d-matrix-ii$sl$, 1, $ht$暴力枚举是 O(mn)，对每行分别二分查找是 O(m log n)。观察矩阵左上和右下角都只能同时单向增大或减小，试试从另外两个角落（右上角或左下角）出发，看看每次比较能排除掉什么？$ht$),
    ($sl$search-a-2d-matrix-ii$sl$, 2, $ht$以右上角 (0, n - 1) 为例：它是当前所在行的最大值、同时也是当前所在列的最小值。若当前值大于 target，则这一列下面的元素全都大于 target，可以整列排除（列指针左移）；若当前值小于 target，则这一行左边的元素全都小于 target，可以整行排除（行指针下移）。$ht$),
    ($sl$search-a-2d-matrix-ii$sl$, 4, $ht$单次查询的时间复杂度为 O(m + n)，空间复杂度为 O(1)。注意矩阵允许存在相等元素，当 matrix[r][c] == target 时即可立即返回；同时务必保证下标边界 r < m 且 c >= 0，避免单行或单列矩阵越界。$ht$),
    ($sl$intersection-of-two-linked-lists$sl$, 1, $ht$如果两个链表长度不同，直接同步向后走无法同时到达交点。能不能让两个指针走过的总长度恰好相等，从而消除前缀长度差？$ht$),
    ($sl$intersection-of-two-linked-lists$sl$, 2, $ht$设链表 A 独有前缀长为 a、链表 B 独有前缀长为 b、公共后缀长为 c。指针 pA 先走 A 再从 headB 出发，指针 pB 先走 B 再从 headA 出发；当它们相遇时，各自恰好走过 a + c + b 步（若 c = 0 则同时走到 nil）。$ht$),
    ($sl$intersection-of-two-linked-lists$sl$, 4, $ht$时间复杂度 O(lenA + lenB + lenC)，空间复杂度 O(1)。切忌比较节点的 val（不同位置可能值相同），必须用节点对象引用/指针相等性判断；且当链表长度为 0 时要正确返回空值。$ht$),
    ($sl$reverse-linked-list$sl$, 1, $ht$反转链表的核心在于逐个修改节点的 next 指针，让原本指向后继的指针改为指向前驱。注意在修改当前节点指针前，需要先保存原本的后继节点。$ht$),
    ($sl$reverse-linked-list$sl$, 2, $ht$维护两个指针 prev（初始为空）和 cur（初始为 head）。每轮迭代先保存 nxt = cur.next，再令 cur.next = prev，随后整体后移：prev = cur，cur = nxt。当 cur 为空时，prev 即为新表头。$ht$),
    ($sl$reverse-linked-list$sl$, 4, $ht$迭代法时间复杂度 O(n)，空间复杂度 O(1)。若使用递归法在 n 较大时可能触发栈溢出（Python 默认递归深度约 1000），推荐优先使用迭代法；同时注意空链表应返回空指针并在 ACM 模式下输出 EMPTY。$ht$),
    ($sl$palindrome-linked-list$sl$, 1, $ht$把节点值复制到数组再用双指针首尾比较很容易实现，但需要 O(n) 额外空间。如何在不额外分配数组的前提下，从后向前读取链表后半段？$ht$),
    ($sl$palindrome-linked-list$sl$, 2, $ht$用快慢指针（fast 每次走两步、slow 每次走一步，条件为 fast.next 与 fast.next.next 均非空）找到前半段尾节点 slow；将 slow.next 开始的后半段链表原地反转，再从 head 和反转后的表头同步向后比对节点值。$ht$),
    ($sl$palindrome-linked-list$sl$, 4, $ht$总时间复杂度 O(n)，空间复杂度 O(1)。注意比较的循环终止条件应以反转后的后半段指针 p2 != nil 为准，这样无论链表节点数为奇数还是偶数都能正确处理中间节点；空链表和单节点直接返回 true。$ht$),
    ($sl$linked-list-cycle$sl$, 1, $ht$如果链表有环，一直沿着 next 走下去会陷入无限循环。想象两位速度不同的跑者在环形跑道上跑步，会发生什么？$ht$),
    ($sl$linked-list-cycle$sl$, 2, $ht$使用慢指针 slow（每次走 1 步）和快指针 fast（每次走 2 步），同时从 head 出发。每轮循环中 fast 相对 slow 的距离缩短 1 步，因此只要存在环，fast 必定在有限步内追上 slow（slow is fast / slow == fast）；若 fast 或 fast.next 先到达空指针，则无环。$ht$),
    ($sl$linked-list-cycle$sl$, 4, $ht$时间复杂度 O(n)，空间复杂度 O(1)。注意边界：空链表和单节点链表（含单节点自环 pos = 0 与无环 pos = -1）均需覆盖，且循环内必须先移动指针再比较相等性。$ht$),
    ($sl$linked-list-cycle-ii$sl$, 1, $ht$判断是否有环之后，如何仅用 O(1) 额外空间精确定位环的入口？设链表头到入环点距离为 a，入环点到快慢指针首次相遇点距离为 b，相遇点绕环回到入环点距离为 c，试试推导 fast 和 slow 走过的路程关系。$ht$),
    ($sl$linked-list-cycle-ii$sl$, 2, $ht$快指针走过的距离是慢指针的两倍：a + n(b + c) + b = 2(a + b)，化简得 a = (n - 1)(b + c) + c。这意味着从 head 出发的指针与从相遇点 slow 出发的指针同步每次走 1 步，最终必定恰好在入环节点相遇。$ht$),
    ($sl$linked-list-cycle-ii$sl$, 4, $ht$时间复杂度 O(n)，空间复杂度 O(1)。注意必须根据节点引用/指针找环入口而不能依据节点值（节点可能重复）；当环入口就是头节点（pos = 0）时，ptr 与 slow 初始即相等，第二阶段循环 0 次直接返回 head。$ht$),
    ($sl$merge-two-sorted-lists$sl$, 1, $ht$两条链表本身都已经有序，每次只需要比较两个当前表头节点的较小者，将其接到结果链表末尾即可。$ht$),
    ($sl$merge-two-sorted-lists$sl$, 2, $ht$创建一个哨兵哑节点 dummy，用尾指针 tail 指向当前结果末尾。循环比较 list1 和 list2 的节点值，把较小节点接到 tail.next 并推进对应指针；当其中一条链表耗尽时，直接将另一条剩余链表整体接到 tail.next。$ht$),
    ($sl$merge-two-sorted-lists$sl$, 4, $ht$迭代合并时间复杂度 O(n1 + n2)，空间复杂度 O(1)。注意任一链表为空或两条都为空的情况，若全部为空则输出 EMPTY（函数模式返回空指针）。$ht$),
    ($sl$add-two-numbers$sl$, 1, $ht$因为两个链表的头节点恰好对应数字的最低位（个位），所以从表头开始同步向右遍历就已经符合竖式加法从低位到高位的计算顺序。$ht$),
    ($sl$add-two-numbers$sl$, 2, $ht$维护进位变量 carry（初始为 0）与结果哑节点 dummy。只要 l1 非空、l2 非空或 carry > 0，就继续循环：累加当前存在的节点值与 carry，取 sum % 10 建新节点，并更新 carry = sum // 10。$ht$),
    ($sl$add-two-numbers$sl$, 4, $ht$时间复杂度 O(max(n1, n2))，空间复杂度 O(1)（不计返回链表）。务必把 carry > 0 写入循环条件，防止如 999 + 1 或 5 + 5 产生最高位进位时遗漏最后一位 1。$ht$),
    ($sl$remove-nth-node-from-end-of-list$sl$, 1, $ht$要想只遍历一遍链表就删除倒数第 n 个节点，需要找到它的前驱节点（即倒数第 n + 1 个节点）。如果删掉的是原本的头节点怎么办？$ht$),
    ($sl$remove-nth-node-from-end-of-list$sl$, 2, $ht$在 head 前挂一个哑节点 dummy，令快慢指针均从 dummy 出发。先让 fast 向前走 n + 1 步，再让 fast 和 slow 同步每次前进 1 步；当 fast 走到 nil 时，slow 恰好停在待删节点的前驱上，执行 slow.next = slow.next.next 并返回 dummy.next。$ht$),
    ($sl$remove-nth-node-from-end-of-list$sl$, 4, $ht$时间复杂度 O(len)，空间复杂度 O(1)。使用 dummy 可以统一处理删除头节点（k = len）、删除尾节点（k = 1）以及长度为 1 删除后变为空链表（输出 EMPTY）等所有边界情况。$ht$),
    ($sl$swap-nodes-in-pairs$sl$, 1, $ht$交换相邻两个节点 first 和 second 时，不仅要改它们俩之间的指向，还必须让前驱节点的 next 指向 second、让 first.next 指向原本 second 之后的节点。$ht$),
    ($sl$swap-nodes-in-pairs$sl$, 2, $ht$引入哑节点 dummy 指向 head，令 prev = dummy。只要 prev.next 和 prev.next.next 都不为空，记 first = prev.next、second = first.next，依次执行 first.next = second.next、second.next = first、prev.next = second，然后令 prev = first 继续下一组。$ht$),
    ($sl$swap-nodes-in-pairs$sl$, 4, $ht$迭代法时间复杂度 O(n)，空间复杂度 O(1)。注意连线顺序不能写反以免成环或断链；当链表为空（n = 0）或仅剩单个节点（奇数长度末尾）时循环停止，保持末尾不变或返回 EMPTY。$ht$),
    ($sl$reverse-nodes-in-k-group$sl$, 1, $ht$先思考如何分段处理链表：每次向前探测是否还够 k 个节点，只有凑满 k 个才执行局部翻转。$ht$),
    ($sl$reverse-nodes-in-k-group$sl$, 2, $ht$引入虚拟头节点 dummy 并维护上一组的尾节点 groupPrev；每次定位本组第 k 个节点 kth 及其后继 groupNext，若不够 k 个直接结束，否则原地翻转该区间并重接前后指针。$ht$),
    ($sl$reverse-nodes-in-k-group$sl$, 4, $ht$翻转区间 [groupPrev.next, kth] 时，把反转前驱初值设为 groupNext，即可在遍历翻转后自然接上后续链表；最后将 groupPrev 移动到本组原头节点（即新尾节点），时间复杂度 O(n)、空间复杂度 O(1)。$ht$),
    ($sl$copy-list-with-random-pointer$sl$, 1, $ht$难点在于遍历到某个节点时，它的 random 目标节点可能尚未创建；先建立原节点到新节点的对应关系即可。$ht$),
    ($sl$copy-list-with-random-pointer$sl$, 2, $ht$可以用哈希表映射原节点 -> 新节点，也可以把每个新节点直接插在对应原节点之后：原1 -> 新1 -> 原2 -> 新2 -> ...$ht$),
    ($sl$copy-list-with-random-pointer$sl$, 4, $ht$采用三遍交织法：第一遍在每个节点后插入拷贝；第二遍设置 cur.next.random = cur.random.next；第三遍拆分两条链表并还原原链表 next 指针，实现时间 O(n)、额外空间 O(1)。$ht$),
    ($sl$sort-list$sl$, 1, $ht$为了在链表上达到 O(n log n) 时间复杂度，优先考虑归并排序而不是依赖随机访问的快速排序或堆排序。$ht$),
    ($sl$sort-list$sl$, 2, $ht$快慢指针找中点可实现自顶向下归并（O(log n) 递归栈空间）；若追求 O(1) 额外空间，可采用自底向上倍增子链表长度的迭代归并。$ht$),
    ($sl$sort-list$sl$, 4, $ht$自底向上法枚举子链长度 step = 1, 2, 4, ...，每轮从头依次切出两段长度为 step 的链表合并后再接回前驱尾指针，总时间 O(n log n)、空间 O(1)。$ht$),
    ($sl$merge-k-sorted-lists$sl$, 1, $ht$所有链表本身已经有序，关键是如何在 k 个当前表头中快速选出最小值，而不是每次线性扫描 k 个头节点。$ht$),
    ($sl$merge-k-sorted-lists$sl$, 2, $ht$方法一是维护大小为 k 的最小堆保存各条链表的当前头节点；方法二是像归并排序一样对链表数组进行两两分治合并。$ht$),
    ($sl$merge-k-sorted-lists$sl$, 4, $ht$最小堆每次弹出最小节点并将其后继入堆（注意用链表下标作为相等值的第二关键字避免节点比较报错）；分治归并按步长倍增两两合并。两者总时间复杂度均为 O(N log k)。$ht$),
    ($sl$lru-cache$sl$, 1, $ht$O(1) 时间要求意味着必须同时做到两件事：按 key 快速定位节点，以及 O(1) 调整节点的访问先后顺序。$ht$),
    ($sl$lru-cache$sl$, 2, $ht$结合哈希表与双向链表：哈希表保存 key 到链表节点的映射，双向链表按最近使用时间从头到尾排列。$ht$),
    ($sl$lru-cache$sl$, 4, $ht$使用带虚拟头尾哨兵节点的双向链表：命中或更新时将节点摘除并插回表头；容量满且插入新键时直接摘除 tail.prev 并从哈希表中删除对应 key（链表节点中需存 key），所有操作严格 O(1)。$ht$),
    ($sl$binary-tree-inorder-traversal$sl$, 1, $ht$中序遍历的访问顺序是左子树 -> 根节点 -> 右子树，可以先沿左边界一路向下。$ht$),
    ($sl$binary-tree-inorder-traversal$sl$, 2, $ht$可以用递归直接按左、根、右收集节点值；若用显式栈模拟递归，每次先不断压入左子节点到底，再弹栈记录并转向右子节点。$ht$),
    ($sl$binary-tree-inorder-traversal$sl$, 4, $ht$显式栈迭代法中每个节点恰好入栈一次、出栈一次，时间复杂度 O(n)、空间复杂度 O(h)（h 为树高），且能避免深链触发 Python 递归深度限制。$ht$),
    ($sl$maximum-depth-of-binary-tree$sl$, 1, $ht$树的最大深度具有天然的子问题结构：整棵树的深度取决于左右子树的深度。$ht$),
    ($sl$maximum-depth-of-binary-tree$sl$, 2, $ht$DFS 递归满足 maxDepth(root) = 1 + max(maxDepth(left), maxDepth(right))；也可以用 BFS 按层扩展并统计总层数。$ht$),
    ($sl$maximum-depth-of-binary-tree$sl$, 4, $ht$BFS 每次记录当前队列大小并整层出队，扩展出的下一层非空节点全部入队后层数加 1，时间复杂度 O(n)、空间复杂度最坏 O(n) 且无递归爆栈风险。$ht$),
    ($sl$invert-binary-tree$sl$, 1, $ht$整棵树的左右翻转等价于：对树中每一个节点，都把它的左孩子和右孩子指针互换。$ht$),
    ($sl$invert-binary-tree$sl$, 2, $ht$无论采用前序 DFS、后序 DFS 还是 BFS 层序遍历，只要对每个访问到的非空节点交换左右子树指针即可。$ht$),
    ($sl$invert-binary-tree$sl$, 4, $ht$使用队列做 BFS（或显式栈 DFS），出队节点后交换 left 与 right，再把非空子节点入队继续处理；每个节点仅访问一次，时间 O(n)、空间 O(n)。$ht$),
    ($sl$symmetric-tree$sl$, 1, $ht$一棵树轴对称，意味着根节点的左子树和右子树互为镜像，而不是各自对称。$ht$),
    ($sl$symmetric-tree$sl$, 2, $ht$同时从根的左右孩子出发成对比较节点 (p, q)：两者值必须相等，且 p.left 与 q.right 镜像、p.right 与 q.left 镜像。$ht$),
    ($sl$symmetric-tree$sl$, 4, $ht$用队列成对入队 (p.left, q.right) 与 (p.right, q.left) 做迭代 BFS；遇到双空跳过、单空或值不等立即返回 false，时间与空间复杂度均为 O(n)。$ht$),
    ($sl$diameter-of-binary-tree$sl$, 1, $ht$树中任意一条简单路径都有唯一一个最高拐点（该路径上深度最浅的节点），路径长度等于它左右向下延伸的最长边数之和。$ht$),
    ($sl$diameter-of-binary-tree$sl$, 2, $ht$用后序遍历自底向上计算每个节点子树的最大深度（节点数）L 和 R：经过该节点作为最高点的路径边数为 L + R，而向上贡献给父节点的最大深度为 1 + max(L, R)。$ht$),
    ($sl$diameter-of-binary-tree$sl$, 4, $ht$在每个节点处用 L + R 更新全局最大直径，并返回 1 + max(L, R)；使用显式栈后序遍历可避免长链退化时的递归栈溢出，时间 O(n)、空间 O(n)。$ht$),
    ($sl$binary-tree-level-order-traversal$sl$, 1, $ht$树是一层一层展开的，顺着队列先进先出的特性就能把同一层聚在一起。$ht$),
    ($sl$binary-tree-level-order-traversal$sl$, 2, $ht$每轮开始时先记录当前队列长度 $k$，只处理这 $k$ 个节点并将它们的非空左右子节点依次入队，即可分离每一层。$ht$),
    ($sl$binary-tree-level-order-traversal$sl$, 4, $ht$时间和空间复杂度均为 $O(n)$；注意空树（$m=0$）需返回空列表并输出 EMPTY，不要误输出空行。$ht$),
    ($sl$convert-sorted-array-to-binary-search-tree$sl$, 1, $ht$有序数组的天然分界点是中间元素，选它作根能让左右子树的节点数量尽可能均衡。$ht$),
    ($sl$convert-sorted-array-to-binary-search-tree$sl$, 2, $ht$对区间 $[l, r]$，取 $\text{mid} = \lfloor (l + r) / 2 \rfloor$ 作为根节点值，再递归构造 $[l, \text{mid}-1]$ 与 $[\text{mid}+1, r]$ 分别作为左右子树。$ht$),
    ($sl$convert-sorted-array-to-binary-search-tree$sl$, 4, $ht$时间复杂度 $O(n)$，递归栈空间复杂度 $O(\log n)$；如果偶数长度误取右中点 $(l+r+1)/2$ 会导致前序序列与约定不符。$ht$),
    ($sl$validate-binary-search-tree$sl$, 1, $ht$合法的二叉搜索树按「左—根—右」顺序遍历时，得到的序列具有非常整齐的单调性。$ht$),
    ($sl$validate-binary-search-tree$sl$, 2, $ht$方法一：自顶向下传递可空上下界 $(lo, hi)$，要求每个节点满足 $lo < val < hi$；方法二：中序遍历并记录前驱节点值，检验序列是否严格递增。$ht$),
    ($sl$validate-binary-search-tree$sl$, 4, $ht$时间复杂度 $O(n)$，空间复杂度 $O(h)$；务必小心相等值（必须严格小于/大于）以及节点值恰好等于 $-2^{63}$ 或 $2^{63}-1$ 时的边界哨兵误判。$ht$),
    ($sl$kth-smallest-element-in-a-bst$sl$, 1, $ht$二叉搜索树中所有节点的值按照某个特定遍历顺序刚好是从小到大排好序的。$ht$),
    ($sl$kth-smallest-element-in-a-bst$sl$, 2, $ht$使用显式栈执行迭代中序遍历，每从栈中弹出一个节点就将 $k$ 减 $1$，当 $k$ 降为 $0$ 时当前节点的值即为答案。$ht$),
    ($sl$kth-smallest-element-in-a-bst$sl$, 4, $ht$时间复杂度 $O(h + k)$，空间复杂度 $O(h)$；无需先遍历整棵树存下全部节点值。$ht$),
    ($sl$binary-tree-right-side-view$sl$, 1, $ht$从右侧看过去，每一层都会有一个且仅有一个最靠右的节点暴露在视野最前方。$ht$),
    ($sl$binary-tree-right-side-view$sl$, 2, $ht$进行层序遍历，对每一层从左到右弹出全部 $k$ 个节点，把最后一个出队的节点值加入答案即可。$ht$),
    ($sl$binary-tree-right-side-view$sl$, 4, $ht$时间和空间复杂度均为 $O(n)$；不要只沿右子节点向下走，左子树比右子树更深时左侧节点也会出现在右视图中。$ht$),
    ($sl$flatten-binary-tree-to-linked-list$sl$, 1, $ht$前序遍历中，根节点的右子树紧跟在左子树所有节点访问完毕之后。$ht$),
    ($sl$flatten-binary-tree-to-linked-list$sl$, 2, $ht$对于有左子树的节点 `cur`，左子树的前驱最右节点 `pred` 就是左子树前序遍历的终点；把 `cur.right` 接到 `pred.right`，再把 `cur.left` 挪到 `cur.right` 并清空 `cur.left`。$ht$),
    ($sl$flatten-binary-tree-to-linked-list$sl$, 4, $ht$时间复杂度 $O(n)$，额外空间复杂度 $O(1)$；切勿忘记将每个节点的 `left` 指针置空，否则判题校验会报错。$ht$),
    ($sl$construct-binary-tree-from-preorder-and-inorder$sl$, 1, $ht$前序序列的首元素决定了根节点，而它在中序序列中的位置把树切成左、右两半。$ht$),
    ($sl$construct-binary-tree-from-preorder-and-inorder$sl$, 2, $ht$预处理中序序列的值到下标的哈希表后，每次取前序区间左端点作根，在中序中查到下标 `mid`，算出左子树大小 `leftSize = mid - inL` 即可划分两个子区间。$ht$),
    ($sl$construct-binary-tree-from-preorder-and-inorder$sl$, 4, $ht$时间和空间复杂度均为 $O(n)$；若每次线性扫描 `inorder` 找根节点会退化为 $O(n^2)$，且切勿对数组做高开销切片拷贝或遗漏单节点与偏斜树边界。$ht$),
    ($sl$path-sum-iii$sl$, 1, $ht$把二叉树上的每条根到叶路径看作一维数组，问题就转化成了统计和为目标值的连续子数组个数。$ht$),
    ($sl$path-sum-iii$sl$, 2, $ht$在 DFS 过程中用哈希表记录当前根到节点路径上各前缀和的出现次数；访问节点时累加 `cnt[curSum - targetSum]`，离开该节点回溯时将 `cnt[curSum]` 减 $1$。$ht$),
    ($sl$path-sum-iii$sl$, 4, $ht$时间与空间复杂度均为 $O(n)$；注意回溯清除当前分支前缀和以免串枝污染，同时使用 64 位整数防止累加溢出。$ht$),
    ($sl$lowest-common-ancestor-of-a-binary-tree$sl$, 1, $ht$如果一个节点自身就是 `p` 或 `q`，或者 `p` 和 `q` 分别落在了它的左、右两棵子树中，那它就是最近的公共祖先。$ht$),
    ($sl$lowest-common-ancestor-of-a-binary-tree$sl$, 2, $ht$采用后序语义递归：若 `root` 为空或等于 `p`、`q` 则直接返回 `root`；递归拿到左右子树结果 `left` 和 `right`，若两者都非空则返回 `root`，否则返回非空的那个。$ht$),
    ($sl$lowest-common-ancestor-of-a-binary-tree$sl$, 4, $ht$时间和空间复杂度均为 $O(n)$；函数模式下参数 `p`、`q` 为真实树节点指针，直接判断指针相等即可，并留意其中一个是另一个祖先的情况。$ht$),
    ($sl$binary-tree-maximum-path-sum$sl$, 1, $ht$任意一条树上路径都可以看作在某个最高节点处把「左分支向下延伸」与「右分支向下延伸」拼在一起。$ht$),
    ($sl$binary-tree-maximum-path-sum$sl$, 2, $ht$后序递归返回当前节点能向父节点提供的最大单链增益（负数则截断为 $0$），并用 `node.val + leftGain + rightGain` 顺便更新全局最大路径和。$ht$),
    ($sl$binary-tree-maximum-path-sum$sl$, 4, $ht$时间和空间复杂度分别为 $O(n)$ 与 $O(h)$；全局答案初值必须设为极小负数而非 $0$，以防全负数节点树出错，同时注意 64 位整数累加。$ht$),
    ($sl$number-of-islands$sl$, 1, $ht$把每个值为 '1' 的格子看作图中的节点，上下左右相邻的陆地之间连边，岛屿数量就是陆地形成的连通分量个数。$ht$),
    ($sl$number-of-islands$sl$, 2, $ht$从左到右、从上到下扫描网格，每遇到一个未访问的 '1'，计数器加 1，并立即用 BFS 或 DFS 将整块连通的 '1' 全部标记为 '0'（或已访问），防止重复计数。$ht$),
    ($sl$number-of-islands$sl$, 4, $ht$使用队列做 BFS（或显式栈做迭代 DFS）向四个方向扩展，时间复杂度 O(mn)，空间复杂度最坏 O(mn)；注意先标记再入队以免同一格被多次入队。$ht$),
    ($sl$rotting-oranges$sl$, 1, $ht$多个腐烂橘子是同时向四周传播的，所以应当在 BFS 开始前把所有初始值为 2 的格子一次性全部放入队列。$ht$),
    ($sl$rotting-oranges$sl$, 2, $ht$记录初始新鲜橘子的总数 fresh，然后按层执行多源 BFS；每扩展一层（即经过 1 分钟）将相邻的新鲜橘子改为 2 并让 fresh 减 1。$ht$),
    ($sl$rotting-oranges$sl$, 4, $ht$特判初始 fresh == 0 直接返回 0；循环条件为队列非空且 fresh > 0，这样可以避免最后一批橘子全部腐烂后又多计一分钟。循环结束后若 fresh > 0 返回 -1。$ht$),
    ($sl$course-schedule$sl$, 1, $ht$把课程看作有向图的节点，先修关系 [a, b] 表示有向边 b -> a。只要图中存在有向环，就无法修完所有课程。$ht$),
    ($sl$course-schedule$sl$, 2, $ht$统计每门课程的入度（有多少门先修课尚未完成），把所有入度为 0 的课程放入队列，每次出队一门课并将它后继课程的入度减 1。$ht$),
    ($sl$course-schedule$sl$, 4, $ht$当后继课程入度降为 0 时入队。最终统计成功出队的课程总数是否等于 n；自环和重边都会在入度统计中自然导致无法降到 0 或正确计数，时间复杂度 O(n + m)。$ht$),
    ($sl$implement-trie-prefix-tree$sl$, 1, $ht$前缀树把字符串的每个字符作为树的一条边，公共前缀共享同一条从根节点出发的路径。$ht$),
    ($sl$implement-trie-prefix-tree$sl$, 2, $ht$每个节点保存指向 26 个小写字母的子节点指针（或字典），再额外保存一个布尔值 isEnd 表示是否有单词在此处结束。$ht$),
    ($sl$implement-trie-prefix-tree$sl$, 4, $ht$SEARCH 与 STARTSWITH 可以共用同一个前缀查找辅助函数：若路径中途断开都返回 false；能走完所有字符时，STARTSWITH 直接返回 true，SEARCH 还需检查终点节点的 isEnd 是否为 true。$ht$),
    ($sl$permutations$sl$, 1, $ht$把生成排列看作按位置依次填空：第 0 位有 n 种选择，第 1 位有 n-1 种选择，以此类推。$ht$),
    ($sl$permutations$sl$, 2, $ht$使用一个长度为 n 的布尔数组 used 记录每个数字是否已经在当前路径中出现；递归前标记为已用并加入路径，递归返回后弹出并恢复标记。$ht$),
    ($sl$permutations$sl$, 4, $ht$当路径长度达到 n 时拷贝一份当前路径加入结果集。若需直接按整数序列字典序输出，只需先将 nums 升序排序再按下标顺序枚举即可。$ht$),
    ($sl$subsets$sl$, 1, $ht$子集与顺序无关，只关心每个元素“选”还是“不选”。总共有 2^n 个子集，其中也包含空集。$ht$),
    ($sl$subsets$sl$, 2, $ht$按递增下标挑选元素即可避免重复：在递归函数 dfs(start) 中，首先把当前 path 存入答案，然后遍历 i 从 start 到 n-1，选择 nums[i] 后递归 dfs(i + 1)。$ht$),
    ($sl$subsets$sl$, 4, $ht$先对输入数组升序排序再运行上述 DFS，前序遍历得到的序列恰好就是每个子集内部升序且子集之间按字典序升序的结果；注意空集输出 EMPTY。$ht$),
    ($sl$letter-combinations-of-a-phone-number$sl$, 1, $ht$先特判输入为空串的情况（返回空列表 / 输出 EMPTY）；非空时每一位数字都独立对应 3 或 4 个候选字母。$ht$),
    ($sl$letter-combinations-of-a-phone-number$sl$, 2, $ht$用长度等于 len(digits) 的字符缓冲区记录当前拼接结果，递归参数 idx 表示当前正在确定第 idx 位对应的字母。$ht$),
    ($sl$letter-combinations-of-a-phone-number$sl$, 4, $ht$当 idx == len(digits) 时把缓冲区转为字符串加入结果集；否则遍历当前数字映射的所有字符并递归 dfs(idx + 1)。$ht$),
    ($sl$combination-sum$sl$, 1, $ht$组合不区分元素顺序（[2, 2, 3] 与 [2, 3, 2] 是同一个组合），但同一元素可以被反复选取多次。$ht$),
    ($sl$combination-sum$sl$, 2, $ht$约定只能按非递减下标挑选元素，即可天然去重：如果当前选了 candidates[i]，下一层递归的起始下标仍然是 i（而不是 i + 1）。$ht$),
    ($sl$combination-sum$sl$, 4, $ht$提前将 candidates 升序排序后，枚举时一旦遇到 candidates[i] > rem 就可以直接 break 剪枝；当 rem == 0 时收集路径副本，无解时在 ACM 模式下输出 EMPTY。$ht$),
    ($sl$generate-parentheses$sl$, 1, $ht$一个长度为 2n 的括号串合法，当且仅当任意前缀中左括号数都不少于右括号数，且最终左右括号各有 n 个。$ht$),
    ($sl$generate-parentheses$sl$, 2, $ht$不需要生成全部 2^(2n) 个字符串再验证，直接在回溯中限制状态转移：只有 left < n 时才能追加 '('，只有 right < left 时才能追加 ')'。$ht$),
    ($sl$generate-parentheses$sl$, 4, $ht$因为 '(' 的 ASCII 码小于 ')'，先分支选 '(' 再分支选 ')' 即可按 ASCII 字典序依次得到所有第 n 阶卡特兰数个合法括号串。$ht$),
    ($sl$word-search$sl$, 1, $ht$遍历网格中的每个单元格作为起点，尝试沿上下左右四个方向深度优先匹配 word 的每一个字符。$ht$),
    ($sl$word-search$sl$, 2, $ht$同一个单元格不能在同一条路径中被重复使用，因此进入格子后临时把 board[r][c] 改为占位符（例如 '#'），回溯离开时再恢复原字符。$ht$),
    ($sl$word-search$sl$, 4, $ht$当某条路径匹配到 word 的最后一个字符时立即返回 true；为应对重复字符网格的极端情况，可在搜索前检查字符总数并优先从出现次数更少的一端开始搜索。$ht$),
    ($sl$palindrome-partitioning$sl$, 1, $ht$把问题看作在字符串的不同位置切分：每次枚举当前起点后的一个回文前缀，再递归处理剩余后缀。$ht$),
    ($sl$palindrome-partitioning$sl$, 2, $ht$若在每次递归中都线性判断子串是否回文，会重复计算。先用二维布尔数组预处理所有区间的回文性，就能在回溯时做到常数时间判定。$ht$),
    ($sl$palindrome-partitioning$sl$, 4, $ht$定义状态 dp[i][j] 表示 s[i..j] 是否回文：当 s[i]==s[j] 且 (j-i<=2 或 dp[i+1][j-1]) 时为真。回溯函数 dfs(start) 从 end=start 枚举到 n-1，若 dp[start][end] 为真则加入路径并递归 dfs(end+1)，触底时拷贝路径加入答案。$ht$),
    ($sl$n-queens$sl$, 1, $ht$因为任意两个皇后不能在同一行，所以可以按行号从上到下依次放置，每行只需决定放在哪一列。$ht$),
    ($sl$n-queens$sl$, 2, $ht$在同一条主对角线上的格子满足行号减列号为定值，在同一条副对角线上的格子满足行号加列号为定值；用三个布尔数组即可在 O(1) 时间内判断当前位置是否冲突。$ht$),
    ($sl$n-queens$sl$, 4, $ht$维护列占用数组、主对角线数组（偏移 +n 防负数）和副对角线数组。在递归函数 dfs(r) 中从小到大枚举列 c，若均未占用则标记后进入 dfs(r+1)，回溯时撤销标记；当 r==n 时记录当前方案，最终若无方案则输出 EMPTY。$ht$),
    ($sl$search-insert-position$sl$, 1, $ht$数组本身已经严格升序，可以利用二分查找在每次比较后淘汰一半区间，从而达到 O(log n) 复杂度。$ht$),
    ($sl$search-insert-position$sl$, 2, $ht$需要找到第一个大于等于 target 的位置；如果所有元素都小于 target，插入位置就是数组长度 n，因此可以把右边界初始化为 n。$ht$),
    ($sl$search-insert-position$sl$, 4, $ht$采用左闭右开区间 [0, n) 进行二分：计算中点 mid，若 nums[mid] < target 则令 lo = mid + 1，否则令 hi = mid。循环结束时 lo == hi，即为目标下标或插入位置。$ht$),
    ($sl$search-a-2d-matrix$sl$, 1, $ht$矩阵满足“每行有序且下一行首元素大于上一行尾元素”，这等价于把每一行首尾相接后整体也是有序的。$ht$),
    ($sl$search-a-2d-matrix$sl$, 2, $ht$无需真的把二维矩阵复制到新数组，只需把一维下标 idx 映射为二维坐标 (idx / n, idx % n) 即可。$ht$),
    ($sl$search-a-2d-matrix$sl$, 4, $ht$在闭区间 [0, m*n-1] 上做标准二分查找：取中点 mid，比较 matrix[mid/n][mid%n] 与 target，相等直接返回 true，小于则左边界移至 mid+1，否则右边界移至 mid-1。$ht$),
    ($sl$find-first-and-last-position-in-sorted-array$sl$, 1, $ht$数组存在重复元素时，普通二分找到目标后不能线性向两侧扩展（最坏会退化为 O(n)），需要直接用二分确定左右端点。$ht$),
    ($sl$find-first-and-last-position-in-sorted-array$sl$, 2, $ht$左端点是第一个大于等于 target 的下标，右端点是最后一个小于等于 target 的下标（即第一个严格大于 target 的下标减 1）。$ht$),
    ($sl$find-first-and-last-position-in-sorted-array$sl$, 4, $ht$先二分求 lower_bound(target) 得到 left；若 left == n 或 nums[left] != target，则目标不存在返回 [-1, -1]；否则再二分求 upper_bound(target)（判断条件改为 nums[mid] <= target），返回 [left, right - 1]。$ht$),
    ($sl$search-in-rotated-sorted-array$sl$, 1, $ht$旋转排序数组由两段各自严格升序的子数组拼接而成，二分取中点后，左半段或右半段必有一侧保持完全有序。$ht$),
    ($sl$search-in-rotated-sorted-array$sl$, 2, $ht$通过比较 nums[lo] 与 nums[mid] 的大小，可以判断哪一侧是有序区间；再判断 target 是否落在该有序区间的端点范围内，就能确定收缩方向。$ht$),
    ($sl$search-in-rotated-sorted-array$sl$, 4, $ht$当 nums[lo] <= nums[mid] 时，左半段 [lo..mid] 有序：若 nums[lo] <= target < nums[mid] 则令 hi = mid - 1，否则 lo = mid + 1；反之右半段 [mid..hi] 有序：若 nums[mid] < target <= nums[hi] 则 lo = mid + 1，否则 hi = mid - 1。$ht$),
    ($sl$find-minimum-in-rotated-sorted-array$sl$, 1, $ht$旋转后数组的最小值右侧（含自身）所有元素都小于等于末尾元素，而最小值左侧所有元素（如果存在）都严格大于末尾元素。$ht$),
    ($sl$find-minimum-in-rotated-sorted-array$sl$, 2, $ht$在二分过程中始终拿 nums[mid] 和当前右边界 nums[hi] 比较，不要和 nums[lo] 比，这样可以统一处理未旋转和已旋转两种情况。$ht$),
    ($sl$find-minimum-in-rotated-sorted-array$sl$, 4, $ht$维护闭区间 [0, n-1]，当 lo < hi 时取 mid = (lo + hi) / 2：若 nums[mid] > nums[hi]，说明断点在右侧，令 lo = mid + 1；否则最小值在 mid 或其左侧，令 hi = mid。退出时返回 nums[lo]。$ht$),
    ($sl$median-of-two-sorted-arrays$sl$, 1, $ht$求两个有序数组的中位数等价于将所有元素分成数量相等（或左边多 1 个）的左右两半，且左半的最大值不超过右半的最小值。$ht$),
    ($sl$median-of-two-sorted-arrays$sl$, 2, $ht$只需要对较短数组的前缀分割长度 i 做二分，较长数组的分割长度 j = (m+n+1)//2 - i 随之唯一确定，因此时间复杂度为 O(log(min(m, n)))。$ht$),
    ($sl$median-of-two-sorted-arrays$sl$, 4, $ht$交换使 nums1 较短，在 [0, m] 上二分 i。用极小/极大哨兵处理边界（i=0, i=m, j=0, j=n），若 aLeft > bRight 则缩小 hi = i-1；若 bLeft > aRight 则增大 lo = i+1；交叉满足条件时，总长为奇返回 max(aLeft, bLeft)，为偶返回 (max(aLeft, bLeft) + min(aRight, bRight)) / 2.0。$ht$),
    ($sl$valid-parentheses$sl$, 1, $ht$合法括号串具有“后打开的左括号必须先闭合”的特性，这与栈的后进先出（LIFO）原则完全一致。$ht$),
    ($sl$valid-parentheses$sl$, 2, $ht$如果字符串长度为奇数可直接返回 false；遍历结束时必须确保栈也为空，才能排除多余的左括号。$ht$),
    ($sl$valid-parentheses$sl$, 4, $ht$建立右括号到对应左括号的映射表。遍历字符：若为左括号直接压栈；若为右括号，当栈空或栈顶不等于对应左括号时立即返回 false，否则弹出栈顶；最终返回栈是否为空。$ht$),
    ($sl$min-stack$sl$, 1, $ht$普通栈只记录当前元素本身，弹出最小值后无法知道剩余元素的最小值，因此需要在入栈时同步记录“截止到当前位置的最小值”。$ht$),
    ($sl$min-stack$sl$, 2, $ht$可以用第二个辅助栈与主栈同步压入和弹出，辅助栈顶始终保存当前栈内所有元素的最小值，即使有重复最小值也不会提前丢失。$ht$),
    ($sl$min-stack$sl$, 4, $ht$维护数据栈 vals 与最小栈 mins：Push(val) 时将 val 压入 vals，并将 min(val, mins.top()) 压入 mins；Pop() 时两栈同时弹出栈顶；Top() 返回 vals 栈顶；GetMin() 返回 mins 栈顶。$ht$),
    ($sl$decode-string$sl$, 1, $ht$需要同时处理重复次数与嵌套结构时，考虑用栈记录进入左括号前已经解码好的外层上下文。$ht$),
    ($sl$decode-string$sl$, 2, $ht$遇到数字先累加解析出完整的整数 k；遇到 `[` 时将当前字符串和 k 一起入栈并清空当前状态；遇到 `]` 时弹出栈顶并把当前字符串重复 k 次拼接上去。$ht$),
    ($sl$decode-string$sl$, 4, $ht$维护当前字符串 builder 和数字 num。扫描每个字符：数字更新 num = num*10 + d；左括号将 (cur, num) 入栈并重置；右括号弹栈拼接 prev + cur*k；普通字母直接追加到 cur。时间与空间复杂度均与输出长度线性相关。$ht$),
    ($sl$daily-temperatures$sl$, 1, $ht$问题等价于对每个下标寻找其右侧第一个温度严格大于它的位置，无需回溯全部后续元素。$ht$),
    ($sl$daily-temperatures$sl$, 2, $ht$维护一个按温度单调递减的下标栈。当新一天温度高于栈顶那天的温度时，栈顶那天的答案就已经确定了。$ht$),
    ($sl$daily-temperatures$sl$, 4, $ht$从左到右遍历下标 i，只要栈非空且 temperatures[stack[-1]] < temperatures[i]，就弹出栈顶 j 并记 ans[j] = i - j，然后将 i 压栈。每个下标最多入栈出栈一次，时间复杂度 O(n)。$ht$),
    ($sl$largest-rectangle-in-histogram$sl$, 1, $ht$最大矩形的高度一定等于某根柱子的高度。如果固定某根柱子作为矩形的最矮高度，需要知道它往左和往右分别能延伸到哪里。$ht$),
    ($sl$largest-rectangle-in-histogram$sl$, 2, $ht$用单调递增栈维护尚未找到右边界的柱子下标；当遇到比栈顶柱子更矮（或等高）的新柱子时，栈顶柱子的右边界就确定了，而新栈顶正是它的左边界。$ht$),
    ($sl$largest-rectangle-in-histogram$sl$, 4, $ht$栈底预先压入哨兵 -1，并在数组末尾补一个高度 0 触发清栈。弹栈计算以 heights[mid] 为高的矩形面积：宽 = i - stack[-1] - 1，使用 64 位整数更新最大值即可。时间复杂度 O(n)。$ht$),
    ($sl$kth-largest-element$sl$, 1, $ht$并不需要把整个数组完整排序。想想如何只维护当前见过的最大的 k 个数，或者只对包含目标名次的那一半区间继续分治。$ht$),
    ($sl$kth-largest-element$sl$, 2, $ht$小根堆做法：维护一个容量为 k 的小根堆，堆顶就是当前这 k 个数里最小的那个；每当新元素大于堆顶时替换堆顶并下沉调整。$ht$),
    ($sl$kth-largest-element$sl$, 4, $ht$取前 k 个元素建小根堆，遍历剩余元素若 x > heap[0] 则替换堆顶并维护堆序，结束后堆顶即为第 k 大元素，时间复杂度 O(n log k)，空间 O(k)。若采用快速选择，请使用三路划分避免全相等数据退化。$ht$),
    ($sl$top-k-frequent-elements$sl$, 1, $ht$先用哈希表统计每个不同数值的出现次数，接下来只需要在所有 (频次, 数值) 二元组中选出优先级最高的前 k 个。$ht$),
    ($sl$top-k-frequent-elements$sl$, 2, $ht$维护一个容量为 k 的小根堆，堆顶存放当前选中的 k 个元素中“最差”的一个（频次最低；频次相同时数值最大）。$ht$),
    ($sl$top-k-frequent-elements$sl$, 4, $ht$遍历哈希表中的每个 (val, cnt)：若堆不满 k 个直接入堆；若比堆顶更优（cnt 更大，或 cnt 相等但 val 更小）则替换堆顶并调整。最后提取堆中全部元素按数值升序排序输出，复杂度 O(n log k)。$ht$),
    ($sl$find-median-from-data-stream$sl$, 1, $ht$实时查询中位数只需要关心有序序列最中间的 1 个或 2 个元素，不需要每次都完整排序。$ht$),
    ($sl$find-median-from-data-stream$sl$, 2, $ht$用两个堆把数据拆成左右两半：左边大根堆存较小的一半，右边小根堆存较大的一半，维持 len(low) == len(high) 或 len(low) == len(high) + 1。$ht$),
    ($sl$find-median-from-data-stream$sl$, 4, $ht$插入 num 时先入大根堆 low，再把 low 的堆顶弹出放入小根堆 high；若 high 长度超过 low，再把 high 的堆顶弹回 low。查询时奇数个元素取 low[0]，偶数个取 (low[0] + high[0]) / 2.0。单次添加 O(log Q)，查询 O(1)。$ht$),
    ($sl$best-time-to-buy-and-sell-stock$sl$, 1, $ht$卖出一定发生在买入之后。假设在第 i 天卖出，怎样才能让利润最大化？$ht$),
    ($sl$best-time-to-buy-and-sell-stock$sl$, 2, $ht$如果在第 i 天卖出，最佳买入时间一定是前 i 天中价格最低的那一天。$ht$),
    ($sl$best-time-to-buy-and-sell-stock$sl$, 4, $ht$维护前缀最小值 min_price 与最大利润 best。遍历 prices[i]：更新 min_price = min(min_price, p)，并更新 best = max(best, p - min_price)。时间复杂度 O(n)，空间 O(1)。$ht$),
    ($sl$jump-game$sl$, 1, $ht$不需要枚举具体跳哪一步，只需关心当前所有可达位置合并起来能覆盖到的最远边界。$ht$),
    ($sl$jump-game$sl$, 2, $ht$如果前面对所有可达位置的覆盖范围是 [0, farthest]，那么只要下标 i <= farthest，i 就能到达，并把覆盖范围延伸至 i + nums[i]。$ht$),
    ($sl$jump-game$sl$, 4, $ht$初始化 farthest = 0，依次遍历下标 i：若 i > farthest 则直接返回 false；否则更新 farthest = max(farthest, i + nums[i])，若 farthest >= n - 1 则返回 true。时间 O(n)，空间 O(1)。$ht$),
    ($sl$jump-game-ii$sl$, 1, $ht$把跳跃过程看作按步数分层的 BFS：第 k 步能够到达的所有位置构成一个连续区间，只需要关心这个区间的右端点。$ht$),
    ($sl$jump-game-ii$sl$, 2, $ht$在当前这一步能覆盖的边界 end 之内不断向右扫描，记录下一步能到达的最远下标 farthest；一旦扫描到 end，就必须多跳一步，并把新边界设为 farthest。$ht$),
    ($sl$jump-game-ii$sl$, 4, $ht$遍历 i 从 0 到 n - 2：更新 farthest = max(farthest, i + nums[i])；若 i == end，则 jumps += 1 且 end = farthest。不遍历最后一个下标可保证 n = 1 时直接返回 0。时间 O(n)，空间 O(1)。$ht$),
    ($sl$partition-labels$sl$, 1, $ht$如果一个片段包含了某个字母，那么该字母在字符串中最后一次出现的位置之前的所有字符都必须归入同一片段。$ht$),
    ($sl$partition-labels$sl$, 2, $ht$先扫描一遍记录每个字母的最后出现下标 last[c]。再从左到右推进当前片段的右边界 end，每当当前下标 i 追上 end 时就可以在此处切分。$ht$),
    ($sl$partition-labels$sl$, 4, $ht$维护当前片段起点 start 与必须覆盖的最远下标 end。遍历 i 时令 end = max(end, last[s[i]])；当 i == end 时说明当前片段内所有字符后续都不会再出现，记录长度 end - start + 1 并置 start = i + 1。时间 O(n)，空间 O(1)。$ht$),
    ($sl$climbing-stairs$sl$, 1, $ht$思考到达第 i 级台阶前的最后一步可能是从哪里迈上来的，问题会自然拆解为更小规模的子问题。$ht$),
    ($sl$climbing-stairs$sl$, 2, $ht$设 dp[i] 表示爬到第 i 级台阶的方案数。最后一步要么跨 1 级（来自 i-1），要么跨 2 级（来自 i-2），因此状态转移为 dp[i] = (dp[i-1] + dp[i-2]) mod (10^9+7)，边界 dp[0]=1, dp[1]=1。$ht$),
    ($sl$climbing-stairs$sl$, 4, $ht$由于 dp[i] 只依赖前两项，用两个滚动变量即可将空间复杂度从 O(n) 降到 O(1)，时间复杂度 O(n)；每一步加法后都要及时对 1000000007 取模。$ht$),
    ($sl$pascals-triangle$sl$, 1, $ht$每一行除了首尾两个数字固定为 1 外，其余每个位置的数都由上一行相邻两个数相加得到。$ht$),
    ($sl$pascals-triangle$sl$, 2, $ht$依次构造第 0 到第 numRows-1 行：第 i 行长度为 i+1，令 row[0] = row[i] = 1，对于 1 <= j < i 有 row[j] = tri[i-1][j-1] + tri[i-1][j]。$ht$),
    ($sl$pascals-triangle$sl$, 4, $ht$整体时间与空间复杂度均为 O(numRows^2)；在 numRows <= 30 时最大元素约 7.75e7，不会发生 32 位整数溢出，注意每行末尾不要输出多余空格。$ht$),
    ($sl$house-robber$sl$, 1, $ht$对于每一间房屋，只存在「偷」与「不偷」两种决策，决策之间只和前两间房屋的状态有关。$ht$),
    ($sl$house-robber$sl$, 2, $ht$定义 dp[i] 为前 i 间房屋能偷到的最高金额。若偷第 i 间，则不能偷第 i-1 间，总金额为 dp[i-2] + nums[i]；若不偷第 i 间，则为 dp[i-1]，取二者较大值。$ht$),
    ($sl$house-robber$sl$, 4, $ht$用两个滚动变量 prev2 与 prev1 替代 dp 数组即可做到 O(n) 时间与 O(1) 空间；因为单个元素可达 10^9，总和必须使用 64 位整数存储。$ht$),
    ($sl$perfect-squares$sl$, 1, $ht$可以把所有不超过 n 的完全平方数看作硬币面额，求凑成总额 n 的最少硬币数；也可以利用数论中关于平方和的性质。$ht$),
    ($sl$perfect-squares$sl$, 2, $ht$动态规划做法为 dp[i] = 1 + min(dp[i - j*j])（j*j <= i）。若采用四平方和定理优化：任意正整数最多用 4 个平方数表示，且答案为 4 当且仅当 n = 4^k * (8m + 7)。$ht$),
    ($sl$perfect-squares$sl$, 4, $ht$先判断 n 本身是否为完全平方数（答案 1），再判断是否为 4^k*(8m+7) 形式（答案 4），接着枚举 i*i <= n 检查 n-i*i 是否为平方数（答案 2），否则为 3，仅需 O(sqrt(n)) 时间与 O(1) 空间。$ht$),
    ($sl$coin-change$sl$, 1, $ht$这是一个典型的完全背包求最小物品数量问题，贪心每次取最大面额可能会错过更少硬币的组合。$ht$),
    ($sl$coin-change$sl$, 2, $ht$设 dp[x] 表示凑出金额 x 所需的最少硬币数，初始化 dp[0] = 0、其余为 amount + 1（代表不可达）。对每种硬币 c 正序枚举 x 从 c 到 amount，执行 dp[x] = min(dp[x], dp[x - c] + 1)。$ht$),
    ($sl$coin-change$sl$, 4, $ht$遍历前先判断 c > amount 并跳过，避免数组越界或多余循环；最后若 dp[amount] > amount 则返回 -1。时间复杂度 O(m * amount)，空间复杂度 O(amount)。$ht$),
    ($sl$word-break$sl$, 1, $ht$当多个字典单词共享相同前缀时，直接回溯容易产生大量重复分支；可以改为自底向上判断每个前缀子串能否被拆分。$ht$),
    ($sl$word-break$sl$, 2, $ht$设 dp[i] 表示 s 的前 i 个字符 s[0:i] 能否由字典单词拼出，边界 dp[0] = true。枚举分割点 j < i，若 dp[j] 为真且子串 s[j:i] 在字典集合中，则置 dp[i] = true。$ht$),
    ($sl$word-break$sl$, 4, $ht$把 wordDict 存入哈希集合并记录单词最大长度 maxLen，枚举 j 时只需从 max(0, i - maxLen) 开始即可；时间复杂度 O(|s| * maxLen)，避免在纯前缀重叠串上超时。$ht$),
    ($sl$longest-increasing-subsequence$sl$, 1, $ht$想一想，长度为 k 的递增子序列有很多条，哪一条对后续元素接在后面最有利？自然是末尾元素最小的哪一条。$ht$),
    ($sl$longest-increasing-subsequence$sl$, 2, $ht$维护数组 tails，其中 tails[k] 表示目前长度为 k+1 的所有严格递增子序列中末尾元素的最小值。tails 本身单调严格递增，因此对每个新元素 x 可通过二分查找定位第一个 >= x 的位置。$ht$),
    ($sl$longest-increasing-subsequence$sl$, 4, $ht$使用 lower_bound（Python 的 bisect_left、Go 的 sort.SearchInts）找到位置 idx 并替换 tails[idx] = x（若 idx == len(tails) 则追加）。注意必须找 >= x 而非 > x，才能保证严格递增；复杂度 O(n log n)。$ht$),
    ($sl$maximum-product-subarray$sl$, 1, $ht$因为数组中包含负数，当前乘积最小（最负）的子数组在乘上一个新的负数后，反而可能变成最大的乘积。$ht$),
    ($sl$maximum-product-subarray$sl$, 2, $ht$同时维护以当前位置结尾的最大乘积 curMax 与最小乘积 curMin。遇到负数 x 时先交换 curMax 和 curMin，再分别更新 curMax = max(x, curMax * x) 和 curMin = min(x, curMin * x)。$ht$),
    ($sl$maximum-product-subarray$sl$, 4, $ht$全局答案 ans 初始化为 nums[0]，每步用 curMax 更新 ans 即可覆盖全负数和含 0 场景；注意乘积可达 10^15，需使用 64 位整数保存，时间复杂度 O(n)、空间复杂度 O(1)。$ht$),
    ($sl$partition-equal-subset-sum$sl$, 1, $ht$要使两个子集和相等，等价于从数组中挑选若干个元素使其总和恰好等于整个数组总和的一半。$ht$),
    ($sl$partition-equal-subset-sum$sl$, 2, $ht$这是一个 0-1 背包可行性问题：先求出 total，若为奇数直接返回 false；否则令 target = total / 2，用布尔数组 dp[s] 表示能否凑出和 s，倒序遍历 s 从 target 到 x 更新 dp[s] = dp[s] || dp[s - x]。$ht$),
    ($sl$partition-equal-subset-sum$sl$, 4, $ht$务必倒序遍历容量 s 以防止同一元素被重复使用；若在 Python 中用大整数 bitset（bits |= bits << x）可进一步加速，时间复杂度 O(n * target)，空间复杂度 O(target)。$ht$),
    ($sl$longest-valid-parentheses$sl$, 1, $ht$只以 '(' 结尾的子串不可能有效；思考当位置 i 为 ')' 时，如何把它和前面尚未匹配的最远合法位置连接起来。$ht$),
    ($sl$longest-valid-parentheses$sl$, 2, $ht$设 dp[i] 为以下标 i 结尾的最长有效括号子串长度。若 s[i]=')' 且 s[i-1]='('，则 dp[i] = dp[i-2] + 2；若 s[i-1]=')'，检查与 s[i] 对称的位置 prev = i - dp[i-1] - 1 是否为 '('，若是则 dp[i] = dp[i-1] + 2 + dp[prev-1]。$ht$),
    ($sl$longest-valid-parentheses$sl$, 4, $ht$不要遗漏跨段拼接项 dp[prev-1]（例如 ()(()) 中最后一个 ')' 需要接上最前面的 ()）；也可使用存下标的栈（初始压入 -1 作为边界）在 O(n) 时间内完成。$ht$),
    ($sl$unique-paths$sl$, 1, $ht$到达任意格子 $(i, j)$ 的最后一步只能来自上方 $(i-1, j)$ 或左方 $(i, j-1)$，尝试写出路径数量的递推关系。$ht$),
    ($sl$unique-paths$sl$, 2, $ht$设 $dp[i][j]$ 为到达 $(i, j)$ 的路径数，则首行和首列均为 $1$，其余满足 $dp[i][j] = (dp[i-1][j] + dp[i][j-1]) \bmod (10^9 + 7)$，可用一维滚动数组压缩空间。$ht$),
    ($sl$unique-paths$sl$, 4, $ht$将二维转移压缩为长度 $\min(m, n)$ 的一维数组 `dp`，初始全为 $1$；外层遍历另一维度，内层从左到右累加 `dp[j] = (dp[j] + dp[j-1]) % 1000000007`，答案即 `dp[-1]`。$ht$),
    ($sl$minimum-path-sum$sl$, 1, $ht$由于只能向右或向下走，到达 $(i, j)$ 时的最小路径和仅取决于其正上方与正左侧的状态。$ht$),
    ($sl$minimum-path-sum$sl$, 2, $ht$状态转移为 $dp[i][j] = \min(dp[i-1][j], dp[i][j-1]) + \text{grid}[i][j]$（注意第一行与第一列只有一个前驱方向），需使用 $64$ 位整数防溢出。$ht$),
    ($sl$minimum-path-sum$sl$, 4, $ht$用一维数组 `dp` 按行滚动更新：首行累加左侧，首列直接累加当前列，内部格子取 `min(dp[j], dp[j-1]) + grid[i][j]`，最终返回 `dp[n-1]`。$ht$),
    ($sl$longest-palindromic-substring$sl$, 1, $ht$回文串具有对称性：如果去掉首尾两个相同字符后仍是回文串，那么原串也是回文串；注意回文中心既可能是单个字符，也可能是两个相邻字符之间。$ht$),
    ($sl$longest-palindromic-substring$sl$, 2, $ht$枚举所有 $2n - 1$ 个回文中心向两侧扩展，或使用 $dp[l][r] = (s[l] == s[r]) \land dp[l+1][r-1]$ 进行区间 DP；更新最优答案时若长度相等需保留起始下标更小的子串。$ht$),
    ($sl$longest-palindromic-substring$sl$, 4, $ht$从左到右枚举下标 $i$，分别以 $(i, i)$ 和 $(i, i+1)$ 为中心向左右扩展，直到越界或字符不等，记录满足「长度严格更大，或长度相等但起始下标更小」的区间即可。$ht$),
    ($sl$longest-common-subsequence$sl$, 1, $ht$比较两个字符串的末尾字符：若相等，它们可以共同贡献公共子序列的最后一位；若不相等，则至少有一个字符不在当前的公共子序列末尾。$ht$),
    ($sl$longest-common-subsequence$sl$, 2, $ht$设 $dp[i][j]$ 为前缀 $\text{text1}[0..i-1]$ 与 $\text{text2}[0..j-1]$ 的 LCS 长度：字符相等时取 $dp[i-1][j-1] + 1$，否则取 $\max(dp[i-1][j], dp[i][j-1])$。$ht$),
    ($sl$longest-common-subsequence$sl$, 4, $ht$用长度较短的字符串作为内层列，维护一维数组 `dp` 及临时变量 `prev` 保存左上角旧值 `dp[i-1][j-1]`，按行从左向右更新，最后返回 `dp[n]`。$ht$),
    ($sl$edit-distance$sl$, 1, $ht$考虑将前缀 $\text{word1}[0..i-1]$ 变为 $\text{word2}[0..j-1]$ 的最后一步操作：删除 $\text{word1}[i-1]$、在末尾插入 $\text{word2}[j-1]$，或将其替换。$ht$),
    ($sl$edit-distance$sl$, 2, $ht$若 $\text{word1}[i-1] == \text{word2}[j-1]$ 则 $dp[i][j] = dp[i-1][j-1]$；否则取 $\min(dp[i-1][j], dp[i][j-1], dp[i-1][j-1]) + 1$。边界为空串转化：$dp[i][0] = i$，$dp[0][j] = j$。$ht$),
    ($sl$edit-distance$sl$, 4, $ht$初始化一维数组 `dp = [0, 1, ..., n]`，逐行遍历 `word1`，每行先记下旧 `dp[0]` 作左上角 `prev` 并令 `dp[0] = i`，再用 `prev`、`dp[j]`、`dp[j-1]` 滚动更新。$ht$),
    ($sl$single-number$sl$, 1, $ht$思考哪一种二元位运算满足「任何数与自身运算结果为 $0$」且「任何数与 $0$ 运算结果不变」。$ht$),
    ($sl$single-number$sl$, 2, $ht$按位异或（XOR）满足 $x \oplus x = 0$、$x \oplus 0 = x$ 以及交换律和结合律，成对出现的元素在连续异或后会全部抵消。$ht$),
    ($sl$single-number$sl$, 4, $ht$初始化 `ans = 0`，遍历数组对所有元素执行 `ans ^= x`，循环结束后 `ans` 即为唯一只出现一次的数字。$ht$),
    ($sl$majority-element$sl$, 1, $ht$多数元素的数量超过其他所有元素之和，因此如果不断把两个不同的元素两两抵消，最终剩下的一定是多数元素。$ht$),
    ($sl$majority-element$sl$, 2, $ht$维护候选值 `cand` 与票数 `count`：遇到与 `cand` 相同的数票数加 $1$，不同的数票数减 $1$；当 `count` 归零时更换新的候选值。$ht$),
    ($sl$majority-element$sl$, 4, $ht$单次遍历数组：若 `count == 0` 令 `cand = x, count = 1`；否则若 `x == cand` 则 `count += 1`，否则 `count -= 1`。遍历结束返回 `cand`。$ht$),
    ($sl$sort-colors$sl$, 1, $ht$数组只有三种取值，可以把数组划分成已排好的 $0$ 区间、$1$ 区间、未处理区间以及已排好的 $2$ 区间。$ht$),
    ($sl$sort-colors$sl$, 2, $ht$维护三个指针 `low`、`mid`、`high`，保持 `[0, low)` 全为 $0$、`[low, mid)` 全为 $1$、`(high, n-1]` 全为 $2$；注意将 $2$ 换到右侧后，`mid` 不能前进，因为换回来的元素尚未检查。$ht$),
    ($sl$sort-colors$sl$, 4, $ht$循环条件 `mid <= high`：若 `nums[mid] == 0` 则与 `low` 交换并双双右移；若为 `1` 则 `mid` 右移；若为 `2` 则与 `high` 交换且仅将 `high` 左移。$ht$),
    ($sl$next-permutation$sl$, 1, $ht$要想让字典序增大且增幅尽可能小，应尽量只修改靠右侧的数字；如果一段后缀已经是单调非增的，那么这段后缀本身无法再变大。$ht$),
    ($sl$next-permutation$sl$, 2, $ht$从右往左找到第一个满足 `nums[i] < nums[i+1]` 的枢轴位置 `i`，在其右侧单调非增后缀中从右往左找到首个大于 `nums[i]` 的元素与之交换，此时后缀仍保持非增。$ht$),
    ($sl$next-permutation$sl$, 4, $ht$将 `nums[i]` 与右侧最小的大于它的数 `nums[j]` 交换后，直接用双指针反转区间 `[i+1, n-1]` 使其变为升序（若不存在 `i >= 0` 则直接反转整个数组）。$ht$),
    ($sl$find-the-duplicate-number$sl$, 1, $ht$把每个下标 $i$ 看作节点、$\text{nums}[i]$ 看作它指向的下一个节点（由于取值范围在 $[1, n]$，下标 $0$ 入度为 $0$ 且指针永不越界），出现重复数字等价于存在多个节点指向同一个环入口。$ht$),
    ($sl$find-the-duplicate-number$sl$, 2, $ht$从起点 $0$ 出发使用快慢指针：慢指针每次走一步 `nums[slow]`，快指针每次走两步 `nums[nums[fast]]`，相遇后再将慢指针重置回 $0$ 并同速前进，再次相遇位置即重复数。$ht$),
    ($sl$find-the-duplicate-number$sl$, 4, $ht$初始化 `slow = nums[0], fast = nums[nums[0]]`，当 `slow != fast` 时持续推进至相遇；随后令 `slow = 0`，双方每次各走一步直到 `slow == fast`，返回 `slow`。$ht$)
) AS h(slug, level, content)
JOIN problem p ON p.slug = h.slug
WHERE p.current_version_id IS NOT NULL
ON CONFLICT DO NOTHING;

COMMIT;
