package errors

import "errors"

var (
	// Auth errors
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailInUse         = errors.New("email already in use")
	ErrInvalidInput       = errors.New("invalid input")

	// Idea errors
	ErrIdeaNotFound = errors.New("idea not found")
	ErrNotOwner     = errors.New("idea not found or not yours")

	// Profile errors
	ErrProfileExists = errors.New("user details are already set")

	// Session errors
	ErrUnauthenticated = errors.New("not authenticated")
	ErrPortalMismatch  = errors.New("session does not belong to this portal")
	ErrAccountInactive = errors.New("account is not active")

	// OTP errors
	ErrInvalidOTP            = errors.New("invalid otp")
	ErrOTPExpired            = errors.New("otp expired or too many attempts, request a new one")
	ErrOTPRateLimited        = errors.New("please wait before requesting another otp")
	ErrSignupSessionNotFound = errors.New("signup session not found or expired")
	ErrContactInUse          = errors.New("email or phone number already in use")
)
