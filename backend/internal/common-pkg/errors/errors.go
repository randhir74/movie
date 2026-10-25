package errors

import (
	"errors"
	"time"
)

var (
	// Input errors
	ErrInvalidInput = errors.New("invalid input")

	// Profile errors
	ErrProfileExists    = errors.New("user details are already set")
	ErrInvestorNotFound = errors.New("investor not found")
	ErrPartnerNotFound  = errors.New("partner not found")

	// Contact errors
	ErrContactInUse      = errors.New("email or phone number already in use")
	ErrContactAlreadySet = errors.New("this account already has a verified contact of this type")

	// Organization errors
	ErrOrganizationNotFound = errors.New("organization not found")
	ErrDuplicateValue       = errors.New("value already used by another organization")

	// KYC errors
	ErrKYCNotFound                  = errors.New("kyc not found")
	ErrVerificationCaseNotFound     = errors.New("verification case not found")
	ErrVerificationDocumentNotFound = errors.New("verification document not found")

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

// DuplicateValueError means a unique organization field (cin, llpin, gstin,
// email) already holds this value on another organization. It matches
// ErrDuplicateValue with errors.Is and names the API field.
type DuplicateValueError struct {
	Field string
}

func (e *DuplicateValueError) Error() string { return ErrDuplicateValue.Error() + ": " + e.Field }
func (e *DuplicateValueError) Unwrap() error { return ErrDuplicateValue }
