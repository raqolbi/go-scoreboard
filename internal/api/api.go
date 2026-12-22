// Package api is the HTTP side of the scoreboard: it turns requests into calls
// to a store.Store and the results into JSON.
package api

import (
	"log/slog"
	"net/http"

	"github.com/raqolbi/go-scoreboard/internal/store"
)

// Options are the settings the API needs besides the store.
type Options struct {
	// AllowedOrigins are the websites whose pages may call the API from a
	// browser, for example "https://raqolbi.my.id". Empty means none.
	AllowedOrigins []string
}

// Server holds everything the handlers need.
type Server struct {
	store store.Store
	log   *slog.Logger
	opts  Options
}

// New returns a Server that keeps its scores in s and logs to log.
func New(s store.Store, log *slog.Logger, opts Options) *Server {
	return &Server{store: s, log: log, opts: opts}
}

// Handler returns the routes, wrapped in the middleware that every request
// goes through. The outermost wrapper runs first.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /scores", s.handleTopScores)
	mux.HandleFunc("POST /scores", s.handleAddScore)
	mux.HandleFunc("GET /healthz", s.handleHealth)

	return s.withRequestID(s.withLogging(s.withRecover(s.withCORS(mux))))
}
