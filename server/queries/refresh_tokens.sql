-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens(id, user_id, device_id, token_hash, expires_at) VALUES($1, $2, $3, $4, $5);