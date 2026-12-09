-- +goose Up
CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE tokens (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    device_name TEXT NOT NULL,
    hash BLOB NOT NULL UNIQUE,
    created_at INTEGER NOT NULL,
    last_used_at INTEGER
) STRICT;

CREATE TABLE listens (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_id INTEGER REFERENCES tokens (id) ON DELETE SET NULL,
    listened_at INTEGER NOT NULL,
    received_at INTEGER NOT NULL,
    artist_name TEXT NOT NULL,
    track_name TEXT NOT NULL,
    release_name TEXT,
    duration_ms INTEGER,
    duration_played_ms INTEGER,
    recording_mbid TEXT,
    release_mbid TEXT,
    release_group_mbid TEXT,
    media_server TEXT,
    media_server_id TEXT,
    media_server_item_id TEXT,
    media_server_album_id TEXT,
    media_server_playlist_id TEXT,
    submission_client TEXT,
    submission_client_version TEXT,
    additional_info TEXT,
    dedupe_key TEXT NOT NULL,
    UNIQUE (user_id, listened_at, dedupe_key)
) STRICT;

CREATE INDEX listens_token_id ON listens (token_id);

CREATE TABLE listen_artists (
    listen_id INTEGER NOT NULL REFERENCES listens (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (
        kind IN ('media_server', 'media_server_album', 'musicbrainz')
    ),
    artist_id TEXT NOT NULL,
    PRIMARY KEY (listen_id, kind, artist_id)
) STRICT;

CREATE TABLE listen_tags (
    listen_id INTEGER NOT NULL REFERENCES listens (id) ON DELETE CASCADE,
    tag TEXT NOT NULL,
    PRIMARY KEY (listen_id, tag)
) STRICT;
