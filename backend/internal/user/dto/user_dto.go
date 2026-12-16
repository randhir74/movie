package dto

import (
	"strings"
	"time"

	"backend/internal/user/models"
	"backend/internal/user/service"
)

// --- Requests ---

// UpdateUserRequest is step 1 of profile setup and edit profile. first_name and
// username are required; last_name and bio are optional.
type UpdateUserRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	Bio       string `json:"bio"`
}

func (r UpdateUserRequest) ToDetails() models.UserDetails {
	return models.UserDetails{FirstName: r.FirstName, LastName: r.LastName, Username: r.Username, Bio: r.Bio}
}

// UpdateProfileRequest is PUT /users/me/profile: the extended creative-profile
// fields (A1).
type UpdateProfileRequest struct {
	City                string   `json:"city"`
	OpenToOpportunities bool     `json:"open_to_opportunities"`
	Crafts              []string `json:"crafts"` // category slugs
	Languages           []string `json:"languages"`
}

func (r UpdateProfileRequest) ToInput() models.ProfileInput {
	return models.ProfileInput{
		City:                strings.TrimSpace(r.City),
		OpenToOpportunities: r.OpenToOpportunities,
		Crafts:              r.Crafts,
		Languages:           r.Languages,
	}
}

// CraftDTO is a craft (category) shown on a profile.
type CraftDTO struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// UsernameAvailabilityQuery is GET /users/username-availability?username=...
type UsernameAvailabilityQuery struct {
	Username string `form:"username"`
}

// --- Responses ---

type UsernameAvailabilityResponse struct {
	Available bool `json:"available"`
}

type PhotoResponse struct {
	PhotoURL string `json:"photo_url"`
}

// ProfileResponse is the signed-in user's own profile page. creator is null
// until they apply as a creator.
type ProfileResponse struct {
	UserID              string           `json:"user_id"`
	Username            string           `json:"username"`
	FirstName           string           `json:"first_name"`
	LastName            string           `json:"last_name"`
	Bio                 string           `json:"bio"`
	PhotoURL            string           `json:"photo_url"`
	City                string           `json:"city"`
	OpenToOpportunities bool             `json:"open_to_opportunities"`
	IsVerified          bool             `json:"is_verified"`
	Crafts              []CraftDTO       `json:"crafts"`
	Languages           []string         `json:"languages"`
	CreatedAt           time.Time        `json:"created_at"`
	Creator             *CreatorResponse `json:"creator"`
}

func ToProfileResponse(profile *service.Profile) ProfileResponse {
	user := profile.User
	response := ProfileResponse{
		UserID:              user.ID.String(),
		Username:            value(user.Username),
		FirstName:           value(user.FirstName),
		LastName:            value(user.LastName),
		Bio:                 value(user.Bio),
		PhotoURL:            profile.PhotoURL,
		City:                value(user.City),
		OpenToOpportunities: user.OpenToOpportunities,
		IsVerified:          user.IsIdentityVerified,
		Crafts:              craftsOf(user),
		Languages:           languagesOf(user),
		CreatedAt:           user.CreatedAt,
	}
	if profile.Creator != nil {
		creator := ToCreatorResponse(profile.Creator)
		response.Creator = &creator
	}
	return response
}

func value(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

// craftsOf maps a user's categories to the response shape.
func craftsOf(user *models.User) []CraftDTO {
	crafts := make([]CraftDTO, 0, len(user.Categories))
	for _, category := range user.Categories {
		crafts = append(crafts, CraftDTO{Slug: category.Slug, Name: category.Name})
	}
	return crafts
}

// languagesOf maps a user's languages to a plain slice.
func languagesOf(user *models.User) []string {
	languages := make([]string, 0, len(user.Languages))
	for _, language := range user.Languages {
		languages = append(languages, language.Language)
	}
	return languages
}

// PublicProfileResponse is another person's public creative profile.
type PublicProfileResponse struct {
	UserID              string     `json:"user_id"`
	Username            string     `json:"username"`
	FirstName           string     `json:"first_name"`
	LastName            string     `json:"last_name"`
	Bio                 string     `json:"bio"`
	PhotoURL            string     `json:"photo_url"`
	City                string     `json:"city"`
	Crafts              []CraftDTO `json:"crafts"`
	Languages           []string   `json:"languages"`
	OpenToOpportunities bool       `json:"open_to_opportunities"`
	IsVerified          bool       `json:"is_verified"`
	CreatedAt           time.Time  `json:"created_at"`
}

func ToPublicProfileResponse(profile *service.PublicProfile) PublicProfileResponse {
	user := profile.User
	return PublicProfileResponse{
		UserID:              user.ID.String(),
		Username:            value(user.Username),
		FirstName:           value(user.FirstName),
		LastName:            value(user.LastName),
		Bio:                 value(user.Bio),
		PhotoURL:            profile.PhotoURL,
		City:                value(user.City),
		Crafts:              craftsOf(user),
		Languages:           languagesOf(user),
		OpenToOpportunities: user.OpenToOpportunities,
		IsVerified:          user.IsIdentityVerified,
		CreatedAt:           user.CreatedAt,
	}
}
