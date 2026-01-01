package models

import (
	"gorm.io/gorm"
	"time"
)

type Message struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	ChatID   uint   `json:"chat_id"`
	SenderID uint   `json:"sender_id"`
	Content  string `json:"content"` // Encrypted content or plain text depending on client logic
	Type     string `json:"type"`    // "text", "image", etc.
	Status   string `json:"status"`  // "sent", "delivered", "read" (default: "sent")
}
