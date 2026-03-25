package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

func TestSearchUsers_EmptyQuery(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/users/search?q=", nil, "")
	c := e.NewContext(req, rec)
	c.SetPath("/users/search")
	c.QueryParams().Set("q", "")

	SearchUsers(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	var result []interface{}
	json.NewDecoder(rec.Body).Decode(&result)
	if len(result) != 0 {
		t.Errorf("expected empty slice for empty query, got %d items", len(result))
	}
}

func TestSearchUsers_FindsByUsername(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	testutil.CreateUser(t, testDB, "findme123", "Password1!")
	testutil.CreateUser(t, testDB, "other456", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/users/search?q=findme", nil, "")
	c := e.NewContext(req, rec)
	c.SetPath("/users/search")
	c.Request().URL.RawQuery = "q=findme"

	SearchUsers(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var results []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&results)

	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestSearchUsers_DoesNotLeakPassword(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	testutil.CreateUser(t, testDB, "secretpass", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/users/search", nil, "")
	c := e.NewContext(req, rec)
	c.Request().URL.RawQuery = "q=secretpass"

	SearchUsers(c)

	var results []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&results)

	for _, r := range results {
		if _, exists := r["password"]; exists {
			t.Error("search results must not contain 'password' field")
		}
	}
}

func TestGetMyProfile_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "myprofile", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/me", nil, token)
	c := e.NewContext(req, rec)

	GetMyProfile(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var profile map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&profile)

	if uint(profile["id"].(float64)) != user.ID {
		t.Errorf("expected id=%d, got %v", user.ID, profile["id"])
	}
	if profile["username"] != "myprofile" {
		t.Errorf("expected username=myprofile, got %v", profile["username"])
	}
}

func TestGetMyProfile_Unauthorized(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/me", nil, "")
	c := e.NewContext(req, rec)

	GetMyProfile(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestGetUserProfile_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "targetuser", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/users/1", nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", user.ID))

	GetUserProfile(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var profile map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&profile)
	if profile["username"] != "targetuser" {
		t.Errorf("expected username=targetuser, got %v", profile["username"])
	}
	if _, exists := profile["password"]; exists {
		t.Error("password must not be in public profile")
	}
}

func TestGetUserProfile_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/users/99999", nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	GetUserProfile(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestUpdateProfile_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "updateme", "Password1!")

	e := echo.New()
	body := map[string]string{
		"first_name": "Updated",
		"last_name":  "Name",
		"bio":        "My new bio",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/me/profile", body, token)
	c := e.NewContext(req, rec)

	UpdateProfile(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var profile map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&profile)
	if profile["first_name"] != "Updated" {
		t.Errorf("expected first_name=Updated, got %v", profile["first_name"])
	}
	if profile["bio"] != "My new bio" {
		t.Errorf("expected bio updated, got %v", profile["bio"])
	}
}

func TestUpdateProfile_DuplicateUsername(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	testutil.CreateUser(t, testDB, "takenuser", "Password1!")
	_, token := testutil.CreateUser(t, testDB, "myuser", "Password1!")

	e := echo.New()
	body := map[string]string{"username": "takenuser"}
	req, rec := testutil.NewRequest(http.MethodPost, "/me/profile", body, token)
	c := e.NewContext(req, rec)

	UpdateProfile(c)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected 409 for duplicate username, got %d", rec.Code)
	}
}

