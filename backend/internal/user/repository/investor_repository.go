package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/internal/user/models"
)

type InvestorRepository struct {
	db *gorm.DB
}

func NewInvestorRepository(db *gorm.DB) *InvestorRepository {
	return &InvestorRepository{db: db}
}

func (r *InvestorRepository) WithTx(tx *gorm.DB) *InvestorRepository {
	return &InvestorRepository{db: tx}
}

// FindOrCreateByUserID returns the user's investor account, creating an empty one
// (kyc_status=not_started, status=active) if needed. isNew reports whether it was created.
func (r *InvestorRepository) FindOrCreateByUserID(ctx context.Context, userID string) (investor *models.InvestorUser, isNew bool, err error) {
	investor = &models.InvestorUser{
		UserID:    userID,
		KYCStatus: models.KYCStatusNotStarted,
		Status:    models.StatusActive,
	}
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}}, DoNothing: true}).
		Create(investor)
	if result.Error != nil {
		return nil, false, fmt.Errorf("failed to create investor: %w", result.Error)
	}
	if result.RowsAffected == 1 {
		return investor, true, nil
	}
	investor, err = r.FindByUserID(ctx, userID)
	return investor, false, err
}

func (r *InvestorRepository) FindByUserID(ctx context.Context, userID string) (*models.InvestorUser, error) {
	var investor models.InvestorUser
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&investor).Error; err != nil {
		return nil, err
	}
	return &investor, nil
}
