-- name: CreateQuestion :one
INSERT INTO questions (workspace_id, title, description, resolution_deadline, liquidity_param, created_by, mode)
VALUES ($1, $2, $3, $4, $5, $6, $7)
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

-- name: UpdateQuestionShares :one
UPDATE questions
SET yes_shares = $2, no_shares = $3
WHERE id = $1
RETURNING *;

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

-- name: ListOpenPulseQuestions :many
SELECT * FROM questions
WHERE mode = 'pulse' AND status = 'open'
ORDER BY created_at ASC;

-- name: UpdateQuestionProbability :one
UPDATE questions
SET current_probability = $2
WHERE id = $1
RETURNING *;
