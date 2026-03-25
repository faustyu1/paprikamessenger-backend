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

// ---- GetStickerPacks ----

func TestGetStickerPacks_Empty(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/stickers/packs", nil, "")
	c := e.NewContext(req, rec)

	GetStickerPacks(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var packs []interface{}
	json.NewDecoder(rec.Body).Decode(&packs)
	if len(packs) != 0 {
		t.Errorf("expected empty array, got %d packs", len(packs))
	}
}

func TestGetStickerPacks_ReturnsList(t *testing.T) {
	requireDB(t)
	clean(t)

	pack := models.StickerPack{
		Name:       "testpack",
		Title:      "Test Pack",
		IsOfficial: true,
		CreatedAt:  time.Now().Unix(),
	}
	testDB.Create(&pack)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/stickers/packs", nil, "")
	c := e.NewContext(req, rec)

	GetStickerPacks(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var packs []interface{}
	json.NewDecoder(rec.Body).Decode(&packs)
	if len(packs) < 1 {
		t.Errorf("expected at least 1 pack, got %d", len(packs))
	}
}

// ---- CreateStickerPack ----

func TestCreateStickerPack_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "stickerowner", "Password1!")

	e := echo.New()
	body := map[string]interface{}{
		"name":        "pack1",
		"title":       "Pack 1",
		"is_official": true,
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/stickers/packs", body, token)
	c := e.NewContext(req, rec)

	CreateStickerPack(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["id"] == nil {
		t.Errorf("expected pack ID in response, got %v", resp)
	}
}

func TestCreateStickerPack_Unauthorized(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	body := map[string]interface{}{
		"name":  "unauth",
		"title": "Unauthorized Pack",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/stickers/packs", body, "")
	c := e.NewContext(req, rec)

	CreateStickerPack(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

// ---- AddSticker ----

func TestAddSticker_Success(t *testing.T) {
	requireDB(t)
	clean(t)

	// Create a sticker pack first
	pack := models.StickerPack{
		Name:      "addstickpack",
		Title:     "Add Sticker Pack",
		CreatedAt: time.Now().Unix(),
	}
	testDB.Create(&pack)

	e := echo.New()
	body := map[string]interface{}{
		"pack_id":  pack.ID,
		"file_url": "http://x.com/s.png",
		"emoji":    "😀",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/stickers", body, "")
	c := e.NewContext(req, rec)

	AddSticker(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["id"] == nil {
		t.Errorf("expected sticker ID in response, got %v", resp)
	}
}
