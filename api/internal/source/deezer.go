// Package source talks to the external song catalog (Deezer).
package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const DefaultBaseURL = "https://api.deezer.com"

// Deezer is a minimal client for the public, keyless Deezer API.
type Deezer struct {
	BaseURL string
	HTTP    *http.Client
}

func NewDeezer() *Deezer {
	return &Deezer{BaseURL: DefaultBaseURL, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

type Track struct {
	ID       int64  `json:"id"`
	Readable bool   `json:"readable"`
	Title    string `json:"title"`
	ISRC     string `json:"isrc"`
	Duration int    `json:"duration"`
	// Preview is a signed 30s MP3 URL that expires within hours. Do not store it.
	Preview string `json:"preview"`
	Artist  struct {
		Name string `json:"name"`
	} `json:"artist"`
	Album struct {
		Title       string `json:"title"`
		CoverMedium string `json:"cover_medium"`
	} `json:"album"`
}

type Playlist struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	PictureMedium string `json:"picture_medium"`
	NbTracks      int    `json:"nb_tracks"`
}

// APIError is returned when Deezer answers 200 with an {"error": ...} body,
// which is how it reports missing ids and quota limits.
type APIError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("deezer: %s (%s, code %d)", e.Message, e.Type, e.Code)
}

// Track fetches one track; use it to get a fresh preview URL at play time.
func (d *Deezer) Track(ctx context.Context, id int64) (Track, error) {
	var t Track
	err := d.get(ctx, "/track/"+strconv.FormatInt(id, 10), &t)
	return t, err
}

func (d *Deezer) Playlist(ctx context.Context, id int64) (Playlist, error) {
	var p Playlist
	err := d.get(ctx, "/playlist/"+strconv.FormatInt(id, 10), &p)
	return p, err
}

// PlaylistTracks returns every track of a playlist, following pagination.
func (d *Deezer) PlaylistTracks(ctx context.Context, id int64) ([]Track, error) {
	var all []Track
	path := "/playlist/" + strconv.FormatInt(id, 10) + "/tracks?limit=100"
	for path != "" {
		var page struct {
			Data []Track `json:"data"`
			Next string  `json:"next"`
		}
		if err := d.get(ctx, path, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Data...)
		path = ""
		if page.Next != "" {
			// Keep only path+query so requests always go to BaseURL.
			u, err := url.Parse(page.Next)
			if err != nil {
				return nil, err
			}
			path = u.RequestURI()
		}
	}
	return all, nil
}

func (d *Deezer) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.BaseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := d.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("deezer: GET %s: %s", path, resp.Status)
	}

	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return fmt.Errorf("deezer: decode %s: %w", path, err)
	}
	var envelope struct {
		Error *APIError `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err == nil && envelope.Error != nil {
		return envelope.Error
	}
	return json.Unmarshal(raw, out)
}
