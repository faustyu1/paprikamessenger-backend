package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"paprika-backend/internal/models"
	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- GetSessions ----

func TestGetSessions_Empty(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "sessempty", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/sessions", nil, token)
	c := e.NewContext(req, rec)

	GetSessions(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var sessions []interface{}
	json.NewDecoder(rec.Body).Decode(&sessions)
	if len(sessions) != 0 {
		t.Errorf("expected empty array, got %d sessions", len(sessions))
	}
}

func TestGetSessions_ReturnsList(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "sesslist", "Password1!")

	session := models.UserSession{
		UserID:     user.ID,
		TokenHash:  "somehash123",
		DeviceName: "TestDevice",
		IP:         "127.0.0.1",
		LastActive: time.Now().Unix(),
		CreatedAt:  time.Now().Unix(),
	}
	testDB.Create(&session)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/sessions", nil, token)
	c := e.NewContext(req, rec)

	GetSessions(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var sessions []interface{}
	json.NewDecoder(rec.Body).Decode(&sessions)
	if len(sessions) < 1 {
		t.Errorf("expected at least 1 session, got %d", len(sessions))
	}
}

func TestGetSessions_Unauthorized(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/sessions", nil, "")
	c := e.NewContext(req, rec)

	GetSessions(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

// ---- DeleteSession ----

func TestDeleteSession_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "sessdel", "Password1!")

	session := models.UserSession{
		UserID:     user.ID,
		TokenHash:  "delhash456",
		DeviceName: "DeleteDevice",
		IP:         "127.0.0.1",
		LastActive: time.Now().Unix(),
		CreatedAt:  time.Now().Unix(),
	}
	testDB.Create(&session)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/sessions/%d", session.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", session.ID))

	DeleteSession(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteSession_OtherUsersSession(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, _ := testutil.CreateUser(t, testDB, "sessotherA", "Password1!")
	_, tokenB := testutil.CreateUser(t, testDB, "sessotherB", "Password1!")

	session := models.UserSession{
		UserID:     userA.ID,
		TokenHash:  "otherhash789",
		DeviceName: "OtherDevice",
		IP:         "127.0.0.1",
		LastActive: time.Now().Unix(),
		CreatedAt:  time.Now().Unix(),
	}
	testDB.Create(&session)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/sessions/%d", session.ID), nil, tokenB)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", session.ID))

	DeleteSession(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestDeleteSession_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "sessnotfound", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/sessions/99999", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	DeleteSession(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
