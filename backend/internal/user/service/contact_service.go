package service

import (
	"context"
	"log"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// ContactService lets a signed-in user add the contact their account is missing
// (a phone number or an email), verified with a one-time code. Replacing a
// contact the account already has is not supported yet.
type ContactService struct {
	otpCodes otpCodes
	portals  map[string]PortalAccount
	sessions sessionUpdater
	contacts contactResolver
}

func NewContactService(otpCodes otpCodes, portals map[string]PortalAccount, sessions sessionUpdater, phones phoneNormalizer) *ContactService {
	return &ContactService{otpCodes: otpCodes, portals: portals, sessions: sessions, contacts: contactResolver{phones: phones}}
}

// SendOTPCode sends a code to the contact being added. Returns ErrContactAlreadySet
// if the account already has a contact of that type.
func (s *ContactService) SendOTPCode(ctx context.Context, sess *models.UserSession, rawPhone, rawEmail string) error {
	contact, err := s.contacts.resolve(rawPhone, rawEmail)
	if err != nil {
		return err
	}
	if hasContactType(sess, contact.Type) {
		return apperrors.ErrContactAlreadySet
	}
	return s.otpCodes.Send(ctx, sess.UserType, config.OTPPurposeAddContact, contact)
}

// VerifyOTPCode checks the code and attaches the contact to the account, then
// updates all of the user's sessions. Returns ContactInUseError if another
// user already has the contact; accounts are never merged.
func (s *ContactService) VerifyOTPCode(ctx context.Context, sess *models.UserSession, rawPhone, rawEmail, otp string) (*models.UserSession, error) {
	portal, ok := s.portals[sess.UserType]
	if !ok {
		return nil, apperrors.ErrPortalMismatch
	}
	contact, err := s.contacts.resolve(rawPhone, rawEmail)
	if err != nil {
		return nil, err
	}
	if hasContactType(sess, contact.Type) {
		return nil, apperrors.ErrContactAlreadySet
	}
	if err := s.otpCodes.Verify(ctx, sess.UserType, config.OTPPurposeAddContact, contact, otp); err != nil {
		return nil, err
	}
	if err := portal.AttachContact(ctx, sess.UserID, contact); err != nil {
		return nil, err
	}

	setContact := func(userSession *models.UserSession) { setContactOnSession(userSession, contact) }
	if err := s.sessions.UpdateUserSessions(ctx, sess.UserType, sess.UserID, setContact); err != nil {
		// The DB is already updated; the contact shows up in /me after the next login.
		log.Printf("[CONTACT] failed to update sessions for %s user %s: %v", sess.UserType, sess.UserID, err)
	}
	updated := *sess
	setContact(&updated)
	return &updated, nil
}

func hasContactType(sess *models.UserSession, contactType string) bool {
	if contactType == config.Email {
		return sess.Email != config.EmptyString
	}
	return sess.PhoneNumber != config.EmptyString
}

func setContactOnSession(sess *models.UserSession, contact models.LoginIdentifier) {
	if contact.Type == config.Email {
		sess.Email = contact.Value
	} else {
		sess.PhoneNumber = contact.Value
	}
}
