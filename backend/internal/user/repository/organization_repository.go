package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// organizationUniqueFields maps the unique indexes on organizations to the API
// field name, so a duplicate value can be reported precisely.
var organizationUniqueFields = map[string]string{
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

// CreateEmpty creates the partner's organization with no details; they are
// added during KYC.
func (r *OrganizationRepository) CreateEmpty(ctx context.Context, partnerUserID uuid.UUID) (*models.Organization, error) {
	organization := &models.Organization{ID: uuid.New(), PartnerUserID: partnerUserID}
	if err := r.db.WithContext(ctx).Omit("PartnerUser").Create(organization).Error; err != nil {
		return nil, fmt.Errorf("failed to create organization: %w", err)
	}
	return organization, nil
}

// GetByPartnerUserID returns the partner's organization or ErrOrganizationNotFound.
func (r *OrganizationRepository) GetByPartnerUserID(ctx context.Context, partnerUserID uuid.UUID) (*models.Organization, error) {
	var organization models.Organization
	if err := firstOrError(r.db.WithContext(ctx), &organization, apperrors.ErrOrganizationNotFound, "partner_user_id = ?", partnerUserID); err != nil {
		return nil, err
	}
	return &organization, nil
}

// GetByID returns the organization, with its partner (for the registered email),
// or ErrOrganizationNotFound.
func (r *OrganizationRepository) GetByID(ctx context.Context, id string) (*models.Organization, error) {
	var organization models.Organization
	if err := firstOrError(r.db.WithContext(ctx).Preload("PartnerUser"), &organization, apperrors.ErrOrganizationNotFound, "id = ?", id); err != nil {
		return nil, err
	}
	return &organization, nil
}

// UpdateOrganization saves the organization's own fields (never its partner).
// Returns ErrDuplicateValue (naming the field) if a unique value is already used
// by another organization.
func (r *OrganizationRepository) UpdateOrganization(ctx context.Context, organization *models.Organization) error {
	if err := r.db.WithContext(ctx).Omit("PartnerUser").Save(organization).Error; err != nil {
		return mapUniqueViolation(err)
	}
	return nil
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
