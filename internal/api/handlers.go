package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

// maxBodyBytes is far more than a score needs, and small enough that nobody can
// tie up the server by sending a huge body.
const maxBodyBytes = 1 << 10 // 1 KiB

// scoreRequest is what a client sends. It has only the fields a player may set:
// ID and CreatedAt come from the store, never from the client.
type scoreRequest struct {
	Player  string      `json:"player"`
	Board   score.Board `json:"board"`
	Moves   int         `json:"moves"`
	Seconds int         `json:"seconds"`
}

func (s *Server) handleAddScore(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req scoreRequest
	if err := dec.Decode(&req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			s.writeError(w, r, http.StatusRequestEntityTooLarge, "the request body is too large", "")
			return
		}
		s.writeError(w, r, http.StatusBadRequest, "the request body is not a valid score: "+err.Error(), "")
		return
	}
	// Anything after the first JSON value is a mistake too.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		s.writeError(w, r, http.StatusBadRequest, "the request body must contain one JSON object", "")
		return
	}

	sc := score.Score{Player: req.Player, Board: req.Board, Moves: req.Moves, Seconds: req.Seconds}
	if err := sc.Validate(); err != nil {
		var fe *score.FieldError
		if errors.As(err, &fe) {
			s.writeError(w, r, http.StatusUnprocessableEntity, fe.Error(), fe.Field)
			return
		}
		s.writeError(w, r, http.StatusUnprocessableEntity, err.Error(), "")
		return
	}

	saved, err := s.store.Add(r.Context(), sc.Clean())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	w.Header().Set("Location", "/scores?board="+string(saved.Board))
	s.writeJSON(w, http.StatusCreated, saved)
}

// topResponse is the body of GET /scores.
type topResponse struct {
	Board  score.Board   `json:"board"`
	Scores []score.Score `json:"scores"`
}

func (s *Server) handleTopScores(w http.ResponseWriter, r *http.Request) {
	board := score.Board(r.URL.Query().Get("board"))
	if board == "" {
		board = score.Easy
	}
	if !board.Valid() {
		s.writeError(w, r, http.StatusBadRequest, `board must be "easy" or "hard"`, "board")
		return
	}

	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			s.writeError(w, r, http.StatusBadRequest, "limit must be a whole number from 1 to 100", "limit")
			return
		}
		limit = n
	}

	scores, err := s.store.Top(r.Context(), board, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.writeJSON(w, http.StatusOK, topResponse{Board: board, Scores: scores})
}

// handleHealth answers as long as the program runs. A process manager uses it
// to see whether the server is alive.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleReady also checks the database. A load balancer uses it to decide
// whether to send traffic here.
func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if p, ok := s.store.(Pinger); ok {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := p.Ping(ctx); err != nil {
			s.log.WarnContext(r.Context(), "not ready", "error", err)
			s.writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
