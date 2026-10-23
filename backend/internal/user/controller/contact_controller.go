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

// ContactController lets a signed-in user add the phone number or email their
// account is missing. The portal comes from the session, which the route's
// RequireSession middleware has already checked.
type ContactController struct {
	contactService *service.ContactService
	cfg            config.AuthConfig
}

func NewContactController(contactService *service.ContactService, cfg config.AuthConfig) *ContactController {
	return &ContactController{contactService: contactService, cfg: cfg}
}

// SendCode: POST /{portal}/contacts/otp/send
func (ctrl *ContactController) SendOTPCode(c *gin.Context) {
	var req dto.SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.contactService.SendOTPCode(c.Request.Context(), sess, req.PhoneNumber, req.Email); err != nil {
		if !writeOTPError(c, err) && !writeContactError(c, err) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send otp"})
		}
		return
	}

	c.JSON(http.StatusOK, newSendOTPResponse(ctrl.cfg))
}

// VerifyOTPCode: POST /{portal}/contacts/otp/verify. Responds with the updated /me.
func (ctrl *ContactController) VerifyOTPCode(c *gin.Context) {
	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	updated, err := ctrl.contactService.VerifyOTPCode(c.Request.Context(), sess, req.PhoneNumber, req.Email, req.OTP)
	if err != nil {
		if !writeOTPError(c, err) && !writeContactError(c, err) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add contact"})
		}
		return
	}

	c.JSON(http.StatusOK, dto.ToMeResponse(updated))
}

// writeContactError writes the response for contact conflicts and reports
// whether it did.
func writeContactError(c *gin.Context, err error) bool {
	if errors.Is(err, apperrors.ErrContactInUse) || errors.Is(err, apperrors.ErrContactAlreadySet) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return true
	}
	return false
}
