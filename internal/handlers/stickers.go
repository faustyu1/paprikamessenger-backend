package handlers

import (
	"net/http"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

func GetStickerPacks(c echo.Context) error {
	var packs []models.StickerPack
	if err := database.DB.Preload("Stickers").Find(&packs).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to get sticker packs", err, "Failed to get sticker packs")
	}
	return c.JSON(http.StatusOK, packs)
}

func CreateStickerPack(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	var pack models.StickerPack
	if err := c.Bind(&pack); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	pack.CreatorID = userID
	if err := database.DB.Create(&pack).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to create sticker pack", err, "Failed to create sticker pack")
	}

	return c.JSON(http.StatusOK, pack)
}

func AddSticker(c echo.Context) error {
	var sticker models.Sticker
	if err := c.Bind(&sticker); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	if err := database.DB.Create(&sticker).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to add sticker", err, "Failed to add sticker")
	}

	return c.JSON(http.StatusOK, sticker)
}
