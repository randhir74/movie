// Package controller exposes the resumable-upload tus core endpoints: POST to
// create a session, HEAD to read the resume offset, PATCH to append a chunk, and
// OPTIONS to advertise server capabilities.
package controller

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/upload/dto"
	"backend/internal/upload/service"
	"backend/internal/user/appctx"
)

type UploadController struct {
	uploads *service.UploadService
}

func NewUploadController(uploads *service.UploadService) *UploadController {
	return &UploadController{uploads: uploads}
}

// Create: POST /uploads. Declares the total size via the Upload-Length header and
// opens a session at offset 0. Responds with the resume URL in Location and the
// offset in Upload-Offset (tus), plus a JSON body for plain clients.
func (ctrl *UploadController) Create(c *gin.Context) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	setResumableHeader(c)

	totalBytes, ok := parsePositiveInt(c.GetHeader(config.TusHeaderUploadLength))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": config.TusHeaderUploadLength + " header is required and must be a positive integer"})
		return
	}
	mediaType, contentType, filename := parseUploadMetadata(c.GetHeader(config.TusHeaderMetadata))

	session, err := ctrl.uploads.CreateUpload(c.Request.Context(), sess.UserID, mediaType, totalBytes, contentType, filename)
	if err != nil {
		writeUploadError(c, err, "failed to create upload")
		return
	}

	uploadURL := config.APIPrefix + "/uploads/" + session.ID.String()
	c.Header("Location", uploadURL)
	c.Header(config.TusHeaderUploadOffset, "0")
	c.JSON(http.StatusCreated, dto.CreateUploadResponse{
		ID:         session.ID.String(),
		UploadURL:  uploadURL,
		Offset:     0,
		TotalBytes: totalBytes,
	})
}

// Head: HEAD /uploads/:id. Returns the current offset so the client can resume.
func (ctrl *UploadController) Head(c *gin.Context) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	setResumableHeader(c)

	offset, total, err := ctrl.uploads.GetOffset(c.Request.Context(), sess.UserID, c.Param("id"))
	if err != nil {
		writeUploadError(c, err, "failed to read upload")
		return
	}
	c.Header(config.TusHeaderUploadOffset, strconv.FormatInt(offset, 10))
	c.Header(config.TusHeaderUploadLength, strconv.FormatInt(total, 10))
	c.Header("Cache-Control", "no-store")
	c.Status(http.StatusOK)
}

// Patch: PATCH /uploads/:id. Appends the request body at Upload-Offset and
// returns the new offset.
func (ctrl *UploadController) Patch(c *gin.Context) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	setResumableHeader(c)

	if c.ContentType() != config.TusContentType {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Content-Type must be " + config.TusContentType})
		return
	}
	atOffset, err := strconv.ParseInt(c.GetHeader(config.TusHeaderUploadOffset), 10, 64)
	if err != nil || atOffset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": config.TusHeaderUploadOffset + " header is required and must be a non-negative integer"})
		return
	}

	newOffset, err := ctrl.uploads.AppendChunk(c.Request.Context(), sess.UserID, c.Param("id"), atOffset, c.Request.Body, c.Request.ContentLength)
	if err != nil {
		// On an offset conflict the service reports the true current offset; echo it
		// so the client can re-HEAD and continue from the right place.
		if errors.Is(err, apperrors.ErrOffsetConflict) {
			c.Header(config.TusHeaderUploadOffset, strconv.FormatInt(newOffset, 10))
		}
		writeUploadError(c, err, "failed to append chunk")
		return
	}
	c.Header(config.TusHeaderUploadOffset, strconv.FormatInt(newOffset, 10))
	c.Status(http.StatusNoContent)
}

// Options: OPTIONS /uploads. Advertises the tus version, extensions and max size.
func (ctrl *UploadController) Options(c *gin.Context) {
	c.Header(config.TusHeaderResumable, config.TusResumableVersion)
	c.Header(config.TusHeaderVersion, config.TusResumableVersion)
	c.Header(config.TusHeaderExtension, config.TusExtensions)
	c.Header(config.TusHeaderMaxSize, strconv.FormatInt(ctrl.uploads.MaxBytes(), 10))
	c.Status(http.StatusNoContent)
}

func setResumableHeader(c *gin.Context) {
	c.Header(config.TusHeaderResumable, config.TusResumableVersion)
}

// parsePositiveInt parses a positive base-10 integer header value.
func parsePositiveInt(value string) (int64, bool) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return 0, false
	}
	return parsed, true
}

// parseUploadMetadata reads the tus Upload-Metadata header — comma-separated
// "key base64value" pairs — and returns the media type (VIDEO unless the
// "mediatype" value is "photo"), plus the filetype and filename if present.
func parseUploadMetadata(header string) (mediaType string, contentType, filename *string) {
	mediaType = config.MediaTypeVideo
	if strings.TrimSpace(header) == "" {
		return mediaType, nil, nil
	}
	for _, pair := range strings.Split(header, ",") {
		fields := strings.Fields(strings.TrimSpace(pair))
		if len(fields) != 2 {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(fields[1])
		if err != nil {
			continue
		}
		value := string(decoded)
		switch fields[0] {
		case "filename":
			filename = &value
		case "filetype":
			contentType = &value
		case "mediatype":
			if strings.EqualFold(value, "photo") {
				mediaType = config.MediaTypePhoto
			}
		}
	}
	return mediaType, contentType, filename
}
