package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

func TestAddReaction_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "reactuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "react to me")

	e := echo.New()
	body := map[string]string{"emoji": "👍"}
	req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/reactions", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	AddReaction(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAddReaction_Idempotent(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "reactidem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "double react")

	addReaction := func() int {
		e := echo.New()
		body := map[string]string{"emoji": "❤️"}
		req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/reactions", body, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", msg.ID))
		AddReaction(c)
		return rec.Code
	}

	if code := addReaction(); code != http.StatusOK {
		t.Errorf("first reaction: expected 200, got %d", code)
	}
	if code := addReaction(); code != http.StatusOK {
		t.Errorf("duplicate reaction: expected 200 (idempotent), got %d", code)
	}
}

func TestAddReaction_NotMember(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "reactown", "Password1!")
	_, tokenOutsider := testutil.CreateUser(t, testDB, "reactout", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, owner.ID, "protected")

	e := echo.New()
	body := map[string]string{"emoji": "👍"}
	req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/reactions", body, tokenOutsider)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	AddReaction(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403 for non-member, got %d", rec.Code)
	}
}

func TestAddReaction_EmptyEmojiRejected(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "reactempty", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "msg")

	e := echo.New()
	body := map[string]string{"emoji": ""}
	req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/reactions", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	AddReaction(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty emoji, got %d", rec.Code)
	}
}

func TestRemoveReaction_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "remreactuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "reacted msg")

	// Add reaction first
	{
		e := echo.New()
		body := map[string]string{"emoji": "🔥"}
		req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/reactions", body, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", msg.ID))
		AddReaction(c)
	}

	// Remove reaction
	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/messages/1/reactions/🔥", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "emoji")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID), "🔥")

	RemoveReaction(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestGetReactions_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "getreactuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "get reactions")

	// Add two different reactions
	for _, emoji := range []string{"👍", "❤️"} {
		e := echo.New()
		body := map[string]string{"emoji": emoji}
		req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/reactions", body, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", msg.ID))
		AddReaction(c)
	}

	// Get reactions
	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/messages/1/reactions", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	GetReactions(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var reactions []ReactionCount
	json.NewDecoder(rec.Body).Decode(&reactions)
	if len(reactions) != 2 {
		t.Errorf("expected 2 reactions, got %d", len(reactions))
	}
}

func TestGetReactions_MarksOwnReaction(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "ownreactuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "own reaction")

	// Add a reaction as this user
	{
		e := echo.New()
		body := map[string]string{"emoji": "⭐"}
		req, rec := testutil.NewRequest(http.MethodPost, "/messages/1/reactions", body, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", msg.ID))
		AddReaction(c)
	}

	// Get reactions — should show IsMine: true
	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/messages/1/reactions", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", msg.ID))

	GetReactions(c)

	var reactions []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&reactions)
	if len(reactions) == 0 {
		t.Fatal("expected at least 1 reaction")
	}
	if reactions[0]["is_mine"] != true {
		t.Errorf("expected is_mine=true for own reaction, got %v", reactions[0]["is_mine"])
	}
}
