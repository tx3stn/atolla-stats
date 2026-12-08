-- name: CreateUser :exec
INSERT INTO users (username, created_at)
VALUES (?, ?)
ON CONFLICT (username) DO NOTHING;

-- name: GetUserID :one
SELECT id FROM users
WHERE username = ?;

-- name: CreateToken :exec
INSERT INTO tokens (user_id, device_name, hash, created_at)
VALUES (?, ?, ?, ?);

-- name: GetUsernameByTokenHash :one
SELECT users.username FROM tokens
INNER JOIN users ON tokens.user_id = users.id
WHERE tokens.hash = ?;
