-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens(id, user_id, device_id, token_hash, expires_at) VALUES($1, $2, $3, $4, $5);

-- name: GetRefreshToken :one
SELECT * FROM refresh_tokens WHERE id = $1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1;

-- name: RevokeDeviceRefreshToken :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE device_id = $1;