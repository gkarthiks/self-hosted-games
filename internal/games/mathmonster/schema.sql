CREATE TABLE IF NOT EXISTS mm_player_progress (
    player_id       TEXT PRIMARY KEY,
    total_xp        INT NOT NULL DEFAULT 0,
    current_streak  INT NOT NULL DEFAULT 0,
    best_streak     INT NOT NULL DEFAULT 0,
    last_daily_date DATE,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS mm_battles (
    id              BIGSERIAL PRIMARY KEY,
    player_id       TEXT NOT NULL,
    mode            TEXT NOT NULL, -- boss | arena | daily | duel
    seed            TEXT NOT NULL,
    boss_id         TEXT,
    grade           INT NOT NULL,
    topic           TEXT NOT NULL,
    won             BOOLEAN NOT NULL,
    score           INT NOT NULL DEFAULT 0,
    max_streak      INT NOT NULL DEFAULT 0,
    correct_count   INT NOT NULL DEFAULT 0,
    total_questions INT NOT NULL,
    duration_ms     INT NOT NULL,
    completed_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_mm_battles_duel_seed
    ON mm_battles (seed, won DESC, correct_count DESC, duration_ms ASC)
    WHERE mode = 'duel';

CREATE INDEX IF NOT EXISTS idx_mm_battles_player
    ON mm_battles (player_id, completed_at DESC);

CREATE TABLE IF NOT EXISTS mm_trophies (
    player_id         TEXT NOT NULL,
    boss_id           TEXT NOT NULL,
    wins              INT NOT NULL DEFAULT 1,
    best_time_ms      INT NOT NULL,
    first_defeated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_defeated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (player_id, boss_id)
);
