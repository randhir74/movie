package postgres

import (
	"fmt"
	"strconv"
	"time"

	appconfig "backend/config"
)

// ConvertConfig builds a postgres Config from the application's database
// configuration. Defaults for unset values are applied in config (see
// config.DefaultPG*).
func ConvertConfig(dbConfig appconfig.DatabaseConfig) (Config, error) {
	src := dbConfig.Postgres.Source

	port, err := strconv.Atoi(src.Port)
	if err != nil {
		return Config{}, fmt.Errorf("invalid postgres port %q: %w", src.Port, err)
	}

	return Config{
		Source: SourceConfig{
			Host:                      src.Host,
			Port:                      port,
			UserName:                  src.User,
			Password:                  src.Password,
			DBName:                    src.DBName,
			MaximumIdleConnection:     dbConfig.Postgres.MaxIdleConns,
			MaximumOpenConnection:     dbConfig.Postgres.MaxOpenConns,
			MaximumConnectionLifeTime: time.Duration(dbConfig.Postgres.ConnMaxLifetimeSecs) * time.Second,
			RetryAttempts:             dbConfig.Postgres.RetryAttempts,
			RetryDelay:                time.Duration(dbConfig.Postgres.RetryDelay) * time.Second,
		},
	}, nil
}
