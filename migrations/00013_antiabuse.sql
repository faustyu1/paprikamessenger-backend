-- +goose Up

-- One ECDSA key = one account
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_banned BOOLEAN NOT NULL DEFAULT FALSE;
CREATE UNIQUE INDEX IF NOT EXISTS users_public_key_key ON users (public_key);

-- Track registration attempts per IP for daily limit
CREATE TABLE IF NOT EXISTS registration_logs (
    id         BIGSERIAL PRIMARY KEY,
    ip         VARCHAR(64) NOT NULL,
    created_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_registration_logs_ip_created ON registration_logs (ip, created_at);

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS is_banned;
DROP INDEX IF EXISTS users_public_key_key;
DROP TABLE IF EXISTS registration_logs;
