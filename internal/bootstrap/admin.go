package bootstrap

import (
	"context"
	"errors"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
	"onboarding-service/internal/models"
	"onboarding-service/internal/repository"
)

type AdminConfig struct {
	Email    string
	Username string
	Password string
	Name     string
}

func EnsureAdmin(ctx context.Context, cfg AdminConfig, userRepo *repository.UserRepository, roleRepo *repository.RoleRepository) {
	log := slog.Default().With("component", "bootstrap")

	if cfg.Email == "" || cfg.Password == "" {
		log.Debug("admin bootstrap skipped", "reason", "email or password not configured")
		return
	}

	existing, err := userRepo.GetByEmail(ctx, cfg.Email)
	if err == nil {
		if err := roleRepo.AssignRoleByName(ctx, existing.UserID, models.RoleAdmin); err != nil {
			log.Warn("failed to assign admin role to existing user", "email", cfg.Email, "error", err)
		} else {
			log.Debug("admin user already exists", "email", cfg.Email)
		}
		return
	}
	if !errors.Is(err, repository.ErrUserNotFound) {
		log.Error("admin bootstrap lookup failed", "email", cfg.Email, "error", err)
		return
	}

	username := cfg.Username
	if username == "" {
		username = "admin"
	}
	name := cfg.Name
	if name == "" {
		name = "Admin"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("admin bootstrap password hash failed", "error", err)
		return
	}

	user := &models.User{
		Name:     name,
		Email:    cfg.Email,
		Username: username,
		Password: string(hash),
	}
	if err := userRepo.Create(ctx, user); err != nil {
		log.Error("admin bootstrap create failed", "email", cfg.Email, "error", err)
		return
	}
	if err := roleRepo.AssignRoleByName(ctx, user.UserID, models.RoleAdmin); err != nil {
		log.Error("admin bootstrap role assign failed", "email", cfg.Email, "user_id", user.UserID, "error", err)
		return
	}
	log.Info("bootstrap admin user created", "email", cfg.Email, "user_id", user.UserID)
}
