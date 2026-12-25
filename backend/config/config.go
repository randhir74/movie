package config

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Host     HostConfig     `mapstructure:"host"`
	JWT      *JWTConfig     `mapstructure:"jwt"`
	Auth     AuthConfig     `mapstructure:"auth"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Media    MediaConfig    `mapstructure:"media"`
}

// StorageConfig says where uploaded files (profile photos, finished videos) are
// kept and the public URL they are served from. TempDir holds in-progress
// resumable-upload chunks; it is deliberately outside LocalDir so partial
// uploads are never served publicly.
type StorageConfig struct {
	LocalDir      string `mapstructure:"local_dir"`
	PublicBaseURL string `mapstructure:"public_base_url"`
	TempDir       string `mapstructure:"temp_dir"`
}

// MediaConfig holds the video size limit and the resumable-upload lifetimes.
// Zero values fall back to the Default* constants in constants.go.
type MediaConfig struct {
	MaxVideoBytes         int64 `mapstructure:"max_video_bytes"`
	UploadTTLHours        int   `mapstructure:"upload_ttl_hours"`
	ReaperIntervalMinutes int   `mapstructure:"reaper_interval_minutes"`
}

// UploadTTL is how long an unfinished resumable upload lives before it may be reaped.
func (m MediaConfig) UploadTTL() time.Duration {
	return time.Duration(m.UploadTTLHours) * time.Hour
}

// ReaperInterval is how often the reaper scans for expired uploads.
func (m MediaConfig) ReaperInterval() time.Duration {
	return time.Duration(m.ReaperIntervalMinutes) * time.Minute
}

// AuthConfig holds the login settings that differ per environment.
// Zero values fall back to the Default* constants in constants.go.
type AuthConfig struct {
	OTPTTLSeconds            int  `mapstructure:"otp_ttl_seconds"`
	OTPResendCooldownSeconds int  `mapstructure:"otp_resend_cooldown_seconds"`
	OTPMaxAttempts           int  `mapstructure:"otp_max_attempts"`
	SessionTTLHours          int  `mapstructure:"session_ttl_hours"`
	UseDefaultOTP            bool `mapstructure:"use_default_otp"` // every OTP is DefaultOTP; local only
	SecureCookies            bool `mapstructure:"secure_cookies"`
	// AllowedPhoneRegions are the ISO 3166 country codes whose mobile numbers can
	// log in. Each country adds SMS cost and fraud risk, so the list starts small.
	AllowedPhoneRegions []string `mapstructure:"allowed_phone_regions"`
}

func (a AuthConfig) OTPTTL() time.Duration { return time.Duration(a.OTPTTLSeconds) * time.Second }

func (a AuthConfig) OTPResendCooldown() time.Duration {
	return time.Duration(a.OTPResendCooldownSeconds) * time.Second
}

func (a AuthConfig) SessionTTL() time.Duration { return time.Duration(a.SessionTTLHours) * time.Hour }

type HostConfig struct {
	IP   string `mapstructure:"ip"`
	Port string `mapstructure:"port"`
	Type string `mapstructure:"type"`
}

type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	Expiration int    `mapstructure:"expiration"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Env  string `mapstructure:"env"`
}

type DatabaseConfig struct {
	Postgres PostgresConfig `mapstructure:"postgres"`
}

type PostgresConfig struct {
	MaxIdleConns        int            `mapstructure:"max_idle_conns"`
	MaxOpenConns        int            `mapstructure:"max_open_conns"`
	ConnMaxLifetimeSecs int            `mapstructure:"conn_max_lifetime_secs"`
	RetryAttempts       int            `mapstructure:"retry_attempts"`
	RetryDelay          int            `mapstructure:"retry_delay"`
	Source              PostgresSource `mapstructure:"source"`
}

type PostgresSource struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

func SetupConfig() (*Config, error) {
	log.Printf("[CONFIG] Starting config setup\n")

	configName := os.Getenv(EnvKeyHostType)
	if configName == EmptyString {
		configName = DefaultEnv
		log.Printf("[CONFIG] HOST_TYPE not set, defaulting to: %s\n", configName)
	} else {
		log.Printf("[CONFIG] Using HOST_TYPE: %s\n", configName)
	}

	configPath := os.Getenv(EnvKeyConfigPath)
	if configPath == EmptyString {
		configPath = ConfigPath
	}

	viper.SetConfigName(configName)
	viper.AddConfigPath(configPath)
	viper.SetConfigType(ConfigType)
	log.Printf("[CONFIG] Looking for config file: %s/%s.%s\n", configPath, configName, ConfigType)

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("[CONFIG] ERROR: Failed to read config file: %v\n", err)
		return nil, fmt.Errorf("error reading config file %s/%s.%s: %w", ConfigPath, configName, ConfigType, err)
	}
	log.Printf("[CONFIG] Config file read: %s\n", viper.ConfigFileUsed())

	if err := substituteEnvVars(); err != nil {
		return nil, fmt.Errorf("env substitution failed: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg, func(dc *mapstructure.DecoderConfig) {
		dc.WeaklyTypedInput = true
	}); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	log.Printf("[CONFIG] Config unmarshaled successfully\n")

	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

func substituteEnvVars() error {
	allKeys := viper.AllKeys()
	log.Printf("[CONFIG] Processing %d config keys for env substitution\n", len(allKeys))

	count := 0
	for _, key := range allKeys {
		value := viper.GetString(key)
		if strings.HasPrefix(value, "$") {
			envVarName := strings.TrimPrefix(value, "$")
			envValue := os.Getenv(envVarName)
			if envValue == EmptyString {
				log.Printf("[CONFIG] Warning: env var %s not set (key: %s)\n", envVarName, key)
			} else {
				count++
			}
			viper.Set(key, envValue)
		}
	}
	log.Printf("[CONFIG] Substituted %d env variables\n", count)
	return nil
}

func validateConfig(cfg *Config) error {
	log.Printf("[CONFIG] Validating configuration\n")

	if cfg == nil {
		return fmt.Errorf("config is nil")
	}

	if cfg.Host.IP == EmptyString {
		return fmt.Errorf("host.ip is required")
	}

	if cfg.Host.Port == EmptyString {
		return fmt.Errorf("host.port is required")
	}

	if cfg.Storage.LocalDir == EmptyString || cfg.Storage.PublicBaseURL == EmptyString {
		return fmt.Errorf("storage.local_dir and storage.public_base_url are required")
	}

	if cfg.Auth.UseDefaultOTP && cfg.Server.Env != Local {
		return fmt.Errorf("auth.use_default_otp is only allowed in %s", Local)
	}

	applyDefaults(cfg)
	return nil
}

// applyDefaults fills unset values with the Default* constants.
func applyDefaults(cfg *Config) {
	pg := &cfg.Database.Postgres
	setDefault(&pg.MaxIdleConns, DefaultPGMaxIdleConns)
	setDefault(&pg.MaxOpenConns, DefaultPGMaxOpenConns)
	setDefault(&pg.ConnMaxLifetimeSecs, DefaultPGConnMaxLifetimeSec)
	setDefault(&pg.RetryAttempts, DefaultPGRetryAttempts)
	setDefault(&pg.RetryDelay, DefaultPGRetryDelaySec)

	auth := &cfg.Auth
	setDefault(&auth.OTPTTLSeconds, DefaultOTPTTLSeconds)
	setDefault(&auth.OTPResendCooldownSeconds, DefaultOTPResendCooldownSeconds)
	setDefault(&auth.OTPMaxAttempts, DefaultOTPMaxAttempts)
	setDefault(&auth.SessionTTLHours, DefaultSessionTTLHours)
	if len(auth.AllowedPhoneRegions) == 0 {
		auth.AllowedPhoneRegions = []string{DefaultPhoneRegion}
	}

	media := &cfg.Media
	if media.MaxVideoBytes == 0 {
		media.MaxVideoBytes = DefaultMaxVideoBytes
	}
	setDefault(&media.UploadTTLHours, DefaultUploadTTLHours)
	setDefault(&media.ReaperIntervalMinutes, DefaultReaperIntervalMinutes)

	if cfg.Storage.TempDir == EmptyString {
		cfg.Storage.TempDir = DefaultUploadTempDir
	}
}

func setDefault(v *int, def int) {
	if *v == 0 {
		*v = def
	}
}
