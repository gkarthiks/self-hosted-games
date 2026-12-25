package splashquest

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

func (s *Store) RecordSession(ctx context.Context, req CompleteReq) (stars, coins, xp int, err error) {
	if req.TotalQuestions <= 0 {
		req.TotalQuestions = 1
	}
	if req.CorrectCount < 0 {
		req.CorrectCount = 0
	}
	if req.CorrectCount > req.TotalQuestions {
		req.CorrectCount = req.TotalQuestions
	}
	pct := (req.CorrectCount * 100) / req.TotalQuestions
	switch {
	case pct >= 90:
		stars = 3
	case pct >= 70:
		stars = 2
	case pct >= 40:
		stars = 1
	default:
		stars = 0
	}
	coins = req.CorrectCount*5 + stars*10
	xp = req.CorrectCount*12 + stars*15

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, 0, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sq_sessions (player_id, grade, subject, mode, correct_count, total_questions, stars, coins_earned, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, req.PlayerID, string(req.Grade), string(req.Subject), string(req.Mode), req.CorrectCount, req.TotalQuestions, stars, coins, req.DurationMs)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("insert session: %w", err)
	}

	today := time.Now().UTC().Format("2006-01-02")
	_, err = tx.ExecContext(ctx, `
		INSERT INTO sq_progress (player_id, coins, total_stars, total_xp, streak_days, last_play_date)
		VALUES ($1, $2, $3, $4, 1, $5::date)
		ON CONFLICT (player_id) DO UPDATE SET
			coins = sq_progress.coins + EXCLUDED.coins,
			total_stars = sq_progress.total_stars + EXCLUDED.total_stars,
			total_xp = sq_progress.total_xp + EXCLUDED.total_xp,
			streak_days = CASE
				WHEN sq_progress.last_play_date = $5::date THEN sq_progress.streak_days
				WHEN sq_progress.last_play_date = ($5::date - INTERVAL '1 day')::date THEN sq_progress.streak_days + 1
				ELSE 1
			END,
			last_play_date = $5::date,
			updated_at = NOW()
	`, req.PlayerID, coins, stars, xp, today)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("upsert progress: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sq_critters (player_id, critter_id) VALUES ($1, 'otter')
		ON CONFLICT DO NOTHING
	`, req.PlayerID)
	if err != nil {
		return 0, 0, 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, 0, err
	}
	return stars, coins, xp, nil
}

func (s *Store) UnlockOrSelectCritter(ctx context.Context, playerID, critterID string) (int, error) {
	c, ok := GetCritter(critterID)
	if !ok {
		return 0, fmt.Errorf("unknown critter")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO sq_progress (player_id) VALUES ($1) ON CONFLICT DO NOTHING
	`, playerID)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO sq_critters (player_id, critter_id) VALUES ($1, 'otter') ON CONFLICT DO NOTHING
	`, playerID)

	var owned bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM sq_critters WHERE player_id = $1 AND critter_id = $2)
	`, playerID, critterID).Scan(&owned); err != nil {
		return 0, err
	}

	var coins int
	if err := tx.QueryRowContext(ctx, `
		SELECT coins FROM sq_progress WHERE player_id = $1 FOR UPDATE
	`, playerID).Scan(&coins); err != nil {
		return 0, err
	}

	if !owned {
		if coins < c.Cost {
			return coins, fmt.Errorf("need %d coins", c.Cost)
		}
		coins -= c.Cost
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sq_critters (player_id, critter_id) VALUES ($1, $2)
		`, playerID, critterID); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE sq_progress SET coins = $2, active_critter = $3, updated_at = NOW() WHERE player_id = $1
		`, playerID, coins, critterID); err != nil {
			return 0, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sq_progress SET active_critter = $2, updated_at = NOW() WHERE player_id = $1
		`, playerID, critterID); err != nil {
			return 0, err
		}
	}

	return coins, tx.Commit()
}

func (s *Store) GetStats(ctx context.Context, playerID string) (*PlayerStats, error) {
	st := &PlayerStats{
		PlayerID:         playerID,
		ActiveCritter:    "otter",
		UnlockedCritters: []string{"otter"},
		Mastery:          []GradeMastery{},
	}

	err := s.db.QueryRowContext(ctx, `
		SELECT coins, total_stars, total_xp, streak_days, active_critter
		FROM sq_progress WHERE player_id = $1
	`, playerID).Scan(&st.Coins, &st.TotalStars, &st.TotalXP, &st.StreakDays, &st.ActiveCritter)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	st.Rank = rankForXP(st.TotalXP)

	rows, err := s.db.QueryContext(ctx, `
		SELECT critter_id FROM sq_critters WHERE player_id = $1 ORDER BY unlocked_at ASC
	`, playerID)
	if err == nil {
		unlocked := []string{}
		for rows.Next() {
			var cid string
			if err := rows.Scan(&cid); err == nil {
				unlocked = append(unlocked, cid)
			}
		}
		rows.Close()
		if len(unlocked) > 0 {
			st.UnlockedCritters = unlocked
		}
	}

	mrows, err := s.db.QueryContext(ctx, `
		SELECT grade, subject, COUNT(*), SUM(stars), MAX((correct_count * 100) / GREATEST(total_questions, 1))
		FROM sq_sessions
		WHERE player_id = $1
		GROUP BY grade, subject
	`, playerID)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()

	for mrows.Next() {
		var m GradeMastery
		if err := mrows.Scan(&m.Grade, &m.Subject, &m.Plays, &m.Stars, &m.BestPct); err != nil {
			return nil, err
		}
		st.Mastery = append(st.Mastery, m)
	}
	return st, mrows.Err()
}

func rankForXP(xp int) string {
	switch {
	case xp >= 2000:
		return "Coral Captain"
	case xp >= 1000:
		return "Reef Champion"
	case xp >= 450:
		return "Wave Rider"
	case xp >= 150:
		return "Lagoon Explorer"
	default:
		return "Puddle Paddler"
	}
}
