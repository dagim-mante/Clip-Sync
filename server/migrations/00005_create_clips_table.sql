-- +goose Up
CREATE SEQUENCE clips_seq;

CREATE TABLE clips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    device_id UUID NOT NULL,
    kind TEXT NOT NULL DEFAULT 'text',
    content TEXT NOT NULL,
    hash TEXT NOT NULL,
    seq BIGINT NOT NULL DEFAULT nextval('clips_seq'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    
    CONSTRAINT clips_kind_check
    CHECK(kind IN ('text')),
    CONSTRAINT clips_hash_length
    CHECK(char_length(hash) = 64),
    -- safety net; the API enforces a lower limit (100 KB)
    CONSTRAINT clips_content_size
    CHECK (octet_length(content) <= 1048576),
    CONSTRAINT clips_live_or_tombstone
        CHECK ((deleted_at IS NULL) = (content <> '')),

    -- dedupe: the same content for one user is one row
    CONSTRAINT clips_user_hash_key UNIQUE(user_id, hash),

    -- sync cursor: WHERE user_id = $1 AND seq > $2 ORDER BY seq
    CONSTRAINT clips_user_seq_key UNIQUE(user_id, seq),

    -- a clip can only reference a device owned by the same user.
    -- NO ACTION (the default): devices are revoked, never deleted.
    CONSTRAINT clips_devices_fk 
    FOREIGN KEY (device_id, user_id) REFERENCES devices (id, user_id)
);

-- the sequence is dropped together with the table
ALTER SEQUENCE clips_seq OWNED BY clips.seq;

-- retention job: find old tombstones quickly
CREATE INDEX clips_deleted_at_idx ON clips (deleted_at) WHERE deleted_at IS NOT NULL;

-- +goose Down
DROP TABLE clips;
