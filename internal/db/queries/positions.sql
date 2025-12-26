-- name: GetPosition :one
SELECT * FROM positions WHERE user_id = $1 AND question_id = $2;

-- name: UpsertPosition :one
INSERT INTO positions (user_id, question_id, yes_shares, no_shares, total_cost, updated_at)
VALUES ($1, $2, $3, $4, $5, NOW())
ON CONFLICT (user_id, question_id)
DO UPDATE SET
    yes_shares = positions.yes_shares + EXCLUDED.yes_shares,
    no_shares = positions.no_shares + EXCLUDED.no_shares,
    total_cost = positions.total_cost + EXCLUDED.total_cost,
    updated_at = NOW()
RETURNING *;

-- name: GetPositionsByUser :many
SELECT * FROM positions
WHERE user_id = $1
ORDER BY updated_at DESC;

-- name: GetPositionsByQuestion :many
SELECT * FROM positions WHERE question_id = $1;
