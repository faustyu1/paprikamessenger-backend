package handlers

import (
	"net/http"
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	"time"

	"github.com/labstack/echo/v4"
)

type CreateChatRequest struct {
	Type        models.ChatType `json:"type"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	RecipientID *uint           `json:"recipient_id"`
}

func CreateChat(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	req := new(CreateChatRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// 1. If Private Chat, check if it already exists between these two users
	if req.Type == models.ChatTypePrivate && req.RecipientID != nil {
		recipientID := *req.RecipientID
		
		var existingChatID uint
		
		if recipientID == userID {
			// Self Chat: Check for private chat where I am the only member
			// Note: This assumes self-chats strictly have 1 member. 
			// If existing logic created 2 members for self, we should handle that too, 
			// but for now we enforce 1 member for new ones.
			// Helper query: find private chat with me as member, count members = 1? 
			// Or just rely on our creation logic. 
			// Let's use a simpler check: do I have a private chat where member_id=me? 
			// and no other members?
			database.DB.Raw(`
				SELECT cm.chat_id
				FROM chat_members cm
				JOIN chats c ON c.id = cm.chat_id
				WHERE cm.user_id = ? AND c.type = ?
				GROUP BY cm.chat_id
				HAVING COUNT(*) = 1
				LIMIT 1
			`, userID, models.ChatTypePrivate).Scan(&existingChatID)
		} else {
			// Normal P2P
			database.DB.Raw(`
				SELECT c.id
				FROM chats c
				INNER JOIN chat_members cm1 ON c.id = cm1.chat_id
				INNER JOIN chat_members cm2 ON c.id = cm2.chat_id
				WHERE c.type = ? AND cm1.user_id = ? AND cm2.user_id = ?
				LIMIT 1
			`, models.ChatTypePrivate, userID, recipientID).Scan(&existingChatID)
		}

		if existingChatID != 0 {
			var existingChat models.Chat
			if err := database.DB.First(&existingChat, existingChatID).Error; err == nil {
				// We don't augment title here because GetChat handled it, 
				// but let's be consistent just in case client uses this response directly.
				if recipientID == userID {
					existingChat.Title = "Saved Messages"
				}
				return c.JSON(http.StatusOK, existingChat)
			}
		}
	}

	chat := models.Chat{
		Type:        req.Type,
		Title:       req.Title, // User provided title (often recipient name)
		Description: req.Description,
		OwnerID:     userID,
		CreatedAt:   time.Now().Unix(),
		LastMessageAt: time.Now().Unix(), // Ensure it shows up at top initially
	}

	if result := database.DB.Create(&chat); result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}
	
	// Add Members
	// 1. Owner
	if err := database.DB.Create(&models.ChatMember{ChatID: chat.ID, UserID: userID, Role: "admin"}).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to add owner member: " + err.Error()})
	}

	// 2. Recipient (if private)
	if req.Type == models.ChatTypePrivate && req.RecipientID != nil {
		// Only add if NOT self (avoid duplicate member rule if handled by DB unique constraint, though our manual check below handles logic)
		if *req.RecipientID != userID {
			if err := database.DB.Create(&models.ChatMember{ChatID: chat.ID, UserID: *req.RecipientID, Role: "member"}).Error; err != nil {
				// Log error but maybe don't fail the whole chat creation? Or fail it. 
				// For data integrity, better to fail or at least log.
				// For now, let's just log/return error for better debugging.
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to add recipient: " + err.Error()})
			}
		}
	}

	return c.JSON(http.StatusOK, chat)
}

// ChatResponse extends Chat model with extra fields
type ChatResponse struct {
	models.Chat
	MembersCount int64 `json:"members_count"`
	OnlineCount  int64 `json:"online_count,omitempty"` // For groups/channels if needed
	OtherUserID  uint  `json:"other_user_id,omitempty"`
	UnreadCount  int64 `json:"unread_count"`
}

type AddMemberRequest struct {
	UserID uint `json:"user_id"`
}

func AddChatMember(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	// Permission check (only members can add? or only admins? for now, allow any member to add for groups)
	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	if chat.Type == models.ChatTypePrivate {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot add members to private chat used create group instead"})
	}

	req := new(AddMemberRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Check if already member
	var existing models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, req.UserID).First(&existing).Error; err == nil {
		return c.JSON(http.StatusConflict, map[string]string{"error": "User already in chat"})
	}

	// Add new member
	newMember := models.ChatMember{
		ChatID: chat.ID,
		UserID: req.UserID,
		Role:   "member",
	}
	if err := database.DB.Create(&newMember).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to add member"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func GetChats(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}
	
	var chats []models.Chat
	// Fetch chats where the user is a member
	err = database.DB.Distinct("chats.*").
		Table("chats").
		Joins("JOIN chat_members ON chat_members.chat_id = chats.id").
		Where("chat_members.user_id = ?", userID).
		Order("chats.last_message_at DESC").
		Find(&chats).Error

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var response []ChatResponse

	// Dynamic Title adjustment for Private Chats & Count Members
	for _, chat := range chats {
		res := ChatResponse{Chat: chat}
		
		// Count Members
		var count int64
		database.DB.Model(&models.ChatMember{}).Where("chat_id = ?", chat.ID).Count(&count)
		res.MembersCount = count

		// Unread Count Logic
		var member models.ChatMember
		if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&member).Error; err == nil {
			var unread int64
			database.DB.Model(&models.Message{}).
				Where("chat_id = ? AND id > ?", chat.ID, member.LastReadMessageID).
				Count(&unread)
			res.UnreadCount = unread
		}


		if chat.Type == models.ChatTypePrivate {
			var otherMembers []models.ChatMember
			database.DB.Where("chat_id = ? AND user_id != ?", chat.ID, userID).Limit(1).Find(&otherMembers)
			
			if len(otherMembers) > 0 {
				otherMember := otherMembers[0]
				var otherUser models.User
				if database.DB.First(&otherUser, otherMember.UserID).Error == nil {
					name := otherUser.Username
					if otherUser.FirstName != "" || otherUser.LastName != "" {
						name = (otherUser.FirstName + " " + otherUser.LastName)
					}
					res.Chat.Title = name
					res.OtherUserID = otherUser.ID
				}
			} else {
				res.Chat.Title = "Saved Messages"
			}
		}
		response = append(response, res)
	}
	
	return c.JSON(http.StatusOK, response)
}

func GetChat(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}
	
	chatID := c.Param("id")
	var chat models.Chat
	
	// 1. Find Chat first
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	// 2. Check if user is a member
	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Desc not found or access denied"})
	}
	
	res := ChatResponse{Chat: chat}

	// Count Members
	var count int64
	database.DB.Model(&models.ChatMember{}).Where("chat_id = ?", chat.ID).Count(&count)
	res.MembersCount = count

	// Unread Count Logic
	var unread int64
	database.DB.Model(&models.Message{}).
		Where("chat_id = ? AND id > ?", chat.ID, member.LastReadMessageID).
		Count(&unread)
	res.UnreadCount = unread

	// Dynamic Title logic
	if chat.Type == models.ChatTypePrivate {
		var otherMembers []models.ChatMember
		database.DB.Where("chat_id = ? AND user_id != ?", chat.ID, userID).Limit(1).Find(&otherMembers)
		
		if len(otherMembers) > 0 {
			otherMember := otherMembers[0]
			var otherUser models.User
			if database.DB.First(&otherUser, otherMember.UserID).Error == nil {
				name := otherUser.Username
				if otherUser.FirstName != "" || otherUser.LastName != "" {
					name = (otherUser.FirstName + " " + otherUser.LastName)
				}
				res.Chat.Title = name
				res.OtherUserID = otherUser.ID
			}
		} else {
			// Self Chat
			res.Chat.Title = "Saved Messages"
		}
	}
	
	return c.JSON(http.StatusOK, res)
}

func MarkChatRead(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}
	
	chatID := c.Param("id")
	
	// Get Last Message ID of Chat
	var chat models.Chat
	result := database.DB.First(&chat, chatID)
	if result.Error != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}
	
	if chat.LastMessageID == nil {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"}) // Nothing to read
	}
	
	// Update Member's LastReadMessageID to Chat's LastMessageID
	err = database.DB.Model(&models.ChatMember{}).
		Where("chat_id = ? AND user_id = ?", chat.ID, userID).
		Update("last_read_message_id", *chat.LastMessageID).Error
		
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
