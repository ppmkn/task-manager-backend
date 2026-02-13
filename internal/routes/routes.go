package routes

import (
	"study/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	healthHandler *handlers.HealthHandler,
	authHandler	  *handlers.AuthHandler,
	userHandler   *handlers.UserHandler,
) {
	// Health Check
	r.GET("/health", healthHandler.Health)
	r.GET("/ready", healthHandler.Readiness)

	// Auth
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	// User
	r.GET("/users", userHandler.GetAll)
	r.GET("/users/:id", userHandler.GetByID)
	r.GET("/users/login/:login", userHandler.GetByLogin)
	r.POST("/users", userHandler.Create)
	r.PUT("/users/:id", userHandler.Update)
	r.DELETE("/users/:id", userHandler.Delete)
}
