package serviceinterface

import "challenges-backend/internal/models"

// UserServiceInterface defines the contract for user-related business logic
// This interface allows for easy testing and dependency injection
type UserServiceInterface interface {
	// RegisterUser creates a new user account
	RegisterUser(req *models.RegisterRequest) (*models.User, error)

	// LoginUser authenticates a user and returns access/refresh tokens
	LoginUser(username, password string) (*models.TokenResponse, error)

	// RefreshToken generates new tokens using a refresh token
	RefreshToken(incomingRefreshToken string) (*models.TokenResponse, error)

	// LogoutUser revokes all tokens for a user
	LogoutUser(userID uint) error
}

