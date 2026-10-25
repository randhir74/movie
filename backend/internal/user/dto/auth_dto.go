package dto

import (
	"time"

	"backend/internal/user/models"
)

// --- Requests ---

// Send phone_number or email; if both are sent, phone_number is used (the partner
// portal logs in by email only and ignores phone_number). Used both
// to log in and, signed in, to add a contact (/{portal}/contacts/otp/*).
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

type MeResponse struct {
	UserID      string    `json:"user_id"`
	ProfileID   string    `json:"profile_id"`
	PhoneNumber string    `json:"phone_number"`
	Email       string    `json:"email"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	KYCStatus   string    `json:"kyc_status"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func ToMeResponse(sess *models.UserSession) MeResponse {
	return MeResponse{
		ProfileID:   sess.ProfileID,
		PhoneNumber: sess.PhoneNumber,
		Email:       sess.Email,
		FirstName:   sess.FirstName,
		LastName:    sess.LastName,
		KYCStatus:   sess.KYCStatus,
		Status:      sess.Status,
		CreatedAt:   sess.CreatedAt,
	}
}
