CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Shared player profiles across all self-hosted games
CREATE TABLE IF NOT EXISTS profiles (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 1 AND 40),
    age          INT NOT NULL CHECK (age BETWEEN 3 AND 120),
    pin_hash     TEXT, -- NULL when user opts out of a 4-digit PIN
    avatar_color TEXT NOT NULL DEFAULT '#6366f1',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_profiles_name_lower ON profiles (lower(trim(name)));

-- Generated Sudoku puzzles (deduplicated globally by board_hash)
CREATE TABLE IF NOT EXISTS sudoku_puzzles (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    grid_size     SMALLINT NOT NULL CHECK (grid_size IN (4, 6, 9)),
    difficulty    TEXT NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard', 'expert')),
    board_hash    TEXT NOT NULL UNIQUE,
    initial_grid  SMALLINT[] NOT NULL,
    solution_grid SMALLINT[] NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Per-user game sessions (active + completed history)
CREATE TABLE IF NOT EXISTS sudoku_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id      UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    puzzle_id       UUID NOT NULL REFERENCES sudoku_puzzles(id) ON DELETE RESTRICT,
    current_grid    SMALLINT[] NOT NULL,
    notes           JSONB NOT NULL DEFAULT '{}'::jsonb,
    elapsed_seconds INT NOT NULL DEFAULT 0 CHECK (elapsed_seconds >= 0),
    hints_used      INT NOT NULL DEFAULT 0 CHECK (hints_used >= 0),
    last_hint_at    TIMESTAMPTZ,
    mistakes_count  INT NOT NULL DEFAULT 0 CHECK (mistakes_count >= 0),
    status          TEXT NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress', 'completed', 'abandoned')),
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ,
    CONSTRAINT uq_profile_puzzle UNIQUE (profile_id, puzzle_id)
);

CREATE INDEX IF NOT EXISTS idx_sudoku_sessions_profile_status
    ON sudoku_sessions (profile_id, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_sudoku_sessions_leaderboard
    ON sudoku_sessions (puzzle_id, elapsed_seconds ASC)
    WHERE status = 'completed';
