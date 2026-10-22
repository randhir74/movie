package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"unicode/utf8"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"backend/internal/user/repository"
	"backend/internal/user/utils"

	"gorm.io/gorm"
)

// InvestorService manages the investor's own details.
type InvestorService struct {
	investorRepo   *repository.InvestorRepository
	sessionService *SessionService
}

func NewInvestorService(investorRepo *repository.InvestorRepository, sessions *SessionService) *InvestorService {
	return &InvestorService{investorRepo: investorRepo, sessionService: sessions}
}

// CompleteSignup sets the name (and optionally email) of an investor who has just
// logged in with OTP. It can only be done once; later changes need a separate
// profile-update API. All of the user's sessions are updated so /investor/me
// reflects the new details immediately.
func (s *InvestorService) CompleteSignup(ctx context.Context, session *models.UserSession, investorUser models.InvestorDetailsInput) (*models.UserSession, error) {
	firstName := strings.TrimSpace(investorUser.FirstName)
	lastName := strings.TrimSpace(investorUser.LastName)
	if firstName == "" || lastName == "" {
		return nil, fmt.Errorf("%w: first name and last name are required", apperrors.ErrInvalidInput)
	}
	if utf8.RuneCountInString(firstName) > config.MaxNameLength || utf8.RuneCountInString(lastName) > config.MaxNameLength {
		return nil, fmt.Errorf("%w: first and last name must be at most %d characters", apperrors.ErrInvalidInput, config.MaxNameLength)
	}

	var email *string
	if strings.TrimSpace(investorUser.Email) != "" {
		normalized, err := utils.NormalizeEmail(investorUser.Email)
		if err != nil {
			return nil, err
		}
		// An investor who logged in with their email already has it set; it can't
		// be replaced with a different one here.
		if session.Email != "" && session.Email != normalized {
			return nil, fmt.Errorf("%w: email is already set to the one used to log in", apperrors.ErrInvalidInput)
		}
		email = &normalized
	}

	if err := s.investorRepo.SetDetails(ctx, session.ProfileID, firstName, lastName, email); err != nil {
		return nil, err
	}

	setName := func(us *models.UserSession) {
		us.FirstName = firstName
		us.LastName = lastName
		if email != nil {
			us.Email = *email
		}
	}
	if err := s.sessionService.UpdateUserSessions(ctx, config.Investor, session.ProfileID, setName); err != nil {
		// The DB is already updated; the details show up in /me after the next login.
		log.Printf("[INVESTOR] failed to update sessions for user %s: %v", session.ProfileID, err)
	}

	updated := *session
	setName(&updated)
	return &updated, nil
}

func (s *InvestorService) LoginAccount(ctx context.Context, tx *gorm.DB, id models.LoginIdentifier) (*models.UserSession, bool, error) {
	return loginInvestor(ctx, s.investorRepo.WithTx(tx), id)
}
