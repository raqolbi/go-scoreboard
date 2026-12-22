// Package db opens the PostgreSQL connection and keeps the database up to date.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// The pgx driver registers itself under the name "pgx" when it is imported.
	// The rest of the program only uses database/sql.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Open connects to PostgreSQL and checks that the database answers.
func Open(ctx context.Context, url string) (*sql.DB, error) {
	pool, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// A small pool: enough for a busy leaderboard, and it never uses up the
	// connections the database allows.
	pool.SetMaxOpenConns(10)
	pool.SetMaxIdleConns(5)
	pool.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return pool, nil
}
