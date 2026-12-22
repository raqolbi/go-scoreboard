// The scoreboard program. A struct now keeps everything about one game together.
package main

import (
	"errors"
	"fmt"
)

// Board is one of the boards of the memory game. Underneath it is a string.
type Board string

// The boards the game has.
const (
	Easy Board = "easy"
	Hard Board = "hard"
)

// Pairs is the number of pairs on the board, or 0 for a board that does not exist.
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

// Score is one finished game.
type Score struct {
	Player  string
	Board   Board
	Moves   int
	Seconds int
}

// Validate returns nil when the score is possible, or an error that says what is wrong.
func (s Score) Validate() error {
	if s.Board.Pairs() == 0 {
		return errors.New(`board must be "easy" or "hard"`)
	}
	if s.Moves < s.Board.Pairs() {
		return fmt.Errorf("moves must be at least %d on the %s board", s.Board.Pairs(), s.Board)
	}
	if s.Seconds < 0 {
		return errors.New("seconds cannot be negative")
	}
	return nil
}

// Leaderboard keeps the scores that passed the check.
type Leaderboard struct {
	Scores []Score
}

// Add keeps a score when it is valid. The receiver is a pointer (*Leaderboard)
// because Add changes the leaderboard it is called on.
func (l *Leaderboard) Add(s Score) error {
	if err := s.Validate(); err != nil {
		return err
	}
	l.Scores = append(l.Scores, s)
	return nil
}

// Best returns the score with the fewest moves on a board, and false when that
// board has no scores yet.
func (l Leaderboard) Best(b Board) (Score, bool) {
	var best Score
	found := false
	for _, s := range l.Scores {
		if s.Board == b && (!found || s.Moves < best.Moves) {
			best = s
			found = true
		}
	}
	return best, found
}

// FormatTime shows seconds as minutes and seconds, for example 75 as "1:15".
func FormatTime(seconds int) string {
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func main() {
	games := []Score{
		{Player: "Rama", Board: Hard, Moves: 25, Seconds: 140},
		{Player: "Sinta", Board: Hard, Moves: 21, Seconds: 95},
		{Player: "Budi", Board: Hard, Moves: 12, Seconds: 60},
		{Player: "Sinta", Board: Easy, Moves: 10, Seconds: 41},
	}

	var leaderboard Leaderboard
	for _, s := range games {
		if err := leaderboard.Add(s); err != nil {
			fmt.Printf("%s's score skipped: %v\n", s.Player, err)
		}
	}

	fmt.Println("Scores kept:", len(leaderboard.Scores))
	for _, s := range leaderboard.Scores {
		fmt.Printf("%-6s %-4s %3d moves  %s\n", s.Player, s.Board, s.Moves, FormatTime(s.Seconds))
	}

	if best, ok := leaderboard.Best(Hard); ok {
		fmt.Printf("Best on hard: %+v\n", best)
	}
}
