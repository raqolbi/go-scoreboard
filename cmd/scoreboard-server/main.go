// Command scoreboard-server runs the scoreboard API.
//
// It keeps the scores in PostgreSQL. Set DATABASE_URL to the database's
// address before starting it.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/raqolbi/go-scoreboard/internal/api"
	"github.com/raqolbi/go-scoreboard/internal/db"
	"github.com/raqolbi/go-scoreboard/internal/store"
	"github.com/raqolbi/go-scoreboard/migrations"
)

func main() {
	// One JSON object per log line: easy to read for a person, and for the
	// tools that collect logs on a server.
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(log); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run does the real work. Returning an error, instead of calling os.Exit
// here, lets the deferred pool.Close run.
func run(log *slog.Logger) error {
	ctx := context.Background()

	// Part 19 gathers this and the other settings in one place.
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}

	pool, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	ran, err := db.Migrate(ctx, pool, migrations.FS)
	if err != nil {
		return err
	}
	for _, name := range ran {
		log.Info("migration applied", "file", name)
	}

	app := api.New(store.NewPostgres(pool), log, api.Options{
		// The Svelte game's development server. Part 19 turns this into a setting.
		AllowedOrigins: []string{"http://localhost:5173"},
	})

	log.Info("listening", "addr", ":8080")
	return http.ListenAndServe(":8080", app.Handler())
}
