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
    user_id = @user_id
    AND listened_at >= @from_unix
    AND listened_at < @to_unix
    AND media_server_id IS NOT NULL
    AND media_server_item_id IS NOT NULL
GROUP BY media_server_id, media_server_item_id
ORDER BY
    listen_count DESC,
    listened_ms DESC,
    media_server_id ASC,
    media_server_item_id ASC
LIMIT @row_limit;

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
    user_id = @user_id
    AND listened_at >= @from_unix
    AND listened_at < @to_unix
    AND media_server_id IS NOT NULL
    AND media_server_item_id IS NOT NULL
GROUP BY media_server_id, media_server_item_id
ORDER BY
    listened_ms DESC,
    listen_count DESC,
    media_server_id ASC,
    media_server_item_id ASC
LIMIT @row_limit;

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
    user_id = @user_id
    AND listened_at >= @from_unix
    AND listened_at < @to_unix
    AND media_server_id IS NOT NULL
    AND media_server_album_id IS NOT NULL
GROUP BY media_server_id, media_server_album_id
ORDER BY
    listen_count DESC,
    listened_ms DESC,
    media_server_id ASC,
    media_server_album_id ASC
LIMIT @row_limit;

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
    user_id = @user_id
    AND listened_at >= @from_unix
    AND listened_at < @to_unix
    AND media_server_id IS NOT NULL
    AND media_server_album_id IS NOT NULL
GROUP BY media_server_id, media_server_album_id
ORDER BY
    listened_ms DESC,
    listen_count DESC,
    media_server_id ASC,
    media_server_album_id ASC
LIMIT @row_limit;

-- name: TopArtistsByListenCount :many
SELECT
    listens.media_server_id,
    listen_artists.artist_id,
    CAST(TOTAL(listens.duration_played_ms) AS INTEGER) AS listened_ms,
    COUNT(*) AS listen_count
FROM listens
INNER JOIN listen_artists ON listens.id = listen_artists.listen_id
WHERE
    listens.user_id = @user_id
    AND listens.listened_at >= @from_unix
    AND listens.listened_at < @to_unix
    AND listens.media_server_id IS NOT NULL
    AND listen_artists.kind = 'media_server'
GROUP BY listens.media_server_id, listen_artists.artist_id
ORDER BY
    listen_count DESC,
    listened_ms DESC,
    listens.media_server_id ASC,
    listen_artists.artist_id ASC
LIMIT @row_limit;

-- name: TopArtistsByListenedMs :many
SELECT
    listens.media_server_id,
    listen_artists.artist_id,
    CAST(TOTAL(listens.duration_played_ms) AS INTEGER) AS listened_ms,
    COUNT(*) AS listen_count
FROM listens
INNER JOIN listen_artists ON listens.id = listen_artists.listen_id
WHERE
    listens.user_id = @user_id
    AND listens.listened_at >= @from_unix
    AND listens.listened_at < @to_unix
    AND listens.media_server_id IS NOT NULL
    AND listen_artists.kind = 'media_server'
GROUP BY listens.media_server_id, listen_artists.artist_id
ORDER BY
    listened_ms DESC,
    listen_count DESC,
    listens.media_server_id ASC,
    listen_artists.artist_id ASC
LIMIT @row_limit;

-- name: TopPlaylistsByListenCount :many
SELECT
    media_server_id,
    media_server_playlist_id,
    CAST(TOTAL(duration_played_ms) AS INTEGER) AS listened_ms,
    COUNT(*) AS listen_count
FROM listens
WHERE
    user_id = @user_id
    AND listened_at >= @from_unix
    AND listened_at < @to_unix
    AND media_server_id IS NOT NULL
    AND media_server_playlist_id IS NOT NULL
GROUP BY media_server_id, media_server_playlist_id
ORDER BY
    listen_count DESC,
    listened_ms DESC,
    media_server_id ASC,
    media_server_playlist_id ASC
LIMIT @row_limit;

-- name: TopPlaylistsByListenedMs :many
SELECT
    media_server_id,
    media_server_playlist_id,
    CAST(TOTAL(duration_played_ms) AS INTEGER) AS listened_ms,
    COUNT(*) AS listen_count
FROM listens
WHERE
    user_id = @user_id
    AND listened_at >= @from_unix
    AND listened_at < @to_unix
    AND media_server_id IS NOT NULL
    AND media_server_playlist_id IS NOT NULL
GROUP BY media_server_id, media_server_playlist_id
ORDER BY
    listened_ms DESC,
    listen_count DESC,
    media_server_id ASC,
    media_server_playlist_id ASC
LIMIT @row_limit;

-- name: ListensNewestFirst :many
SELECT
    listened_at,
    media_server_id,
    media_server_item_id,
    track_name,
    artist_name,
    CAST((
        SELECT JSON_GROUP_ARRAY(listen_artists.artist_id)
        FROM listen_artists
        WHERE
            listen_artists.listen_id = listens.id
            AND listen_artists.kind = 'media_server'
    ) AS TEXT) AS artist_ids,
    media_server_album_id,
    release_name,
    media_server_playlist_id,
    duration_played_ms
FROM listens
WHERE
    user_id = @user_id
    AND listened_at >= @from_unix
    AND listened_at < @to_unix
    AND media_server_id IS NOT NULL
    AND media_server_item_id IS NOT NULL
ORDER BY listened_at DESC, id DESC
LIMIT @row_limit;

-- name: ListensOldestFirst :many
SELECT
    listened_at,
    media_server_id,
    media_server_item_id,
    track_name,
    artist_name,
    CAST((
        SELECT JSON_GROUP_ARRAY(listen_artists.artist_id)
        FROM listen_artists
        WHERE
            listen_artists.listen_id = listens.id
            AND listen_artists.kind = 'media_server'
    ) AS TEXT) AS artist_ids,
    media_server_album_id,
    release_name,
    media_server_playlist_id,
    duration_played_ms
FROM listens
WHERE
    user_id = @user_id
    AND listened_at >= @from_unix
    AND listened_at < @to_unix
    AND media_server_id IS NOT NULL
    AND media_server_item_id IS NOT NULL
ORDER BY listened_at ASC, id ASC
LIMIT @row_limit;
