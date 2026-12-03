package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/user/dto"
	"backend/internal/user/service"
)

// linkIDParam is the route parameter holding a social profile or work link ID.
const linkIDParam = "id"

// CreatorController serves creator categories, the creator application and the
// creator's social profiles and work links.
type CreatorController struct {
	creatorService       *service.CreatorService
	socialProfileService *service.SocialProfileService
	workLinkService      *service.WorkLinkService
}

func NewCreatorController(creatorService *service.CreatorService, socialProfileService *service.SocialProfileService, workLinkService *service.WorkLinkService) *CreatorController {
	return &CreatorController{
		creatorService:       creatorService,
		socialProfileService: socialProfileService,
		workLinkService:      workLinkService,
	}
}

// ListCategories: GET /categories
func (ctrl *CreatorController) ListCategories(c *gin.Context) {
	categories, err := ctrl.creatorService.ListCategories(c.Request.Context())
	if err != nil {
		writeProfileError(c, err, "failed to list categories")
		return
	}
	c.JSON(http.StatusOK, dto.ToCategoryResponses(categories))
}

// CreateCreatorProfile: POST /creators. "Submit for review" at the end of
// profile setup.
func (ctrl *CreatorController) CreateCreatorProfile(c *gin.Context) {
	var request dto.CreateCreatorRequest
	sess, ok := bindJSONWithSession(c, &request)
	if !ok {
		return
	}
	creator, _, err := ctrl.creatorService.CreateCreatorProfile(c.Request.Context(), sess, request.ToApplication())
	if err != nil {
		writeProfileError(c, err, "failed to submit creator profile")
		return
	}
	c.JSON(http.StatusCreated, dto.ToCreatorResponse(creator))
}

// UpdateCreatorProfile: PUT /creators/me. Replaces the creator's categories.
func (ctrl *CreatorController) UpdateCreatorProfile(c *gin.Context) {
	var request dto.UpdateCreatorRequest
	sess, ok := bindJSONWithSession(c, &request)
	if !ok {
		return
	}
	creator, _, err := ctrl.creatorService.UpdateCreatorProfile(c.Request.Context(), sess, request.Categories)
	if err != nil {
		writeProfileError(c, err, "failed to update creator profile")
		return
	}
	c.JSON(http.StatusOK, dto.ToCreatorResponse(creator))
}

// CreateSocialProfile: POST /creators/me/social-profiles
func (ctrl *CreatorController) CreateSocialProfile(c *gin.Context) {
	var request dto.SocialProfileRequest
	sess, ok := bindJSONWithSession(c, &request)
	if !ok {
		return
	}
	profile, err := ctrl.socialProfileService.CreateSocialProfile(c.Request.Context(), sess, request.ToInput())
	if err != nil {
		writeProfileError(c, err, "failed to add social profile")
		return
	}
	c.JSON(http.StatusCreated, dto.ToSocialProfileResponse(profile))
}

// UpdateSocialProfile: PUT /creators/me/social-profiles/:id
func (ctrl *CreatorController) UpdateSocialProfile(c *gin.Context) {
	var request dto.SocialProfileRequest
	sess, ok := bindJSONWithSession(c, &request)
	if !ok {
		return
	}
	profile, err := ctrl.socialProfileService.UpdateSocialProfile(c.Request.Context(), sess, c.Param(linkIDParam), request.ToInput())
	if err != nil {
		writeProfileError(c, err, "failed to update social profile")
		return
	}
	c.JSON(http.StatusOK, dto.ToSocialProfileResponse(profile))
}

// DeleteSocialProfile: DELETE /creators/me/social-profiles/:id
func (ctrl *CreatorController) DeleteSocialProfile(c *gin.Context) {
	sess, ok := sessionFrom(c)
	if !ok {
		return
	}
	if err := ctrl.socialProfileService.DeleteSocialProfile(c.Request.Context(), sess, c.Param(linkIDParam)); err != nil {
		writeProfileError(c, err, "failed to remove social profile")
		return
	}
	c.Status(http.StatusNoContent)
}

// CreateWorkLink: POST /creators/me/work-links
func (ctrl *CreatorController) CreateWorkLink(c *gin.Context) {
	var request dto.WorkLinkRequest
	sess, ok := bindJSONWithSession(c, &request)
	if !ok {
		return
	}
	link, err := ctrl.workLinkService.CreateWorkLink(c.Request.Context(), sess, request.ToInput())
	if err != nil {
		writeProfileError(c, err, "failed to add work link")
		return
	}
	c.JSON(http.StatusCreated, dto.ToWorkLinkResponse(link))
}

// UpdateWorkLink: PUT /creators/me/work-links/:id
func (ctrl *CreatorController) UpdateWorkLink(c *gin.Context) {
	var request dto.WorkLinkRequest
	sess, ok := bindJSONWithSession(c, &request)
	if !ok {
		return
	}
	link, err := ctrl.workLinkService.UpdateWorkLink(c.Request.Context(), sess, c.Param(linkIDParam), request.ToInput())
	if err != nil {
		writeProfileError(c, err, "failed to update work link")
		return
	}
	c.JSON(http.StatusOK, dto.ToWorkLinkResponse(link))
}

// DeleteWorkLink: DELETE /creators/me/work-links/:id
func (ctrl *CreatorController) DeleteWorkLink(c *gin.Context) {
	sess, ok := sessionFrom(c)
	if !ok {
		return
	}
	if err := ctrl.workLinkService.DeleteWorkLink(c.Request.Context(), sess, c.Param(linkIDParam)); err != nil {
		writeProfileError(c, err, "failed to remove work link")
		return
	}
	c.Status(http.StatusNoContent)
}
