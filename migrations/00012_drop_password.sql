-- +goose Up
ALTER TABLE users DROP COLUMN IF EXISTS password;

-- +goose Down
ALTER TABLE users ADD COLUMN IF NOT EXISTS password VARCHAR(255);
