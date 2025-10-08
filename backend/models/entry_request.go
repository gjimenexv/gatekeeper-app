package models

import (
	"time"

	"gorm.io/gorm"
)

type RequestStatus string
type EntryType string

const (
	StatusPending  RequestStatus = "pending"
	StatusApproved RequestStatus = "approved"
	StatusDenied   RequestStatus = "denied"
	StatusRevoked  RequestStatus = "revoked"

	TypeSingleEntry   EntryType = "single"
	TypeDateRange     EntryType = "date_range"
	TypeRecurring     EntryType = "recurring"
)

type EntryRequest struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	LandlordID      uint           `gorm:"not null;index" json:"landlord_id"`
	Landlord        User           `gorm:"foreignKey:LandlordID" json:"landlord,omitempty"`
	GuestName       string         `gorm:"not null" json:"guest_name"`
	GuestEmail      string         `gorm:"not null" json:"guest_email"`
	GuestPhone      string         `json:"guest_phone"`
	Purpose         string         `json:"purpose"`
	Status          RequestStatus  `gorm:"type:varchar(20);default:'pending'" json:"status"`
	EntryType       EntryType      `gorm:"type:varchar(20);default:'single'" json:"entry_type"`
	ValidFrom       time.Time      `gorm:"not null" json:"valid_from"`
	ValidUntil      time.Time      `gorm:"not null" json:"valid_until"`
	Comments        string         `json:"comments"`
	ApprovalComment string         `json:"approval_comment"`
	QRCode          *QRCode        `gorm:"foreignKey:EntryRequestID" json:"qr_code,omitempty"`
	EntryLogs       []EntryLog     `gorm:"foreignKey:EntryRequestID" json:"-"`
}
