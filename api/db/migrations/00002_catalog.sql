-- +goose Up
-- Folds Turkish letters to ASCII and lowercases, so "simarik" finds "Şımarık".
-- translate runs before lower because lower('İ') is 'i̇' (two code points) in most locales.
-- +goose StatementBegin
CREATE FUNCTION fold_tr(t text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN lower(translate(t, 'ŞşİıĞğÜüÖöÇçÂâÎîÛû', 'SsIiGgUuOoCcAaIiUu'));
-- +goose StatementEnd

-- Songs are keyed by Deezer track id. Preview URLs are signed and expire,
-- so they are never stored; fetch them fresh via GET /track/{id}.
CREATE TABLE songs (
    id           bigserial PRIMARY KEY,
    deezer_id    bigint      NOT NULL UNIQUE,
    isrc         text,
    title        text        NOT NULL,
    artist       text        NOT NULL,
    album        text,
    cover_url    text,
    duration_sec integer,
    -- Mode 1 autocomplete searches this with pg_trgm (typo tolerant).
    search_text  text GENERATED ALWAYS AS (fold_tr(title || ' ' || artist)) STORED,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- ISRC links the same recording across services (future Spotify matching).
CREATE INDEX songs_isrc_idx ON songs (isrc);
CREATE INDEX songs_search_trgm_idx ON songs USING gin (search_text gin_trgm_ops);

-- Curated themed lists ("Türkçe Pop Karışık", "Rock Mix").
CREATE TABLE playlists (
    id                 bigserial PRIMARY KEY,
    slug               text        NOT NULL UNIQUE,
    name               text        NOT NULL,
    description        text,
    cover_url          text,
    -- Source playlist on Deezer; NULL for hand-built lists.
    deezer_playlist_id bigint UNIQUE,
    synced_at          timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE playlist_songs (
    playlist_id bigint  NOT NULL REFERENCES playlists (id) ON DELETE CASCADE,
    song_id     bigint  NOT NULL REFERENCES songs (id) ON DELETE CASCADE,
    position    integer NOT NULL,
    PRIMARY KEY (playlist_id, song_id)
);

CREATE INDEX playlist_songs_song_idx ON playlist_songs (song_id);

-- +goose Down
DROP TABLE playlist_songs;
DROP TABLE playlists;
DROP TABLE songs;
DROP FUNCTION fold_tr(text);
