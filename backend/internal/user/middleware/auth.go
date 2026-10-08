package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"

	"backend/config"
	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/repository"
)

func RequireAuth(rc *redisclient.Client, userRepo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie(config.SessionCookieName)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing session"})
			return
		}

		userIDStr, err := rc.Get(c.Request.Context(), config.SessionKeyPrefix+sessionID)
		if err == goredis.Nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session expired or invalid"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "session lookup failed"})
			return
		}

		user, err := userRepo.FindByID(c.Request.Context(), userIDStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			return
		}

		c.Set(config.ContextUserIDKey, user.ID)
		c.Set(config.ContextUserKey, user)
		c.Next()
	}
}
