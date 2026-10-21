package controller

import (
	"time"

	"backend/internal/user/models"
)

// Email is accepted but not used yet: login is phone-only for now.
type SendOTPRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
}

type SendOTPResponse struct {
	Message   string `json:"message"`
	ExpiresIn int    `json:"expires_in"` // seconds until the OTP expires
	ResendIn  int    `json:"resend_in"`  // seconds until another OTP may be requested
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

type CreateInvestorRequest struct {
	FirstName string `json:"first_name" binding:"required,max=100"`
	LastName  string `json:"last_name"  binding:"required,max=100"`
	Email     string `json:"email"      binding:"omitempty,email,max=255"`
}

type MeResponse struct {
	UserType    string    `json:"user_type"`
	PhoneNumber string    `json:"phone_number"` // E.164, e.g. +919876543210
	KYCStatus   string    `json:"kyc_status"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func toMeResponse(sess *models.UserSession) MeResponse {
	return MeResponse{
		UserType:    sess.UserType,
		PhoneNumber: sess.PhoneNumber,
		KYCStatus:   sess.KYCStatus,
		FirstName:   sess.FirstName,
		LastName:    sess.LastName,
		Status:      sess.Status,
		CreatedAt:   sess.CreatedAt,
	}
}
