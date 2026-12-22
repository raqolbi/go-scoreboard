// Command scoreboard-server runs the scoreboard API.
//
// It reads its settings from environment variables (see internal/config),
// updates the database, and serves until it gets Ctrl+C or SIGTERM. Then it
// finishes the requests that are under way before it stops.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	// ctx is cancelled when the program gets Ctrl+C (os.Interrupt) or SIGTERM,
	// the signal a service manager sends to stop a program.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
		AllowedOrigins:   cfg.AllowedOrigins,
		TrustProxy:       cfg.TrustProxy,
		SubmitsPerMinute: cfg.SubmitsPerMinute,
	})

	srv := &http.Server{
		Addr:    cfg.Addr,
		Handler: app.Handler(),
		// Time limits, so slow or stuck clients cannot hold connections open
		// forever. The defaults have no limit at all.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		// Requests keep running when ctx is cancelled; Shutdown below decides
		// when they must end.
		BaseContext: func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
		ErrorLog:    slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	// The server runs in its own goroutine, so this one can wait for a signal.
	serveErr := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	log.Info("stopped")
	return nil
}
