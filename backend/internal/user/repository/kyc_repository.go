package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

type KYCRepository struct {
	db *gorm.DB
}

func NewKYCRepository(db *gorm.DB) *KYCRepository {
	return &KYCRepository{db: db}
}

func (r *KYCRepository) WithTx(tx *gorm.DB) *KYCRepository {
	return &KYCRepository{db: tx}
}

func (r *KYCRepository) Create(ctx context.Context, kyc *models.KYC) error {
	if err := r.db.WithContext(ctx).Create(kyc).Error; err != nil {
		return fmt.Errorf("failed to create kyc: %w", err)
	}
	return nil
}

// FindByOrganizationID returns the organization's KYC record or ErrKYCNotFound.
func (r *KYCRepository) FindByOrganizationID(ctx context.Context, organizationID uuid.UUID) (*models.KYC, error) {
	var kyc models.KYC
	if err := firstOrError(r.db.WithContext(ctx), &kyc, apperrors.ErrKYCNotFound, "organization_id = ?", organizationID); err != nil {
		return nil, err
	}
	return &kyc, nil
}

// GetByIDForUpdate returns the KYC record and locks its row until the
// transaction ends, so status changes to the same KYC run one at a time.
func (r *KYCRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*models.KYC, error) {
	var kyc models.KYC
	locked := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate})
	if err := firstOrError(locked, &kyc, apperrors.ErrKYCNotFound, "id = ?", id); err != nil {
		return nil, err
	}
	return &kyc, nil
}

func (r *KYCRepository) Update(ctx context.Context, kyc *models.KYC) error {
	if err := r.db.WithContext(ctx).Save(kyc).Error; err != nil {
		return fmt.Errorf("failed to update kyc: %w", err)
	}
	return nil
}
