package sudoku

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gkarthiks/self-hosted-games/internal/platform/auth"
	"github.com/google/uuid"
)

func TestRemainingCooldown(t *testing.T) {
	if got := remainingCooldown(nil); got != 0 {
		t.Fatalf("expected 0 for nil timestamp, got %d", got)
	}

	recent := time.Now().Add(-10 * time.Second)
	got := remainingCooldown(&recent)
	if got < 19 || got > 21 {
		t.Fatalf("expected ~20s remaining cooldown, got %d", got)
	}

	expired := time.Now().Add(-35 * time.Second)
	if got := remainingCooldown(&expired); got != 0 {
		t.Fatalf("expected 0 for expired cooldown, got %d", got)
	}
}

func TestGridHelpers(t *testing.T) {
	a := []int{1, 2, 3, 4}
	b := []int{1, 2, 3, 4}
	c := []int{1, 2, 4, 3}

	if !gridsEqual(a, b) {
		t.Fatal("expected identical grids to be equal")
	}
	if gridsEqual(a, c) {
		t.Fatal("expected different grids not to be equal")
	}

	roundTrip := fromInt16Slice(toInt16Slice(a))
	if !gridsEqual(a, roundTrip) {
		t.Fatalf("int16 slice round-trip mismatch: got %v", roundTrip)
	}
}

func TestProtectedRoutesRequireAuth(t *testing.T) {
	authMgr := auth.NewManager("test-secret", false)
	h := NewHandler(nil, authMgr, "")
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	endpoints := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/sudoku/games"},
		{http.MethodGet, "/api/sudoku/games/active"},
		{http.MethodPatch, "/api/sudoku/games/" + uuid.NewString()},
		{http.MethodPost, "/api/sudoku/games/" + uuid.NewString() + "/hint"},
		{http.MethodGet, "/api/sudoku/stats"},
	}

	for _, ep := range endpoints {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(ep.method, ep.path, nil)
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: expected 401, got %d", ep.method, ep.path, rec.Code)
		}
	}
}

func TestHandlerInputValidation(t *testing.T) {
	authMgr := auth.NewManager("test-secret", false)
	h := NewHandler(nil, authMgr, "")
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// Issue a valid session cookie
	loginRec := httptest.NewRecorder()
	authMgr.SetSession(loginRec, uuid.New())
	cookie := loginRec.Result().Cookies()[0]

	// Invalid JSON on StartGame -> 400
	req := httptest.NewRequest(http.MethodPost, "/api/sudoku/games", bytes.NewBufferString("{bad-json"))
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed JSON, got %d", rec.Code)
	}

	// Invalid UUID on SaveProgress -> 400
	req2 := httptest.NewRequest(http.MethodPatch, "/api/sudoku/games/not-a-uuid", bytes.NewBufferString(`{}`))
	req2.AddCookie(cookie)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid session UUID on PATCH, got %d", rec2.Code)
	}

	// Invalid UUID on RequestHint -> 400
	req3 := httptest.NewRequest(http.MethodPost, "/api/sudoku/games/not-a-uuid/hint", bytes.NewBufferString(`{}`))
	req3.AddCookie(cookie)
	rec3 := httptest.NewRecorder()
	mux.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid session UUID on hint, got %d", rec3.Code)
	}
}
