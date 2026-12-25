-- name: InsertJudgeJob :exec
INSERT INTO judge_job (id, submission_id) VALUES ($1, $2);

-- name: LockUnpublishedJudgeJobByID :one
SELECT id
FROM judge_job
WHERE id = $1 AND published_at IS NULL
FOR UPDATE;

-- name: LockUnpublishedJudgeJob :one
SELECT id
FROM judge_job
WHERE published_at IS NULL
ORDER BY created_at, id
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: MarkJudgeJobPublished :exec
UPDATE judge_job SET published_at = clock_timestamp() WHERE id = $1;

-- name: SummarizeStaleQueuedSubmissions :one
SELECT count(*) FILTER (WHERE j.published_at IS NULL AND s.created_at <= sqlc.arg(cutoff)::timestamptz)::bigint AS unpublished_count,
       COALESCE(min(s.created_at) FILTER (WHERE j.published_at IS NULL AND s.created_at <= sqlc.arg(cutoff)::timestamptz), 'epoch'::timestamptz)::timestamptz AS oldest_unpublished_at,
       count(*) FILTER (WHERE j.published_at IS NOT NULL AND j.published_at <= sqlc.arg(cutoff)::timestamptz)::bigint AS published_count,
       COALESCE(min(j.published_at) FILTER (WHERE j.published_at IS NOT NULL AND j.published_at <= sqlc.arg(cutoff)::timestamptz), 'epoch'::timestamptz)::timestamptz AS oldest_published_at
FROM submission s
JOIN judge_job j ON j.submission_id = s.id
WHERE s.state = 'queued';

-- name: ListStalePublishedQueuedSubmissions :many
SELECT s.id AS submission_id,
       j.id AS job_id,
       s.created_at,
       j.published_at
FROM submission s
JOIN judge_job j ON j.submission_id = s.id
WHERE s.state = 'queued'
  AND j.published_at IS NOT NULL
  AND j.published_at <= sqlc.arg(cutoff)::timestamptz
ORDER BY j.published_at ASC, j.id ASC
LIMIT sqlc.arg(max_rows)::integer;
