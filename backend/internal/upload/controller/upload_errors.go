package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
)

// uploadErrorStatuses maps each known upload error to its HTTP status. On this
// tus path an over-length or otherwise invalid chunk is a 400 (the tus protocol
// uses 4xx for client offset/length mistakes), unlike the post path's 422.
var uploadErrorStatuses = []struct {
	err    error
	status int
}{
	{apperrors.ErrInvalidInput, http.StatusBadRequest},
	{apperrors.ErrVideoTooLarge, http.StatusRequestEntityTooLarge},
	{apperrors.ErrPhotoTooLarge, http.StatusRequestEntityTooLarge},
	{apperrors.ErrOffsetConflict, http.StatusConflict},
	{apperrors.ErrUploadNotActive, http.StatusConflict},
	{apperrors.ErrUploadIncomplete, http.StatusConflict},
	{apperrors.ErrTooManyUploads, http.StatusTooManyRequests},
	{apperrors.ErrNotUploadOwner, http.StatusForbidden},
	{apperrors.ErrUploadNotFound, http.StatusNotFound},
	{apperrors.ErrUserNotFound, http.StatusNotFound},
}

func writeUploadError(c *gin.Context, err error, fallbackMessage string) {
	for _, known := range uploadErrorStatuses {
		if errors.Is(err, known.err) {
			c.JSON(known.status, gin.H{"error": known.err.Error()})
			return
		}
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": fallbackMessage})
}
