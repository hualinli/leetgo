-- name: GetPublishedProblem :one
SELECT p.slug, p.title, p.difficulty, p.no, v.statement_md, v.time_limit_ms, v.memory_limit_kb, v.templates,
       COALESCE(v.contract_json->'modes', '["stdin_stdout"]'::jsonb)::jsonb AS modes,
       COALESCE((
           SELECT jsonb_agg(jsonb_build_object('input', c.input, 'expected_output', c.expected)
                            ORDER BY c.ordinal)
           FROM test_case c
           WHERE c.problem_version_id = v.id AND c.kind = 'sample'
       ), '[]'::jsonb)::jsonb AS samples
FROM problem p
JOIN problem_version v ON v.problem_id = p.id AND v.id = p.current_version_id
WHERE p.slug = $1 AND p.status = 'published';

-- name: GetEditableProblem :one
SELECT p.slug, p.title, p.difficulty, p.no, v.statement_md, v.time_limit_ms, v.memory_limit_kb, v.templates,
       COALESCE(v.contract_json->'modes', '["stdin_stdout"]'::jsonb)::jsonb AS modes,
       COALESCE((
           SELECT jsonb_agg(jsonb_build_object('input', c.input, 'expected_output', c.expected)
                            ORDER BY c.ordinal)
           FROM test_case c
           WHERE c.problem_version_id = v.id AND c.kind = 'sample'
       ), '[]'::jsonb)::jsonb AS samples
FROM problem p
JOIN problem_version v ON v.problem_id = p.id AND v.id = p.current_version_id
WHERE p.slug = $1 AND p.status IN ('published', 'archived');

-- name: GetPublishedProblemRunConfig :one
SELECT v.time_limit_ms, v.memory_limit_kb, v.drivers,
       COALESCE(v.contract_json->'modes', '["stdin_stdout"]'::jsonb)::jsonb AS modes,
       COALESCE((
           SELECT jsonb_agg(jsonb_build_object('input', c.input, 'expected_output', c.expected)
                            ORDER BY c.ordinal)
           FROM test_case c
           WHERE c.problem_version_id = v.id AND c.kind = 'sample'
       ), '[]'::jsonb)::jsonb AS samples
FROM problem p
JOIN problem_version v ON v.problem_id = p.id AND v.id = p.current_version_id
WHERE p.slug = $1 AND p.status = 'published';

-- name: GetAdminProblem :one
SELECT p.slug, p.title, p.difficulty, p.no, p.status, v.ver, v.statement_md, v.time_limit_ms, v.memory_limit_kb, v.templates, v.drivers,
       COALESCE(v.contract_json->'modes', '["stdin_stdout"]'::jsonb)::jsonb AS modes,
       COALESCE((
           SELECT jsonb_agg(jsonb_build_object('input', c.input, 'expected_output', c.expected)
                            ORDER BY c.ordinal)
           FROM test_case c
           WHERE c.problem_version_id = v.id AND c.kind = 'sample'
       ), '[]'::jsonb)::jsonb AS samples,
       COALESCE((
           SELECT jsonb_agg(jsonb_build_object('input', c.input, 'expected_output', c.expected)
                            ORDER BY c.ordinal)
           FROM test_case c
           WHERE c.problem_version_id = v.id AND c.kind = 'hidden'
             AND c.input IS NOT NULL AND c.expected IS NOT NULL
       ), '[]'::jsonb)::jsonb AS hidden_cases,
       COALESCE((
           SELECT jsonb_agg(jsonb_build_object('input', c.input, 'expected_output', c.expected)
                            ORDER BY c.ordinal)
           FROM test_case c
           WHERE c.problem_version_id = v.id AND c.kind = 'edge'
             AND c.input IS NOT NULL AND c.expected IS NOT NULL
       ), '[]'::jsonb)::jsonb AS edge_cases
FROM problem p
JOIN problem_version v ON v.problem_id = p.id AND v.id = p.current_version_id
WHERE p.slug = $1 AND p.status IN ('published', 'archived');

-- name: ListPublishedProblems :many
SELECT slug, title, difficulty, tags, no
FROM problem
WHERE status = 'published' AND no > sqlc.arg(after_no)::integer
  AND (sqlc.arg(tag)::text = '' OR tags ? sqlc.arg(tag)::text)
  AND (sqlc.arg(query)::text = '' OR strpos(lower(title), lower(sqlc.arg(query)::text)) > 0)
ORDER BY no
LIMIT sqlc.arg(page_limit)::integer;

-- name: ListAdminProblems :many
SELECT slug, title, difficulty, tags, no, status
FROM problem
WHERE status IN ('published', 'archived')
  AND no > sqlc.arg(after_no)::integer
  AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
ORDER BY no
LIMIT sqlc.arg(page_limit)::integer;

-- name: InsertProblem :exec
INSERT INTO problem (id, slug, title, difficulty, tags, status)
VALUES ($1, $2, $3, $4, $5, 'staging');

-- name: InsertFirstProblemVersion :exec
INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb, templates, drivers)
VALUES (sqlc.arg(id), sqlc.arg(problem_id), 1, sqlc.arg(statement_md),
        jsonb_build_object('modes', sqlc.arg(modes)::jsonb), sqlc.arg(time_limit_ms),
        sqlc.arg(memory_limit_kb), sqlc.arg(templates), sqlc.arg(drivers));

-- name: InsertProblemTestCase :exec
INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: PublishProblem :one
UPDATE problem SET current_version_id = $2, status = 'published'
WHERE id = $1
RETURNING no;

-- name: LockEditableProblem :one
SELECT id, current_version_id FROM problem
WHERE slug = $1 AND status IN ('published', 'archived')
FOR UPDATE;

-- name: GetProblemVersionConfig :one
SELECT COALESCE(contract_json->'modes', '["stdin_stdout"]'::jsonb)::jsonb AS modes,
       templates,
       drivers
FROM problem_version
WHERE id = $1;

-- name: InsertNextProblemVersion :exec
INSERT INTO problem_version (id, problem_id, ver, statement_md, contract_json, time_limit_ms, memory_limit_kb, templates, drivers)
SELECT sqlc.arg(id), src.problem_id,
       (SELECT max(ver) + 1 FROM problem_version WHERE problem_id = src.problem_id),
       COALESCE(sqlc.narg(statement_md)::text, src.statement_md),
       CASE
           WHEN sqlc.narg(modes)::jsonb IS NOT NULL
               THEN (src.contract_json - 'mode') || jsonb_build_object('modes', sqlc.narg(modes)::jsonb)
           ELSE src.contract_json
       END,
       src.time_limit_ms, src.memory_limit_kb,
       COALESCE(sqlc.narg(templates)::jsonb, src.templates),
       COALESCE(sqlc.narg(drivers)::jsonb, src.drivers)
FROM problem_version src
WHERE src.id = sqlc.arg(previous_id);

-- name: ListProblemVersionCaseIDs :many
SELECT id FROM test_case
WHERE problem_version_id = $1
  AND (
    (kind = 'sample' AND sqlc.arg(copy_samples)::boolean)
    OR (kind = 'hidden' AND sqlc.arg(copy_hidden)::boolean)
    OR (kind = 'edge' AND sqlc.arg(copy_edge)::boolean)
  );

-- name: CopyProblemVersionCases :exec
INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected, input_ref, expected_ref)
SELECT ids.target_id, sqlc.arg(version_id), src.kind, src.ordinal,
       src.input, src.expected, src.input_ref, src.expected_ref
FROM (
    SELECT unnest(sqlc.arg(source_ids)::text[]) AS source_id,
           unnest(sqlc.arg(target_ids)::text[]) AS target_id
) ids
JOIN test_case src ON src.id = ids.source_id::char(26);

-- name: SetCurrentProblemVersion :exec
UPDATE problem SET current_version_id = $2 WHERE id = $1;

-- name: ArchiveProblem :execrows
UPDATE problem SET status = 'archived'
WHERE slug = $1 AND status IN ('published', 'archived');

-- name: RestoreProblem :execrows
UPDATE problem SET status = 'published'
WHERE slug = $1 AND status IN ('published', 'archived') AND current_version_id IS NOT NULL;

-- name: GetPublishedProblemIDBySlug :one
SELECT id
FROM problem
WHERE slug = $1 AND status = 'published';

-- name: InsertUserProblemFavorite :exec
INSERT INTO user_problem_favorite (user_id, problem_id)
VALUES ($1, $2)
ON CONFLICT (user_id, problem_id) DO NOTHING;

-- name: DeleteUserProblemFavoriteBySlug :exec
DELETE FROM user_problem_favorite f
USING problem p
WHERE f.problem_id = p.id
  AND f.user_id = $1
  AND p.slug = $2;

-- name: ListUserFavoriteProblems :many
SELECT p.slug, p.title, p.difficulty, p.tags, p.no, f.created_at AS favorited_at
FROM user_problem_favorite f
JOIN problem p ON p.id = f.problem_id
WHERE f.user_id = $1
  AND p.status = 'published'
ORDER BY f.created_at DESC, p.no ASC;
