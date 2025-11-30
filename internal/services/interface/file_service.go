package serviceinterface

import (
	"challenges-backend/internal/models"
	"mime/multipart"
)

// FileServiceInterface defines the contract for file-related business logic
// This interface allows for easy testing and dependency injection
type FileServiceInterface interface {
	// UploadFile processes file upload with validation and saves metadata
	// clientIP and userAgent are extracted from HTTP request headers
	UploadFile(fileHeader *multipart.FileHeader, userID uint, clientIP, userAgent string) (*models.FileMetadata, error)
}

