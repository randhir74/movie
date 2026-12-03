package service

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// UserAccountService is the app's PortalAccount: the first OTP login creates
// the user holding the verified contact (the "create user" step of signup);
// later logins find them.
type UserAccountService struct {
	users    *repository.UserRepository
	creators creatorStatusReader
	files    fileStore
}

func NewUserAccountService(users *repository.UserRepository, creators creatorStatusReader, files fileStore) *UserAccountService {
	return &UserAccountService{users: users, creators: creators, files: files}
}

// LoginAccount finds or creates the user for the phone number or email they
// logged in with. isNew is true the first time, when the app shows profile setup.
func (a *UserAccountService) LoginAccount(ctx context.Context, tx *gorm.DB, contact models.LoginIdentifier) (*models.UserSession, bool, error) {
	users := a.users.WithTx(tx)
	var (
		user  *models.User
		isNew bool
		err   error
	)
	switch contact.Type {
	case config.PhoneNumber:
		user, isNew, err = users.FindOrCreateByPhone(ctx, contact.Value)
	case config.Email:
		user, isNew, err = users.FindOrCreateByEmail(ctx, contact.Value)
	default:
		return nil, false, fmt.Errorf("unsupported contact type %q", contact.Type)
	}
	if err != nil {
		return nil, false, err
	}

	creatorStatus := config.EmptyString
	if !isNew {
		creatorStatus, err = a.creators.Status(ctx, user.ID.String())
		if err != nil && !errors.Is(err, apperrors.ErrCreatorNotFound) {
			return nil, false, err
		}
	}
	return newUserSession(user, creatorStatus, photoURL(a.files, user.PhotoKey)), isNew, nil
}

func (a *UserAccountService) AttachContact(ctx context.Context, userID string, contact models.LoginIdentifier) error {
	return a.users.AttachContact(ctx, userID, contact)
}

// newUserSession holds the fields /me serves for the user.
func newUserSession(user *models.User, creatorStatus, photoURL string) *models.UserSession {
	return &models.UserSession{
		UserID:        user.ID.String(),
		PhoneNumber:   deref(user.PhoneNumber),
		Email:         deref(user.Email),
		Username:      deref(user.Username),
		FirstName:     deref(user.FirstName),
		LastName:      deref(user.LastName),
		PhotoURL:      photoURL,
		CreatorStatus: creatorStatus,
		Status:        user.Status,
		CreatedAt:     user.CreatedAt,
	}
}

// photoURL is the public URL of a stored photo, or empty if there is none.
func photoURL(files fileStore, photoKey *string) string {
	if photoKey == nil {
		return config.EmptyString
	}
	return files.URL(*photoKey)
}

func deref(value *string) string {
	if value == nil {
		return config.EmptyString
	}
	return *value
}
