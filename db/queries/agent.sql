-- name: GetSubmissionDiagnosisContext :one
SELECT s.id AS submission_id,
       s.problem_version_id,
       p.slug,
       p.title,
       v.statement_md,
       v.time_limit_ms,
       v.memory_limit_kb,
       s.lang,
       s.mode,
       s.code,
       CASE
           WHEN s.mode = 'function' THEN COALESCE(v.drivers->>s.lang, '')
           ELSE ''
       END::text AS driver,
       s.state,
       s.verdict,
       s.failed_case
FROM submission s
JOIN problem p ON p.id = s.problem_id
JOIN problem_version v ON v.id = s.problem_version_id
WHERE s.id = $1 AND s.user_id = $2;

-- name: GetApprovedReferenceSolution :one
SELECT id, problem_version_id, kind, lang, code
FROM reference_solution
WHERE problem_version_id = $1
  AND approved = true
  AND kind = 'optimal'
ORDER BY CASE lang
             WHEN 'go' THEN 1
             WHEN 'python' THEN 2
             ELSE 3
         END
LIMIT 1;

-- name: InsertReferenceSolution :one
INSERT INTO reference_solution (id, problem_version_id, kind, lang, code, approved)
VALUES (
    sqlc.arg(id),
    sqlc.arg(problem_version_id),
    sqlc.arg(kind),
    sqlc.arg(lang),
    sqlc.arg(code),
    sqlc.arg(approved)
)
ON CONFLICT (problem_version_id, kind, lang) DO UPDATE
SET code = EXCLUDED.code,
    approved = EXCLUDED.approved
RETURNING *;

-- name: InsertLLMCall :one
INSERT INTO llm_call (
    id,
    user_id,
    submission_id,
    problem_version_id,
    purpose,
    model,
    prompt_tokens,
    completion_tokens,
    total_tokens,
    latency_ms,
    status,
    error_message
)
VALUES (
    sqlc.arg(id),
    sqlc.arg(user_id),
    sqlc.narg(submission_id)::char(26),
    sqlc.narg(problem_version_id)::char(26),
    sqlc.arg(purpose),
    sqlc.arg(model),
    sqlc.arg(prompt_tokens),
    sqlc.arg(completion_tokens),
    sqlc.arg(total_tokens),
    sqlc.arg(latency_ms),
    sqlc.arg(status),
    sqlc.arg(error_message)
)
RETURNING *;

-- name: GetPublishedProblemHintMeta :one
SELECT p.id AS problem_id,
       p.slug,
       p.title,
       p.difficulty,
       p.tags,
       v.id AS problem_version_id,
       v.statement_md,
       v.time_limit_ms,
       v.memory_limit_kb
FROM problem p
JOIN problem_version v ON v.id = p.current_version_id
WHERE p.slug = $1 AND p.status = 'published';

-- name: ListProblemVersionHints :many
SELECT level, content
FROM problem_hint
WHERE problem_version_id = $1
ORDER BY level ASC;

-- name: GetLatestFailedSubmissionForVersion :one
SELECT lang,
       mode,
       code,
       COALESCE(verdict, '')::text AS verdict,
       COALESCE(compile_output, '')::text AS compile_output,
       failed_case
FROM submission
WHERE user_id = $1
  AND problem_version_id = $2
  AND state = 'judged'
  AND verdict IS NOT NULL
  AND verdict <> 'AC'
ORDER BY created_at DESC, id DESC
LIMIT 1;
