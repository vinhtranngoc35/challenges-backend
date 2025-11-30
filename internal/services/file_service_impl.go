package services

import (
	"challenges-backend/internal/models"
	"strings"
	"time"

	"challenges-backend/internal/config"
	"challenges-backend/internal/repository/interface"
	"challenges-backend/internal/services/interface"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	// ...

	"github.com/google/uuid"
)

type FileService struct {
	Repo repointerface.Repository // Use interface instead of concrete type
	Cfg  *config.Config
}

// NewFileService creates a new FileService instance
// Accepts Repository interface for dependency injection
func NewFileService(repo repointerface.Repository, cfg *config.Config) *FileService {
	return &FileService{Repo: repo, Cfg: cfg}
}

// Ensure FileService implements FileServiceInterface at compile time
var _ serviceinterface.FileServiceInterface = (*FileService)(nil)

// UploadFile processes file upload with validation and saves metadata including HTTP information
// clientIP and userAgent are extracted from HTTP request headers
func (s *FileService) UploadFile(fileHeader *multipart.FileHeader, userID uint, clientIP, userAgent string) (*models.FileMetadata, error) {
	// 1. Validate Size (from Config)
	if fileHeader.Size > s.Cfg.MaxFileSize {
		// Convert bytes to MB for user-friendly message
		maxMB := float64(s.Cfg.MaxFileSize) / 1024.0 / 1024.0
		return nil, fmt.Errorf("file too large (limit %.1fMB)", maxMB)
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// 2. Validate Content-Type (from Config)
	buff := make([]byte, 512)
	_, err = src.Read(buff)
	if err != nil && err != io.EOF {
		return nil, err
	}

	fileType := http.DetectContentType(buff)

	// Check if fileType is in AllowedFileTypes list
	isAllowed := false
	for _, allowedType := range s.Cfg.AllowedFileTypes {
		if fileType == allowedType {
			isAllowed = true
			break
		}
	}

	if !isAllowed {
		return nil, fmt.Errorf("file type '%s' not allowed. Only allowed: %s", fileType, strings.Join(s.Cfg.AllowedFileTypes, ", "))
	}

	// Reset read pointer
	_, err = src.Seek(0, 0)
	if err != nil {
		return nil, err
	}

	// 3. Save file to directory (from Config)
	extension := filepath.Ext(fileHeader.Filename)
	newFileName := uuid.NewString() + extension
	dstPath := filepath.Join(s.Cfg.StoragePath, newFileName) // Use s.Cfg.StoragePath

	dst, err := os.Create(dstPath)
	if err != nil {
		return nil, errors.New("system error: cannot create temporary file")
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return nil, errors.New("system error: cannot save file")
	}

	// 5. Save Metadata to DB (including HTTP information)
	metadata := models.FileMetadata{
		FileName:    fileHeader.Filename, // Original name
		ContentType: fileType,
		Size:        fileHeader.Size,
		Path:        dstPath,
		UploadedBy:  userID,
		ClientIP:    clientIP,    // Client IP address from request
		UserAgent:   userAgent,   // User-Agent header from request
		CreatedAt:   time.Now(),
	}

	if err := s.Repo.CreateFileMetadata(&metadata); err != nil {
		// If DB error, delete saved temporary file for cleanup
		os.Remove(dstPath)
		return nil, errors.New("database error: cannot save metadata")
	}

	return &metadata, nil
}

