package controller

import (
	"time"

	"github.com/google/uuid"
)

type SignupRequest struct {
	SignupSessionID string `json:"signup_session_id"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Password        string `json:"password"`
}

type SigninRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SendOTPRequest struct {
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
}

type VerifyOTPRequest struct {
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
	OTP         string `json:"otp"`
}

type VerifyOTPResponse struct {
	SignupSessionID string `json:"signup_session_id"`
}

type UserResponse struct {
	ID          uuid.UUID `json:"id"`
	PhoneNumber string    `json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
}
