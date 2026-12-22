# How it works

**English** · [Bahasa Indonesia](cara-kerja.md)

A tour of the code for someone who has just opened the project. Each step names the file to read next. The series [Go from Scratch](https://raqolbi.my.id/notes/series/go/) builds all of this one part at a time.

## The pieces

```
            browser / curl / scoreboard CLI
                         │
        cmd/scoreboard-server      cmd/scoreboard
                         │                │
                   internal/api     internal/cli
                         │                │
                         └──► internal/store ◄──┘
                                   │
               Memory · File · Postgres (internal/db, migrations/)
                                   │
                           internal/score
```

- `internal/score` holds the rules: what a score is (`Score`, `Board`), which scores are possible (`Validate`), and which is better (`Compare`). It imports nothing else from the project, so it is the easiest place to start reading.
- `internal/store` keeps scores. `Store` is an interface with two methods, `Add` and `Top`, and there are three implementations: `Memory` for tests, `File` for the command line, `Postgres` for the server. One test, `checkStore`, runs against all three.
- `internal/api` turns HTTP requests into store calls, and `internal/cli` does the same for the command line.
- `cmd/...` wires everything together. It is the only code that knows every piece.

Imports only point downwards in this picture. Nothing below knows about anything above it.

## A score's journey

What happens when the game sends `POST /scores` with `{"player":"Rama","board":"easy","moves":12,"seconds":40}`:

1. **The server accepts the connection** (`cmd/scoreboard-server/main.go`). The `http.Server` there has time limits, so a client that sends nothing is cut off after a few seconds.
2. **Middleware runs, outside in** (`internal/api/middleware.go`, wired in `api.go`): `withRequestID` gives the request an ID, `withLogging` starts a clock, `withRecover` stands ready to turn a panic into a 500, `withCORS` checks the `Origin` header.
3. **The router picks a route** (`api.go`): `POST /scores` goes through `limitSubmits` first, which answers 429 when one address sends too many scores (`ratelimit.go`).
4. **The handler reads the body** (`handlers.go`, `handleAddScore`): at most 1 KiB, only known fields, exactly one JSON object. Problems here are 400 or 413.
5. **The rules decide** (`internal/score/score.go`, `Validate`): an impossible score is a 422 that names the field.
6. **The store saves it** (`internal/store/postgres.go`, `Add`): one `INSERT` with parameters, which returns the new ID and time. The table's `CHECK` rules (`migrations/001_create_scores.sql`) repeat the most important checks.
7. **The answer goes back** (`respond.go`): `201 Created` with the saved score as JSON. Then `withLogging` writes one log line with the status and duration.

Any error from the store becomes a 500 with a general message; the real error goes only to the log, with the request ID.

## Reading the board

`GET /scores?board=easy&limit=10` takes the same path up to the router, skips the rate limit, and reaches `handleTopScores`, which checks the query and calls `store.Top`. In PostgreSQL that is one `SELECT ... ORDER BY moves, seconds, created_at, id LIMIT $2`, served from the `scores_board_rank` index. `Memory` and `File` do the same with `slices.SortFunc` and `score.Compare`.

## Starting and stopping

`run` in `cmd/scoreboard-server/main.go`, from top to bottom:

1. read the settings (`internal/config`), reporting every mistake at once;
2. open the database pool and check that it answers (`internal/db/db.go`);
3. run any migration that has not run yet (`internal/db/migrate.go`);
4. start the server in a goroutine;
5. wait for Ctrl+C or `SIGTERM`, then give requests in progress up to 10 seconds to finish.

`/healthz` answers as long as the program runs; `/readyz` also pings the database.

## Changing things

- **A new rule for scores:** `Validate` in `internal/score/score.go`, plus a row in `TestValidate`.
- **A third board:** a constant and a `case` in `Board.Pairs`, and the `CHECK (board IN ...)` rule in a new migration file `002_...sql`. Never edit a migration that has already run somewhere.
- **A new setting:** a field and a few lines in `internal/config/config.go`, a test in `config_test.go`, and a line in `deploy/env.example`.
- **A new endpoint:** a handler in `handlers.go`, a route in `api.go`, and tests in `api_test.go` with `httptest`.

## Tests

| Where | What |
| --- | --- |
| `internal/score` | the rules, table-driven, plus a fuzz test |
| `internal/store` | `checkStore` against all three stores, a restart, a broken file, 50 goroutines at once |
| `internal/db` | migrations run once, the database refuses a bad board |
| `internal/api` | every status code, CORS, request IDs, rate limit, a store that panics or fails |
| `internal/cli` | the commands, their exit codes and messages |
| `internal/config` | defaults, every setting, every mistake reported at once |

Tests that need PostgreSQL run when `SCOREBOARD_TEST_DATABASE_URL` is set and are skipped otherwise. Each one gets its own schema (`internal/db/dbtest`), so tests never see each other's data.
