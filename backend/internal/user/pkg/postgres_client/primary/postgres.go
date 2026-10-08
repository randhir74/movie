package postgres_client

import (
	"fmt"
	"strconv"
	"time"

	pgcommon "backend/internal/common-pkg/postgres"
	"backend/config"
)

const (
	DefaultMaxIdleConnection          = 2
	DefaultMaxOpenConnection          = 5
	DefaultMaxConnectionLifeTimeHours = 1
	DefaultRetryAttempt               = 3
	DefaultRetryDelay                 = 4 * time.Second
)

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
