CREATE TABLE IF NOT EXISTS ss_progress (
    player_id       TEXT PRIMARY KEY,
    stars_planted   INT NOT NULL DEFAULT 0,
    stories_read    INT NOT NULL DEFAULT 0,
    total_xp        INT NOT NULL DEFAULT 0,
    streak_days     INT NOT NULL DEFAULT 0,
    last_play_date  DATE,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ss_activity_clears (
    player_id       TEXT NOT NULL,
    activity_id     TEXT NOT NULL,
    grade           TEXT NOT NULL,
    kind            TEXT NOT NULL, -- phonics | story | math
    blooms          INT NOT NULL DEFAULT 1,
    last_played_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (player_id, activity_id)
);

CREATE INDEX IF NOT EXISTS idx_ss_clears_player
    ON ss_activity_clears (player_id, last_played_at DESC);
