package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dot-three-dev/mail/services/auth-service/internal/handler"
	"github.com/dot-three-dev/mail/services/auth-service/internal/health"
	"github.com/dot-three-dev/mail/services/auth-service/internal/middleware"
	"github.com/dot-three-dev/mail/services/auth-service/internal/repository"
	"github.com/dot-three-dev/mail/services/auth-service/internal/service"
	"github.com/dot-three-dev/mail/shared/config"
	"github.com/dot-three-dev/mail/shared/database"
	"github.com/dot-three-dev/mail/shared/database/migrations"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Get()

	if cfg.Log.Format == "json" {
		log.SetOutput(os.Stdout)
	} else {
		log.SetOutput(os.Stdout)
	}

	ctx := context.Background()

	db, err := database.NewInMemory()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	migrationManager := migrations.NewManager(db)
	for _, m := range migrations.CoreMigrations {
		migrationManager.Register(m)
	}

	if err := migrationManager.Up(ctx); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	apiKeyRepo := repository.NewAPIKeyRepository(db)

	authService := service.NewAuthService(userRepo, refreshTokenRepo, apiKeyRepo, cfg)
	authHandler := handler.NewAuthHandler(authService)

	router := gin.Default()

	router.Use(middleware.CORS(cfg.Security.CORS))
	router.Use(middleware.RateLimit(cfg.RateLimit))

	router.GET("/health", health.HandleHealth)

	api := router.Group("/api/v1/auth")
	{
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)
		api.POST("/refresh", authHandler.RefreshToken)
		api.POST("/logout", authHandler.Logout)
		api.POST("/forgot-password", authHandler.ForgotPassword)
		api.POST("/reset-password", authHandler.ResetPassword)
		api.POST("/verify-email", authHandler.VerifyEmail)
	}

	apiProtected := router.Group("/api/v1/auth")
	apiProtected.Use(middleware.Auth(cfg.Security.JWT))
	{
		apiProtected.GET("/me", authHandler.Me)
		apiProtected.PUT("/profile", authHandler.UpdateProfile)
		apiProtected.POST("/change-password", authHandler.ChangePassword)
		apiProtected.POST("/enable-2fa", authHandler.Enable2FA)
		apiProtected.POST("/disable-2fa", authHandler.Disable2FA)

		apiProtected.GET("/api-keys", authHandler.ListAPIKeys)
		apiProtected.POST("/api-keys", authHandler.CreateAPIKey)
		apiProtected.DELETE("/api-keys/:id", authHandler.RevokeAPIKey)
	}

	addr := fmt.Sprintf("%s:%d", cfg.Service.Host, cfg.Service.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("Auth service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
