-- name: CreateDevice :one
INSERT INTO devices(user_id, name, platform, last_seen_at) VALUES($1, $2, $3, now()) RETURNING *;

-- name: GetActiveDevice :one
SELECT * FROM devices WHERE id=$1 AND user_id = $2 AND revoked_at ISNULL;

-- name: TouchDevice :exec
UPDATE devices SET last_seen_at = now() WHERE id = $1;

-- name: ListActiveDevices :many
SELECT * FROM devices WHERE user_id = $1 AND revoked_at IS NULL ORDER BY created_at;

-- name: RevokeDevice :execrows
UPDATE devices SET revoked_at = now() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: UpdateDeviceDetails :one
UPDATE devices SET name = $1, platform = $2 WHERE id = $3 AND user_id = $4 AND revoked_at IS NULL RETURNING *;

