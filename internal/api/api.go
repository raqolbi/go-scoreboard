// Package api is the HTTP side of the scoreboard: it turns requests into calls
// to a store.Store and the results into JSON.
package api

import (
	"net/http"

	"github.com/raqolbi/go-scoreboard/internal/store"
)

// Server holds everything the handlers need.
type Server struct {
	store store.Store
}

// New returns a Server that keeps its scores in s.
func New(s store.Store) *Server {
	return &Server{store: s}
}

// Handler returns the routes: which function answers which request.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /scores", s.handleTopScores)
	mux.HandleFunc("POST /scores", s.handleAddScore)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	return mux
}
