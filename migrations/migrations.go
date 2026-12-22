// Package migrations holds the SQL files that build the database, one file per
// change, numbered in the order they run.
package migrations

import "embed"

// FS contains every .sql file in this folder. go:embed copies them into the
// program when it is built, so the server needs no extra files next to it.
//
//go:embed *.sql
var FS embed.FS
