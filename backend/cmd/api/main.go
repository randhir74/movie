package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"backend/config"
	pgclient "backend/internal/common-pkg/postgres"
	rdclient "backend/internal/common-pkg/redis"
	"backend/internal/user/controller"
	"backend/internal/user/handler"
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
		if _, err := os.Stat(filepath.Join(dir, config.GoModFile)); err == nil {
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
		_ = godotenv.Load(filepath.Join(root, config.EnvFileName))

		// Make CONFIG_PATH absolute so viper finds the YAML files from any CWD.
		if cp := os.Getenv(config.EnvKeyConfigPath); cp != config.EmptyString && !filepath.IsAbs(cp) {
			_ = os.Setenv(config.EnvKeyConfigPath, filepath.Join(root, cp))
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
	ctx, cancel := context.WithTimeout(context.Background(), config.DBConnectTimeout)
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

	if err := db.AutoMigrate(&models.PartnerUser{}, &models.InvestorUser{}, &models.Organization{}, &models.KYC{}, &models.VerificationCases{}, &models.VerificationDocuments{}); err != nil {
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
	investorRepo := repository.NewInvestorRepository(db)
	partnerRepo := repository.NewPartnerRepository(db)
	organizationRepo := repository.NewOrganizationRepository(db)
	kycRepo := repository.NewKYCRepository(db)
	verificationCasesRepo := repository.NewVerificationCasesRepository(db)
	verificationDocumentsRepo := repository.NewVerificationDocumentsRepository(db)

	// Handlers
	kycHandler, err := handler.NewKYCHandler(kycRepo, verificationCasesRepo, verificationDocumentsRepo, cfg.KYC)
	if err != nil {
		log.Fatalf("kyc config error: %v", err)
	}

	// Services
	sessionService := service.NewSessionService(rc, cfg.Auth.SessionTTL())
	otpService := service.NewOTPService(rc, cfg.Auth)
	portals := map[string]service.PortalAccount{
		config.Investor: service.NewInvestorAccount(investorRepo),
		config.Partner:  service.NewPartnerAccount(partnerRepo, organizationRepo, kycHandler),
	}
	transactions := service.NewGormTransactionRunner(db)
	authService := service.NewAuthService(transactions, otpService, sessionService, portals)
	contactService := service.NewContactService(otpService, portals, sessionService)
	investorService := service.NewInvestorService(investorRepo, sessionService)
	organizationService := service.NewOrganizationService(organizationRepo)
	kycReviewService := service.NewKYCReviewService(transactions, kycHandler, organizationRepo, sessionService)

	// Controllers
	authControl := controller.NewAuthController(authService, cfg.Auth)
	investorController := controller.NewInvestorController(investorService)
	contactController := controller.NewContactController(contactService, cfg.Auth)
	organizationController := controller.NewOrganizationController(organizationService)
	kycController := controller.NewKYCController(kycReviewService)

	// Auth middleware (one per portal; each reads its own cookie)
	requireInvestor := middleware.RequireSession(config.Investor, config.InvestorSessionCookie, sessionService)
	requirePartner := middleware.RequireSession(config.Partner, config.PartnerSessionCookie, sessionService)
	requireOnCall := middleware.RequireOnCallToken(cfg.OnCall.Token)

	// Router
	r := gin.Default()

	api := r.Group(config.APIPrefix)
	{
		investor := api.Group("/investor")
		{
			auth := investor.Group("/auth")
			auth.POST("/otp/send", authControl.SendInvestorOTP)
			auth.POST("/otp/verify", authControl.VerifyInvestorOTP)
			auth.POST("/logout", requireInvestor, authControl.InvestorLogout)

			investor.POST("/user", requireInvestor, investorController.CreateUser)
			investor.GET("/me", requireInvestor, authControl.GetMe)

			contacts := investor.Group("/contacts", requireInvestor)
			contacts.POST("/otp/send", contactController.SendOTPCode)
			contacts.POST("/otp/verify", contactController.VerifyOTPCode)
		}

		partner := api.Group("/partner")
		{
			auth := partner.Group("/auth")
			auth.POST("/otp/send", authControl.SendPartnerOTP)
			auth.POST("/otp/verify", authControl.VerifyPartnerOTP)
			auth.POST("/logout", requirePartner, authControl.PartnerLogout)

			// No signup details step: the first login creates the account,
			// organization and PENDING KYC record.
			partner.GET("/me", requirePartner, authControl.GetMe)

			// The partner's own organization: details are optional and can be
			// filled in on first login or later (ORG-015).
			partner.GET("/organization", requirePartner, organizationController.GetPartnerOrganization)
			partner.PATCH("/organization", requirePartner, organizationController.UpdatePartnerOrganization)

			contacts := partner.Group("/contacts", requirePartner)
			contacts.POST("/otp/send", contactController.SendOTPCode)
			contacts.POST("/otp/verify", contactController.VerifyOTPCode)
		}

		// On-call support APIs: static token in the X-OnCall-Token header (oncall.token)
		oncall := api.Group("/oncall", requireOnCall)
		{
			oncall.PATCH("/organization/:id", organizationController.UpdateOrganization)
			// One decision per document; it rolls up to the case and the KYC.
			oncall.PATCH("/verification-documents/:id", kycController.ReviewDocument)
		}
	}

	log.Printf("starting server on :%s (env: %s)", cfg.Server.Port, cfg.Server.Env)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
