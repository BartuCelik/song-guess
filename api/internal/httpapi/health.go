// Package httpapi holds the HTTP handlers and routing.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Pinger is satisfied by *pgxpool.Pool.
type Pinger interface {
	Ping(ctx context.Context) error
}

func health(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		status, body := http.StatusOK, map[string]string{"status": "ok", "db": "ok"}
		if err := db.Ping(ctx); err != nil {
			slog.Warn("health: db ping failed", "err", err)
			status, body = http.StatusServiceUnavailable, map[string]string{"status": "degraded", "db": "down"}
		}
		writeJSON(w, status, body)
	}
}
