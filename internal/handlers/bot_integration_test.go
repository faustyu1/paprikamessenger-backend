package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- CreateBot ----

func TestCreateBot_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	e := echo.New()
	body := map[string]interface{}{
		"name":     "MyBot",
		"username": "mybot",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/bots", body, "")
	c := e.NewContext(req, rec)

	CreateBot(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["bot_id"] == nil {
		t.Errorf("expected bot_id in response, got %v", resp)
	}
	if resp["token"] == nil || resp["token"] == "" {
		t.Errorf("expected token in response, got %v", resp)
	}
}

// ---- BotWebhook ----

func TestBotWebhook_ValidToken(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	// Create a bot first
	var botToken string
	{
		e := echo.New()
		body := map[string]interface{}{
			"name":     "WebhookBot",
			"username": "webhookbot",
		}
		req, rec := testutil.NewRequest(http.MethodPost, "/bots", body, "")
		c := e.NewContext(req, rec)
		CreateBot(c)

		if rec.Code != http.StatusOK {
			t.Fatalf("setup CreateBot failed: %d: %s", rec.Code, rec.Body.String())
		}

		var resp map[string]interface{}
		json.NewDecoder(rec.Body).Decode(&resp)
		if v, ok := resp["token"].(string); ok {
			botToken = v
		}
	}

	if botToken == "" {
		t.Fatal("failed to get bot token from CreateBot")
	}

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/bots/webhook/"+botToken, nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("token")
	c.SetParamValues(botToken)

	BotWebhook(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestBotWebhook_InvalidToken(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/bots/webhook/badtoken", nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("token")
	c.SetParamValues("badtoken")

	BotWebhook(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}
