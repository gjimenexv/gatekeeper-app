package models

import (
	"time"

	"gorm.io/gorm"
)

type ValidationResult string

const (
	ValidationSuccess ValidationResult = "success"
	ValidationFailed  ValidationResult = "failed"
	ValidationExpired ValidationResult = "expired"
	ValidationRevoked ValidationResult = "revoked"
	ValidationUsed    ValidationResult = "already_used"
)

type EntryLog struct {
	ID             uint             `gorm:"primarykey" json:"id"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
	DeletedAt      gorm.DeletedAt   `gorm:"index" json:"-"`
	EntryRequestID uint             `gorm:"index" json:"entry_request_id"`
	EntryRequest   EntryRequest     `gorm:"foreignKey:EntryRequestID" json:"entry_request,omitempty"`
	SecurityUserID *uint            `gorm:"index" json:"security_user_id,omitempty"`
	SecurityUser   *User            `gorm:"foreignKey:SecurityUserID" json:"security_user,omitempty"`
	ValidationTime time.Time        `gorm:"not null" json:"validation_time"`
	Result         ValidationResult `gorm:"type:varchar(20);not null" json:"result"`
	GuestName      string           `json:"guest_name"`
	LandlordName   string           `json:"landlord_name"`
	Notes          string           `json:"notes"`
	ManualOverride bool             `gorm:"default:false" json:"manual_override"`
}
