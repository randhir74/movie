package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Host     HostConfig     `mapstructure:"host"`
	JWT      *JWTConfig     `mapstructure:"jwt"`
}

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
	MaxIdleConns        int           `mapstructure:"max_idle_conns"`
	MaxOpenConns        int           `mapstructure:"max_open_conns"`
	ConnMaxLifetimeSecs int           `mapstructure:"conn_max_lifetime_secs"`
	RetryAttempts       int           `mapstructure:"retry_attempts"`
	RetryDelay          int           `mapstructure:"retry_delay"`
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

	configPath := os.Getenv("CONFIG_PATH")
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

	return nil
}
