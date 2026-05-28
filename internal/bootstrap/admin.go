package bootstrap

import (
	"context"
	"errors"
	"log"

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
	if cfg.Email == "" || cfg.Password == "" {
		return
	}

	existing, err := userRepo.GetByEmail(ctx, cfg.Email)
	if err == nil {
		if err := roleRepo.AssignRoleByName(ctx, existing.UserID, models.RoleAdmin); err != nil {
			log.Printf("bootstrap admin role: %v", err)
		}
		return
	}
	if !errors.Is(err, repository.ErrUserNotFound) {
		log.Printf("bootstrap admin lookup: %v", err)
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
		log.Printf("bootstrap admin hash: %v", err)
		return
	}

	user := &models.User{
		Name:     name,
		Email:    cfg.Email,
		Username: username,
		Password: string(hash),
	}
	if err := userRepo.Create(ctx, user); err != nil {
		log.Printf("bootstrap admin create: %v", err)
		return
	}
	if err := roleRepo.AssignRoleByName(ctx, user.UserID, models.RoleAdmin); err != nil {
		log.Printf("bootstrap admin role assign: %v", err)
		return
	}
	log.Printf("bootstrap admin user created: %s", cfg.Email)
}
