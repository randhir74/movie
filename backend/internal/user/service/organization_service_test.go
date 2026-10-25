package service

import (
	"errors"
	"testing"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/dto"
	"backend/internal/user/models"
)

func ptr(s string) *string { return &s }

func TestApplyOrganizationUpdate(t *testing.T) {
	t.Run("normalizes and keeps fields that are not sent", func(t *testing.T) {
		organization := &models.Organization{Address: ptr("Mumbai")}
		err := applyOrganizationUpdate(organization, dto.UpdateOrganizationInput{
			OrgName: ptr("  Lantern Pictures "),
			Cin:     ptr("u12345mh2020ptc000001"),
			LLPin:   ptr("aab-1234"),
			GSTIn:   ptr(" 27abcde1234f1z5 "),
			OrgType: ptr("private_limited"),
			Website: ptr(" "),
		})
		if err != nil {
			t.Fatal(err)
		}
		if *organization.OrgName != "Lantern Pictures" || *organization.Cin != "U12345MH2020PTC000001" {
			t.Errorf("name %q cin %q, want trimmed name and upper-case CIN", *organization.OrgName, *organization.Cin)
		}
		if *organization.LLPin != "AAB-1234" || *organization.GSTIn != "27ABCDE1234F1Z5" {
			t.Errorf("llpin %q gstin %q, want trimmed upper-case values", *organization.LLPin, *organization.GSTIn)
		}
		if *organization.OrgType != models.OrganizationTypePVTLTD {
			t.Errorf("org type = %q", *organization.OrgType)
		}
		if *organization.Address != "Mumbai" || organization.Website != nil {
			t.Errorf("address %v website %v, want address kept and website cleared", organization.Address, organization.Website)
		}
	})

	for name, input := range map[string]dto.UpdateOrganizationInput{
		"blank required field": {DisplayName: ptr("  ")},
		"unknown org type":     {OrgType: ptr("TRUST")},
		"malformed cin":        {Cin: ptr("U12345")},
		"malformed llpin":      {LLPin: ptr("AB-12345")},
		"malformed gstin":      {GSTIn: ptr("27ABCDE1234F1X5")},
	} {
		t.Run(name, func(t *testing.T) {
			if err := applyOrganizationUpdate(&models.Organization{}, input); !errors.Is(err, apperrors.ErrInvalidInput) {
				t.Errorf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}
