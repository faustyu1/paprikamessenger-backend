package handlers

import (
	"fmt"
	"net/http"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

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

		var existingChat models.Chat

		if recipientID == userID {
			// Self Chat: Find private chat where current user is the only member
			err := database.DB.
				Joins("JOIN chat_members cm ON cm.chat_id = chats.id").
				Where("chats.type = ? AND cm.user_id = ?", models.ChatTypePrivate, userID).
				Group("chats.id").
				Having("COUNT(cm.user_id) = 1").
				First(&existingChat).Error

			if err == nil {
				existingChat.Title = "Saved Messages"
				return c.JSON(http.StatusOK, existingChat)
			}
		} else {
			// Normal P2P: Find chat where both users are members
			var chatID uint
			err := database.DB.Table("chats").
				Select("chats.id").
				Joins("JOIN chat_members cm1 ON chats.id = cm1.chat_id AND cm1.user_id = ?", userID).
				Joins("JOIN chat_members cm2 ON chats.id = cm2.chat_id AND cm2.user_id = ?", recipientID).
				Where("chats.type = ?", models.ChatTypePrivate).
				Group("chats.id").
				Having("COUNT(DISTINCT cm1.user_id) = 1 AND COUNT(DISTINCT cm2.user_id) = 1").
				Pluck("chats.id", &chatID).Error

			if err == nil && chatID != 0 {
				if err := database.DB.First(&existingChat, chatID).Error; err == nil {
					return c.JSON(http.StatusOK, existingChat)
				}
			}
		}
	}

	chat := models.Chat{
		Type:          req.Type,
		Title:         req.Title, // User provided title (often recipient name)
		Description:   req.Description,
		OwnerID:       userID,
		CreatedAt:     time.Now().Unix(),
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
	MuteUntil    int64 `json:"mute_until"`
	IsArchived   bool  `json:"is_archived"`
	IsPinned     bool  `json:"is_pinned"`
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

	// Archive filter: "true" = archived only, anything else = non-archived
	archivedParam := c.QueryParam("archived")
	showArchived := archivedParam == "true"

	response, err := listChatsForUser(userID, showArchived)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	c.Response().Header().Set(echo.HeaderCacheControl, "private, max-age=15")
	return c.JSON(http.StatusOK, response)
}

func listChatsForUser(userID uint, showArchived bool) ([]ChatResponse, error) {
	var chats []models.Chat
	// Fetch chats where the user is a member, filtered by archived state.
	// JOIN with user_id filter guarantees one row per chat (composite PK), so DISTINCT is not needed.
	err := database.DB.
		Table("chats").
		Joins("JOIN chat_members ON chat_members.chat_id = chats.id AND chat_members.user_id = ?", userID).
		Where("COALESCE(chat_members.is_archived, false) = ?", showArchived).
		Order("chat_members.is_pinned DESC, chats.last_message_at DESC").
		Find(&chats).Error

	if err != nil {
		return nil, err
	}

	var response []ChatResponse

	// Collect all chat IDs for batch processing
	chatIDs := make([]uint, len(chats))
	for i, chat := range chats {
		chatIDs[i] = chat.ID
	}

	// Batch fetch member counts
	type MemberCount struct {
		ChatID uint
		Count  int64
	}
	var memberCounts []MemberCount
	database.DB.Model(&models.ChatMember{}).
		Select("chat_id, COUNT(*) as count").
		Where("chat_id IN ?", chatIDs).
		Group("chat_id").
		Scan(&memberCounts)

	memberCountMap := make(map[uint]int64)
	for _, mc := range memberCounts {
		memberCountMap[mc.ChatID] = mc.Count
	}

	// Batch fetch current user's chat members (for last_read_message_id)
	var userMembers []models.ChatMember
	database.DB.Where("chat_id IN ? AND user_id = ?", chatIDs, userID).Find(&userMembers)

	userMemberMap := make(map[uint]models.ChatMember)
	for _, um := range userMembers {
		userMemberMap[um.ChatID] = um
	}

	// Batch fetch unread counts
	type UnreadCount struct {
		ChatID uint
		Count  int64
	}

	// Build unread count query - need to check messages after last_read_message_id for each chat
	unreadCountMap := make(map[uint]int64)
	for chatID, member := range userMemberMap {
		var count int64
		database.DB.Model(&models.Message{}).
			Where("chat_id = ? AND id > ?", chatID, member.LastReadMessageID).
			Count(&count)
		unreadCountMap[chatID] = count
	}

	// Batch fetch other members for private chats (to get other user info)
	privateChatIDs := make([]uint, 0)
	for _, chat := range chats {
		if chat.Type == models.ChatTypePrivate {
			privateChatIDs = append(privateChatIDs, chat.ID)
		}
	}

	var otherMembers []models.ChatMember
	if len(privateChatIDs) > 0 {
		database.DB.Where("chat_id IN ? AND user_id != ?", privateChatIDs, userID).Find(&otherMembers)
	}

	otherMemberMap := make(map[uint]models.ChatMember)
	for _, om := range otherMembers {
		if _, exists := otherMemberMap[om.ChatID]; !exists {
			otherMemberMap[om.ChatID] = om
		}
	}

	// Collect other user IDs and batch fetch users
	otherUserIDs := make([]uint, 0)
	for _, om := range otherMembers {
		otherUserIDs = append(otherUserIDs, om.UserID)
	}

	var otherUsers []models.User
	if len(otherUserIDs) > 0 {
		database.DB.Where("id IN ?", otherUserIDs).Find(&otherUsers)
	}

	otherUserMap := make(map[uint]models.User)
	for _, u := range otherUsers {
		otherUserMap[u.ID] = u
	}

	// Build response with all pre-fetched data
	for _, chat := range chats {
		res := ChatResponse{Chat: chat}

		// Set member count
		if count, ok := memberCountMap[chat.ID]; ok {
			res.MembersCount = count
		}

		// Set unread count
		if count, ok := unreadCountMap[chat.ID]; ok {
			res.UnreadCount = count
		}

		// Set chat member preferences
		if um, ok := userMemberMap[chat.ID]; ok {
			res.MuteUntil = um.MuteUntil
			res.IsArchived = um.IsArchived
			res.IsPinned = um.IsPinned
		}

		// Handle private chat title
		if chat.Type == models.ChatTypePrivate {
			if otherMember, ok := otherMemberMap[chat.ID]; ok {
				if otherUser, ok := otherUserMap[otherMember.UserID]; ok {
					name := otherUser.Username
					if otherUser.FirstName != "" || otherUser.LastName != "" {
						name = (otherUser.FirstName + " " + otherUser.LastName)
					}
					res.Chat.Title = name
					res.OtherUserID = otherUser.ID
				}
			} else {
				// Self chat
				res.Chat.Title = "Saved Messages"
			}
		}

		response = append(response, res)
	}

	return response, nil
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

type GroupMemberResponse struct {
	UserID    uint   `json:"user_id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Avatar    string `json:"avatar"`
	Role      string `json:"role"`
	IsOnline  bool   `json:"is_online"`
}

func GetChatMembers(c echo.Context) error {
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

	var members []models.ChatMember
	database.DB.Where("chat_id = ?", chat.ID).Find(&members)

	userIDs := make([]uint, len(members))
	for i, m := range members {
		userIDs[i] = m.UserID
	}

	var users []models.User
	database.DB.Where("id IN ?", userIDs).Find(&users)
	userMap := make(map[uint]models.User)
	for _, u := range users {
		userMap[u.ID] = u
	}
	roleMap := make(map[uint]string)
	for _, m := range members {
		roleMap[m.UserID] = m.Role
	}

	var result []GroupMemberResponse
	for _, u := range users {
		result = append(result, GroupMemberResponse{
			UserID:    u.ID,
			Username:  u.Username,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Avatar:    u.Avatar,
			Role:      roleMap[u.ID],
			IsOnline:  u.IsOnline,
		})
	}

	return c.JSON(http.StatusOK, result)
}

func RemoveChatMember(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	targetUserID := c.Param("userId")

	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	// Only owner or admin can remove members
	var requester models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).First(&requester).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}
	if requester.Role != "admin" && chat.OwnerID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only admins can remove members"})
	}

	// Cannot remove owner
	if chat.OwnerID != 0 {
		var targetID uint
		if _, err := fmt.Sscanf(targetUserID, "%d", &targetID); err == nil {
			if targetID == chat.OwnerID {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot remove chat owner"})
			}
		}
	}

	if err := database.DB.Where("chat_id = ? AND user_id = ?", chatID, targetUserID).Delete(&models.ChatMember{}).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to remove member"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func LeaveChat(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	if chat.Type == models.ChatTypePrivate {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot leave private chat"})
	}

	if chat.OwnerID == userID {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Owner cannot leave. Transfer ownership or delete the group."})
	}

	if err := database.DB.Where("chat_id = ? AND user_id = ?", chat.ID, userID).Delete(&models.ChatMember{}).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to leave chat"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

type UpdateChatRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func UpdateChat(c echo.Context) error {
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
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only admins can edit group info"})
	}

	req := new(UpdateChatRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}

	if err := database.DB.Model(&chat).Updates(updates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update chat"})
	}

	return c.JSON(http.StatusOK, chat)
}

func DeleteChat(c echo.Context) error {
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
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only owner can delete the group"})
	}

	database.DB.Where("chat_id = ?", chat.ID).Delete(&models.ChatMember{})
	if err := database.DB.Delete(&chat).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete chat"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func PromoteChatMember(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	targetUserID := c.Param("userId")

	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	if chat.OwnerID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only owner can promote members"})
	}

	if err := database.DB.Model(&models.ChatMember{}).
		Where("chat_id = ? AND user_id = ?", chatID, targetUserID).
		Update("role", "admin").Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to promote member"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func DemoteChatMember(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	chatID := c.Param("id")
	targetUserID := c.Param("userId")

	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Chat not found"})
	}

	if chat.OwnerID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only owner can demote members"})
	}

	var targetID uint
	fmt.Sscanf(targetUserID, "%d", &targetID)
	if targetID == chat.OwnerID {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot demote owner"})
	}

	if err := database.DB.Model(&models.ChatMember{}).
		Where("chat_id = ? AND user_id = ?", chatID, targetUserID).
		Update("role", "member").Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to demote member"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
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

type MuteChatRequest struct {
	MuteUntil int64 `json:"mute_until"`
}

func MuteChat(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}
	chatID := c.Param("id")
	req := new(MuteChatRequest)
	c.Bind(req)
	database.DB.Model(&models.ChatMember{}).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		Update("mute_until", req.MuteUntil)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func ArchiveChat(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}
	chatID := c.Param("id")
	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chatID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Not a member"})
	}
	database.DB.Model(&member).Update("is_archived", !member.IsArchived)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func PinChat(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}
	chatID := c.Param("id")
	var member models.ChatMember
	if err := database.DB.Where("chat_id = ? AND user_id = ?", chatID, userID).First(&member).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Not a member"})
	}
	database.DB.Model(&member).Update("is_pinned", !member.IsPinned)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
