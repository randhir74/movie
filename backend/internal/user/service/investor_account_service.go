package service

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"backend/config"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// InvestorAccountService is the investor portal's PortalAccount: the first OTP login
// creates an empty investor account (name and email are added later).
type InvestorAccountService struct {
	investorRepo *repository.InvestorRepository
}

func NewInvestorAccount(investorRepo *repository.InvestorRepository) *InvestorAccountService {
	return &InvestorAccountService{investorRepo: investorRepo}
}

func (a *InvestorAccountService) LoginAccount(ctx context.Context, tx *gorm.DB, id models.LoginIdentifier) (*models.UserSession, bool, error) {
	return loginInvestor(ctx, a.investorRepo.WithTx(tx), id)
}

// loginInvestor finds or creates the investor for the phone number or email the
// user logged in with, and returns the session fields for them.
func loginInvestor(ctx context.Context, repo *repository.InvestorRepository, id models.LoginIdentifier) (*models.UserSession, bool, error) {
	var (
		investor *models.InvestorUser
		isNew    bool
		err      error
	)
	switch id.Type {
	case config.PhoneNumber:
		investor, isNew, err = repo.FindOrCreateByPhone(ctx, id.Value)
	case config.Email:
		investor, isNew, err = repo.FindOrCreateByEmail(ctx, id.Value)
	default:
		return nil, false, fmt.Errorf("unsupported login identifier type %q", id.Type)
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
