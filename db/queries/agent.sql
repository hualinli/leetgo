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

-- name: UpsertProblemHint :exec
INSERT INTO problem_hint (problem_version_id, level, content)
VALUES (sqlc.arg(problem_version_id), sqlc.arg(level), sqlc.arg(content))
ON CONFLICT (problem_version_id, level) DO UPDATE
SET content = EXCLUDED.content;

-- name: InsertHackCandidate :one
INSERT INTO hack_candidate (
    id,
    problem_id,
    problem_version_id,
    submission_id,
    submitted_by,
    input,
    expected_output,
    actual_output,
    user_verdict,
    analysis
)
SELECT sqlc.arg(id),
       s.problem_id,
       s.problem_version_id,
       s.id,
       s.user_id,
       sqlc.arg(input),
       sqlc.arg(expected_output),
       sqlc.arg(actual_output),
       sqlc.arg(user_verdict),
       sqlc.arg(analysis)
FROM submission s
WHERE s.id = sqlc.arg(submission_id)
  AND s.user_id = sqlc.arg(submitted_by)
RETURNING *;

-- name: ListHackCandidates :many
SELECT hc.id,
       hc.problem_id,
       p.slug,
       p.title,
       hc.problem_version_id,
       hc.submission_id,
       hc.submitted_by,
       hc.input,
       hc.expected_output,
       hc.actual_output,
       hc.user_verdict,
       hc.analysis,
       hc.status,
       hc.created_at,
       hc.reviewed_at
FROM hack_candidate hc
JOIN problem p ON p.id = hc.problem_id
WHERE (sqlc.arg(status)::text = '' OR hc.status = sqlc.arg(status)::text)
ORDER BY hc.created_at DESC, hc.id DESC
LIMIT sqlc.arg(page_limit)::integer;

-- name: LockHackCandidateForReview :one
SELECT hc.id,
       hc.problem_id,
       p.slug,
       p.title,
       p.current_version_id,
       hc.problem_version_id,
       hc.submission_id,
       hc.submitted_by,
       hc.input,
       hc.expected_output,
       hc.actual_output,
       hc.user_verdict,
       hc.analysis,
       hc.status,
       hc.created_at,
       hc.reviewed_at
FROM hack_candidate hc
JOIN problem p ON p.id = hc.problem_id
WHERE hc.id = $1
FOR UPDATE OF hc, p;

-- name: UpdateHackCandidateStatus :one
UPDATE hack_candidate
SET status = sqlc.arg(status),
    reviewed_at = clock_timestamp()
WHERE id = sqlc.arg(id)
  AND status = 'pending'
RETURNING *;

-- name: GetMaxEdgeOrdinal :one
SELECT COALESCE(MAX(ordinal), 0)::integer
FROM test_case
WHERE problem_version_id = $1
  AND kind = 'edge';

-- name: ListProblemVersionReferences :many
SELECT kind, lang, code, approved
FROM reference_solution
WHERE problem_version_id = $1;

-- name: CopyProblemVersionHints :exec
INSERT INTO problem_hint (problem_version_id, level, content)
SELECT sqlc.arg(target_version_id), src.level, src.content
FROM problem_hint src
WHERE src.problem_version_id = sqlc.arg(source_version_id)
ON CONFLICT (problem_version_id, level) DO NOTHING;

-- name: GetProblemVersionNumber :one
SELECT ver
FROM problem_version
WHERE id = $1;
