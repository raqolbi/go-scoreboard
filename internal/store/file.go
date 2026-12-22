package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

// File keeps scores in a JSON file, so they are still there the next time the
// program runs. It reads the whole file for every call, which is fine for a
// few thousand scores on one computer, and too slow for a busy server.
type File struct {
	path string
	mu   sync.Mutex
	now  func() time.Time
}

// NewFile returns a File store for path. The file does not have to exist yet.
func NewFile(path string) *File {
	return &File{path: path, now: time.Now}
}

func (f *File) Add(ctx context.Context, s score.Score) (score.Score, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	all, err := f.load()
	if err != nil {
		return score.Score{}, err
	}
	var maxID int64
	for _, old := range all {
		maxID = max(maxID, old.ID)
	}
	s.ID = maxID + 1
	s.CreatedAt = f.now().UTC()
	all = append(all, s)

	if err := f.save(all); err != nil {
		return score.Score{}, err
	}
	return s, nil
}

func (f *File) Top(ctx context.Context, board score.Board, limit int) ([]score.Score, error) {
	if limit < 1 {
		return nil, ErrLimit
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	all, err := f.load()
	if err != nil {
		return nil, err
	}
	return top(all, board, limit), nil
}

// load reads every score from the file. A missing file means no scores yet.
func (f *File) load() ([]score.Score, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read scores: %w", err)
	}
	var all []score.Score
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, fmt.Errorf("read scores from %s: %w", f.path, err)
	}
	return all, nil
}

// save writes every score to the file. It writes a temporary file first and
// then renames it, so a crash halfway never leaves a broken file behind.
func (f *File) save(all []score.Score) error {
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return fmt.Errorf("save scores: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(f.path), ".scores-*.json")
	if err != nil {
		return fmt.Errorf("save scores: %w", err)
	}
	defer os.Remove(tmp.Name()) // does nothing once the rename has worked

	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close() // the write error is the one worth reporting
		return fmt.Errorf("save scores: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("save scores: %w", err)
	}
	if err := os.Rename(tmp.Name(), f.path); err != nil {
		return fmt.Errorf("save scores: %w", err)
	}
	return nil
}
