package controller

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
)

// writeOTPError writes the response for errors shared by every send/verify-code
// endpoint (login and adding a contact) and reports whether it did. Callers
// handle their own errors when it returns false.
func writeOTPError(c *gin.Context, err error) bool {
	var cooldownErr *apperrors.OTPCooldownError
	var invalidOTPErr *apperrors.InvalidOTPError
	switch {
	case errors.As(err, &cooldownErr):
		resendIn := secondsRoundedUp(cooldownErr.RetryAfter)
		c.Header("Retry-After", strconv.Itoa(resendIn))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error(), "resend_in": resendIn})
	case errors.As(err, &invalidOTPErr):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error(), "attempts_remaining": invalidOTPErr.AttemptsRemaining})
	case errors.Is(err, apperrors.ErrInvalidOTP), errors.Is(err, apperrors.ErrOTPExpired):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrInvalidInput):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		return false
	}
	return true
}

// secondsRoundedUp converts a wait time to whole seconds, never reporting 0 for a
// wait that hasn't finished.
func secondsRoundedUp(d time.Duration) int {
	return int(math.Ceil(d.Seconds()))
}
