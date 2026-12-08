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

-- name: CreateListen :exec
INSERT INTO
    listens (
        user_id,
        token_id,
        listened_at,
        received_at,
        artist_name,
        track_name,
        release_name,
        additional_info,
        dedupe_key
    )
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (user_id, listened_at, dedupe_key) DO NOTHING;
