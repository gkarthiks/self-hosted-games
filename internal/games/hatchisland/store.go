package hatchisland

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

func (s *Store) CompleteLesson(ctx context.Context, playerID string, l Lesson, stars int) (eggs, xp int, err error) {
	if stars < 1 {
		stars = 1
	}
	if stars > 3 {
		stars = 3
	}
	eggs = l.EggsReward
	xp = stars * 20

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO hi_lessons (player_id, lesson_id, grade, stars, clears, last_cleared_at)
		VALUES ($1, $2, $3, $4, 1, NOW())
		ON CONFLICT (player_id, lesson_id) DO UPDATE SET
			stars = GREATEST(hi_lessons.stars, EXCLUDED.stars),
			clears = hi_lessons.clears + 1,
			last_cleared_at = NOW()
	`, playerID, l.ID, string(l.Grade), stars)
	if err != nil {
		return 0, 0, err
	}

	today := time.Now().UTC().Format("2006-01-02")
	_, err = tx.ExecContext(ctx, `
		INSERT INTO hi_progress (player_id, golden_eggs, total_stars, total_xp, streak_days, last_play_date)
		VALUES ($1, $2, $3, $4, 1, $5::date)
		ON CONFLICT (player_id) DO UPDATE SET
			golden_eggs = hi_progress.golden_eggs + EXCLUDED.golden_eggs,
			total_stars = hi_progress.total_stars + EXCLUDED.total_stars,
			total_xp = hi_progress.total_xp + EXCLUDED.total_xp,
			streak_days = CASE
				WHEN hi_progress.last_play_date = $5::date THEN hi_progress.streak_days
				WHEN hi_progress.last_play_date = ($5::date - INTERVAL '1 day')::date THEN hi_progress.streak_days + 1
				ELSE 1
			END,
			last_play_date = $5::date,
			updated_at = NOW()
	`, playerID, eggs, stars, xp, today)
	if err != nil {
		return 0, 0, err
	}
	return eggs, xp, tx.Commit()
}

func (s *Store) HatchPet(ctx context.Context, playerID, petID string) (int, error) {
	pet, ok := GetPet(petID)
	if !ok {
		return 0, fmt.Errorf("unknown pet")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, _ = tx.ExecContext(ctx, `INSERT INTO hi_progress (player_id) VALUES ($1) ON CONFLICT DO NOTHING`, playerID)
	var owned bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM hi_pets WHERE player_id = $1 AND pet_id = $2)`, playerID, petID).Scan(&owned); err != nil {
		return 0, err
	}
	var eggs int
	if err := tx.QueryRowContext(ctx, `SELECT golden_eggs FROM hi_progress WHERE player_id = $1 FOR UPDATE`, playerID).Scan(&eggs); err != nil {
		return 0, err
	}
	if owned {
		return eggs, tx.Commit()
	}
	if eggs < pet.Cost {
		return eggs, fmt.Errorf("need %d golden eggs", pet.Cost)
	}
	eggs -= pet.Cost
	if _, err := tx.ExecContext(ctx, `INSERT INTO hi_pets (player_id, pet_id) VALUES ($1, $2)`, playerID, petID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE hi_progress SET golden_eggs = $2, updated_at = NOW() WHERE player_id = $1`, playerID, eggs); err != nil {
		return 0, err
	}
	return eggs, tx.Commit()
}

func (s *Store) BuyCabinItem(ctx context.Context, playerID, itemID string) (int, error) {
	item, ok := GetCabinItem(itemID)
	if !ok {
		return 0, fmt.Errorf("unknown cabin item")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, _ = tx.ExecContext(ctx, `INSERT INTO hi_progress (player_id) VALUES ($1) ON CONFLICT DO NOTHING`, playerID)
	var owned bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM hi_cabin WHERE player_id = $1 AND item_id = $2)`, playerID, itemID).Scan(&owned); err != nil {
		return 0, err
	}
	var eggs int
	if err := tx.QueryRowContext(ctx, `SELECT golden_eggs FROM hi_progress WHERE player_id = $1 FOR UPDATE`, playerID).Scan(&eggs); err != nil {
		return 0, err
	}
	if owned {
		return eggs, tx.Commit()
	}
	if eggs < item.Cost {
		return eggs, fmt.Errorf("need %d golden eggs", item.Cost)
	}
	eggs -= item.Cost
	if _, err := tx.ExecContext(ctx, `INSERT INTO hi_cabin (player_id, item_id, placed) VALUES ($1, $2, TRUE)`, playerID, itemID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE hi_progress SET golden_eggs = $2, updated_at = NOW() WHERE player_id = $1`, playerID, eggs); err != nil {
		return 0, err
	}
	return eggs, tx.Commit()
}

func (s *Store) GetStats(ctx context.Context, playerID string) (*PlayerStats, error) {
	st := &PlayerStats{PlayerID: playerID, GoldenEggs: 1, Clears: []LessonClear{}, Pets: []string{}, CabinItems: []string{}}
	err := s.db.QueryRowContext(ctx, `
		SELECT golden_eggs, total_stars, total_xp, streak_days FROM hi_progress WHERE player_id = $1
	`, playerID).Scan(&st.GoldenEggs, &st.TotalStars, &st.TotalXP, &st.StreakDays)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	lrows, err := s.db.QueryContext(ctx, `SELECT lesson_id, grade, stars, clears FROM hi_lessons WHERE player_id = $1`, playerID)
	if err == nil {
		for lrows.Next() {
			var c LessonClear
			if err := lrows.Scan(&c.LessonID, &c.Grade, &c.Stars, &c.Clears); err == nil {
				st.Clears = append(st.Clears, c)
			}
		}
		lrows.Close()
	}

	prows, err := s.db.QueryContext(ctx, `SELECT pet_id FROM hi_pets WHERE player_id = $1 ORDER BY hatched_at ASC`, playerID)
	if err == nil {
		for prows.Next() {
			var p string
			if err := prows.Scan(&p); err == nil {
				st.Pets = append(st.Pets, p)
			}
		}
		prows.Close()
	}

	crows, err := s.db.QueryContext(ctx, `SELECT item_id FROM hi_cabin WHERE player_id = $1 AND placed = TRUE`, playerID)
	if err == nil {
		for crows.Next() {
			var ci string
			if err := crows.Scan(&ci); err == nil {
				st.CabinItems = append(st.CabinItems, ci)
			}
		}
		crows.Close()
	}

	return st, nil
}
