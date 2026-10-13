package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/service"
)

// RequireSession authenticates a request for one portal using that portal's
// cookie. The session is read from Redis only (no DB call) and stored in the
// gin context under config.ContextSessionKey.
func RequireSession(userType, cookieName string, sessions *service.SessionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie(cookieName)
		if err != nil || sessionID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": apperrors.ErrUnauthenticated.Error()})
			return
		}

		sess, err := sessions.Get(c.Request.Context(), sessionID)
		if err == apperrors.ErrUnauthenticated {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session expired or invalid"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "session lookup failed"})
			return
		}
		if sess.UserType != userType {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": apperrors.ErrPortalMismatch.Error()})
			return
		}

		c.Set(config.ContextSessionKey, sess)
		c.Next()
	}
}
