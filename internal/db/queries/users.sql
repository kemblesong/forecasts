-- name: CreateUser :one
INSERT INTO users (email, name, avatar_url, workspace_id, role, password_hash)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUsersByWorkspace :many
SELECT * FROM users WHERE workspace_id = $1 ORDER BY created_at ASC;

-- name: UpdateUserCredits :one
UPDATE users SET credit_balance = credit_balance + $2 WHERE id = $1
RETURNING *;

-- name: GetLeaderboard :many
SELECT * FROM users
WHERE workspace_id = $1
ORDER BY credit_balance DESC
LIMIT $2;

-- name: UpdateUserName :one
UPDATE users SET name = $2 WHERE id = $1
RETURNING *;

-- name: UpdateUserPassword :one
UPDATE users SET password_hash = $2 WHERE id = $1
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
