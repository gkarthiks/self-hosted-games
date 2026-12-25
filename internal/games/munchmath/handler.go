package munchmath

import (
	"encoding/json"
	"net/http"
	"strconv"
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

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	req := h.auth.RequireAuth
	mux.HandleFunc("GET /api/munchmath/worlds", h.handleListWorlds)
	mux.Handle("GET /api/munchmath/worlds/{worldId}/levels/{levelNum}", req(http.HandlerFunc(h.handleGetLevel)))
	mux.Handle("GET /api/munchmath/daily", req(http.HandlerFunc(h.handleDailyLevel)))
	mux.Handle("POST /api/munchmath/levels/complete", req(http.HandlerFunc(h.handleCompleteLevel)))
	mux.Handle("GET /api/munchmath/stats", req(http.HandlerFunc(h.handleMyStats)))
	mux.Handle("GET /api/munchmath/players/{playerId}/stats", req(http.HandlerFunc(h.handlePlayerStats)))
}

func (h *Handler) handleListWorlds(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"worlds": ListWorlds(),
	})
}

func (h *Handler) handleGetLevel(w http.ResponseWriter, r *http.Request) {
	worldID := WorldID(r.PathValue("worldId"))
	levelNum, err := strconv.Atoi(r.PathValue("levelNum"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid level number")
		return
	}
	seed := r.URL.Query().Get("seed")

	lvl, err := GenerateLevel(worldID, levelNum, seed)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lvl)
}

func (h *Handler) handleDailyLevel(w http.ResponseWriter, r *http.Request) {
	lvl, err := GenerateDailyLevel(time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate daily level")
		return
	}
	writeJSON(w, http.StatusOK, lvl)
}

func (h *Handler) handleCompleteLevel(w http.ResponseWriter, r *http.Request) {
	profileID, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}

	var req LevelCompleteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.PlayerID = profileID.String()

	stars, xpEarned, err := h.store.RecordClear(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save level clear")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"saved":    true,
		"stars":    stars,
		"xpEarned": xpEarned,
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
