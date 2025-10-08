package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserRole string

const (
	RoleLandlord UserRole = "landlord"
	RoleSecurity UserRole = "security"
	RoleGuest    UserRole = "guest"
)

type User struct {
	ID                uint           `gorm:"primarykey" json:"id"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
	Email             string         `gorm:"uniqueIndex;not null" json:"email"`
	Password          string         `gorm:"not null" json:"-"`
	Name              string         `gorm:"not null" json:"name"`
	Phone             string         `json:"phone"`
	Role              UserRole       `gorm:"type:varchar(20);not null;default:'landlord'" json:"role"`
	EmailVerified     bool           `gorm:"default:false" json:"email_verified"`
	VerificationToken string         `json:"-"`
	ResetToken        string         `json:"-"`
	ResetTokenExpiry  *time.Time     `json:"-"`
	Properties        string         `json:"properties"` // JSON array of property/unit identifiers
	NotificationPrefs string         `json:"notification_prefs"` // JSON object for notification settings
	EntryRequests     []EntryRequest `gorm:"foreignKey:LandlordID" json:"-"`
}

// HashPassword hashes the user's password
func (u *User) HashPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

// CheckPassword verifies if the provided password matches the hashed password
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}
