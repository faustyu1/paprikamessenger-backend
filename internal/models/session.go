package models

type UserSession struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	UserID     uint   `json:"user_id"`
	TokenHash  string `gorm:"uniqueIndex" json:"-"`
	DeviceName string `json:"device_name"`
	IP         string `json:"ip"`
	LastActive int64  `json:"last_active"`
	CreatedAt  int64  `json:"created_at"`
	IsRevoked  bool   `json:"is_revoked"`
}
