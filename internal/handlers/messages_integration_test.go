package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- SendMessage ----

func TestSendMessage_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "sendmsguser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	body := map[string]string{"content": "Hello!", "type": "text"}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/messages", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	SendMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var msg map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&msg)
	if msg["content"] != "Hello!" {
		t.Errorf("expected content=Hello!, got %v", msg["content"])
	}
}

func TestSendMessage_NotMember(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "sendmsgown", "Password1!")
	_, tokenOutsider := testutil.CreateUser(t, testDB, "outsider", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	body := map[string]string{"content": "hack", "type": "text"}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/messages", body, tokenOutsider)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	SendMessage(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestSendMessage_EmptyContent(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "emptymsguser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	body := map[string]string{"content": "", "type": "text"}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/messages", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	SendMessage(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty content, got %d", rec.Code)
	}
}

func TestSendMessage_ContentTooLong(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "longmsguser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	// 4097 chars — exceeds limit
	longContent := make([]byte, 4097)
	for i := range longContent {
		longContent[i] = 'a'
	}
	body := map[string]string{"content": string(longContent), "type": "text"}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/messages", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	SendMessage(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for too-long content, got %d", rec.Code)
	}
}

func TestSendMessage_ChatNotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "nochatuser", "Password1!")

	e := echo.New()
	body := map[string]string{"content": "msg", "type": "text"}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/99999/messages", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	SendMessage(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestSendMessage_DisappearingMessage(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "disapuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	expiresAfter := int64(60)
	body := map[string]interface{}{
		"content":          "this disappears",
		"type":             "text",
		"expires_after_sec": expiresAfter,
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/messages", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	SendMessage(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var msg map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&msg)
	if msg["expires_at"] == nil {
		t.Error("expected expires_at to be set for disappearing message")
	}
}

// ---- GetChatMessages ----

func TestGetChatMessages_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "getmsguser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	testutil.CreateMessage(t, testDB, chat.ID, user.ID, "msg 1")
	testutil.CreateMessage(t, testDB, chat.ID, user.ID, "msg 2")
	testutil.CreateMessage(t, testDB, chat.ID, user.ID, "msg 3")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats/1/messages", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GetChatMessages(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var messages []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&messages)
	if len(messages) != 3 {
		t.Errorf("expected 3 messages, got %d", len(messages))
	}
}

func TestGetChatMessages_NotMember(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "getmsgown", "Password1!")
	_, tokenOutsider := testutil.CreateUser(t, testDB, "getmsgout", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats/1/messages", nil, tokenOutsider)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GetChatMessages(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestGetChatMessages_SearchQuery(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "searchmsguser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	testutil.CreateMessage(t, testDB, chat.ID, user.ID, "needle in haystack")
	testutil.CreateMessage(t, testDB, chat.ID, user.ID, "other message")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats/1/messages?q=needle", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))
	c.Request().URL.RawQuery = "q=needle"

	GetChatMessages(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var messages []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&messages)
	if len(messages) != 1 {
		t.Errorf("expected 1 matching message, got %d", len(messages))
	}
}

func TestGetChatMessages_ExpiredMessagesExcluded(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "expiredmsguser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	// Normal message
	testutil.CreateMessage(t, testDB, chat.ID, user.ID, "visible")

	// Expired message (expires_at in the past)
	pastTime := int64(1) // Unix epoch — definitely expired
	expiredMsg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "expired")
	testDB.Model(&expiredMsg).Update("expires_at", pastTime)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats/1/messages", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GetChatMessages(c)

	var messages []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&messages)
	if len(messages) != 1 {
		t.Errorf("expected 1 non-expired message, got %d", len(messages))
	}
}
