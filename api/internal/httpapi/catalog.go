package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BartuCelik/song-guess/api/internal/store"
)

const (
	searchMinRunes = 2
	searchLimit    = 10
)

func listPlaylists(c Catalog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lists, err := c.Playlists(r.Context())
		if err != nil {
			internalError(w, r, err)
			return
		}
		if lists == nil {
			lists = []store.Playlist{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"playlists": lists})
	}
}

// searchSongs: GET /songs/search?q=tarkan&playlist=turkce-pop
// Without playlist it searches the whole catalog.
func searchSongs(c Catalog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if utf8.RuneCountInString(q) < searchMinRunes {
			writeError(w, http.StatusBadRequest, "q must be at least 2 characters")
			return
		}
		songs, err := c.SearchSongs(r.Context(), q, r.URL.Query().Get("playlist"), searchLimit)
		if err != nil {
			internalError(w, r, err)
			return
		}
		if songs == nil {
			songs = []store.Song{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"songs": songs})
	}
}

// songPreview returns a fresh, short-lived Deezer preview URL. Preview URLs are
// signed and expire, so they are fetched at play time instead of stored.
func songPreview(c Catalog, p Previews) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid song id")
			return
		}
		song, err := c.Song(r.Context(), id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "song not found")
			return
		}
		if err != nil {
			internalError(w, r, err)
			return
		}
		track, err := p.Track(r.Context(), song.DeezerID)
		if err != nil {
			internalError(w, r, err)
			return
		}
		if track.Preview == "" {
			writeError(w, http.StatusNotFound, "no preview available")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"url": track.Preview})
	}
}
