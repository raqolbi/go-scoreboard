// Command scoreboard-server runs the scoreboard API.
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/raqolbi/go-scoreboard/internal/api"
	"github.com/raqolbi/go-scoreboard/internal/store"
)

func main() {
	// One JSON object per log line: easy to read for a person, and for the
	// tools that collect logs on a server.
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	app := api.New(store.NewMemory(), log, api.Options{
		// The Svelte game's development server. Part 19 turns this into a setting.
		AllowedOrigins: []string{"http://localhost:5173"},
	})

	log.Info("listening", "addr", ":8080")
	if err := http.ListenAndServe(":8080", app.Handler()); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
