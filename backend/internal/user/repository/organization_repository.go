package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// organizationUniqueFields maps the unique indexes on organizations to the API
// field name, so a duplicate value can be reported precisely.
var organizationUniqueFields = map[string]string{
	"idx_organizations_email": "email",
	"idx_organizations_cin":   "cin",
	"idx_organizations_llpin": "llpin",
	"idx_organizations_gstin": "gstin",
}

type OrganizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

func (r *OrganizationRepository) WithTx(tx *gorm.DB) *OrganizationRepository {
	return &OrganizationRepository{db: tx}
}

func (orgRepo *OrganizationRepository) GetByPartnerID(ctx context.Context, partnerID string) (*models.Organization, error) {
	var organization *models.Organization
	err := orgRepo.db.WithContext(ctx).Where("partner_user_id = ?", partnerID).First(&organization).Error
	if err != nil {
		return &models.Organization{}, err
	}

	return organization, nil
}

func (orgRepo *OrganizationRepository) GetByEmail(ctx context.Context, email string) (*models.Organization, error) {
	var organization *models.Organization
	err := orgRepo.db.WithContext(ctx).Where("email = ?", email).First(&organization).Error
	if err != nil {
		return &models.Organization{}, err
	}

	return organization, nil
}

func (r *OrganizationRepository) CreateKYC(ctx context.Context, kyc *models.KYC) error {
	return r.db.WithContext(ctx).Create(kyc).Error
}

func (r *OrganizationRepository) CreateOrganization(ctx context.Context, organization *models.Organization) (*models.Organization, error) {
	if err := r.db.WithContext(ctx).Create(organization).Error; err != nil {
		return nil, err
	}
	return organization, nil
}

// UpdateOrganization saves all fields of the organization. Returns
// ErrDuplicateValue (naming the field) if a unique value is already used by
// another organization.
func (orgRepo *OrganizationRepository) UpdateOrganization(ctx context.Context, organization *models.Organization) (*models.Organization, error) {
	err := orgRepo.db.WithContext(ctx).Save(organization).Error
	if err != nil {
		return nil, mapUniqueViolation(err)
	}

	return organization, nil
}

// GetByID returns the organization or ErrOrganizationNotFound.
func (orgRepo *OrganizationRepository) GetByID(ctx context.Context, id string) (*models.Organization, error) {
	var organization models.Organization
	err := orgRepo.db.WithContext(ctx).Where("id = ?", id).First(&organization).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrOrganizationNotFound
	}
	if err != nil {
		return nil, err
	}
	return &organization, nil
}

// mapUniqueViolation turns a unique-index violation into ErrDuplicateValue,
// naming the API field when the index is known. Other errors pass through.
func mapUniqueViolation(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != config.PGUniqueViolationCode {
		return err
	}
	if field, ok := organizationUniqueFields[pgErr.ConstraintName]; ok {
		return fmt.Errorf("%w: %s", apperrors.ErrDuplicateValue, field)
	}
	return apperrors.ErrDuplicateValue
}
