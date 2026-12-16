package service

import (
	"context"
	"io"

	"gorm.io/gorm"

	"backend/internal/user/models"
)

// This file holds every interface the services depend on. Each is small and
// defined here, by its consumer, so services can be unit tested with fakes; the
// real implementations are the repositories, OTPService, SessionService,
// storage.LocalStorage and GormTransactionRunner, wired together in
// cmd/api/main.go.

// --- Accounts ---

// PortalAccount plugs a user type into the shared OTP login and contact flows.
// Filmera has one app, so there is one: UserAccountService.
type PortalAccount interface {
	// LoginAccount runs inside the login transaction and returns the session
	// fields for the user with the verified phone number or email, creating the
	// user if they are new.
	LoginAccount(ctx context.Context, tx *gorm.DB, contact models.LoginIdentifier) (sess *models.UserSession, isNew bool, err error)
	// AttachContact adds a verified phone number or email to a user that doesn't
	// have one of that type yet.
	AttachContact(ctx context.Context, userID string, contact models.LoginIdentifier) error
}

// --- Infrastructure ---

// TransactionRunner runs fn in one database transaction: it commits if fn
// returns nil and rolls back otherwise. Services depend on this instead of
// *gorm.DB so they can be unit tested with a fake.
type TransactionRunner interface {
	InTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error
}

// otpCodes sends and checks one-time codes (implemented by OTPService).
type otpCodes interface {
	Send(ctx context.Context, userType, purpose string, contact models.LoginIdentifier) error
	Verify(ctx context.Context, userType, purpose string, contact models.LoginIdentifier, otp string) error
}

// sessionStore creates and deletes login sessions (implemented by SessionService).
type sessionStore interface {
	Create(ctx context.Context, sess *models.UserSession) (string, error)
	Delete(ctx context.Context, sess *models.UserSession) error
}

// sessionUpdater changes every live session of a user (implemented by SessionService).
type sessionUpdater interface {
	UpdateUserSessions(ctx context.Context, userType, userID string, update func(*models.UserSession)) error
}

// fileStore keeps uploaded files (implemented by storage.LocalStorage).
type fileStore interface {
	Save(ctx context.Context, key string, content io.Reader) error
	Delete(ctx context.Context, key string) error
	URL(key string) string
}

// phoneNormalizer turns a typed phone number into E.164 (implemented by utils.PhoneNormalizer).
type phoneNormalizer interface {
	Normalize(raw string) (string, error)
}

// --- Persistence ---

// userStore reads and changes a user's own details (implemented by UserRepository).
type userStore interface {
	GetByID(ctx context.Context, userID string) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	GetProfileByID(ctx context.Context, userID string) (*models.User, error)
	UpdateDetails(ctx context.Context, userID string, details models.UserDetails) (*models.User, error)
	UpdateProfile(ctx context.Context, userID string, input models.ProfileInput) (*models.User, error)
	IsUsernameTaken(ctx context.Context, username, exceptUserID string) (bool, error)
	ReplacePhotoKey(ctx context.Context, userID, photoKey string) (previousKey *string, err error)
}

// creatorStatusReader returns a user's creator status (implemented by CreatorRepository).
type creatorStatusReader interface {
	Status(ctx context.Context, userID string) (string, error)
}

// creatorReader loads a creator with its categories and links (implemented by CreatorRepository).
type creatorReader interface {
	Get(ctx context.Context, userID string) (*models.Creator, error)
}

// creatorStore creates creators and changes their categories (implemented by CreatorRepository).
type creatorStore interface {
	creatorReader
	Create(ctx context.Context, creator *models.Creator) error
	UpdateCategories(ctx context.Context, userID string, categories []models.Category, editableStatuses []string, newStatus func(current string) string) (*models.Creator, error)
}

// categoryFinder looks up creator categories (implemented by CategoryRepository).
type categoryFinder interface {
	ListActive(ctx context.Context) ([]models.Category, error)
	FindActiveBySlugs(ctx context.Context, slugs []string) ([]models.Category, error)
}

// socialProfileStore changes a creator's social profiles (implemented by CreatorRepository).
type socialProfileStore interface {
	AddSocialProfile(ctx context.Context, profile *models.CreatorSocialProfile, editableStatuses []string, maxCount int) error
	UpdateSocialProfile(ctx context.Context, profile *models.CreatorSocialProfile, editableStatuses []string) error
	DeleteSocialProfile(ctx context.Context, userID, profileID string, editableStatuses []string) error
}

// workLinkStore changes a creator's work links (implemented by CreatorRepository).
type workLinkStore interface {
	AddWorkLink(ctx context.Context, link *models.CreatorWorkLink, editableStatuses []string, maxCount int) error
	UpdateWorkLink(ctx context.Context, link *models.CreatorWorkLink, editableStatuses []string) error
	DeleteWorkLink(ctx context.Context, userID, linkID string, editableStatuses []string) error
}
