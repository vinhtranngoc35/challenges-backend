package middlewares

import (
	"challenges-backend/internal/config"
	"challenges-backend/internal/repository/interface"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

// AuthMiddleware checks JWT and ForceRelogin flag
// Accepts Repository interface for dependency injection and testability
func AuthMiddleware(cfg *config.Config, repo repointerface.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
			c.Abort()
			return
		}

		// Check Bearer token format
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be in format 'Bearer <token>'"})
			c.Abort()
			return
		}

		// Get token string
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(cfg.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Access Token invalid or expired"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || claims["user_id"] == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error parsing user information."})
			c.Abort()
			return
		}

		// --- 1. GET USER INFO FROM DB (Required for ForceRelogin check) ---
		// user_id is usually float64 in MapClaims, need to convert
		userID, ok := claims["user_id"].(float64)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID error."})
			c.Abort()
			return
		}

		user, err := repo.FindUserByID(uint(userID))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// User doesn't exist (deleted?)
				c.JSON(http.StatusUnauthorized, gin.H{"error": "User does not exist."})
			} else {
				// DB error
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking DB status."})
			}
			c.Abort()
			return
		}

		// --- 2. CHECK FORCE_RELOGIN FLAG ---
		// Get token issued time (Issued At)
		iatFloat, _ := claims["iat"].(float64)
		tokenIssuedAt := time.Unix(int64(iatFloat), 0)

		if user.ForceReloginUntil.After(tokenIssuedAt) {
			// If force relogin time is GREATER than token issued time,
			// this token has been revoked.
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Login session has been revoked. Please login again."})
			c.Abort()
			return
		}

		// --- 3. PASS ---
		c.Set("userID", uint(userID))
		c.Next()
	}
}
