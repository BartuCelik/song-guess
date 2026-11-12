// Package store is the Postgres access layer.
package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Store struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Store { return &Store{db: db} }

type Song struct {
	ID          int64  `json:"id"`
	DeezerID    int64  `json:"-"`
	ISRC        string `json:"-"`
	Title       string `json:"title"`
	Artist      string `json:"artist"`
	Album       string `json:"album,omitempty"`
	CoverURL    string `json:"coverUrl,omitempty"`
	DurationSec int    `json:"durationSec,omitempty"`
}

type Playlist struct {
	ID               int64  `json:"id"`
	Slug             string `json:"slug"`
	Name             string `json:"name"`
	Description      string `json:"description,omitempty"`
	CoverURL         string `json:"coverUrl,omitempty"`
	DeezerPlaylistID int64  `json:"-"`
	SongCount        int    `json:"songCount"`
}

// ReplacePlaylist upserts the playlist (by slug) and its songs (by Deezer id),
// then sets the playlist's song list to exactly songs, in order. All or nothing.
func (s *Store) ReplacePlaylist(ctx context.Context, p Playlist, songs []Song) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var playlistID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO playlists (slug, name, description, cover_url, deezer_playlist_id, synced_at)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, 0), now())
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name, description = EXCLUDED.description, cover_url = EXCLUDED.cover_url,
			deezer_playlist_id = EXCLUDED.deezer_playlist_id, synced_at = now()
		RETURNING id`,
		p.Slug, p.Name, p.Description, p.CoverURL, p.DeezerPlaylistID).Scan(&playlistID)
	if err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM playlist_songs WHERE playlist_id = $1`, playlistID); err != nil {
		return 0, err
	}

	batch := &pgx.Batch{}
	for i, sg := range songs {
		batch.Queue(`
			WITH up AS (
				INSERT INTO songs (deezer_id, isrc, title, artist, album, cover_url, duration_sec)
				VALUES ($1, NULLIF($2, ''), $3, $4, NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, 0))
				ON CONFLICT (deezer_id) DO UPDATE SET
					isrc = EXCLUDED.isrc, title = EXCLUDED.title, artist = EXCLUDED.artist,
					album = EXCLUDED.album, cover_url = EXCLUDED.cover_url,
					duration_sec = EXCLUDED.duration_sec, updated_at = now()
				RETURNING id
			)
			INSERT INTO playlist_songs (playlist_id, song_id, position)
			SELECT $8, id, $9 FROM up
			ON CONFLICT DO NOTHING`,
			sg.DeezerID, sg.ISRC, sg.Title, sg.Artist, sg.Album, sg.CoverURL, sg.DurationSec, playlistID, i+1)
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return 0, err
	}
	return playlistID, tx.Commit(ctx)
}

func (s *Store) Playlists(ctx context.Context) ([]Playlist, error) {
	rows, err := s.db.Query(ctx, `
		SELECT p.id, p.slug, p.name, COALESCE(p.description, ''), COALESCE(p.cover_url, ''),
		       COALESCE(p.deezer_playlist_id, 0), count(ps.song_id)
		FROM playlists p
		LEFT JOIN playlist_songs ps ON ps.playlist_id = p.id
		GROUP BY p.id
		ORDER BY p.name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Playlist, error) {
		var p Playlist
		err := r.Scan(&p.ID, &p.Slug, &p.Name, &p.Description, &p.CoverURL, &p.DeezerPlaylistID, &p.SongCount)
		return p, err
	})
}

const songCols = `s.id, s.deezer_id, COALESCE(s.isrc, ''), s.title, s.artist,
	COALESCE(s.album, ''), COALESCE(s.cover_url, ''), COALESCE(s.duration_sec, 0)`

func scanSong(r pgx.CollectableRow) (Song, error) {
	var s Song
	err := r.Scan(&s.ID, &s.DeezerID, &s.ISRC, &s.Title, &s.Artist, &s.Album, &s.CoverURL, &s.DurationSec)
	return s, err
}

// SearchSongs is the Mode 1 autocomplete: substring or typo-tolerant word match
// on "title artist", ignoring case and Turkish diacritics. An empty playlistSlug searches the whole catalog.
func (s *Store) SearchSongs(ctx context.Context, q, playlistSlug string, limit int) ([]Song, error) {
	rows, err := s.db.Query(ctx, `
		WITH q AS (SELECT fold_tr($1) AS q)
		SELECT `+songCols+`
		FROM songs s, q
		WHERE (s.search_text LIKE '%' || q.q || '%' OR q.q <% s.search_text)
		  AND ($2 = '' OR EXISTS (
		        SELECT 1 FROM playlist_songs ps JOIN playlists p ON p.id = ps.playlist_id
		        WHERE p.slug = $2 AND ps.song_id = s.id))
		ORDER BY word_similarity(q.q, s.search_text) DESC, s.title
		LIMIT $3`, q, playlistSlug, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanSong)
}

func (s *Store) Song(ctx context.Context, id int64) (Song, error) {
	rows, err := s.db.Query(ctx, `SELECT `+songCols+` FROM songs s WHERE s.id = $1`, id)
	if err != nil {
		return Song{}, err
	}
	song, err := pgx.CollectExactlyOneRow(rows, scanSong)
	if errors.Is(err, pgx.ErrNoRows) {
		return Song{}, ErrNotFound
	}
	return song, err
}
