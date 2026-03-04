package handlers

import (
	"net/http"
	"path/filepath"

	"paprika-backend/internal/database"
	"paprika-backend/internal/media"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

func CreateStickerPackByUser(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	name := c.FormValue("name")
	title := c.FormValue("title")

	if name == "" || title == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name and title required"})
	}

	pack := models.StickerPack{
		Name:       name,
		Title:      title,
		CreatorID:  userID,
		IsOfficial: false,
	}

	if err := database.DB.Create(&pack).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to create sticker pack", err, "Failed to create sticker pack")
	}

	return c.JSON(http.StatusOK, pack)
}

func UploadSticker(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	packID := c.FormValue("pack_id")
	emoji := c.FormValue("emoji")

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File required"})
	}

	// Verify user owns pack
	var pack models.StickerPack
	if err := database.DB.Where("id = ? AND creator_id = ?", packID, userID).First(&pack).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Pack not found or access denied"})
	}

	// Upload to S3 using existing media service
	filename, err := media.SaveFile(file)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to upload file: " + err.Error()})
	}

	// Get full S3 URL
	fileURL, err := media.GetPresignedURL(filename)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to get file URL: " + err.Error()})
	}

	sticker := models.Sticker{
		PackID:   pack.ID,
		FileURL:  fileURL,
		Emoji:    emoji,
		Width:    512,
		Height:   512,
		FileSize: int(file.Size),
	}

	if err := database.DB.Create(&sticker).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to save sticker", err, "Failed to save sticker")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"sticker": sticker,
		"message": "Sticker uploaded successfully",
	})
}

func UploadGif(c echo.Context) error {
	_, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File required"})
	}

	// Verify it's a GIF
	if filepath.Ext(file.Filename) != ".gif" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Only GIF files allowed"})
	}

	// Upload to S3
	filename, err := media.SaveFile(file)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to upload file: " + err.Error()})
	}

	fileURL, err := media.GetPresignedURL(filename)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to get file URL: " + err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"url":     fileURL,
		"message": "GIF uploaded successfully",
	})
}

func UploadVoiceMessage(c echo.Context) error {
	_, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File required"})
	}

	// Upload to S3
	filename, err := media.SaveFile(file)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to upload file: " + err.Error()})
	}

	fileURL, err := media.GetPresignedURL(filename)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to get file URL: " + err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"url":     fileURL,
		"message": "Voice message uploaded successfully",
	})
}

func UploadVideoCircle(c echo.Context) error {
	_, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File required"})
	}

	// Upload to S3
	filename, err := media.SaveFile(file)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to upload file: " + err.Error()})
	}

	fileURL, err := media.GetPresignedURL(filename)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to get file URL: " + err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"url":     fileURL,
		"message": "Video circle uploaded successfully",
	})
}
