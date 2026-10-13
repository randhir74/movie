package postgres_client

import (
	"fmt"
	"strconv"
	"time"

	pgcommon "backend/internal/common-pkg/postgres"
	"backend/config"
)

// Defaults for unset values are applied in config (see config.DefaultPG*).
func ConvertPostgresConfig(dbConfig config.DatabaseConfig) (pgcommon.Config, error) {
	src := dbConfig.Postgres.Source

	port, err := strconv.Atoi(src.Port)
	if err != nil {
		return pgcommon.Config{}, fmt.Errorf("invalid postgres port %q: %w", src.Port, err)
	}

	return pgcommon.Config{
		Source: pgcommon.SourceConfig{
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
