package models

type RegistrationLog struct {
	ID        uint   `gorm:"primaryKey"`
	IP        string `gorm:"not null"`
	CreatedAt int64  `gorm:"not null"` // Unix timestamp
}
