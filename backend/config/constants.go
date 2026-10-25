package config

import "time"

// All constants used by the backend live in this file. Values that differ per
// environment are read from config/<env>.yml (which may reference .env variables);
// the Default* constants below are used when a yml value is not set.

const (
	// Environment variable keys
	EnvKeyHostType   = "HOST_TYPE"
	EnvKeyConfigPath = "CONFIG_PATH"

	// Environment types
	Local = "local"
	UAT   = "uat"
	Prod  = "prod"

	// Config file settings
	ConfigPath  = "./config"
	ConfigType  = "yml"
	DefaultEnv  = Local
	EmptyString = ""
	EnvFileName = ".env"
	GoModFile   = "go.mod"

	// HTTP
	APIPrefix = "/api"

	// Startup timeouts
	DBConnectTimeout    = 30 * time.Second
	RedisConnectTimeout = 5 * time.Second
)

// Postgres
const (
	DefaultPGMaxIdleConns       = 2
	DefaultPGMaxOpenConns       = 5
	DefaultPGConnMaxLifetimeSec = 3600
	DefaultPGRetryAttempts      = 3
	DefaultPGRetryDelaySec      = 5
	PGSlowQueryThreshold        = time.Second
	PGBouncerPort               = 6543 // DSN gets pgbouncer=true on this port
	PGSSLModeLocal              = "disable"
	PGSSLModeRemote             = "require"
	PGUniqueViolationCode       = "23505"
)

// PGLocalHosts are hosts that connect without SSL.
var PGLocalHosts = []string{"localhost", "127.0.0.1"}

// Session: one cookie per portal so a browser can be logged in to both at once.
const (
	InvestorSessionCookie  = "inv_session_id"
	PartnerSessionCookie   = "ptr_session_id"
	CookiePath             = "/"
	SessionKeyPrefix       = "session:"       // session:{sessionID} -> UserSession JSON
	UserSessionsKeyPrefix  = "user_sessions:" // user_sessions:{userType}:{userID} -> SET of session IDs
	DefaultSessionTTLHours = 7 * 24

	// Context keys
	ContextSessionKey = "session"
)

// OTP (keys are scoped by user type, purpose and contact: otp:{userType}:{purpose}:{contactType}:{value})
const (
	OTPKeyPrefix                    = "otp:"
	OTPAttemptsKeyPrefix            = "otp_attempts:"
	OTPCooldownKeyPrefix            = "otp_cooldown:"
	OTPDigits                       = 6
	DefaultOTP                      = "123456" // used only when auth.use_default_otp is true
	MaxNameLength                   = 100
	DefaultOTPTTLSeconds            = 300
	DefaultOTPResendCooldownSeconds = 30
	DefaultOTPMaxAttempts           = 5
)

// OTP purposes: a code is only valid for the purpose it was sent for, so a login
// code can't be used to add a contact and vice versa.
const (
	OTPPurposeLogin      = "login"
	OTPPurposeAddContact = "add_contact"
)

// On-call support access (static token from config: oncall.token)
const (
	OnCallTokenHeader    = "X-OnCall-Token"
	MinOnCallTokenLength = 32
)

// Phone numbers
const (
	DefaultCountryCode = "91" // numbers without a country code are Indian
	IndianMobileStarts = "6789"
)

// Login targets
const (
	Email       = "email"
	PhoneNumber = "phone_number"
)

// User types (one per portal)
const (
	Investor = "investor"
	Partner  = "partner"
)

// LoginContactTypes lists the contacts each portal accepts for login and signup.
// Partners use email only: a partner belongs to an organization, and the email
// domain is how we verify that. Partners can still add a phone number later.
var LoginContactTypes = map[string][]string{
	Investor: {PhoneNumber, Email},
	Partner:  {Email},
}

// KYC statuses
const (
	KYCStatusNotStarted  = "not_started"
	KYCStatusInProgress  = "in_progress"
	KYCStatusVerified    = "verified"
	KYCStatusRejected    = "rejected"
	KYCStatusUnderReview = "under_review"
)

// Account statuses
const (
	StatusActive    = "active"
	StatusSuspended = "suspended"
	StatusDeleted   = "deleted"
)

// Crypto
const (
	BcryptCost = 12
)
