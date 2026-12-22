package api

import (
	"net/http"
	"strconv"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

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
		s.writeError(w, http.StatusBadRequest, `board must be "easy" or "hard"`, "board")
		return
	}

	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			s.writeError(w, http.StatusBadRequest, "limit must be a whole number from 1 to 100", "limit")
			return
		}
		limit = n
	}

	scores, err := s.store.Top(board, limit)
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
