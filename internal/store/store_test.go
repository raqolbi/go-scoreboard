package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/raqolbi/go-scoreboard/internal/db/dbtest"
	"github.com/raqolbi/go-scoreboard/internal/score"
)

// Every kind of store must behave the same, so they all run the same checks.
func TestMemory(t *testing.T) { checkStore(t, NewMemory()) }

func TestFile(t *testing.T) {
	checkStore(t, NewFile(filepath.Join(t.TempDir(), "scores.json")))
}

func TestPostgres(t *testing.T) { checkStore(t, NewPostgres(dbtest.New(t))) }

func checkStore(t *testing.T, s Store) {
	t.Helper()
	ctx := context.Background()

	empty, err := s.Top(ctx, score.Easy, 10)
	if err != nil {
		t.Fatal(err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("an empty store should return an empty list, got %#v", empty)
	}

	add := func(player string, board score.Board, moves, seconds int) score.Score {
		t.Helper()
		saved, err := s.Add(ctx, score.Score{Player: player, Board: board, Moves: moves, Seconds: seconds})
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

	got, err := s.Top(ctx, score.Easy, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Player != "best" || got[1].Player != "fast" {
		t.Errorf("Top(easy, 2) = %+v, want best then fast", got)
	}

	hard, err := s.Top(ctx, score.Hard, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hard) != 1 || hard[0].Player != "hard" {
		t.Errorf("Top(hard) = %+v, want only the hard score", hard)
	}

	if _, err := s.Top(ctx, score.Easy, 0); !errors.Is(err, ErrLimit) {
		t.Errorf("Top with limit 0: got %v, want ErrLimit", err)
	}
}

func TestFileSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	ctx := context.Background()
	if _, err := NewFile(path).Add(ctx, score.Score{Player: "Rama", Board: score.Easy, Moves: 12}); err != nil {
		t.Fatal(err)
	}
	// A new File value for the same path plays the part of the next run.
	got, err := NewFile(path).Top(ctx, score.Easy, 10)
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
	if _, err := NewFile(path).Top(context.Background(), score.Easy, 10); err == nil {
		t.Error("expected an error for a broken file")
	}
}

// Many players at once: with -race, Go reports it if two of them ever touch
// the slice at the same time.
func TestMemoryConcurrent(t *testing.T) {
	m := NewMemory()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			m.Add(context.Background(), score.Score{Player: "p", Board: score.Easy, Moves: 10})
		})
	}
	wg.Wait()
	got, _ := m.Top(context.Background(), score.Easy, 100)
	if len(got) != 50 {
		t.Errorf("got %d scores, want 50", len(got))
	}
}
