package models

type InvestorUser struct {
	ID        string `gorm:"type:uuid;primaryKey;" json:"id"`
	UserID    string `gorm:"primaryKey;type:uuid;" json:"user_id"`
	KYCStatus string `gorm:"not null;default:'pending'" json:"kyc_status"`
	FirstName string `gorm:"not null" json:"first_name"`
	LastName  string `gorm:"not null" json:"last_name"`
	Status    string `gorm:"uniqueIndex;default:'pending'" json:"status"`
	Email     string `gorm:"uniqueIndex" json:"email"`
}
