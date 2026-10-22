package models

import "github.com/google/uuid"

type PartnerUser struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;" json:"id"`
	UserID    uuid.UUID `gorm:"primaryKey;type:uuid;" json:"user_id"`
	KYCStatus string    `gorm:"not null;default:'pending'" json:"kyc_status"`
	OrgName   string    `gorm:"not null" json:"org_name"`
	Status    string    `gorm:"uniqueIndex;default:'pending'" json:"status"`
	Email     string    `gorm:"uniqueIndex" json:"email"`
}

type PartnerDetailsInput struct {
	OrgName string
	Email   string
}
