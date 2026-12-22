// The scoreboard program. Its work is now split into functions with names.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	player := "Rama"
	board := "hard"
	movesText := "25" // typed in by a player, so it arrives as text
	seconds := 140

	// strconv.Atoi turns text into a whole number. It returns two values:
	// the number, and an error that is nil when everything went well.
	moves, err := strconv.Atoi(movesText)
	if err != nil {
		fmt.Println("Moves must be a whole number:", err)
		return
	}

	if err := validate(board, moves, seconds); err != nil {
		fmt.Println("Score not accepted:", err)
		return
	}

	fmt.Printf("%s finished the %s board in %d moves, in %s.\n", player, board, moves, formatTime(seconds))
	fmt.Println("Stars:", stars(moves, pairs(board)))
}

// pairs returns the number of pairs on a board, or 0 for a board that does not exist.
func pairs(board string) int {
	switch board {
	case "easy":
		return 8
	case "hard":
		return 18
	default:
		return 0
	}
}

// validate returns nil when the score is possible, or an error that says what is wrong.
func validate(board string, moves, seconds int) error {
	minimum := pairs(board)
	if minimum == 0 {
		return errors.New(`board must be "easy" or "hard"`)
	}
	if moves < minimum {
		return fmt.Errorf("moves must be at least %d on the %s board", minimum, board)
	}
	if seconds < 0 {
		return errors.New("seconds cannot be negative")
	}
	return nil
}

// stars rates a game from 1 to 3 by how many moves it took beyond the minimum.
func stars(moves, minimum int) int {
	extra := moves - minimum
	if extra == 0 {
		return 3
	}
	if extra <= minimum {
		return 2
	}
	return 1
}

// formatTime shows seconds as minutes and seconds, for example 75 as "1:15".
func formatTime(seconds int) string {
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
