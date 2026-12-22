// Package score describes one result of the memory game and the rules for
// checking and ranking results. It knows nothing about files, databases or
// HTTP, which makes it easy to test.
package score

import (
	"cmp"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Board is one of the two boards of the memory game.
type Board string

// The boards the game has. A Board is a string underneath, so "easy" in JSON
// or in the database becomes Easy here.
const (
	Easy Board = "easy"
	Hard Board = "hard"
)

// Boards lists every valid board, in the order they are shown.
var Boards = []Board{Easy, Hard}

// Pairs is the number of pairs on the board: 8 on Easy (4×4), 18 on Hard (6×6).
// It returns 0 for a board that does not exist.
func (b Board) Pairs() int {
	switch b {
	case Easy:
		return 8
	case Hard:
		return 18
	default:
		return 0
	}
}

// Valid reports whether b is one of the boards the game has.
func (b Board) Valid() bool {
	return b.Pairs() > 0
}

// Limits for a score. A finished game needs at least one move per pair, so
// fewer moves than pairs can only be a typo or a cheat.
const (
	MaxPlayerLength = 20
	MaxMoves        = 1000
	MaxSeconds      = 24 * 60 * 60
)

// Score is one finished game.
type Score struct {
	ID        int64     `json:"id"`
	Player    string    `json:"player"`
	Board     Board     `json:"board"`
	Moves     int       `json:"moves"`
	Seconds   int       `json:"seconds"`
	CreatedAt time.Time `json:"createdAt"`
}

// FieldError says which field of a score is wrong and why.
type FieldError struct {
	Field   string
	Problem string
}

func (e *FieldError) Error() string {
	return e.Field + ": " + e.Problem
}

// Clean returns a copy of s with the player's name trimmed of spaces.
func (s Score) Clean() Score {
	s.Player = strings.TrimSpace(s.Player)
	return s
}

// Validate checks a score before it is saved. It returns a *FieldError for the
// first problem it finds, or nil if the score is fine.
func (s Score) Validate() error {
	name := strings.TrimSpace(s.Player)
	switch {
	case name == "":
		return &FieldError{"player", "is required"}
	case !utf8.ValidString(name):
		return &FieldError{"player", "is not valid text"}
	case utf8.RuneCountInString(name) > MaxPlayerLength:
		return &FieldError{"player", fmt.Sprintf("must be at most %d characters", MaxPlayerLength)}
	case !s.Board.Valid():
		return &FieldError{"board", `must be "easy" or "hard"`}
	case s.Moves < s.Board.Pairs():
		return &FieldError{"moves", fmt.Sprintf("must be at least %d on the %s board", s.Board.Pairs(), s.Board)}
	case s.Moves > MaxMoves:
		return &FieldError{"moves", fmt.Sprintf("must be at most %d", MaxMoves)}
	case s.Seconds < 0:
		return &FieldError{"seconds", "cannot be negative"}
	case s.Seconds > MaxSeconds:
		return &FieldError{"seconds", fmt.Sprintf("must be at most %d", MaxSeconds)}
	}
	return nil
}

// Compare ranks two scores, the same way the game does: fewer moves first,
// then the faster time, then whoever played first. It returns a negative
// number when a ranks higher than b, a positive number when b ranks higher,
// and 0 when they are equal. slices.SortFunc uses it to sort a list.
func Compare(a, b Score) int {
	if c := cmp.Compare(a.Moves, b.Moves); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Seconds, b.Seconds); c != 0 {
		return c
	}
	return a.CreatedAt.Compare(b.CreatedAt)
}

// FormatTime shows seconds as minutes and seconds, for example 75 as "1:15".
func FormatTime(seconds int) string {
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
