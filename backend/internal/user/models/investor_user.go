package models

import (
	"time"

	"github.com/google/uuid"

	"backend/config"
)

// InvestorUser is a user's account on the investor portal. It is created empty at
// the first OTP login; name and email are filled in later.
type InvestorUser struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FirstName   *string   `json:"first_name"`
	LastName    *string   `json:"last_name"`
	Email       *string   `gorm:"uniqueIndex" json:"email"`
	PhoneNumber *string   `gorm:"uniqueIndex" json:"phone_number"`
	KYCStatus   string    `gorm:"not null" json:"kyc_status"` // config.KYCStatus*
	Status      string    `gorm:"not null" json:"status"`     // config.Status*
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (i *InvestorUser) IsActive() bool { return i.Status == config.StatusActive }

type InvestorDetailsInput struct {
	FirstName string
	LastName  string
	Email     string // optional
}
