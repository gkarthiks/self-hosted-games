package hatchisland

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
	mux.HandleFunc("GET /api/hatchisland/map", h.handleMap)
	mux.Handle("POST /api/hatchisland/lessons/complete", req(http.HandlerFunc(h.handleComplete)))
	mux.Handle("POST /api/hatchisland/pets/hatch", req(http.HandlerFunc(h.handleHatch)))
	mux.Handle("POST /api/hatchisland/cabin/buy", req(http.HandlerFunc(h.handleCabinBuy)))
	mux.Handle("GET /api/hatchisland/stats", req(http.HandlerFunc(h.handleStats)))
}

func (h *Handler) handleMap(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"islands":    ListIslands(),
		"pets":       ListPets(),
		"cabinItems": ListCabinItems(),
	})
}

func (h *Handler) handleComplete(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	var body struct {
		LessonID string `json:"lessonId"`
		Stars    int    `json:"stars"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	l, ok := GetLesson(body.LessonID)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown lesson")
		return
	}
	eggs, xp, err := h.store.CompleteLesson(r.Context(), pid.String(), l, body.Stars)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save lesson")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "eggsEarned": eggs, "xpEarned": xp})
}

func (h *Handler) handleHatch(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	var body struct {
		PetID string `json:"petId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	eggs, err := h.store.HatchPet(r.Context(), pid.String(), body.PetID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"hatched": body.PetID, "goldenEggs": eggs})
}

func (h *Handler) handleCabinBuy(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	var body struct {
		ItemID string `json:"itemId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	eggs, err := h.store.BuyCabinItem(r.Context(), pid.String(), body.ItemID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bought": body.ItemID, "goldenEggs": eggs})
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
