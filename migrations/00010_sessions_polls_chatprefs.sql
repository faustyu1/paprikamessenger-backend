-- +goose Up
-- Sessions table
CREATE TABLE IF NOT EXISTS user_sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    device_name VARCHAR(255) DEFAULT '',
    ip VARCHAR(64) DEFAULT '',
    last_active BIGINT NOT NULL DEFAULT 0,
    created_at BIGINT NOT NULL DEFAULT 0,
    is_revoked BOOLEAN DEFAULT FALSE
);
CREATE INDEX IF NOT EXISTS idx_user_sessions_user_id ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_user_sessions_token_hash ON user_sessions(token_hash);

-- Chat member preferences
ALTER TABLE chat_members ADD COLUMN IF NOT EXISTS mute_until BIGINT DEFAULT 0;
ALTER TABLE chat_members ADD COLUMN IF NOT EXISTS is_archived BOOLEAN DEFAULT FALSE;
ALTER TABLE chat_members ADD COLUMN IF NOT EXISTS is_pinned BOOLEAN DEFAULT FALSE;

-- Polls
CREATE TABLE IF NOT EXISTS polls (
    id BIGSERIAL PRIMARY KEY,
    message_id BIGINT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    question VARCHAR(512) NOT NULL,
    is_multiple BOOLEAN DEFAULT FALSE,
    is_closed BOOLEAN DEFAULT FALSE,
    UNIQUE(message_id)
);

CREATE TABLE IF NOT EXISTS poll_options (
    id BIGSERIAL PRIMARY KEY,
    poll_id BIGINT NOT NULL REFERENCES polls(id) ON DELETE CASCADE,
    text VARCHAR(256) NOT NULL,
    votes_count BIGINT DEFAULT 0
);

CREATE TABLE IF NOT EXISTS poll_votes (
    poll_id BIGINT NOT NULL,
    option_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    PRIMARY KEY (poll_id, user_id, option_id),
    FOREIGN KEY (option_id) REFERENCES poll_options(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS poll_votes;
DROP TABLE IF EXISTS poll_options;
DROP TABLE IF EXISTS polls;
ALTER TABLE chat_members DROP COLUMN IF EXISTS mute_until;
ALTER TABLE chat_members DROP COLUMN IF EXISTS is_archived;
ALTER TABLE chat_members DROP COLUMN IF EXISTS is_pinned;
DROP TABLE IF EXISTS user_sessions;
