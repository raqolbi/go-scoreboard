// The scoreboard program. Now it checks a score and makes decisions about it.
package main

import "fmt"

func main() {
	player := "Rama"
	board := "hard"
	moves := 25
	seconds := 140

	// switch compares board with each case and runs the first one that matches.
	var pairs int
	switch board {
	case "easy":
		pairs = 8
	case "hard":
		pairs = 18
	default:
		fmt.Println("Unknown board:", board)
		return // leaves main, which ends the program
	}

	// if runs its block only when the condition is true.
	if moves < pairs {
		fmt.Printf("%d moves is impossible: the %s board has %d pairs.\n", moves, board, pairs)
		return
	}

	fmt.Printf("%s finished the %s board in %d moves.\n", player, board, moves)

	// if, else if, else: exactly one of the three blocks runs.
	extra := moves - pairs
	var stars int
	if extra == 0 {
		stars = 3
		fmt.Println("A perfect game!")
	} else if extra <= pairs {
		stars = 2
		fmt.Println("A good game.")
	} else {
		stars = 1
		fmt.Println("Keep practising.")
	}

	// This for repeats its block once per star: i counts 0, 1, 2, ... while i < stars.
	for i := 0; i < stars; i++ {
		fmt.Print("*")
	}
	fmt.Println()

	// && means "and": both sides must be true.
	if seconds < 60 && stars >= 2 {
		fmt.Println("Fast, too!")
	}

	// A for with only a condition repeats as long as the condition is true.
	// Here it takes away whole minutes until less than one is left.
	minutes := 0
	rest := seconds
	for rest >= 60 {
		rest -= 60
		minutes++
	}
	fmt.Printf("Time: %d:%02d\n", minutes, rest)
}
