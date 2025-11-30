package middlewares

import (
	"challenges-backend/internal/models"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandler is a common Middleware to handle API errors
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Run next Handler
		c.Next()

		// 2. Check errors after Handler has run
		if len(c.Errors) > 0 {
			// Get first error
			err := c.Errors[0].Err

			// 3. Handle Custom APIError
			var apiErr *models.APIError
			if errors.As(err, &apiErr) {
				c.JSON(apiErr.Code, gin.H{"error": apiErr.Message})
				c.Abort() // Stop further processing
				return
			}

			// 4. Handle other standard Golang errors (Internal Server Error)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unknown system error"})
			c.Abort()
		}
	}
}
