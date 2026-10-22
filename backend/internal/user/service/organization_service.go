package service

import (
	"backend/internal/user/dto"
	"backend/internal/user/models"
	"backend/internal/user/repository"
	"context"
)

type OrganizationService struct {
	orgRepo repository.OrganizationRepository
}

func NewOrganizationService(orgRepo repository.OrganizationRepository) *OrganizationService {
	return &OrganizationService{orgRepo: orgRepo}
}

func (s *OrganizationService) GetOrganizationByPartnerID(ctx context.Context, partnerID string) (*models.Organization, error) {
	organization, err := s.orgRepo.GetByPartnerID(ctx, partnerID)
	if err != nil {
		return nil, err
	}
	return organization, nil
}

func (s *OrganizationService) CreateOrganization(ctx context.Context, createOrganizationInput dto.CreateOrganizationInput) error {
	organization := models.Organization{
		OrgName:     createOrganizationInput.OrgName,
		DisplayName: createOrganizationInput.DisplayName,
		Email:       createOrganizationInput.Email,
		Address:     createOrganizationInput.Address,
		Website:     createOrganizationInput.Website,
		Cin:         createOrganizationInput.Cin,
		LLPin:       createOrganizationInput.LLPin,
		GSTIn:       createOrganizationInput.GSTIn,
		Status:      models.OrganizationStatusPending,
	}
	return s.orgRepo.Create(ctx, &organization)
}
