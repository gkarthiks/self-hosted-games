package profiles

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gkarthiks/self-hosted-games/internal/platform/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Profile struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Age         int       `json:"age"`
	HasPIN      bool      `json:"has_pin"`
	AvatarColor string    `json:"avatar_color"`
	CreatedAt   time.Time `json:"created_at"`
}

type Handler struct {
	pool *pgxpool.Pool
	auth *auth.Manager
}

func NewHandler(pool *pgxpool.Pool, authMgr *auth.Manager) *Handler {
	return &Handler{pool: pool, auth: authMgr}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/profiles", h.List)
	mux.HandleFunc("POST /api/profiles", h.Create)
	mux.HandleFunc("POST /api/profiles/{id}/select", h.Select)
	mux.HandleFunc("POST /api/profiles/logout", h.Logout)
	mux.HandleFunc("GET /api/me", h.Me)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, name, age, (pin_hash IS NOT NULL) AS has_pin, avatar_color, created_at
		FROM profiles
		ORDER BY created_at ASC
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load profiles"})
		return
	}
	defer rows.Close()

	list := make([]Profile, 0)
	for rows.Next() {
		var p Profile
		if err := rows.Scan(&p.ID, &p.Name, &p.Age, &p.HasPIN, &p.AvatarColor, &p.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to scan profile"})
			return
		}
		list = append(list, p)
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Age         int    `json:"age"`
		PIN         string `json:"pin"`
		AvatarColor string `json:"avatar_color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if len(req.Name) < 1 || len(req.Name) > 40 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name must be 1-40 characters"})
		return
	}
	if req.Age < 3 || req.Age > 120 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "age must be between 3 and 120"})
		return
	}
	if req.AvatarColor == "" {
		req.AvatarColor = "#6366f1"
	}

	var pinHash *string
	if strings.TrimSpace(req.PIN) != "" {
		hashed, err := auth.HashPIN(strings.TrimSpace(req.PIN))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		pinHash = &hashed
	}

	var p Profile
	err := h.pool.QueryRow(r.Context(), `
		INSERT INTO profiles (name, age, pin_hash, avatar_color)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, age, (pin_hash IS NOT NULL), avatar_color, created_at
	`, req.Name, req.Age, pinHash, req.AvatarColor).Scan(
		&p.ID, &p.Name, &p.Age, &p.HasPIN, &p.AvatarColor, &p.CreatedAt,
	)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "a profile with this name already exists"})
		return
	}

	h.auth.SetSession(w, p.ID)
	writeJSON(w, http.StatusCreated, p)
}

func (h *Handler) Select(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid profile id"})
		return
	}

	var req struct {
		PIN string `json:"pin"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var p Profile
	var pinHash *string
	err = h.pool.QueryRow(r.Context(), `
		SELECT id, name, age, pin_hash, avatar_color, created_at
		FROM profiles WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.Age, &pinHash, &p.AvatarColor, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "profile not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load profile"})
		return
	}

	p.HasPIN = pinHash != nil
	if pinHash != nil && !auth.VerifyPIN(*pinHash, strings.TrimSpace(req.PIN)) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "incorrect 4-digit PIN"})
		return
	}

	h.auth.SetSession(w, p.ID)
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.auth.ClearSession(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	id, err := h.auth.ProfileIDFromRequest(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not signed in"})
		return
	}
	var p Profile
	err = h.pool.QueryRow(r.Context(), `
		SELECT id, name, age, (pin_hash IS NOT NULL), avatar_color, created_at
		FROM profiles WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.Age, &p.HasPIN, &p.AvatarColor, &p.CreatedAt)
	if err != nil {
		h.auth.ClearSession(w)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "profile no longer exists"})
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
