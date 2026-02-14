package main

import (
	"context"
	"github.com/ppmkn/task-manager-backend/internal/db"
	"github.com/ppmkn/task-manager-backend/internal/handlers"
	"github.com/ppmkn/task-manager-backend/internal/repository"
	"github.com/ppmkn/task-manager-backend/internal/routes"
	"github.com/ppmkn/task-manager-backend/internal/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Загрузка .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Подключение к БД
	pool := db.Connect()
	defer pool.Close()

	// Инициализация слоев (repo, service, handler)
	userRepo := repository.NewUserRepository(pool)
	tokenRepo := repository.NewTokenRepository(pool)
	//taskRepo := repository.NewTaskRepository(pool)

	jwtService := service.NewJWTService()
	authService := service.NewAuthService(userRepo, tokenRepo, jwtService)
	userService := service.NewUserService(userRepo)
	// taskService := service.NewTaskService(taskRepo)

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	// taskHandler := handlers.NewTaskHandler(taskService)
	healthHandler := handlers.NewHealthHandler(pool)

	// Инициализация роутов
	r := gin.Default()
	routes.SetupRoutes(r, healthHandler, authHandler, userHandler, jwtService)

	// Порт из env, по умолчанию 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}
