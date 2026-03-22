package handlers

import (
	"net/http"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

type EditMessageRequest struct {
	Content string `json:"content"`
}

type ForwardMessageRequest struct {
	ToChatID uint `json:"to_chat_id"`
}

func EditMessage(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	messageID := c.Param("id")

	var message models.Message
	if err := database.DB.First(&message, messageID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Message not found"})
	}

	// Only sender can edit
	if message.SenderID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "You can only edit your own messages"})
	}

	req := new(EditMessageRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	now := time.Now()
	message.Content = req.Content
	message.EditedAt = &[]int64{now.Unix()}[0]

	if err := database.DB.Save(&message).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to edit message", err, "Failed to edit message")
	}

	// Broadcast edit via WebSocket
	go realtime.GlobalManager.BroadcastToChat(message.ChatID, message)

	return c.JSON(http.StatusOK, message)
}

func DeleteMessage(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	messageID := c.Param("id")
	deleteForEveryone := c.QueryParam("for_everyone") == "true"

	var message models.Message
	if err := database.DB.First(&message, messageID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Message not found"})
	}

	// Only sender can delete
	if message.SenderID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "You can only delete your own messages"})
	}

	// Check if can delete for everyone (within 48 hours)
	if deleteForEveryone {
		if time.Since(time.Unix(message.CreatedAt, 0)) > 48*time.Hour {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Can only delete for everyone within 48 hours"})
		}
	}

	if err := database.DB.Delete(&message).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to delete message", err, "Failed to delete message")
	}

	// Broadcast deletion to all chat members
	go realtime.GlobalManager.BroadcastEventToChat(message.ChatID, map[string]interface{}{
		"event":      "message:deleted",
		"message_id": message.ID,
		"chat_id":    message.ChatID,
	})

	return c.JSON(http.StatusOK, map[string]string{"status": "deleted"})
}

func ForwardMessage(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	messageID := c.Param("id")

	var originalMessage models.Message
	if err := database.DB.First(&originalMessage, messageID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Message not found"})
	}

	req := new(ForwardMessageRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Verify user has access to the original message's chat
	var sourceMember models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", originalMessage.ChatID, userID).First(&sourceMember).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied to source chat"})
	}

	// Verify user is a member of destination chat
	var destMember models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", req.ToChatID, userID).First(&destMember).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied to destination chat"})
	}

	// Create forwarded message
	forwardedMessage := models.Message{
		ChatID:              req.ToChatID,
		SenderID:            userID,
		Content:             originalMessage.Content,
		Type:                originalMessage.Type,
		Status:              "sent",
		CreatedAt:           time.Now().Unix(),
		UpdatedAt:           time.Now().Unix(),
		ForwardedFromUserID: &originalMessage.SenderID,
		ForwardedFromChatID: &originalMessage.ChatID,
	}

	if err := database.DB.Create(&forwardedMessage).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to forward message", err, "Failed to forward message")
	}

	// Update chat last message
	database.DB.Model(&models.Chat{}).Where("id = ?", req.ToChatID).Updates(map[string]interface{}{
		"last_message_id":      forwardedMessage.ID,
		"last_message_preview": forwardedMessage.Content,
		"last_message_at":      time.Now().Unix(),
		"updated_at":           time.Now().Unix(),
	})

	// Broadcast via WebSocket
	go realtime.GlobalManager.BroadcastToChat(req.ToChatID, forwardedMessage)

	return c.JSON(http.StatusOK, forwardedMessage)
}
