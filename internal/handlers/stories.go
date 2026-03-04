package handlers

import (
	"net/http"
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	"time"

	"github.com/labstack/echo/v4"
)

type CreateStoryRequest struct {
	MediaURL  string `json:"media_url"`
	MediaType string `json:"media_type"`
	Caption   string `json:"caption"`
}

func CreateStory(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	req := new(CreateStoryRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	story := models.Story{
		UserID:    userID,
		MediaURL:  req.MediaURL,
		MediaType: req.MediaType,
		Caption:   req.Caption,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}

	if result := database.DB.Create(&story); result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	// Load user info for response
	database.DB.Preload("User").First(&story, story.ID)

	return c.JSON(http.StatusOK, story)
}

func GetStories(c echo.Context) error {
	var stories []models.Story
	
	// Get active stories with user info
	result := database.DB.Preload("User").Where("expires_at > ?", time.Now().Unix()).Find(&stories)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	return c.JSON(http.StatusOK, stories)
}
