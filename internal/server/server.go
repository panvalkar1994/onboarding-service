package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"onboarding-service/internal/bootstrap"
	"onboarding-service/internal/config"
	"onboarding-service/internal/database"
	"onboarding-service/internal/handler"
	"onboarding-service/internal/middleware"
	"onboarding-service/internal/repository"
	"onboarding-service/internal/routes"
	"onboarding-service/internal/service"
)

func Run(ctx context.Context, cfg *config.Config, autoMigrate bool) error {
	if autoMigrate {
		if err := database.MigrateUp(cfg.DatabaseURL, cfg.MigrationsPath); err != nil {
			return fmt.Errorf("run migrations: %w", err)
		}
	}

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}

	redisClient, err := database.NewRedisClient(cfg.RedisURL)
	if err != nil {
		pool.Close()
		return fmt.Errorf("redis: %w", err)
	}

	defer func() {
		log.Println("closing redis connection")
		if err := redisClient.Close(); err != nil {
			log.Printf("redis close error: %v", err)
		}
		log.Println("closing postgres pool")
		pool.Close()
	}()

	userRepo := repository.NewUserRepository(pool)
	roleRepo := repository.NewRoleRepository(pool)
	permRepo := repository.NewPermissionRepository(pool)

	bootstrap.EnsureAdmin(ctx, bootstrap.AdminConfig{
		Email:    cfg.AdminEmail,
		Username: cfg.AdminUsername,
		Password: cfg.AdminPassword,
		Name:     cfg.AdminName,
	}, userRepo, roleRepo)

	authService := service.NewAuthService(cfg, userRepo, roleRepo, redisClient)
	profileService := service.NewProfileService(userRepo, roleRepo, permRepo)
	adminService := service.NewAdminService(userRepo, roleRepo, permRepo)

	authHandler := handler.NewAuthHandler(authService)
	profileHandler := handler.NewProfileHandler(profileService)
	adminHandler := handler.NewAdminHandler(adminService)
	authMW := middleware.NewAuthMiddleware(authService, adminService)

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	routes.Register(r, pool, redisClient, authHandler, profileHandler, adminHandler, authMW)

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	go func() {
		log.Printf("server listening on :%s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	log.Println("server stopped")
	return nil
}

