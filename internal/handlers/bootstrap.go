package handlers

import (
	"net/http"
	"time"

	"paprika-backend/internal/cache"
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

type BootstrapResponse struct {
	Me         map[string]interface{} `json:"me"`
	Chats      []ChatResponse         `json:"chats"`
	Stories    []models.Story         `json:"stories"`
	ServerTime int64                  `json:"server_time"`
}

func GetBootstrap(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	profile, err := fetchMyProfile(userID)
	if err != nil {
		return logAndReturnError(c, http.StatusNotFound, "User not found during bootstrap", err, "User not found")
	}

	chats, err := listChatsForUser(userID, false)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to load chats during bootstrap", err, "Failed to load chats")
	}

	stories, err := listActiveStories()
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to load stories during bootstrap", err, "Failed to load stories")
	}

	c.Response().Header().Set(echo.HeaderCacheControl, "private, max-age=15")
	return c.JSON(http.StatusOK, BootstrapResponse{
		Me:         profile,
		Chats:      chats,
		Stories:    stories,
		ServerTime: time.Now().Unix(),
	})
}

func fetchMyProfile(userID uint) (map[string]interface{}, error) {
	cacheKey := profileCacheKey(userID)
	var cachedProfile map[string]interface{}
	if err := cache.Get(cacheKey, &cachedProfile); err == nil {
		return cachedProfile, nil
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}

	profile := userToPublicProfile(user)
	cache.Set(cacheKey, profile, 5*time.Minute)
	return profile, nil
}

func listActiveStories() ([]models.Story, error) {
	var stories []models.Story
	result := database.DB.Preload("User").
		Where("expires_at > ?", time.Now().Unix()).
		Find(&stories)
	if result.Error != nil {
		return nil, result.Error
	}
	return stories, nil
}
