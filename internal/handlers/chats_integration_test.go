package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/models"
	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- CreateChat ----

func TestCreateChat_Group(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "groupowner", "Password1!")

	e := echo.New()
	body := map[string]interface{}{
		"type":  models.ChatTypeGroup,
		"title": "My Group",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats", body, token)
	c := e.NewContext(req, rec)

	CreateChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var chat map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&chat)

	if chat["title"] != "My Group" {
		t.Errorf("expected title=My Group, got %v", chat["title"])
	}
}

func TestCreateChat_Private(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "userA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "userB", "Password1!")

	e := echo.New()
	body := map[string]interface{}{
		"type":         models.ChatTypePrivate,
		"recipient_id": userB.ID,
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats", body, tokenA)
	c := e.NewContext(req, rec)
	_ = userA

	CreateChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateChat_PrivateIdempotent(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "idempA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "idempB", "Password1!")
	_ = userA

	createPrivate := func() map[string]interface{} {
		e := echo.New()
		body := map[string]interface{}{
			"type":         models.ChatTypePrivate,
			"recipient_id": userB.ID,
		}
		req, rec := testutil.NewRequest(http.MethodPost, "/chats", body, tokenA)
		c := e.NewContext(req, rec)
		CreateChat(c)
		var resp map[string]interface{}
		json.NewDecoder(rec.Body).Decode(&resp)
		return resp
	}

	first := createPrivate()
	second := createPrivate()

	// Same chat ID returned both times
	if first["id"] != second["id"] {
		t.Errorf("expected same chat ID on duplicate private chat, got %v vs %v", first["id"], second["id"])
	}
}

func TestCreateChat_Unauthorized(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	body := map[string]interface{}{"type": models.ChatTypeGroup, "title": "Group"}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats", body, "")
	c := e.NewContext(req, rec)

	CreateChat(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

// ---- GetChats ----

func TestGetChats_ReturnsUserChats(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "chatmember", "Password1!")
	testutil.CreateGroup(t, testDB, user.ID)
	testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats", nil, token)
	c := e.NewContext(req, rec)

	GetChats(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var chats []interface{}
	json.NewDecoder(rec.Body).Decode(&chats)
	if len(chats) < 2 {
		t.Errorf("expected at least 2 chats, got %d", len(chats))
	}
}

func TestGetChats_ExcludesOtherUsersChats(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "isolA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "isolB", "Password1!")
	testutil.CreateGroup(t, testDB, userB.ID) // B's chat — A should NOT see it
	testutil.CreateGroup(t, testDB, userA.ID) // A's chat
	_ = userB

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats", nil, tokenA)
	c := e.NewContext(req, rec)

	GetChats(c)

	var chats []interface{}
	json.NewDecoder(rec.Body).Decode(&chats)
	if len(chats) != 1 {
		t.Errorf("expected 1 chat (only A's), got %d", len(chats))
	}
}

// ---- GetChat ----

func TestGetChat_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "getchatuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats/"+fmt.Sprintf("%d", chat.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GetChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestGetChat_NotMember(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "chatowner", "Password1!")
	_, tokenB := testutil.CreateUser(t, testDB, "notmember", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats/1", nil, tokenB)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GetChat(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 for non-member, got %d", rec.Code)
	}
}

// ---- UpdateChat ----

func TestUpdateChat_ByAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "adminowner", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	body := map[string]string{"title": "Updated Title"}
	req, rec := testutil.NewRequest(http.MethodPut, "/chats/1", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	UpdateChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateChat_ByNonAdmin(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "chatown2", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "regularmember", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)

	e := echo.New()
	body := map[string]string{"title": "Hacked Title"}
	req, rec := testutil.NewRequest(http.MethodPut, "/chats/1", body, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	UpdateChat(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403 for regular member, got %d", rec.Code)
	}
}

// ---- DeleteChat ----

func TestDeleteChat_ByOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "delowner", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/chats/1", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	DeleteChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteChat_ByNonOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "realowner", "Password1!")
	_, tokenOther := testutil.CreateUser(t, testDB, "notowner", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/chats/1", nil, tokenOther)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	DeleteChat(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

// ---- AddChatMember ----

func TestAddChatMember_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "addowner", "Password1!")
	newMember, _ := testutil.CreateUser(t, testDB, "newmember", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	body := map[string]interface{}{"user_id": newMember.ID}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/members", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	AddChatMember(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAddChatMember_AlreadyMember(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "alreadyown", "Password1!")
	existing, _ := testutil.CreateUser(t, testDB, "alreadymem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, existing.ID)

	e := echo.New()
	body := map[string]interface{}{"user_id": existing.ID}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/members", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	AddChatMember(c)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected 409 for duplicate member, got %d", rec.Code)
	}
}

func TestAddChatMember_ToPrivateChatFails(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "pvtA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "pvtB", "Password1!")
	userC, _ := testutil.CreateUser(t, testDB, "pvtC", "Password1!")
	chat := testutil.CreatePrivateChat(t, testDB, userA.ID, userB.ID)

	e := echo.New()
	body := map[string]interface{}{"user_id": userC.ID}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/members", body, tokenA)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	AddChatMember(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for adding to private chat, got %d", rec.Code)
	}
}

// ---- LeaveChat ----

func TestLeaveChat_Member(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "leavecown", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "leavemem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/leave", nil, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	LeaveChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestLeaveChat_OwnerCannotLeave(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, tokenOwner := testutil.CreateUser(t, testDB, "ownercantleave", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/leave", nil, tokenOwner)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	LeaveChat(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for owner leaving, got %d", rec.Code)
	}
}

func TestLeaveChat_PrivateChatFails(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "leavepvtA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "leavepvtB", "Password1!")
	chat := testutil.CreatePrivateChat(t, testDB, userA.ID, userB.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/leave", nil, tokenA)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	LeaveChat(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for leaving private chat, got %d", rec.Code)
	}
}

// ---- MarkChatRead ----

func TestMarkChatRead_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "readuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	msg := testutil.CreateMessage(t, testDB, chat.ID, user.ID, "hello")

	// Set last_message_id on chat
	testDB.Model(&models.Chat{}).Where("id = ?", chat.ID).Update("last_message_id", msg.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/read", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	MarkChatRead(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

// ---- PromoteChatMember / DemoteChatMember ----

func TestPromoteChatMember_ByOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, tokenOwner := testutil.CreateUser(t, testDB, "promotown", "Password1!")
	member, _ := testutil.CreateUser(t, testDB, "promotemem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/members/2/promote", nil, tokenOwner)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", member.ID))

	PromoteChatMember(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPromoteChatMember_ByNonOwner(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, _ := testutil.CreateUser(t, testDB, "promown2", "Password1!")
	member, tokenMember := testutil.CreateUser(t, testDB, "prommem2", "Password1!")
	target, _ := testutil.CreateUser(t, testDB, "promtgt", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, member.ID, target.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/members/3/promote", nil, tokenMember)
	c := e.NewContext(req, rec)
	c.SetParamNames("id", "userId")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID), fmt.Sprintf("%d", target.ID))

	PromoteChatMember(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

// ---- MuteChat / ArchiveChat / PinChat ----

func TestMuteChat_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "muteuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	body := map[string]interface{}{"mute_until": 9999999999}
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/mute", body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	MuteChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestArchiveChat_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "archiveuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/archive", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	ArchiveChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPinChat_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "pinuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/chats/1/pin_chat", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	PinChat(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

// ---- GetChatMembers ----

func TestGetChatMembers_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	owner, token := testutil.CreateUser(t, testDB, "membersown", "Password1!")
	extra, _ := testutil.CreateUser(t, testDB, "extramem", "Password1!")
	chat := testutil.CreateGroup(t, testDB, owner.ID, extra.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/chats/1/members", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", chat.ID))

	GetChatMembers(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var members []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&members)
	if len(members) != 2 {
		t.Errorf("expected 2 members, got %d", len(members))
	}
}
