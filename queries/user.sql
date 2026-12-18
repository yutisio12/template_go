-- name: GetUserByID :one
SELECT id, email, password_hash, full_name, is_active, token_version, created_at, updated_at
FROM users
WHERE id = sqlc.arg(id);

-- name: GetUserByEmail :one
SELECT id, email, password_hash, full_name, is_active, token_version, created_at, updated_at
FROM users
WHERE email = sqlc.arg(email);

-- name: ListUsers :many
SELECT id, email, password_hash, full_name, is_active, token_version, created_at, updated_at
FROM users
ORDER BY created_at DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, full_name, is_active, token_version, created_at, updated_at)
VALUES (sqlc.arg(id), sqlc.arg(email), sqlc.arg(password_hash), sqlc.arg(full_name), sqlc.arg(is_active), sqlc.arg(token_version), now(), now())
RETURNING id, email, password_hash, full_name, is_active, token_version, created_at, updated_at;

-- name: UpdateUser :one
UPDATE users
SET email = sqlc.arg(email),
    full_name = sqlc.arg(full_name),
    is_active = sqlc.arg(is_active),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING id, email, password_hash, full_name, is_active, token_version, created_at, updated_at;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = sqlc.arg(password_hash),
    token_version = token_version + 1,
    updated_at = now()
WHERE id = sqlc.arg(id);

-- name: DeleteUser :exec
DELETE FROM users WHERE id = sqlc.arg(id);

-- name: IncrementTokenVersion :exec
UPDATE users
SET token_version = token_version + 1,
    updated_at = now()
WHERE id = sqlc.arg(id);
