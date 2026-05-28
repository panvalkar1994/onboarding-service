package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"onboarding-service/internal/dto"
	"onboarding-service/internal/logging"
	"onboarding-service/internal/service"
)

const ContextUserIDKey = "user_id"

type AuthMiddleware struct {
	authService  *service.AuthService
	adminService *service.AdminService
}

func NewAuthMiddleware(authService *service.AuthService, adminService *service.AdminService) *AuthMiddleware {
	return &AuthMiddleware{authService: authService, adminService: adminService}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c.GetHeader("Authorization"))
		if token == "" {
			logging.FromGin(c).Debug("auth rejected", "reason", "missing_bearer_token")
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "missing or invalid authorization header"})
			return
		}

		claims, err := m.authService.ValidateToken(c.Request.Context(), token)
		if err != nil {
			logging.FromGin(c).Debug("auth rejected", "reason", "invalid_token", "error", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid or expired token"})
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Next()
	}
}

func (m *AuthMiddleware) RequirePermission(entity, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get(ContextUserIDKey)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized"})
			return
		}

		uid := userID.(int64)
		allowed, err := m.adminService.HasPermission(c.Request.Context(), uid, entity, action)
		if err != nil {
			logging.FromGin(c).Error("permission check failed",
				"user_id", uid,
				"entity", entity,
				"action", action,
				"error", err,
			)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to check permissions"})
			return
		}
		if !allowed {
			logging.FromGin(c).Warn("permission denied",
				"user_id", uid,
				"entity", entity,
				"action", action,
			)
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "insufficient permissions"})
			return
		}
		c.Next()
	}
}

func extractBearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func GetUserID(c *gin.Context) (int64, bool) {
	v, ok := c.Get(ContextUserIDKey)
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}
