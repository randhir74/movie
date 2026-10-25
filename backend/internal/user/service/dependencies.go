package service

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/internal/user/handler"
	"backend/internal/user/models"
)

// This file holds every interface the services depend on. Each is small and
// defined here, by its consumer, so services can be unit tested with fakes; the
// real implementations are the repositories, OTPService, SessionService and
// GormTransactionRunner, wired together in cmd/api/main.go.

// --- Portals ---

// PortalAccount plugs a portal (investor, partner) into the shared OTP login and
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

// partnerLoginStore is what the partner login needs from the database. One is
// built per login transaction (implemented by partnerLoginRepositories in partner_account_service.go).
type partnerLoginStore interface {
	FindOrCreatePartner(ctx context.Context, contact models.LoginIdentifier) (partner *models.PartnerUser, isNew bool, err error)
	// CreateEmptyOrganization creates the organization with only its registered email.
	CreateEmptyOrganization(ctx context.Context, partnerUserID uuid.UUID, email string) (*models.Organization, error)
	// CreateKYC creates the KYC record with its configured verification cases and documents.
	CreateKYC(ctx context.Context, kyc *models.KYC) error
	// FindOrganizationKYC returns the KYC record of the partner's organization.
	FindOrganizationKYC(ctx context.Context, partnerUserID uuid.UUID) (*models.KYC, error)
}

// contactAttacher adds a verified contact to an account (implemented by
// InvestorRepository and PartnerRepository).
type contactAttacher interface {
	AttachContact(ctx context.Context, userID string, contact models.LoginIdentifier) error
}

// investorNameSetter stores an investor's name once (implemented by InvestorRepository).
type investorNameSetter interface {
	SetName(ctx context.Context, id, firstName, lastName string) error
}

// organizationStore loads and saves organizations (implemented by OrganizationRepository).
type organizationStore interface {
	GetByID(ctx context.Context, id string) (*models.Organization, error)
	GetByPartnerUserID(ctx context.Context, partnerUserID uuid.UUID) (*models.Organization, error)
	UpdateOrganization(ctx context.Context, organization *models.Organization) error
}

// organizationFinder loads one organization (implemented by OrganizationRepository).
type organizationFinder interface {
	GetByID(ctx context.Context, id string) (*models.Organization, error)
}

// documentReviewer applies a verification decision to a document, its case and
// its KYC. One is built per transaction (implemented by handler.KYCHandler).
type documentReviewer interface {
	ApplyDocumentDecision(ctx context.Context, documentID uuid.UUID, decision models.VerificationDecision) (*handler.DocumentReview, error)
}
