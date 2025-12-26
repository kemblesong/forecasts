-- +goose Up
-- +goose StatementBegin
CREATE TABLE positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    yes_shares NUMERIC(20, 8) NOT NULL DEFAULT 0,
    no_shares NUMERIC(20, 8) NOT NULL DEFAULT 0,
    total_cost NUMERIC(20, 8) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, question_id)
);

CREATE INDEX idx_positions_user_id ON positions(user_id);
CREATE INDEX idx_positions_question_id ON positions(question_id);
-- +goose StatementEnd

-- +goose Down
DROP TABLE IF EXISTS positions;
