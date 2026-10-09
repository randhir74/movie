package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"backend/internal/user/service"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func toUserResponse(u *models.User) UserResponse {
	return UserResponse{ID: u.ID, FirstName: u.FirstName, LastName: u.LastName, Email: u.Email, CreatedAt: u.CreatedAt}
}

func (ctrl *AuthController) Signup(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	user, err := ctrl.authService.Signup(c.Request.Context(), req.SignupSessionID, req.FirstName, req.LastName, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrSignupSessionNotFound):
			c.JSON(http.StatusUnauthorized, gin.H{"error": apperrors.ErrSignupSessionNotFound.Error()})
		case errors.Is(err, apperrors.ErrContactInUse):
			c.JSON(http.StatusConflict, gin.H{"error": apperrors.ErrContactInUse.Error()})
		case errors.Is(err, apperrors.ErrInvalidInput):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": toUserResponse(user)})
}

func (ctrl *AuthController) Signin(c *gin.Context) {
	var req SigninRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	sessionID, user, err := ctrl.authService.Signin(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": apperrors.ErrInvalidCredentials.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sign in"})
		}
		return
	}

	c.SetCookie(config.SessionCookieName, sessionID, ctrl.authService.SessionTTLSeconds(), "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"user": toUserResponse(user)})
}

func (ctrl *AuthController) Signout(c *gin.Context) {
	sessionID, err := c.Cookie(config.SessionCookieName)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "signed out"})
		return
	}

	_ = ctrl.authService.Signout(c.Request.Context(), sessionID)
	c.SetCookie(config.SessionCookieName, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "signed out"})
}

func (ctrl *AuthController) GetMe(c *gin.Context) {
	user, exists := c.Get(config.ContextUserKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": toUserResponse(user.(*models.User))})
}

func (ctrl *AuthController) SendOTP(c *gin.Context) {
	var req SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := ctrl.authService.SendOTP(c.Request.Context(), req.Email, req.PhoneNumber); err != nil {
		if errors.Is(err, apperrors.ErrInvalidInput) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send otp"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "otp sent successfully"})
}

func (ctrl *AuthController) VerifyOTP(c *gin.Context) {
	var req VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	signupSessionID, err := ctrl.authService.VerifyOTP(c.Request.Context(), req.Email, req.PhoneNumber, req.OTP)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrInvalidOTP):
			c.JSON(http.StatusUnauthorized, gin.H{"error": apperrors.ErrInvalidOTP.Error()})
		case errors.Is(err, apperrors.ErrInvalidInput):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to verify otp"})
		}
		return
	}

	c.JSON(http.StatusOK, VerifyOTPResponse{SignupSessionID: signupSessionID})
}
