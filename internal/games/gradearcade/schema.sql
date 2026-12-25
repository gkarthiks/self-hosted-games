CREATE TABLE IF NOT EXISTS ga_progress (
    player_id       TEXT PRIMARY KEY,
    total_score     INT NOT NULL DEFAULT 0,
    total_plays     INT NOT NULL DEFAULT 0,
    total_xp        INT NOT NULL DEFAULT 0,
    streak_days     INT NOT NULL DEFAULT 0,
    last_play_date  DATE,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ga_highscores (
    player_id       TEXT NOT NULL,
    grade           TEXT NOT NULL,
    cabinet         TEXT NOT NULL, -- math_blast | word_scramble | memory_match | logic_seq
    best_score      INT NOT NULL DEFAULT 0,
    plays           INT NOT NULL DEFAULT 1,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (player_id, grade, cabinet)
);

CREATE TABLE IF NOT EXISTS ga_runs (
    id              BIGSERIAL PRIMARY KEY,
    player_id       TEXT NOT NULL,
    grade           TEXT NOT NULL,
    cabinet         TEXT NOT NULL,
    score           INT NOT NULL,
    duration_ms     INT NOT NULL,
    played_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ga_highscores_board
    ON ga_highscores (grade, cabinet, best_score DESC);
