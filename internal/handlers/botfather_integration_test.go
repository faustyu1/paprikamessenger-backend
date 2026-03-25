package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// helper: create a bot via CreateBot handler, return bot ID and token
func createTestBot(t *testing.T, name, username string) (uint, string) {
	t.Helper()
	e := echo.New()
	body := map[string]interface{}{"name": name, "username": username}
	req, rec := testutil.NewRequest(http.MethodPost, "/bots", body, "")
	c := e.NewContext(req, rec)
	CreateBot(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("createTestBot: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	id := uint(resp["bot_id"].(float64))
	token := resp["token"].(string)
	return id, token
}

func TestHandleBotFatherCommand_Help(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
	c := e.NewContext(req, rec)

	HandleBotFatherCommand(c, 1, "/help", "")

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["message"] == "" {
		t.Error("expected non-empty help message")
	}
}

func TestHandleBotFatherCommand_Start(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
	c := e.NewContext(req, rec)

	HandleBotFatherCommand(c, 1, "/start", "")

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

func TestHandleBotFatherCommand_Unknown(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
	c := e.NewContext(req, rec)

	HandleBotFatherCommand(c, 1, "/unknown_cmd", "")

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 for unknown command, got %d", rec.Code)
	}
	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["message"] == "" {
		t.Error("expected unknown-command message")
	}
}

func TestCreateNewBot_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botowner1", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
	c := e.NewContext(req, rec)

	HandleBotFatherCommand(c, user.ID, "/newbot", "AwesomeBot")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["token"] == nil || resp["token"] == "" {
		t.Error("expected token in create-bot response")
	}
}

func TestCreateNewBot_EmptyName(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botowner2", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
	c := e.NewContext(req, rec)

	HandleBotFatherCommand(c, user.ID, "/newbot", "")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty bot name, got %d", rec.Code)
	}
}

func TestCreateNewBot_Duplicate(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botowner3", "Password1!")

	call := func() int {
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
		c := e.NewContext(req, rec)
		HandleBotFatherCommand(c, user.ID, "/newbot", "DupeBot")
		return rec.Code
	}

	if code := call(); code != http.StatusOK {
		t.Fatalf("first create: expected 200, got %d", code)
	}
	if code := call(); code != http.StatusConflict {
		t.Errorf("second create: expected 409, got %d", code)
	}
}

func TestListMyBots_Empty(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botlistuser1", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/", nil, "")
	c := e.NewContext(req, rec)

	HandleBotFatherCommand(c, user.ID, "/mybots", "")

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	bots := resp["bots"].([]interface{})
	if len(bots) != 0 {
		t.Errorf("expected empty bots list, got %d", len(bots))
	}
}

func TestListMyBots_WithBots(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botlistuser2", "Password1!")

	// Create two bots
	for _, name := range []string{"BotAlpha", "BotBeta"} {
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
		c := e.NewContext(req, rec)
		HandleBotFatherCommand(c, user.ID, "/newbot", name)
		if rec.Code != http.StatusOK {
			t.Fatalf("create %s: expected 200, got %d", name, rec.Code)
		}
	}

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/", nil, "")
	c := e.NewContext(req, rec)
	HandleBotFatherCommand(c, user.ID, "/mybots", "")

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	bots := resp["bots"].([]interface{})
	if len(bots) != 2 {
		t.Errorf("expected 2 bots, got %d", len(bots))
	}
}

func TestDeleteBot_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botdeluser1", "Password1!")

	// Create bot via HandleBotFatherCommand to get its DB id
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
		c := e.NewContext(req, rec)
		HandleBotFatherCommand(c, user.ID, "/newbot", "DelBot")
		if rec.Code != http.StatusOK {
			t.Fatalf("create bot failed: %d", rec.Code)
		}
	}

	// Get bot ID from list
	var botID string
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodGet, "/", nil, "")
		c := e.NewContext(req, rec)
		HandleBotFatherCommand(c, user.ID, "/mybots", "")
		var resp map[string]interface{}
		json.NewDecoder(rec.Body).Decode(&resp)
		bots := resp["bots"].([]interface{})
		if len(bots) == 0 {
			t.Fatal("no bots found")
		}
		bot := bots[0].(map[string]interface{})
		botID = fmt.Sprintf("%.0f", bot["id"].(float64))
	}

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/", nil, "")
	c := e.NewContext(req, rec)
	HandleBotFatherCommand(c, user.ID, "/deletebot", botID)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteBot_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botdeluser2", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodDelete, "/", nil, "")
	c := e.NewContext(req, rec)
	HandleBotFatherCommand(c, user.ID, "/deletebot", "99999")

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestRegenerateToken_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botregenuser1", "Password1!")

	// Create bot
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
		c := e.NewContext(req, rec)
		HandleBotFatherCommand(c, user.ID, "/newbot", "RegenBot")
		if rec.Code != http.StatusOK {
			t.Fatalf("create bot failed: %d", rec.Code)
		}
	}

	// Get bot ID
	var botID string
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodGet, "/", nil, "")
		c := e.NewContext(req, rec)
		HandleBotFatherCommand(c, user.ID, "/mybots", "")
		var resp map[string]interface{}
		json.NewDecoder(rec.Body).Decode(&resp)
		bots := resp["bots"].([]interface{})
		bot := bots[0].(map[string]interface{})
		botID = fmt.Sprintf("%.0f", bot["id"].(float64))
	}

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
	c := e.NewContext(req, rec)
	HandleBotFatherCommand(c, user.ID, "/token", botID)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["token"] == nil || resp["token"] == "" {
		t.Error("expected new token in response")
	}
}

func TestRegenerateToken_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "botregenuser2", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
	c := e.NewContext(req, rec)
	HandleBotFatherCommand(c, user.ID, "/token", "99999")

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestSetBotCommands(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/", nil, "")
	c := e.NewContext(req, rec)
	HandleBotFatherCommand(c, 1, "/setcommands", `[{"command":"start","description":"Start"}]`)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}
