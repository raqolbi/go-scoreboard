package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

// Every kind of store must behave the same, so they all run the same checks.
func TestMemory(t *testing.T) { checkStore(t, NewMemory()) }

func TestFile(t *testing.T) {
	checkStore(t, NewFile(filepath.Join(t.TempDir(), "scores.json")))
}

func checkStore(t *testing.T, s Store) {
	t.Helper()

	empty, err := s.Top(score.Easy, 10)
	if err != nil {
		t.Fatal(err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("an empty store should return an empty list, got %#v", empty)
	}

	add := func(player string, board score.Board, moves, seconds int) score.Score {
		t.Helper()
		saved, err := s.Add(score.Score{Player: player, Board: board, Moves: moves, Seconds: seconds})
		if err != nil {
			t.Fatal(err)
		}
		if saved.ID == 0 || saved.CreatedAt.IsZero() {
			t.Fatalf("Add should fill in ID and CreatedAt, got %+v", saved)
		}
		return saved
	}
	add("slow", score.Easy, 10, 90)
	add("hard", score.Hard, 20, 100)
	add("best", score.Easy, 9, 60)
	add("fast", score.Easy, 10, 30)

	got, err := s.Top(score.Easy, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Player != "best" || got[1].Player != "fast" {
		t.Errorf("Top(easy, 2) = %+v, want best then fast", got)
	}

	hard, err := s.Top(score.Hard, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hard) != 1 || hard[0].Player != "hard" {
		t.Errorf("Top(hard) = %+v, want only the hard score", hard)
	}

	if _, err := s.Top(score.Easy, 0); !errors.Is(err, ErrLimit) {
		t.Errorf("Top with limit 0: got %v, want ErrLimit", err)
	}
}

func TestFileSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	if _, err := NewFile(path).Add(score.Score{Player: "Rama", Board: score.Easy, Moves: 12}); err != nil {
		t.Fatal(err)
	}
	// A new File value for the same path plays the part of the next run.
	got, err := NewFile(path).Top(score.Easy, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Player != "Rama" || got[0].ID != 1 {
		t.Errorf("after restart got %+v", got)
	}
}

func TestFileBroken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFile(path).Top(score.Easy, 10); err == nil {
		t.Error("expected an error for a broken file")
	}
}
