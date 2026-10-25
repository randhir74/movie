package models

import (
	"time"

	"github.com/google/uuid"
)

type OrganizationStatus string
type OrganizationType string

const (
	OrganizationStatusDraft     OrganizationStatus = "DRAFT"
	OrganizationStatusActive    OrganizationStatus = "ACTIVE"
	OrganizationStatusInactive  OrganizationStatus = "INACTIVE"
	OrganizationStatusPending   OrganizationStatus = "PENDING"
	OrganizationStatusSuspended OrganizationStatus = "SUSPENDED"
)

const (
	OrganizationTypeIndividual  OrganizationType = "INDIVIDUAL"
	OrganizationTypePVTLTD      OrganizationType = "PRIVATE_LIMITED"
	OrganizationTypeLLP         OrganizationType = "LLP"
	OrganizationTypePartnership OrganizationType = "PARTNERSHIP"
	OrganizationTypePublicLtd   OrganizationType = "PUBLIC_LIMITED"
	OrganizationTypeOthers      OrganizationType = "OTHERS"
)

// OrganizationTypes lists the valid org_type values.
var OrganizationTypes = []OrganizationType{
	OrganizationTypeIndividual,
	OrganizationTypePVTLTD,
	OrganizationTypeLLP,
	OrganizationTypePartnership,
	OrganizationTypePublicLtd,
	OrganizationTypeOthers,
}

// Organization is the legal entity a partner acts for. It is created empty when
// the partner account is created; its details are filled in during KYC, so every
// detail is nullable except Email: the organization's registered email, copied
// at signup from the verified email of the partner who created it. It is the
// organization's own value, so users added to the organization later keep
// their own emails.
type Organization struct {
	ID            uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PartnerUserID uuid.UUID         `gorm:"type:uuid;not null;uniqueIndex" json:"partner_user_id"`
	Email         *string           `gorm:"uniqueIndex:idx_organizations_email" json:"email"`
	OrgName       *string           `json:"org_name"`
	OrgType       *OrganizationType `gorm:"type:text" json:"org_type"`
	DisplayName   *string           `json:"display_name"`
	Cin           *string           `gorm:"uniqueIndex:idx_organizations_cin" json:"cin"`
	LLPin         *string           `gorm:"column:llpin;uniqueIndex:idx_organizations_llpin" json:"llpin"`
	GSTIn         *string           `gorm:"column:gstin;uniqueIndex:idx_organizations_gstin" json:"gstin"`
	Address       *string           `json:"address"`
	Website       *string           `json:"website"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}
