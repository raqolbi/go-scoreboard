// Package api is the HTTP side of the scoreboard: it turns requests into calls
// to a store.Store and the results into JSON.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/raqolbi/go-scoreboard/internal/store"
)

// Options are the settings the API needs besides the store.
type Options struct {
	// AllowedOrigins are the websites whose pages may call the API from a
	// browser, for example "https://raqolbi.my.id". Empty means none.
	AllowedOrigins []string
	// TrustProxy says the server runs behind a reverse proxy (like Caddy) that
	// sets X-Forwarded-For. Only then is that header used to find the player's
	// address; otherwise anyone could fake it.
	TrustProxy bool
	// SubmitsPerMinute is how many scores one address may send per minute.
	SubmitsPerMinute int
}

// Pinger is something that can check that it still works, like a database.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Server holds everything the handlers need.
type Server struct {
	store   store.Store
	log     *slog.Logger
	opts    Options
	limiter *limiter
}

// New returns a Server. The store may also be a Pinger, which /readyz uses.
func New(s store.Store, log *slog.Logger, opts Options) *Server {
	if opts.SubmitsPerMinute < 1 {
		opts.SubmitsPerMinute = 10
	}
	return &Server{
		store:   s,
		log:     log,
		opts:    opts,
		limiter: newLimiter(opts.SubmitsPerMinute, time.Minute, time.Now),
	}
}

// Handler returns the routes, wrapped in the middleware that every request
// goes through. The outermost wrapper runs first.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /scores", s.handleTopScores)
	mux.Handle("POST /scores", s.limitSubmits(http.HandlerFunc(s.handleAddScore)))
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)

	return s.withRequestID(s.withLogging(s.withRecover(s.withCORS(mux))))
}
