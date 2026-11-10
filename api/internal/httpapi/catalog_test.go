package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BartuCelik/song-guess/api/internal/source"
	"github.com/BartuCelik/song-guess/api/internal/store"
)

type fakeCatalog struct {
	lists     []store.Playlist
	songs     []store.Song
	songsByID map[int64]store.Song
	gotQ      string
	gotSlug   string
}

func (f *fakeCatalog) Playlists(context.Context) ([]store.Playlist, error) { return f.lists, nil }

func (f *fakeCatalog) SearchSongs(_ context.Context, q, slug string, _ int) ([]store.Song, error) {
	f.gotQ, f.gotSlug = q, slug
	return f.songs, nil
}

func (f *fakeCatalog) Song(_ context.Context, id int64) (store.Song, error) {
	s, ok := f.songsByID[id]
	if !ok {
		return store.Song{}, store.ErrNotFound
	}
	return s, nil
}

type fakePreviews struct{ byDeezerID map[int64]string }

func (f fakePreviews) Track(_ context.Context, id int64) (source.Track, error) {
	return source.Track{ID: id, Preview: f.byDeezerID[id]}, nil
}

func get(t *testing.T, d Deps, target string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	NewMux(d).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func TestPlaylists(t *testing.T) {
	code, body := get(t, Deps{Catalog: &fakeCatalog{}}, "/playlists")
	if code != http.StatusOK || body != `{"playlists":[]}` {
		t.Errorf("empty: %d %s", code, body)
	}
	cat := &fakeCatalog{lists: []store.Playlist{{ID: 1, Slug: "rock", Name: "Rock Mix", SongCount: 3}}}
	code, body = get(t, Deps{Catalog: cat}, "/playlists")
	if code != http.StatusOK || body != `{"playlists":[{"id":1,"slug":"rock","name":"Rock Mix","songCount":3}]}` {
		t.Errorf("list: %d %s", code, body)
	}
}

func TestSearchSongs(t *testing.T) {
	cat := &fakeCatalog{songs: []store.Song{{ID: 5, DeezerID: 99, Title: "Şımarık", Artist: "Tarkan"}}}
	code, body := get(t, Deps{Catalog: cat}, "/songs/search?q=%20tar%20&playlist=turkce-pop")
	if code != http.StatusOK || body != `{"songs":[{"id":5,"title":"Şımarık","artist":"Tarkan"}]}` {
		t.Errorf("search: %d %s", code, body)
	}
	if cat.gotQ != "tar" || cat.gotSlug != "turkce-pop" {
		t.Errorf("passed q=%q slug=%q", cat.gotQ, cat.gotSlug)
	}
	if code, _ := get(t, Deps{Catalog: cat}, "/songs/search?q=%C5%9F"); code != http.StatusBadRequest {
		t.Errorf("1-rune query code = %d, want 400", code)
	}
}

func TestSongPreview(t *testing.T) {
	d := Deps{
		Catalog:  &fakeCatalog{songsByID: map[int64]store.Song{5: {ID: 5, DeezerID: 99}, 6: {ID: 6, DeezerID: 100}}},
		Previews: fakePreviews{byDeezerID: map[int64]string{99: "https://cdn/p.mp3"}},
	}
	tests := []struct {
		target   string
		wantCode int
		wantBody string
	}{
		{"/songs/5/preview", http.StatusOK, `{"url":"https://cdn/p.mp3"}`},
		{"/songs/6/preview", http.StatusNotFound, `{"error":"no preview available"}`},
		{"/songs/7/preview", http.StatusNotFound, `{"error":"song not found"}`},
		{"/songs/abc/preview", http.StatusBadRequest, `{"error":"invalid song id"}`},
	}
	for _, tt := range tests {
		code, body := get(t, d, tt.target)
		if code != tt.wantCode || body != tt.wantBody {
			t.Errorf("%s: %d %s, want %d %s", tt.target, code, body, tt.wantCode, tt.wantBody)
		}
	}
}
