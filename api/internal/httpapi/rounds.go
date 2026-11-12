package httpapi

import (
	"errors"
	"net/http"

	"github.com/BartuCelik/song-guess/api/internal/game"
	"github.com/BartuCelik/song-guess/api/internal/store"
)

// startRound: POST /rounds {"playlist":"turkce-pop"}
// Starts a Mode 1 round. The response never contains the song, only the round id
// and the preview URL; the client cuts the clip to clipSec.
// shortcut: the client gets the full 30s preview, so a cheater can listen past clipSec; cut audio server-side if that matters.
func startRound(c Catalog, rs Rounds, p Previews) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Playlist string `json:"playlist"`
		}
		if err := decodeJSON(w, r, &body); err != nil || body.Playlist == "" {
			writeError(w, http.StatusBadRequest, "playlist is required")
			return
		}
		round, err := rs.StartRound(r.Context(), body.Playlist)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "playlist not found or empty")
			return
		}
		if err != nil {
			internalError(w, r, err)
			return
		}
		song, err := c.Song(r.Context(), round.SongID)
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
			// Imported as playable but Deezer pulled it since; the client can just start another round.
			writeError(w, http.StatusBadGateway, "preview unavailable, start another round")
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"roundId":      round.ID,
			"previewUrl":   track.Preview,
			"clipSec":      round.ClipSec(),
			"attemptsLeft": round.AttemptsLeft(),
		})
	}
}

// guessRound: POST /rounds/{id}/guess {"songId":5} or {"skip":true}
// The song is revealed only once the round is finished.
func guessRound(c Catalog, rs Rounds) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			SongID int64 `json:"songId"`
			Skip   bool  `json:"skip"`
		}
		if err := decodeJSON(w, r, &body); err != nil || body.SongID < 0 || body.Skip == (body.SongID != 0) {
			writeError(w, http.StatusBadRequest, "send songId or skip, not both")
			return
		}
		round, err := rs.Round(r.Context(), r.PathValue("id"))
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "round not found")
			return
		}
		if err != nil {
			internalError(w, r, err)
			return
		}

		prevAttempts := round.Attempts
		round.State, err = round.Guess(round.SongID, body.SongID)
		if errors.Is(err, game.ErrFinished) {
			writeError(w, http.StatusConflict, "round already finished")
			return
		}
		err = rs.UpdateRound(r.Context(), round, prevAttempts)
		if errors.Is(err, store.ErrConflict) {
			writeError(w, http.StatusConflict, "round changed by another guess")
			return
		}
		if err != nil {
			internalError(w, r, err)
			return
		}

		resp := map[string]any{
			"correct":      round.Solved,
			"finished":     round.Finished(),
			"clipSec":      round.ClipSec(),
			"attemptsLeft": round.AttemptsLeft(),
		}
		if round.Finished() {
			song, err := c.Song(r.Context(), round.SongID)
			if err != nil {
				internalError(w, r, err)
				return
			}
			resp["song"] = song
		}
		writeJSON(w, http.StatusOK, resp)
	}
}
