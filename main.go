// The scoreboard program. Errors now say which field is wrong, and the
// program can ask what kind of error it got.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Board is one of the two boards of the memory game.
type Board string

// The boards the game has.
const (
	Easy Board = "easy"
	Hard Board = "hard"
)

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
	Player  string
	Board   Board
	Moves   int
	Seconds int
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

// FormatTime shows seconds as minutes and seconds, for example 75 as "1:15".
func FormatTime(seconds int) string {
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

// Leaderboard keeps the scores that passed the check.
type Leaderboard struct {
	Scores []Score
}

// Add keeps a score when it is valid, with the player's name cleaned up.
func (l *Leaderboard) Add(s Score) error {
	if err := s.Validate(); err != nil {
		// %w wraps err: the new error adds context, and still carries err inside.
		return fmt.Errorf("score for %q: %w", s.Player, err)
	}
	l.Scores = append(l.Scores, s.Clean())
	return nil
}

// parseScore turns four pieces of text, as a player would type them, into a Score.
func parseScore(player, board, moves, seconds string) (Score, error) {
	m, err := strconv.Atoi(moves)
	if err != nil {
		return Score{}, fmt.Errorf("moves: %w", err)
	}
	sec, err := strconv.Atoi(seconds)
	if err != nil {
		return Score{}, fmt.Errorf("seconds: %w", err)
	}
	return Score{Player: player, Board: Board(board), Moves: m, Seconds: sec}, nil
}

func main() {
	// Each inner slice is one score as typed: player, board, moves, seconds.
	inputs := [][]string{
		{"Rama", "hard", "25", "140"},
		{" Sinta ", "easy", "10", "41"},
		{"   ", "easy", "12", "50"},
		{"Budi", "hard", "12", "60"},
		{"Dewi", "medium", "20", "70"},
		{"Rama", "easy", "ten", "30"},
		{"Sinta", "hard", "99999999999999999999", "30"},
		{"Joko", "easy", "9", "-4"},
	}

	var leaderboard Leaderboard
	for _, in := range inputs {
		s, err := parseScore(in[0], in[1], in[2], in[3])
		if err == nil {
			err = leaderboard.Add(s)
		}
		if err != nil {
			explain(err)
		}
	}

	fmt.Println()
	fmt.Println("Scores kept:", len(leaderboard.Scores))
	for _, s := range leaderboard.Scores {
		fmt.Printf("%-6s %-4s %3d moves  %s\n", s.Player, s.Board, s.Moves, FormatTime(s.Seconds))
	}
}

// explain prints an error, with advice that depends on what kind of error it is.
func explain(err error) {
	fmt.Println("Rejected:", err)

	var fe *FieldError
	switch {
	case errors.As(err, &fe):
		fmt.Printf("  -> fix the %s field\n", fe.Field)
	case errors.Is(err, strconv.ErrSyntax):
		fmt.Println("  -> type digits only, like 25")
	case errors.Is(err, strconv.ErrRange):
		fmt.Println("  -> that number is far too large")
	}
}
