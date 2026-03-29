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
	IsBanned bool   `gorm:"not null;default:false" json:"-"`
	Bio      string `json:"bio"`
	Avatar   string `json:"avatar"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	// Public Key for E2E Encryption (ed25519, stored as base64)
	PublicKey string `json:"public_key"`

	// Passwordless: encrypted private key backup (AES-GCM, encrypted by client with PIN-derived key)
	EncryptedKeyBackup string `gorm:"column:encrypted_key_backup" json:"-"`
	KeyBackupSalt      string `gorm:"column:key_backup_salt" json:"-"` // PBKDF2 salt, base64

	// Push Notifications
	FCMToken string `json:"-"` // Do not expose FCM token in API
	DeviceID string `json:"-"` // Device identifier for multiple devices

	// Presence
	IsOnline bool  `json:"is_online"`
	LastSeen int64 `json:"last_seen"` // Unix timestamp

	// Profile extras
	Birthday string `gorm:"not null;default:''" json:"birthday"` // format: "YYYY-MM-DD", empty = not set
}
