package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) WithTx(tx *gorm.DB) *UserRepository {
	return &UserRepository{db: tx}
}

// FindOrCreateByPhone returns the user with this phone number, creating an empty
// active one that holds the number if needed. isNew reports whether it was
// created. Safe when two logins for the same phone run at once.
func (r *UserRepository) FindOrCreateByPhone(ctx context.Context, phoneNumber string) (user *models.User, isNew bool, err error) {
	user = newUser()
	user.PhoneNumber = &phoneNumber
	return r.findOrCreate(ctx, user, config.PhoneNumber, phoneNumber)
}

// FindOrCreateByEmail is FindOrCreateByPhone for email logins. The email must
// already be normalized (lower-case).
func (r *UserRepository) FindOrCreateByEmail(ctx context.Context, email string) (user *models.User, isNew bool, err error) {
	user = newUser()
	user.Email = &email
	return r.findOrCreate(ctx, user, config.Email, email)
}

func (r *UserRepository) findOrCreate(ctx context.Context, user *models.User, contactType, value string) (*models.User, bool, error) {
	column := contactColumns[contactType]
	isNew, err := createIfAbsent(ctx, r.db, user, column)
	if err != nil {
		return nil, false, fmt.Errorf("failed to create user: %w", err)
	}
	if isNew {
		return user, true, nil
	}
	existing, err := r.findBy(ctx, column, value)
	return existing, false, err
}

func newUser() *models.User {
	return &models.User{ID: uuid.New(), Status: config.StatusActive}
}

// GetByID returns the user, or ErrUserNotFound.
func (r *UserRepository) GetByID(ctx context.Context, userID string) (*models.User, error) {
	return r.findBy(ctx, "id", userID)
}

// AttachContact adds a verified phone number or email to a user that doesn't
// have one of that type yet. See attachContact for the errors.
func (r *UserRepository) AttachContact(ctx context.Context, userID string, contact models.LoginIdentifier) error {
	return attachContact(ctx, r.db, &models.User{}, userID, contact.Type, contact.Value)
}

// UpdateDetails sets the user's name, username and bio and returns the updated
// user. Returns ErrUsernameTaken if another user has the username.
func (r *UserRepository) UpdateDetails(ctx context.Context, userID string, details models.UserDetails) (*models.User, error) {
	var user models.User
	result := r.db.WithContext(ctx).Model(&user).
		Clauses(clause.Returning{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"first_name": details.FirstName,
			"last_name":  nullIfEmpty(details.LastName),
			"username":   details.Username,
			"bio":        nullIfEmpty(details.Bio),
		})
	if result.Error != nil {
		if isUniqueViolation(result.Error) {
			return nil, apperrors.ErrUsernameTaken
		}
		return nil, fmt.Errorf("failed to update user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, apperrors.ErrUserNotFound
	}
	return &user, nil
}

// IsUsernameTaken reports whether a user other than exceptUserID has the username.
func (r *UserRepository) IsUsernameTaken(ctx context.Context, username, exceptUserID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.User{}).
		Where("username = ? AND id <> ?", username, exceptUserID).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed to check username: %w", err)
	}
	return count > 0, nil
}

// ReplacePhotoKey stores the user's new photo key and returns the previous one
// (nil if there was none), so the caller can delete the old file.
func (r *UserRepository) ReplacePhotoKey(ctx context.Context, userID, photoKey string) (previousKey *string, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := firstOrError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("photo_key"), &user, apperrors.ErrUserNotFound, "id = ?", userID); err != nil {
			return err
		}
		previousKey = user.PhotoKey
		return tx.Model(&models.User{}).Where("id = ?", userID).Update("photo_key", photoKey).Error
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save photo: %w", err)
	}
	return previousKey, nil
}

// findBy looks a user up by a column that is never taken from input.
func (r *UserRepository) findBy(ctx context.Context, column, value string) (*models.User, error) {
	var user models.User
	if err := firstOrError(r.db.WithContext(ctx), &user, apperrors.ErrUserNotFound, column+" = ?", value); err != nil {
		return nil, err
	}
	return &user, nil
}

// nullIfEmpty stores an optional text field as NULL when it is empty.
func nullIfEmpty(value string) *string {
	if value == config.EmptyString {
		return nil
	}
	return &value
}
