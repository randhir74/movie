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

	// Session
	SessionCookieName = "session_id"
	SessionKeyPrefix  = "session:"
	SessionTTL        = 7 * 24 * time.Hour

	// Signup session (temporary, lives until /signup is called)
	SignupSessionKeyPrefix = "signup_session:"
	SignupSessionTTL       = 15 * time.Minute

	// Context keys
	ContextUserIDKey = "userID"
	ContextUserKey   = "user"
	OTPKeyPrefix     = "otp"
	OTPTTL           = 10 * time.Minute
	DefaultOTP       = "123456"
)
