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

type Organization struct {
	ID               uuid.UUID          `gorm:"type:uuid;primaryKey;" json:"id"`
	RefPartnerUserID uuid.UUID          `gorm:"type:uuid;not null;uniqueIndex" json:"ref_partner_user_id"`
	OrgName          string             `gorm:"not null" json:"org_name"`
	OrgType          OrganizationType   `gorm:"not null" json:"org_type"`
	DisplayName      string             `gorm:"not null" json:"display_name"`
	Status           OrganizationStatus `gorm:"uniqueIndex;default:'pending'" json:"status"`
	Email            string             `gorm:"uniqueIndex" json:"email"`
	Cin              string             `gorm:"uniqueIndex;not null" json:"cin"`
	LLPin            string             `gorm:"uniqueIndex;not null" json:"llpin"`
	GSTIn            string             `gorm:"uniqueIndex;not null" json:"gstin"`
	Address          string             `gorm:"not null" json:"address"`
	Website          string             `json:"website"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}
