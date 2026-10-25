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

type AuthController struct {
	authService *service.AuthService
	cfg         config.AuthConfig
}

func NewAuthController(authService *service.AuthService, cfg config.AuthConfig) *AuthController {
	return &AuthController{authService: authService, cfg: cfg}
}

// Per-portal handlers: each passes its portal and session cookie to the shared flow.

func (ctrl *AuthController) SendInvestorOTP(c *gin.Context) {
	ctrl.sendOTP(c, config.Investor)
}

func (ctrl *AuthController) SendPartnerOTP(c *gin.Context) {
	ctrl.sendOTP(c, config.Partner)
}

func (ctrl *AuthController) VerifyInvestorOTP(c *gin.Context) {
	ctrl.verifyOTP(c, config.Investor, config.InvestorSessionCookie)
}

func (ctrl *AuthController) VerifyPartnerOTP(c *gin.Context) {
	ctrl.verifyOTP(c, config.Partner, config.PartnerSessionCookie)
}

func (ctrl *AuthController) InvestorLogout(c *gin.Context) {
	ctrl.logout(c, config.InvestorSessionCookie)
}

func (ctrl *AuthController) PartnerLogout(c *gin.Context) {
	ctrl.logout(c, config.PartnerSessionCookie)
}

// GetMe serves /investor/me and /partner/me from the session in Redis.
func (ctrl *AuthController) GetMe(c *gin.Context) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.ToMeResponse(sess))
}

func (ctrl *AuthController) sendOTP(c *gin.Context, userType string) {
	var req dto.SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := ctrl.authService.SendOTP(c.Request.Context(), userType, req.PhoneNumber, req.Email); err != nil {
		if !writeOTPError(c, err) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send otp"})
		}
		return
	}

	c.JSON(http.StatusOK, newSendOTPResponse(ctrl.cfg))
}

func (ctrl *AuthController) verifyOTP(c *gin.Context, userType, cookieName string) {
	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	res, err := ctrl.authService.VerifyOTP(c.Request.Context(), userType, req.PhoneNumber, req.Email, req.OTP)
	if err != nil {
		switch {
		case writeOTPError(c, err):
		case errors.Is(err, apperrors.ErrAccountInactive):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to verify otp"})
		}
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cookieName, res.SessionID, int(ctrl.cfg.SessionTTL().Seconds()), config.CookiePath, config.EmptyString, ctrl.cfg.SecureCookies, true)
	c.JSON(http.StatusOK, dto.VerifyOTPResponse{IsNewUser: res.IsNewUser})
}

func (ctrl *AuthController) logout(c *gin.Context, cookieName string) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = ctrl.authService.Logout(c.Request.Context(), sess)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cookieName, config.EmptyString, -1, config.CookiePath, config.EmptyString, ctrl.cfg.SecureCookies, true)
	c.JSON(http.StatusOK, gin.H{"message": "signed out"})
}

// newSendOTPResponse tells the client how long the code lives and when it may
// ask for another one.
func newSendOTPResponse(cfg config.AuthConfig) dto.SendOTPResponse {
	return dto.SendOTPResponse{
		Message:   "otp sent successfully",
		ExpiresIn: cfg.OTPTTLSeconds,
		ResendIn:  cfg.OTPResendCooldownSeconds,
	}
}
