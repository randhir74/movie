package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/dto"
	"backend/internal/user/service"
)

// UserController serves the signed-in user's own profile.
type UserController struct {
	userService *service.UserService
}

func NewUserController(userService *service.UserService) *UserController {
	return &UserController{userService: userService}
}

// GetProfile: GET /users/me/profile
func (ctrl *UserController) GetProfile(c *gin.Context) {
	sess, ok := sessionFrom(c)
	if !ok {
		return
	}
	profile, err := ctrl.userService.GetProfile(c.Request.Context(), sess)
	if err != nil {
		writeProfileError(c, err, "failed to load profile")
		return
	}
	c.JSON(http.StatusOK, dto.ToProfileResponse(profile))
}

// UpdateUser: PUT /users/me. Step 1 of profile setup and edit profile; responds
// with the updated /me.
func (ctrl *UserController) UpdateUser(c *gin.Context) {
	var request dto.UpdateUserRequest
	sess, ok := bindJSONWithSession(c, &request)
	if !ok {
		return
	}
	updated, err := ctrl.userService.UpdateUser(c.Request.Context(), sess, request.ToDetails())
	if err != nil {
		writeProfileError(c, err, "failed to update profile")
		return
	}
	c.JSON(http.StatusOK, dto.ToMeResponse(updated))
}

// UpdateProfile: PUT /users/me/profile. Sets the extended creative-profile
// fields (city, open to opportunities) and returns the full profile.
func (ctrl *UserController) UpdateProfile(c *gin.Context) {
	var request dto.UpdateProfileRequest
	sess, ok := bindJSONWithSession(c, &request)
	if !ok {
		return
	}
	profile, err := ctrl.userService.UpdateProfile(c.Request.Context(), sess, request.ToInput())
	if err != nil {
		writeProfileError(c, err, "failed to update profile")
		return
	}
	c.JSON(http.StatusOK, dto.ToProfileResponse(profile))
}

// GetPublicProfile: GET /profiles/:username. Another person's public creative profile.
func (ctrl *UserController) GetPublicProfile(c *gin.Context) {
	profile, err := ctrl.userService.GetPublicProfile(c.Request.Context(), c.Param("username"))
	if err != nil {
		writeProfileError(c, err, "failed to load profile")
		return
	}
	c.JSON(http.StatusOK, dto.ToPublicProfileResponse(profile))
}

// UsernameAvailability: GET /users/username-availability?username=asha.k
func (ctrl *UserController) UsernameAvailability(c *gin.Context) {
	var query dto.UsernameAvailabilityQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query"})
		return
	}
	sess, ok := sessionFrom(c)
	if !ok {
		return
	}
	available, err := ctrl.userService.IsUsernameAvailable(c.Request.Context(), sess, query.Username)
	if err != nil {
		writeProfileError(c, err, "failed to check username")
		return
	}
	c.JSON(http.StatusOK, dto.UsernameAvailabilityResponse{Available: available})
}

// UploadPhoto: POST /users/me/photo, multipart form with the image in the
// "photo" field.
func (ctrl *UserController) UploadPhoto(c *gin.Context) {
	sess, ok := sessionFrom(c)
	if !ok {
		return
	}
	// Room for the form's own boundaries and headers on top of the photo.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, config.MaxPhotoBytes+config.MultipartFormMemory)
	fileHeader, err := c.FormFile(config.PhotoFormField)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writeProfileError(c, apperrors.ErrPhotoTooLarge, "failed to read photo")
		return
	case err != nil:
		c.JSON(http.StatusBadRequest, gin.H{"error": "send the photo as multipart form field \"" + config.PhotoFormField + "\""})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read the photo"})
		return
	}
	defer file.Close()

	photoURL, err := ctrl.userService.UploadPhoto(c.Request.Context(), sess, file)
	if err != nil {
		writeProfileError(c, err, "failed to upload photo")
		return
	}
	c.JSON(http.StatusOK, dto.PhotoResponse{PhotoURL: photoURL})
}
