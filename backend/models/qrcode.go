package models

import (
	"time"

	"gorm.io/gorm"
)

type QRCode struct {
	ID             uint           `gorm:"primarykey" json:"id"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
	EntryRequestID uint           `gorm:"uniqueIndex;not null" json:"entry_request_id"`
	Code           string         `gorm:"uniqueIndex;not null" json:"code"` // Unique identifier for the QR code
	Signature      string         `gorm:"not null" json:"-"` // Cryptographic signature
	ImageData      []byte         `gorm:"type:bytea" json:"-"` // Base64 encoded QR code image
	ImageBase64    string         `gorm:"-" json:"image_base64,omitempty"` // For JSON responses
	IsActive       bool           `gorm:"default:true" json:"is_active"`
	UsedCount      int            `gorm:"default:0" json:"used_count"`
	LastUsedAt     *time.Time     `json:"last_used_at,omitempty"`
}
