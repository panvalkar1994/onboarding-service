package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"onboarding-service/internal/handler"
	"onboarding-service/internal/middleware"
	"onboarding-service/internal/models"
)

func Register(r *gin.Engine, pool *pgxpool.Pool, redisClient *redis.Client, authHandler *handler.AuthHandler, profileHandler *handler.ProfileHandler, adminHandler *handler.AdminHandler, authMW *middleware.AuthMiddleware) {
	r.Static("/static", "./web/static")
	r.GET("/", func(c *gin.Context) { c.Redirect(302, "/login") })
	r.GET("/login", func(c *gin.Context) { c.File("./web/login.html") })
	r.GET("/signup", func(c *gin.Context) { c.File("./web/signup.html") })
	r.GET("/profile", func(c *gin.Context) { c.File("./web/profile.html") })

	r.GET("/health", handler.Health)
	r.GET("/ready", handler.Readiness(pool, redisClient))

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/signup", authHandler.Signup)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authMW.RequireAuth(), authHandler.Logout)
		}

		protected := v1.Group("")
		protected.Use(authMW.RequireAuth())
		{
			protected.GET("/profile", profileHandler.GetRoleProfile)
		}

		admin := v1.Group("/admin")
		admin.Use(authMW.RequireAuth())
		{
			admin.GET("/users",
				authMW.RequirePermission("user", models.ActionRead),
				adminHandler.ListUsers)
			admin.GET("/users/:id",
				authMW.RequirePermission("user", models.ActionRead),
				adminHandler.GetUser)
			admin.PUT("/users/:id/roles",
				authMW.RequirePermission("user", models.ActionUpdate),
				adminHandler.AssignRoles)
			admin.GET("/roles",
				authMW.RequirePermission("role", models.ActionRead),
				adminHandler.ListRoles)
			admin.GET("/permissions",
				authMW.RequirePermission("permission", models.ActionRead),
				adminHandler.ListPermissions)
		}
	}
}

