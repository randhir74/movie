package models

import "time"

// UserSession is stored in Redis at session:{sessionID}. /me is served from it
// without a DB call, so it must be updated whenever these fields change
// (see SessionService.UpdateUserSessions).
type UserSession struct {
	SessionID     string    `json:"-"`
	UserType      string    `json:"user_type"`
	UserID        string    `json:"user_id"` // users.id
	PhoneNumber   string    `json:"phone_number"`
	Email         string    `json:"email"`
	Username      string    `json:"username"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	PhotoURL      string    `json:"photo_url"`
	CreatorStatus string    `json:"creator_status"` // empty until the user applies as a creator
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// LoginIdentifier is what the user logs in with: a phone number or an email.
type LoginIdentifier struct {
	Type  string // config.PhoneNumber or config.Email
	Value string // normalized: E.164 phone (+919876543210) or lower-case email
}

// OTPEntry is stored in Redis at otp:{userType}:{identifierType}:{value}.
// Only a hash of the OTP is kept; exactly one of PhoneNumber/Email is set.
type OTPEntry struct {
	PhoneNumber string `json:"phone_number,omitempty"`
	Email       string `json:"email,omitempty"`
	UserType    string `json:"user_type"`
	OTPHash     string `json:"otp_hash"`
}
