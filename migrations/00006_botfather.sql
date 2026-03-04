-- +goose Up
-- Create BotFather system bot
INSERT INTO users (id, username, password, bio, created_at, updated_at)
VALUES (999, 'botfather', '', 'Use me to create and manage your bots', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS bot_commands (
    id BIGSERIAL PRIMARY KEY,
    bot_id BIGINT REFERENCES bots(id) ON DELETE CASCADE,
    command VARCHAR(64) NOT NULL,
    description TEXT,
    handler_url TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(bot_id, command)
);

CREATE INDEX IF NOT EXISTS idx_bot_commands_bot ON bot_commands(bot_id);

-- +goose Down
DELETE FROM users WHERE id = 999;
DROP TABLE IF EXISTS bot_commands;
