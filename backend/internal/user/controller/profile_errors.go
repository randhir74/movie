package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/appctx"
	"backend/internal/user/models"
)

// profileErrorStatuses maps the errors of the user and creator endpoints to
// their HTTP status. The error's own message is sent to the client.
var profileErrorStatuses = []struct {
	err    error
	status int
}{
	{apperrors.ErrInvalidInput, http.StatusUnprocessableEntity},
	{apperrors.ErrLinkLimitReached, http.StatusUnprocessableEntity},
	{apperrors.ErrLastLinkRequired, http.StatusUnprocessableEntity},
	{apperrors.ErrUsernameTaken, http.StatusConflict},
	{apperrors.ErrProfileIncomplete, http.StatusConflict},
	{apperrors.ErrCreatorExists, http.StatusConflict},
	{apperrors.ErrCreatorNotEditable, http.StatusConflict},
	{apperrors.ErrUserNotFound, http.StatusNotFound},
	{apperrors.ErrCreatorNotFound, http.StatusNotFound},
	{apperrors.ErrLinkNotFound, http.StatusNotFound},
	{apperrors.ErrPhotoTooLarge, http.StatusRequestEntityTooLarge},
	{apperrors.ErrUnsupportedPhoto, http.StatusUnsupportedMediaType},
}

// writeProfileError writes err as a JSON error with its status; unknown errors
// become a 500 with fallbackMessage, so internal details never leak.
func writeProfileError(c *gin.Context, err error, fallbackMessage string) {
	for _, known := range profileErrorStatuses {
		if errors.Is(err, known.err) {
			c.JSON(known.status, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": fallbackMessage})
}

// bindJSONWithSession reads the request body into request and returns the
// signed-in session, writing the error response itself when either fails.
func bindJSONWithSession(c *gin.Context, request any) (*models.UserSession, bool) {
	if err := c.ShouldBindJSON(request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return nil, false
	}
	return sessionFrom(c)
}

// sessionFrom returns the signed-in session set by RequireSession.
func sessionFrom(c *gin.Context) (*models.UserSession, bool) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return nil, false
	}
	return sess, true
}
