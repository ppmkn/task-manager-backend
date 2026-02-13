package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"study/internal/db"
	"study/internal/handlers"
	"study/internal/repository"
	"study/internal/routes"
	"study/internal/service"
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
	//taskRepo := repository.NewTaskRepository(pool)

	authService := service.NewAuthService(userRepo)
	userService := service.NewUserService(userRepo)
	// taskService := service.NewTaskService(taskRepo)

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	// taskHandler := handlers.NewTaskHandler(taskService)
	healthHandler := handlers.NewHealthHandler(pool)

	// Инициализация роутов
	r := gin.Default()
	routes.SetupRoutes(r, healthHandler, authHandler, userHandler)

	// Конфигурация сервера
	srv := &http.Server{
		Addr:              ":8080",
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
