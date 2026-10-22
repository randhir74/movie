package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/config"
)

// RequireOnCallToken protects on-call support APIs with a static token sent in
// the X-OnCall-Token header. The token comes from config (oncall.token); if it is
// not configured, every on-call request is refused.
func RequireOnCallToken(token string) gin.HandlerFunc {
	expected := sha256.Sum256([]byte(token))
	return func(c *gin.Context) {
		if token == config.EmptyString {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "on-call access is not configured"})
			return
		}

		// Compare hashes so the check takes the same time whatever the input length.
		got := sha256.Sum256([]byte(c.GetHeader(config.OnCallTokenHeader)))
		if subtle.ConstantTimeCompare(got[:], expected[:]) != 1 {
			log.Printf("[ONCALL] rejected request %s %s from %s", c.Request.Method, c.FullPath(), c.ClientIP())
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or missing on-call token"})
			return
		}

		log.Printf("[ONCALL] %s %s from %s", c.Request.Method, c.Request.URL.Path, c.ClientIP())
		c.Next()
	}
}
