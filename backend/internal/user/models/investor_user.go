package models

import "time"

const (
	KYCStatusNotStarted  = "not_started"
	KYCStatusInProgress  = "in_progress"
	KYCStatusVerified    = "verified"
	KYCStatusRejected    = "rejected"
	KYCStatusUnderReview = "under_review"

	StatusActive    = "active"
	StatusSuspended = "suspended"
	StatusDeleted   = "deleted"
)

// InvestorUser is a user's account on the investor portal. It is created empty at
// the first OTP login; name and email are filled in later.
type InvestorUser struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    string    `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	FirstName *string   `json:"first_name"`
	LastName  *string   `json:"last_name"`
	Email     *string   `gorm:"uniqueIndex" json:"email"`
	KYCStatus string    `gorm:"not null;default:not_started" json:"kyc_status"`
	Status    string    `gorm:"not null;default:active" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (i *InvestorUser) IsActive() bool { return i.Status == StatusActive }
