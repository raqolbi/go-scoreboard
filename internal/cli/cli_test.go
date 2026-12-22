package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// run calls Run like the terminal would and returns the exit code and output.
func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(context.Background(), args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestAddAndList(t *testing.T) {
	file := filepath.Join(t.TempDir(), "scores.json")

	code, out, _ := run(t, "add", "-file", file, "-player", "Rama", "-moves", "12", "-seconds", "75")
	if code != 0 || !strings.Contains(out, "Saved score #1: Rama, 12 moves in 1:15 on easy.") {
		t.Fatalf("add: code %d, output %q", code, out)
	}
	run(t, "add", "-file", file, "-player", "Ana", "-moves", "10", "-seconds", "90")
	run(t, "add", "-file", file, "-player", "Hard", "-board", "hard", "-moves", "30", "-seconds", "90")

	code, out, _ = run(t, "list", "-file", file)
	if code != 0 {
		t.Fatalf("list: code %d", code)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[1], "1  Ana") || !strings.HasPrefix(lines[2], "2  Rama") {
		t.Errorf("list output:\n%s", out)
	}

	_, out, _ = run(t, "list", "-file", filepath.Join(t.TempDir(), "none.json"), "-board", "hard")
	if !strings.Contains(out, "No scores on the hard board yet.") {
		t.Errorf("empty list output: %q", out)
	}
}

func TestMistakes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "scores.json")
	tests := []struct {
		args []string
		code int
		msg  string
	}{
		{nil, 2, "Usage:"},
		{[]string{"remove"}, 2, `unknown command "remove"`},
		{[]string{"add", "-file", file, "-moves", "12"}, 2, "player: is required"},
		{[]string{"add", "-file", file, "-player", "Rama", "-moves", "3"}, 2, "moves: must be at least 8"},
		{[]string{"add", "-file", file, "-player", "Rama", "-moves", "twelve"}, 2, "invalid value"},
		{[]string{"add", "-file", file, "-player", "Rama", "Putra", "-moves", "12"}, 2, "put a name with spaces in quotes"},
		{[]string{"add", "-file", filepath.Join(file, "missing", "scores.json"), "-player", "Rama", "-moves", "12"}, 1, "save scores"},
		{[]string{"list", "-file", file, "-board", "medium"}, 2, "-board must be"},
		{[]string{"list", "-file", file, "-limit", "0"}, 2, "-limit must be"},
	}
	for _, tt := range tests {
		code, _, errOut := run(t, tt.args...)
		if code != tt.code || !strings.Contains(errOut, tt.msg) {
			t.Errorf("%v: code %d, stderr %q; want code %d and %q", tt.args, code, errOut, tt.code, tt.msg)
		}
	}
}

func TestHelp(t *testing.T) {
	if code, out, _ := run(t, "help"); code != 0 || !strings.Contains(out, "Usage:") {
		t.Errorf("help: code %d, output %q", code, out)
	}
	if code, _, errOut := run(t, "add", "-h"); code != 0 || !strings.Contains(errOut, "-player name") {
		t.Errorf("add -h: code %d, stderr %q", code, errOut)
	}
}
