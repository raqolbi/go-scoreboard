package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/raqolbi/go-scoreboard/internal/score"
)

// Postgres keeps scores in a PostgreSQL database.
type Postgres struct {
	db *sql.DB
}

// NewPostgres returns a store that uses an open database connection.
func NewPostgres(db *sql.DB) *Postgres {
	return &Postgres{db: db}
}

func (p *Postgres) Add(ctx context.Context, s score.Score) (score.Score, error) {
	// The values go in as $1, $2, ... and never into the SQL text itself.
	// That is what keeps a player called `'); DROP TABLE scores; --` harmless.
	err := p.db.QueryRowContext(ctx, `
		INSERT INTO scores (player, board, moves, seconds)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`,
		s.Player, s.Board, s.Moves, s.Seconds,
	).Scan(&s.ID, &s.CreatedAt)
	if err != nil {
		return score.Score{}, fmt.Errorf("add score: %w", err)
	}
	s.CreatedAt = s.CreatedAt.UTC()
	return s, nil
}

func (p *Postgres) Top(ctx context.Context, board score.Board, limit int) ([]score.Score, error) {
	if limit < 1 {
		return nil, ErrLimit
	}
	rows, err := p.db.QueryContext(ctx, `
		SELECT id, player, board, moves, seconds, created_at
		FROM scores
		WHERE board = $1
		ORDER BY moves, seconds, created_at, id
		LIMIT $2`,
		board, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("top scores: %w", err)
	}
	defer rows.Close()

	result := []score.Score{}
	for rows.Next() {
		var s score.Score
		if err := rows.Scan(&s.ID, &s.Player, &s.Board, &s.Moves, &s.Seconds, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("top scores: %w", err)
		}
		s.CreatedAt = s.CreatedAt.UTC()
		result = append(result, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("top scores: %w", err)
	}
	return result, nil
}

// Ping checks that the database still answers. The server's /readyz uses it.
func (p *Postgres) Ping(ctx context.Context) error {
	return p.db.PingContext(ctx)
}
