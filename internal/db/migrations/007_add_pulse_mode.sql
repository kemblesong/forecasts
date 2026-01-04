-- +goose Up
-- +goose StatementBegin
ALTER TABLE questions ADD COLUMN mode VARCHAR(10) NOT NULL DEFAULT 'market' CHECK (mode IN ('market', 'pulse'));
ALTER TABLE questions ADD COLUMN current_probability NUMERIC(5, 2) NOT NULL DEFAULT 50.00;
CREATE INDEX idx_questions_mode ON questions(mode);
-- +goose StatementEnd

-- +goose Down
DROP INDEX IF EXISTS idx_questions_mode;
ALTER TABLE questions DROP COLUMN IF EXISTS current_probability;
ALTER TABLE questions DROP COLUMN IF EXISTS mode;
