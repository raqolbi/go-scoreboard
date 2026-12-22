// The scoreboard program. For now it describes one finished game.
package main

import "fmt"

// A constant is a value that never changes while the program runs.
const easyPairs = 8

func main() {
	// var gives a variable a name and a type, and here also a first value.
	var player string = "Rama"
	var moves int = 12

	// := is the short way: Go works out the type from the value.
	seconds := 75
	finished := true

	// A variable without a value starts at its type's zero value: 0 for numbers.
	var bestMoves int

	fmt.Println("Player:", player)
	fmt.Println("Finished:", finished)
	fmt.Println("Best so far:", bestMoves)

	// Printf fills the %-signs with the values after the text, in order.
	fmt.Printf("%s needed %d moves for %d pairs.\n", player, moves, easyPairs)

	// Whole numbers divide into whole numbers: 75 / 60 is 1, and % is what is left over.
	minutes := seconds / 60
	rest := seconds % 60
	fmt.Printf("Time: %d:%02d\n", minutes, rest)

	extra := moves - easyPairs
	fmt.Printf("That is %d moves more than a perfect game.\n", extra)

	// float64 holds numbers with a decimal point. Go never mixes types by itself,
	// so moves has to be converted first.
	perPair := float64(moves) / easyPairs
	fmt.Printf("On average %.1f moves per pair.\n", perPair)
}
