package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- GetTurnCredentials ----

func TestGetTurnCredentials_NotConfigured(t *testing.T) {
	os.Unsetenv("TURN_HOST")
	os.Unsetenv("TURN_USER")
	os.Unsetenv("TURN_PASSWORD")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/turn", nil, "")
	c := e.NewContext(req, rec)

	GetTurnCredentials(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp TurnCredentials
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.URLs) == 0 {
		t.Fatal("expected URLs in response")
	}

	for _, u := range resp.URLs {
		if !strings.HasPrefix(u, "stun:") {
			t.Errorf("expected stun URL when not configured, got %q", u)
		}
	}

	// Check for the well-known Google STUN servers
	found := false
	for _, u := range resp.URLs {
		if strings.Contains(u, "google.com") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected Google STUN servers in URLs, got %v", resp.URLs)
	}
}

func TestGetTurnCredentials_Configured(t *testing.T) {
	os.Setenv("TURN_HOST", "turn.example.com")
	os.Setenv("TURN_USER", "testuser")
	os.Setenv("TURN_PASSWORD", "testpassword")
	defer func() {
		os.Unsetenv("TURN_HOST")
		os.Unsetenv("TURN_USER")
		os.Unsetenv("TURN_PASSWORD")
	}()

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/turn", nil, "")
	c := e.NewContext(req, rec)

	GetTurnCredentials(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp TurnCredentials
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.URLs) == 0 {
		t.Fatal("expected URLs in response")
	}

	hasTurn := false
	for _, u := range resp.URLs {
		if strings.HasPrefix(u, "turn:") && strings.Contains(u, "turn.example.com") {
			hasTurn = true
			break
		}
	}
	if !hasTurn {
		t.Errorf("expected TURN URL containing host, got %v", resp.URLs)
	}

	if resp.Username != "testuser" {
		t.Errorf("expected username=testuser, got %q", resp.Username)
	}
	if resp.Credential != "testpassword" {
		t.Errorf("expected credential=testpassword, got %q", resp.Credential)
	}
}
