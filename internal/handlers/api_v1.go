package handlers

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"paprika-backend/internal/cache"
	"paprika-backend/internal/constants"
	"paprika-backend/internal/database"
	"paprika-backend/internal/middleware"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

type V1Meta struct {
	RequestID  string `json:"request_id,omitempty"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more,omitempty"`
	Cursor     string `json:"cursor,omitempty"`
}

type V1Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type V1Response struct {
	Data  interface{} `json:"data"`
	Meta  V1Meta      `json:"meta"`
	Error *V1Error    `json:"error"`
}

type V1UserSummary struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
	IsOnline  bool   `json:"is_online"`
	LastSeen  int64  `json:"last_seen"`
}

type V1Dialog struct {
	ID                 uint       `json:"id"`
	Kind               string     `json:"kind"`
	Title              string     `json:"title"`
	Description        string     `json:"description,omitempty"`
	AvatarURL          string     `json:"avatar_url,omitempty"`
	OwnerID            uint       `json:"owner_id"`
	InviteLink         string     `json:"invite_link,omitempty"`
	OtherUserID        uint       `json:"other_user_id,omitempty"`
	MemberCount        int64      `json:"member_count"`
	UnreadCount        int64      `json:"unread_count"`
	MuteUntil          int64      `json:"mute_until"`
	IsArchived         bool       `json:"is_archived"`
	IsPinned           bool       `json:"is_pinned"`
	LastMessagePreview string     `json:"last_message_preview,omitempty"`
	LastMessageAt      int64      `json:"last_message_at"`
	LastMessage        *V1Message `json:"last_message,omitempty"`
	UpdatedAt          int64      `json:"updated_at"`
}

type V1PollOption struct {
	ID          uint   `json:"id"`
	Text        string `json:"text"`
	VotesCount  int64  `json:"votes_count"`
	IsVotedByMe bool   `json:"is_voted_by_me"`
}

type V1Poll struct {
	ID         uint           `json:"id"`
	Question   string         `json:"question"`
	IsMultiple bool           `json:"is_multiple"`
	IsClosed   bool           `json:"is_closed"`
	Options    []V1PollOption `json:"options"`
}

type V1Reaction struct {
	Emoji string `json:"emoji"`
	Count int64  `json:"count"`
}

type V1Message struct {
	ID                  uint          `json:"id"`
	DialogID            uint          `json:"dialog_id"`
	Sender              V1UserSummary `json:"sender"`
	Text                string        `json:"text"`
	Kind                string        `json:"kind"`
	Status              string        `json:"status"`
	ClientMessageID     string        `json:"client_message_id,omitempty"`
	ReplyToMessageID    *uint         `json:"reply_to_message_id,omitempty"`
	ForwardedFromUserID *uint         `json:"forwarded_from_user_id,omitempty"`
	CreatedAt           int64         `json:"created_at"`
	UpdatedAt           int64         `json:"updated_at"`
	EditedAt            *int64        `json:"edited_at,omitempty"`
	DeletedAt           *int64        `json:"deleted_at,omitempty"`
	ExpiresAt           *int64        `json:"expires_at,omitempty"`
	Poll                *V1Poll       `json:"poll,omitempty"`
	Reactions           []V1Reaction  `json:"reactions,omitempty"`
}

type V1UpdatesData struct {
	Events []map[string]interface{} `json:"events"`
	Cursor string                   `json:"cursor"`
}

type V1SendMessageRequest struct {
	ClientMessageID  string `json:"client_message_id"`
	Text             string `json:"text"`
	Kind             string `json:"kind"`
	ReplyToMessageID *uint  `json:"reply_to_message_id,omitempty"`
	ExpiresAfterSec  *int64 `json:"expires_after_sec,omitempty"`
}

func v1OK(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, V1Response{
		Data: data,
		Meta: V1Meta{RequestID: c.Response().Header().Get(echo.HeaderXRequestID)},
	})
}

func v1OKWithMeta(c echo.Context, data interface{}, meta V1Meta) error {
	meta.RequestID = c.Response().Header().Get(echo.HeaderXRequestID)
	return c.JSON(http.StatusOK, V1Response{Data: data, Meta: meta})
}

func v1Error(c echo.Context, status int, code string, message string) error {
	return c.JSON(status, V1Response{
		Data: nil,
		Meta: V1Meta{RequestID: c.Response().Header().Get(echo.HeaderXRequestID)},
		Error: &V1Error{
			Code:    code,
			Message: message,
		},
	})
}

func V1GetAccountMe(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	profile, err := fetchMyProfile(userID)
	if err != nil {
		return v1Error(c, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
	}

	return v1OK(c, profile)
}

func V1Sync(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	profile, err := fetchMyProfile(userID)
	if err != nil {
		return v1Error(c, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
	}

	chats, err := listChatsForUser(userID, false)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "DIALOGS_LOAD_FAILED", "Failed to load dialogs")
	}

	stories, err := listActiveStories()
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "STORIES_LOAD_FAILED", "Failed to load stories")
	}

	c.Response().Header().Set(echo.HeaderCacheControl, "private, max-age=15")
	return c.JSON(http.StatusOK, BootstrapResponse{
		Me:         profile,
		Chats:      chats,
		Stories:    stories,
		ServerTime: time.Now().Unix(),
	})
}

func V1ListDialogs(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	chats, err := listChatsForUser(userID, c.QueryParam("archived") == "true")
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "DIALOGS_LOAD_FAILED", "Failed to load dialogs")
	}

	dialogs, err := buildV1DialogsFromChatResponses(userID, chats)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "DIALOGS_BUILD_FAILED", "Failed to build dialogs")
	}

	return v1OK(c, map[string]interface{}{"dialogs": dialogs})
}

func V1GetDialog(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	chatID, err := parseDialogID(c.Param("id"))
	if err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_DIALOG_ID", "Invalid dialog id")
	}

	response, err := getChatResponseForUser(userID, chatID)
	if err != nil {
		return v1Error(c, http.StatusNotFound, "DIALOG_NOT_FOUND", "Dialog not found")
	}

	dialog, err := buildV1DialogFromChatResponse(userID, response)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "DIALOG_BUILD_FAILED", "Failed to build dialog")
	}

	return v1OK(c, dialog)
}

func V1ListDialogMessages(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	chatID, err := parseDialogID(c.Param("id"))
	if err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_DIALOG_ID", "Invalid dialog id")
	}

	if !userInChat(userID, chatID) {
		return v1Error(c, http.StatusForbidden, "DIALOG_ACCESS_DENIED", "You are not a member of this dialog")
	}

	limit := 50
	if rawLimit := c.QueryParam("limit"); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	query := database.DB.Preload("ForwardedFromUser").Preload("Reactions").Where("chat_id = ?", chatID)
	if beforeID := c.QueryParam("before_id"); beforeID != "" {
		if parsed, err := strconv.ParseUint(beforeID, 10, 64); err == nil {
			query = query.Where("id < ?", parsed)
		}
	}

	if q := strings.TrimSpace(c.QueryParam("q")); q != "" {
		query = query.Where("content ILIKE ?", "%"+q+"%")
	}

	now := time.Now().Unix()
	query = query.Where("expires_at IS NULL OR expires_at > ?", now)

	var messages []models.Message
	if err := query.Order("id desc").Limit(limit + 1).Find(&messages).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "MESSAGES_LOAD_FAILED", "Failed to load messages")
	}

	hasMore := len(messages) > limit
	if hasMore {
		messages = messages[:limit]
	}
	slices.Reverse(messages)

	messageDTOs, err := buildV1Messages(userID, messages)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "MESSAGES_BUILD_FAILED", "Failed to build messages")
	}

	nextCursor := ""
	if hasMore && len(messageDTOs) > 0 {
		nextCursor = strconv.FormatUint(uint64(messageDTOs[0].ID), 10)
	}

	return v1OKWithMeta(c, map[string]interface{}{"messages": messageDTOs}, V1Meta{
		NextCursor: nextCursor,
		HasMore:    hasMore,
	})
}

func V1SendMessage(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	chatID, err := parseDialogID(c.Param("id"))
	if err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_DIALOG_ID", "Invalid dialog id")
	}

	if !userInChat(userID, chatID) {
		return v1Error(c, http.StatusForbidden, "DIALOG_ACCESS_DENIED", "You are not a member of this dialog")
	}

	req := new(V1SendMessageRequest)
	if err := c.Bind(req); err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
	}

	text := strings.TrimSpace(req.Text)
	if text == "" || len(text) > 4096 {
		return v1Error(c, http.StatusBadRequest, "INVALID_MESSAGE_TEXT", "Message text must be between 1 and 4096 characters")
	}

	kind := strings.TrimSpace(req.Kind)
	if kind == "" {
		kind = "text"
	}

	idempotencyKey := strings.TrimSpace(c.Request().Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		idempotencyKey = strings.TrimSpace(req.ClientMessageID)
	}

	cacheKey := ""
	if idempotencyKey != "" {
		cacheKey = fmt.Sprintf("v1:idempotency:message:%d:%d:%s", userID, chatID, idempotencyKey)
		var cached V1Message
		if err := cache.Get(cacheKey, &cached); err == nil {
			return v1OK(c, cached)
		}
	}

	message := models.Message{
		ChatID:           chatID,
		SenderID:         userID,
		Content:          text,
		Type:             kind,
		Status:           "sent",
		CreatedAt:        time.Now().Unix(),
		UpdatedAt:        time.Now().Unix(),
		ReplyToMessageID: req.ReplyToMessageID,
	}
	if req.ExpiresAfterSec != nil && *req.ExpiresAfterSec > 0 {
		expiresAt := time.Now().Unix() + *req.ExpiresAfterSec
		message.ExpiresAt = &expiresAt
	}

	if err := database.DB.Create(&message).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "MESSAGE_CREATE_FAILED", "Failed to create message")
	}

	database.DB.Model(&models.Chat{}).Where("id = ?", chatID).Updates(map[string]interface{}{
		"last_message_id":      message.ID,
		"last_message_preview": message.Content,
		"last_message_at":      message.CreatedAt,
		"updated_at":           message.CreatedAt,
	})

	dto, err := buildV1Message(userID, message)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "MESSAGE_BUILD_FAILED", "Failed to build message")
	}
	dto.ClientMessageID = req.ClientMessageID

	if cacheKey != "" {
		_ = cache.Set(cacheKey, dto, 24*time.Hour)
	}

	broadcastV1Update(chatID, "message.created", dto, message.UpdatedAt)
	go realtime.GlobalManager.BroadcastToChat(chatID, message)

	return v1OK(c, dto)
}

func V1GetUpdates(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	since, _ := strconv.ParseInt(c.QueryParam("since"), 10, 64)
	events, cursor, err := buildV1Updates(userID, since)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "UPDATES_LOAD_FAILED", "Failed to load updates")
	}

	return v1OKWithMeta(c, V1UpdatesData{Events: events, Cursor: cursor}, V1Meta{Cursor: cursor})
}

func parseDialogID(raw string) (uint, error) {
	if raw == constants.SystemChatAlias {
		return constants.SystemChatID, nil
	}
	parsed, err := strconv.ParseUint(raw, 10, 64)
	return uint(parsed), err
}

func userInChat(userID uint, chatID uint) bool {
	var member models.ChatMember
	return database.DB.Where("chat_id = ? AND user_id = ?", chatID, userID).First(&member).Error == nil
}

func getChatResponseForUser(userID uint, chatID uint) (ChatResponse, error) {
	chats, err := listChatsForUser(userID, false)
	if err != nil {
		return ChatResponse{}, err
	}
	for _, chat := range chats {
		if chat.ID == chatID {
			return chat, nil
		}
	}
	return ChatResponse{}, fmt.Errorf("chat not found")
}

func buildV1DialogsFromChatResponses(userID uint, chats []ChatResponse) ([]V1Dialog, error) {
	dialogs := make([]V1Dialog, 0, len(chats))
	for _, chat := range chats {
		dialog, err := buildV1DialogFromChatResponse(userID, chat)
		if err != nil {
			return nil, err
		}
		dialogs = append(dialogs, dialog)
	}
	return dialogs, nil
}

func buildV1DialogFromChatResponse(userID uint, chat ChatResponse) (V1Dialog, error) {
	dialog := V1Dialog{
		ID:                 chat.ID,
		Kind:               chatTypeName(chat.Type),
		Title:              chat.Title,
		Description:        chat.Description,
		AvatarURL:          chat.Avatar,
		OwnerID:            chat.OwnerID,
		InviteLink:         stringValue(chat.InviteToken),
		OtherUserID:        chat.OtherUserID,
		MemberCount:        chat.MembersCount,
		UnreadCount:        chat.UnreadCount,
		MuteUntil:          chat.MuteUntil,
		IsArchived:         chat.IsArchived,
		IsPinned:           chat.IsPinned,
		LastMessagePreview: chat.LastMessagePreview,
		LastMessageAt:      chat.LastMessageAt,
		UpdatedAt:          maxInt64(chat.UpdatedAt, chat.LastMessageAt),
	}

	if chat.LastMessageID != nil {
		var message models.Message
		if err := database.DB.Preload("ForwardedFromUser").Preload("Reactions").First(&message, *chat.LastMessageID).Error; err == nil {
			msg, err := buildV1Message(userID, message)
			if err == nil {
				dialog.LastMessage = &msg
			}
		}
	}

	return dialog, nil
}

func buildV1Messages(userID uint, messages []models.Message) ([]V1Message, error) {
	result := make([]V1Message, 0, len(messages))
	for _, message := range messages {
		dto, err := buildV1Message(userID, message)
		if err != nil {
			return nil, err
		}
		result = append(result, dto)
	}
	return result, nil
}

func buildV1Message(userID uint, message models.Message) (V1Message, error) {
	var sender models.User
	if err := database.DB.First(&sender, message.SenderID).Error; err != nil {
		return V1Message{}, err
	}

	dto := V1Message{
		ID:                  message.ID,
		DialogID:            message.ChatID,
		Sender:              userToSummary(sender),
		Text:                message.Content,
		Kind:                message.Type,
		Status:              message.Status,
		ReplyToMessageID:    message.ReplyToMessageID,
		ForwardedFromUserID: message.ForwardedFromUserID,
		CreatedAt:           message.CreatedAt,
		UpdatedAt:           message.UpdatedAt,
		EditedAt:            message.EditedAt,
		ExpiresAt:           message.ExpiresAt,
	}

	if message.DeletedAt.Valid {
		deletedAt := message.DeletedAt.Time.Unix()
		dto.DeletedAt = &deletedAt
	}

	if message.Type == "poll" {
		var poll models.Poll
		if err := database.DB.Preload("Options").Where("message_id = ?", message.ID).First(&poll).Error; err == nil {
			for i := range poll.Options {
				var vote models.PollVote
				if database.DB.Where("poll_id = ? AND option_id = ? AND user_id = ?", poll.ID, poll.Options[i].ID, userID).First(&vote).Error == nil {
					poll.Options[i].IsVotedByMe = true
				}
			}
			dto.Poll = pollToV1(poll)
		}
	}

	if len(message.Reactions) == 0 {
		database.DB.Where("message_id = ?", message.ID).Find(&message.Reactions)
	}
	if len(message.Reactions) > 0 {
		dto.Reactions = reactionsToV1(message.Reactions)
	}

	return dto, nil
}

func reactionsToV1(reactions []models.MessageReaction) []V1Reaction {
	counts := map[string]int64{}
	for _, reaction := range reactions {
		counts[reaction.Emoji]++
	}
	result := make([]V1Reaction, 0, len(counts))
	for emoji, count := range counts {
		result = append(result, V1Reaction{Emoji: emoji, Count: count})
	}
	slices.SortFunc(result, func(a, b V1Reaction) int {
		return strings.Compare(a.Emoji, b.Emoji)
	})
	return result
}

func pollToV1(poll models.Poll) *V1Poll {
	options := make([]V1PollOption, 0, len(poll.Options))
	for _, option := range poll.Options {
		options = append(options, V1PollOption{
			ID:          option.ID,
			Text:        option.Text,
			VotesCount:  option.VotesCount,
			IsVotedByMe: option.IsVotedByMe,
		})
	}
	return &V1Poll{
		ID:         poll.ID,
		Question:   poll.Question,
		IsMultiple: poll.IsMultiple,
		IsClosed:   poll.IsClosed,
		Options:    options,
	}
}

func userToSummary(user models.User) V1UserSummary {
	return V1UserSummary{
		ID:        user.ID,
		Username:  user.Username,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		AvatarURL: user.Avatar,
		IsOnline:  user.IsOnline,
		LastSeen:  user.LastSeen,
	}
}

func chatTypeName(chatType models.ChatType) string {
	switch chatType {
	case models.ChatTypePrivate:
		return "private"
	case models.ChatTypeGroup:
		return "group"
	case models.ChatTypeChannel:
		return "channel"
	default:
		return "unknown"
	}
}

func maxInt64(a int64, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func buildV1Updates(userID uint, since int64) ([]map[string]interface{}, string, error) {
	var memberships []models.ChatMember
	if err := database.DB.Where("user_id = ?", userID).Find(&memberships).Error; err != nil {
		return nil, "", err
	}

	chatIDs := make([]uint, 0, len(memberships))
	for _, membership := range memberships {
		chatIDs = append(chatIDs, membership.ChatID)
	}
	if len(chatIDs) == 0 {
		cursor := strconv.FormatInt(time.Now().Unix(), 10)
		return []map[string]interface{}{}, cursor, nil
	}

	events := make([]map[string]interface{}, 0)
	currentCursor := since

	var createdOrUpdated []models.Message
	if err := database.DB.Unscoped().
		Preload("ForwardedFromUser").
		Preload("Reactions").
		Where("chat_id IN ?", chatIDs).
		Where("(created_at > ? OR updated_at > ? OR deleted_at > ?)", since, since, time.Unix(since, 0)).
		Order("id asc").
		Find(&createdOrUpdated).Error; err != nil {
		return nil, "", err
	}

	for _, message := range createdOrUpdated {
		if message.DeletedAt.Valid && message.DeletedAt.Time.Unix() > since {
			payload := map[string]interface{}{
				"message_id": message.ID,
				"dialog_id":  message.ChatID,
				"deleted_at": message.DeletedAt.Time.Unix(),
			}
			events = append(events, v1UpdateEvent("message.deleted", payload, message.DeletedAt.Time.Unix()))
			currentCursor = maxInt64(currentCursor, message.DeletedAt.Time.Unix())
			continue
		}

		dto, err := buildV1Message(userID, message)
		if err != nil {
			return nil, "", err
		}

		eventType := "message.created"
		eventCursor := dto.CreatedAt
		if dto.UpdatedAt > dto.CreatedAt || dto.EditedAt != nil {
			eventType = "message.updated"
			eventCursor = dto.UpdatedAt
		}
		events = append(events, v1UpdateEvent(eventType, dto, eventCursor))
		currentCursor = maxInt64(currentCursor, eventCursor)
	}

	var changedChats []models.Chat
	if err := database.DB.Where("id IN ?", chatIDs).
		Where("updated_at > ? OR last_message_at > ?", since, since).
		Order("id asc").
		Find(&changedChats).Error; err != nil {
		return nil, "", err
	}

	if len(changedChats) > 0 {
		responses := make([]ChatResponse, 0, len(changedChats))
		allChats, err := listChatsForUser(userID, false)
		if err != nil {
			return nil, "", err
		}
		for _, chat := range allChats {
			for _, changed := range changedChats {
				if chat.ID == changed.ID {
					responses = append(responses, chat)
					break
				}
			}
		}
		dialogs, err := buildV1DialogsFromChatResponses(userID, responses)
		if err != nil {
			return nil, "", err
		}
		for _, dialog := range dialogs {
			cursor := maxInt64(dialog.UpdatedAt, dialog.LastMessageAt)
			events = append(events, v1UpdateEvent("dialog.updated", dialog, cursor))
			currentCursor = maxInt64(currentCursor, cursor)
		}
	}

	cursor := strconv.FormatInt(maxInt64(currentCursor, time.Now().Unix()), 10)
	return events, cursor, nil
}

func v1UpdateEvent(eventType string, payload interface{}, cursor int64) map[string]interface{} {
	return map[string]interface{}{
		"event":     "v1:update",
		"type":      eventType,
		"cursor":    cursor,
		"event_id":  fmt.Sprintf("%s:%d", eventType, cursor),
		"payload":   payload,
		"timestamp": cursor,
	}
}

func broadcastV1Update(chatID uint, eventType string, payload interface{}, cursor int64) {
	realtime.GlobalManager.BroadcastEventToChat(chatID, v1UpdateEvent(eventType, payload, cursor))
}
