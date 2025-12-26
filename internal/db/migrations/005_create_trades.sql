-- +goose Up
-- +goose StatementBegin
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
CREATE INDEX idx_trades_created_at ON trades(created_at DESC);
-- +goose StatementEnd

-- +goose Down
DROP TABLE IF EXISTS trades;
