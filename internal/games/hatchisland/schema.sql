CREATE TABLE IF NOT EXISTS hi_progress (
    player_id       TEXT PRIMARY KEY,
    golden_eggs     INT NOT NULL DEFAULT 1,
    total_stars     INT NOT NULL DEFAULT 0,
    total_xp        INT NOT NULL DEFAULT 0,
    streak_days     INT NOT NULL DEFAULT 0,
    last_play_date  DATE,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS hi_lessons (
    player_id       TEXT NOT NULL,
    lesson_id       TEXT NOT NULL,
    grade           TEXT NOT NULL,
    stars           INT NOT NULL DEFAULT 1,
    clears          INT NOT NULL DEFAULT 1,
    last_cleared_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (player_id, lesson_id)
);

CREATE TABLE IF NOT EXISTS hi_pets (
    player_id       TEXT NOT NULL,
    pet_id          TEXT NOT NULL,
    hatched_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (player_id, pet_id)
);

CREATE TABLE IF NOT EXISTS hi_cabin (
    player_id       TEXT NOT NULL,
    item_id         TEXT NOT NULL,
    placed          BOOLEAN NOT NULL DEFAULT TRUE,
    PRIMARY KEY (player_id, item_id)
);
