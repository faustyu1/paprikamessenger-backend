-- +goose Up
ALTER TABLE messages ADD COLUMN IF NOT EXISTS expires_at BIGINT;
CREATE INDEX IF NOT EXISTS idx_messages_expires_at ON messages(expires_at) WHERE expires_at IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_messages_expires_at;
ALTER TABLE messages DROP COLUMN IF EXISTS expires_at;
