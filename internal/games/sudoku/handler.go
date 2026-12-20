package sudoku

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gkarthiks/self-hosted-games/internal/platform/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const HintCooldown = 30 * time.Second

type SessionDTO struct {
	ID                  uuid.UUID       `json:"id"`
	GridSize            GridSize        `json:"grid_size"`
	Difficulty          Difficulty      `json:"difficulty"`
	InitialGrid         []int           `json:"initial_grid"`
	CurrentGrid         []int           `json:"current_grid"`
	SolutionGrid        []int           `json:"solution_grid"`
	Notes               json.RawMessage `json:"notes"`
	ElapsedSeconds      int             `json:"elapsed_seconds"`
	HintsUsed           int             `json:"hints_used"`
	HintCooldownSeconds int             `json:"hint_cooldown_seconds"`
	MistakesCount       int             `json:"mistakes_count"`
	Status              string          `json:"status"`
	CompletedAt         *time.Time      `json:"completed_at,omitempty"`
}

type LeaderboardEntry struct {
	ProfileID      uuid.UUID `json:"profile_id"`
	ProfileName    string    `json:"profile_name"`
	AvatarColor    string    `json:"avatar_color"`
	GridSize       GridSize  `json:"grid_size"`
	Difficulty     string    `json:"difficulty"`
	ElapsedSeconds int       `json:"elapsed_seconds"`
	HintsUsed      int       `json:"hints_used"`
	MistakesCount  int       `json:"mistakes_count"`
	CompletedAt    time.Time `json:"completed_at"`
}

type Handler struct {
	pool          *pgxpool.Pool
	auth          *auth.Manager
	n8nWebhookURL string
}

func NewHandler(pool *pgxpool.Pool, authMgr *auth.Manager, n8nWebhookURL string) *Handler {
	return &Handler{
		pool:          pool,
		auth:          authMgr,
		n8nWebhookURL: n8nWebhookURL,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	req := h.auth.RequireAuth
	mux.Handle("POST /api/sudoku/games", req(http.HandlerFunc(h.StartGame)))
	mux.Handle("GET /api/sudoku/games/active", req(http.HandlerFunc(h.GetActiveGame)))
	mux.Handle("PATCH /api/sudoku/games/{id}", req(http.HandlerFunc(h.SaveProgress)))
	mux.Handle("POST /api/sudoku/games/{id}/hint", req(http.HandlerFunc(h.RequestHint)))
	mux.Handle("GET /api/sudoku/stats", req(http.HandlerFunc(h.GetMyStats)))
	mux.HandleFunc("GET /api/sudoku/leaderboard", h.GetLeaderboard)
}

func (h *Handler) StartGame(w http.ResponseWriter, r *http.Request) {
	profileID, _ := auth.ProfileID(r.Context())

	var req struct {
		GridSize   GridSize   `json:"grid_size"`
		Difficulty Difficulty `json:"difficulty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	// Generate a puzzle this user has never played before.
	puzzle, err := GenerateUnique(req.GridSize, req.Difficulty, func(hash string) (bool, error) {
		var seen bool
		err := h.pool.QueryRow(r.Context(), `
			SELECT EXISTS(
				SELECT 1
				FROM sudoku_sessions s
				JOIN sudoku_puzzles p ON p.id = s.puzzle_id
				WHERE s.profile_id = $1 AND p.board_hash = $2
			)
		`, profileID, hash).Scan(&seen)
		return seen, err
	}, 20)
	if err != nil {
		status := http.StatusBadRequest
		if !errors.Is(err, ErrInvalidConfig) {
			status = http.StatusInternalServerError
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	defer tx.Rollback(r.Context())

	// Mark any previous in_progress session for this user as abandoned.
	_, _ = tx.Exec(r.Context(), `
		UPDATE sudoku_sessions SET status = 'abandoned', updated_at = NOW()
		WHERE profile_id = $1 AND status = 'in_progress'
	`, profileID)

	var puzzleID uuid.UUID
	err = tx.QueryRow(r.Context(), `
		INSERT INTO sudoku_puzzles (grid_size, difficulty, board_hash, initial_grid, solution_grid)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (board_hash) DO UPDATE SET board_hash = EXCLUDED.board_hash
		RETURNING id
	`, int16(puzzle.Size), string(puzzle.Difficulty), puzzle.BoardHash, toInt16Slice(puzzle.Initial), toInt16Slice(puzzle.Solution)).Scan(&puzzleID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to store puzzle"})
		return
	}

	var sessionID uuid.UUID
	err = tx.QueryRow(r.Context(), `
		INSERT INTO sudoku_sessions (profile_id, puzzle_id, current_grid)
		VALUES ($1, $2, $3)
		RETURNING id
	`, profileID, puzzleID, toInt16Slice(puzzle.Initial)).Scan(&sessionID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create session"})
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "commit failed"})
		return
	}

	writeJSON(w, http.StatusCreated, SessionDTO{
		ID:             sessionID,
		GridSize:       puzzle.Size,
		Difficulty:     puzzle.Difficulty,
		InitialGrid:    puzzle.Initial,
		CurrentGrid:    puzzle.Initial,
		SolutionGrid:   puzzle.Solution,
		Notes:          json.RawMessage(`{}`),
		ElapsedSeconds: 0,
		Status:         "in_progress",
	})
}

func (h *Handler) GetActiveGame(w http.ResponseWriter, r *http.Request) {
	profileID, _ := auth.ProfileID(r.Context())

	var dto SessionDTO
	var gridSize int16
	var initGrid, currGrid, solGrid []int16
	var lastHintAt *time.Time

	err := h.pool.QueryRow(r.Context(), `
		SELECT s.id, p.grid_size, p.difficulty, p.initial_grid, s.current_grid, p.solution_grid,
		       s.notes, s.elapsed_seconds, s.hints_used, s.last_hint_at, s.mistakes_count, s.status, s.completed_at
		FROM sudoku_sessions s
		JOIN sudoku_puzzles p ON p.id = s.puzzle_id
		WHERE s.profile_id = $1 AND s.status = 'in_progress'
		ORDER BY s.updated_at DESC
		LIMIT 1
	`, profileID).Scan(
		&dto.ID, &gridSize, &dto.Difficulty, &initGrid, &currGrid, &solGrid,
		&dto.Notes, &dto.ElapsedSeconds, &dto.HintsUsed, &lastHintAt, &dto.MistakesCount, &dto.Status, &dto.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no active game"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load active game"})
		return
	}

	dto.GridSize = GridSize(gridSize)
	dto.InitialGrid = fromInt16Slice(initGrid)
	dto.CurrentGrid = fromInt16Slice(currGrid)
	dto.SolutionGrid = fromInt16Slice(solGrid)
	dto.HintCooldownSeconds = remainingCooldown(lastHintAt)

	writeJSON(w, http.StatusOK, dto)
}

func (h *Handler) SaveProgress(w http.ResponseWriter, r *http.Request) {
	profileID, _ := auth.ProfileID(r.Context())
	sessionID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid session id"})
		return
	}

	var req struct {
		CurrentGrid    []int           `json:"current_grid"`
		Notes          json.RawMessage `json:"notes"`
		ElapsedSeconds int             `json:"elapsed_seconds"`
		MistakesCount  int             `json:"mistakes_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	if len(req.Notes) == 0 {
		req.Notes = json.RawMessage(`{}`)
	}

	var solGrid []int16
	var gridSize int16
	var diff string
	var currentStatus string
	err = h.pool.QueryRow(r.Context(), `
		SELECT p.solution_grid, p.grid_size, p.difficulty, s.status
		FROM sudoku_sessions s
		JOIN sudoku_puzzles p ON p.id = s.puzzle_id
		WHERE s.id = $1 AND s.profile_id = $2
	`, sessionID, profileID).Scan(&solGrid, &gridSize, &diff, &currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "session not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	if currentStatus == "completed" {
		writeJSON(w, http.StatusOK, map[string]any{"status": "completed"})
		return
	}

	solved := gridsEqual(req.CurrentGrid, fromInt16Slice(solGrid))
	newStatus := "in_progress"
	var completedAt *time.Time
	if solved {
		newStatus = "completed"
		now := time.Now().UTC()
		completedAt = &now
	}

	_, err = h.pool.Exec(r.Context(), `
		UPDATE sudoku_sessions
		SET current_grid = $1,
		    notes = $2,
		    elapsed_seconds = GREATEST(elapsed_seconds, $3),
		    mistakes_count = GREATEST(mistakes_count, $4),
		    status = $5,
		    completed_at = COALESCE(completed_at, $6),
		    updated_at = NOW()
		WHERE id = $7 AND profile_id = $8
	`, toInt16Slice(req.CurrentGrid), req.Notes, req.ElapsedSeconds, req.MistakesCount, newStatus, completedAt, sessionID, profileID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save progress"})
		return
	}

	if solved && h.n8nWebhookURL != "" {
		go h.notifyN8N(profileID, GridSize(gridSize), diff, req.ElapsedSeconds, req.MistakesCount)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":       newStatus,
		"completed_at": completedAt,
	})
}

func (h *Handler) RequestHint(w http.ResponseWriter, r *http.Request) {
	profileID, _ := auth.ProfileID(r.Context())
	sessionID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid session id"})
		return
	}

	var req struct {
		CurrentGrid []int `json:"current_grid"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var gridSize int16
	var currGrid, solGrid []int16
	var lastHintAt *time.Time
	var status string

	err = h.pool.QueryRow(r.Context(), `
		SELECT p.grid_size, s.current_grid, p.solution_grid, s.last_hint_at, s.status
		FROM sudoku_sessions s
		JOIN sudoku_puzzles p ON p.id = s.puzzle_id
		WHERE s.id = $1 AND s.profile_id = $2
	`, sessionID, profileID).Scan(&gridSize, &currGrid, &solGrid, &lastHintAt, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "session not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	if status != "in_progress" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "game is not in progress"})
		return
	}

	if rem := remainingCooldown(lastHintAt); rem > 0 {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"error":                 "hint is cooling down",
			"hint_cooldown_seconds": rem,
		})
		return
	}

	board := fromInt16Slice(currGrid)
	if len(req.CurrentGrid) == len(board) {
		board = req.CurrentGrid
	}

	hint, err := GetHint(board, fromInt16Slice(solGrid), GridSize(gridSize))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	board[hint.Index] = hint.Value
	_, err = h.pool.Exec(r.Context(), `
		UPDATE sudoku_sessions
		SET current_grid = $1,
		    hints_used = hints_used + 1,
		    last_hint_at = NOW(),
		    updated_at = NOW()
		WHERE id = $2 AND profile_id = $3
	`, toInt16Slice(board), sessionID, profileID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to record hint"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"hint":                  hint,
		"hint_cooldown_seconds": int(HintCooldown.Seconds()),
	})
}

func (h *Handler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	gridSize, _ := strconv.Atoi(r.URL.Query().Get("grid_size"))
	if gridSize != 4 && gridSize != 6 && gridSize != 9 {
		gridSize = 9
	}
	diff := r.URL.Query().Get("difficulty")
	if diff == "" {
		diff = "medium"
	}

	rows, err := h.pool.Query(r.Context(), `
		SELECT pr.id, pr.name, pr.avatar_color, p.grid_size, p.difficulty,
		       s.elapsed_seconds, s.hints_used, s.mistakes_count, s.completed_at
		FROM sudoku_sessions s
		JOIN sudoku_puzzles p ON p.id = s.puzzle_id
		JOIN profiles pr ON pr.id = s.profile_id
		WHERE s.status = 'completed'
		  AND p.grid_size = $1
		  AND p.difficulty = $2
		ORDER BY s.elapsed_seconds ASC, s.hints_used ASC, s.completed_at ASC
		LIMIT 25
	`, int16(gridSize), diff)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load leaderboard"})
		return
	}
	defer rows.Close()

	entries := make([]LeaderboardEntry, 0)
	for rows.Next() {
		var e LeaderboardEntry
		var gs int16
		if err := rows.Scan(&e.ProfileID, &e.ProfileName, &e.AvatarColor, &gs, &e.Difficulty, &e.ElapsedSeconds, &e.HintsUsed, &e.MistakesCount, &e.CompletedAt); err != nil {
			continue
		}
		e.GridSize = GridSize(gs)
		entries = append(entries, e)
	}
	writeJSON(w, http.StatusOK, entries)
}

func (h *Handler) GetMyStats(w http.ResponseWriter, r *http.Request) {
	profileID, _ := auth.ProfileID(r.Context())

	rows, err := h.pool.Query(r.Context(), `
		SELECT p.grid_size, p.difficulty,
		       COUNT(*) AS completed_count,
		       MIN(s.elapsed_seconds) AS best_seconds,
		       ROUND(AVG(s.elapsed_seconds))::INT AS avg_seconds
		FROM sudoku_sessions s
		JOIN sudoku_puzzles p ON p.id = s.puzzle_id
		WHERE s.profile_id = $1 AND s.status = 'completed'
		GROUP BY p.grid_size, p.difficulty
		ORDER BY p.grid_size ASC, p.difficulty ASC
	`, profileID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load stats"})
		return
	}
	defer rows.Close()

	type statRow struct {
		GridSize       GridSize `json:"grid_size"`
		Difficulty     string   `json:"difficulty"`
		CompletedCount int      `json:"completed_count"`
		BestSeconds    int      `json:"best_seconds"`
		AvgSeconds     int      `json:"avg_seconds"`
	}
	out := make([]statRow, 0)
	for rows.Next() {
		var s statRow
		var gs int16
		if err := rows.Scan(&gs, &s.Difficulty, &s.CompletedCount, &s.BestSeconds, &s.AvgSeconds); err != nil {
			continue
		}
		s.GridSize = GridSize(gs)
		out = append(out, s)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) notifyN8N(profileID uuid.UUID, size GridSize, diff string, elapsed, mistakes int) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	payload, _ := json.Marshal(map[string]any{
		"event":           "sudoku_completed",
		"profile_id":      profileID.String(),
		"grid_size":       size,
		"difficulty":      diff,
		"elapsed_seconds": elapsed,
		"mistakes_count":  mistakes,
		"completed_at":    time.Now().UTC(),
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.n8nWebhookURL, bytes.NewReader(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}

func remainingCooldown(lastHintAt *time.Time) int {
	if lastHintAt == nil {
		return 0
	}
	rem := HintCooldown - time.Since(*lastHintAt)
	if rem <= 0 {
		return 0
	}
	return int(rem.Seconds()) + 1
}

func toInt16Slice(in []int) []int16 {
	out := make([]int16, len(in))
	for i, v := range in {
		out[i] = int16(v)
	}
	return out
}

func fromInt16Slice(in []int16) []int {
	out := make([]int, len(in))
	for i, v := range in {
		out[i] = int(v)
	}
	return out
}

func gridsEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

