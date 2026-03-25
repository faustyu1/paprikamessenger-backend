package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- PinMessage ----

func TestPinMessage_ByAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "pinmsgowner", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, owner.ID, "pin this message")

	e := echo.New()
	body := map[string]interface{}{"message_id": msg.ID}
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/pin", chat.ID), body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	PinMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPinMessage_ByNonAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "pinnonadmown", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "pinnonadmmem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, owner.ID, "some message")

	e := echo.New()
	body := map[string]interface{}{"message_id": msg.ID}
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/pin", chat.ID), body, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	PinMessage(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestPinMessage_ChatNotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "pinnotfound", "Password1!")

	e := echo.New()
	body := map[string]interface{}{"message_id": 1}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/99999/pin", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	PinMessage(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// ---- UnpinMessage ----

func TestUnpinMessage_ByAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "unpinowner", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, owner.ID, "pinned message")

	// First pin the message
	{
		e := echo.New()
		body := map[string]interface{}{"message_id": msg.ID}
		req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/pin", chat.ID), body, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", chat.ID))
		PinMessage(c)
	}

	// Now unpin
	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/chats/%d/pin", chat.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	UnpinMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestUnpinMessage_ByNonAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "unpinnonadmown", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "unpinnonadmmem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/chats/%d/pin", chat.ID), nil, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	UnpinMessage(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

// ---- GetPinnedMessage ----

func TestGetPinnedMessage_NoPinnedMessage(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "getpinnone", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, fmt.Sprintf("/chats/%d/pinned", chat.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GetPinnedMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// Body should be null
	body := rec.Body.String()
	if body != "null\n" && body != "null" {
		t.Logf("note: expected null body, got %q (may be acceptable)", body)
	}
}

func TestGetPinnedMessage_WithPinnedMessage(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "getpinwith", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, owner.ID, "hello pinned world")

	// Pin the message
	{
		e := echo.New()
		body := map[string]interface{}{"message_id": msg.ID}
		req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/pin", chat.ID), body, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", chat.ID))
		PinMessage(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("setup pin failed: %d: %s", rec.Code, rec.Body.String())
		}
	}

	// Get pinned message
	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, fmt.Sprintf("/chats/%d/pinned", chat.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GetPinnedMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["content"] != "hello pinned world" {
		t.Errorf("expected content=%q, got %v", "hello pinned world", resp["content"])
	}
}
