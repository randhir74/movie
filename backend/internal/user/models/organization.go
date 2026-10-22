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

type Organization struct {
	ID               uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RefPartnerUserID uuid.UUID        `gorm:"type:uuid;not null;uniqueIndex" json:"ref_partner_user_id"`
	OrgName          string           `gorm:"not null" json:"org_name"`
	OrgType          OrganizationType `gorm:"not null" json:"org_type"`
	DisplayName      string           `gorm:"not null" json:"display_name"`
	Email            string           `gorm:"uniqueIndex:idx_organizations_email" json:"email"`
	Cin              string           `gorm:"uniqueIndex:idx_organizations_cin;not null" json:"cin"`
	LLPin            string           `gorm:"column:llpin;uniqueIndex:idx_organizations_llpin;not null" json:"llpin"`
	GSTIn            string           `gorm:"column:gstin;uniqueIndex:idx_organizations_gstin;not null" json:"gstin"`
	Address          string           `gorm:"not null" json:"address"`
	Website          string           `json:"website"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}
