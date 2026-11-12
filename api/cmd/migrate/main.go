// Command migrate applies pending goose migrations to DATABASE_URL.
//
//	go run ./cmd/migrate
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/BartuCelik/song-guess/api/db/migrations"
	"github.com/BartuCelik/song-guess/api/internal/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run() error {
	if _, err := config.LoadDotEnv(config.DotEnvPaths...); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	results, err := migrations.Up(context.Background(), db)
	if err != nil {
		return err
	}
	if len(results) == 0 {
		fmt.Println("no pending migrations")
	}
	for _, r := range results {
		fmt.Printf("applied %s (%s)\n", r.Source.Path, r.Duration)
	}
	return nil
}
