package source

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestDeezer(t *testing.T, h http.HandlerFunc) *Deezer {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &Deezer{BaseURL: srv.URL, HTTP: srv.Client()}
}

func TestTrack(t *testing.T) {
	d := newTestDeezer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/track/42" {
			t.Errorf("path = %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"id":42,"readable":true,"title":"Gidiyorum","isrc":"TRA000000001","duration":250,
			"preview":"https://cdn/p.mp3","artist":{"name":"Sezen Aksu"},"album":{"title":"X","cover_medium":"https://cdn/c.jpg"}}`)
	})
	tr, err := d.Track(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Title != "Gidiyorum" || tr.Artist.Name != "Sezen Aksu" || tr.ISRC != "TRA000000001" || tr.Album.CoverMedium == "" {
		t.Errorf("unexpected track: %+v", tr)
	}
}

func TestAPIError(t *testing.T) {
	d := newTestDeezer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"error":{"type":"DataException","message":"no data","code":800}}`)
	})
	_, err := d.Track(context.Background(), 1)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != 800 {
		t.Fatalf("err = %v, want APIError code 800", err)
	}
}

func TestPlaylistTracksPaginates(t *testing.T) {
	var d *Deezer
	d = newTestDeezer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("index") {
		case "":
			fmt.Fprintf(w, `{"data":[{"id":1},{"id":2}],"next":"%s/playlist/7/tracks?limit=100&index=2"}`, d.BaseURL)
		case "2":
			fmt.Fprint(w, `{"data":[{"id":3}]}`)
		default:
			t.Errorf("unexpected index %q", r.URL.Query().Get("index"))
		}
	})
	tracks, err := d.PlaylistTracks(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 3 || tracks[2].ID != 3 {
		t.Errorf("tracks = %+v", tracks)
	}
}
