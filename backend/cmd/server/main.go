package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/config"
	"github.com/JubMatrix/school-managment-system/backend/internal/database"
	"github.com/JubMatrix/school-managment-system/backend/internal/handlers"
	"github.com/JubMatrix/school-managment-system/backend/internal/middleware"
	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/services"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to the database
	pool, err := database.Connect(cfg.DBURL())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("Connected to database successfully")

	// Wire dependencies
	userRepo := repository.NewUserRepository(pool)
	authService := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiryHrs)
	authHandler := handlers.NewAuthHandler(authService)
	loginLimiter := middleware.NewRateLimiter(20, time.Minute)

	// Set up Gin router
	router := gin.Default()

	// Request body size limit (1 MB for API payloads, 10 MB for multipart)
	router.MaxMultipartMemory = 10 << 20
	router.Use(middleware.BodySizeLimit(1 << 20))

	// CORS configuration — allow frontend origin only
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", handlers.HealthCheck)

		auth := v1.Group("/auth")
		{
			auth.POST("/login", loginLimiter.Middleware(), authHandler.Login)

			protected := auth.Group("")
			protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
			{
				protected.GET("/me", authHandler.Me)
				protected.PUT("/change-password", authHandler.ChangePassword)
				protected.POST("/register", middleware.RequireRoles(models.RoleAdmin), authHandler.Register)
			}
		}
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:           ":" + cfg.AppPort,
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}
