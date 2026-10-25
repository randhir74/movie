package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

type VerificationCasesRepository struct {
	db *gorm.DB
}

func NewVerificationCasesRepository(db *gorm.DB) *VerificationCasesRepository {
	return &VerificationCasesRepository{db: db}
}

func (r *VerificationCasesRepository) WithTx(tx *gorm.DB) *VerificationCasesRepository {
	return &VerificationCasesRepository{db: tx}
}

func (r *VerificationCasesRepository) Create(ctx context.Context, verificationCase *models.VerificationCases) error {
	if err := r.db.WithContext(ctx).Create(verificationCase).Error; err != nil {
		return fmt.Errorf("failed to create verification case: %w", err)
	}
	return nil
}

func (r *VerificationCasesRepository) Update(ctx context.Context, verificationCase *models.VerificationCases) error {
	if err := r.db.WithContext(ctx).Save(verificationCase).Error; err != nil {
		return fmt.Errorf("failed to update verification case: %w", err)
	}
	return nil
}

// ListByKYCID returns every case of a KYC record, oldest first.
func (r *VerificationCasesRepository) ListByKYCID(ctx context.Context, kycID uuid.UUID) ([]models.VerificationCases, error) {
	var verificationCases []models.VerificationCases
	if err := r.db.WithContext(ctx).Where("kyc_id = ?", kycID).Order("created_at").Find(&verificationCases).Error; err != nil {
		return nil, fmt.Errorf("failed to list verification cases: %w", err)
	}
	return verificationCases, nil
}

// GetByID returns the case or ErrVerificationCaseNotFound.
func (r *VerificationCasesRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.VerificationCases, error) {
	var verificationCase models.VerificationCases
	if err := firstOrError(r.db.WithContext(ctx), &verificationCase, apperrors.ErrVerificationCaseNotFound, "id = ?", id); err != nil {
		return nil, err
	}
	return &verificationCase, nil
}
