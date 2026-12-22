# Scoreboard · Go

**English** · [Bahasa Indonesia](README.id.md)

A small leaderboard server for the [memory card game](https://github.com/raqolbi/svelte5-memory-game), written in Go to learn Go. It keeps the best scores per board and serves them as JSON.

## What is this?

1. **A real backend.** A command line tool to add and list scores, and an HTTP API that a website can send scores to. It stores them in PostgreSQL, checks everything it receives, logs every request, limits how fast one address can send scores, and shuts down cleanly. These are the same habits used in Go backends that run in production.
2. **A project to learn from.** It is the example app for the series [Go from Scratch](https://raqolbi.my.id/notes/series/go/) on raqolbi.my.id, for readers who have never programmed before. Every file explains itself with comments written for beginners.

It uses only Go's standard library, plus one driver to talk to PostgreSQL ([pgx](https://github.com/jackc/pgx)). No web framework.

## Run it on your computer

You need:

- [Go](https://go.dev/dl/) 1.27 or newer. Check with `go version`.
- [Docker](https://docs.docker.com/get-started/get-docker/), to run PostgreSQL without installing it. (A normal PostgreSQL installation works too.)

```sh
git clone https://github.com/raqolbi/go-scoreboard.git
cd go-scoreboard
docker compose up -d     # start PostgreSQL in the background
```

Start the server (on Windows PowerShell, set the variable with `$env:DATABASE_URL = "..."` first):

```sh
DATABASE_URL="postgres://scoreboard:scoreboard@localhost:5432/scoreboard?sslmode=disable" \
  go run ./cmd/scoreboard-server
```

In a second terminal, send a score and read the board:

```sh
curl -X POST localhost:8080/scores -H "Content-Type: application/json" \
  -d '{"player":"Rama","board":"easy","moves":12,"seconds":40}'

curl "localhost:8080/scores?board=easy"
```

Press Ctrl+C in the first terminal to stop the server, and `docker compose down` to stop PostgreSQL.

### The command line tool

It works without a database, in a `scores.json` file:

```sh
go run ./cmd/scoreboard add -player Rama -board easy -moves 12 -seconds 40
go run ./cmd/scoreboard list -board easy
```

Add `-db` with the same address as `DATABASE_URL` to use PostgreSQL instead.

## The API

| Request | What it does |
| --- | --- |
| `POST /scores` | Saves a score. Body: `{"player":"Rama","board":"easy","moves":12,"seconds":40}`. Answers `201` with the saved score. |
| `GET /scores?board=easy&limit=10` | The best scores of one board: fewest moves, then fastest time. `board` is `easy` (default) or `hard`; `limit` is 1 to 100 (default 10). |
| `GET /healthz` | `200` while the program runs. |
| `GET /readyz` | `200` when the database answers too, `503` when it does not. |

Errors come back as `{"error": "...", "field": "...", "requestId": "..."}`, with these status codes:

| Status | When |
| --- | --- |
| `400` | The body is not valid JSON, has unknown fields, or a query value is wrong |
| `413` | The body is larger than 1 KiB |
| `422` | The score itself is not possible, for example fewer moves than there are pairs |
| `429` | Too many scores from one address in a minute; `Retry-After` says how long to wait |
| `500` | Something broke on the server; the details are only in the server's log |

## Settings

The server reads environment variables:

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | (required) | The PostgreSQL address |
| `SCOREBOARD_ADDR` | `:8080` | Where the server listens |
| `SCOREBOARD_ALLOWED_ORIGINS` | (none) | Websites whose pages may call the API, separated by commas |
| `SCOREBOARD_TRUST_PROXY` | `false` | `true` behind a reverse proxy like Caddy, so the real player address is used |
| `SCOREBOARD_SUBMITS_PER_MINUTE` | `10` | Scores one address may send per minute |
| `SCOREBOARD_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |

## Checks

```sh
go vet ./...          # suspicious code
go test ./...         # the tests (database tests are skipped without a database)
go test -race ./...   # the same, watching for two goroutines touching the same data
```

To run the database tests as well, point them at the PostgreSQL from `docker compose`:

```sh
SCOREBOARD_TEST_DATABASE_URL="postgres://scoreboard:scoreboard@localhost:5432/scoreboard?sslmode=disable" go test ./...
```

GitHub runs all of this, plus [golangci-lint](https://golangci-lint.run) and [govulncheck](https://go.dev/doc/security/vuln/), for every push (see `.github/workflows/ci.yml`).

## What's inside

```
cmd/
├── scoreboard/          The command line tool
└── scoreboard-server/   The HTTP server: settings, database, timeouts, clean shutdown
internal/
├── score/               What a score is, which scores are valid, which is better
├── store/               Where scores are kept: memory, a JSON file, or PostgreSQL
├── api/                 The HTTP handlers and middleware (logs, request IDs, CORS, rate limit)
├── cli/                 The command line tool's logic, so it can be tested
├── config/              Settings from environment variables
└── db/                  Connecting to PostgreSQL and running the migrations
migrations/              The SQL that creates the tables, built into the program
deploy/                  Files for a Linux server: systemd service, settings, Caddy
compose.yaml             PostgreSQL for your own computer
```

`internal/score` knows nothing about HTTP or databases, and `internal/store` has one interface with three implementations. That split is what makes every part testable on its own.

For a guided tour, from a request arriving to a row in the database, read [docs/how-it-works.md](docs/how-it-works.md).

## Putting it on a server

`deploy/` has what a Linux server needs: build one file with `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o scoreboard-server ./cmd/scoreboard-server`, copy it to the server, and use `scoreboard.service` (systemd keeps it running), `env.example` (the settings) and `Caddyfile` (HTTPS in front of it). Each file explains itself, and [Build and deploy](https://raqolbi.my.id/notes/go-build-and-deploy/) walks through every step.

## License

[MIT](LICENSE): you may use, copy, change and share this code, including in your own projects, as long as you keep the copyright notice.
