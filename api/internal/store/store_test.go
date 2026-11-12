package store

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/BartuCelik/song-guess/api/db/migrations"
)

// Integration test: needs a throwaway database, e.g.
// TEST_DATABASE_URL=postgres://songguess:songguess@localhost:5433/songguess_test?sslmode=disable
func newTestStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	if _, err := migrations.Up(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE playlists, songs RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	return New(pool)
}

func TestReplacePlaylistAndSearch(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	pop := []Song{
		{DeezerID: 1, ISRC: "TR1", Title: "Şımarık", Artist: "Tarkan", DurationSec: 230},
		{DeezerID: 2, Title: "Gidiyorum", Artist: "Sezen Aksu"},
	}
	if _, err := s.ReplacePlaylist(ctx, Playlist{Slug: "turkce-pop", Name: "Türkçe Pop", DeezerPlaylistID: 99}, pop); err != nil {
		t.Fatal(err)
	}
	rock := []Song{{DeezerID: 3, Title: "Bohemian Rhapsody", Artist: "Queen"}}
	if _, err := s.ReplacePlaylist(ctx, Playlist{Slug: "rock", Name: "Rock Mix"}, rock); err != nil {
		t.Fatal(err)
	}

	// Re-import with one song dropped and one renamed: list is replaced, song row updated in place.
	pop = []Song{{DeezerID: 1, ISRC: "TR1", Title: "Şımarık (Remastered)", Artist: "Tarkan"}}
	if _, err := s.ReplacePlaylist(ctx, Playlist{Slug: "turkce-pop", Name: "Türkçe Pop Karışık"}, pop); err != nil {
		t.Fatal(err)
	}

	lists, err := s.Playlists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(lists) != 2 || lists[0].Slug != "rock" || lists[0].SongCount != 1 || lists[1].SongCount != 1 || lists[1].Name != "Türkçe Pop Karışık" {
		t.Errorf("playlists = %+v", lists)
	}

	tests := []struct {
		q, slug string
		want    []string
	}{
		{"tarkan", "", []string{"Şımarık (Remastered)"}},
		{"bohemian rapsody", "", []string{"Bohemian Rhapsody"}}, // typo
		{"queen", "turkce-pop", nil},                            // filtered by playlist
		{"gidiyorum", "", []string{"Gidiyorum"}},                // still in catalog after leaving the list
		{"simarik", "", []string{"Şımarık (Remastered)"}},       // no Turkish keyboard
		{"ŞIMARIK", "turkce-pop", []string{"Şımarık (Remastered)"}},
	}
	for _, tt := range tests {
		got, err := s.SearchSongs(ctx, tt.q, tt.slug, 10)
		if err != nil {
			t.Fatal(err)
		}
		var titles []string
		for _, sg := range got {
			titles = append(titles, sg.Title)
		}
		if len(titles) != len(tt.want) || (len(titles) > 0 && titles[0] != tt.want[0]) {
			t.Errorf("SearchSongs(%q, %q) = %v, want %v", tt.q, tt.slug, titles, tt.want)
		}
	}

	if _, err := s.Song(ctx, 12345); !errors.Is(err, ErrNotFound) {
		t.Errorf("Song(missing) err = %v, want ErrNotFound", err)
	}
}

func TestRounds(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	if _, err := s.StartRound(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("StartRound(missing) err = %v, want ErrNotFound", err)
	}
	if _, err := s.ReplacePlaylist(ctx, Playlist{Slug: "pop", Name: "Pop"}, []Song{{DeezerID: 1, Title: "A", Artist: "X"}}); err != nil {
		t.Fatal(err)
	}
	r, err := s.StartRound(ctx, "pop")
	if err != nil {
		t.Fatal(err)
	}
	song, err := s.Song(ctx, r.SongID)
	if err != nil || song.DeezerID != 1 || r.Attempts != 0 || r.Solved {
		t.Fatalf("round = %+v, song = %+v, err = %v", r, song, err)
	}

	prev := r.Attempts
	r.Attempts = 1
	if err := s.UpdateRound(ctx, r, prev); err != nil {
		t.Fatal(err)
	}
	// Second write with the stale attempt count loses.
	if err := s.UpdateRound(ctx, r, prev); !errors.Is(err, ErrConflict) {
		t.Errorf("stale UpdateRound err = %v, want ErrConflict", err)
	}
	got, err := s.Round(ctx, r.ID)
	if err != nil || got.Attempts != 1 {
		t.Errorf("Round = %+v, err = %v", got, err)
	}

	for _, id := range []string{"not-a-uuid", "00000000-0000-0000-0000-000000000000"} {
		if _, err := s.Round(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Errorf("Round(%q) err = %v, want ErrNotFound", id, err)
		}
	}
}
