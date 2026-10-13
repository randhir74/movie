package repository

import (
	"context"

	"gorm.io/gorm"

	"backend/internal/user/models"
)

// PartnerRepository will back the partner portal login; only lookups for now.
type PartnerRepository struct {
	db *gorm.DB
}

func NewPartnerRepository(db *gorm.DB) *PartnerRepository {
	return &PartnerRepository{db: db}
}

func (r *PartnerRepository) FindByUserID(ctx context.Context, userID string) (*models.PartnerUser, error) {
	var partner models.PartnerUser
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&partner).Error; err != nil {
		return nil, err
	}
	return &partner, nil
}
