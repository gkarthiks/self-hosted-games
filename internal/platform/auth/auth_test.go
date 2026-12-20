package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestHashAndVerifyPIN(t *testing.T) {
	hash, err := HashPIN("1234")
	if err != nil {
		t.Fatalf("expected valid PIN to hash, got error: %v", err)
	}
	if !VerifyPIN(hash, "1234") {
		t.Fatal("expected matching PIN to verify")
	}
	if VerifyPIN(hash, "0000") {
		t.Fatal("expected wrong PIN to fail verification")
	}

	invalidPINs := []string{"", "123", "12345", "12a4", "abcd", "12 4"}
	for _, pin := range invalidPINs {
		if _, err := HashPIN(pin); err == nil {
			t.Errorf("expected error for invalid PIN %q, got nil", pin)
		}
	}
}

func TestSessionCookieRoundTrip(t *testing.T) {
	mgr := NewManager("test-secret-key", false)
	expectedID := uuid.New()

	rec := httptest.NewRecorder()
	mgr.SetSession(rec, expectedID)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 session cookie, got %d", len(cookies))
	}
	if !cookies[0].HttpOnly {
		t.Error("expected session cookie to be HttpOnly")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.AddCookie(cookies[0])

	gotID, err := mgr.ProfileIDFromRequest(req)
	if err != nil {
		t.Fatalf("expected valid session, got error: %v", err)
	}
	if gotID != expectedID {
		t.Fatalf("expected profile ID %s, got %s", expectedID, gotID)
	}
}

func TestSessionCookieTamperingRejected(t *testing.T) {
	mgr := NewManager("test-secret-key", false)
	rec := httptest.NewRecorder()
	mgr.SetSession(rec, uuid.New())
	cookie := rec.Result().Cookies()[0]

	// Tamper with signature
	tampered := *cookie
	tampered.Value = cookie.Value + "x"
	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.AddCookie(&tampered)

	if _, err := mgr.ProfileIDFromRequest(req); err == nil {
		t.Fatal("expected tampered cookie to be rejected")
	}

	// Wrong secret
	otherMgr := NewManager("different-secret", false)
	req2 := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req2.AddCookie(cookie)
	if _, err := otherMgr.ProfileIDFromRequest(req2); err == nil {
		t.Fatal("expected cookie signed with different secret to be rejected")
	}
}

func TestRequireAuthMiddleware(t *testing.T) {
	mgr := NewManager("test-secret-key", false)
	expectedID := uuid.New()

	protected := mgr.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID, ok := ProfileID(r.Context())
		if !ok || gotID != expectedID {
			t.Errorf("expected profile ID %s in context, got %s (ok=%v)", expectedID, gotID, ok)
		}
		w.WriteHeader(http.StatusOK)
	}))

	// Unauthenticated request -> 401
	unauthRec := httptest.NewRecorder()
	protected.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/api/sudoku/stats", nil))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without cookie, got %d", unauthRec.Code)
	}

	// Authenticated request -> 200
	loginRec := httptest.NewRecorder()
	mgr.SetSession(loginRec, expectedID)

	authReq := httptest.NewRequest(http.MethodGet, "/api/sudoku/stats", nil)
	authReq.AddCookie(loginRec.Result().Cookies()[0])
	authRec := httptest.NewRecorder()
	protected.ServeHTTP(authRec, authReq)

	if authRec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid cookie, got %d", authRec.Code)
	}
}

func TestClearSession(t *testing.T) {
	mgr := NewManager("test-secret-key", true)
	rec := httptest.NewRecorder()
	mgr.ClearSession(rec)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].MaxAge != -1 {
		t.Fatalf("expected session cookie to be cleared with MaxAge=-1, got %+v", cookies)
	}
}
