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
		UserID:    uuid.MustParse(userID),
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

func (r *InvestorRepository) FindByID(ctx context.Context, id string) (*models.InvestorUser, error) {
	var investor models.InvestorUser
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&investor).Error; err != nil {
		return nil, err
	}
	return &investor, nil
}

// SetDetails sets the investor's name and email only if they have not been set
// yet. The check and the write are one UPDATE, so two concurrent calls cannot both
// succeed. Returns ErrProfileExists if the details were already set and
// ErrEmailInUse if another investor has the email.
func (r *InvestorRepository) SetDetails(ctx context.Context, id, firstName, lastName string, email *string) error {
	result := r.db.WithContext(ctx).Model(&models.InvestorUser{}).
		Where("id = ? AND first_name IS NULL", id).
		Updates(map[string]any{"first_name": firstName, "last_name": lastName, "email": email})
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
