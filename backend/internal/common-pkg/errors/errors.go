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
	ErrInvalidOTP   = errors.New("invalid otp")
)
