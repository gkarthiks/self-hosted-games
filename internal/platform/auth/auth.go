package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const cookieName = "shg_session"

var (
	pinPattern     = regexp.MustCompile(`^\d{4}$`)
	ErrInvalidPIN  = errors.New("PIN must be exactly 4 digits")
	ErrUnauthorized = errors.New("unauthorized")
)

type ctxKey struct{}

type Manager struct {
	secret []byte
	secure bool
}

func NewManager(secret string, secureCookie bool) *Manager {
	return &Manager{
		secret: []byte(secret),
		secure: secureCookie,
	}
}

func HashPIN(pin string) (string, error) {
	if !pinPattern.MatchString(pin) {
		return "", ErrInvalidPIN
	}
	b, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func VerifyPIN(hash, pin string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin)) == nil
}

func (m *Manager) SetSession(w http.ResponseWriter, profileID uuid.UUID) {
	exp := time.Now().Add(30 * 24 * time.Hour).Unix()
	payload := fmt.Sprintf("%s|%d", profileID.String(), exp)
	sig := m.sign(payload)
	token := base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + sig

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   30 * 24 * 3600,
	})
}

func (m *Manager) ClearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (m *Manager) ProfileIDFromRequest(r *http.Request) (uuid.UUID, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return uuid.Nil, ErrUnauthorized
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 2 {
		return uuid.Nil, ErrUnauthorized
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return uuid.Nil, ErrUnauthorized
	}
	payload := string(raw)
	if !hmac.Equal([]byte(m.sign(payload)), []byte(parts[1])) {
		return uuid.Nil, ErrUnauthorized
	}

	fields := strings.Split(payload, "|")
	if len(fields) != 2 {
		return uuid.Nil, ErrUnauthorized
	}
	exp, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return uuid.Nil, ErrUnauthorized
	}
	id, err := uuid.Parse(fields[0])
	if err != nil {
		return uuid.Nil, ErrUnauthorized
	}
	return id, nil
}

func (m *Manager) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := m.ProfileIDFromRequest(r)
		if err != nil {
			http.Error(w, `{"error":"please select a profile"}`, http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ProfileID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	return id, ok
}

func (m *Manager) sign(payload string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

