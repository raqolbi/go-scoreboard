-- The scores table. The CHECK rules repeat the most important checks from
-- internal/score, so the database refuses bad data even if a bug lets it through.
CREATE TABLE scores (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    player     TEXT        NOT NULL CHECK (char_length(player) BETWEEN 1 AND 20),
    board      TEXT        NOT NULL CHECK (board IN ('easy', 'hard')),
    moves      INTEGER     NOT NULL CHECK (moves BETWEEN 1 AND 1000),
    seconds    INTEGER     NOT NULL CHECK (seconds BETWEEN 0 AND 86400),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- The leaderboard always asks for one board, sorted by moves, seconds and time,
-- so an index in exactly that order lets PostgreSQL read the top rows directly.
CREATE INDEX scores_board_rank ON scores (board, moves, seconds, created_at);
