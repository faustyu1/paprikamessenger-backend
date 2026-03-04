package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Username string `gorm:"unique;not null" json:"username"`
	Password string `json:"-"` // Never return password
	Bio      string `json:"bio"`
	Avatar   string `json:"avatar"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	// Public Key for E2E Encryption (stored as base64 or hex)
	PublicKey string `json:"public_key"`

	// Push Notifications
	FCMToken string `json:"-"` // Do not expose FCM token in API
	DeviceID string `json:"-"` // Device identifier for multiple devices

	// Presence
	IsOnline bool  `json:"is_online"`
	LastSeen int64 `json:"last_seen"` // Unix timestamp
}
