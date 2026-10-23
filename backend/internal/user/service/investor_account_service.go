package service

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"backend/config"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// InvestorAccountService is the investor portal's PortalAccount: the first OTP
// login creates an investor holding the verified contact; the name is added at
// signup and the other contact later, by OTP.
type InvestorAccountService struct {
	investorRepo *repository.InvestorRepository
}

func NewInvestorAccount(investorRepo *repository.InvestorRepository) *InvestorAccountService {
	return &InvestorAccountService{investorRepo: investorRepo}
}

func (a *InvestorAccountService) LoginAccount(ctx context.Context, tx *gorm.DB, contact models.LoginIdentifier) (*models.UserSession, bool, error) {
	return loginInvestor(ctx, a.investorRepo.WithTx(tx), contact)
}

func (a *InvestorAccountService) AttachContact(ctx context.Context, profileID string, contact models.LoginIdentifier) error {
	return a.investorRepo.AttachContact(ctx, profileID, contact)
}

// loginInvestor finds or creates the investor for the phone number or email the
// user logged in with, and returns the session fields for them.
func loginInvestor(ctx context.Context, repo *repository.InvestorRepository, contact models.LoginIdentifier) (*models.UserSession, bool, error) {
	var (
		investor *models.InvestorUser
		isNew    bool
		err      error
	)
	switch contact.Type {
	case config.PhoneNumber:
		investor, isNew, err = repo.FindOrCreateByPhone(ctx, contact.Value)
	case config.Email:
		investor, isNew, err = repo.FindOrCreateByEmail(ctx, contact.Value)
	default:
		return nil, false, fmt.Errorf("unsupported contact type %q", contact.Type)
	}
	if err != nil {
		return nil, false, err
	}
	return &models.UserSession{
		ProfileID:   investor.ID.String(),
		PhoneNumber: deref(investor.PhoneNumber),
		Email:       deref(investor.Email),
		FirstName:   deref(investor.FirstName),
		LastName:    deref(investor.LastName),
		KYCStatus:   investor.KYCStatus,
		Status:      investor.Status,
		CreatedAt:   investor.CreatedAt,
	}, isNew, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
