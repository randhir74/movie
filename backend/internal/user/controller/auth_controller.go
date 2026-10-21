package controller

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"backend/internal/user/service"
)

type AuthController struct {
	authService *service.AuthService
	cfg         config.AuthConfig
}

func NewAuthController(authService *service.AuthService, cfg config.AuthConfig) *AuthController {
	return &AuthController{authService: authService, cfg: cfg}
}

// Investor portal handlers. Partner handlers will be the same one-liners with
// config.Partner and config.PartnerSessionCookie.

func (ctrl *AuthController) SendInvestorOTP(c *gin.Context) {
	ctrl.sendOTP(c, config.Investor)
}

func (ctrl *AuthController) VerifyInvestorOTP(c *gin.Context) {
	ctrl.verifyOTP(c, config.Investor, config.InvestorSessionCookie)
}

func (ctrl *AuthController) InvestorLogout(c *gin.Context) {
	ctrl.logout(c, config.InvestorSessionCookie)
}

// GetMe serves /investor/me (and later /partner/me) from the session in Redis.
func (ctrl *AuthController) GetMe(c *gin.Context) {
	sess := c.MustGet(config.ContextSessionKey).(*models.UserSession)
	c.JSON(http.StatusOK, toMeResponse(sess))
}

func (ctrl *AuthController) sendOTP(c *gin.Context, userType string) {
	var req SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := ctrl.authService.SendOTP(c.Request.Context(), userType, req.PhoneNumber); err != nil {
		var cooldownErr *apperrors.OTPCooldownError
		switch {
		case errors.Is(err, apperrors.ErrInvalidInput):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		case errors.As(err, &cooldownErr):
			resendIn := secondsRoundedUp(cooldownErr.RetryAfter)
			c.Header("Retry-After", strconv.Itoa(resendIn))
			c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error(), "resend_in": resendIn})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send otp"})
		}
		return
	}

	c.JSON(http.StatusOK, SendOTPResponse{
		Message:   "otp sent successfully",
		ExpiresIn: ctrl.cfg.OTPTTLSeconds,
		ResendIn:  ctrl.cfg.OTPResendCooldownSeconds,
	})
}

func (ctrl *AuthController) verifyOTP(c *gin.Context, userType, cookieName string) {
	var req VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	res, err := ctrl.authService.VerifyOTP(c.Request.Context(), userType, req.PhoneNumber, req.OTP)
	if err != nil {
		var invalidOTPErr *apperrors.InvalidOTPError
		switch {
		case errors.As(err, &invalidOTPErr):
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error(), "attempts_remaining": invalidOTPErr.AttemptsRemaining})
		case errors.Is(err, apperrors.ErrInvalidOTP), errors.Is(err, apperrors.ErrOTPExpired):
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		case errors.Is(err, apperrors.ErrAccountInactive):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, apperrors.ErrInvalidInput):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to verify otp"})
		}
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cookieName, res.SessionID, int(ctrl.cfg.SessionTTL().Seconds()), config.CookiePath, config.EmptyString, ctrl.cfg.SecureCookies, true)
	c.JSON(http.StatusOK, VerifyOTPResponse{IsNewUser: res.IsNewUser})
}

func (ctrl *AuthController) logout(c *gin.Context, cookieName string) {
	sess := c.MustGet(config.ContextSessionKey).(*models.UserSession)
	_ = ctrl.authService.Logout(c.Request.Context(), sess)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cookieName, config.EmptyString, -1, config.CookiePath, config.EmptyString, ctrl.cfg.SecureCookies, true)
	c.JSON(http.StatusOK, gin.H{"message": "signed out"})
}

// secondsRoundedUp converts a wait time to whole seconds, never reporting 0 for a
// wait that hasn't finished.
func secondsRoundedUp(d time.Duration) int {
	return int(math.Ceil(d.Seconds()))
}
