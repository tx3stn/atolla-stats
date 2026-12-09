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

-- name: CreateListen :one
INSERT INTO
    listens (
        user_id,
        token_id,
        listened_at,
        received_at,
        artist_name,
        track_name,
        release_name,
        duration_ms,
        duration_played_ms,
        recording_mbid,
        release_mbid,
        release_group_mbid,
        media_server,
        media_server_id,
        media_server_item_id,
        media_server_album_id,
        media_server_playlist_id,
        submission_client,
        submission_client_version,
        additional_info,
        dedupe_key
    )
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (user_id, listened_at, dedupe_key) DO NOTHING
RETURNING id;

-- name: CreateListenArtist :exec
INSERT INTO listen_artists (listen_id, kind, artist_id)
VALUES (?, ?, ?)
ON CONFLICT (listen_id, kind, artist_id) DO NOTHING;

-- name: CreateListenTag :exec
INSERT INTO listen_tags (listen_id, tag)
VALUES (?, ?)
ON CONFLICT (listen_id, tag) DO NOTHING;
