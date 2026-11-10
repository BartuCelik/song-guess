// Package jobs holds background and batch work, such as importing playlists.
package jobs

import (
	"context"
	"fmt"

	"github.com/BartuCelik/song-guess/api/internal/source"
	"github.com/BartuCelik/song-guess/api/internal/store"
)

type DeezerPlaylists interface {
	Playlist(ctx context.Context, id int64) (source.Playlist, error)
	PlaylistTracks(ctx context.Context, id int64) ([]source.Track, error)
}

type PlaylistWriter interface {
	ReplacePlaylist(ctx context.Context, p store.Playlist, songs []store.Song) (int64, error)
}

// SyncResult reports what an import kept and what it skipped.
type SyncResult struct {
	PlaylistID int64
	Imported   int
	Skipped    int // unplayable on Deezer (not readable or no preview)
}

// SyncPlaylist copies a Deezer playlist into our playlist `slug`. An empty name
// falls back to the Deezer title. Running it again replaces the song list.
func SyncPlaylist(ctx context.Context, dz DeezerPlaylists, w PlaylistWriter, deezerID int64, slug, name string) (SyncResult, error) {
	meta, err := dz.Playlist(ctx, deezerID)
	if err != nil {
		return SyncResult{}, fmt.Errorf("fetch playlist %d: %w", deezerID, err)
	}
	tracks, err := dz.PlaylistTracks(ctx, deezerID)
	if err != nil {
		return SyncResult{}, fmt.Errorf("fetch tracks of %d: %w", deezerID, err)
	}

	var res SyncResult
	songs := make([]store.Song, 0, len(tracks))
	for _, t := range tracks {
		if !t.Readable || t.Preview == "" {
			res.Skipped++
			continue
		}
		songs = append(songs, store.Song{
			DeezerID:    t.ID,
			ISRC:        t.ISRC,
			Title:       t.Title,
			Artist:      t.Artist.Name,
			Album:       t.Album.Title,
			CoverURL:    t.Album.CoverMedium,
			DurationSec: t.Duration,
		})
	}
	if name == "" {
		name = meta.Title
	}
	res.PlaylistID, err = w.ReplacePlaylist(ctx, store.Playlist{
		Slug:             slug,
		Name:             name,
		Description:      meta.Description,
		CoverURL:         meta.PictureMedium,
		DeezerPlaylistID: deezerID,
	}, songs)
	if err != nil {
		return SyncResult{}, fmt.Errorf("save playlist %q: %w", slug, err)
	}
	res.Imported = len(songs)
	return res, nil
}
