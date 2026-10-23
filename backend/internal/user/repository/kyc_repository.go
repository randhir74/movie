package repository

import (
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"context"
	"errors"

	"gorm.io/gorm"
)

type KYCRepository struct {
	db *gorm.DB
}

func NewKYCRepository(db *gorm.DB) *KYCRepository {
	return &KYCRepository{db: db}
}

func (r *KYCRepository) FindByInvestorUserID(investorUserID string) (*models.KYC, error) {
	var kyc *models.KYC
	err := r.db.Where("investor_user_id = ?", investorUserID).First(&kyc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrOrganizationNotFound
	}
	if err != nil {
		return nil, err
	}
	return kyc, err
}

func (r *KYCRepository) FindByPartnerUserID(partnerUserID string) (*models.KYC, error) {
	var kyc *models.KYC
	err := r.db.Where("partner_user_id = ?", partnerUserID).First(&kyc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrOrganizationNotFound
	}
	if err != nil {
		return nil, err
	}
	return kyc, err
}

func (r *KYCRepository) Create(ctx context.Context, kycDetails *models.KYC) (*models.KYC, error) {
	err := r.db.WithContext(ctx).Create(kycDetails).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrKYCNotFound
	}
	if err != nil {
		return nil, err
	}
	return kycDetails, err
}

func (r *KYCRepository) Update(ctx context.Context, kycDetails *models.KYC) (*models.KYC, error) {
	err := r.db.WithContext(ctx).Save(kycDetails).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrKYCNotFound
	}
	if err != nil {
		return nil, err
	}
	return kycDetails, err
}
