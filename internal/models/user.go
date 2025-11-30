package models

import "time"

// User contains user information and ForceRelogin flag
type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"uniqueIndex;not null" json:"username"`
	Password string `gorm:"not null" json:"-"`

	// ForceReloginUntil is used to immediately revoke access tokens
	// If a token was issued before this timestamp, it is considered invalid
	ForceReloginUntil time.Time `gorm:"default:'1970-01-01 00:00:00'" json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserToken is a separate table to manage refresh tokens with family tracking
type UserToken struct {
	ID               uint      `gorm:"primaryKey"`
	UserID           uint      `gorm:"index;not null"`
	FamilyID         string    `gorm:"index;not null"` // Token family identifier (UUID) for security tracking
	RefreshTokenHash string    `gorm:"not null"`
	IsUsed           bool      `gorm:"default:false"` // Whether this token has been used (for reuse detection)
	ExpiresAt        time.Time `gorm:"not null"`      // Expiration time of this refresh token
	CreatedAt        time.Time
}

// RegisterRequest is the structure used to receive data from client
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"` // Minimum password length: 6 characters
}

// LoginRequest is the structure used for authentication requests
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type TokenResponse struct {
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
}
