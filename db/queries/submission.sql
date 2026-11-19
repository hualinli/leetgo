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
