package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

func GenerateInviteLink(c echo.Context) error {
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
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only admins can generate invite links"})
	}

	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to generate token"})
	}
	tokenStr := hex.EncodeToString(token)

	if err := database.DB.Model(&chat).Update("invite_token", tokenStr).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to save token"})
	}

	return c.JSON(http.StatusOK, map[string]string{"invite_token": tokenStr})
}

func RevokeInviteLink(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	if chat.OwnerID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only owner can revoke invite link"})
	}

	database.DB.Model(&chat).Update("invite_token", nil)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func GetChatByInvite(c echo.Context) error {
	token := c.Param("token")
	var chat models.Chat
	if err := database.DB.Where("invite_token = ?", token).First(&chat).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Invalid invite link"})
	}

	var count int64
	database.DB.Model(&models.ChatMember{}).Where("chat_id = ?", chat.ID).Count(&count)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":            chat.ID,
		"title":         chat.Title,
		"description":   chat.Description,
		"avatar":        chat.Avatar,
		"members_count": count,
	})
}

func JoinByInvite(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	token := c.Param("token")
	var chat models.Chat
	if err := database.DB.Where("invite_token = ?", token).First(&chat).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Invalid invite link"})
	}

	// Check if already member
	var existing models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&existing).Error; err == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{"chat_id": chat.ID, "already_member": true})
	}

	member := models.ChatMember{ChatID: chat.ID, UserID: userID, Role: "member"}
	if err := database.DB.Create(&member).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to join"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{"chat_id": chat.ID})
}
