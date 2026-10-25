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
)

// InvestorService manages the investor's own details.
type InvestorService struct {
	investors investorNameSetter
	sessions  sessionUpdater
}

func NewInvestorService(investors investorNameSetter, sessions sessionUpdater) *InvestorService {
	return &InvestorService{investors: investors, sessions: sessions}
}

// CompleteSignup sets the name of an investor who has just logged in with OTP.
// It can only be done once; later changes need a separate profile-update API.
// Email isn't taken here: contacts are only added once verified, through the
// contact flow. All of the user's sessions are updated so /investor/me reflects
// the name immediately.
func (s *InvestorService) CompleteSignup(ctx context.Context, session *models.UserSession, input models.InvestorDetailsInput) (*models.UserSession, error) {
	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)
	if firstName == "" || lastName == "" {
		return nil, fmt.Errorf("%w: first name and last name are required", apperrors.ErrInvalidInput)
	}
	if utf8.RuneCountInString(firstName) > config.MaxNameLength || utf8.RuneCountInString(lastName) > config.MaxNameLength {
		return nil, fmt.Errorf("%w: first and last name must be at most %d characters", apperrors.ErrInvalidInput, config.MaxNameLength)
	}

	if err := s.investors.SetName(ctx, session.ProfileID, firstName, lastName); err != nil {
		return nil, err
	}

	setName := func(us *models.UserSession) {
		us.FirstName = firstName
		us.LastName = lastName
	}
	if err := s.sessions.UpdateUserSessions(ctx, config.Investor, session.ProfileID, setName); err != nil {
		// The DB is already updated; the details show up in /me after the next login.
		log.Printf("[INVESTOR] failed to update sessions for user %s: %v", session.ProfileID, err)
	}

	updated := *session
	setName(&updated)
	return &updated, nil
}
