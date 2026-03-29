package models

// RegistrationLog tracks registration attempts per IP for daily abuse prevention.
type RegistrationLog struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	IP        string `gorm:"index;not null"`
	CreatedAt int64  `gorm:"not null"`
}

// AuthChallenge stores a one-time challenge for passwordless login.
// Expires after 5 minutes; deleted after use.
type AuthChallenge struct {
	ID        string `gorm:"primaryKey"` // UUID
	UserID    uint   `gorm:"index;not null"`
	Challenge string `gorm:"not null"` // 32 random bytes as hex
	ExpiresAt int64  `gorm:"not null"` // Unix timestamp
	Used      bool   `gorm:"default:false"`
}

// QRSession stores a pending QR-code login request from a new device.
// Device B creates it; Device A (authorized) confirms it.
type QRSession struct {
	ID        string `gorm:"primaryKey"` // UUID shown in QR code
	Challenge string `gorm:"not null"`   // hex challenge to be signed by Device A
	UserID    uint   // filled when Device A confirms
	Token     string // JWT for Device B, filled when confirmed
	ExpiresAt int64  `gorm:"not null"`
	Confirmed bool   `gorm:"default:false"`
}
