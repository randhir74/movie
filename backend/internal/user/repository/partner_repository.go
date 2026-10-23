package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/config"
	"backend/internal/user/models"
)

// PartnerRepository will back the partner portal login; only lookups for now.
type PartnerRepository struct {
	db *gorm.DB
}

func NewPartnerRepository(db *gorm.DB) *PartnerRepository {
	return &PartnerRepository{db: db}
}

func (r *PartnerRepository) FindByPhone(ctx context.Context, phoneNumber string) (*models.PartnerUser, error) {
	var partner models.PartnerUser
	if err := r.db.WithContext(ctx).Where("phone_number = ?", phoneNumber).First(&partner).Error; err != nil {
		return nil, err
	}
	return &partner, nil
}

func (r *PartnerRepository) FindByEmail(ctx context.Context, email string) (*models.PartnerUser, error) {
	var partner models.PartnerUser
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&partner).Error; err != nil {
		return nil, err
	}
	return &partner, nil
}

// FindOrCreateByUserID returns the user's investor account, creating an empty one
// (kyc_status=not_started, status=active) if needed. isNew reports whether it was created.
func (r *PartnerRepository) FindOrCreateByPhone(ctx context.Context, phoneNumber string) (partner *models.PartnerUser, isNew bool, err error) {
	partner = &models.PartnerUser{
		ID:     uuid.New(),
		Status: config.StatusActive,
	}
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "phone_number"}}, DoNothing: true}).
		Create(partner)
	if result.Error != nil {
		return nil, false, fmt.Errorf("failed to create investor: %w", result.Error)
	}
	if result.RowsAffected == 1 {
		return partner, true, nil
	}
	partner, err = r.FindByPhone(ctx, phoneNumber)
	return partner, false, err
}

// FindOrCreateByUserID returns the user's investor account, creating an empty one
// (kyc_status=not_started, status=active) if needed. isNew reports whether it was created.
func (r *PartnerRepository) FindOrCreateByEmail(ctx context.Context, email string) (partner *models.PartnerUser, isNew bool, err error) {
	partner = &models.PartnerUser{
		ID:     uuid.New(),
		Status: config.StatusActive,
	}
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).
		Create(partner)
	if result.Error != nil {
		return nil, false, fmt.Errorf("failed to create investor: %w", result.Error)
	}
	if result.RowsAffected == 1 {
		return partner, true, nil
	}
	partner, err = r.FindByEmail(ctx, email)
	return partner, false, err
}

func (r PartnerRepository) SetDetails(ctx context.Context, partnerUserID string, details models.PartnerDetailsInput) error {
	update := make(map[string]interface{})
	if details.PhoneNumber != "" {
		update["phone_number"] = details.PhoneNumber
	}
	if details.PhoneNumber != "" {
		update["status"] = details.Status
	}
	if len(update) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&models.PartnerUser{}).Where("id = ?", partnerUserID).Updates(update).Error
}
