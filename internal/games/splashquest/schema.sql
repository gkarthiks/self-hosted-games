CREATE TABLE IF NOT EXISTS sq_progress (
    player_id       TEXT PRIMARY KEY,
    coins           INT NOT NULL DEFAULT 0,
    total_stars     INT NOT NULL DEFAULT 0,
    total_xp        INT NOT NULL DEFAULT 0,
    streak_days     INT NOT NULL DEFAULT 0,
    last_play_date  DATE,
    active_critter  TEXT NOT NULL DEFAULT 'otter',
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sq_critters (
    player_id       TEXT NOT NULL,
    critter_id      TEXT NOT NULL,
    unlocked_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (player_id, critter_id)
);

CREATE TABLE IF NOT EXISTS sq_sessions (
    id              BIGSERIAL PRIMARY KEY,
    player_id       TEXT NOT NULL,
    grade           TEXT NOT NULL,
    subject         TEXT NOT NULL,
    mode            TEXT NOT NULL, -- bubble | feed | race
    correct_count   INT NOT NULL,
    total_questions INT NOT NULL,
    stars           INT NOT NULL,
    coins_earned    INT NOT NULL,
    duration_ms     INT NOT NULL,
    completed_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sq_sessions_player
    ON sq_sessions (player_id, completed_at DESC);
