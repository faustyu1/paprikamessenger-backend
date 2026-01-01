package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

type CreateBotRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
}

// CreateBot allows a user to create a new bot and get a token
func CreateBot(c echo.Context) error {
	// Get User ID from context (set by auth middleware)
	// For prototype, we'll assume a dummy user if auth middleware isn't fully protecting this yet
	// or extract from simplified generic claim logic
	// In real app: user := c.Get("user").(*jwt.Token)
	userID := uint(1) // Placeholder

	req := new(CreateBotRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Generate Token
	tokenBytes := make([]byte, 16)
	rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)

	bot := models.Bot{
		Name:     req.Name,
		Username: req.Username,
		Token:    token,
		OwnerID:  userID,
	}

	if result := database.DB.Create(&bot); result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"bot_id": bot.ID,
		"token":  bot.Token,
	})
}

// BotWebhook is the endpoint where Telegram-like updates would be sent if using webhooks
// OR acts as the endpoint for the Client to "send" a message to a bot
func BotWebhook(c echo.Context) error {
	token := c.Param("token")
	
	// Validate token exists in DB
	var bot models.Bot
	if result := database.DB.Where("token = ?", token).First(&bot); result.Error != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid bot token"})
	}

	// Process Update (Mock)
	return c.JSON(http.StatusOK, map[string]string{"status": "captured"})
}
