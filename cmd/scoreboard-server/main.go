// Command scoreboard-server runs the scoreboard API.
//
// It reads its settings from environment variables (see internal/config),
// updates the database, and serves requests.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/raqolbi/go-scoreboard/internal/api"
	"github.com/raqolbi/go-scoreboard/internal/config"
	"github.com/raqolbi/go-scoreboard/internal/db"
	"github.com/raqolbi/go-scoreboard/internal/store"
	"github.com/raqolbi/go-scoreboard/migrations"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "scoreboard-server:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}

	// One JSON object per log line: easy to read for a person, and for the
	// tools that collect logs on a server.
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	ctx := context.Background()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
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
		AllowedOrigins: cfg.AllowedOrigins,
	})

	log.Info("listening", "addr", cfg.Addr)
	return http.ListenAndServe(cfg.Addr, app.Handler())
}
