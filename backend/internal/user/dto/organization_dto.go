package dto

import (
	"time"

	"backend/internal/user/models"
)

// UpdateOrganizationInput is a partial update: only fields that are present in
// the request (non-nil) are changed. There is no email: an organization's email
// is its partner's verified email.
type UpdateOrganizationInput struct {
	OrgName     *string `json:"org_name"`
	OrgType     *string `json:"org_type"`
	DisplayName *string `json:"display_name"`
	Cin         *string `json:"cin"`
	LLPin       *string `json:"llpin"`
	GSTIn       *string `json:"gstin"`
	Address     *string `json:"address"`
	Website     *string `json:"website"`
}

// OrganizationResponse uses "" for details that haven't been provided yet.
type OrganizationResponse struct {
	ID            string    `json:"id"`
	PartnerUserID string    `json:"partner_user_id"`
	OrgName       string    `json:"org_name"`
	OrgType       string    `json:"org_type"`
	DisplayName   string    `json:"display_name"`
	Email         string    `json:"email"`
	Cin           string    `json:"cin"`
	LLPin         string    `json:"llpin"`
	GSTIn         string    `json:"gstin"`
	Address       string    `json:"address"`
	Website       string    `json:"website"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ToOrganizationResponse expects o.PartnerUser to be loaded (for the email).
func ToOrganizationResponse(o *models.Organization) OrganizationResponse {
	orgType := ""
	if o.OrgType != nil {
		orgType = string(*o.OrgType)
	}
	return OrganizationResponse{
		ID:            o.ID.String(),
		PartnerUserID: o.PartnerUserID.String(),
		OrgName:       valueOrEmpty(o.OrgName),
		OrgType:       orgType,
		DisplayName:   valueOrEmpty(o.DisplayName),
		Email:         valueOrEmpty(o.PartnerUser.Email),
		Cin:           valueOrEmpty(o.Cin),
		LLPin:         valueOrEmpty(o.LLPin),
		GSTIn:         valueOrEmpty(o.GSTIn),
		Address:       valueOrEmpty(o.Address),
		Website:       valueOrEmpty(o.Website),
		CreatedAt:     o.CreatedAt,
		UpdatedAt:     o.UpdatedAt,
	}
}

func valueOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
