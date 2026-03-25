package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"paprika-backend/internal/models"
	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// ---- CreateStory ----

func TestCreateStory_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "storyowner", "Password1!")

	e := echo.New()
	body := map[string]interface{}{
		"media_url":  "http://x.com/img.jpg",
		"media_type": "image",
		"caption":    "My story",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/stories", body, token)
	c := e.NewContext(req, rec)

	CreateStory(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["id"] == nil {
		t.Errorf("expected story ID in response, got %v", resp)
	}
}

func TestCreateStory_Unauthorized(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	body := map[string]interface{}{
		"media_url":  "http://x.com/img.jpg",
		"media_type": "image",
		"caption":    "Unauthorized story",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/stories", body, "")
	c := e.NewContext(req, rec)

	CreateStory(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

// ---- GetStories ----

func TestGetStories_Empty(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/stories", nil, "")
	c := e.NewContext(req, rec)

	GetStories(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var stories []interface{}
	json.NewDecoder(rec.Body).Decode(&stories)
	if len(stories) != 0 {
		t.Errorf("expected empty array, got %d stories", len(stories))
	}
}

func TestGetStories_ReturnsActive(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "storyactive", "Password1!")

	// Create a story via the handler so expires_at is set correctly
	{
		e := echo.New()
		body := map[string]interface{}{
			"media_url":  "http://x.com/active.jpg",
			"media_type": "image",
			"caption":    "Active story",
		}
		req, rec := testutil.NewRequest(http.MethodPost, "/stories", body, token)
		c := e.NewContext(req, rec)
		CreateStory(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("setup CreateStory failed: %d: %s", rec.Code, rec.Body.String())
		}
	}
	_ = user

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/stories", nil, "")
	c := e.NewContext(req, rec)

	GetStories(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var stories []interface{}
	json.NewDecoder(rec.Body).Decode(&stories)
	if len(stories) < 1 {
		t.Errorf("expected at least 1 story, got %d", len(stories))
	}
}

func TestGetStories_ExcludesExpired(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _ := testutil.CreateUser(t, testDB, "storyexpired", "Password1!")

	// Insert an already-expired story directly
	story := models.Story{
		UserID:    user.ID,
		MediaURL:  "x",
		MediaType: "image",
		ExpiresAt: 1, // Far in the past
		CreatedAt: time.Now(),
	}
	testDB.Create(&story)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/stories", nil, "")
	c := e.NewContext(req, rec)

	GetStories(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var stories []interface{}
	json.NewDecoder(rec.Body).Decode(&stories)
	if len(stories) != 0 {
		t.Errorf("expected 0 stories (expired excluded), got %d", len(stories))
	}
}
