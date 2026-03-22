-- +goose Up
CREATE TABLE IF NOT EXISTS message_reactions (
    id         BIGSERIAL PRIMARY KEY,
    message_id BIGINT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    emoji      VARCHAR(32) NOT NULL,
    created_at BIGINT NOT NULL DEFAULT 0,
    UNIQUE(message_id, user_id, emoji)
);
CREATE INDEX IF NOT EXISTS idx_reactions_message ON message_reactions(message_id);

ALTER TABLE chats ADD COLUMN IF NOT EXISTS pinned_message_id BIGINT REFERENCES messages(id);
ALTER TABLE chats ADD COLUMN IF NOT EXISTS invite_token VARCHAR(64);
CREATE UNIQUE INDEX IF NOT EXISTS idx_chats_invite_token ON chats(invite_token) WHERE invite_token IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS message_reactions;
ALTER TABLE chats DROP COLUMN IF EXISTS pinned_message_id;
ALTER TABLE chats DROP COLUMN IF EXISTS invite_token;
