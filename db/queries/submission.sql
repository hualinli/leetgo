-- name: GetPublishedProblemVersionForSubmit :one
SELECT p.id AS problem_id,
       p.current_version_id,
       COALESCE(v.contract_json->'modes', '["stdin_stdout"]'::jsonb)::jsonb AS modes
FROM problem p
JOIN problem_version v ON v.problem_id = p.id AND v.id = p.current_version_id
WHERE p.slug = $1 AND p.status = 'published';

-- name: InsertSubmission :one
INSERT INTO submission (id, user_id, problem_id, problem_version_id, lang, mode, code, request_id)
VALUES (
    sqlc.arg(id),
    sqlc.arg(user_id),
    sqlc.arg(problem_id),
    sqlc.arg(problem_version_id),
    sqlc.arg(lang),
    sqlc.arg(mode),
    sqlc.arg(code),
    sqlc.narg(request_id)::varchar(64)
)
RETURNING *;

-- name: GetOwnedSubmissionByRequestID :one
SELECT sqlc.embed(s), p.slug
FROM submission s
JOIN problem p ON p.id = s.problem_id
WHERE s.user_id = $1 AND s.request_id = $2;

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
       s.mode,
       v.time_limit_ms,
       v.memory_limit_kb,
       CASE
           WHEN s.mode = 'function' THEN COALESCE(v.drivers->>s.lang, '')
           ELSE ''
       END::text AS driver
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

-- name: CompleteSubmissionByJob :many
WITH updated AS (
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
      AND s.state = 'queued'
    RETURNING s.id, s.user_id, s.problem_id, s.state, s.verdict, s.judged_at
),
upserted AS (
    INSERT INTO user_problem_status (user_id, problem_id, status, first_ac_at)
    SELECT u.user_id,
           u.problem_id,
           CASE WHEN u.verdict = 'AC' THEN 'solved'::text ELSE 'attempted'::text END,
           CASE WHEN u.verdict = 'AC' THEN u.judged_at ELSE NULL::timestamptz END
    FROM updated u
    WHERE u.state = 'judged'
    ON CONFLICT (user_id, problem_id) DO UPDATE
    SET status = 'solved',
        first_ac_at = COALESCE(user_problem_status.first_ac_at, EXCLUDED.first_ac_at)
    WHERE EXCLUDED.status = 'solved'
      AND user_problem_status.status <> 'solved'
)
SELECT id FROM updated;

-- name: ListUserProblemStatuses :many
SELECT p.slug, p.no, p.title, p.difficulty, ups.status, ups.first_ac_at
FROM user_problem_status ups
JOIN problem p ON p.id = ups.problem_id
WHERE ups.user_id = sqlc.arg(user_id)
  AND (sqlc.arg(status)::text = '' OR ups.status = sqlc.arg(status)::text)
  AND (
      coalesce(cardinality(sqlc.arg(slugs)::text[]), 0) = 0
      OR p.slug = ANY(sqlc.arg(slugs)::text[])
  )
ORDER BY ups.first_ac_at DESC NULLS LAST, p.no NULLS LAST, p.slug;

-- name: ListOwnedSubmissions :many
SELECT s.id,
       p.slug,
       s.problem_version_id,
       s.lang,
       s.mode,
       s.state,
       s.verdict,
       s.created_at,
       s.time_ms,
       s.memory_kb,
       s.passed_cases,
       s.total_cases,
       s.judged_at
FROM submission s
JOIN problem p ON p.id = s.problem_id
WHERE s.user_id = sqlc.arg(user_id)
  AND (sqlc.arg(slug)::text = '' OR p.slug = sqlc.arg(slug)::text)
  AND (
      sqlc.narg(before_created_at)::timestamptz IS NULL
      OR (s.created_at, s.id) < (sqlc.narg(before_created_at)::timestamptz, sqlc.narg(before_id)::char(26))
  )
ORDER BY s.created_at DESC, s.id DESC
LIMIT sqlc.arg(page_limit)::integer;

-- name: GetSubmissionStateByJob :one
SELECT s.state
FROM judge_job j
JOIN submission s ON s.id = j.submission_id
WHERE j.id = $1;

-- name: ListRecentPracticedProblems :many
SELECT recent.slug,
       recent.no,
       recent.title,
       recent.difficulty,
       recent.tags,
       recent.last_submission_id,
       recent.last_language,
       recent.last_mode,
       recent.last_state,
       recent.last_verdict,
       recent.last_practiced_at
FROM (
    SELECT DISTINCT ON (s.problem_id)
           p.slug,
           p.no,
           p.title,
           p.difficulty,
           p.tags,
           s.id AS last_submission_id,
           s.lang AS last_language,
           s.mode AS last_mode,
           s.state AS last_state,
           COALESCE(s.verdict, '')::text AS last_verdict,
           s.created_at AS last_practiced_at
    FROM submission s
    JOIN problem p ON p.id = s.problem_id
    WHERE s.user_id = sqlc.arg(user_id)
      AND p.status = 'published'
    ORDER BY s.problem_id, s.created_at DESC, s.id DESC
) recent
ORDER BY recent.last_practiced_at DESC, recent.no ASC
LIMIT sqlc.arg(page_limit)::integer;

-- name: GetDifficultyProgressStats :many
SELECT p.difficulty,
       COUNT(*)::integer AS total_count,
       COUNT(*) FILTER (WHERE ups.status = 'solved')::integer AS solved_count,
       COUNT(*) FILTER (WHERE ups.status = 'attempted')::integer AS attempted_count
FROM problem p
LEFT JOIN user_problem_status ups
       ON ups.problem_id = p.id AND ups.user_id = sqlc.arg(user_id)
WHERE p.status = 'published'
GROUP BY p.difficulty
ORDER BY p.difficulty ASC;

-- name: GetTagProgressStats :many
SELECT tag_elem::text AS tag,
       COUNT(*)::integer AS total_count,
       COUNT(*) FILTER (WHERE ups.status = 'solved')::integer AS solved_count
FROM problem p
CROSS JOIN LATERAL jsonb_array_elements_text(p.tags) AS tag_elem
LEFT JOIN user_problem_status ups
       ON ups.problem_id = p.id AND ups.user_id = sqlc.arg(user_id)
WHERE p.status = 'published'
GROUP BY tag_elem
ORDER BY solved_count DESC, total_count DESC, tag_elem ASC;

-- name: GetSubmissionLanguageStats :many
SELECT lang,
       COUNT(*)::integer AS submissions,
       COUNT(*) FILTER (WHERE verdict = 'AC')::integer AS accepted
FROM submission
WHERE user_id = sqlc.arg(user_id)
  AND state = 'judged'
GROUP BY lang
ORDER BY submissions DESC, lang ASC;

-- name: GetSubmissionVerdictStats :many
SELECT COALESCE(verdict, '')::text AS verdict,
       COUNT(*)::integer AS submissions
FROM submission
WHERE user_id = sqlc.arg(user_id)
  AND state = 'judged'
  AND verdict IS NOT NULL
GROUP BY verdict
ORDER BY submissions DESC, verdict ASC;

-- name: ListUserDailySubmissionActivity :many
SELECT ((created_at + make_interval(mins => sqlc.arg(tz_offset_minutes)::integer)) AT TIME ZONE 'UTC')::date AS activity_date,
       COUNT(*)::integer AS submissions,
       COUNT(*) FILTER (WHERE state = 'judged' AND verdict = 'AC')::integer AS accepted
FROM submission
WHERE user_id = sqlc.arg(user_id)
GROUP BY activity_date
ORDER BY activity_date ASC;
