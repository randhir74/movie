package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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

// FindOrCreateByUserID returns the user's investor account, creating an empty one
// (kyc_status=not_started, status=active) if needed. isNew reports whether it was created.
func (r *InvestorRepository) FindOrCreateByUserID(ctx context.Context, userID string) (investor *models.InvestorUser, isNew bool, err error) {
	investor = &models.InvestorUser{
		ID:        uuid.New(),
		KYCStatus: config.KYCStatusNotStarted,
		Status:    config.StatusActive,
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
	investor, err = r.FindByPhone(ctx, userID)
	return investor, false, err
}

// FindOrCreateByPhone returns the investor with this phone number, creating an
// empty one (kyc_status=not_started, status=active) if needed. isNew reports
// whether it was created. Safe when two logins for the same phone run at once.
func (r *InvestorRepository) FindOrCreateByPhone(ctx context.Context, phoneNumber string) (investor *models.InvestorUser, isNew bool, err error) {
	investor = newInvestor()
	investor.PhoneNumber = &phoneNumber
	isNew, err = r.createIfAbsent(ctx, investor, "phone_number")
	if err != nil || isNew {
		return investor, isNew, err
	}
	investor, err = r.FindByPhone(ctx, phoneNumber)
	return investor, false, err
}

// FindOrCreateByEmail is FindOrCreateByPhone for email logins. The email must
// already be normalized (lower-case).
func (r *InvestorRepository) FindOrCreateByEmail(ctx context.Context, email string) (investor *models.InvestorUser, isNew bool, err error) {
	investor = newInvestor()
	investor.Email = &email
	isNew, err = r.createIfAbsent(ctx, investor, "email")
	if err != nil || isNew {
		return investor, isNew, err
	}
	investor, err = r.FindByEmail(ctx, email)
	return investor, false, err
}

func newInvestor() *models.InvestorUser {
	return &models.InvestorUser{
		ID:        uuid.New(),
		KYCStatus: config.KYCStatusNotStarted,
		Status:    config.StatusActive,
	}
}

// createIfAbsent inserts the investor unless one already has the same value in
// uniqueColumn. Returns true if a row was inserted.
func (r *InvestorRepository) createIfAbsent(ctx context.Context, investor *models.InvestorUser, uniqueColumn string) (bool, error) {
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: uniqueColumn}}, DoNothing: true}).
		Create(investor)
	if result.Error != nil {
		return false, fmt.Errorf("failed to create investor: %w", result.Error)
	}
	return result.RowsAffected == 1, nil
}

func (r *InvestorRepository) FindByEmail(ctx context.Context, email string) (*models.InvestorUser, error) {
	var investor models.InvestorUser
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&investor).Error; err != nil {
		return nil, err
	}
	return &investor, nil
}

func (r *InvestorRepository) FindByPhone(ctx context.Context, phoneNumber string) (*models.InvestorUser, error) {
	var investor models.InvestorUser
	if err := r.db.WithContext(ctx).Where("phone_number = ?", phoneNumber).First(&investor).Error; err != nil {
		return nil, err
	}
	return &investor, nil
}

func (r *InvestorRepository) FindByID(ctx context.Context, id string) (*models.InvestorUser, error) {
	var investor models.InvestorUser
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&investor).Error; err != nil {
		return nil, err
	}
	return &investor, nil
}

// SetDetails sets the investor's name, and the email if one is given, only if the
// name has not been set yet. The check and the write are one UPDATE, so two
// concurrent calls cannot both succeed. A nil email leaves the stored email (e.g.
// the one used to log in) untouched. Returns ErrProfileExists if the details were
// already set and ErrEmailInUse if another investor has the email.
func (r *InvestorRepository) SetDetails(ctx context.Context, id, firstName, lastName string, email *string) error {
	changes := map[string]any{"first_name": firstName, "last_name": lastName}
	if email != nil {
		changes["email"] = *email
	}
	result := r.db.WithContext(ctx).Model(&models.InvestorUser{}).
		Where("id = ? AND first_name IS NULL", id).
		Updates(changes)
	if result.Error != nil {
		if isUniqueViolation(result.Error) {
			return apperrors.ErrEmailInUse
		}
		return fmt.Errorf("failed to update investor: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrProfileExists
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == config.PGUniqueViolationCode
}
