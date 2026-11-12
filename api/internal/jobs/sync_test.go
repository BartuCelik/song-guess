package jobs

import (
	"context"
	"testing"

	"github.com/BartuCelik/song-guess/api/internal/source"
	"github.com/BartuCelik/song-guess/api/internal/store"
)

type fakeDeezer struct {
	meta   source.Playlist
	tracks []source.Track
}

func (f fakeDeezer) Playlist(context.Context, int64) (source.Playlist, error) { return f.meta, nil }
func (f fakeDeezer) PlaylistTracks(context.Context, int64) ([]source.Track, error) {
	return f.tracks, nil
}

type fakeWriter struct {
	p     store.Playlist
	songs []store.Song
}

func (f *fakeWriter) ReplacePlaylist(_ context.Context, p store.Playlist, s []store.Song) (int64, error) {
	f.p, f.songs = p, s
	return 7, nil
}

func track(id int64, title string, readable bool, preview string) source.Track {
	t := source.Track{ID: id, Title: title, Readable: readable, Preview: preview}
	t.Artist.Name = "Artist"
	return t
}

func TestSyncPlaylist(t *testing.T) {
	dz := fakeDeezer{
		meta: source.Playlist{Title: "Deezer Title", Description: "desc"},
		tracks: []source.Track{
			track(1, "ok", true, "https://p/1.mp3"),
			track(2, "not readable", false, "https://p/2.mp3"),
			track(3, "no preview", true, ""),
			track(4, "ok too", true, "https://p/4.mp3"),
		},
	}
	w := &fakeWriter{}

	res, err := SyncPlaylist(context.Background(), dz, w, 555, "pop", "")
	if err != nil {
		t.Fatal(err)
	}
	if res != (SyncResult{PlaylistID: 7, Imported: 2, Skipped: 2}) {
		t.Errorf("result = %+v", res)
	}
	if w.p.Name != "Deezer Title" || w.p.Slug != "pop" || w.p.DeezerPlaylistID != 555 {
		t.Errorf("playlist = %+v", w.p)
	}
	if len(w.songs) != 2 || w.songs[0].DeezerID != 1 || w.songs[1].DeezerID != 4 {
		t.Errorf("songs = %+v", w.songs)
	}
}
