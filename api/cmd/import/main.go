// Command import copies a Deezer playlist into one of our playlists.
//
//	go run ./cmd/import -deezer 1479458365 -slug happy-hits -name "Happy Hits"
//
// Re-running with the same slug replaces that playlist's songs.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BartuCelik/song-guess/api/internal/config"
	"github.com/BartuCelik/song-guess/api/internal/jobs"
	"github.com/BartuCelik/song-guess/api/internal/source"
	"github.com/BartuCelik/song-guess/api/internal/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "import:", err)
		os.Exit(1)
	}
}

func run() error {
	deezerID := flag.Int64("deezer", 0, "Deezer playlist id (from deezer.com/playlist/<id>)")
	slug := flag.String("slug", "", "our playlist slug, e.g. turkce-pop")
	name := flag.String("name", "", "display name (default: Deezer title)")
	flag.Parse()
	if *deezerID == 0 || *slug == "" {
		flag.Usage()
		return errors.New("-deezer and -slug are required")
	}

	if _, err := config.LoadDotEnv(config.DotEnvPaths...); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	res, err := jobs.SyncPlaylist(ctx, source.NewDeezer(), store.New(pool), *deezerID, *slug, *name)
	if err != nil {
		return err
	}
	fmt.Printf("playlist %q (id %d): %d songs imported, %d skipped\n", *slug, res.PlaylistID, res.Imported, res.Skipped)
	return nil
}
