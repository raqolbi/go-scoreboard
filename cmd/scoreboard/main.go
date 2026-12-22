// Command scoreboard adds and lists scores from the terminal.
//
//	scoreboard add -player Rama -board easy -moves 12 -seconds 40
//	scoreboard list -board easy
package main

import (
	"os"

	"github.com/raqolbi/go-scoreboard/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
