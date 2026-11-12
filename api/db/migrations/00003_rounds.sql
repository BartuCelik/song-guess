-- +goose Up
-- A Mode 1 round. The client only sees the uuid, never song_id, so it cannot
-- look up the answer. Finished is derived: solved, or attempts reached the max.
-- shortcut: old rounds are never deleted; add a periodic cleanup when the table grows.
CREATE TABLE rounds (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    playlist_id bigint      NOT NULL REFERENCES playlists (id) ON DELETE CASCADE,
    song_id     bigint      NOT NULL REFERENCES songs (id) ON DELETE CASCADE,
    attempts    integer     NOT NULL DEFAULT 0, -- wrong guesses + skips
    solved      boolean     NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE rounds;
