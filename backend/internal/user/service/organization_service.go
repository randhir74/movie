package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/dto"
	"backend/internal/user/models"
	"backend/internal/user/repository"
	"backend/internal/user/utils"
)

type OrganizationService struct {
	orgRepo *repository.OrganizationRepository
}

func NewOrganizationService(orgRepo *repository.OrganizationRepository) *OrganizationService {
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
	}
	return s.orgRepo.CreateOrganization(ctx, &organization)
}

// UpdateOrganization loads the organization, changes only the fields present in
// the input (partial update) and saves it. Required fields can't be blanked, the
// email is normalized, CIN/LLPIN/GSTIN are upper-cased and org_type must be a
// known type.
func (s *OrganizationService) UpdateOrganization(ctx context.Context, organizationID string, input dto.UpdateOrganizationInput) (*models.Organization, error) {
	if _, err := uuid.Parse(organizationID); err != nil {
		return nil, fmt.Errorf("%w: invalid organization id", apperrors.ErrInvalidInput)
	}
	org, err := s.orgRepo.GetByID(ctx, organizationID)
	if err != nil {
		return nil, err
	}

	if input.OrgName != nil {
		if org.OrgName, err = requiredValue("org_name", *input.OrgName); err != nil {
			return nil, err
		}
	}
	if input.DisplayName != nil {
		if org.DisplayName, err = requiredValue("display_name", *input.DisplayName); err != nil {
			return nil, err
		}
	}
	if input.Address != nil {
		if org.Address, err = requiredValue("address", *input.Address); err != nil {
			return nil, err
		}
	}
	if input.Cin != nil {
		if org.Cin, err = requiredValue("cin", strings.ToUpper(*input.Cin)); err != nil {
			return nil, err
		}
	}
	if input.LLPin != nil {
		if org.LLPin, err = requiredValue("llpin", strings.ToUpper(*input.LLPin)); err != nil {
			return nil, err
		}
	}
	if input.GSTIn != nil {
		if org.GSTIn, err = requiredValue("gstin", strings.ToUpper(*input.GSTIn)); err != nil {
			return nil, err
		}
	}
	if input.Email != nil {
		if org.Email, err = utils.NormalizeEmail(*input.Email); err != nil {
			return nil, err
		}
	}
	if input.Website != nil {
		org.Website = strings.TrimSpace(*input.Website) // can be cleared
	}
	if input.OrgType != nil {
		orgType := models.OrganizationType(strings.ToUpper(strings.TrimSpace(*input.OrgType)))
		if !slices.Contains(models.OrganizationTypes, orgType) {
			return nil, fmt.Errorf("%w: unknown org_type %q", apperrors.ErrInvalidInput, *input.OrgType)
		}
		org.OrgType = orgType
	}

	if err := s.orgRepo.UpdateOrganization(ctx, org); err != nil {
		return nil, err
	}
	return org, nil
}

// requiredValue trims v and rejects it if empty.
func requiredValue(field, v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == config.EmptyString {
		return config.EmptyString, fmt.Errorf("%w: %s cannot be empty", apperrors.ErrInvalidInput, field)
	}
	return v, nil
}
