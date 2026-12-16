package dto

import (
	"time"

	"backend/internal/user/models"
)

// --- Requests ---

// Send phone_number or email; if both are sent, phone_number is used. Used both
// to log in and, signed in, to add a contact (/contacts/otp/*).
type SendOTPRequest struct {
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
}

type VerifyOTPRequest struct {
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
	OTP         string `json:"otp"`
}

// --- Responses ---

type SendOTPResponse struct {
	Message   string `json:"message"`
	ExpiresIn int    `json:"expires_in"` // seconds until OTP expires
	ResendIn  int    `json:"resend_in"`  // seconds until resend is allowed
}

type VerifyOTPResponse struct {
	IsNewUser bool `json:"is_new_user"`
}

// MeResponse is the signed-in user as the app needs it on every page. An empty
// username means profile setup isn't finished; an empty creator_status means
// the user hasn't applied as a creator.
type MeResponse struct {
	UserID        string    `json:"user_id"`
	PhoneNumber   string    `json:"phone_number"`
	Email         string    `json:"email"`
	Username      string    `json:"username"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	PhotoURL      string    `json:"photo_url"`
	CreatorStatus string    `json:"creator_status"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

func ToMeResponse(sess *models.UserSession) MeResponse {
	return MeResponse{
		UserID:        sess.UserID,
		PhoneNumber:   sess.PhoneNumber,
		Email:         sess.Email,
		Username:      sess.Username,
		FirstName:     sess.FirstName,
		LastName:      sess.LastName,
		PhotoURL:      sess.PhotoURL,
		CreatorStatus: sess.CreatorStatus,
		Status:        sess.Status,
		CreatedAt:     sess.CreatedAt,
	}
}
