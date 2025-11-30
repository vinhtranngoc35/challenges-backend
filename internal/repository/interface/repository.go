package repointerface

import (
	"challenges-backend/internal/models"
	"time"
)

// Repository defines the interface for database operations
// This allows for easy testing with mock implementations
type Repository interface {
	// User operations
	CreateUser(user *models.User) error
	FindUserByUsername(username string) (*models.User, error)
	FindUserByID(userID uint) (*models.User, error)
	SetUserForceRelogin(userID uint, t time.Time) error

	// Token operations
	CreateUserToken(token *models.UserToken) error
	FindUserTokenByHash(hash string) (*models.UserToken, error)
	UpdateTokenUsed(id uint) error
	RevokeTokenFamily(familyID string) error
	FindLatestUnusedTokenByUserID(userID uint) (*models.UserToken, error)

	// File operations
	CreateFileMetadata(file *models.FileMetadata) error
}

