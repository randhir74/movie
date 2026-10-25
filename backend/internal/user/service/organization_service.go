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
)

type OrganizationService struct {
	organizations organizationStore
}

func NewOrganizationService(organizations organizationStore) *OrganizationService {
	return &OrganizationService{organizations: organizations}
}

// UpdateOrganization loads the organization, changes only the fields present in
// the input (partial update) and saves it. Fields that are sent can't be blanked
// (except website), CIN/LLPIN/GSTIN are upper-cased and org_type must be a known
// type. The organization's email is its partner's verified email and can't be
// changed here.
func (s *OrganizationService) UpdateOrganization(ctx context.Context, organizationID string, input dto.UpdateOrganizationInput) (*models.Organization, error) {
	if _, err := uuid.Parse(organizationID); err != nil {
		return nil, fmt.Errorf("%w: invalid organization id", apperrors.ErrInvalidInput)
	}
	organization, err := s.organizations.GetByID(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	if err := applyOrganizationUpdate(organization, input); err != nil {
		return nil, err
	}
	if err := s.organizations.UpdateOrganization(ctx, organization); err != nil {
		return nil, err
	}
	return organization, nil
}

// applyOrganizationUpdate copies the fields present in input onto organization,
// validating and normalizing each one.
func applyOrganizationUpdate(organization *models.Organization, input dto.UpdateOrganizationInput) error {
	requiredFields := []struct {
		name   string
		value  *string
		target **string
		upper  bool
	}{
		{"org_name", input.OrgName, &organization.OrgName, false},
		{"display_name", input.DisplayName, &organization.DisplayName, false},
		{"address", input.Address, &organization.Address, false},
		{"cin", input.Cin, &organization.Cin, true},
		{"llpin", input.LLPin, &organization.LLPin, true},
		{"gstin", input.GSTIn, &organization.GSTIn, true},
	}
	for _, field := range requiredFields {
		if field.value == nil {
			continue
		}
		value := *field.value
		if field.upper {
			value = strings.ToUpper(value)
		}
		normalized, err := requiredValue(field.name, value)
		if err != nil {
			return err
		}
		*field.target = normalized
	}

	if input.Website != nil {
		organization.Website = optionalValue(*input.Website) // can be cleared
	}
	if input.OrgType != nil {
		orgType := models.OrganizationType(strings.ToUpper(strings.TrimSpace(*input.OrgType)))
		if !slices.Contains(models.OrganizationTypes, orgType) {
			return fmt.Errorf("%w: unknown org_type %q", apperrors.ErrInvalidInput, *input.OrgType)
		}
		organization.OrgType = &orgType
	}
	return nil
}

// requiredValue trims v and rejects it if empty.
func requiredValue(field, v string) (*string, error) {
	v = strings.TrimSpace(v)
	if v == config.EmptyString {
		return nil, fmt.Errorf("%w: %s cannot be empty", apperrors.ErrInvalidInput, field)
	}
	return &v, nil
}

// optionalValue trims v; an empty value clears the field.
func optionalValue(v string) *string {
	v = strings.TrimSpace(v)
	if v == config.EmptyString {
		return nil
	}
	return &v
}
