package dto

import (
	"time"

	"backend/internal/user/models"
)

type CreateOrganizationInput struct {
	OrgName     string `json:"org_name"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Cin         string `json:"cin"`
	LLPin       string `json:"llpin"`
	GSTIn       string `json:"gstin"`
	Address     string `json:"address"`
	Website     string `json:"website"`
}

// UpdateOrganizationInput is a partial update: only fields that are present in
// the request (non-nil) are changed.
type UpdateOrganizationInput struct {
	OrgName     *string `json:"org_name"`
	OrgType     *string `json:"org_type"`
	DisplayName *string `json:"display_name"`
	Email       *string `json:"email"`
	Cin         *string `json:"cin"`
	LLPin       *string `json:"llpin"`
	GSTIn       *string `json:"gstin"`
	Address     *string `json:"address"`
	Website     *string `json:"website"`
}

type OrganizationResponse struct {
	ID               string    `json:"id"`
	RefPartnerUserID string    `json:"ref_partner_user_id"`
	OrgName          string    `json:"org_name"`
	OrgType          string    `json:"org_type"`
	DisplayName      string    `json:"display_name"`
	Email            string    `json:"email"`
	Cin              string    `json:"cin"`
	LLPin            string    `json:"llpin"`
	GSTIn            string    `json:"gstin"`
	Address          string    `json:"address"`
	Website          string    `json:"website"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func ToOrganizationResponse(o *models.Organization) OrganizationResponse {
	return OrganizationResponse{
		ID:               o.ID.String(),
		RefPartnerUserID: o.RefPartnerUserID.String(),
		OrgName:          o.OrgName,
		OrgType:          string(o.OrgType),
		DisplayName:      o.DisplayName,
		Email:            o.Email,
		Cin:              o.Cin,
		LLPin:            o.LLPin,
		GSTIn:            o.GSTIn,
		Address:          o.Address,
		Website:          o.Website,
		CreatedAt:        o.CreatedAt,
		UpdatedAt:        o.UpdatedAt,
	}
}
