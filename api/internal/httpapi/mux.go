package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/BartuCelik/song-guess/api/internal/source"
	"github.com/BartuCelik/song-guess/api/internal/store"
)

// Catalog is satisfied by *store.Store.
type Catalog interface {
	Playlists(ctx context.Context) ([]store.Playlist, error)
	SearchSongs(ctx context.Context, q, playlistSlug string, limit int) ([]store.Song, error)
	Song(ctx context.Context, id int64) (store.Song, error)
}

// Previews is satisfied by *source.Deezer.
type Previews interface {
	Track(ctx context.Context, id int64) (source.Track, error)
}

// Rounds is satisfied by *store.Store.
type Rounds interface {
	StartRound(ctx context.Context, playlistSlug string) (store.Round, error)
	Round(ctx context.Context, id string) (store.Round, error)
	UpdateRound(ctx context.Context, r store.Round, prevAttempts int) error
}

type Deps struct {
	DB       Pinger
	Catalog  Catalog
	Previews Previews
	Rounds   Rounds
}

func NewMux(d Deps) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(d.DB))
	mux.HandleFunc("GET /playlists", listPlaylists(d.Catalog))
	mux.HandleFunc("GET /songs/search", searchSongs(d.Catalog))
	mux.HandleFunc("GET /songs/{id}/preview", songPreview(d.Catalog, d.Previews))
	mux.HandleFunc("POST /rounds", startRound(d.Catalog, d.Rounds, d.Previews))
	mux.HandleFunc("POST /rounds/{id}/guess", guessRound(d.Catalog, d.Rounds))
	return mux
}

// decodeJSON reads a small JSON body; unknown fields are rejected.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("write response", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// internalError logs the real cause and hides it from the client.
func internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}
