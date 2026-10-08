package config

const (
	// Environment variables keys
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
)
