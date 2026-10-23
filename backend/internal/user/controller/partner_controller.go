package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/appctx"
	"backend/internal/user/dto"
	"backend/internal/user/models"
	"backend/internal/user/service"
)

type PartnerController struct {
	partnerService *service.PartnerService
}

func NewPartnerController(partnerService *service.PartnerService) *PartnerController {
	return &PartnerController{partnerService: partnerService}
}

func (ctrl *PartnerController) CreateUser(c *gin.Context) {
	var req dto.CreatePartnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	updated, err := ctrl.partnerService.CompleteSignup(c.Request.Context(), sess, models.PartnerDetailsInput{
		OrgName: req.OrgName,
		Email:   req.Email,
	})
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrInvalidInput):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		case errors.Is(err, apperrors.ErrProfileExists), errors.Is(err, apperrors.ErrEmailInUse):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		}
		return
	}

	c.JSON(http.StatusCreated, dto.ToMeResponse(updated))
}
