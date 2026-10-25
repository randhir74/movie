package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

type PartnerRepository struct {
	db *gorm.DB
}

func NewPartnerRepository(db *gorm.DB) *PartnerRepository {
	return &PartnerRepository{db: db}
}

func (r *PartnerRepository) WithTx(tx *gorm.DB) *PartnerRepository {
	return &PartnerRepository{db: tx}
}

// FindOrCreateByEmail returns the partner with this email, creating one
// (status=active) that holds the email if needed. isNew reports whether it was
// created. The email must already be normalized (lower-case). Partners log in by
// email only, so there is no phone lookup.
func (r *PartnerRepository) FindOrCreateByEmail(ctx context.Context, email string) (partner *models.PartnerUser, isNew bool, err error) {
	partner = newPartner()
	partner.Email = &email
	isNew, err = createIfAbsent(ctx, r.db, partner, contactColumns[config.Email])
	if err != nil {
		return nil, false, fmt.Errorf("failed to create partner: %w", err)
	}
	if isNew {
		return partner, true, nil
	}
	existing, err := r.findBy(ctx, contactColumns[config.Email], email)
	return existing, false, err
}

func newPartner() *models.PartnerUser {
	return &models.PartnerUser{ID: uuid.New(), Status: config.StatusActive}
}

// FindByID returns the partner or ErrPartnerNotFound.
func (r *PartnerRepository) FindByID(ctx context.Context, id string) (*models.PartnerUser, error) {
	return r.findBy(ctx, "id", id)
}

// AttachContact adds a verified phone number or email to a partner that doesn't
// have one of that type yet. See attachContact for the errors.
func (r *PartnerRepository) AttachContact(ctx context.Context, partnerUserID string, contact models.LoginIdentifier) error {
	return attachContact(ctx, r.db, &models.PartnerUser{}, partnerUserID, contact.Type, contact.Value)
}

// findBy looks a partner up by a column that is never taken from input.
func (r *PartnerRepository) findBy(ctx context.Context, column, value string) (*models.PartnerUser, error) {
	var partner models.PartnerUser
	if err := firstOrError(r.db.WithContext(ctx), &partner, apperrors.ErrPartnerNotFound, column+" = ?", value); err != nil {
		return nil, err
	}
	return &partner, nil
}
