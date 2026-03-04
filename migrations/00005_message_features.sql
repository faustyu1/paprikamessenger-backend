-- +goose Up
ALTER TABLE messages ADD COLUMN IF NOT EXISTS edited_at TIMESTAMP;
ALTER TABLE messages ADD COLUMN IF NOT EXISTS reply_to_message_id BIGINT REFERENCES messages(id);
ALTER TABLE messages ADD COLUMN IF NOT EXISTS forwarded_from_user_id BIGINT REFERENCES users(id);
ALTER TABLE messages ADD COLUMN IF NOT EXISTS forwarded_from_chat_id BIGINT REFERENCES chats(id);

CREATE INDEX IF NOT EXISTS idx_messages_reply_to ON messages(reply_to_message_id);
CREATE INDEX IF NOT EXISTS idx_messages_forwarded_user ON messages(forwarded_from_user_id);

-- +goose Down
ALTER TABLE messages DROP COLUMN IF EXISTS edited_at;
ALTER TABLE messages DROP COLUMN IF EXISTS reply_to_message_id;
ALTER TABLE messages DROP COLUMN IF EXISTS forwarded_from_user_id;
ALTER TABLE messages DROP COLUMN IF EXISTS forwarded_from_chat_id;
