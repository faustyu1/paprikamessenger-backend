package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"paprika-backend/internal/auth"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

// ---- userToPublicProfile ----

func TestUserToPublicProfileFields(t *testing.T) {
	user := models.User{
		Username:  "testuser",
		FirstName: "Test",
		LastName:  "User",
		Bio:       "Hello",
		Avatar:    "https://example.com/avatar.jpg",
		PublicKey: "pubkey123",
		IsOnline:  true,
		LastSeen:  1700000000,
	}
	user.ID = 42

	profile := userToPublicProfile(user)

	checks := map[string]interface{}{
		"id":         uint(42),
		"username":   "testuser",
		"first_name": "Test",
		"last_name":  "User",
		"bio":        "Hello",
		"avatar":     "https://example.com/avatar.jpg",
		"public_key": "pubkey123",
		"is_online":  true,
		"last_seen":  int64(1700000000),
	}

	for key, expected := range checks {
		got, ok := profile[key]
		if !ok {
			t.Errorf("missing field %q in public profile", key)
			continue
		}
		if got != expected {
			t.Errorf("field %q: expected %v (%T), got %v (%T)", key, expected, expected, got, got)
		}
	}
}

func TestUserToPublicProfileDoesNotLeakPassword(t *testing.T) {
	user := models.User{
		Username: "user",
	}
	profile := userToPublicProfile(user)

	if _, exists := profile["password"]; exists {
		t.Error("public profile must not contain 'password' field")
	}
}

func TestUserToPublicProfileEmptyUser(t *testing.T) {
	profile := userToPublicProfile(models.User{})
	if profile == nil {
		t.Error("expected non-nil map for empty user")
	}
	if len(profile) == 0 {
		t.Error("expected non-empty profile map")
	}
}

// ---- getUserID ----

func setupEcho() *echo.Echo {
	e := echo.New()
	return e
}

func TestGetUserIDMissingHeader(t *testing.T) {
	auth.Init("test-secret")
	e := setupEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_, err := getUserID(c)
	if err == nil {
		t.Error("expected error for missing Authorization header")
	}
}

func TestGetUserIDInvalidFormat(t *testing.T) {
	auth.Init("test-secret")
	e := setupEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Token abc")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_, err := getUserID(c)
	if err == nil {
		t.Error("expected error for non-Bearer scheme")
	}
}

func TestGetUserIDInvalidToken(t *testing.T) {
	auth.Init("test-secret")
	e := setupEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer garbage.token.value")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_, err := getUserID(c)
	if err == nil {
		t.Error("expected error for invalid JWT")
	}
}

// ---- logAndReturnError ----

func TestLogAndReturnError(t *testing.T) {
	e := setupEcho()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := logAndReturnError(c, http.StatusInternalServerError, "log msg", nil, "client message")
	if err != nil {
		t.Errorf("logAndReturnError should return nil (echo handles response), got: %v", err)
	}

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}
