package models

import (
	"time"

	"github.com/google/uuid"
)

type VerificationStatus string

const (
	VerificationStatusPending        VerificationStatus = "PENDING"
	VerificationStatusVerified       VerificationStatus = "VERIFIED"
	VerificationStatusRejected       VerificationStatus = "REJECTED"
	VerificationStatusRequiresAction VerificationStatus = "REQUIRES_ACTION"
)

// VerificationDecision is the outcome of checking one verification document,
// whoever checked it: an operator today, a provider such as Decentro later.
// RejectedReason is required unless Status is VERIFIED; VerifiedBy names the
// operator or provider.
type VerificationDecision struct {
	Status         VerificationStatus
	RejectedReason *string
	VerifiedBy     string
}

// VerificationCases is one check within a KYC: today one case per required
// document, so VerificationType is that document's type. Status is set only by
// the system or operations.
type VerificationCases struct {
	ID               uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	KYCID            uuid.UUID          `gorm:"column:kyc_id;type:uuid;not null;index" json:"kyc_id"`
	VerificationType DocumentType       `gorm:"type:text;not null" json:"verification_type"`
	Status           VerificationStatus `gorm:"type:text;not null" json:"status"`
	RejectedReason   *string            `json:"rejected_reason"`
	VerifiedBy       *string            `json:"verified_by"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}
