package models

import (
	"time"

	"github.com/google/uuid"

	"backend/config"
)

// PartnerUser is a user's account on the partner portal. It is created at the
// first OTP login with the phone number or email that was verified; the other
// contact can be added later, also by OTP. Partners have no name fields: who they
// act for is their organization.
type PartnerUser struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Email       *string   `gorm:"uniqueIndex" json:"email"`
	PhoneNumber *string   `gorm:"uniqueIndex" json:"phone_number"`
	Status      string    `gorm:"not null" json:"status"` // config.Status*; set only by the system or operations
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (p *PartnerUser) IsActive() bool { return p.Status == config.StatusActive }
