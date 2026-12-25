package bookbounce

import (
	"context"
	"database/sql"
	_ "embed"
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

func (s *Store) RecordBookRead(ctx context.Context, playerID string, b Book, quizScore int) (int, error) {
	xp := 30 + quizScore*10
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO bb_book_reads (player_id, book_id, grade, quiz_score, reads, last_read_at)
		VALUES ($1, $2, $3, $4, 1, NOW())
		ON CONFLICT (player_id, book_id) DO UPDATE SET
			quiz_score = GREATEST(bb_book_reads.quiz_score, EXCLUDED.quiz_score),
			reads = bb_book_reads.reads + 1,
			last_read_at = NOW()
	`, playerID, b.ID, string(b.Grade), quizScore)
	if err != nil {
		return 0, err
	}

	today := time.Now().UTC().Format("2006-01-02")
	_, err = tx.ExecContext(ctx, `
		INSERT INTO bb_progress (player_id, books_read, total_xp, streak_days, last_play_date)
		VALUES ($1, 1, $2, 1, $3::date)
		ON CONFLICT (player_id) DO UPDATE SET
			books_read = bb_progress.books_read + 1,
			total_xp = bb_progress.total_xp + EXCLUDED.total_xp,
			streak_days = CASE
				WHEN bb_progress.last_play_date = $3::date THEN bb_progress.streak_days
				WHEN bb_progress.last_play_date = ($3::date - INTERVAL '1 day')::date THEN bb_progress.streak_days + 1
				ELSE 1
			END,
			last_play_date = $3::date,
			updated_at = NOW()
	`, playerID, xp, today)
	if err != nil {
		return 0, err
	}
	return xp, tx.Commit()
}

func (s *Store) RecordArcade(ctx context.Context, playerID string, grade Grade, subject Subject, score, caught, durationMs int) (bool, int, error) {
	xp := 15 + caught*8
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, 0, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO bb_arcade_runs (player_id, grade, subject, score, caught, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, playerID, string(grade), string(subject), score, caught, durationMs)
	if err != nil {
		return false, 0, err
	}

	var prev int
	_ = tx.QueryRowContext(ctx, `SELECT arcade_best FROM bb_progress WHERE player_id = $1`, playerID).Scan(&prev)
	isBest := score > prev

	today := time.Now().UTC().Format("2006-01-02")
	_, err = tx.ExecContext(ctx, `
		INSERT INTO bb_progress (player_id, arcade_best, total_xp, streak_days, last_play_date)
		VALUES ($1, $2, $3, 1, $4::date)
		ON CONFLICT (player_id) DO UPDATE SET
			arcade_best = GREATEST(bb_progress.arcade_best, EXCLUDED.arcade_best),
			total_xp = bb_progress.total_xp + EXCLUDED.total_xp,
			streak_days = CASE
				WHEN bb_progress.last_play_date = $4::date THEN bb_progress.streak_days
				WHEN bb_progress.last_play_date = ($4::date - INTERVAL '1 day')::date THEN bb_progress.streak_days + 1
				ELSE 1
			END,
			last_play_date = $4::date,
			updated_at = NOW()
	`, playerID, score, xp, today)
	if err != nil {
		return false, 0, err
	}
	return isBest, xp, tx.Commit()
}

func (s *Store) GetStats(ctx context.Context, playerID string) (*PlayerStats, error) {
	st := &PlayerStats{PlayerID: playerID, BookReads: []BookReadRow{}}
	err := s.db.QueryRowContext(ctx, `
		SELECT books_read, arcade_best, total_xp, streak_days
		FROM bb_progress WHERE player_id = $1
	`, playerID).Scan(&st.BooksRead, &st.ArcadeBest, &st.TotalXP, &st.StreakDays)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT book_id, grade, quiz_score, reads FROM bb_book_reads WHERE player_id = $1
	`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r BookReadRow
		if err := rows.Scan(&r.BookID, &r.Grade, &r.QuizScore, &r.Reads); err != nil {
			return nil, err
		}
		st.BookReads = append(st.BookReads, r)
	}
	return st, rows.Err()
}
