package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- GenerateInviteLink ----

func TestGenerateInviteLink_ByAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "inviteowner", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/invite", chat.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GenerateInviteLink(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["invite_token"] == "" || resp["invite_token"] == nil {
		t.Errorf("expected non-empty invite_token, got %v", resp["invite_token"])
	}
}

func TestGenerateInviteLink_ByNonAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "inviteown2", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "invitemem2", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/invite", chat.ID), nil, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GenerateInviteLink(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestGenerateInviteLink_ChatNotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "invitenotfound", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/99999/invite", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	GenerateInviteLink(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// ---- RevokeInviteLink ----

func TestRevokeInviteLink_ByOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "revokeowner", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	// First generate a token
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/invite", chat.ID), nil, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", chat.ID))
		GenerateInviteLink(c)
	}

	// Now revoke
	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/chats/%d/invite", chat.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	RevokeInviteLink(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRevokeInviteLink_ByNonOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "revokenon1", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "revokenon2", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/chats/%d/invite", chat.ID), nil, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	RevokeInviteLink(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

// ---- GetChatByInvite ----

func TestGetChatByInvite_Valid(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "getchatinvite", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	// Generate invite token
	var tokenStr string
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/invite", chat.ID), nil, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", chat.ID))
		GenerateInviteLink(c)

		var resp map[string]interface{}
		json.NewDecoder(rec.Body).Decode(&resp)
		if v, ok := resp["invite_token"].(string); ok {
			tokenStr = v
		}
	}

	if tokenStr == "" {
		t.Fatal("failed to generate invite token")
	}

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/invite/"+tokenStr, nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("token")
	c.SetParamValues(tokenStr)

	GetChatByInvite(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["id"] == nil {
		t.Errorf("expected chat info in response, got %v", resp)
	}
}

func TestGetChatByInvite_InvalidToken(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/invite/badtoken", nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("token")
	c.SetParamValues("badtoken")

	GetChatByInvite(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// ---- JoinByInvite ----

func TestJoinByInvite_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, tokenOwner := testutil.CreateUser(t, testDB, "joinowner", "Password1!")
	_, tokenOutsider := testutil.CreateUser(t, testDB, "joinoutsider", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	// Generate invite token
	var tokenStr string
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/invite", chat.ID), nil, tokenOwner)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", chat.ID))
		GenerateInviteLink(c)

		var resp map[string]interface{}
		json.NewDecoder(rec.Body).Decode(&resp)
		if v, ok := resp["invite_token"].(string); ok {
			tokenStr = v
		}
	}

	if tokenStr == "" {
		t.Fatal("failed to generate invite token")
	}

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/invite/"+tokenStr+"/join", nil, tokenOutsider)
	c := e.NewContext(req, rec)
	c.SetParamNames("token")
	c.SetParamValues(tokenStr)

	JoinByInvite(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestJoinByInvite_AlreadyMember(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, tokenOwner := testutil.CreateUser(t, testDB, "joinamowner", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	// Generate invite token
	var tokenStr string
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/invite", chat.ID), nil, tokenOwner)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", chat.ID))
		GenerateInviteLink(c)

		var resp map[string]interface{}
		json.NewDecoder(rec.Body).Decode(&resp)
		if v, ok := resp["invite_token"].(string); ok {
			tokenStr = v
		}
	}

	if tokenStr == "" {
		t.Fatal("failed to generate invite token")
	}

	// Owner tries to join their own chat
	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/invite/"+tokenStr+"/join", nil, tokenOwner)
	c := e.NewContext(req, rec)
	c.SetParamNames("token")
	c.SetParamValues(tokenStr)

	JoinByInvite(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["already_member"] != true {
		t.Errorf("expected already_member=true, got %v", resp["already_member"])
	}
}

func TestJoinByInvite_InvalidToken(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "joinbadtoken", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/invite/badtoken/join", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("token")
	c.SetParamValues("badtoken")

	JoinByInvite(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
