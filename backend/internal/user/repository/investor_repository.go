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

type InvestorRepository struct {
	db *gorm.DB
}

func NewInvestorRepository(db *gorm.DB) *InvestorRepository {
	return &InvestorRepository{db: db}
}

func (r *InvestorRepository) WithTx(tx *gorm.DB) *InvestorRepository {
	return &InvestorRepository{db: tx}
}

// FindOrCreateByPhone returns the investor with this phone number, creating an
// empty one (kyc_status=not_started, status=active) that holds the number if
// needed. isNew reports whether it was created. Safe when two logins for the
// same phone run at once.
func (r *InvestorRepository) FindOrCreateByPhone(ctx context.Context, phoneNumber string) (investor *models.InvestorUser, isNew bool, err error) {
	investor = newInvestor()
	investor.PhoneNumber = &phoneNumber
	return r.findOrCreate(ctx, investor, config.PhoneNumber, phoneNumber)
}

// FindOrCreateByEmail is FindOrCreateByPhone for email logins. The email must
// already be normalized (lower-case).
func (r *InvestorRepository) FindOrCreateByEmail(ctx context.Context, email string) (investor *models.InvestorUser, isNew bool, err error) {
	investor = newInvestor()
	investor.Email = &email
	return r.findOrCreate(ctx, investor, config.Email, email)
}

func (r *InvestorRepository) findOrCreate(ctx context.Context, investor *models.InvestorUser, contactType, value string) (*models.InvestorUser, bool, error) {
	column := contactColumns[contactType]
	isNew, err := createIfAbsent(ctx, r.db, investor, column)
	if err != nil {
		return nil, false, fmt.Errorf("failed to create investor: %w", err)
	}
	if isNew {
		return investor, true, nil
	}
	existing, err := r.findBy(ctx, column, value)
	return existing, false, err
}

func newInvestor() *models.InvestorUser {
	return &models.InvestorUser{
		ID:        uuid.New(),
		KYCStatus: config.KYCStatusNotStarted,
		Status:    config.StatusActive,
	}
}

// AttachContact adds a verified phone number or email to an investor that
// doesn't have one of that type yet. See attachContact for the errors.
func (r *InvestorRepository) AttachContact(ctx context.Context, investorUserID string, contact models.LoginIdentifier) error {
	return attachContact(ctx, r.db, &models.InvestorUser{}, investorUserID, contact.Type, contact.Value)
}

// SetName sets the investor's name, only if it has not been set yet. The check
// and the write are one UPDATE, so two concurrent calls cannot both succeed.
// Returns ErrProfileExists if the name was already set.
func (r *InvestorRepository) SetName(ctx context.Context, id, firstName, lastName string) error {
	result := r.db.WithContext(ctx).Model(&models.InvestorUser{}).
		Where("id = ? AND first_name IS NULL", id).
		Updates(map[string]any{"first_name": firstName, "last_name": lastName})
	if result.Error != nil {
		return fmt.Errorf("failed to update investor: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrProfileExists
	}
	return nil
}

// findBy looks an investor up by a column that is never taken from input.
func (r *InvestorRepository) findBy(ctx context.Context, column, value string) (*models.InvestorUser, error) {
	var investor models.InvestorUser
	if err := firstOrError(r.db.WithContext(ctx), &investor, apperrors.ErrInvestorNotFound, column+" = ?", value); err != nil {
		return nil, err
	}
	return &investor, nil
}
