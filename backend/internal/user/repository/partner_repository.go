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

func (r *PartnerRepository) FindByUserID(ctx context.Context, userID string) (*models.PartnerUser, error) {
	var partner models.PartnerUser
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&partner).Error; err != nil {
		return nil, err
	}
	return &partner, nil
}

// FindOrCreateByUserID returns the user's investor account, creating an empty one
// (kyc_status=not_started, status=active) if needed. isNew reports whether it was created.
func (r *PartnerRepository) FindOrCreateByUserID(ctx context.Context, userID string) (partner *models.PartnerUser, isNew bool, err error) {
	partner = &models.PartnerUser{
		ID:        uuid.New(),
		UserID:    uuid.MustParse(userID),
		KYCStatus: config.KYCStatusNotStarted,
		Status:    config.StatusActive,
	}
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}}, DoNothing: true}).
		Create(partner)
	if result.Error != nil {
		return nil, false, fmt.Errorf("failed to create investor: %w", result.Error)
	}
	if result.RowsAffected == 1 {
		return partner, true, nil
	}
	partner, err = r.FindByUserID(ctx, userID)
	return partner, false, err
}

func (r PartnerRepository) SetDetails(ctx context.Context, userID string, details models.PartnerDetailsInput) error {
	update := make(map[string]interface{})
	if details.OrgName != "" {
		update["org_name"] = details.OrgName
	}
	if details.Email != "" {
		update["email"] = details.Email
	}
	if len(update) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&models.PartnerUser{}).Where("user_id = ?", userID).Updates(update).Error
}
