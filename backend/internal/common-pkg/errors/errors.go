package errors

import (
	"errors"
	"time"
)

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

	// Organization errors
	ErrOrganizationNotFound = errors.New("organization not found")
	ErrDuplicateValue       = errors.New("value already used by another organization")

	// KYC errors
	ErrKYCNotFound       = errors.New("kyc not found")
	ErrDuplicateKYCValue = errors.New("value already used by another kyc")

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

// InvalidOTPError is a wrong OTP that can still be retried. It matches
// ErrInvalidOTP with errors.Is and carries how many tries are left.
type InvalidOTPError struct {
	AttemptsRemaining int
}

func (e *InvalidOTPError) Error() string { return ErrInvalidOTP.Error() }
func (e *InvalidOTPError) Unwrap() error { return ErrInvalidOTP }

// OTPCooldownError means a new OTP was requested too soon. It matches
// ErrOTPRateLimited with errors.Is and carries the wait before the next request.
type OTPCooldownError struct {
	RetryAfter time.Duration
}

func (e *OTPCooldownError) Error() string { return ErrOTPRateLimited.Error() }
func (e *OTPCooldownError) Unwrap() error { return ErrOTPRateLimited }
