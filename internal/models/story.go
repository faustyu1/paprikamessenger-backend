package models

import (
	"time"

	"gorm.io/gorm"
)

type Story struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	ExpiresAt time.Time      `json:"expires_at"` // Usually 24h after creation
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID uint `json:"user_id"` // Author

	MediaURL  string `json:"media_url"`
	MediaType string `json:"media_type"` // "image" or "video"
	Caption   string `json:"caption"`
}
