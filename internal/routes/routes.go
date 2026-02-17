package routes

import (
	"github.com/ppmkn/task-manager-backend/internal/handlers"
	"github.com/ppmkn/task-manager-backend/internal/middleware"
	"github.com/ppmkn/task-manager-backend/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	healthHandler *handlers.HealthHandler,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	jwtService *service.JWTService,
) {
	// Health Check
	r.GET("/health", healthHandler.Health)
	r.GET("/ready", healthHandler.Readiness)

	// Auth
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)
	r.POST("/refresh", authHandler.Refresh)

	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(jwtService))
	{
		// Auth
		protected.POST("/logout", authHandler.Logout)
		protected.POST("/logout-all", authHandler.LogoutAll)
		// Users
		protected.GET("/users", userHandler.GetAll)
		protected.GET("/users/:id", userHandler.GetByID)
	}

	adminProtected := r.Group("/api")
	adminProtected.Use(middleware.AuthMiddleware(jwtService), middleware.RequireRole("admin"))
	{
		// Users
		adminProtected.GET("/users/login/:login", userHandler.GetByLogin)
		adminProtected.POST("/users", userHandler.Create)
		adminProtected.PUT("/users/:id", userHandler.Update)
		adminProtected.DELETE("/users/:id", userHandler.Delete)
	}
}
