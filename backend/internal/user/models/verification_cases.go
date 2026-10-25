package models

import (
	"time"

	"github.com/google/uuid"
)

type VerificationStatus string

const (
	VerificationStatusPending   VerificationStatus = "PENDING"
	VerificationStatusApproved  VerificationStatus = "APPROVED"
	VerificationStatusRejected  VerificationStatus = "REJECTED"
	VerificationStatusCancelled VerificationStatus = "REQUIRES_ACTION"
)

type VerificationCases struct {
	ID               uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	KYCId            *string            `gorm:"not null" json:"kyc_id"`
	VerificationType *string            `gorm:"not null" json:"verification_type"`
	Status           VerificationStatus `gorm:"not null" json:"status"` // config.Status*; set only by the system or operations
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
	RejectedReason   *string            `json:"rejected_reason"`
	VerifiedBy       *string            `json:"verified_by"`
}
