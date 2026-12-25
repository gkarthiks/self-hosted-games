package mathmonster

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

type BattleResult struct {
	PlayerID       string     `json:"playerId"`
	Mode           BattleMode `json:"mode"`
	Seed           string     `json:"seed"`
	BossID         string     `json:"bossId,omitempty"`
	Grade          int        `json:"grade"`
	Topic          Topic      `json:"topic"`
	Won            bool       `json:"won"`
	Score          int        `json:"score"`
	MaxStreak      int        `json:"maxStreak"`
	CorrectCount   int        `json:"correctCount"`
	TotalQuestions int        `json:"totalQuestions"`
	DurationMs     int        `json:"durationMs"`
}

type Trophy struct {
	BossID          string    `json:"bossId"`
	Wins            int       `json:"wins"`
	BestTimeMs      int       `json:"bestTimeMs"`
	FirstDefeatedAt time.Time `json:"firstDefeatedAt"`
}

type PlayerStats struct {
	PlayerID      string   `json:"playerId"`
	TotalXP       int      `json:"totalXp"`
	Rank          string   `json:"rank"`
	DailyStreak   int      `json:"dailyStreak"`
	BestDaily     int      `json:"bestDailyStreak"`
	Trophies      []Trophy `json:"trophies"`
}

type DuelEntry struct {
	PlayerID       string    `json:"playerId"`
	PlayerName     string    `json:"playerName,omitempty"`
	Won            bool      `json:"won"`
	Score          int       `json:"score"`
	CorrectCount   int       `json:"correctCount"`
	TotalQuestions int       `json:"totalQuestions"`
	MaxStreak      int       `json:"maxStreak"`
	DurationMs     int       `json:"durationMs"`
	CompletedAt    time.Time `json:"completedAt"`
}

// RecordBattle saves a completed run and atomically updates XP, boss trophies, and daily streaks.
func (s *Store) RecordBattle(ctx context.Context, res BattleResult) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var bossID any
	if res.BossID != "" {
		bossID = res.BossID
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO mm_battles
			(player_id, mode, seed, boss_id, grade, topic, won, score, max_streak, correct_count, total_questions, duration_ms)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`, res.PlayerID, res.Mode, res.Seed, bossID, res.Grade, res.Topic,
		res.Won, res.Score, res.MaxStreak, res.CorrectCount, res.TotalQuestions, res.DurationMs)
	if err != nil {
		return 0, fmt.Errorf("insert battle: %w", err)
	}

	xpEarned := res.CorrectCount * 10
	if res.Mode == ModeBoss && res.Won {
		if boss, ok := GetBoss(res.BossID); ok {
			xpEarned = boss.XPReward
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO mm_trophies (player_id, boss_id, wins, best_time_ms)
			VALUES ($1, $2, 1, $3)
			ON CONFLICT (player_id, boss_id) DO UPDATE SET
				wins = mm_trophies.wins + 1,
				best_time_ms = LEAST(mm_trophies.best_time_ms, EXCLUDED.best_time_ms),
				last_defeated_at = NOW()
		`, res.PlayerID, res.BossID, res.DurationMs)
		if err != nil {
			return 0, fmt.Errorf("upsert trophy: %w", err)
		}
	}

	// Upsert player progress and XP.
	_, err = tx.ExecContext(ctx, `
		INSERT INTO mm_player_progress (player_id, total_xp)
		VALUES ($1, $2)
		ON CONFLICT (player_id) DO UPDATE SET
			total_xp = mm_player_progress.total_xp + EXCLUDED.total_xp,
			updated_at = NOW()
	`, res.PlayerID, xpEarned)
	if err != nil {
		return 0, fmt.Errorf("upsert progress: %w", err)
	}

	// Update daily challenge streak if this was a Daily run.
	if res.Mode == ModeDaily && res.Won {
		today := time.Now().UTC().Format("2006-01-02")
		_, err = tx.ExecContext(ctx, `
			UPDATE mm_player_progress
			SET
				current_streak = CASE
					WHEN last_daily_date = $2::date THEN current_streak
					WHEN last_daily_date = ($2::date - INTERVAL '1 day')::date THEN current_streak + 1
					ELSE 1
				END,
				best_streak = GREATEST(best_streak, CASE
					WHEN last_daily_date = $2::date THEN current_streak
					WHEN last_daily_date = ($2::date - INTERVAL '1 day')::date THEN current_streak + 1
					ELSE 1
				END),
				last_daily_date = $2::date,
				updated_at = NOW()
			WHERE player_id = $1
		`, res.PlayerID, today)
		if err != nil {
			return 0, fmt.Errorf("update daily streak: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return xpEarned, nil
}

func (s *Store) GetPlayerStats(ctx context.Context, playerID string) (*PlayerStats, error) {
	stats := &PlayerStats{
		PlayerID: playerID,
		Trophies: []Trophy{},
	}

	err := s.db.QueryRowContext(ctx, `
		SELECT total_xp, current_streak, best_streak
		FROM mm_player_progress
		WHERE player_id = $1
	`, playerID).Scan(&stats.TotalXP, &stats.DailyStreak, &stats.BestDaily)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	stats.Rank = rankForXP(stats.TotalXP)

	rows, err := s.db.QueryContext(ctx, `
		SELECT boss_id, wins, best_time_ms, first_defeated_at
		FROM mm_trophies
		WHERE player_id = $1
		ORDER BY first_defeated_at ASC
	`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var t Trophy
		if err := rows.Scan(&t.BossID, &t.Wins, &t.BestTimeMs, &t.FirstDefeatedAt); err != nil {
			return nil, err
		}
		stats.Trophies = append(stats.Trophies, t)
	}
	return stats, rows.Err()
}

func (s *Store) GetDuelLeaderboard(ctx context.Context, seed string) ([]DuelEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.player_id, COALESCE(p.name, b.player_id), b.won, b.score, b.correct_count, b.total_questions, b.max_streak, b.duration_ms, b.completed_at
		FROM mm_battles b
		LEFT JOIN profiles p ON p.id::text = b.player_id
		WHERE b.mode = 'duel' AND b.seed = $1
		ORDER BY b.won DESC, b.correct_count DESC, b.duration_ms ASC
		LIMIT 20
	`, seed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []DuelEntry{}
	for rows.Next() {
		var e DuelEntry
		if err := rows.Scan(&e.PlayerID, &e.PlayerName, &e.Won, &e.Score, &e.CorrectCount, &e.TotalQuestions, &e.MaxStreak, &e.DurationMs, &e.CompletedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func rankForXP(xp int) string {
	switch {
	case xp >= 5000:
		return "Chaos Slayer"
	case xp >= 2500:
		return "Dragon Tamer"
	case xp >= 1000:
		return "Citadel Knight"
	case xp >= 300:
		return "Woodland Scout"
	default:
		return "Math Apprentice"
	}
}
