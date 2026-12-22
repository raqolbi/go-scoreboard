// Command scoreboard adds and lists scores from the terminal.
//
//	scoreboard add -player Rama -board easy -moves 12 -seconds 40
//	scoreboard list -board easy
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/raqolbi/go-scoreboard/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
