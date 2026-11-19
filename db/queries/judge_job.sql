-- name: InsertJudgeJob :exec
INSERT INTO judge_job (id, submission_id) VALUES ($1, $2);

-- name: LockUnpublishedJudgeJob :one
SELECT id
FROM judge_job
WHERE published_at IS NULL
ORDER BY created_at, id
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: MarkJudgeJobPublished :exec
UPDATE judge_job SET published_at = clock_timestamp() WHERE id = $1;
