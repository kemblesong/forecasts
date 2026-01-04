-- +goose Up
-- +goose StatementBegin
CREATE TABLE pulse_updates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    probability NUMERIC(5, 2) NOT NULL,
    reasoning TEXT NOT NULL,
    sources TEXT[],
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pulse_updates_question_id ON pulse_updates(question_id);
CREATE INDEX idx_pulse_updates_created_at ON pulse_updates(created_at);
-- +goose StatementEnd

-- +goose Down
DROP TABLE IF EXISTS pulse_updates;
