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

-- name: GetTokenByHash :one
SELECT
    tokens.id AS token_id,
    users.id AS user_id,
    users.username
FROM tokens
INNER JOIN users ON tokens.user_id = users.id
WHERE tokens.hash = ?;

-- name: ListTokens :many
SELECT
    tokens.id,
    users.username,
    tokens.device_name,
    tokens.created_at,
    tokens.last_used_at
FROM tokens
INNER JOIN users ON tokens.user_id = users.id
ORDER BY tokens.id;

-- name: DeleteToken :execrows
DELETE FROM tokens
WHERE id = ?;

-- name: TouchToken :exec
UPDATE tokens SET last_used_at = ?
WHERE id = ?;
