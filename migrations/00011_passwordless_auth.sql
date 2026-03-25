-- +goose Up

-- Make password optional (backward compat — existing accounts keep their hash)
ALTER TABLE users ALTER COLUMN password DROP NOT NULL;

-- Encrypted key backup (client encrypts private key with PIN-derived key before sending)
ALTER TABLE users ADD COLUMN IF NOT EXISTS encrypted_key_backup TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS key_backup_salt TEXT;

-- One-time challenges for passwordless login (challenge-response)
CREATE TABLE IF NOT EXISTS auth_challenges (
    id VARCHAR(36) PRIMARY KEY,        -- UUID
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    challenge VARCHAR(64) NOT NULL,    -- 32 bytes as hex
    expires_at BIGINT NOT NULL,
    used BOOLEAN DEFAULT FALSE
);
CREATE INDEX IF NOT EXISTS idx_auth_challenges_user_id ON auth_challenges(user_id);
CREATE INDEX IF NOT EXISTS idx_auth_challenges_expires_at ON auth_challenges(expires_at);

-- QR login sessions (Device B creates, Device A confirms)
CREATE TABLE IF NOT EXISTS qr_sessions (
    id VARCHAR(36) PRIMARY KEY,        -- UUID shown in QR code
    challenge VARCHAR(64) NOT NULL,    -- hex challenge signed by Device A
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    token TEXT,                        -- JWT for Device B, set when confirmed
    expires_at BIGINT NOT NULL,
    confirmed BOOLEAN DEFAULT FALSE
);
CREATE INDEX IF NOT EXISTS idx_qr_sessions_expires_at ON qr_sessions(expires_at);

-- +goose Down
DROP TABLE IF EXISTS qr_sessions;
DROP TABLE IF EXISTS auth_challenges;
ALTER TABLE users DROP COLUMN IF EXISTS key_backup_salt;
ALTER TABLE users DROP COLUMN IF EXISTS encrypted_key_backup;
ALTER TABLE users ALTER COLUMN password SET NOT NULL;
