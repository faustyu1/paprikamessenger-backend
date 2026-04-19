package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/middleware"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

type V1InviteInfo struct {
	ID           uint   `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description,omitempty"`
	Avatar       string `json:"avatar,omitempty"`
	MembersCount int64  `json:"members_count"`
}

func V1GenerateInviteLink(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	chat, member, err := loadChatAndMember(c.Param("id"), userID)
	if err != nil {
		return v1Error(c, http.StatusNotFound, "DIALOG_NOT_FOUND", "Dialog not found")
	}
	if member.Role != "admin" && chat.OwnerID != userID {
		return v1Error(c, http.StatusForbidden, "INVITE_ACCESS_DENIED", "Only admins can generate invite links")
	}

	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return v1Error(c, http.StatusInternalServerError, "INVITE_TOKEN_FAILED", "Failed to generate invite token")
	}
	tokenStr := hex.EncodeToString(token)

	if err := database.DB.Model(&chat).Update("invite_token", tokenStr).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "INVITE_SAVE_FAILED", "Failed to save invite token")
	}

	return v1OK(c, map[string]interface{}{"invite_link": tokenStr})
}

func V1RevokeInviteLink(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	var chat models.Chat
	if err := database.DB.First(&chat, c.Param("id")).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "DIALOG_NOT_FOUND", "Dialog not found")
	}
	if chat.OwnerID != userID {
		return v1Error(c, http.StatusForbidden, "INVITE_REVOKE_DENIED", "Only owner can revoke invite link")
	}

	database.DB.Model(&chat).Update("invite_token", nil)
	return v1OK(c, map[string]interface{}{"revoked": true})
}

func V1GetChatByInvite(c echo.Context) error {
	info, err := inviteInfoByToken(c.Param("token"))
	if err != nil {
		return v1Error(c, http.StatusNotFound, "INVITE_NOT_FOUND", "Invalid invite link")
	}

	return v1OK(c, info)
}

func V1JoinByInvite(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	token := c.Param("token")
	var chat models.Chat
	if err := database.DB.Where("invite_token = ?", token).First(&chat).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "INVITE_NOT_FOUND", "Invalid invite link")
	}

	var existing models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&existing).Error; err == nil {
		return v1OK(c, map[string]interface{}{"dialog_id": chat.ID, "already_member": true})
	}

	member := models.ChatMember{ChatID: chat.ID, UserID: userID, Role: "member"}
	if err := database.DB.Create(&member).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "INVITE_JOIN_FAILED", "Failed to join dialog")
	}

	broadcastV1Update(chat.ID, "dialog.updated", map[string]interface{}{"dialog_id": chat.ID}, existingOrNow(chat.UpdatedAt, chat.LastMessageAt))
	return v1OK(c, map[string]interface{}{"dialog_id": chat.ID, "already_member": false})
}

func V1GetReactions(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	messageID := c.Param("id")
	var message models.Message
	if err := database.DB.First(&message, messageID).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "MESSAGE_NOT_FOUND", "Message not found")
	}

	if !userInChat(userID, message.ChatID) {
		return v1Error(c, http.StatusForbidden, "DIALOG_ACCESS_DENIED", "Access denied")
	}

	return v1OK(c, map[string]interface{}{"reactions": getReactionCounts(message.ID, userID)})
}

func V1AddReaction(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	messageID := c.Param("id")
	var message models.Message
	if err := database.DB.First(&message, messageID).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "MESSAGE_NOT_FOUND", "Message not found")
	}
	if !userInChat(userID, message.ChatID) {
		return v1Error(c, http.StatusForbidden, "DIALOG_ACCESS_DENIED", "Access denied")
	}

	req := new(AddReactionRequest)
	if err := c.Bind(req); err != nil || req.Emoji == "" {
		return v1Error(c, http.StatusBadRequest, "INVALID_REACTION_REQUEST", "Invalid request")
	}

	reaction := models.MessageReaction{
		MessageID: message.ID,
		UserID:    userID,
		Emoji:     req.Emoji,
		CreatedAt: time.Now().Unix(),
	}
	database.DB.Where("message_id = ? AND user_id = ? AND emoji = ?", message.ID, userID, req.Emoji).FirstOrCreate(&reaction)

	counts := getReactionCounts(message.ID, userID)
	realtime.GlobalManager.BroadcastEventToChat(message.ChatID, map[string]interface{}{
		"event":      "message:reaction",
		"message_id": message.ID,
		"chat_id":    message.ChatID,
		"reactions":  counts,
	})

	return v1OK(c, map[string]interface{}{"reactions": counts})
}

func V1RemoveReaction(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	messageID := c.Param("id")
	var message models.Message
	if err := database.DB.First(&message, messageID).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "MESSAGE_NOT_FOUND", "Message not found")
	}

	database.DB.Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, c.Param("emoji")).Delete(&models.MessageReaction{})
	counts := getReactionCounts(message.ID, userID)
	realtime.GlobalManager.BroadcastEventToChat(message.ChatID, map[string]interface{}{
		"event":      "message:reaction",
		"message_id": message.ID,
		"chat_id":    message.ChatID,
		"reactions":  counts,
	})

	return v1OK(c, map[string]interface{}{"reactions": counts})
}

func inviteInfoByToken(token string) (V1InviteInfo, error) {
	var chat models.Chat
	if err := database.DB.Where("invite_token = ?", token).First(&chat).Error; err != nil {
		return V1InviteInfo{}, err
	}

	var count int64
	database.DB.Model(&models.ChatMember{}).Where("chat_id = ?", chat.ID).Count(&count)
	return V1InviteInfo{
		ID:           chat.ID,
		Title:        chat.Title,
		Description:  chat.Description,
		Avatar:       chat.Avatar,
		MembersCount: count,
	}, nil
}

func loadChatAndMember(chatID string, userID uint) (models.Chat, models.ChatMember, error) {
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return models.Chat{}, models.ChatMember{}, err
	}
	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&member).Error; err != nil {
		return models.Chat{}, models.ChatMember{}, err
	}
	return chat, member, nil
}

func existingOrNow(values ...int64) int64 {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return time.Now().Unix()
}
