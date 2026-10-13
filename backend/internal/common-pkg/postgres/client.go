package postgres

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	"gorm.io/driver/postgres"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	defaultRetryAttempts = 3
	defaultRetryDelay    = 5 * time.Second
)

type Config struct {
	Source SourceConfig
}

type SourceConfig struct {
	Host                      string
	UserName                  string
	Password                  string
	DBName                    string
	Port                      int
	MaximumIdleConnection     int
	MaximumOpenConnection     int
	MaximumConnectionLifeTime time.Duration
	RetryAttempts             int
	RetryDelay                time.Duration
}

type Client struct {
	config  Config
	primary *gorm.DB
}

type ClientOptions func(*Client)

func GetPostgresClient(ctx context.Context, config Config) (*Client, error) {
	return NewClient(ctx, config)
}

func (c *Client) DB() *gorm.DB {
	return c.primary
}

func NewClient(ctx context.Context, config Config, opts ...ClientOptions) (*Client, error) {
	c := &Client{
		config: config,
	}

	for _, opt := range opts {
		opt(c)
	}

	err := c.initialize(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection: %w", err)
	}

	return c, nil
}

func (c *Client) initialize(ctx context.Context) error {
	primary, err := c.connect(ctx, c.config.Source)

	if err != nil {
		return fmt.Errorf("failed to initialize db connection")
	}
	c.primary = primary
	return nil
}

func (c *Client) connect(ctx context.Context, config SourceConfig) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	retryAttempts := config.RetryAttempts

	if retryAttempts == 0 {
		retryAttempts = defaultRetryAttempts
	}

	retryDelay := config.RetryDelay

	if retryDelay == 0 {
		retryDelay = defaultRetryDelay
	}

	for i := 0; i < retryAttempts; i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()

		default:
			if db, err = c.createConnection(config); err == nil {
				return db, nil
			}
			time.Sleep(retryDelay)
		}
	}
	return nil, fmt.Errorf("failed to connect after %d attempts: %w", retryAttempts, err)
}

func (c *Client) createConnection(config SourceConfig) (*gorm.DB, error) {
	sslmode := "require"

	if config.Host == "localhost" || config.Host == "127.0.0.1" {
		sslmode = "disable"
	}

	// Build the DSN with net/url so credentials containing '@', '#', '/' etc. are escaped.
	query := url.Values{"sslmode": {sslmode}}
	if config.Port == 6543 {
		query.Set("pgbouncer", "true")
	}
	dsn := (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(config.UserName, config.Password),
		Host:     fmt.Sprintf("%s:%d", config.Host, config.Port),
		Path:     "/" + config.DBName,
		RawQuery: query.Encode(),
	}).String()

	migrationLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(
		postgres.New(
			postgres.Config{
				DSN: dsn,
			},
		),
		&gorm.Config{
			Logger: migrationLogger,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	sqlDB, err := db.DB()

	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	sqlDB.SetMaxIdleConns(config.MaximumIdleConnection)
	sqlDB.SetMaxOpenConns(config.MaximumOpenConnection)
	sqlDB.SetConnMaxLifetime(config.MaximumConnectionLifeTime)

	return db, nil
}
