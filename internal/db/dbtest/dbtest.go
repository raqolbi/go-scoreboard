// Package dbtest gives each test its own empty copy of the database.
package dbtest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"testing"

	"github.com/raqolbi/go-scoreboard/internal/db"
	"github.com/raqolbi/go-scoreboard/migrations"
)

// EnvURL names the environment variable with the test database's address,
// for example postgres://scoreboard:scoreboard@localhost:5432/scoreboard?sslmode=disable
const EnvURL = "SCOREBOARD_TEST_DATABASE_URL"

// New creates a fresh schema (a separate set of tables) for one test, runs the
// migrations in it and removes it again when the test ends. Tests that use it
// are skipped when EnvURL is not set, so `go test ./...` works without a database.
func New(t *testing.T) *sql.DB {
	t.Helper()
	base := os.Getenv(EnvURL)
	if base == "" {
		t.Skipf("%s is not set; skipping a test that needs PostgreSQL", EnvURL)
	}
	ctx := context.Background()

	admin, err := db.Open(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + randomHex(t)
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		admin.Close()
		t.Fatal(err)
	}

	// search_path makes every query in this connection use the new schema.
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()

	pool, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Logf("drop test schema %s: %v", schema, err)
		}
		admin.Close()
	})

	if _, err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	return pool
}

func randomHex(t *testing.T) string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}
