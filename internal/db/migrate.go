package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Migrate runs every .sql file in files that has not run on this database yet,
// in order of their names. It notes each one in the schema_migrations table,
// and runs each file in a transaction, so a file runs completely or not at all.
// It returns the names of the files it ran.
func Migrate(ctx context.Context, pool *sql.DB, files fs.FS) ([]string, error) {
	_, err := pool.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name       TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`)
	if err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	slices.Sort(names)

	var ran []string
	for _, name := range names {
		done, err := applied(ctx, pool, name)
		if err != nil {
			return ran, err
		}
		if done {
			continue
		}
		if err := apply(ctx, pool, files, name); err != nil {
			return ran, err
		}
		ran = append(ran, name)
	}
	return ran, nil
}

func applied(ctx context.Context, pool *sql.DB, name string) (bool, error) {
	var exists bool
	err := pool.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`, name).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("migrate %s: %w", name, err)
	}
	return exists, nil
}

func apply(ctx context.Context, pool *sql.DB, files fs.FS, name string) error {
	body, err := fs.ReadFile(files, name)
	if err != nil {
		return fmt.Errorf("migrate %s: %w", name, err)
	}
	if strings.TrimSpace(string(body)) == "" {
		return fmt.Errorf("migrate %s: file is empty", name)
	}

	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migrate %s: %w", name, err)
	}
	// Rollback does nothing after a successful Commit.
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, string(body)); err != nil {
		return fmt.Errorf("migrate %s: %w", name, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, name); err != nil {
		return fmt.Errorf("migrate %s: %w", name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migrate %s: %w", name, err)
	}
	return nil
}
