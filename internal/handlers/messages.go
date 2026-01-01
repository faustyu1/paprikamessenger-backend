package handlers

import (
	"net/http"
	"strconv"
	
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	
	"github.com/labstack/echo/v4"
	"time"
)

type SendMessageRequest struct {
	Content string `json:"content"`
	Type    string `json:"type"`
}

func SendMessage(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	// Handle system chat alias
	chatIDParam := c.Param("id")
	var chatID uint64
	var parseErr error
	
	if chatIDParam == "paprika_system" {
		chatID = 1 // Assume System Chat is ID 1
		// Ensure it exists (lazy creation for prototype)
		var sysChat models.Chat
		if err := database.DB.First(&sysChat, 1).Error; err != nil {
			sysChat = models.Chat{
				ID: 1, 
				Type: models.ChatTypeChannel, 
				Title: "Paprika System", 
				Description: "Official updates",
			}
			database.DB.Create(&sysChat)
		}
	} else {
		chatID, parseErr = strconv.ParseUint(chatIDParam, 10, 64)
		if parseErr != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid chat ID"})
		}
	}

	req := new(SendMessageRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Verify user is in chat (Skip for prototype or implement check)
	// Simple check: does chat exist?
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	message := models.Message{
		ChatID:   uint(chatID),
		SenderID: userID,
		Content:  req.Content,
		Type:     req.Type,
		Status:   "sent",
	}

	if result := database.DB.Create(&message); result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}
	
	// Update Chat's last message info
	database.DB.Model(&models.Chat{}).Where("id = ?", chatID).Updates(map[string]interface{}{
		"last_message_id":      message.ID,
		"last_message_preview": message.Content, // Truncate if long?
		"last_message_at":      time.Now().Unix(),
		"updated_at":           time.Now().Unix(),
	})

	// Trigger WebSocket Broadcast? (TODO)

	return c.JSON(http.StatusOK, message)
}

func GetChatMessages(c echo.Context) error {
	_, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatIDParam := c.Param("id")
	var chatID uint64
	if chatIDParam == "paprika_system" {
		chatID = 1
	} else {
		id, err := strconv.ParseUint(chatIDParam, 10, 64)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid chat ID"})
		}
		chatID = id
	}

	// Pagination params
	limit := 50
	offset := 0
	
	var messages []models.Message
	
	// Check permissions? (Skip for prototype: assumes if you know ID you can read)
	
	if result := database.DB.Where("chat_id = ?", chatID).Order("created_at desc").Limit(limit).Offset(offset).Find(&messages); result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}
	
	// Reverse to chronological order if needed, or client handles it
	
	return c.JSON(http.StatusOK, messages)
}
