package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/BartuCelik/song-guess/api/internal/game"
)

// ErrConflict means the round changed since it was read (e.g. a double-tapped guess).
var ErrConflict = errors.New("conflict")

type Round struct {
	ID         string
	PlaylistID int64
	SongID     int64
	game.State
}

const roundCols = `id::text, playlist_id, song_id, attempts, solved`

func scanRound(r pgx.CollectableRow) (Round, error) {
	var rd Round
	err := r.Scan(&rd.ID, &rd.PlaylistID, &rd.SongID, &rd.Attempts, &rd.Solved)
	return rd, err
}

// StartRound picks a random song from the playlist and opens a round for it.
// ErrNotFound if the playlist does not exist or has no songs.
func (s *Store) StartRound(ctx context.Context, playlistSlug string) (Round, error) {
	rows, err := s.db.Query(ctx, `
		INSERT INTO rounds (playlist_id, song_id)
		SELECT ps.playlist_id, ps.song_id
		FROM playlist_songs ps JOIN playlists p ON p.id = ps.playlist_id
		WHERE p.slug = $1
		ORDER BY random()
		LIMIT 1
		RETURNING `+roundCols, playlistSlug)
	if err != nil {
		return Round{}, err
	}
	return oneRound(rows)
}

func (s *Store) Round(ctx context.Context, id string) (Round, error) {
	rows, err := s.db.Query(ctx, `SELECT `+roundCols+` FROM rounds WHERE id = $1::uuid`, id)
	if err != nil {
		return Round{}, err
	}
	return oneRound(rows)
}

// UpdateRound saves r's state only if the round still has prevAttempts and is
// unsolved, so two concurrent guesses cannot both count. ErrConflict otherwise.
func (s *Store) UpdateRound(ctx context.Context, r Round, prevAttempts int) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE rounds SET attempts = $2, solved = $3
		WHERE id = $1::uuid AND attempts = $4 AND NOT solved`,
		r.ID, r.Attempts, r.Solved, prevAttempts)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrConflict
	}
	return nil
}

func oneRound(rows pgx.Rows) (Round, error) {
	rd, err := pgx.CollectExactlyOneRow(rows, scanRound)
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return Round{}, ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "22P02": // id is not a valid uuid
		return Round{}, ErrNotFound
	}
	return rd, err
}
