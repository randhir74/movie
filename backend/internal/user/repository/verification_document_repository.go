package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

type VerificationDocumentsRepository struct {
	db *gorm.DB
}

func NewVerificationDocumentsRepository(db *gorm.DB) *VerificationDocumentsRepository {
	return &VerificationDocumentsRepository{db: db}
}

func (r *VerificationDocumentsRepository) WithTx(tx *gorm.DB) *VerificationDocumentsRepository {
	return &VerificationDocumentsRepository{db: tx}
}

func (r *VerificationDocumentsRepository) Create(ctx context.Context, verificationDocument *models.VerificationDocuments) error {
	if err := r.db.WithContext(ctx).Create(verificationDocument).Error; err != nil {
		return fmt.Errorf("failed to create verification document: %w", err)
	}
	return nil
}

func (r *VerificationDocumentsRepository) Update(ctx context.Context, verificationDocument *models.VerificationDocuments) error {
	if err := r.db.WithContext(ctx).Save(verificationDocument).Error; err != nil {
		return fmt.Errorf("failed to update verification document: %w", err)
	}
	return nil
}

// GetByVerificationCaseID returns the case's document (each case has exactly one).
func (r *VerificationDocumentsRepository) GetByVerificationCaseID(ctx context.Context, verificationCaseID uuid.UUID) (*models.VerificationDocuments, error) {
	var verificationDocument models.VerificationDocuments
	if err := r.db.WithContext(ctx).Where("verification_case_id = ?", verificationCaseID).First(&verificationDocument).Error; err != nil {
		return nil, fmt.Errorf("failed to get verification document: %w", err)
	}
	return &verificationDocument, nil
}

// GetByID returns the document or ErrVerificationDocumentNotFound.
func (r *VerificationDocumentsRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.VerificationDocuments, error) {
	var verificationDocument models.VerificationDocuments
	if err := firstOrError(r.db.WithContext(ctx), &verificationDocument, apperrors.ErrVerificationDocumentNotFound, "id = ?", id); err != nil {
		return nil, err
	}
	return &verificationDocument, nil
}
