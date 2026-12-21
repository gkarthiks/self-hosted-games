package mathmonster

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

// RegisterRoutes mounts all Math Monster endpoints onto an existing http.ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/mathmonster/realms", h.handleListRealms)
	mux.HandleFunc("POST /api/mathmonster/battles/boss", h.handleStartBoss)
	mux.HandleFunc("POST /api/mathmonster/battles/arena", h.handleStartArena)
	mux.HandleFunc("GET /api/mathmonster/battles/daily", h.handleDailyBattle)
	mux.HandleFunc("POST /api/mathmonster/battles/complete", h.handleCompleteBattle)
	mux.HandleFunc("GET /api/mathmonster/duels/{seed}", h.handleDuelLeaderboard)
	mux.HandleFunc("GET /api/mathmonster/players/{playerId}/stats", h.handlePlayerStats)
}

func (h *Handler) handleListRealms(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"realms": ListRealms(),
		"bosses": ListBosses(),
	})
}

func (h *Handler) handleStartBoss(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BossID string `json:"bossId"`
		Seed   string `json:"seed,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	battle, err := NewBossBattle(req.BossID, req.Seed)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, battle)
}

func (h *Handler) handleStartArena(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode  BattleMode `json:"mode"` // "arena" or "duel"
		Grade int        `json:"grade"`
		Topic Topic      `json:"topic"`
		Count int        `json:"count"`
		Seed  string     `json:"seed,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Mode != ModeDuel {
		req.Mode = ModeArena
	}
	if req.Count == 0 {
		req.Count = 12
	}

	battle, err := NewArenaBattle(req.Mode, req.Grade, req.Topic, req.Count, strings.ToUpper(strings.TrimSpace(req.Seed)))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, battle)
}

func (h *Handler) handleDailyBattle(w http.ResponseWriter, r *http.Request) {
	grade, err := strconv.Atoi(r.URL.Query().Get("grade"))
	if err != nil || grade < 1 || grade > 8 {
		grade = 3
	}

	battle, err := NewDailyBattle(grade, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, battle)
}

func (h *Handler) handleCompleteBattle(w http.ResponseWriter, r *http.Request) {
	var res BattleResult
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if res.PlayerID == "" {
		writeError(w, http.StatusBadRequest, "playerId is required")
		return
	}

	xpEarned, err := h.store.RecordBattle(r.Context(), res)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save battle")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"saved":    true,
		"xpEarned": xpEarned,
	})
}

func (h *Handler) handleDuelLeaderboard(w http.ResponseWriter, r *http.Request) {
	seed := strings.ToUpper(strings.TrimSpace(r.PathValue("seed")))
	entries, err := h.store.GetDuelLeaderboard(r.Context(), seed)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load duel leaderboard")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"seed":    seed,
		"entries": entries,
	})
}

func (h *Handler) handlePlayerStats(w http.ResponseWriter, r *http.Request) {
	playerID := r.PathValue("playerId")
	stats, err := h.store.GetPlayerStats(r.Context(), playerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load player stats")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
