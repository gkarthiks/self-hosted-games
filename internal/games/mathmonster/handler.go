package mathmonster

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gkarthiks/self-hosted-games/internal/platform/auth"
)

type Handler struct {
	store *Store
	auth  *auth.Manager
}

func NewHandler(store *Store, authMgr *auth.Manager) *Handler {
	return &Handler{store: store, auth: authMgr}
}

// RegisterRoutes mounts all Math Monster endpoints onto an existing http.ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	req := h.auth.RequireAuth
	mux.HandleFunc("GET /api/mathmonster/realms", h.handleListRealms)
	mux.Handle("POST /api/mathmonster/battles/boss", req(http.HandlerFunc(h.handleStartBoss)))
	mux.Handle("POST /api/mathmonster/battles/arena", req(http.HandlerFunc(h.handleStartArena)))
	mux.Handle("GET /api/mathmonster/battles/daily", req(http.HandlerFunc(h.handleDailyBattle)))
	mux.Handle("POST /api/mathmonster/battles/complete", req(http.HandlerFunc(h.handleCompleteBattle)))
	mux.HandleFunc("GET /api/mathmonster/duels/{seed}", h.handleDuelLeaderboard)
	mux.Handle("GET /api/mathmonster/stats", req(http.HandlerFunc(h.handleMyStats)))
	mux.Handle("GET /api/mathmonster/players/{playerId}/stats", req(http.HandlerFunc(h.handlePlayerStats)))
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
	profileID, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}

	var res BattleResult
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	res.PlayerID = profileID.String()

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

func (h *Handler) handleMyStats(w http.ResponseWriter, r *http.Request) {
	profileID, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	stats, err := h.store.GetPlayerStats(r.Context(), profileID.String())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load player stats")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *Handler) handlePlayerStats(w http.ResponseWriter, r *http.Request) {
	profileID, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	playerID := r.PathValue("playerId")
	if playerID != profileID.String() {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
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
