package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"backend/config"
	pgclient "backend/internal/common-pkg/postgres"
	rdclient "backend/internal/common-pkg/redis"
	"backend/internal/user/controller"
	"backend/internal/user/middleware"
	"backend/internal/user/models"
	postgres_client "backend/internal/user/pkg/postgres_client/primary"
	"backend/internal/user/repository"
	"backend/internal/user/service"
)

// projectRoot walks up from CWD until it finds go.mod, returning that directory.
// Returns "" if not found (e.g. deployed binary with no source tree).
func projectRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func main() {
	// Find the project root and load .env from there so paths resolve correctly
	// regardless of which directory the process is started from.
	if root := projectRoot(); root != "" {
		_ = godotenv.Load(filepath.Join(root, ".env"))

		// Make CONFIG_PATH absolute so viper finds the YAML files from any CWD.
		if cp := os.Getenv("CONFIG_PATH"); cp != "" && !filepath.IsAbs(cp) {
			_ = os.Setenv("CONFIG_PATH", filepath.Join(root, cp))
		}
	}

	cfg, err := config.SetupConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	if cfg.Server.Env == config.Prod {
		gin.SetMode(gin.ReleaseMode)
	}

	// Connect PostgreSQL
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pgConfig, err := postgres_client.ConvertPostgresConfig(cfg.Database)
	if err != nil {
		log.Fatalf("postgres config error: %v", err)
	}

	pg, err := pgclient.GetPostgresClient(ctx, pgConfig)
	if err != nil {
		log.Fatalf("postgres error: %v", err)
	}

	db := pg.DB()

	if err := db.AutoMigrate(&models.User{}, &models.InvestorUser{}); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	// Connect Redis
	rc, err := rdclient.NewClient(rdclient.Config{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err != nil {
		log.Fatalf("redis error: %v", err)
	}
	defer rc.Close()

	// Repositories
	userRepo := repository.NewUserRepository(db)
	investorRepo := repository.NewInvestorRepository(db)

	// Services
	sessionSvc := service.NewSessionService(rc)
	portals := map[string]service.PortalAccount{
		config.Investor: service.NewInvestorAccount(investorRepo),
		// config.Partner: added with the partner login
	}
	useDefaultOTP := cfg.Server.Env == config.Local
	authSvc := service.NewAuthService(db, userRepo, rc, sessionSvc, portals, useDefaultOTP)

	// Controllers
	authCtrl := controller.NewAuthController(authSvc, cfg.Server.Env != config.Local)

	// Auth middleware (one per portal; each reads its own cookie)
	requireInvestor := middleware.RequireSession(config.Investor, config.InvestorSessionCookie, sessionSvc)

	// Router
	r := gin.Default()

	api := r.Group("/api")
	{
		investor := api.Group("/investor")
		{
			auth := investor.Group("/auth")
			auth.POST("/otp/send", authCtrl.SendInvestorOTP)
			auth.POST("/otp/verify", authCtrl.VerifyInvestorOTP)
			auth.POST("/logout", requireInvestor, authCtrl.InvestorLogout)

			investor.GET("/me", requireInvestor, authCtrl.GetMe)
		}
	}

	log.Printf("starting server on :%s (env: %s)", cfg.Server.Port, cfg.Server.Env)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
