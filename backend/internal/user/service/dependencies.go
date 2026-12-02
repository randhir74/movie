package service

import (
	"context"

	"gorm.io/gorm"

	"backend/internal/user/models"
)

// This file holds every interface the services depend on. Each is small and
// defined here, by its consumer, so services can be unit tested with fakes; the
// real implementations are the repositories, OTPService, SessionService and
// GormTransactionRunner, wired together in cmd/api/main.go.

// --- Portals ---

// PortalAccount plugs a user type (today: investor) into the shared OTP login and
// contact flows.
type PortalAccount interface {
	// LoginAccount runs inside the login transaction and returns the session
	// fields for the user's account on that portal (found by the verified phone
	// number or email), creating the account if it is new.
	LoginAccount(ctx context.Context, tx *gorm.DB, contact models.LoginIdentifier) (sess *models.UserSession, isNew bool, err error)
	// AttachContact adds a verified phone number or email to an account that
	// doesn't have one of that type yet.
	AttachContact(ctx context.Context, profileID string, contact models.LoginIdentifier) error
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
	UpdateUserSessions(ctx context.Context, userType, profileID string, update func(*models.UserSession)) error
}

// --- Persistence ---

// investorNameSetter stores an investor's name once (implemented by InvestorRepository).
type investorNameSetter interface {
	SetName(ctx context.Context, id, firstName, lastName string) error
}
