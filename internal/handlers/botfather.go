package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

const BotFatherID = uint(999)

// Handle BotFather commands via regular chat messages
func HandleBotFatherCommand(c echo.Context, userID uint, command, args string) error {
	switch command {
	case "/newbot":
		return createNewBot(c, userID, args)
	case "/mybots":
		return listMyBots(c, userID)
	case "/deletebot":
		return deleteBot(c, userID, args)
	case "/token":
		return regenerateToken(c, userID, args)
	case "/setcommands":
		return setBotCommands(c, userID, args)
	case "/help", "/start":
		return sendBotFatherHelp(c, userID)
	default:
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Unknown command. Use /help to see available commands.",
		})
	}
}

func createNewBot(c echo.Context, userID uint, botName string) error {
	if botName == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Please provide a bot name. Example: /newbot MyAwesomeBot",
		})
	}

	// Generate username from bot name (only a-z, 0-9, _)
	username := strings.ToLower(botName)
	username = regexp.MustCompile(`[^a-z0-9_]`).ReplaceAllString(username, "_")
	
	// Ensure it ends with _bot
	if !strings.HasSuffix(username, "_bot") {
		username += "_bot"
	}

	// Check if username already exists
	var existingBot models.Bot
	if err := database.DB.Where("username = ?", username).First(&existingBot).Error; err == nil {
		return c.JSON(http.StatusConflict, map[string]string{
			"error": "Bot username already exists. Try a different name.",
		})
	}

	// Generate random token
	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)

	bot := models.Bot{
		OwnerID:     userID,
		Name:        botName,
		Username:    username,
		Token:       token,
		Description: "",
		CreatedAt:   time.Now().Unix(),
	}

	if err := database.DB.Create(&bot).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to create bot", err, "Failed to create bot")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "✅ Bot created successfully!",
		"bot":     bot,
		"token":   token,
	})
}

func listMyBots(c echo.Context, userID uint) error {
	var bots []models.Bot
	if err := database.DB.Where("owner_id = ?", userID).Find(&bots).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to list bots", err, "Failed to list bots")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Your bots:",
		"bots":    bots,
	})
}

func deleteBot(c echo.Context, userID uint, botID string) error {
	var bot models.Bot
	if err := database.DB.Where("id = ? AND owner_id = ?", botID, userID).First(&bot).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Bot not found"})
	}

	if err := database.DB.Delete(&bot).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to delete bot", err, "Failed to delete bot")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "✅ Bot deleted successfully",
	})
}

func regenerateToken(c echo.Context, userID uint, botID string) error {
	var bot models.Bot
	if err := database.DB.Where("id = ? AND owner_id = ?", botID, userID).First(&bot).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Bot not found"})
	}

	// Generate new token
	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)

	bot.Token = token
	if err := database.DB.Save(&bot).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to regenerate token", err, "Failed to regenerate token")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "✅ New token generated",
		"token":   token,
	})
}

func setBotCommands(c echo.Context, userID uint, commandsJSON string) error {
	// Parse commands JSON (simplified - in production use proper JSON parsing)
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Commands updated (feature in development)",
	})
}

func sendBotFatherHelp(c echo.Context, userID uint) error {
	help := `
🤖 **BotFather Help**

Available commands:
/newbot - Create a new bot
/mybots - List your bots
/deletebot <bot_id> - Delete a bot
/token <bot_id> - Regenerate bot token
/setcommands <bot_id> - Set bot commands
/help - Show this help
	`

	return c.JSON(http.StatusOK, map[string]string{
		"message": help,
	})
}
