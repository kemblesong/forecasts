-- +goose Up
-- +goose StatementBegin

-- Drop trading tables
DROP TABLE IF EXISTS trades;
DROP TABLE IF EXISTS positions;

-- Remove trading columns from questions
ALTER TABLE questions DROP COLUMN IF EXISTS yes_shares;
ALTER TABLE questions DROP COLUMN IF EXISTS no_shares;
ALTER TABLE questions DROP COLUMN IF EXISTS liquidity_param;
ALTER TABLE questions DROP COLUMN IF EXISTS mode;
DROP INDEX IF EXISTS idx_questions_mode;

-- Remove credit_balance from users
ALTER TABLE users DROP COLUMN IF EXISTS credit_balance;

-- Add optional per-question update interval
ALTER TABLE questions ADD COLUMN update_interval VARCHAR(10) DEFAULT 'hourly' CHECK (update_interval IN ('30m', 'hourly', '6h', 'daily'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove update_interval from questions
ALTER TABLE questions DROP COLUMN IF EXISTS update_interval;

-- Restore credit_balance to users
ALTER TABLE users ADD COLUMN credit_balance INTEGER NOT NULL DEFAULT 1000;

-- Restore trading columns to questions
ALTER TABLE questions ADD COLUMN mode VARCHAR(10) NOT NULL DEFAULT 'market' CHECK (mode IN ('market', 'pulse'));
ALTER TABLE questions ADD COLUMN yes_shares NUMERIC(20, 8) NOT NULL DEFAULT 0;
ALTER TABLE questions ADD COLUMN no_shares NUMERIC(20, 8) NOT NULL DEFAULT 0;
ALTER TABLE questions ADD COLUMN liquidity_param NUMERIC(10, 2) NOT NULL DEFAULT 100;
CREATE INDEX idx_questions_mode ON questions(mode);

-- Restore positions table
CREATE TABLE positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    yes_shares NUMERIC(20, 8) NOT NULL DEFAULT 0,
    no_shares NUMERIC(20, 8) NOT NULL DEFAULT 0,
    total_cost NUMERIC(20, 8) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, question_id)
);

CREATE INDEX idx_positions_user_id ON positions(user_id);
CREATE INDEX idx_positions_question_id ON positions(question_id);

-- Restore trades table
CREATE TABLE trades (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    side VARCHAR(10) NOT NULL CHECK (side IN ('yes', 'no')),
    shares NUMERIC(20, 8) NOT NULL,
    cost NUMERIC(20, 8) NOT NULL,
    price_before NUMERIC(10, 8) NOT NULL,
    price_after NUMERIC(10, 8) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trades_user_id ON trades(user_id);
CREATE INDEX idx_trades_question_id ON trades(question_id);
CREATE INDEX idx_trades_created_at ON trades(created_at);

-- +goose StatementEnd
