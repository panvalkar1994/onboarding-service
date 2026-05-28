package service

import (
	"context"
	"errors"
	"fmt"

	"onboarding-service/internal/models"
	"onboarding-service/internal/repository"
)

type ProfileService struct {
	userRepo       *repository.UserRepository
	roleRepo       *repository.RoleRepository
	permissionRepo *repository.PermissionRepository
}

func NewProfileService(userRepo *repository.UserRepository, roleRepo *repository.RoleRepository, permissionRepo *repository.PermissionRepository) *ProfileService {
	return &ProfileService{userRepo: userRepo, roleRepo: roleRepo, permissionRepo: permissionRepo}
}

func (s *ProfileService) GetRoleProfile(ctx context.Context, userID int64) (*models.RoleProfile, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.Password = ""

	roles, err := s.roleRepo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get roles: %w", err)
	}
	if roles == nil {
		roles = []models.Role{}
	}

	permissions, err := s.permissionRepo.GetUserPermissions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get permissions: %w", err)
	}
	if permissions == nil {
		permissions = []models.Permission{}
	}

	return &models.RoleProfile{
		User:        *user,
		Roles:       roles,
		Permissions: permissions,
	}, nil
}

type AdminService struct {
	userRepo       *repository.UserRepository
	roleRepo       *repository.RoleRepository
	permissionRepo *repository.PermissionRepository
}

func NewAdminService(userRepo *repository.UserRepository, roleRepo *repository.RoleRepository, permissionRepo *repository.PermissionRepository) *AdminService {
	return &AdminService{userRepo: userRepo, roleRepo: roleRepo, permissionRepo: permissionRepo}
}

func (s *AdminService) ListUsers(ctx context.Context) ([]models.UserWithRoles, error) {
	users, err := s.userRepo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]models.UserWithRoles, 0, len(users))
	for _, user := range users {
		roles, err := s.roleRepo.GetUserRoles(ctx, user.UserID)
		if err != nil {
			return nil, fmt.Errorf("get roles for user %d: %w", user.UserID, err)
		}
		if roles == nil {
			roles = []models.Role{}
		}
		result = append(result, models.UserWithRoles{User: user, Roles: roles})
	}
	return result, nil
}

func (s *AdminService) GetUser(ctx context.Context, userID int64) (*models.RoleProfile, error) {
	profileSvc := NewProfileService(s.userRepo, s.roleRepo, s.permissionRepo)
	return profileSvc.GetRoleProfile(ctx, userID)
}

func (s *AdminService) AssignRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return err
	}
	if err := s.roleRepo.AssignRolesToUser(ctx, userID, roleIDs); err != nil {
		if errors.Is(err, repository.ErrRoleNotFound) {
			return err
		}
		return fmt.Errorf("assign roles: %w", err)
	}
	return nil
}

func (s *AdminService) ListRoles(ctx context.Context) ([]models.Role, error) {
	roles, err := s.roleRepo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		return []models.Role{}, nil
	}
	return roles, nil
}

func (s *AdminService) ListPermissions(ctx context.Context) ([]models.Permission, error) {
	perms, err := s.permissionRepo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if perms == nil {
		return []models.Permission{}, nil
	}
	return perms, nil
}

func (s *AdminService) HasPermission(ctx context.Context, userID int64, entity, action string) (bool, error) {
	isAdmin, err := s.roleRepo.UserHasRole(ctx, userID, models.RoleAdmin)
	if err != nil {
		return false, err
	}
	if isAdmin {
		return true, nil
	}
	return s.permissionRepo.UserHasPermission(ctx, userID, entity, action)
}
