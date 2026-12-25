package starsprout

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"
)

//go:embed schema.sql
var schemaSQL string

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, schemaSQL)
	return err
}

func (s *Store) RecordClear(ctx context.Context, playerID string, act Activity) (xpEarned int, err error) {
	xpEarned = 25
	storyInc := 0
	if act.Kind == KindStory {
		storyInc = 1
		xpEarned = 35
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO ss_activity_clears (player_id, activity_id, grade, kind, blooms, last_played_at)
		VALUES ($1, $2, $3, $4, 1, NOW())
		ON CONFLICT (player_id, activity_id) DO UPDATE SET
			blooms = ss_activity_clears.blooms + 1,
			last_played_at = NOW()
	`, playerID, act.ID, string(act.Grade), string(act.Kind))
	if err != nil {
		return 0, fmt.Errorf("upsert clear: %w", err)
	}

	today := time.Now().UTC().Format("2006-01-02")
	_, err = tx.ExecContext(ctx, `
		INSERT INTO ss_progress (player_id, stars_planted, stories_read, total_xp, streak_days, last_play_date)
		VALUES ($1, 1, $2, $3, 1, $4::date)
		ON CONFLICT (player_id) DO UPDATE SET
			stars_planted = ss_progress.stars_planted + 1,
			stories_read = ss_progress.stories_read + EXCLUDED.stories_read,
			total_xp = ss_progress.total_xp + EXCLUDED.total_xp,
			streak_days = CASE
				WHEN ss_progress.last_play_date = $4::date THEN ss_progress.streak_days
				WHEN ss_progress.last_play_date = ($4::date - INTERVAL '1 day')::date THEN ss_progress.streak_days + 1
				ELSE 1
			END,
			last_play_date = $4::date,
			updated_at = NOW()
	`, playerID, storyInc, xpEarned, today)
	if err != nil {
		return 0, fmt.Errorf("upsert progress: %w", err)
	}
	return xpEarned, tx.Commit()
}

func (s *Store) GetStats(ctx context.Context, playerID string) (*PlayerStats, error) {
	st := &PlayerStats{PlayerID: playerID, Clears: []ClearRow{}}
	err := s.db.QueryRowContext(ctx, `
		SELECT stars_planted, stories_read, total_xp, streak_days
		FROM ss_progress WHERE player_id = $1
	`, playerID).Scan(&st.StarsPlanted, &st.StoriesRead, &st.TotalXP, &st.StreakDays)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT activity_id, grade, kind, blooms
		FROM ss_activity_clears WHERE player_id = $1
	`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c ClearRow
		if err := rows.Scan(&c.ActivityID, &c.Grade, &c.Kind, &c.Blooms); err != nil {
			return nil, err
		}
		st.Clears = append(st.Clears, c)
	}
	return st, rows.Err()
}
