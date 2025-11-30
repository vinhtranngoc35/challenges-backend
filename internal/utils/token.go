package utils

import (
	"challenges-backend/internal/config"
	"challenges-backend/internal/models"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateAccessToken creates a short-lived JWT
func GenerateAccessToken(user *models.User, cfg *config.Config) (string, error) {
	log.Printf("Generating access token for user %s AccessTokenExpiry %d", user.Username, cfg.AccessTokenExpiry)
	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"iat":      time.Now().Unix(), // Issued At: Time when token was issued
		"exp":      time.Now().Add(cfg.AccessTokenExpiry).Unix(),
	})

	tokenString, err := claims.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return "", errors.New("Error creating Access Token")
	}
	return tokenString, nil
}

// GenerateRefreshToken creates a long random string
func GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// HashRefreshToken uses SHA-256 to create a fixed hash
func HashRefreshToken(token string) string {
	hasher := sha256.New()
	hasher.Write([]byte(token))
	return hex.EncodeToString(hasher.Sum(nil))
}
