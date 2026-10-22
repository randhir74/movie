package dto

type CreatePartnerRequest struct {
	OrgName string `json:"org_name"`
	Email   string `json:"email"`
}
