-- name: InsertAuthoringJob :one
INSERT INTO authoring_job (id, created_by, prompt, difficulty, tags, extra_notes)
VALUES (
    sqlc.arg(id),
    sqlc.arg(created_by),
    sqlc.arg(prompt),
    sqlc.arg(difficulty),
    sqlc.arg(tags),
    sqlc.arg(extra_notes)
)
RETURNING *;

-- name: GetAuthoringJob :one
SELECT *
FROM authoring_job
WHERE id = $1;

-- name: ListAuthoringJobs :many
SELECT *
FROM authoring_job
WHERE (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit)::integer;

-- name: LockUnpublishedAuthoringJob :one
SELECT id
FROM authoring_job
WHERE id = $1 AND published_at IS NULL
FOR UPDATE;

-- name: LockNextUnpublishedAuthoringJob :one
SELECT id
FROM authoring_job
WHERE published_at IS NULL
ORDER BY created_at, id
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: MarkAuthoringJobPublished :exec
UPDATE authoring_job
SET published_at = clock_timestamp(),
    updated_at = clock_timestamp()
WHERE id = $1 AND published_at IS NULL;

-- name: ClaimAuthoringJob :one
UPDATE authoring_job
SET status = 'running',
    current_stage = 's1_contract',
    updated_at = clock_timestamp()
WHERE id = $1
  AND status IN ('queued', 'running')
RETURNING *;

-- name: UpdateAuthoringJobProgress :execrows
UPDATE authoring_job
SET current_stage = sqlc.arg(current_stage),
    repair_rounds = sqlc.arg(repair_rounds),
    report_json = COALESCE(sqlc.narg(report_json), report_json),
    updated_at = clock_timestamp()
WHERE id = sqlc.arg(id)
  AND status = 'running';

-- name: CompleteAuthoringJob :one
UPDATE authoring_job
SET status = sqlc.arg(status),
    current_stage = sqlc.arg(current_stage),
    repair_rounds = sqlc.arg(repair_rounds),
    draft_json = COALESCE(sqlc.narg(draft_json), draft_json),
    report_json = COALESCE(sqlc.narg(report_json), report_json),
    error_message = sqlc.arg(error_message),
    updated_at = clock_timestamp(),
    finished_at = clock_timestamp()
WHERE id = sqlc.arg(id)
  AND status IN ('queued', 'running')
RETURNING *;

-- name: LockAuthoringJobForPublish :one
SELECT *
FROM authoring_job
WHERE id = $1
FOR UPDATE;

-- name: MarkAuthoringJobPublishedProblem :one
UPDATE authoring_job
SET status = 'published',
    published_problem_id = sqlc.arg(published_problem_id),
    published_slug = sqlc.arg(published_slug),
    updated_at = clock_timestamp()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: ListRecentAuthoringJobPresetRefs :many
SELECT
  id,
  status,
  extra_notes,
  COALESCE(published_slug, '')::text AS published_slug,
  COALESCE(draft_json->>'slug', '')::text AS draft_slug
FROM authoring_job
ORDER BY created_at DESC, id DESC
LIMIT 500;

-- name: ListExistingProblemSlugs :many
SELECT slug
FROM problem
WHERE slug = ANY(sqlc.arg(slugs)::text[]);

-- name: DiscardAuthoringJob :one
UPDATE authoring_job
SET status = 'discarded',
    updated_at = clock_timestamp(),
    finished_at = COALESCE(finished_at, clock_timestamp())
WHERE id = $1
  AND status IN ('ready_for_review', 'needs_review', 'failed')
RETURNING *;
