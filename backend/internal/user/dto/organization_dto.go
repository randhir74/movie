package dto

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
