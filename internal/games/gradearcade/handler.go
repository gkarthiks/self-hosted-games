package gradearcade

import (
	"encoding/json"
	"net/http"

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
	mux.HandleFunc("GET /api/gradearcade/catalog", h.handleCatalog)
	mux.Handle("GET /api/gradearcade/play", req(http.HandlerFunc(h.handlePlay)))
	mux.Handle("POST /api/gradearcade/complete", req(http.HandlerFunc(h.handleComplete)))
	mux.Handle("GET /api/gradearcade/stats", req(http.HandlerFunc(h.handleStats)))
	mux.HandleFunc("GET /api/gradearcade/leaderboard", h.handleLeaderboard)
}

func (h *Handler) handleCatalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"grades":   AllGrades,
		"cabinets": ListCabinets(),
	})
}

func (h *Handler) handlePlay(w http.ResponseWriter, r *http.Request) {
	grade := Grade(r.URL.Query().Get("grade"))
	cab := Cabinet(r.URL.Query().Get("cabinet"))
	payload, err := BuildGame(grade, cab)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (h *Handler) handleComplete(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	var req CompleteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.PlayerID = pid.String()
	isNewBest, xp, err := h.store.RecordRun(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save score")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "isNewBest": isNewBest, "xpEarned": xp})
}

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	st, err := h.store.GetStats(r.Context(), pid.String())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load stats")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *Handler) handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	grade := Grade(r.URL.Query().Get("grade"))
	cab := Cabinet(r.URL.Query().Get("cabinet"))
	entries, err := h.store.GetLeaderboard(r.Context(), grade, cab)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load leaderboard")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
