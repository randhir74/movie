package service

import (
	"context"

	"gorm.io/gorm"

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

func (a *InvestorAccountService) LoginAccount(ctx context.Context, tx *gorm.DB, user *models.User) (*models.UserSession, bool, error) {
	investor, isNew, err := a.investorRepo.WithTx(tx).FindOrCreateByUserID(ctx, user.ID.String())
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

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
