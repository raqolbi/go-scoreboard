package cli

import (
	"bytes"
	"strings"
	"testing"
)

// run calls Run like the terminal would and returns the exit code and output.
func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestAdd(t *testing.T) {
	code, out, _ := run(t, "add", "-player", "Rama", "-moves", "12", "-seconds", "75")
	if code != 0 || !strings.Contains(out, "Valid score: Rama, 12 moves in 1:15 on easy.") {
		t.Fatalf("add: code %d, output %q", code, out)
	}
}

func TestMistakes(t *testing.T) {
	tests := []struct {
		args []string
		code int
		msg  string
	}{
		{nil, 2, "Usage:"},
		{[]string{"remove"}, 2, `unknown command "remove"`},
		{[]string{"add", "-moves", "12"}, 2, "player: is required"},
		{[]string{"add", "-player", "Rama", "-moves", "3"}, 2, "moves: must be at least 8"},
		{[]string{"add", "-player", "Rama", "-moves", "twelve"}, 2, "invalid value"},
		{[]string{"add", "-player", "Rama", "Putra", "-moves", "12"}, 2, "put a name with spaces in quotes"},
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
