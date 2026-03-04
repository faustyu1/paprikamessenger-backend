package models

import (
	"time"

	"gorm.io/gorm"
)

type CallStatus string

const (
	CallStatusInitiated CallStatus = "initiated"
	CallStatusRinging   CallStatus = "ringing"
	CallStatusActive    CallStatus = "active"
	CallStatusEnded     CallStatus = "ended"
	CallStatusMissed    CallStatus = "missed"
	CallStatusRejected  CallStatus = "rejected"
)

type CallType string

const (
	CallTypeAudio CallType = "audio"
	CallTypeVideo CallType = "video"
)

type Call struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	EndedAt   *time.Time     `json:"ended_at,omitempty"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	CallerID uint `json:"caller_id"`
	CalleeID uint `json:"callee_id"`

	Caller User `gorm:"foreignKey:CallerID" json:"caller,omitempty"`
	Callee User `gorm:"foreignKey:CalleeID" json:"callee,omitempty"`

	Status   CallStatus `json:"status"`
	CallType CallType   `json:"call_type"`
	Duration int        `json:"duration"` // in seconds
}
