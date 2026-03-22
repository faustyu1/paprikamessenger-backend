package models

import (
	"gorm.io/gorm"
)

type Message struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt int64          `json:"created_at"`
	UpdatedAt int64          `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	ChatID   uint   `json:"chat_id"`
	SenderID uint   `json:"sender_id"`
	Content  string `json:"content"` // Encrypted content or plain text depending on client logic
	Type     string `json:"type"`    // "text", "image", "video", "voice", "video_circle", "file", "sticker", "gif"
	Status   string `json:"status"`  // "sent", "delivered", "read" (default: "sent")

	EditedAt             *int64 `json:"edited_at,omitempty"`
	ReplyToMessageID     *uint  `json:"reply_to_message_id,omitempty"`
	ForwardedFromUserID  *uint  `json:"forwarded_from_user_id,omitempty"`
	ForwardedFromChatID  *uint  `json:"forwarded_from_chat_id,omitempty"`
	ExpiresAt            *int64 `json:"expires_at,omitempty"`

	ReplyToMessage    *Message `gorm:"foreignKey:ReplyToMessageID" json:"reply_to_message,omitempty"`
	ForwardedFromUser *User    `gorm:"foreignKey:ForwardedFromUserID" json:"forwarded_from_user,omitempty"`
	Reactions         []MessageReaction `gorm:"foreignKey:MessageID" json:"reactions,omitempty"`
	Poll              *Poll    `gorm:"-" json:"poll,omitempty"`
}

type MessageReaction struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	MessageID uint   `json:"message_id"`
	UserID    uint   `json:"user_id"`
	Emoji     string `json:"emoji"`
	CreatedAt int64  `json:"created_at"`
}
