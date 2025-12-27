-- name: CreateWorkspace :one
INSERT INTO workspaces (name, slug, owner_id, invite_code)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetWorkspaceByID :one
SELECT * FROM workspaces WHERE id = $1;

-- name: GetWorkspaceBySlug :one
SELECT * FROM workspaces WHERE slug = $1;

-- name: GetWorkspaceByInviteCode :one
SELECT * FROM workspaces WHERE invite_code = $1;

-- name: UpdateWorkspaceOwner :exec
UPDATE workspaces SET owner_id = $2 WHERE id = $1;

-- name: ListWorkspaces :many
SELECT * FROM workspaces ORDER BY created_at DESC;

-- name: UpdateWorkspaceName :one
UPDATE workspaces SET name = $2 WHERE id = $1
RETURNING *;

-- name: UpdateWorkspaceInviteCode :one
UPDATE workspaces SET invite_code = $2 WHERE id = $1
RETURNING *;
