package dto

import (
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
	UserID    string           `json:"user_id"`
	Username  string           `json:"username"`
	FirstName string           `json:"first_name"`
	LastName  string           `json:"last_name"`
	Bio       string           `json:"bio"`
	PhotoURL  string           `json:"photo_url"`
	CreatedAt time.Time        `json:"created_at"`
	Creator   *CreatorResponse `json:"creator"`
}

func ToProfileResponse(profile *service.Profile) ProfileResponse {
	user := profile.User
	response := ProfileResponse{
		UserID:    user.ID.String(),
		Username:  value(user.Username),
		FirstName: value(user.FirstName),
		LastName:  value(user.LastName),
		Bio:       value(user.Bio),
		PhotoURL:  profile.PhotoURL,
		CreatedAt: user.CreatedAt,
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
