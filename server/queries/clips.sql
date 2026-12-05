-- name: UpsertClip :one
INSERT INTO clips(user_id, device_id, kind, content, hash)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, hash) DO UPDATE
SET seq = EXCLUDED.seq,
    created_at = now(),
    device_id = EXCLUDED.device_id,
    deleted_at = NULL
RETURNING *;

-- name: ListClipsAfter :many
SELECT * FROM clips 
WHERE user_id = $1 AND seq > $2
ORDER BY seq
LIMIT $3; 

-- name: ListLatestClips :many
SELECT * FROM clips
WHERE user_id = $1 AND deleted_at IS NULL
ORDER BY seq DESC
LIMIT $2;

-- name: GetMaxClipSeq :one
SELECT COALESCE(MAX(seq), 0)::bigint FROM clips WHERE user_id = $1;

-- name: SoftDeleteClip :execrows
UPDATE clips 
SET deleted_at = now(), content = '', seq = nextval('clips_seq') 
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;