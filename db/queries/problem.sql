-- name: GetPublishedProblem :one
SELECT p.slug, p.title, p.difficulty, p.no, v.statement_md, v.time_limit_ms, v.memory_limit_kb, v.templates,
       COALESCE(v.contract_json->>'mode', '')::text AS mode,
       COALESCE((
           SELECT jsonb_agg(jsonb_build_object('input', c.sample_input, 'expected_output', c.sample_expected)
                            ORDER BY c.ordinal)
           FROM test_case c
           WHERE c.problem_version_id = v.id AND c.kind = 'sample'
       ), '[]'::jsonb)::jsonb AS samples
FROM problem p
JOIN problem_version v ON v.problem_id = p.id AND v.id = p.current_version_id
WHERE p.slug = $1 AND p.status = 'published';

-- name: ListPublishedProblems :many
SELECT slug, title, difficulty, tags, no
FROM problem
WHERE status = 'published' AND no > sqlc.arg(after_no)::integer
  AND (sqlc.arg(tag)::text = '' OR tags ? sqlc.arg(tag)::text)
ORDER BY no
LIMIT sqlc.arg(page_limit)::integer;

-- name: InsertProblem :exec
INSERT INTO problem (id, slug, title, difficulty, tags, status)
VALUES ($1, $2, $3, $4, $5, 'staging');

-- name: InsertFirstProblemVersion :exec
INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb, templates)
VALUES (sqlc.arg(id), sqlc.arg(problem_id), 1, sqlc.arg(statement_md),
        jsonb_build_object('mode', sqlc.arg(run_mode)::text), sqlc.arg(time_limit_ms),
        sqlc.arg(memory_limit_kb), sqlc.arg(templates));

-- name: InsertProblemSample :exec
INSERT INTO test_case (id, problem_version_id, kind, ordinal, sample_input, sample_expected)
VALUES ($1, $2, 'sample', $3, $4, $5);

-- name: PublishProblem :one
UPDATE problem SET current_version_id = $2, status = 'published'
WHERE id = $1
RETURNING no;
