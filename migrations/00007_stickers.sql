-- +goose Up
CREATE TABLE IF NOT EXISTS sticker_packs (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    title VARCHAR(100),
    creator_id BIGINT REFERENCES users(id),
    is_official BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS stickers (
    id BIGSERIAL PRIMARY KEY,
    pack_id BIGINT REFERENCES sticker_packs(id) ON DELETE CASCADE,
    file_url TEXT NOT NULL,
    emoji VARCHAR(10),
    width INTEGER DEFAULT 512,
    height INTEGER DEFAULT 512,
    file_size INTEGER,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stickers_pack ON stickers(pack_id);
CREATE INDEX IF NOT EXISTS idx_sticker_packs_creator ON sticker_packs(creator_id);

-- +goose Down
DROP TABLE IF EXISTS stickers;
DROP TABLE IF EXISTS sticker_packs;
