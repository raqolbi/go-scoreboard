package db_test

import (
	"context"
	"testing"

	"github.com/raqolbi/go-scoreboard/internal/db"
	"github.com/raqolbi/go-scoreboard/internal/db/dbtest"
	"github.com/raqolbi/go-scoreboard/migrations"
)

func TestMigrateTwice(t *testing.T) {
	pool := dbtest.New(t) // has already run the migrations once
	ran, err := db.Migrate(context.Background(), pool, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if len(ran) != 0 {
		t.Errorf("second run applied %v again", ran)
	}
}

func TestDatabaseChecks(t *testing.T) {
	pool := dbtest.New(t)
	_, err := pool.ExecContext(context.Background(),
		`INSERT INTO scores (player, board, moves, seconds) VALUES ('Rama', 'medium', 12, 40)`)
	if err == nil {
		t.Error("the database accepted an unknown board")
	}
}
