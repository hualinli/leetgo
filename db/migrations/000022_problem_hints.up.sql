BEGIN;

CREATE TABLE problem_hint (
    problem_version_id char(26) NOT NULL REFERENCES problem_version (id) ON DELETE CASCADE,
    level smallint NOT NULL CHECK (level IN (1, 2, 4)),
    content text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (problem_version_id, level)
);

-- 为现有核心种子题预置高质量 L1/L2/L4 静态提示（幂等插入，找不到题目时静默跳过）。
INSERT INTO problem_hint (problem_version_id, level, content)
SELECT p.current_version_id, h.level, h.content
FROM (
    VALUES
        ('range-sum-queries', 1, '考点方向：**前缀和（Prefix Sum）**。直接每次查询扫描区间是 $O(nq)$ 会超时，目标是预处理 $O(n)$、单次查询 $O(1)$。'),
        ('range-sum-queries', 2, '核心不变量：定义 `pref[i]` 为前 `i` 个元素的累加和（`pref[0] = 0`），则任意闭区间 `[l, r]` 的元素和都可以写成两个前缀和之差，且累加结果可能超过 32 位整数范围。'),
        ('range-sum-queries', 4, E'关键步骤骨架：\n1. 分配长度为 `n + 1` 的 64 位整数数组 `pref`，令 `pref[0] = 0`；\n2. 遍历数组令 `pref[i+1] = pref[i] + a[i]`；\n3. 对每次查询 `[l, r]`，输出 `pref[r+1] - pref[l]`；\n4. 使用带缓冲的快速输入输出避免大量查询时 I/O 超时。'),
        ('two-sum', 1, '考点方向：**哈希表（Hash Map）**。暴力双重循环是 $O(n^2)$，利用哈希表以空间换时间可做到 $O(n)$。'),
        ('two-sum', 2, '核心不变量：遍历到元素 `x` 时，只需检查之前是否已经见过补数 `target - x`，同时注意同一元素不能重复使用两次。'),
        ('two-sum', 4, E'关键步骤骨架：\n1. 创建哈希表 `seen[value] = index`；\n2. 遍历下标 `i` 与元素 `v`：计算 `need = target - v`；\n3. 若 `need` 已在 `seen` 中，直接返回 `(seen[need], i)`；\n4. 否则将 `seen[v] = i` 写入哈希表继续向后扫描。'),
        ('reverse-linked-list', 1, '考点方向：**链表双指针迭代（或递归）**。只需一次遍历修改节点指向即可做到时间 $O(n)$、额外空间 $O(1)$。'),
        ('reverse-linked-list', 2, '核心不变量：在把 `curr.next` 改指回 `prev` 之前，必须先用临时变量保存原后继 `next = curr.next`，防止链表断链。'),
        ('reverse-linked-list', 4, E'关键步骤骨架：\n1. 初始化 `prev = nil`、`curr = head`；\n2. 当 `curr != nil`：保存 `next = curr.next`，将 `curr.next = prev`，再同步推进 `prev = curr`、`curr = next`；\n3. 循环结束时 `prev` 即为新的头节点（空链表与单节点自动兼容）。')
) AS h(slug, level, content)
JOIN problem p ON p.slug = h.slug AND p.current_version_id IS NOT NULL
ON CONFLICT (problem_version_id, level) DO NOTHING;

COMMIT;
