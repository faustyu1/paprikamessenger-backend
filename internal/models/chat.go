package models

import (
	"gorm.io/gorm"
)

type ChatType int

const (
	ChatTypePrivate ChatType = iota
	ChatTypeGroup
	ChatTypeChannel
)

type Chat struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt int64          `json:"created_at"`
	UpdatedAt int64          `json:"updated_at"` // For sorting
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Type ChatType `json:"type"`

	// Group/Channel Metadata
	Title       string `json:"title"`
	Description string `json:"description"`
	Avatar      string `json:"avatar"`
	OwnerID     uint   `json:"owner_id"`

	// Fast access for lists
	LastMessageID      *uint  `json:"last_message_id"`
	LastMessagePreview string `json:"last_message_preview"`
	LastMessageAt      int64  `json:"last_message_at"`

	PinnedMessageID *uint   `json:"pinned_message_id,omitempty"`
	InviteToken     *string `json:"invite_token,omitempty"`

	Members []User `gorm:"many2many:chat_members;" json:"members,omitempty"`
}

type ChatMember struct {
	ChatID            uint   `gorm:"primaryKey"`
	UserID            uint   `gorm:"primaryKey"`
	Role              string // "admin", "member"
	LastReadMessageID uint   `json:"last_read_message_id"`
	MuteUntil         int64  `json:"mute_until"`
	IsArchived        bool   `json:"is_archived"`
	IsPinned          bool   `json:"is_pinned"`
}
