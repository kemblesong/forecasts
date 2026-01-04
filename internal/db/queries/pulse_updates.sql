-- name: CreatePulseUpdate :one
INSERT INTO pulse_updates (question_id, probability, reasoning, sources)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListPulseUpdatesByQuestion :many
SELECT * FROM pulse_updates
WHERE question_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetLatestPulseUpdate :one
SELECT * FROM pulse_updates
WHERE question_id = $1
ORDER BY created_at DESC
LIMIT 1;
