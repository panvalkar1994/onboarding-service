package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"onboarding-service/internal/authredirect"
	"onboarding-service/internal/config"
	"onboarding-service/internal/dto"
	"onboarding-service/internal/models"
	"onboarding-service/internal/repository"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrTokenBlacklisted   = errors.New("token has been revoked")
)

type AuthService struct {
	cfg      *config.Config
	userRepo *repository.UserRepository
	roleRepo *repository.RoleRepository
	redis    *redis.Client
}

func NewAuthService(cfg *config.Config, userRepo *repository.UserRepository, roleRepo *repository.RoleRepository, redis *redis.Client) *AuthService {
	return &AuthService{cfg: cfg, userRepo: userRepo, roleRepo: roleRepo, redis: redis}
}

type jwtClaims struct {
	UserID   int64  `json:"user_id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func (s *AuthService) Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Username: req.Username,
		Password: string(hash),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrUserExists) {
			return nil, err
		}
		return nil, err
	}

	if err := s.roleRepo.AssignDefaultRole(ctx, user.UserID, models.RoleUser); err != nil {
		return nil, err
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	return s.buildAuthResponse(user, token, req.RedirectURI, req.State)
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	return s.buildAuthResponse(user, token, req.RedirectURI, req.State)
}

func (s *AuthService) buildAuthResponse(user *models.User, token, redirectURI, state string) (*dto.AuthResponse, error) {
	resp := &dto.AuthResponse{
		Token: token,
		User:  toUserResponse(user),
	}
	if redirectURI == "" {
		return resp, nil
	}

	target, err := authredirect.Validate(redirectURI, s.cfg.AllowedRedirectHosts)
	if err != nil {
		return nil, err
	}
	resp.RedirectURL = authredirect.BuildCallback(target, token, state)
	return resp, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, tokenString string) (*jwtClaims, error) {
	if blacklisted, _ := s.redis.Exists(ctx, tokenBlacklistKey(tokenString)).Result(); blacklisted > 0 {
		return nil, ErrTokenBlacklisted
	}

	token, err := jwt.ParseWithClaims(tokenString, &jwtClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidCredentials
	}

	claims, ok := token.Claims.(*jwtClaims)
	if !ok {
		return nil, ErrInvalidCredentials
	}
	return claims, nil
}

func (s *AuthService) Logout(ctx context.Context, tokenString string) error {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil && !errors.Is(err, ErrTokenBlacklisted) {
		return err
	}
	if claims == nil {
		return nil
	}

	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return nil
	}
	return s.redis.Set(ctx, tokenBlacklistKey(tokenString), "1", ttl).Err()
}

func (s *AuthService) generateToken(user *models.User) (string, error) {
	now := time.Now()
	claims := jwtClaims{
		UserID:   user.UserID,
		Email:    user.Email,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", user.UserID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.JWTExpiry)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func tokenBlacklistKey(token string) string {
	return "blacklist:" + token
}

func toUserResponse(user *models.User) dto.UserResponse {
	return dto.UserResponse{
		UserID:   user.UserID,
		Name:     user.Name,
		Email:    user.Email,
		Username: user.Username,
	}
}
