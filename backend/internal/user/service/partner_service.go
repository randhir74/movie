package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// PartnerService manages the partner's own details.
type PartnerService struct {
	partnerRepo    *repository.PartnerRepository
	sessionService *SessionService
}

func NewPartnerService(partnerRepo *repository.PartnerRepository, sessionService *SessionService) *PartnerService {
	return &PartnerService{
		partnerRepo:    partnerRepo,
		sessionService: sessionService,
	}
}

func (s *PartnerService) CompleteSignup(ctx context.Context, userSession *models.UserSession, input models.PartnerDetailsInput) (*models.UserSession, error) {
	orgName := strings.TrimSpace(input.OrgName)
	if orgName == "" {
		return nil, fmt.Errorf("%w: org name is required", apperrors.ErrInvalidInput)
	}

	if raw := strings.TrimSpace(input.Email); raw != "" {
		normalized := strings.ToLower(raw)
		if addr, err := mail.ParseAddress(normalized); err != nil || addr.Address != normalized {
			return nil, fmt.Errorf("%w: invalid email", apperrors.ErrInvalidInput)
		}
		input.Email = normalized
	}

	if err := s.partnerRepo.SetDetails(ctx, userSession.ProfileID, input); err != nil {
		return nil, err
	}

	return userSession, nil
}
