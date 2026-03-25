package handlers

import (
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- RemoveChatMember ----

func TestRemoveChatMember_ByAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, tokenOwner := testutil.CreateUser(t, testDB, "removeadmin", "Password1!")
	member, _ := testutil.CreateUser(t, testDB, "removemem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/chats/%d/members/%d", chat.ID, member.ID), nil, tokenOwner)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", member.ID))

	RemoveChatMember(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRemoveChatMember_ByNonAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "removenonadmown", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "removenonadmmem", "Password1!")
	target, _ := testutil.CreateUser(t, testDB, "removetarget", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID, target.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/chats/%d/members/%d", chat.ID, target.ID), nil, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", target.ID))

	RemoveChatMember(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestRemoveChatMember_CannotRemoveOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, tokenOwner := testutil.CreateUser(t, testDB, "removeownfail", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, fmt.Sprintf("/chats/%d/members/%d", chat.ID, owner.ID), nil, tokenOwner)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", owner.ID))

	RemoveChatMember(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for removing owner, got %d", rec.Code)
	}
}

func TestRemoveChatMember_ChatNotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "removechatnotfound", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/chats/99999/members/1", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues("99999", "1")

	RemoveChatMember(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// ---- DemoteChatMember ----

func TestDemoteChatMember_ByOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, tokenOwner := testutil.CreateUser(t, testDB, "demoteowner", "Password1!")
	member, _ := testutil.CreateUser(t, testDB, "demotemem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)

	// First promote member to admin
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/members/%d/promote", chat.ID, member.ID), nil, tokenOwner)
		c := e.NewContext(req, rec)
		c.SetParamNames("id", "userId")
		c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", member.ID))
		PromoteChatMember(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("setup promote failed: %d: %s", rec.Code, rec.Body.String())
		}
	}

	// Now demote
	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/members/%d/demote", chat.ID, member.ID), nil, tokenOwner)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", member.ID))

	DemoteChatMember(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDemoteChatMember_ByNonOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "demotenotown", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "demotenotmem", "Password1!")
	target, _ := testutil.CreateUser(t, testDB, "demotetarget", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID, target.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/members/%d/demote", chat.ID, target.ID), nil, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", target.ID))

	DemoteChatMember(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestDemoteChatMember_CannotDemoteOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, tokenOwner := testutil.CreateUser(t, testDB, "demoteownself", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/chats/%d/members/%d/demote", chat.ID, owner.ID), nil, tokenOwner)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", owner.ID))

	DemoteChatMember(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for demoting owner, got %d", rec.Code)
	}
}
