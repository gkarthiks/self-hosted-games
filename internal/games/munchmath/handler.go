package munchmath

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/munchmath/worlds", h.handleListWorlds)
	mux.HandleFunc("GET /api/munchmath/worlds/{worldId}/levels/{levelNum}", h.handleGetLevel)
	mux.HandleFunc("GET /api/munchmath/daily", h.handleDailyLevel)
	mux.HandleFunc("POST /api/munchmath/levels/complete", h.handleCompleteLevel)
	mux.HandleFunc("GET /api/munchmath/players/{playerId}/stats", h.handlePlayerStats)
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
	var req LevelCompleteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.PlayerID == "" {
		writeError(w, http.StatusBadRequest, "playerId is required")
		return
	}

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
