// Command scoreboard checks scores with the score package.
package main

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

func main() {
	// Each inner slice is one score as typed: player, board, moves, seconds.
	inputs := [][]string{
		{"Rama", "hard", "25", "140"},
		{" Sinta ", "easy", "10", "41"},
		{"Budi", "hard", "12", "60"},
		{"Rama", "easy", "ten", "30"},
	}

	var kept []score.Score
	for _, in := range inputs {
		s, err := parseScore(in[0], in[1], in[2], in[3])
		if err == nil {
			err = s.Validate()
		}
		if err != nil {
			explain(err)
			continue
		}
		kept = append(kept, s.Clean())
	}

	fmt.Println()
	fmt.Println("Scores kept:", len(kept))
	for _, s := range kept {
		fmt.Printf("%-6s %-4s %3d moves  %s\n", s.Player, s.Board, s.Moves, score.FormatTime(s.Seconds))
	}
}

// parseScore turns four pieces of text, as a player would type them, into a score.Score.
func parseScore(player, board, moves, seconds string) (score.Score, error) {
	m, err := strconv.Atoi(moves)
	if err != nil {
		return score.Score{}, fmt.Errorf("moves: %w", err)
	}
	sec, err := strconv.Atoi(seconds)
	if err != nil {
		return score.Score{}, fmt.Errorf("seconds: %w", err)
	}
	return score.Score{Player: player, Board: score.Board(board), Moves: m, Seconds: sec}, nil
}

// explain prints an error, with advice that depends on what kind of error it is.
func explain(err error) {
	fmt.Println("Rejected:", err)

	var fe *score.FieldError
	switch {
	case errors.As(err, &fe):
		fmt.Printf("  -> fix the %s field\n", fe.Field)
	case errors.Is(err, strconv.ErrSyntax):
		fmt.Println("  -> type digits only, like 25")
	case errors.Is(err, strconv.ErrRange):
		fmt.Println("  -> that number is far too large")
	}
}
