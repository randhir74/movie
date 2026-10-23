package appctx

import (
	"errors"

	"github.com/gin-gonic/gin"

	"backend/config"
	"backend/internal/user/models"
)

var ErrMissingSession = errors.New("session not found in context")

// GetSession returns the authenticated session set by RequireSession middleware.
func GetSession(c *gin.Context) (*models.UserSession, error) {
	val, exists := c.Get(config.ContextSessionKey)
	if !exists {
		return nil, ErrMissingSession
	}
	sess, ok := val.(*models.UserSession)
	if !ok {
		return nil, ErrMissingSession
	}
	return sess, nil
}

// GetProfileID returns the portal-specific user ID (investor_users.id or partner_users.id).
func GetProfileID(c *gin.Context) (string, error) {
	sess, err := GetSession(c)
	if err != nil {
		return "", err
	}
	return sess.ProfileID, nil
}

// GetUserType returns the portal type (config.Investor or config.Partner).
func GetUserType(c *gin.Context) (string, error) {
	sess, err := GetSession(c)
	if err != nil {
		return "", err
	}
	return sess.UserType, nil
}
