package service

import (
	"context"

	"gorm.io/gorm"

	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// InvestorAccount is the investor portal's PortalAccount: the first OTP login
// creates an empty investor account (name and email are added later).
type InvestorAccount struct {
	investorRepo *repository.InvestorRepository
}

func NewInvestorAccount(investorRepo *repository.InvestorRepository) *InvestorAccount {
	return &InvestorAccount{investorRepo: investorRepo}
}

func (a *InvestorAccount) LoginAccount(ctx context.Context, tx *gorm.DB, user *models.User) (*models.UserSession, bool, error) {
	investor, isNew, err := a.investorRepo.WithTx(tx).FindOrCreateByUserID(ctx, user.ID)
	if err != nil {
		return nil, false, err
	}
	return &models.UserSession{
		UserID:    user.ID,
		ProfileID: investor.ID,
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
