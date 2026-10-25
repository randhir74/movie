package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/appctx"
	"backend/internal/user/dto"
	"backend/internal/user/service"
)

type OrganizationController struct {
	organizationService *service.OrganizationService
}

func NewOrganizationController(organizationService *service.OrganizationService) *OrganizationController {
	return &OrganizationController{organizationService: organizationService}
}

// UpdateOrganization lets an on-call user change an organization's details.
// Only the fields sent in the body are updated. Route: PATCH /oncall/organization/:id
func (controller *OrganizationController) UpdateOrganization(c *gin.Context) {
	var req dto.UpdateOrganizationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	organization, err := controller.organizationService.UpdateOrganization(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeOrganizationError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ToOrganizationResponse(organization))
}

// GetPartnerOrganization returns the signed-in partner's organization.
// Route: GET /partner/organization
func (controller *OrganizationController) GetPartnerOrganization(c *gin.Context) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}

	organization, err := controller.organizationService.GetPartnerOrganization(c.Request.Context(), sess.ProfileID)
	if err != nil {
		writeOrganizationError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ToOrganizationResponse(organization))
}

// UpdatePartnerOrganization lets the signed-in partner fill in their own
// organization's details. Only the fields sent are updated.
// Route: PATCH /partner/organization
func (controller *OrganizationController) UpdatePartnerOrganization(c *gin.Context) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	var req dto.UpdateOrganizationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	organization, err := controller.organizationService.UpdatePartnerOrganization(c.Request.Context(), sess.ProfileID, req)
	if err != nil {
		writeOrganizationError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ToOrganizationResponse(organization))
}

// writeOrganizationError maps organization errors to responses. A duplicate
// value names the field ("field": "cin") so a form can show it on that input.
func writeOrganizationError(c *gin.Context, err error) {
	var duplicate *apperrors.DuplicateValueError
	switch {
	case errors.As(err, &duplicate):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "field": duplicate.Field})
	case errors.Is(err, apperrors.ErrDuplicateValue):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrInvalidInput):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrOrganizationNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process organization"})
	}
}
