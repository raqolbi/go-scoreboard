package store

import (
	"slices"
	"time"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

// Memory keeps scores in a slice. They are lost when the program stops, which
// is exactly what tests want.
type Memory struct {
	scores []score.Score
	nextID int64
	now    func() time.Time
}

// NewMemory returns an empty Memory store.
func NewMemory() *Memory {
	return &Memory{nextID: 1, now: time.Now}
}

func (m *Memory) Add(s score.Score) (score.Score, error) {
	s.ID = m.nextID
	s.CreatedAt = m.now().UTC()
	m.nextID++
	m.scores = append(m.scores, s)
	return s, nil
}

func (m *Memory) Top(board score.Board, limit int) ([]score.Score, error) {
	if limit < 1 {
		return nil, ErrLimit
	}
	return top(m.scores, board, limit), nil
}

// top picks the scores of one board from all, sorts them and keeps the first
// limit. It copies them, so the caller can never change the stored ones.
func top(all []score.Score, board score.Board, limit int) []score.Score {
	result := []score.Score{}
	for _, s := range all {
		if s.Board == board {
			result = append(result, s)
		}
	}
	slices.SortFunc(result, score.Compare)
	if len(result) > limit {
		result = result[:limit]
	}
	return result
}
