-- name: CreateTrade :one
INSERT INTO trades (user_id, question_id, side, shares, cost, price_before, price_after)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetTradesByUser :many
SELECT * FROM trades
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetTradesByQuestion :many
SELECT * FROM trades
WHERE question_id = $1
ORDER BY created_at DESC;

-- name: GetTotalVolumeByQuestion :one
SELECT COALESCE(SUM(cost), 0)::NUMERIC(20, 8) as total_volume
FROM trades WHERE question_id = $1;
