// Package store keeps scores. The rest of the program only knows the Store
// interface, so the same code works with either of the two kinds below:
// Memory (for tests) and File (for the command line).
package store

import (
	"context"
	"errors"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

// Store saves scores and lists the best ones.
type Store interface {
	// Add saves a score that has already been validated and returns it with
	// its new ID and time.
	Add(ctx context.Context, s score.Score) (score.Score, error)
	// Top returns at most limit scores for one board, best first.
	Top(ctx context.Context, board score.Board, limit int) ([]score.Score, error)
}

// ErrLimit is returned by Top when limit is not a positive number.
var ErrLimit = errors.New("limit must be at least 1")
