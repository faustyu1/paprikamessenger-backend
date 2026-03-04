package handlers

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/fcm"
	"paprika-backend/internal/logger"
	"paprika-backend/internal/models"

	"go.uber.org/zap"
)

// sendMessageNotifications sends push notifications to all chat members except the sender
func sendMessageNotifications(chatID uint, senderID uint, messageID uint, messageText string, chatTitle string) {
	if !fcm.IsEnabled() {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get sender info
	var sender models.User
	if err := database.DB.First(&sender, senderID).Error; err != nil {
		logger.Log.Error("Failed to get sender info for notifications",
			zap.Error(err),
			zap.Uint("sender_id", senderID))
		return
	}

	senderName := sender.FirstName
	if senderName == "" {
		senderName = sender.Username
	}
	if sender.LastName != "" {
		senderName += " " + sender.LastName
	}

	// Get all chat members except sender
	var members []models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id != ?", chatID, senderID).
		Find(&members).Error; err != nil {
		logger.Log.Error("Failed to get chat members for notifications",
			zap.Error(err),
			zap.Uint("chat_id", chatID))
		return
	}

	if len(members) == 0 {
		return
	}

	// Get FCM tokens for all members
	var userIDs []uint
	for _, member := range members {
		userIDs = append(userIDs, member.UserID)
	}

	var users []models.User
	if err := database.DB.Where("id IN ? AND fcm_token != ''", userIDs).
		Find(&users).Error; err != nil {
		logger.Log.Error("Failed to get users with FCM tokens",
			zap.Error(err))
		return
	}

	if len(users) == 0 {
		logger.Log.Debug("No users with FCM tokens found")
		return
	}

	// Truncate message preview
	messagePreview := messageText
	if len(messagePreview) > 100 {
		messagePreview = messagePreview[:97] + "..."
	}

	// Prepare notification data
	data := map[string]string{
		"type":          "new_message",
		"chat_id":       strconv.FormatUint(uint64(chatID), 10),
		"chat_title":    chatTitle,
		"sender_id":     strconv.FormatUint(uint64(senderID), 10),
		"sender_name":   senderName,
		"sender_avatar": sender.Avatar,
		"message_id":    strconv.FormatUint(uint64(messageID), 10),
		"message_text":  messagePreview,
	}

	// Send to each user
	var tokens []string
	for _, user := range users {
		tokens = append(tokens, user.FCMToken)
	}

	// Send multicast
	_, err := fcm.SendMulticast(ctx, tokens, data)
	if err != nil {
		logger.Log.Error("Failed to send FCM multicast",
			zap.Error(err),
			zap.Uint("chat_id", chatID))
	}
}

// sendTypingNotification sends typing indicator to chat members
func sendTypingNotification(chatID uint, userID uint, isTyping bool) {
	if !fcm.IsEnabled() {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get all chat members except sender
	var members []models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id != ?", chatID, userID).
		Find(&members).Error; err != nil {
		return
	}

	if len(members) == 0 {
		return
	}

	// Get FCM tokens
	var userIDs []uint
	for _, member := range members {
		userIDs = append(userIDs, member.UserID)
	}

	var users []models.User
	if err := database.DB.Where("id IN ? AND fcm_token != ''", userIDs).
		Find(&users).Error; err != nil {
		return
	}

	var tokens []string
	for _, user := range users {
		tokens = append(tokens, user.FCMToken)
	}

	if len(tokens) == 0 {
		return
	}

	data := map[string]string{
		"type":       "typing",
		"chat_id":    strconv.FormatUint(uint64(chatID), 10),
		"user_id":    strconv.FormatUint(uint64(userID), 10),
		"is_typing":  fmt.Sprintf("%t", isTyping),
	}

	fcm.SendMulticast(ctx, tokens, data)
}

// sendMessageReadNotification notifies sender that their message was read
func sendMessageReadNotification(chatID uint, readerID uint) {
	if !fcm.IsEnabled() {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get the last message in this chat that was not sent by reader
	var message models.Message
	if err := database.DB.Where("chat_id = ? AND sender_id != ?", chatID, readerID).
		Order("created_at DESC").
		First(&message).Error; err != nil {
		return
	}

	// Get sender's FCM token
	var sender models.User
	if err := database.DB.Where("id = ? AND fcm_token != ''", message.SenderID).
		First(&sender).Error; err != nil {
		return
	}

	if sender.FCMToken == "" {
		return
	}

	data := map[string]string{
		"type":    "message_read",
		"chat_id": strconv.FormatUint(uint64(chatID), 10),
	}

	fcm.SendNotification(ctx, sender.FCMToken, data)
}
