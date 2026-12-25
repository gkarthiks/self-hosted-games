package gradearcade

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

func (s *Store) RecordRun(ctx context.Context, req CompleteReq) (isNewBest bool, xpEarned int, err error) {
	if req.Score < 0 {
		req.Score = 0
	}
	xpEarned = 15 + req.Score/10
	if xpEarned > 120 {
		xpEarned = 120
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, 0, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO ga_runs (player_id, grade, cabinet, score, duration_ms)
		VALUES ($1, $2, $3, $4, $5)
	`, req.PlayerID, string(req.Grade), string(req.Cabinet), req.Score, req.DurationMs)
	if err != nil {
		return false, 0, fmt.Errorf("insert run: %w", err)
	}

	var prevBest int
	err = tx.QueryRowContext(ctx, `
		SELECT best_score FROM ga_highscores WHERE player_id = $1 AND grade = $2 AND cabinet = $3
	`, req.PlayerID, string(req.Grade), string(req.Cabinet)).Scan(&prevBest)
	if err == sql.ErrNoRows || req.Score > prevBest {
		isNewBest = true
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO ga_highscores (player_id, grade, cabinet, best_score, plays, updated_at)
		VALUES ($1, $2, $3, $4, 1, NOW())
		ON CONFLICT (player_id, grade, cabinet) DO UPDATE SET
			best_score = GREATEST(ga_highscores.best_score, EXCLUDED.best_score),
			plays = ga_highscores.plays + 1,
			updated_at = NOW()
	`, req.PlayerID, string(req.Grade), string(req.Cabinet), req.Score)
	if err != nil {
		return false, 0, fmt.Errorf("upsert highscore: %w", err)
	}

	today := time.Now().UTC().Format("2006-01-02")
	_, err = tx.ExecContext(ctx, `
		INSERT INTO ga_progress (player_id, total_score, total_plays, total_xp, streak_days, last_play_date)
		VALUES ($1, $2, 1, $3, 1, $4::date)
		ON CONFLICT (player_id) DO UPDATE SET
			total_score = ga_progress.total_score + EXCLUDED.total_score,
			total_plays = ga_progress.total_plays + 1,
			total_xp = ga_progress.total_xp + EXCLUDED.total_xp,
			streak_days = CASE
				WHEN ga_progress.last_play_date = $4::date THEN ga_progress.streak_days
				WHEN ga_progress.last_play_date = ($4::date - INTERVAL '1 day')::date THEN ga_progress.streak_days + 1
				ELSE 1
			END,
			last_play_date = $4::date,
			updated_at = NOW()
	`, req.PlayerID, req.Score, xpEarned, today)
	if err != nil {
		return false, 0, fmt.Errorf("upsert progress: %w", err)
	}

	return isNewBest, xpEarned, tx.Commit()
}

func (s *Store) GetStats(ctx context.Context, playerID string) (*PlayerStats, error) {
	st := &PlayerStats{PlayerID: playerID, HighScores: []HighScoreRow{}}
	err := s.db.QueryRowContext(ctx, `
		SELECT total_score, total_plays, total_xp, streak_days
		FROM ga_progress WHERE player_id = $1
	`, playerID).Scan(&st.TotalScore, &st.TotalPlays, &st.TotalXP, &st.StreakDays)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT grade, cabinet, best_score, plays
		FROM ga_highscores WHERE player_id = $1 ORDER BY grade, cabinet
	`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var h HighScoreRow
		if err := rows.Scan(&h.Grade, &h.Cabinet, &h.BestScore, &h.Plays); err != nil {
			return nil, err
		}
		st.HighScores = append(st.HighScores, h)
	}
	return st, rows.Err()
}

func (s *Store) GetLeaderboard(ctx context.Context, grade Grade, cab Cabinet) ([]LeaderboardEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT h.player_id, COALESCE(p.name, h.player_id), h.best_score, h.plays
		FROM ga_highscores h
		LEFT JOIN profiles p ON p.id::text = h.player_id
		WHERE h.grade = $1 AND h.cabinet = $2
		ORDER BY h.best_score DESC
		LIMIT 15
	`, string(grade), string(cab))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LeaderboardEntry{}
	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(&e.PlayerID, &e.PlayerName, &e.BestScore, &e.Plays); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
