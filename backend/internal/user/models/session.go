package models

import "time"

// UserSession is stored in Redis at session:{sessionID}. /me is served from it
// without a DB call, so it must be updated whenever these fields change
// (see SessionService.UpdateUserSessions).
type UserSession struct {
	SessionID   string    `json:"-"`
	UserID      string    `json:"user_id"`
	UserType    string    `json:"user_type"`
	ProfileID   string    `json:"profile_id"` // investor_users.id or partner_users.id
	PhoneNumber string    `json:"phone_number"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	KYCStatus   string    `json:"kyc_status"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// OTPEntry is stored in Redis at otp:{userType}:{phone}. Only a hash of the OTP is kept.
type OTPEntry struct {
	PhoneNumber string `json:"phone_number"`
	UserType    string `json:"user_type"`
	OTPHash     string `json:"otp_hash"`
}
