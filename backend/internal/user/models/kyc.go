package models

import (
	"time"

	"github.com/google/uuid"
)

type VerificationType string

const (
	VerificationTypeIndividual   VerificationType = "INDIVIDUAL"
	VerificationTypeOrganization VerificationType = "ORGANIZATION"
)

type KYCStatus string

const (
	KYCStatusPending        KYCStatus = "PENDING"
	KYCStatusVerified       KYCStatus = "VERIFIED"
	KYCStatusRejected       KYCStatus = "REJECTED"
	KYCStatusSubmitted      KYCStatus = "SUBMITTED"
	KYCStatusRequiresAction KYCStatus = "REQUIRES_ACTION"
)

// KYC is the verification record of one subject: an organization now, an
// individual investor later. Exactly one of OrganizationID / InvestorUserID is
// set, and each subject has at most one record.
type KYC struct {
	ID               uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	InvestorUserID   *uuid.UUID       `gorm:"type:uuid;uniqueIndex" json:"investor_user_id"`
	OrganizationID   *uuid.UUID       `gorm:"type:uuid;uniqueIndex" json:"organization_id"`
	VerificationType VerificationType `gorm:"type:text;not null" json:"verification_type"`
	Status           KYCStatus        `gorm:"type:text;not null" json:"status"`
	RejectedReason   *string          `json:"rejected_reason"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

// TableName keeps the table name "kyc" (GORM would otherwise pluralise to "kycs").
func (KYC) TableName() string { return "kyc" }
