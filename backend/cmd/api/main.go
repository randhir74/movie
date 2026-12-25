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
	"backend/internal/common-pkg/storage"
	"backend/internal/user/controller"
	"backend/internal/user/middleware"
	"backend/internal/user/models"
	"backend/internal/user/repository"
	"backend/internal/user/seed"
	"backend/internal/user/service"
	"backend/internal/user/utils"

	"backend/internal/media"
	postcontroller "backend/internal/post/controller"
	postmodels "backend/internal/post/models"
	postrepo "backend/internal/post/repository"
	postservice "backend/internal/post/service"
	uploadcontroller "backend/internal/upload/controller"
	uploadmodels "backend/internal/upload/models"
	uploadrepo "backend/internal/upload/repository"
	uploadservice "backend/internal/upload/service"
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

// fromProjectRoot makes a relative path from config relative to the project
// root, so it works from any CWD.
func fromProjectRoot(path string) string {
	if root := projectRoot(); root != "" && !filepath.IsAbs(path) {
		return filepath.Join(root, path)
	}
	return path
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

	pgConfig, err := pgclient.ConvertConfig(cfg.Database)
	if err != nil {
		log.Fatalf("postgres config error: %v", err)
	}

	pg, err := pgclient.GetPostgresClient(ctx, pgConfig)
	if err != nil {
		log.Fatalf("postgres error: %v", err)
	}

	db := pg.DB()

	if err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Creator{},
		&models.CreatorSocialProfile{},
		&models.CreatorWorkLink{},
		&models.UserLanguage{},
		&postmodels.Post{},
		&postmodels.PostCategory{},
		&postmodels.PostMedia{},
		&postmodels.Tag{},
		&postmodels.PostTag{},
		&uploadmodels.UploadSession{},
	); err != nil {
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

	// File storage for profile photos and finished videos (served at /media).
	files, err := storage.NewLocalStorage(fromProjectRoot(cfg.Storage.LocalDir), cfg.Storage.PublicBaseURL)
	if err != nil {
		log.Fatalf("storage error: %v", err)
	}

	// Separate, non-served store for in-progress resumable-upload chunks.
	chunkedUploads, err := storage.NewLocalChunkedStore(fromProjectRoot(cfg.Storage.TempDir))
	if err != nil {
		log.Fatalf("upload temp storage error: %v", err)
	}

	// Repositories
	userRepo := repository.NewUserRepository(db)
	creatorRepo := repository.NewCreatorRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	if err := categoryRepo.AddMissing(ctx, seed.LaunchCategories); err != nil {
		log.Fatalf("seed error: %v", err)
	}

	// Services
	phones := utils.NewPhoneNormalizer(cfg.Auth.AllowedPhoneRegions)
	sessionService := service.NewSessionService(rc, cfg.Auth.SessionTTL())
	otpService := service.NewOTPService(rc, cfg.Auth)
	accounts := map[string]service.PortalAccount{
		config.AppUserType: service.NewUserAccountService(userRepo, creatorRepo, files),
	}
	authService := service.NewAuthService(service.NewGormTransactionRunner(db), otpService, sessionService, accounts, phones)
	contactService := service.NewContactService(otpService, accounts, sessionService, phones)
	userService := service.NewUserService(userRepo, creatorRepo, files, sessionService)
	creatorService := service.NewCreatorService(userRepo, creatorRepo, categoryRepo, sessionService)
	socialProfileService := service.NewSocialProfileService(creatorRepo)
	workLinkService := service.NewWorkLinkService(creatorRepo)

	// Controllers
	authController := controller.NewAuthController(authService, cfg.Auth)
	contactController := controller.NewContactController(contactService, cfg.Auth)
	userController := controller.NewUserController(userService)
	creatorController := controller.NewCreatorController(creatorService, socialProfileService, workLinkService)

	videoMedia := media.NewLocalMedia(files, media.NewProcessor(), cfg.Media.MaxVideoBytes)
	uploadRepo := uploadrepo.NewUploadRepository(db)
	uploadService := uploadservice.NewUploadService(uploadRepo, chunkedUploads, cfg.Media.MaxVideoBytes, config.MaxPhotoBytes, cfg.Media.UploadTTL())
	uploadController := uploadcontroller.NewUploadController(uploadService)
	postRepo := postrepo.NewPostRepository(db)
	if backfilled, err := postRepo.BackfillPostMedia(ctx); err != nil {
		log.Fatalf("post media backfill error: %v", err)
	} else if backfilled > 0 {
		log.Printf("backfilled %d existing post(s) into post_media", backfilled)
	}
	postService := postservice.NewPostService(postRepo, videoMedia, userRepo, uploadRepo, chunkedUploads)
	postController := postcontroller.NewPostController(postService, cfg.Media.MaxVideoBytes)

	// Auth middleware
	requireSession := middleware.RequireSession(config.AppUserType, config.SessionCookie, sessionService)

	// Router
	r := gin.Default()
	r.Static(config.MediaRoutePath, fromProjectRoot(cfg.Storage.LocalDir))

	api := r.Group(config.APIPrefix)
	{
		auth := api.Group("/auth")
		auth.POST("/otp/send", authController.SendOTP)
		auth.POST("/otp/verify", authController.VerifyOTP)
		auth.POST("/logout", requireSession, authController.Logout)

		api.GET("/me", requireSession, authController.GetMe)
		api.GET("/categories", creatorController.ListCategories)

		contacts := api.Group("/contacts", requireSession)
		contacts.POST("/otp/send", contactController.SendOTPCode)
		contacts.POST("/otp/verify", contactController.VerifyOTPCode)

		users := api.Group("/users", requireSession)
		users.GET("/username-availability", userController.UsernameAvailability)
		users.GET("/me/profile", userController.GetProfile)
		users.PUT("/me/profile", userController.UpdateProfile)
		users.PUT("/me", userController.UpdateUser)
		users.POST("/me/photo", userController.UploadPhoto)

		profiles := api.Group("/profiles", requireSession)
		profiles.GET("/:username", userController.GetPublicProfile)

		uploads := api.Group("/uploads", requireSession)
		uploads.OPTIONS("", uploadController.Options)
		uploads.POST("", uploadController.Create)
		uploads.HEAD("/:id", uploadController.Head)
		uploads.PATCH("/:id", uploadController.Patch)

		posts := api.Group("/posts", requireSession)
		posts.POST("", postController.CreatePost)
		posts.POST("/from-uploads", postController.CreatePostFromUploads)
		posts.GET("/:id", postController.GetPost)
		posts.DELETE("/:id", postController.DeletePost)

		creators := api.Group("/creators", requireSession)
		creators.POST("", creatorController.CreateCreatorProfile)
		creators.PUT("/me", creatorController.UpdateCreatorProfile)
		creators.POST("/me/social-profiles", creatorController.CreateSocialProfile)
		creators.PUT("/me/social-profiles/:id", creatorController.UpdateSocialProfile)
		creators.DELETE("/me/social-profiles/:id", creatorController.DeleteSocialProfile)
		creators.POST("/me/work-links", creatorController.CreateWorkLink)
		creators.PUT("/me/work-links/:id", creatorController.UpdateWorkLink)
		creators.DELETE("/me/work-links/:id", creatorController.DeleteWorkLink)
	}

	// Clean up abandoned resumable uploads on a background ticker, so partial
	// chunk files and their rows don't accumulate and fill the disk.
	go startUploadReaper(context.Background(), uploadService, cfg.Media.ReaperInterval())

	log.Printf("starting server on :%s (env: %s)", cfg.Server.Port, cfg.Server.Env)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// startUploadReaper runs the upload reaper every interval until ctx is done.
func startUploadReaper(ctx context.Context, uploads *uploadservice.UploadService, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			reaped, err := uploads.ReapExpired(ctx)
			if err != nil {
				log.Printf("upload reaper: %v", err)
				continue
			}
			if reaped > 0 {
				log.Printf("upload reaper: cleaned up %d abandoned upload(s)", reaped)
			}
		}
	}
}
