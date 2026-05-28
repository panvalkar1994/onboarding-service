package server

import (
	"context"
	"fmt"
	"log/slog"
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
	"onboarding-service/internal/logging"
	"onboarding-service/internal/middleware"
	"onboarding-service/internal/repository"
	"onboarding-service/internal/routes"
	"onboarding-service/internal/service"
)

func Run(ctx context.Context, cfg *config.Config, autoMigrate bool) error {
	log := slog.Default().With("component", "server")

	if autoMigrate {
		log.Info("running database migrations")
		if err := database.MigrateUp(cfg.DatabaseURL, cfg.MigrationsPath); err != nil {
			return fmt.Errorf("run migrations: %w", err)
		}
		log.Info("database migrations complete")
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
		log.Info("closing redis connection")
		if err := redisClient.Close(); err != nil {
			log.Error("redis close failed", "error", err)
		}
		log.Info("closing postgres pool")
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

	r := gin.New()
	r.Use(logging.GinMiddleware(), logging.GinRecovery())
	routes.Register(r, pool, redisClient, authHandler, profileHandler, adminHandler, authMW)

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	go func() {
		log.Info("server listening", "addr", ":"+cfg.ServerPort, "environment", cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server listen failed", "error", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	sig := <-stop
	log.Info("shutdown signal received", "signal", sig.String())

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	log.Info("server stopped")
	return nil
}

