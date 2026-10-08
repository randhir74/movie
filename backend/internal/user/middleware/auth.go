package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"

	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/repository"
)

const (
	SessionCookieName = "session_id"
	ContextUserIDKey  = "userID"
	ContextUserKey    = "user"
)

func RequireAuth(rc *redisclient.Client, userRepo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie(SessionCookieName)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing session"})
			return
		}

		redisKey := "session:" + sessionID
		userIDStr, err := rc.Get(c.Request.Context(), redisKey)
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

		c.Set(ContextUserIDKey, user.ID)
		c.Set(ContextUserKey, user)
		c.Next()
	}
}
