package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BartuCelik/song-guess/api/internal/config"
	"github.com/BartuCelik/song-guess/api/internal/httpapi"
	"github.com/BartuCelik/song-guess/api/internal/source"
	"github.com/BartuCelik/song-guess/api/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	if err := run(); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	path, err := config.LoadDotEnv(config.DotEnvPaths...)
	if err != nil {
		return err
	}
	if path != "" {
		slog.Info("loaded env file", "path", path)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// pgxpool connects lazily; /health reports 503 until the DB is reachable.
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	st := store.New(pool)
	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: httpapi.NewMux(httpapi.Deps{
			DB:       pool,
			Catalog:  st,
			Previews: source.NewDeezer(),
			Rounds:   st,
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
