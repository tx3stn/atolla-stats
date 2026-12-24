-- MAX(listened_at) makes SQLite take the name columns from the latest listen.
-- name: TopTracksByListenCount :many
SELECT
    media_server_id,
    media_server_item_id,
    track_name,
    artist_name,
    release_name,
    CAST(TOTAL(duration_played_ms) AS INTEGER) AS listened_ms,
    COUNT(*) AS listen_count,
    MAX(listened_at) AS last_listened_at
FROM listens
WHERE
    user_id = sqlc.arg(user_id)
    AND listened_at >= sqlc.arg(from_unix)
    AND listened_at < sqlc.arg(to_unix)
    AND media_server_id IS NOT NULL
    AND media_server_item_id IS NOT NULL
GROUP BY media_server_id, media_server_item_id
ORDER BY
    listen_count DESC,
    listened_ms DESC,
    media_server_id ASC,
    media_server_item_id ASC
LIMIT sqlc.arg(row_limit);

-- MAX(listened_at) makes SQLite take the name columns from the latest listen.
-- name: TopTracksByListenedMs :many
SELECT
    media_server_id,
    media_server_item_id,
    track_name,
    artist_name,
    release_name,
    CAST(TOTAL(duration_played_ms) AS INTEGER) AS listened_ms,
    COUNT(*) AS listen_count,
    MAX(listened_at) AS last_listened_at
FROM listens
WHERE
    user_id = sqlc.arg(user_id)
    AND listened_at >= sqlc.arg(from_unix)
    AND listened_at < sqlc.arg(to_unix)
    AND media_server_id IS NOT NULL
    AND media_server_item_id IS NOT NULL
GROUP BY media_server_id, media_server_item_id
ORDER BY
    listened_ms DESC,
    listen_count DESC,
    media_server_id ASC,
    media_server_item_id ASC
LIMIT sqlc.arg(row_limit);

-- MAX(listened_at) makes SQLite take the name column from the latest listen.
-- name: TopAlbumsByListenCount :many
SELECT
    media_server_id,
    media_server_album_id,
    release_name,
    CAST(TOTAL(duration_played_ms) AS INTEGER) AS listened_ms,
    COUNT(*) AS listen_count,
    MAX(listened_at) AS last_listened_at
FROM listens
WHERE
    user_id = sqlc.arg(user_id)
    AND listened_at >= sqlc.arg(from_unix)
    AND listened_at < sqlc.arg(to_unix)
    AND media_server_id IS NOT NULL
    AND media_server_album_id IS NOT NULL
GROUP BY media_server_id, media_server_album_id
ORDER BY
    listen_count DESC,
    listened_ms DESC,
    media_server_id ASC,
    media_server_album_id ASC
LIMIT sqlc.arg(row_limit);

-- MAX(listened_at) makes SQLite take the name column from the latest listen.
-- name: TopAlbumsByListenedMs :many
SELECT
    media_server_id,
    media_server_album_id,
    release_name,
    CAST(TOTAL(duration_played_ms) AS INTEGER) AS listened_ms,
    COUNT(*) AS listen_count,
    MAX(listened_at) AS last_listened_at
FROM listens
WHERE
    user_id = sqlc.arg(user_id)
    AND listened_at >= sqlc.arg(from_unix)
    AND listened_at < sqlc.arg(to_unix)
    AND media_server_id IS NOT NULL
    AND media_server_album_id IS NOT NULL
GROUP BY media_server_id, media_server_album_id
ORDER BY
    listened_ms DESC,
    listen_count DESC,
    media_server_id ASC,
    media_server_album_id ASC
LIMIT sqlc.arg(row_limit);
