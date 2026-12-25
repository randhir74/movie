package errors

import (
	"errors"
	"time"
)

var (
	// Input errors
	ErrInvalidInput = errors.New("invalid input")

	// User errors
	ErrUserNotFound       = errors.New("user not found")
	ErrUsernameTaken      = errors.New("this username is taken")
	ErrProfileIncomplete  = errors.New("add your name and username before applying as a creator")
	ErrPhotoTooLarge      = errors.New("the photo must be 5 MB or smaller")
	ErrUnsupportedPhoto   = errors.New("the photo must be a JPEG, PNG or WebP image")
	ErrVideoTooLarge      = errors.New("the video is too large")
	ErrUnsupportedVideo   = errors.New("the video must be an MP4, MOV or WebM")
	ErrPostNotFound       = errors.New("post not found")
	ErrNotPostOwner       = errors.New("you can only change your own posts")
	ErrUnsupportedCountry = errors.New("mobile numbers from this country can't sign up yet")

	// Resumable / chunked upload errors
	ErrUploadNotFound   = errors.New("upload not found")
	ErrNotUploadOwner   = errors.New("not your upload")
	ErrOffsetConflict   = errors.New("upload offset does not match; re-check the current offset")
	ErrUploadIncomplete = errors.New("upload is not complete")
	ErrUploadNotActive  = errors.New("this upload can no longer receive data")
	ErrTooManyUploads   = errors.New("you have too many uploads in progress; finish or cancel one first")

	// Multi-media post errors
	ErrNoMediaItems      = errors.New("add at least one photo or video")
	ErrTooManyMediaItems = errors.New("a post can have at most 10 items")

	// Creator errors
	ErrCreatorExists      = errors.New("you have already applied as a creator")
	ErrCreatorNotFound    = errors.New("you haven't applied as a creator yet")
	ErrCreatorNotEditable = errors.New("this creator profile can't be changed in its current status")
	ErrLinkNotFound       = errors.New("link not found")
	ErrLinkLimitReached   = errors.New("you've reached the maximum number of links")
	ErrLastLinkRequired   = errors.New("keep at least one social profile or work link so we can review your work")

	// Contact errors
	ErrContactInUse      = errors.New("email or phone number already in use")
	ErrContactAlreadySet = errors.New("this account already has a verified contact of this type")

	// Session errors
	ErrUnauthenticated = errors.New("not authenticated")
	ErrPortalMismatch  = errors.New("session does not belong to this portal")
	ErrAccountInactive = errors.New("account is not active")

	// OTP errors
	ErrInvalidOTP     = errors.New("invalid otp")
	ErrOTPExpired     = errors.New("otp expired or too many attempts, request a new one")
	ErrOTPRateLimited = errors.New("please wait before requesting another otp")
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

// ContactInUseError means the phone number or email being added already belongs
// to another account on the same portal. Accounts are never merged, so the user is
// told to log in with that contact instead. It matches ErrContactInUse with errors.Is.
type ContactInUseError struct {
	ContactLabel string // "email" or "mobile number"
}

func (e *ContactInUseError) Error() string {
	return "This " + e.ContactLabel + " is linked to another account. Log in with it instead."
}
func (e *ContactInUseError) Unwrap() error { return ErrContactInUse }
