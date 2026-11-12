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

type Deps struct {
	DB       Pinger
	Catalog  Catalog
	Previews Previews
}

func NewMux(d Deps) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(d.DB))
	mux.HandleFunc("GET /playlists", listPlaylists(d.Catalog))
	mux.HandleFunc("GET /songs/search", searchSongs(d.Catalog))
	mux.HandleFunc("GET /songs/{id}/preview", songPreview(d.Catalog, d.Previews))
	return mux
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
