package main

import (
	"challenges-backend/internal/config"
	"challenges-backend/internal/handlers"
	middlewares "challenges-backend/internal/middlewares"
	"challenges-backend/internal/repository"
	"challenges-backend/internal/services"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize DB Client
	dbClient := repository.NewDBClient(cfg)
	// dbClient.Migrate() // Ensure Migrate runs to create ForceReloginUntil field

	// 3. Initialize Service Layer (Inject DB Client AND Config)
	userService := services.NewUserService(dbClient, cfg)

	fileService := services.NewFileService(dbClient, cfg)

	// 4. Initialize Handler
	h := handlers.NewHandler(userService, fileService)

	// 5. Initialize Gin Router
	router := gin.Default()

	// Configure CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // In production should specify specific domain
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Use(middlewares.ErrorHandler()) // Error Handler Middleware

	// Serve "static/index.html" file when accessing "/"
	router.StaticFile("/", "assets/index.html")

	// Serve all files in "assets" directory
	router.Static("/assets", "./assets")

	// Public API (permitAll - no authentication required)
	router.POST("/register", h.RegisterUser)
	router.POST("/login", h.LoginUser)
	router.POST("/refresh", h.RefreshToken)

	// Protected API group (requires authentication)
	auth := router.Group("/auth")
	// Apply AuthMiddleware (Inject Config AND Repo)
	auth.Use(middlewares.AuthMiddleware(cfg, dbClient))
	{
		// Upload API - requires authentication
		auth.POST("/upload", h.UploadFile)
		// Logout API - requires authentication
		auth.POST("/logout", h.LogoutUser)
	}

	// 7. Run Server
	log.Printf("Server running on port :%s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Server stopped unexpectedly: %v", err)
	}
}
