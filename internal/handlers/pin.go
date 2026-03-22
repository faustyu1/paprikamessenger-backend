package handlers

import (
	"net/http"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

type PinMessageRequest struct {
	MessageID uint `json:"message_id"`
}

func PinMessage(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}
	if member.Role != "admin" && chat.OwnerID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only admins can pin messages"})
	}

	req := new(PinMessageRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	if err := database.DB.Model(&chat).Update("pinned_message_id", req.MessageID).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to pin"})
	}

	var pinnedMsg models.Message
	database.DB.First(&pinnedMsg, req.MessageID)

	go realtime.GlobalManager.BroadcastEventToChat(chat.ID, map[string]interface{}{
		"event":           "message:pinned",
		"chat_id":         chat.ID,
		"message_id":      req.MessageID,
		"message_content": pinnedMsg.Content,
		"message_type":    pinnedMsg.Type,
	})

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func UnpinMessage(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}
	if member.Role != "admin" && chat.OwnerID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only admins can unpin messages"})
	}

	database.DB.Model(&chat).Update("pinned_message_id", nil)

	go realtime.GlobalManager.BroadcastEventToChat(chat.ID, map[string]interface{}{
		"event":   "message:unpinned",
		"chat_id": chat.ID,
	})

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func GetPinnedMessage(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	if chat.PinnedMessageID == nil {
		return c.JSON(http.StatusOK, nil)
	}

	var msg models.Message
	if err := database.DB.First(&msg, chat.PinnedMessageID).Error; err != nil {
		return c.JSON(http.StatusOK, nil)
	}

	return c.JSON(http.StatusOK, msg)
}
