package controller

import "time"

// Email is accepted but not used yet: login is phone-only for now.
type SendOTPRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
}

type SendOTPResponse struct {
	Message   string `json:"message"`
	ExpiresIn int    `json:"expires_in"`
}

type VerifyOTPRequest struct {
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number" binding:"required"`
	OTP         string `json:"otp"          binding:"required,len=6,numeric"`
}

// VerifyOTPResponse: the session is set as an HttpOnly cookie; the client calls
// /me for the user's details.
type VerifyOTPResponse struct {
	IsNewUser bool `json:"is_new_user"`
}

type MeResponse struct {
	UserType  string    `json:"user_type"`
	KYCStatus string    `json:"kyc_status"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
