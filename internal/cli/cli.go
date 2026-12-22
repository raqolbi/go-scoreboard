// Package cli is the scoreboard command line program. It lives here, not in
// cmd/scoreboard, so tests can run it with their own arguments and output.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/raqolbi/go-scoreboard/internal/score"
	"github.com/raqolbi/go-scoreboard/internal/store"
)

const usage = `scoreboard keeps the best scores of the memory game.

Usage:
  scoreboard add  -player NAME -board easy|hard -moves N -seconds N
  scoreboard list

Both commands use scores.json in the current folder. Use -file to choose
another file.
`

// Exit codes: 0 means success. 2 is the usual code for a mistake in how the
// program was called, 1 for anything that went wrong after that.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// Run runs the program with args (without the program's own name) and returns
// the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	var err error
	switch args[0] {
	case "add":
		err = add(args[1:], stdout, stderr)
	case "list":
		err = list(args[1:], stdout, stderr)
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "scoreboard: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}

	var ue usageError
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, flag.ErrHelp):
		return exitOK
	case errors.As(err, &ue):
		fmt.Fprintln(stderr, "scoreboard:", err)
		return exitUsage
	default:
		fmt.Fprintln(stderr, "scoreboard:", err)
		return exitError
	}
}

// usageError marks a mistake in the command line itself.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func add(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		player  = fs.String("player", "", "the player's `name`")
		board   = fs.String("board", "easy", "the `board`: easy or hard")
		moves   = fs.Int("moves", 0, "the number of `moves`")
		seconds = fs.Int("seconds", 0, "the time in `seconds`")
		file    = fs.String("file", "scores.json", "the JSON `file` to keep scores in")
	)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usageError{err.Error()}
	}
	if fs.NArg() > 0 {
		return usageError{fmt.Sprintf("unexpected %q; put a name with spaces in quotes", fs.Arg(0))}
	}

	s := score.Score{Player: *player, Board: score.Board(*board), Moves: *moves, Seconds: *seconds}
	if err := s.Validate(); err != nil {
		return usageError{err.Error()}
	}

	saved, err := store.NewFile(*file).Add(s.Clean())
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Saved score #%d: %s, %d moves in %s on %s.\n",
		saved.ID, saved.Player, saved.Moves, score.FormatTime(saved.Seconds), saved.Board)
	return nil
}

func list(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "scores.json", "the JSON `file` to keep scores in")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usageError{err.Error()}
	}

	scores, err := store.NewFile(*file).All()
	if err != nil {
		return err
	}
	if len(scores) == 0 {
		fmt.Fprintln(stdout, "No scores yet.")
		return nil
	}
	for _, s := range scores {
		fmt.Fprintf(stdout, "#%d %s, %d moves in %s on %s, %s\n",
			s.ID, s.Player, s.Moves, score.FormatTime(s.Seconds), s.Board, s.CreatedAt.Local().Format("2006-01-02"))
	}
	return nil
}
