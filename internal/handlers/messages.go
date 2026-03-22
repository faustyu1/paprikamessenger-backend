package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"paprika-backend/internal/constants"
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

type SendMessageRequest struct {
	Content          string `json:"content"`
	Type             string `json:"type"`
	ReplyToMessageID *uint  `json:"reply_to_message_id,omitempty"`
	ExpiresAfterSec  *int64 `json:"expires_after_sec,omitempty"`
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
	
	if chatIDParam == constants.SystemChatAlias {
		chatID = constants.SystemChatID // System Chat ID
		// Ensure it exists (lazy creation for prototype)
		var sysChat models.Chat
		if err := database.DB.First(&sysChat, constants.SystemChatID).Error; err != nil {
			sysChat = models.Chat{
				ID: constants.SystemChatID, 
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

	// Verify chat exists and user is a member
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}
	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chatID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	// Validate content length
	if len(req.Content) == 0 || len(req.Content) > 4096 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Message content must be 1–4096 characters"})
	}

	message := models.Message{
		ChatID:           uint(chatID),
		SenderID:         userID,
		Content:          req.Content,
		Type:             req.Type,
		Status:           "sent",
		CreatedAt:        time.Now().Unix(),
		UpdatedAt:        time.Now().Unix(),
		ReplyToMessageID: req.ReplyToMessageID,
	}


	if req.ExpiresAfterSec != nil && *req.ExpiresAfterSec > 0 {
		expiresAt := time.Now().Unix() + *req.ExpiresAfterSec
		message.ExpiresAt = &expiresAt
	}

	if result := database.DB.Create(&message); result.Error != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to create message", result.Error, "Failed to send message")
	}
	
	// Handle poll creation
	if req.Type == "poll" {
		var pollReq struct {
			Question   string   `json:"question"`
			Options    []string `json:"options"`
			IsMultiple bool     `json:"is_multiple"`
		}
		if err := json.Unmarshal([]byte(req.Content), &pollReq); err == nil && len(pollReq.Options) >= 2 {
			poll := models.Poll{
				MessageID:  message.ID,
				Question:   pollReq.Question,
				IsMultiple: pollReq.IsMultiple,
			}
			if database.DB.Create(&poll).Error == nil {
				for _, optText := range pollReq.Options {
					database.DB.Create(&models.PollOption{PollID: poll.ID, Text: optText})
				}
			}
		}
	}

	// Update Chat's last message info
	database.DB.Model(&models.Chat{}).Where("id = ?", chatID).Updates(map[string]interface{}{
		"last_message_id":      message.ID,
		"last_message_preview": message.Content, // Truncate if long?
		"last_message_at":      time.Now().Unix(),
		"updated_at":           time.Now().Unix(),
	})

	// Broadcast message via WebSocket to all chat members
	go realtime.GlobalManager.BroadcastToChat(uint(chatID), message)

	// Send push notifications to all chat members (except sender)
	go sendMessageNotifications(uint(chatID), userID, message.ID, req.Content, chat.Title)

	return c.JSON(http.StatusOK, message)

}

func GetChatMessages(c echo.Context) error {
	userID, err := getUserID(c)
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
	limit := constants.DefaultMessagesLimit
	offset := 0
	
	var messages []models.Message
	
	// Check if user is a member of the chat
	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chatID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "You are not a member of this chat"})
	}
	
	now := time.Now().Unix()
	query := database.DB.Where("chat_id = ? AND (expires_at IS NULL OR expires_at > ?)", chatID, now)
	if q := c.QueryParam("q"); q != "" {
		query = query.Where("content ILIKE ?", "%"+q+"%")
	}
	if result := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&messages); result.Error != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to get messages", result.Error, "Failed to get messages")
	}

	// Enrich poll messages
	for i := range messages {
		if messages[i].Type == "poll" {
			var poll models.Poll
			if database.DB.Preload("Options").Where("message_id = ?", messages[i].ID).First(&poll).Error == nil {
				for j := range poll.Options {
					var vote models.PollVote
					if database.DB.Where("poll_id = ? AND option_id = ? AND user_id = ?", poll.ID, poll.Options[j].ID, userID).First(&vote).Error == nil {
						poll.Options[j].IsVotedByMe = true
					}
				}
				messages[i].Poll = &poll
			}
		}
	}

	// Reverse to chronological order if needed, or client handles it

	return c.JSON(http.StatusOK, messages)
}
