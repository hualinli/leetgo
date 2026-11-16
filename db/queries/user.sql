-- name: CreateUser :one
INSERT INTO users (id, email, nickname, password_hash)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: UpdateUser :one
UPDATE users SET nickname = CASE WHEN @set_nickname::boolean THEN @nickname::text ELSE nickname END,
  avatar_url = CASE WHEN @set_avatar::boolean THEN @avatar_url::text ELSE avatar_url END,
  updated_at = now()
WHERE id = @id RETURNING *;

-- name: UpdateUserPassword :execrows
UPDATE users SET password_hash = $2, credential_version = credential_version + 1, updated_at = now() WHERE id = $1;
