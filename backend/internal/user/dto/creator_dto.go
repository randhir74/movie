package dto

import (
	"time"

	"backend/internal/user/models"
)

// --- Requests ---

type SocialProfileRequest struct {
	Platform string `json:"platform"` // INSTAGRAM, YOUTUBE, FACEBOOK, X, LINKEDIN or OTHER
	URL      string `json:"url"`
}

func (r SocialProfileRequest) ToInput() models.SocialProfileInput {
	return models.SocialProfileInput{Platform: r.Platform, URL: r.URL}
}

type WorkLinkRequest struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

func (r WorkLinkRequest) ToInput() models.WorkLinkInput {
	return models.WorkLinkInput{URL: r.URL, Title: r.Title}
}

// CreateCreatorRequest is "Submit for review" at the end of profile setup:
// everything is stored together, in the order sent.
type CreateCreatorRequest struct {
	Categories     []string               `json:"categories"` // category slugs, 1–3
	SocialProfiles []SocialProfileRequest `json:"social_profiles"`
	WorkLinks      []WorkLinkRequest      `json:"work_links"`
}

func (r CreateCreatorRequest) ToApplication() models.CreatorApplication {
	application := models.CreatorApplication{CategorySlugs: r.Categories}
	for _, profile := range r.SocialProfiles {
		application.SocialProfiles = append(application.SocialProfiles, profile.ToInput())
	}
	for _, link := range r.WorkLinks {
		application.WorkLinks = append(application.WorkLinks, link.ToInput())
	}
	return application
}

// UpdateCreatorRequest replaces the creator's categories.
type UpdateCreatorRequest struct {
	Categories []string `json:"categories"`
}

// --- Responses ---

type CategoryResponse struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type SocialProfileResponse struct {
	ID       string `json:"id"`
	Platform string `json:"platform"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

type WorkLinkResponse struct {
	ID           string `json:"id"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	ThumbnailURL string `json:"thumbnail_url"`
	Position     int    `json:"position"`
}

type CreatorResponse struct {
	Status         string                  `json:"status"`
	ReviewNote     string                  `json:"review_note"`
	SubmittedAt    time.Time               `json:"submitted_at"`
	ReviewedAt     *time.Time              `json:"reviewed_at"`
	Categories     []CategoryResponse      `json:"categories"`
	SocialProfiles []SocialProfileResponse `json:"social_profiles"`
	WorkLinks      []WorkLinkResponse      `json:"work_links"`
}

func ToCategoryResponses(categories []models.Category) []CategoryResponse {
	responses := make([]CategoryResponse, 0, len(categories))
	for _, category := range categories {
		responses = append(responses, CategoryResponse{Slug: category.Slug, Name: category.Name})
	}
	return responses
}

func ToSocialProfileResponse(profile *models.CreatorSocialProfile) SocialProfileResponse {
	return SocialProfileResponse{ID: profile.ID.String(), Platform: profile.Platform, URL: profile.URL, Position: profile.Position}
}

func ToWorkLinkResponse(link *models.CreatorWorkLink) WorkLinkResponse {
	return WorkLinkResponse{
		ID:           link.ID.String(),
		URL:          link.URL,
		Title:        value(link.Title),
		ThumbnailURL: value(link.ThumbnailURL),
		Position:     link.Position,
	}
}

func ToCreatorResponse(creator *models.Creator) CreatorResponse {
	response := CreatorResponse{
		Status:         creator.Status,
		ReviewNote:     value(creator.ReviewNote),
		SubmittedAt:    creator.SubmittedAt,
		ReviewedAt:     creator.ReviewedAt,
		Categories:     ToCategoryResponses(creator.Categories),
		SocialProfiles: make([]SocialProfileResponse, 0, len(creator.SocialProfiles)),
		WorkLinks:      make([]WorkLinkResponse, 0, len(creator.WorkLinks)),
	}
	for index := range creator.SocialProfiles {
		response.SocialProfiles = append(response.SocialProfiles, ToSocialProfileResponse(&creator.SocialProfiles[index]))
	}
	for index := range creator.WorkLinks {
		response.WorkLinks = append(response.WorkLinks, ToWorkLinkResponse(&creator.WorkLinks[index]))
	}
	return response
}
