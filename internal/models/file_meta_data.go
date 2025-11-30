package models

import "time"

// FileMetadata stores file upload information including HTTP metadata
type FileMetadata struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	FileName    string    `json:"file_name"`    // Original filename
	ContentType string    `json:"content_type"` // MIME type (e.g., image/jpeg)
	Size        int64     `json:"size"`         // File size in bytes
	Path        string    `json:"path"`         // Server storage path
	UploadedBy  uint      `json:"uploaded_by"`  // User ID who uploaded the file
	// HTTP information
	ClientIP    string    `json:"client_ip"`    // Client IP address
	UserAgent   string    `json:"user_agent"`   // User-Agent header
	CreatedAt   time.Time `json:"created_at"`
}
