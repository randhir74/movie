package models

import (
	"time"
	"github.com/google/uuid"
)

// User is the phone-based identity shared by both portals. Portal-specific data
// (name, email, KYC status) lives in investor_users / partner_users.
type User struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PhoneNumber string    `gorm:"not null;uniqueIndex" json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
