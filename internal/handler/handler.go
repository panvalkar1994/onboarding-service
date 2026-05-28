package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"onboarding-service/internal/authredirect"
	"onboarding-service/internal/dto"
	"onboarding-service/internal/logging"
	"onboarding-service/internal/middleware"
	"onboarding-service/internal/repository"
	"onboarding-service/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Signup(c *gin.Context) {
	var req dto.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	resp, err := h.authService.Signup(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, repository.ErrUserExists) {
			c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "email or username already exists"})
			return
		}
		if errors.Is(err, authredirect.ErrInvalidRedirectURI) {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "redirect_uri is not allowed"})
			return
		}
		logging.LogHandlerError(c, "signup failed", err, "email", req.Email)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid email or password"})
			return
		}
		if errors.Is(err, authredirect.ErrInvalidRedirectURI) {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "redirect_uri is not allowed"})
			return
		}
		logging.LogHandlerError(c, "login failed", err, "email", req.Email)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to login"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	token := extractToken(c.GetHeader("Authorization"))
	if token == "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "missing token"})
		return
	}
	if err := h.authService.Logout(c.Request.Context(), token); err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid token"})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "logged out successfully"})
}

func extractToken(header string) string {
	const prefix = "Bearer "
	if len(header) > len(prefix) && header[:len(prefix)] == prefix {
		return header[len(prefix):]
	}
	return ""
}

type ProfileHandler struct {
	profileService *service.ProfileService
}

func NewProfileHandler(profileService *service.ProfileService) *ProfileHandler {
	return &ProfileHandler{profileService: profileService}
}

func (h *ProfileHandler) GetRoleProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized"})
		return
	}

	profile, err := h.profileService.GetRoleProfile(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "user not found"})
			return
		}
		logging.LogHandlerError(c, "get profile failed", err, "user_id", userID)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to fetch profile"})
		return
	}

	c.JSON(http.StatusOK, profile)
}

type AdminHandler struct {
	adminService *service.AdminService
}

func NewAdminHandler(adminService *service.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	users, err := h.adminService.ListUsers(c.Request.Context())
	if err != nil {
		logging.LogHandlerError(c, "list users failed", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to list users"})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *AdminHandler) GetUser(c *gin.Context) {
	userID, err := parseUserID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid user id"})
		return
	}

	profile, err := h.adminService.GetUser(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "user not found"})
			return
		}
		logging.LogHandlerError(c, "get user failed", err, "user_id", userID)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to fetch user"})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (h *AdminHandler) AssignRoles(c *gin.Context) {
	userID, err := parseUserID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid user id"})
		return
	}

	var req dto.AssignRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	if err := h.adminService.AssignRoles(c.Request.Context(), userID, req.RoleIDs); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "user not found"})
			return
		}
		if errors.Is(err, repository.ErrRoleNotFound) {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "one or more roles not found"})
			return
		}
		logging.LogHandlerError(c, "assign roles failed", err, "user_id", userID, "role_ids", req.RoleIDs)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to assign roles"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "roles updated successfully"})
}

func (h *AdminHandler) ListRoles(c *gin.Context) {
	roles, err := h.adminService.ListRoles(c.Request.Context())
	if err != nil {
		logging.LogHandlerError(c, "list roles failed", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to list roles"})
		return
	}
	c.JSON(http.StatusOK, roles)
}

func (h *AdminHandler) ListPermissions(c *gin.Context) {
	perms, err := h.adminService.ListPermissions(c.Request.Context())
	if err != nil {
		logging.LogHandlerError(c, "list permissions failed", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to list permissions"})
		return
	}
	c.JSON(http.StatusOK, perms)
}

func parseUserID(id string) (int64, error) {
	return strconv.ParseInt(id, 10, 64)
}
