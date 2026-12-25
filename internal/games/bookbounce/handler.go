package bookbounce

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
	mux.HandleFunc("GET /api/bookbounce/catalog", h.handleCatalog)
	mux.Handle("GET /api/bookbounce/books/{id}", req(http.HandlerFunc(h.handleBook)))
	mux.Handle("GET /api/bookbounce/hopper", req(http.HandlerFunc(h.handleHopper)))
	mux.Handle("POST /api/bookbounce/books/complete", req(http.HandlerFunc(h.handleCompleteBook)))
	mux.Handle("POST /api/bookbounce/arcade/complete", req(http.HandlerFunc(h.handleCompleteArcade)))
	mux.Handle("GET /api/bookbounce/stats", req(http.HandlerFunc(h.handleStats)))
}

func (h *Handler) handleCatalog(w http.ResponseWriter, r *http.Request) {
	g := Grade(r.URL.Query().Get("grade"))
	writeJSON(w, http.StatusOK, map[string]any{"grades": AllGrades, "books": ListBooks(g)})
}

func (h *Handler) handleBook(w http.ResponseWriter, r *http.Request) {
	b, ok := GetBook(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *Handler) handleHopper(w http.ResponseWriter, r *http.Request) {
	g := Grade(r.URL.Query().Get("grade"))
	sub := Subject(r.URL.Query().Get("subject"))
	rounds, err := BuildHopperRun(g, sub)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"grade": g, "subject": sub, "rounds": rounds})
}

func (h *Handler) handleCompleteBook(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	var body struct {
		BookID    string `json:"bookId"`
		QuizScore int    `json:"quizScore"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	b, ok := GetBook(body.BookID)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown book")
		return
	}
	xp, err := h.store.RecordBookRead(r.Context(), pid.String(), b, body.QuizScore)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save book")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "xpEarned": xp})
}

func (h *Handler) handleCompleteArcade(w http.ResponseWriter, r *http.Request) {
	pid, ok := auth.ProfileID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "please select a profile")
		return
	}
	var body struct {
		Grade      Grade   `json:"grade"`
		Subject    Subject `json:"subject"`
		Score      int     `json:"score"`
		Caught     int     `json:"caught"`
		DurationMs int     `json:"durationMs"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	best, xp, err := h.store.RecordArcade(r.Context(), pid.String(), body.Grade, body.Subject, body.Score, body.Caught, body.DurationMs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save arcade run")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "isNewBest": best, "xpEarned": xp})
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
