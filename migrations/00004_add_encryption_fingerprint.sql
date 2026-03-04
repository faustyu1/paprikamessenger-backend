-- +goose Up
ALTER TABLE users ADD COLUMN IF NOT EXISTS encryption_fingerprint TEXT;

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS encryption_fingerprint;
