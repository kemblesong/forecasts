-- +goose Up
-- +goose StatementBegin
CREATE TABLE questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    title VARCHAR(500) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed', 'resolved')),
    resolution_deadline TIMESTAMPTZ,
    resolved_outcome VARCHAR(10) CHECK (resolved_outcome IN ('yes', 'no') OR resolved_outcome IS NULL),
    yes_shares NUMERIC(20, 8) NOT NULL DEFAULT 0,
    no_shares NUMERIC(20, 8) NOT NULL DEFAULT 0,
    liquidity_param NUMERIC(10, 2) NOT NULL DEFAULT 100,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    resolved_by UUID REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_questions_workspace_id ON questions(workspace_id);
CREATE INDEX idx_questions_status ON questions(status);
CREATE INDEX idx_questions_created_by ON questions(created_by);
-- +goose StatementEnd

-- +goose Down
DROP TABLE IF EXISTS questions;
