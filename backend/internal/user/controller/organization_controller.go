package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/config"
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
		switch {
		case errors.Is(err, apperrors.ErrInvalidInput):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		case errors.Is(err, apperrors.ErrOrganizationNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, apperrors.ErrDuplicateValue):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update organization"})
		}
		return
	}

	c.JSON(http.StatusOK, dto.ToOrganizationResponse(organization))
}

func (controller *OrganizationController) CreateOrganization(c *gin.Context, createOrganizationInput dto.CreateOrganizationInput) {
	session, err := appctx.GetSession(c)
	userType := session.UserType
	if userType != config.Partner {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	partnerID := session.ProfileID
	organization, err := controller.organizationService.CreateOrganization(c.Request.Context(), partnerID, createOrganizationInput)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrOrganizationNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get organization"})
		}
		return
	}

	c.JSON(http.StatusOK, dto.ToOrganizationResponse(organization))
}
