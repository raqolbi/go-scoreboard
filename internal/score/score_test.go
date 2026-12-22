package score

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	ok := Score{Player: "Rama", Board: Easy, Moves: 12, Seconds: 40}

	// Each case changes one thing about a good score and says which field
	// should be reported. An empty field means the score must pass.
	tests := []struct {
		name  string
		edit  func(s *Score)
		field string
	}{
		{"good score", func(s *Score) {}, ""},
		{"name with spaces around it", func(s *Score) { s.Player = "  Rama  " }, ""},
		{"fewest possible moves", func(s *Score) { s.Moves = 8 }, ""},
		{"hard board", func(s *Score) { s.Board = Hard; s.Moves = 18 }, ""},
		{"no name", func(s *Score) { s.Player = "   " }, "player"},
		{"name too long", func(s *Score) { s.Player = strings.Repeat("a", 21) }, "player"},
		{"20 letters is fine", func(s *Score) { s.Player = strings.Repeat("é", 20) }, ""},
		{"broken text", func(s *Score) { s.Player = "\xff" }, "player"},
		{"unknown board", func(s *Score) { s.Board = "medium" }, "board"},
		{"fewer moves than pairs", func(s *Score) { s.Moves = 7 }, "moves"},
		{"fewer moves than pairs on hard", func(s *Score) { s.Board = Hard; s.Moves = 17 }, "moves"},
		{"too many moves", func(s *Score) { s.Moves = MaxMoves + 1 }, "moves"},
		{"negative time", func(s *Score) { s.Seconds = -1 }, "seconds"},
		{"too much time", func(s *Score) { s.Seconds = MaxSeconds + 1 }, "seconds"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := ok
			tt.edit(&s)
			err := s.Validate()

			if tt.field == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			var fe *FieldError
			if !errors.As(err, &fe) {
				t.Fatalf("expected a *FieldError for %q, got %v", tt.field, err)
			}
			if fe.Field != tt.field {
				t.Errorf("expected field %q, got %q (%v)", tt.field, fe.Field, err)
			}
		})
	}
}

func TestCompare(t *testing.T) {
	day := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	scores := []Score{
		{Player: "slow", Moves: 10, Seconds: 90, CreatedAt: day},
		{Player: "late", Moves: 10, Seconds: 30, CreatedAt: day.Add(time.Hour)},
		{Player: "many", Moves: 14, Seconds: 5, CreatedAt: day},
		{Player: "best", Moves: 9, Seconds: 60, CreatedAt: day},
		{Player: "early", Moves: 10, Seconds: 30, CreatedAt: day},
	}
	slices.SortFunc(scores, Compare)

	var got []string
	for _, s := range scores {
		got = append(got, s.Player)
	}
	want := []string{"best", "early", "late", "slow", "many"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestFormatTime(t *testing.T) {
	tests := map[int]string{0: "0:00", 9: "0:09", 75: "1:15", 600: "10:00"}
	for seconds, want := range tests {
		if got := FormatTime(seconds); got != want {
			t.Errorf("FormatTime(%d) = %q, want %q", seconds, got, want)
		}
	}
}

// FuzzValidate feeds Validate random input. It must never crash, and any
// score it accepts must really be inside the limits. The board is picked with
// a bool, so the fuzzer spends its time on names and numbers that matter;
// TestValidate already covers boards that do not exist.
func FuzzValidate(f *testing.F) {
	f.Add("Rama", false, 12, 40)
	f.Add("", true, 0, -1)
	f.Add("\xff\xfe", true, 99999, 99999)
	f.Fuzz(func(t *testing.T, player string, hard bool, moves, seconds int) {
		s := Score{Player: player, Board: Easy, Moves: moves, Seconds: seconds}
		if hard {
			s.Board = Hard
		}
		if s.Validate() != nil {
			return
		}
		c := s.Clean()
		if c.Player == "" || len([]rune(c.Player)) > MaxPlayerLength {
			t.Errorf("accepted player %q", player)
		}
		if c.Moves < c.Board.Pairs() || c.Moves > MaxMoves {
			t.Errorf("accepted %d moves on the %s board", moves, c.Board)
		}
		if c.Seconds < 0 || c.Seconds > MaxSeconds {
			t.Errorf("accepted %d seconds", seconds)
		}
	})
}
