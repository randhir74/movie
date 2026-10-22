package repository

import (
	"backend/internal/user/models"
	"context"

	"gorm.io/gorm"
)

type OrganizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

func (orgRepo *OrganizationRepository) GetByPartnerID(ctx context.Context, partnerID string) (*models.Organization, error) {
	var organization *models.Organization
	err := orgRepo.db.Where("partner_id = ?", partnerID).First(&organization).Error
	if err != nil {
		return &models.Organization{}, err
	}

	return organization, nil
}

func (orgRepo *OrganizationRepository) Create(ctx context.Context, organization *models.Organization) error {
	err := orgRepo.db.Create(&organization).Error
	if err != nil {
		return err
	}

	return nil
}
