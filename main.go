// The scoreboard program. It now keeps many results, in slices and maps.
package main

import (
	"errors"
	"fmt"
)

// pairsByBoard maps the name of each board to its number of pairs.
var pairsByBoard = map[string]int{
	"easy": 8,
	"hard": 18,
}

func main() {
	// Two slices: lists of values of one type, in order.
	// The game at position i was played by players[i] in moves[i] moves.
	players := []string{"Rama", "Sinta", "Budi", "Rama"}
	moves := []int{25, 30, 12, 21}

	// append returns the slice with one more value at the end.
	players = append(players, "Sinta")
	moves = append(moves, 19)

	fmt.Println("Games played:", len(moves))
	fmt.Println("First game:", players[0], moves[0])

	// A map links keys to values. Here: each player's best (lowest) number of moves.
	best := map[string]int{}

	// range goes through the slice: i is the position, m the value at that position.
	for i, m := range moves {
		if err := validate("hard", m); err != nil {
			fmt.Printf("Game %d skipped: %v\n", i+1, err)
			continue // straight on to the next game
		}
		name := players[i]
		fmt.Printf("Game %d: %s, %d moves\n", i+1, name, m)

		// found is false when name is not in the map yet.
		current, found := best[name]
		if !found || m < current {
			best[name] = m
		}
	}

	fmt.Println("Best per player:", best)
	fmt.Println("Rama's best:", best["Rama"])
	fmt.Println("Budi's best:", best["Budi"])
}

// validate returns nil when the score is possible, or an error that says what is wrong.
func validate(board string, moves int) error {
	minimum, ok := pairsByBoard[board]
	if !ok {
		return errors.New(`board must be "easy" or "hard"`)
	}
	if moves < minimum {
		return fmt.Errorf("moves must be at least %d on the %s board", minimum, board)
	}
	return nil
}
