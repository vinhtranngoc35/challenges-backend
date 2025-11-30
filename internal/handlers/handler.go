package handlers

import (
	"challenges-backend/internal/models"
	"challenges-backend/internal/services/interface"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests and delegates business logic to services
type Handler struct {
	UserService serviceinterface.UserServiceInterface // Use interface for dependency injection
	FileService serviceinterface.FileServiceInterface  // Use interface for dependency injection
}

// NewHandler creates and returns a new Handler instance
// Accepts service interfaces for better testability and flexibility
func NewHandler(userService serviceinterface.UserServiceInterface, fileService serviceinterface.FileServiceInterface) *Handler {
	return &Handler{UserService: userService, FileService: fileService}
}

func (h *Handler) RegisterUser(c *gin.Context) {
	var req models.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data", "details": err.Error()})
		return
	}

	_, err := h.UserService.RegisterUser(&req)

	if err != nil {
		// Just pass error to context
		c.Error(err)
		return
	}

	// Return success response
	c.JSON(http.StatusCreated, gin.H{"message": "Registration successful!"})
}

// LoginUser handles POST /login request
func (h *Handler) LoginUser(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
		return
	}

	tokenRes, err := h.UserService.LoginUser(req.Username, req.Password)

	if err != nil {
		c.Error(err) // Pass error to Error Handler Middleware
		return
	}
	c.SetCookie(
		"refresh_token",       // Cookie name
		tokenRes.RefreshToken, // Value (Refresh Token)
		int(tokenRes.RefreshTokenExpiresAt.Unix()-time.Now().Unix()), // MaxAge: lifetime in seconds
		"/",   // Path: entire domain
		"",    // Domain (empty for local)
		false, // Secure: false (for HTTP local), should be true in production
		true,  // HttpOnly: TRUE - required to prevent JS access
	)
	c.JSON(http.StatusOK, gin.H{"access_token": tokenRes.AccessToken})
}

// RefreshToken handles POST /refresh request
func (h *Handler) RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")

	if err != nil {
		// Usually http.ErrNoCookie (Cookie doesn't exist or wasn't sent)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Refresh token not found or invalid"})
		return
	}

	tokenRes, err := h.UserService.RefreshToken(refreshToken)

	if err != nil {
		c.Error(err) // Pass error to Error Handler Middleware
		return
	}
	c.SetCookie(
		"refresh_token",       // Cookie name
		tokenRes.RefreshToken, // Value (Refresh Token)
		int(tokenRes.RefreshTokenExpiresAt.Unix()-time.Now().Unix()), // MaxAge: lifetime in seconds
		"/",   // Path: entire domain
		"",    // Domain (empty for local)
		false, // Secure: false (for HTTP local), should be true in production
		true,  // HttpOnly: TRUE - required to prevent JS access
	)
	c.JSON(http.StatusOK, gin.H{"access_token": tokenRes.AccessToken})
}

// UploadFile handles POST /upload request
func (h *Handler) UploadFile(c *gin.Context) {
	// 1. Get file from form field "data"
	log.Printf("Upload file %s\n", c.Request.RequestURI)
	file, err := c.FormFile("data")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File not found in field 'data'"})
		return
	}

	// 2. Get UserID from context (set by AuthMiddleware)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 3. Extract HTTP information from request
	clientIP := c.ClientIP() // Gets IP from X-Forwarded-For, X-Real-IP, or RemoteAddr
	userAgent := c.GetHeader("User-Agent")
	if userAgent == "" {
		userAgent = "Unknown" // Default if User-Agent header is missing
	}

	// 4. Call Service to process (pass HTTP information)
	metadata, err := h.FileService.UploadFile(file, userID.(uint), clientIP, userAgent)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Upload successful",
		"file":    metadata,
	})
}

// LogoutUser Handler
func (h *Handler) LogoutUser(c *gin.Context) {
	// Get UserID from context after AuthMiddleware has run
	userIDValue, exists := c.Get("userID")
	if !exists {
		// This should not happen if AuthMiddleware runs correctly
		c.JSON(http.StatusUnauthorized, gin.H{"error": "UserID not found in Context"})
		return
	}
	userID := userIDValue.(uint)

	// Call Service Layer to revoke token family
	if err := h.UserService.LogoutUser(userID); err != nil {
		// Handle error from Service Layer
		apiErr, ok := err.(*models.APIError)
		if ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": apiErr.Message})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "System error during logout"})
		return
	}

	// Return success
	c.JSON(http.StatusOK, gin.H{"message": "Logout successful. Refresh Token has been revoked."})
}
