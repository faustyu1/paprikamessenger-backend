package models

import (
	"gorm.io/gorm"
)

type Bot struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt int64          `json:"created_at"` // Unix timestamp
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	OwnerID uint `json:"owner_id"` // User who owns the bot

	Name     string `json:"name"`
	Username string `gorm:"uniqueIndex;not null" json:"username"` // @botname
	Token    string `gorm:"uniqueIndex;not null" json:"-"`        // API Token for the bot

	Description string `json:"description"`
}
