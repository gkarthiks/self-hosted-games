package starsprout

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
	mux.HandleFunc("GET /api/starsprout/activities", h.handleList)
	mux.Handle("GET /api/starsprout/activities/{id}", req(http.HandlerFunc(h.handleGet)))
	mux.Handle("POST /api/starsprout/complete", req(http.HandlerFunc(h.handleComplete)))
	mux.Handle("GET /api/starsprout/stats", req(http.HandlerFunc(h.handleStats)))
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	grade := Grade(r.URL.Query().Get("grade"))
	writeJSON(w, http.StatusOK, map[string]any{
		"grades":     AllGrades,
		"activities": ListSummaries(grade),
	})
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	act, ok := GetActivity(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "activity not found")
		return
	}
	writeJSON(w, http.StatusOK, act)
}

func (h *Handler) handleComplete(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	var body struct {
		ActivityID string `json:"activityId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	act, ok := GetActivity(body.ActivityID)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown activity")
		return
	}
	xp, err := h.store.RecordClear(r.Context(), pid.String(), act)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save progress")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "xpEarned": xp, "flower": act.FlowerEmoji})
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

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
