CREATE TABLE IF NOT EXISTS munch_player_progress (
    player_id       TEXT PRIMARY KEY,
    total_xp        INT NOT NULL DEFAULT 0,
    daily_streak    INT NOT NULL DEFAULT 0,
    best_streak     INT NOT NULL DEFAULT 0,
    last_daily_date DATE,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS munch_level_clears (
    player_id       TEXT NOT NULL,
    world_id        TEXT NOT NULL,
    level_num       INT NOT NULL,
    stars           INT NOT NULL DEFAULT 1, -- 1..3 based on moves/speed
    best_time_ms    INT NOT NULL,
    clears          INT NOT NULL DEFAULT 1,
    first_cleared   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_cleared    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (player_id, world_id, level_num)
);

CREATE TABLE IF NOT EXISTS munch_runs (
    id              BIGSERIAL PRIMARY KEY,
    player_id       TEXT NOT NULL,
    world_id        TEXT NOT NULL,
    level_num       INT NOT NULL,
    seed            TEXT NOT NULL,
    is_daily        BOOLEAN NOT NULL DEFAULT FALSE,
    stars           INT NOT NULL DEFAULT 1,
    moves           INT NOT NULL DEFAULT 1,
    duration_ms     INT NOT NULL,
    completed_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_munch_runs_player
    ON munch_runs (player_id, completed_at DESC);
