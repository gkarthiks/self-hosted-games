package splashquest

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
	mux.HandleFunc("GET /api/splashquest/worlds", h.handleWorlds)
	mux.Handle("POST /api/splashquest/session", req(http.HandlerFunc(h.handleStartSession)))
	mux.Handle("POST /api/splashquest/complete", req(http.HandlerFunc(h.handleComplete)))
	mux.Handle("POST /api/splashquest/critters/select", req(http.HandlerFunc(h.handleCritter)))
	mux.Handle("GET /api/splashquest/stats", req(http.HandlerFunc(h.handleStats)))
}

func (h *Handler) handleWorlds(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"worlds":   ListWorlds(),
		"critters": ListCritters(),
	})
}

func (h *Handler) handleStartSession(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Grade   Grade   `json:"grade"`
		Subject Subject `json:"subject"`
		Mode    Mode    `json:"mode"`
		Count   int     `json:"count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	sess, err := GenerateSession(body.Grade, body.Subject, body.Mode, body.Count)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sess)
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
	stars, coins, xp, err := h.store.RecordSession(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save session")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"saved":       true,
		"stars":       stars,
		"coinsEarned": coins,
		"xpEarned":    xp,
	})
}

func (h *Handler) handleCritter(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	var body struct {
		CritterID string `json:"critterId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	coins, err := h.store.UnlockOrSelectCritter(r.Context(), pid.String(), body.CritterID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"activeCritter": body.CritterID,
		"coins":         coins,
	})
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
