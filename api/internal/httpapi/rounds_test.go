package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BartuCelik/song-guess/api/internal/game"
	"github.com/BartuCelik/song-guess/api/internal/store"
)

// fakeRounds keeps rounds in memory and mimics the store's compare-and-set.
type fakeRounds struct {
	bySlug map[string]int64 // playlist slug -> song id the round will use
	rounds map[string]store.Round
}

func (f *fakeRounds) StartRound(_ context.Context, slug string) (store.Round, error) {
	songID, ok := f.bySlug[slug]
	if !ok {
		return store.Round{}, store.ErrNotFound
	}
	r := store.Round{ID: "r1", SongID: songID}
	f.rounds[r.ID] = r
	return r, nil
}

func (f *fakeRounds) Round(_ context.Context, id string) (store.Round, error) {
	r, ok := f.rounds[id]
	if !ok {
		return store.Round{}, store.ErrNotFound
	}
	return r, nil
}

func (f *fakeRounds) UpdateRound(_ context.Context, r store.Round, prev int) error {
	if cur := f.rounds[r.ID]; cur.Attempts != prev || cur.Solved {
		return store.ErrConflict
	}
	f.rounds[r.ID] = r
	return nil
}

func post(t *testing.T, d Deps, target, body string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	NewMux(d).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, target, strings.NewReader(body)))
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func roundDeps() (Deps, *fakeRounds) {
	rs := &fakeRounds{bySlug: map[string]int64{"pop": 5, "gone": 6}, rounds: map[string]store.Round{}}
	return Deps{
		Catalog: &fakeCatalog{songsByID: map[int64]store.Song{
			5: {ID: 5, DeezerID: 99, Title: "Şımarık", Artist: "Tarkan"},
			6: {ID: 6, DeezerID: 100},
		}},
		Previews: fakePreviews{byDeezerID: map[int64]string{99: "https://cdn/p.mp3"}},
		Rounds:   rs,
	}, rs
}

func TestStartRound(t *testing.T) {
	d, _ := roundDeps()
	tests := []struct {
		body     string
		wantCode int
		wantBody string
	}{
		{`{"playlist":"pop"}`, http.StatusCreated, `{"attemptsLeft":6,"clipSec":1,"previewUrl":"https://cdn/p.mp3","roundId":"r1"}`},
		{`{"playlist":"nope"}`, http.StatusNotFound, `{"error":"playlist not found or empty"}`},
		{`{"playlist":"gone"}`, http.StatusBadGateway, `{"error":"preview unavailable, start another round"}`},
		{`{}`, http.StatusBadRequest, `{"error":"playlist is required"}`},
		{`not json`, http.StatusBadRequest, `{"error":"playlist is required"}`},
	}
	for _, tt := range tests {
		code, body := post(t, d, "/rounds", tt.body)
		if code != tt.wantCode || body != tt.wantBody {
			t.Errorf("%s: %d %s, want %d %s", tt.body, code, body, tt.wantCode, tt.wantBody)
		}
	}
}

func TestGuessRound(t *testing.T) {
	d, _ := roundDeps()
	post(t, d, "/rounds", `{"playlist":"pop"}`)

	steps := []struct {
		body     string
		wantCode int
		wantBody string
	}{
		{`{"songId":9}`, http.StatusOK, `{"attemptsLeft":5,"clipSec":2,"correct":false,"finished":false}`},
		{`{"skip":true}`, http.StatusOK, `{"attemptsLeft":4,"clipSec":4,"correct":false,"finished":false}`},
		{`{"songId":9,"skip":true}`, http.StatusBadRequest, `{"error":"send songId or skip, not both"}`},
		{`{}`, http.StatusBadRequest, `{"error":"send songId or skip, not both"}`},
		{`{"songId":5}`, http.StatusOK, `{"attemptsLeft":0,"clipSec":30,"correct":true,"finished":true,"song":{"id":5,"title":"Şımarık","artist":"Tarkan"}}`},
		{`{"songId":5}`, http.StatusConflict, `{"error":"round already finished"}`},
	}
	for _, s := range steps {
		code, body := post(t, d, "/rounds/r1/guess", s.body)
		if code != s.wantCode || body != s.wantBody {
			t.Errorf("%s: %d %s, want %d %s", s.body, code, body, s.wantCode, s.wantBody)
		}
	}

	if code, _ := post(t, d, "/rounds/nope/guess", `{"skip":true}`); code != http.StatusNotFound {
		t.Errorf("missing round code = %d, want 404", code)
	}
}

func TestGuessRoundLoses(t *testing.T) {
	d, rs := roundDeps()
	rs.rounds["r1"] = store.Round{ID: "r1", SongID: 5, State: game.State{Attempts: game.MaxAttempts - 1}}
	code, body := post(t, d, "/rounds/r1/guess", `{"skip":true}`)
	want := `{"attemptsLeft":0,"clipSec":30,"correct":false,"finished":true,"song":{"id":5,"title":"Şımarık","artist":"Tarkan"}}`
	if code != http.StatusOK || body != want {
		t.Errorf("last miss: %d %s, want 200 %s", code, body, want)
	}
}
