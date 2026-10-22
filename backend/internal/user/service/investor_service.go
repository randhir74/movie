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

	var email *string
	if raw := strings.TrimSpace(investorUser.Email); raw != "" {
		normalized := strings.ToLower(raw)
		if addr, err := mail.ParseAddress(normalized); err != nil || addr.Address != normalized {
			return nil, fmt.Errorf("%w: invalid email", apperrors.ErrInvalidInput)
		}
		email = &normalized
	}

	if err := s.investorRepo.SetDetails(ctx, session.ProfileID, firstName, lastName, email); err != nil {
		return nil, err
	}

	setName := func(us *models.UserSession) {
		us.FirstName = firstName
		us.LastName = lastName
	}
	if err := s.sessionService.UpdateUserSessions(ctx, config.Investor, session.UserID, setName); err != nil {
		// The DB is already updated; the details show up in /me after the next login.
		log.Printf("[INVESTOR] failed to update sessions for user %s: %v", session.UserID, err)
	}

	updated := *session
	setName(&updated)
	return &updated, nil
}

func (s *InvestorService) LoginAccount(ctx context.Context, tx *gorm.DB, user *models.User) (*models.UserSession, bool, error) {
	investor, isNew, err := s.investorRepo.WithTx(tx).FindOrCreateByUserID(ctx, user.ID.String())
	if err != nil {
		return nil, false, err
	}
	return &models.UserSession{
		UserID:    user.ID.String(),
		ProfileID: investor.ID.String(),
		FirstName: deref(investor.FirstName),
		LastName:  deref(investor.LastName),
		KYCStatus: investor.KYCStatus,
		Status:    investor.Status,
		CreatedAt: investor.CreatedAt,
	}, isNew, nil
}
