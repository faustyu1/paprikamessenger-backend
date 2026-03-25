package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"paprika-backend/internal/auth"

	"github.com/labstack/echo/v4"
)

// ---- TokenHash ----

func TestTokenHashIsHex(t *testing.T) {
	h := TokenHash("some-token")
	for _, c := range h {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("TokenHash contains non-hex character: %c", c)
		}
	}
}

func TestTokenHashLength(t *testing.T) {
	h := TokenHash("any-token")
	// SHA-256 → 32 bytes → 64 hex chars
	if len(h) != 64 {
		t.Errorf("expected 64-char hash, got %d", len(h))
	}
}

func TestTokenHashDeterministic(t *testing.T) {
	h1 := TokenHash("token123")
	h2 := TokenHash("token123")
	if h1 != h2 {
		t.Error("TokenHash must be deterministic")
	}
}

func TestTokenHashDifferentInputs(t *testing.T) {
	h1 := TokenHash("tokenA")
	h2 := TokenHash("tokenB")
	if h1 == h2 {
		t.Error("different inputs must produce different hashes")
	}
}

// ---- RevokeTokenHash ----

func TestRevokeAndCheckRevoked(t *testing.T) {
	hash := "test-revoked-hash-unique-1"
	RevokeTokenHash(hash)

	_, revoked := revokedTokens.Load(hash)
	if !revoked {
		t.Error("hash should be in revokedTokens after RevokeTokenHash")
	}
}

func TestNonRevokedTokenNotInMap(t *testing.T) {
	hash := "non-revoked-unique-hash-9999"
	_, revoked := revokedTokens.Load(hash)
	if revoked {
		t.Error("hash should not be in revokedTokens before it's revoked")
	}
}

// ---- RequireAuth middleware ----

func newEcho() *echo.Echo {
	e := echo.New()
	return e
}

func TestRequireAuthMissingHeader(t *testing.T) {
	e := newEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := RequireAuth(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	_ = handler(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
	assertErrorField(t, rec.Body.String(), "Missing authorization header")
}

func TestRequireAuthInvalidFormat(t *testing.T) {
	e := newEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "InvalidToken")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := RequireAuth(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	_ = handler(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestRequireAuthInvalidToken(t *testing.T) {
	e := newEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer not.a.valid.jwt")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	auth.Init("test-secret")
	handler := RequireAuth(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	_ = handler(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestRequireAuthRevokedToken(t *testing.T) {
	auth.Init("test-secret")

	// We can't call generateToken (private), so manually build a valid JWT
	// by calling auth's exported path — but Register/Login need DB.
	// Instead, we'll pre-revoke a hash and confirm the middleware rejects it.
	fakeToken := "fake.valid.looking.token"
	hash := TokenHash(fakeToken)
	RevokeTokenHash(hash)

	e := newEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+fakeToken)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := RequireAuth(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	_ = handler(c)

	// The middleware checks revocation before JWT validation,
	// so it should return 401 with "Session revoked"
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "revoked") {
		t.Errorf("expected 'revoked' in response body, got: %s", rec.Body.String())
	}
}

// ---- GetUserID ----

func TestGetUserIDNotAuthenticated(t *testing.T) {
	e := newEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_, err := GetUserID(c)
	if err == nil {
		t.Error("expected error when user_id not set in context")
	}
}

func TestGetUserIDFromContext(t *testing.T) {
	e := newEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user_id", uint(99))

	id, err := GetUserID(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 99 {
		t.Errorf("expected 99, got %d", id)
	}
}

// helpers

func assertErrorField(t *testing.T, body, expected string) {
	t.Helper()
	var resp map[string]string
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Errorf("response is not valid JSON: %s", body)
		return
	}
	if !strings.Contains(resp["error"], expected) {
		t.Errorf("expected error to contain %q, got %q", expected, resp["error"])
	}
}
