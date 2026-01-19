-- name: CreateQuestion :one
INSERT INTO questions (workspace_id, title, description, resolution_deadline, created_by, update_interval)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetQuestionByID :one
SELECT * FROM questions WHERE id = $1;

-- name: ListQuestionsByWorkspace :many
SELECT * FROM questions
WHERE workspace_id = $1
ORDER BY created_at DESC;

-- name: ListQuestionsByStatus :many
SELECT * FROM questions
WHERE workspace_id = $1 AND status = $2
ORDER BY created_at DESC;

-- name: ResolveQuestion :one
UPDATE questions
SET status = 'resolved', resolved_outcome = $2, resolved_at = NOW(), resolved_by = $3
WHERE id = $1
RETURNING *;

-- name: CloseQuestion :exec
UPDATE questions SET status = 'closed' WHERE id = $1;

-- name: ReassignQuestions :exec
UPDATE questions SET created_by = $2 WHERE created_by = $1;

-- name: ListLiveQuestions :many
SELECT q.*, u.name as creator_name
FROM questions q
JOIN users u ON q.created_by = u.id
WHERE q.workspace_id = $1 AND q.status IN ('open', 'closed')
ORDER BY q.created_at DESC;

-- name: ListResolvedQuestions :many
SELECT q.*, u.name as creator_name
FROM questions q
JOIN users u ON q.created_by = u.id
WHERE q.workspace_id = $1 AND q.status = 'resolved'
ORDER BY q.resolved_at DESC
LIMIT $2;

-- name: ListQuestionsByCreator :many
SELECT q.*, u.name as creator_name
FROM questions q
JOIN users u ON q.created_by = u.id
WHERE q.created_by = $1
ORDER BY
    CASE WHEN q.status = 'closed' THEN 0
         WHEN q.status = 'open' THEN 1
         ELSE 2 END,
    q.created_at DESC;

-- name: ListOpenQuestions :many
SELECT * FROM questions
WHERE status = 'open'
ORDER BY created_at ASC;

-- name: UpdateQuestionProbability :one
UPDATE questions
SET current_probability = $2
WHERE id = $1
RETURNING *;

-- name: ListQuestionsDueForUpdate :many
SELECT q.* FROM questions q
LEFT JOIN LATERAL (
    SELECT created_at FROM pulse_updates
    WHERE question_id = q.id
    ORDER BY created_at DESC
    LIMIT 1
) lpu ON true
WHERE q.status = 'open'
AND (
    lpu.created_at IS NULL
    OR NOW() - lpu.created_at >= CASE q.update_interval
        WHEN '30m' THEN INTERVAL '30 minutes'
        WHEN 'hourly' THEN INTERVAL '1 hour'
        WHEN '6h' THEN INTERVAL '6 hours'
        WHEN 'daily' THEN INTERVAL '1 day'
        ELSE INTERVAL '1 hour'
    END
)
ORDER BY q.created_at ASC;
