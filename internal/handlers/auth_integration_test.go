package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

func TestRegisterHandler_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	e := echo.New()
	body := map[string]string{
		"username":   "newuser",
		"public_key": "pk",
		"first_name": "New",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/register", body, "")
	c := e.NewContext(req, rec)

	if err := Register(c); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["token"] == "" {
		t.Error("expected non-empty token in response")
	}
}

func TestRegisterHandler_DuplicateUsername(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	testutil.CreateUser(t, testDB, "existinguser", "")

	e := echo.New()
	body := map[string]string{
		"username":   "existinguser",
		"public_key": "pk",
		"first_name": "Dup",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/register", body, "")
	c := e.NewContext(req, rec)
	Register(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for duplicate, got %d", rec.Code)
	}
}

func TestRegisterHandler_MissingFirstName(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	e := echo.New()
	body := map[string]string{
		"username":   "noname",
		"public_key": "pk",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/register", body, "")
	c := e.NewContext(req, rec)
	Register(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing first_name, got %d", rec.Code)
	}
}

func TestRegisterHandler_UsernameTooShort(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	e := echo.New()
	body := map[string]string{
		"username":   "ab",
		"public_key": "pk",
		"first_name": "Short",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/register", body, "")
	c := e.NewContext(req, rec)
	Register(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for short username, got %d", rec.Code)
	}
}

func TestRegisterHandler_MissingPublicKey(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	e := echo.New()
	body := map[string]string{
		"username":   "nopkuser",
		"first_name": "NoPK",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/register", body, "")
	c := e.NewContext(req, rec)
	Register(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing public_key, got %d", rec.Code)
	}
}
