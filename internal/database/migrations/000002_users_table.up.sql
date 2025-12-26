CREATE TABLE IF NOT EXISTS users(
    telegram_id BIGINT PRIMARY KEY,
    username      VARCHAR(255),
    filters JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);