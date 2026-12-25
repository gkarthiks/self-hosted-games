CREATE TABLE IF NOT EXISTS bb_progress (
    player_id       TEXT PRIMARY KEY,
    books_read      INT NOT NULL DEFAULT 0,
    arcade_best     INT NOT NULL DEFAULT 0,
    total_xp        INT NOT NULL DEFAULT 0,
    streak_days     INT NOT NULL DEFAULT 0,
    last_play_date  DATE,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS bb_book_reads (
    player_id       TEXT NOT NULL,
    book_id         TEXT NOT NULL,
    grade           TEXT NOT NULL,
    quiz_score      INT NOT NULL DEFAULT 0,
    reads           INT NOT NULL DEFAULT 1,
    last_read_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (player_id, book_id)
);

CREATE TABLE IF NOT EXISTS bb_arcade_runs (
    id              BIGSERIAL PRIMARY KEY,
    player_id       TEXT NOT NULL,
    grade           TEXT NOT NULL,
    subject         TEXT NOT NULL,
    score           INT NOT NULL,
    caught          INT NOT NULL,
    duration_ms     INT NOT NULL,
    played_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bb_runs_player
    ON bb_arcade_runs (player_id, played_at DESC);
