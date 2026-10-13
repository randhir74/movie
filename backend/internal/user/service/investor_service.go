package service

import (
	"context"
	"fmt"
	"log"
	"net/mail"
	"strings"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

type InvestorDetailsInput struct {
	FirstName string
	LastName  string
	Email     string // optional
}

// InvestorService manages the investor's own details.
type InvestorService struct {
	investorRepo *repository.InvestorRepository
	sessions     *SessionService
}

func NewInvestorService(investorRepo *repository.InvestorRepository, sessions *SessionService) *InvestorService {
	return &InvestorService{investorRepo: investorRepo, sessions: sessions}
}

// CompleteSignup sets the name (and optionally email) of an investor who has just
// logged in with OTP. It can only be done once; later changes need a separate
// profile-update API. All of the user's sessions are updated so /investor/me
// reflects the new details immediately.
func (s *InvestorService) CompleteSignup(ctx context.Context, sess *models.UserSession, in InvestorDetailsInput) (*models.UserSession, error) {
	firstName := strings.TrimSpace(in.FirstName)
	lastName := strings.TrimSpace(in.LastName)
	if firstName == "" || lastName == "" {
		return nil, fmt.Errorf("%w: first name and last name are required", apperrors.ErrInvalidInput)
	}

	var email *string
	if raw := strings.TrimSpace(in.Email); raw != "" {
		normalized := strings.ToLower(raw)
		if addr, err := mail.ParseAddress(normalized); err != nil || addr.Address != normalized {
			return nil, fmt.Errorf("%w: invalid email", apperrors.ErrInvalidInput)
		}
		email = &normalized
	}

	if err := s.investorRepo.SetDetails(ctx, sess.ProfileID, firstName, lastName, email); err != nil {
		return nil, err
	}

	setName := func(us *models.UserSession) {
		us.FirstName = firstName
		us.LastName = lastName
	}
	if err := s.sessions.UpdateUserSessions(ctx, config.Investor, sess.UserID, setName); err != nil {
		// The DB is already updated; the details show up in /me after the next login.
		log.Printf("[INVESTOR] failed to update sessions for user %s: %v", sess.UserID, err)
	}

	updated := *sess
	setName(&updated)
	return &updated, nil
}
