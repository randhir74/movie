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

type InvestorController struct {
	investorService *service.InvestorService
}

func NewInvestorController(investorService *service.InvestorService) *InvestorController {
	return &InvestorController{investorService: investorService}
}

// CreateUser completes the investor's signup after OTP login by setting their
// name (and optionally email). It can be called only once.
func (ctrl *InvestorController) CreateUser(c *gin.Context) {
	var req dto.CreateInvestorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	updated, err := ctrl.investorService.CompleteSignup(c.Request.Context(), sess, models.InvestorDetailsInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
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
