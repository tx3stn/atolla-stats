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
