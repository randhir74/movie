package models

import (
	"time"

	"github.com/google/uuid"
)

type PartnerUser struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;" json:"id"`
	Status      string    `gorm:"default:'pending'" json:"status"`
	Email       string    `gorm:"uniqueIndex;not null" json:"email"`
	PhoneNumber string    `gorm:"uniqueIndex" json:"phone_number"` // For partner - Phone Number can be absent
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PartnerDetailsInput struct {
	Status      string
	PhoneNumber string
}
