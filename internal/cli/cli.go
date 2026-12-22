// Package cli is the scoreboard command line program. It lives here, not in
// cmd/scoreboard, so tests can run it with their own arguments and output.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/raqolbi/go-scoreboard/internal/db"
	"github.com/raqolbi/go-scoreboard/internal/score"
	"github.com/raqolbi/go-scoreboard/internal/store"
	"github.com/raqolbi/go-scoreboard/migrations"
)

const usage = `scoreboard keeps the best scores of the memory game.

Usage:
  scoreboard add  -player NAME -board easy|hard -moves N -seconds N
  scoreboard list [-board easy|hard] [-limit N]

Both commands save to scores.json in the current folder. Use -file to choose
another file, or -db with a PostgreSQL address to use a database instead.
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
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	var err error
	switch args[0] {
	case "add":
		err = add(ctx, args[1:], stdout, stderr)
	case "list":
		err = list(ctx, args[1:], stdout, stderr)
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

// storeFlags adds -file and -db to a command and opens the chosen store.
type storeFlags struct {
	file string
	db   string
}

func (sf *storeFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&sf.file, "file", "scores.json", "the JSON `file` to keep scores in")
	fs.StringVar(&sf.db, "db", "", "a PostgreSQL `address` to use instead of a file")
}

// open returns the store and a function to call when done with it.
func (sf *storeFlags) open(ctx context.Context) (store.Store, func(), error) {
	if sf.db == "" {
		return store.NewFile(sf.file), func() {}, nil
	}
	pool, err := db.Open(ctx, sf.db)
	if err != nil {
		return nil, nil, err
	}
	if _, err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		pool.Close()
		return nil, nil, err
	}
	return store.NewPostgres(pool), func() { pool.Close() }, nil
}

func add(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		player  = fs.String("player", "", "the player's `name`")
		board   = fs.String("board", "easy", "the `board`: easy or hard")
		moves   = fs.Int("moves", 0, "the number of `moves`")
		seconds = fs.Int("seconds", 0, "the time in `seconds`")
		sf      storeFlags
	)
	sf.register(fs)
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

	st, done, err := sf.open(ctx)
	if err != nil {
		return err
	}
	defer done()

	saved, err := st.Add(ctx, s.Clean())
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Saved score #%d: %s, %d moves in %s on %s.\n",
		saved.ID, saved.Player, saved.Moves, score.FormatTime(saved.Seconds), saved.Board)
	return nil
}

func list(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		board = fs.String("board", "easy", "the `board`: easy or hard")
		limit = fs.Int("limit", 10, "how many scores to show (`N`)")
		sf    storeFlags
	)
	sf.register(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usageError{err.Error()}
	}
	b := score.Board(*board)
	if !b.Valid() {
		return usageError{`-board must be "easy" or "hard"`}
	}
	if *limit < 1 {
		return usageError{"-limit must be at least 1"}
	}

	st, done, err := sf.open(ctx)
	if err != nil {
		return err
	}
	defer done()

	scores, err := st.Top(ctx, b, *limit)
	if err != nil {
		return err
	}
	if len(scores) == 0 {
		fmt.Fprintf(stdout, "No scores on the %s board yet.\n", b)
		return nil
	}

	// A tabwriter lines up the columns, whatever the length of each name.
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tPLAYER\tMOVES\tTIME\tDATE")
	for i, s := range scores {
		fmt.Fprintf(tw, "%d\t%s\t%d\t%s\t%s\n",
			i+1, s.Player, s.Moves, score.FormatTime(s.Seconds), s.CreatedAt.Local().Format("2006-01-02"))
	}
	return tw.Flush()
}
