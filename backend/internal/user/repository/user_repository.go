package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/internal/user/models"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// WithTx returns a copy of the repository that runs on the given transaction.
func (r *UserRepository) WithTx(tx *gorm.DB) *UserRepository {
	return &UserRepository{db: tx}
}

// FindOrCreateByPhone returns the user for the phone, creating it if needed.
// It is safe when two requests for the same phone run at the same time.
// isNew reports whether this call created the user.
func (r *UserRepository) FindOrCreateByPhone(ctx context.Context, phoneNumber string) (user *models.User, isNew bool, err error) {
	user = &models.User{PhoneNumber: phoneNumber}
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "phone_number"}}, DoNothing: true}).
		Create(user)
	if result.Error != nil {
		return nil, false, fmt.Errorf("failed to create user: %w", result.Error)
	}
	if result.RowsAffected == 1 {
		return user, true, nil
	}
	user, err = r.FindUserByPhone(ctx, phoneNumber)
	return user, false, err
}

func (r *UserRepository) FindUserByPhone(ctx context.Context, phoneNumber string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("phone_number = ?", phoneNumber).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
