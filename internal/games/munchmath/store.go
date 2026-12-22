package munchmath

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"
)

//go:embed schema.sql
var schemaSQL string

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, schemaSQL)
	return err
}

type LevelCompleteReq struct {
	PlayerID   string  `json:"playerId"`
	WorldID    WorldID `json:"worldId"`
	LevelNum   int     `json:"levelNum"`
	Seed       string  `json:"seed"`
	IsDaily    bool    `json:"isDaily"`
	Moves      int     `json:"moves"`
	DurationMs int     `json:"durationMs"`
}

type LevelClear struct {
	WorldID    WorldID `json:"worldId"`
	LevelNum   int     `json:"levelNum"`
	Stars      int     `json:"stars"`
	BestTimeMs int     `json:"bestTimeMs"`
	Clears     int     `json:"clears"`
}

type PlayerStats struct {
	PlayerID    string       `json:"playerId"`
	TotalXP     int          `json:"totalXp"`
	Rank        string       `json:"rank"`
	DailyStreak int          `json:"dailyStreak"`
	BestStreak  int          `json:"bestDailyStreak"`
	TotalStars  int          `json:"totalStars"`
	Clears      []LevelClear `json:"clears"`
}

// RecordClear saves a completed level, awards 1–3 stars and XP, and updates daily streaks.
func (s *Store) RecordClear(ctx context.Context, req LevelCompleteReq) (int, int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	stars := computeStars(req.Moves, req.DurationMs)

	_, err = tx.ExecContext(ctx, `
		INSERT INTO munch_runs
			(player_id, world_id, level_num, seed, is_daily, stars, moves, duration_ms)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, req.PlayerID, req.WorldID, req.LevelNum, req.Seed, req.IsDaily, stars, req.Moves, req.DurationMs)
	if err != nil {
		return 0, 0, fmt.Errorf("insert run: %w", err)
	}

	xpEarned := 10
	if w, ok := GetWorld(req.WorldID); ok {
		xpEarned = w.XPPerLevel
	}
	if req.IsDaily {
		xpEarned += 15
	}

	if !req.IsDaily {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO munch_level_clears (player_id, world_id, level_num, stars, best_time_ms, clears)
			VALUES ($1, $2, $3, $4, $5, 1)
			ON CONFLICT (player_id, world_id, level_num) DO UPDATE SET
				stars = GREATEST(munch_level_clears.stars, EXCLUDED.stars),
				best_time_ms = LEAST(munch_level_clears.best_time_ms, EXCLUDED.best_time_ms),
				clears = munch_level_clears.clears + 1,
				last_cleared = NOW()
		`, req.PlayerID, req.WorldID, req.LevelNum, stars, req.DurationMs)
		if err != nil {
			return 0, 0, fmt.Errorf("upsert level clear: %w", err)
		}
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO munch_player_progress (player_id, total_xp)
		VALUES ($1, $2)
		ON CONFLICT (player_id) DO UPDATE SET
			total_xp = munch_player_progress.total_xp + EXCLUDED.total_xp,
			updated_at = NOW()
	`, req.PlayerID, xpEarned)
	if err != nil {
		return 0, 0, fmt.Errorf("upsert progress: %w", err)
	}

	if req.IsDaily {
		today := time.Now().UTC().Format("2006-01-02")
		_, err = tx.ExecContext(ctx, `
			UPDATE munch_player_progress
			SET
				daily_streak = CASE
					WHEN last_daily_date = $2::date THEN daily_streak
					WHEN last_daily_date = ($2::date - INTERVAL '1 day')::date THEN daily_streak + 1
					ELSE 1
				END,
				best_streak = GREATEST(best_streak, CASE
					WHEN last_daily_date = $2::date THEN daily_streak
					WHEN last_daily_date = ($2::date - INTERVAL '1 day')::date THEN daily_streak + 1
					ELSE 1
				END),
				last_daily_date = $2::date,
				updated_at = NOW()
			WHERE player_id = $1
		`, req.PlayerID, today)
		if err != nil {
			return 0, 0, fmt.Errorf("update daily streak: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return stars, xpEarned, nil
}

func (s *Store) GetPlayerStats(ctx context.Context, playerID string) (*PlayerStats, error) {
	stats := &PlayerStats{
		PlayerID: playerID,
		Clears:   []LevelClear{},
	}

	err := s.db.QueryRowContext(ctx, `
		SELECT total_xp, daily_streak, best_streak
		FROM munch_player_progress
		WHERE player_id = $1
	`, playerID).Scan(&stats.TotalXP, &stats.DailyStreak, &stats.BestStreak)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	stats.Rank = rankForXP(stats.TotalXP)

	rows, err := s.db.QueryContext(ctx, `
		SELECT world_id, level_num, stars, best_time_ms, clears
		FROM munch_level_clears
		WHERE player_id = $1
		ORDER BY world_id, level_num
	`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var c LevelClear
		if err := rows.Scan(&c.WorldID, &c.LevelNum, &c.Stars, &c.BestTimeMs, &c.Clears); err != nil {
			return nil, err
		}
		stats.TotalStars += c.Stars
		stats.Clears = append(stats.Clears, c)
	}
	return stats, rows.Err()
}

func computeStars(moves, durationMs int) int {
	if moves <= 4 && durationMs <= 20000 {
		return 3
	}
	if moves <= 7 && durationMs <= 45000 {
		return 2
	}
	return 1
}

func rankForXP(xp int) string {
	switch {
	case xp >= 1000:
		return "Master Muncher"
	case xp >= 500:
		return "Gate Architect"
	case xp >= 200:
		return "Block Balancer"
	case xp >= 50:
		return "Tray Tinkerer"
	default:
		return "Sprout"
	}
}
