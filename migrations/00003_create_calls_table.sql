-- +goose Up
CREATE TABLE IF NOT EXISTS calls (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMP,
    duration INTEGER DEFAULT 0,
    
    caller_id BIGINT NOT NULL REFERENCES users(id),
    callee_id BIGINT NOT NULL REFERENCES users(id),
    
    status VARCHAR(20) NOT NULL DEFAULT 'initiated',
    call_type VARCHAR(10) NOT NULL DEFAULT 'audio',
    
    CONSTRAINT chk_status CHECK (status IN ('initiated', 'ringing', 'active', 'ended', 'missed', 'rejected')),
    CONSTRAINT chk_call_type CHECK (call_type IN ('audio', 'video'))
);

CREATE INDEX idx_calls_caller ON calls(caller_id);
CREATE INDEX idx_calls_callee ON calls(callee_id);
CREATE INDEX idx_calls_created ON calls(created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS calls;
