-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: CreateUser :one
INSERT INTO users(email, name, password_hash) VALUES($1, $2, $3) RETURNING *;

-- name: CreateDevice :one
INSERT INTO devices(user_id, name, platform) VALUES($1, $2, $3) RETURNING *;