package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- EditMessage ----

func TestEditMessage_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "editmsguser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "original content")

	e := echo.New()
	body := map[string]string{"content": "edited content"}
	req, rec := testutil.NewRequest(http.MethodPut, "/messages/1", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	EditMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["content"] != "edited content" {
		t.Errorf("expected edited content, got %v", resp["content"])
	}
	if resp["edited_at"] == nil {
		t.Error("expected edited_at to be set after edit")
	}
}

func TestEditMessage_NotOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "editmsgown", "Password1!")
	other, tokenOther := testutil.CreateUser(t, testDB, "editothuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, other.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, owner.ID, "owner's message")

	e := echo.New()
	body := map[string]string{"content": "trying to edit"}
	req, rec := testutil.NewRequest(http.MethodPut, "/messages/1", body, tokenOther)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	EditMessage(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestEditMessage_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "editnotfound", "Password1!")

	e := echo.New()
	body := map[string]string{"content": "edit"}
	req, rec := testutil.NewRequest(http.MethodPut, "/messages/99999", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	EditMessage(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// ---- DeleteMessage ----

func TestDeleteMessage_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "delmsguser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "to be deleted")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/messages/1", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	DeleteMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["status"] != "deleted" {
		t.Errorf("expected status=deleted, got %v", resp["status"])
	}
}

func TestDeleteMessage_NotOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "delmsgown", "Password1!")
	other, tokenOther := testutil.CreateUser(t, testDB, "delothuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, other.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, owner.ID, "owner's message")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/messages/1", nil, tokenOther)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	DeleteMessage(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestDeleteMessage_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "delnotfound", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/messages/99999", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	DeleteMessage(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// ---- ForwardMessage ----

func TestForwardMessage_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "fwdmsguser", "Password1!")
	srcChat := testutil.CreateGroup(t, testDB, user.ID)
	dstChat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, srcChat.ID, user.ID, "forward me")

	e := echo.New()
	body := map[string]interface{}{"to_chat_id": dstChat.ID}
	req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/forward", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	ForwardMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var fwd map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&fwd)

	if fwd["content"] != "forward me" {
		t.Errorf("expected forwarded content, got %v", fwd["content"])
	}
	if fwd["forwarded_from_user_id"] == nil {
		t.Error("expected forwarded_from_user_id to be set")
	}
}

func TestForwardMessage_NoAccessToSource(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "fwdown", "Password1!")
	_, tokenOther := testutil.CreateUser(t, testDB, "fwdother", "Password1!")
	srcChat := testutil.CreateGroup(t, testDB, owner.ID) // other is NOT member
	msg := testutil.CreateMessage(t, testDB, srcChat.ID, owner.ID, "secret")

	// Other has their own chat
	otherUser, _ := testutil.CreateUser(t, testDB, "fwdothersrc", "Password1!")
	dstChat := testutil.CreateGroup(t, testDB, otherUser.ID)

	e := echo.New()
	body := map[string]interface{}{"to_chat_id": dstChat.ID}
	req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/forward", body, tokenOther)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	ForwardMessage(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403 for no access to source chat, got %d", rec.Code)
	}
}

func TestForwardMessage_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "fwdnotfound", "Password1!")

	e := echo.New()
	body := map[string]interface{}{"to_chat_id": 1}
	req, rec := testutil.NewRequest(http.MethodPost, "/messages/99999/forward", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	ForwardMessage(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
