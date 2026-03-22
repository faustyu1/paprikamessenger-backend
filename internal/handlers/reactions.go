package handlers

import (
	"net/http"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

type AddReactionRequest struct {
	Emoji string `json:"emoji"`
}

type ReactionCount struct {
	Emoji   string `json:"emoji"`
	Count   int64  `json:"count"`
	IsMine  bool   `json:"is_mine"`
}

func AddReaction(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	messageID := c.Param("id")
	var message models.Message
	if err := database.DB.First(&message, messageID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Message not found"})
	}

	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", message.ChatID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	req := new(AddReactionRequest)
	if err := c.Bind(req); err != nil || req.Emoji == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	reaction := models.MessageReaction{
		MessageID: message.ID,
		UserID:    userID,
		Emoji:     req.Emoji,
		CreatedAt: time.Now().Unix(),
	}

	// Upsert — ignore duplicate
	database.DB.Where("message_id = ? AND user_id = ? AND emoji = ?", message.ID, userID, req.Emoji).
		FirstOrCreate(&reaction)

	go broadcastReaction(message.ChatID, message.ID)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func RemoveReaction(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	messageID := c.Param("id")
	emoji := c.Param("emoji")

	var message models.Message
	if err := database.DB.First(&message, messageID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Message not found"})
	}

	database.DB.Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		Delete(&models.MessageReaction{})

	go broadcastReaction(message.ChatID, message.ID)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func GetReactions(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	messageID := c.Param("id")
	var message models.Message
	if err := database.DB.First(&message, messageID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Message not found"})
	}

	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", message.ChatID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	counts := getReactionCounts(message.ID, userID)
	return c.JSON(http.StatusOK, counts)
}

func getReactionCounts(messageID uint, myUserID uint) []ReactionCount {
	type row struct {
		Emoji string
		Count int64
	}
	var rows []row
	database.DB.Model(&models.MessageReaction{}).
		Select("emoji, COUNT(*) as count").
		Where("message_id = ?", messageID).
		Group("emoji").
		Scan(&rows)

	var myReactions []models.MessageReaction
	database.DB.Where("message_id = ? AND user_id = ?", messageID, myUserID).Find(&myReactions)
	mySet := make(map[string]bool)
	for _, r := range myReactions {
		mySet[r.Emoji] = true
	}

	result := make([]ReactionCount, len(rows))
	for i, r := range rows {
		result[i] = ReactionCount{Emoji: r.Emoji, Count: r.Count, IsMine: mySet[r.Emoji]}
	}
	return result
}

func broadcastReaction(chatID uint, messageID uint) {
	var members []models.ChatMember
	database.DB.Where("chat_id = ?", chatID).Find(&members)

	type ReactionUpdate struct {
		Event     string          `json:"event"`
		MessageID uint            `json:"message_id"`
		ChatID    uint            `json:"chat_id"`
		Reactions []ReactionCount `json:"reactions"`
	}

	// Get reactions without user context for broadcast (IsMine will be re-evaluated on client)
	var rows []struct {
		Emoji string
		Count int64
	}
	database.DB.Model(&models.MessageReaction{}).
		Select("emoji, COUNT(*) as count").
		Where("message_id = ?", messageID).
		Group("emoji").
		Scan(&rows)

	reactions := make([]ReactionCount, len(rows))
	for i, r := range rows {
		reactions[i] = ReactionCount{Emoji: r.Emoji, Count: r.Count}
	}

	payload := map[string]interface{}{
		"event":      "message:reaction",
		"message_id": messageID,
		"chat_id":    chatID,
		"reactions":  reactions,
	}
	for _, m := range members {
		realtime.GlobalManager.SendToUser(m.UserID, payload)
	}
}
