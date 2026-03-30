package models

import "time"

type Contact struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"not null;uniqueIndex:idx_user_contact" json:"-"`
	ContactUserID uint      `gorm:"not null;uniqueIndex:idx_user_contact" json:"contact_user_id"`
	ContactUser   User      `gorm:"foreignKey:ContactUserID" json:"contact_user"`
	CreatedAt     time.Time `json:"created_at"`
}
