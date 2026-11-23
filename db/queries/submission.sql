-- name: InsertSubmission :one
INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, code)
SELECT sqlc.arg(id), sqlc.arg(user_id), p.id, p.current_version_id, sqlc.arg(lang), sqlc.arg(code)
FROM problem p
WHERE p.slug = sqlc.arg(slug) AND p.status = 'published'
RETURNING *;

-- name: GetOwnedSubmission :one
SELECT sqlc.embed(s), p.slug
FROM submission s
JOIN problem p ON p.id = s.problem_id
WHERE s.id = $1 AND s.user_id = $2;

-- name: GetJudgeTask :one
SELECT j.id AS job_id,
       s.id AS submission_id,
       s.problem_version_id,
       s.lang,
       s.code,
       s.state,
       COALESCE(v.contract_json->>'mode', '')::text AS mode,
       v.time_limit_ms,
       v.memory_limit_kb
FROM judge_job j
JOIN submission s ON s.id = j.submission_id
JOIN problem_version v ON v.id = s.problem_version_id
WHERE j.id = $1;

-- name: ProblemVersionExists :one
SELECT EXISTS (
    SELECT 1 FROM problem_version WHERE id = $1
)::boolean;

-- name: ListProblemVersionTestCases :many
SELECT id, kind, ordinal, input, expected
FROM test_case
WHERE problem_version_id = $1
ORDER BY CASE kind
             WHEN 'sample' THEN 1
             WHEN 'hidden' THEN 2
             WHEN 'edge' THEN 3
             ELSE 4
         END,
         ordinal;

-- name: CompleteSubmissionByJob :execrows
UPDATE submission s
SET state = sqlc.arg(state),
    verdict = sqlc.arg(verdict),
    time_ms = sqlc.narg(time_ms),
    memory_kb = sqlc.narg(memory_kb),
    passed_cases = sqlc.narg(passed_cases),
    total_cases = sqlc.narg(total_cases),
    compile_output = sqlc.narg(compile_output),
    failed_case = sqlc.narg(failed_case),
    judged_at = clock_timestamp()
FROM judge_job j
WHERE j.id = sqlc.arg(job_id)
  AND s.id = j.submission_id
  AND s.state = 'queued';

-- name: GetSubmissionStateByJob :one
SELECT s.state
FROM judge_job j
JOIN submission s ON s.id = j.submission_id
WHERE j.id = $1;
