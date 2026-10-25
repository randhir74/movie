package models

import (
	"time"

	"github.com/google/uuid"
)

type DocumentType string

const (
	// Individual documents
	DocumentTypeAadhaar       DocumentType = "aadhaar"
	DocumentTypePassport      DocumentType = "passport"
	DocumentTypePanCard       DocumentType = "pan_card"
	DocumentTypeBankStatement DocumentType = "bank_statement"

	// Business documents
	// CIN,LLPIN,PARTNERSHIP_VERIFICATION, REPRESENTATIVE_AUTHORIZATION,
	DocumentTypeCOI             DocumentType = "certificate_of_incorporation"
	DocumentTypeMOA             DocumentType = "memorandum_of_association"
	DocumentTypeOrgPAN          DocumentType = "organization_pan"
	DocumentTypeGSTVerification DocumentType = "gst_verification"
)

// DocumentTypes lists the valid document types; the kyc.documents config may
// only use these.
var DocumentTypes = []DocumentType{
	DocumentTypeAadhaar,
	DocumentTypePassport,
	DocumentTypePanCard,
	DocumentTypeBankStatement,
	DocumentTypeCOI,
	DocumentTypeMOA,
	DocumentTypeOrgPAN,
	DocumentTypeGSTVerification,
}

// VerificationDocuments is the file submitted for one verification case. It is
// created PENDING with no link when the KYC is created; DocumentLink is set
// when the user uploads the file.
type VerificationDocuments struct {
	ID                 uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	VerificationCaseID uuid.UUID          `gorm:"type:uuid;not null;uniqueIndex" json:"verification_case_id"`
	DocumentType       DocumentType       `gorm:"type:text;not null" json:"document_type"`
	DocumentLink       *string            `json:"document_link"`
	Status             VerificationStatus `gorm:"type:text;not null" json:"status"` // set only by the system or operations
	RejectedReason     *string            `json:"rejected_reason"`
	VerifiedBy         *string            `json:"verified_by"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}
