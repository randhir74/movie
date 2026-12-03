package service

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// LoginResult is returned by VerifyOTP.
type LoginResult struct {
	SessionID string
	Session   *models.UserSession
	IsNewUser bool
}

// AuthService is the OTP login. Callers pass the userType, which scopes OTPs and
// sessions. A phone number or an email logs in; if both are sent, the phone wins.
type AuthService struct {
	transactions TransactionRunner
	otp          otpCodes
	sessions     sessionStore
	portals      map[string]PortalAccount
	contacts     contactResolver
}

func NewAuthService(
	transactions TransactionRunner,
	otp otpCodes,
	sessions sessionStore,
	portals map[string]PortalAccount,
	phones phoneNormalizer,
) *AuthService {
	return &AuthService{
		transactions: transactions,
		otp:          otp,
		sessions:     sessions,
		portals:      portals,
		contacts:     contactResolver{phones: phones},
	}
}

// SendOTP sends a login code to the phone number or email in the request (the
// phone number if both are given).
func (s *AuthService) SendOTP(ctx context.Context, userType, rawPhone, rawEmail string) error {
	if _, err := s.portal(userType); err != nil {
		return err
	}
	contact, err := s.contacts.resolve(rawPhone, rawEmail)
	if err != nil {
		return err
	}
	return s.otp.Send(ctx, userType, config.OTPPurposeLogin, contact)
}

// VerifyOTP checks the login code, finds or creates the user (holding the
// now-verified contact), and creates a session. IsNewUser is true at signup.
func (s *AuthService) VerifyOTP(ctx context.Context, userType, rawPhone, rawEmail, otp string) (*LoginResult, error) {
	portal, err := s.portal(userType)
	if err != nil {
		return nil, err
	}
	contact, err := s.contacts.resolve(rawPhone, rawEmail)
	if err != nil {
		return nil, err
	}
	if err := s.otp.Verify(ctx, userType, config.OTPPurposeLogin, contact, otp); err != nil {
		return nil, err
	}

	var sess *models.UserSession
	var isNew bool
	err = s.transactions.InTransaction(ctx, func(tx *gorm.DB) error {
		var loginErr error
		sess, isNew, loginErr = portal.LoginAccount(ctx, tx, contact)
		return loginErr
	})
	if err != nil {
		return nil, err
	}
	if sess.Status != config.StatusActive {
		return nil, apperrors.ErrAccountInactive
	}

	sess.UserType = userType
	sessionID, err := s.sessions.Create(ctx, sess)
	if err != nil {
		return nil, err
	}
	return &LoginResult{SessionID: sessionID, Session: sess, IsNewUser: isNew}, nil
}

func (s *AuthService) Logout(ctx context.Context, sess *models.UserSession) error {
	return s.sessions.Delete(ctx, sess)
}

func (s *AuthService) portal(userType string) (PortalAccount, error) {
	portal, ok := s.portals[userType]
	if !ok {
		return nil, fmt.Errorf("%w: unknown user type %q", apperrors.ErrInvalidInput, userType)
	}
	return portal, nil
}
