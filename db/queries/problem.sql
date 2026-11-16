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
