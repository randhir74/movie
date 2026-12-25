package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
)

var postErrorStatuses = []struct {
	err    error
	status int
}{
	{apperrors.ErrInvalidInput, http.StatusUnprocessableEntity},
	{apperrors.ErrNoMediaItems, http.StatusBadRequest},
	{apperrors.ErrTooManyMediaItems, http.StatusBadRequest},
	{apperrors.ErrVideoTooLarge, http.StatusRequestEntityTooLarge},
	{apperrors.ErrPhotoTooLarge, http.StatusRequestEntityTooLarge},
	{apperrors.ErrUnsupportedVideo, http.StatusUnsupportedMediaType},
	{apperrors.ErrUnsupportedPhoto, http.StatusUnsupportedMediaType},
	{apperrors.ErrNotPostOwner, http.StatusForbidden},
	{apperrors.ErrPostNotFound, http.StatusNotFound},
	{apperrors.ErrUserNotFound, http.StatusNotFound},
	// Resumable-upload finalize (POST /posts/from-upload) errors.
	{apperrors.ErrUploadIncomplete, http.StatusConflict},
	{apperrors.ErrNotUploadOwner, http.StatusForbidden},
	{apperrors.ErrUploadNotFound, http.StatusNotFound},
}

func writePostError(c *gin.Context, err error, fallbackMessage string) {
	for _, known := range postErrorStatuses {
		if errors.Is(err, known.err) {
			c.JSON(known.status, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": fallbackMessage})
}
