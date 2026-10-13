package config

import "time"

const (
	// Environment variable keys
	EnvKeyHostType = "HOST_TYPE"

	// Environment types
	Local = "local"
	UAT   = "uat"
	Prod  = "prod"

	// Config file settings
	ConfigPath  = "./config"
	ConfigType  = "yml"
	DefaultEnv  = Local
	EmptyString = ""

	// Session: one cookie per portal so a browser can be logged in to both at once.
	InvestorSessionCookie = "inv_session_id"
	PartnerSessionCookie  = "ptr_session_id"
	SessionKeyPrefix      = "session:"       // session:{sessionID} -> UserSession JSON
	UserSessionsKeyPrefix = "user_sessions:" // user_sessions:{userType}:{userID} -> SET of session IDs
	SessionTTL            = 7 * 24 * time.Hour

	// Context keys
	ContextSessionKey = "session"

	// OTP (keys are scoped by user type: otp:{userType}:{phone})
	OTPKeyPrefix         = "otp:"
	OTPAttemptsKeyPrefix = "otp_attempts:"
	OTPCooldownKeyPrefix = "otp_cooldown:"
	OTPTTL               = 5 * time.Minute
	OTPResendCooldown    = 30 * time.Second
	OTPMaxAttempts       = 5
	DefaultOTP           = "123456"

	// Target
	Email       = "email"
	PhoneNumber = "phone_number"

	// UserType
	Investor = "investor"
	Partner  = "partner"
)
