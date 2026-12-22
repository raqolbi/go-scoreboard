package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

func TestFileAddAndAll(t *testing.T) {
	f := NewFile(filepath.Join(t.TempDir(), "scores.json"))

	empty, err := f.All()
	if err != nil || len(empty) != 0 {
		t.Fatalf("a new file should have no scores, got %v, %v", empty, err)
	}

	for _, name := range []string{"Rama", "Sinta"} {
		saved, err := f.Add(score.Score{Player: name, Board: score.Easy, Moves: 12, Seconds: 40})
		if err != nil {
			t.Fatal(err)
		}
		if saved.CreatedAt.IsZero() {
			t.Errorf("Add should fill in CreatedAt, got %+v", saved)
		}
	}

	all, err := f.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || all[0].ID != 1 || all[1].ID != 2 || all[1].Player != "Sinta" {
		t.Errorf("All() = %+v, want Rama #1 and Sinta #2", all)
	}
}

func TestFileSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	if _, err := NewFile(path).Add(score.Score{Player: "Rama", Board: score.Easy, Moves: 12}); err != nil {
		t.Fatal(err)
	}
	// A new File value for the same path plays the part of the next run.
	got, err := NewFile(path).All()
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
	if _, err := NewFile(path).All(); err == nil {
		t.Error("expected an error for a broken file")
	}
}
