-- Optional starter bank for local development. Existing problems are preserved.
-- Run with: psql "$DATABASE_SOURCE" -f db/seed/problems.sql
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
    statement_md text NOT NULL
) ON COMMIT DROP;

INSERT INTO seed_problems VALUES
    ('01K00000000000000000000001', '01K00000000000000000000101', 'range-sum-queries',
     '区间和查询', 1, '["数组","前缀和"]',
     $statement$给定一个整数数组，然后回答 q 次区间求和。每次查询给出下标 l 和 r，输出闭区间 [l, r] 内的元素和。下标从 0 开始。

输入第一行包含 n 和 q，第二行包含 n 个整数，之后 q 行各包含 l 和 r。
每个查询输出一行整数，顺序与输入一致。

1 ≤ n, q ≤ 200000，0 ≤ l ≤ r < n，数组元素的绝对值不超过 10⁹。Go 实现可用 int64 保存区间和。$statement$),
    ('01K00000000000000000000002', '01K00000000000000000000102', 'longest-budget-window',
     '预算内的最长连续区间', 2, '["数组","滑动窗口"]',
     $statement$给定 n 天的非负花费和预算 b，求总花费不超过 b 的连续区间的最大长度。可以选择空区间，其长度为 0。

输入第一行包含 n 和 b，第二行包含 n 个非负整数，依次表示每天的花费。
输出一个整数，表示最大长度。

1 ≤ n ≤ 200000，0 ≤ b ≤ 10¹⁵，每天的花费不超过 10⁹。$statement$),
    ('01K00000000000000000000003', '01K00000000000000000000103', 'minimum-grid-route-cost',
     '网格最小通行费', 2, '["矩阵","动态规划"]',
     $statement$给定一个 n 行 m 列的非负费用网格，从左上角走到右下角，每次只能向右或向下走一格。求经过格子的最小费用总和，起点和终点也要计费。

输入第一行包含 n 和 m，之后 n 行各包含 m 个整数。
输出一个整数，表示最小费用总和。

1 ≤ n, m ≤ 500，每格费用在 [0, 10⁹] 内。$statement$);

INSERT INTO problem (id, slug, title, difficulty, tags, status)
SELECT id, slug, title, difficulty, tags, 'staging'
FROM seed_problems
ON CONFLICT (slug) DO NOTHING;

INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb, templates)
SELECT seed.version_id, seed.id, 1, seed.statement_md, '{"mode":"stdin_stdout"}', 2000, 65536,
       jsonb_build_object('python', E'import sys\n\n# 在这里读入数据并输出答案。\n',
                          'go', E'package main\n\nfunc main() {\n\t// 在这里读入数据并输出答案。\n}\n')
FROM seed_problems seed
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
WHERE p.status = 'staging' AND p.current_version_id IS NULL
ON CONFLICT (problem_id, ver) DO NOTHING;

INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected)
SELECT sample.id, v.id, 'sample', sample.ordinal, sample.input, sample.expected
FROM (VALUES
    ('01K00000000000000000000201', 'range-sum-queries', 1, E'5 3\n3 -2 4 1 -1\n0 4\n1 3\n2 2', E'5\n3\n4'),
    ('01K00000000000000000000202', 'range-sum-queries', 2, E'1 1\n-7\n0 0', '-7'),
    ('01K00000000000000000000203', 'longest-budget-window', 1, E'6 5\n2 1 4 0 1 3', '3'),
    ('01K00000000000000000000204', 'longest-budget-window', 2, E'5 0\n3 0 0 1 0', '2'),
    ('01K00000000000000000000205', 'minimum-grid-route-cost', 1, E'3 3\n1 3 1\n1 5 1\n4 2 1', '7'),
    ('01K00000000000000000000206', 'minimum-grid-route-cost', 2, E'1 1\n8', '8')
) AS sample(id, slug, ordinal, input, expected)
JOIN seed_problems seed ON seed.slug = sample.slug
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
JOIN problem_version v ON v.id = seed.version_id AND v.problem_id = p.id
WHERE p.status = 'staging' AND p.current_version_id IS NULL
ON CONFLICT (problem_version_id, kind, ordinal) DO NOTHING;

-- 为全新导入及尚未修改的已导入种子题目幂等补充隐藏与边界用例。
INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected)
SELECT hidden.id, v.id, hidden.kind, hidden.ordinal, hidden.input, hidden.expected
FROM (VALUES
    ('01K00000000000000000000211', 'range-sum-queries', 'hidden', 1, E'6 4\n-5 10 -3 7 -2 4\n0 5\n1 4\n0 0\n3 5', E'11\n12\n-5\n9'),
    ('01K00000000000000000000212', 'range-sum-queries', 'edge', 1, E'4 2\n1000000000 1000000000 1000000000 1000000000\n0 3\n1 3', E'4000000000\n3000000000'),
    ('01K00000000000000000000213', 'range-sum-queries', 'edge', 2, E'3 2\n-1000000000 0 -1000000000\n0 2\n1 1', E'-2000000000\n0'),
    ('01K00000000000000000000214', 'longest-budget-window', 'hidden', 1, E'7 6\n5 5 1 2 1 1 1', '5'),
    ('01K00000000000000000000215', 'longest-budget-window', 'edge', 1, E'4 3\n4 5 6 7', '0'),
    ('01K00000000000000000000216', 'longest-budget-window', 'edge', 2, E'3 3000000000\n1000000000 1000000000 1000000000', '3'),
    ('01K00000000000000000000217', 'minimum-grid-route-cost', 'hidden', 1, E'2 4\n1 10 1 1\n1 1 1 1', '5'),
    ('01K00000000000000000000218', 'minimum-grid-route-cost', 'edge', 1, E'1 4\n1000000000 0 1000000000 1000000000', '3000000000'),
    ('01K00000000000000000000219', 'minimum-grid-route-cost', 'edge', 2, E'4 1\n3\n0\n4\n2', '9')
) AS hidden(id, slug, kind, ordinal, input, expected)
JOIN seed_problems seed ON seed.slug = hidden.slug
JOIN problem p ON p.id = seed.id AND p.slug = seed.slug
JOIN problem_version v ON v.id = seed.version_id AND v.problem_id = p.id
WHERE (p.status = 'staging' AND p.current_version_id IS NULL) OR p.current_version_id = v.id
ON CONFLICT DO NOTHING;

UPDATE problem p
SET current_version_id = v.id, status = 'published'
FROM seed_problems seed
JOIN problem_version v ON v.id = seed.version_id AND v.problem_id = seed.id
WHERE p.id = seed.id AND p.slug = seed.slug AND p.status = 'staging' AND p.current_version_id IS NULL;

COMMIT;
