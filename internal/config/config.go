package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config contains all configuration variables needed for the application.
// We will read these values from .env file.
type Config struct {
	// Server configuration
	ServerPort string

	// Database configuration
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// Security configuration
	JWTSecret          string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
	MaxFileSize        int64
	AllowedFileTypes   []string
	StoragePath        string
}

// LoadConfig loads environment variables from .env file and returns Config structure.
func LoadConfig() *Config {
	// 1. Load .env file (if file not found, will continue to search in system environment)
	log.Println("Start to load config")
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using system environment variables.")
	}

	// 2. Read environment variables and assign to Config structure
	cfg := &Config{
		// Server
		ServerPort: getEnv("SERVER_PORT", "8080"),

		// Database
		DBHost:     getEnv("DB_HOST", "localhost"), // In Docker Compose, DB_HOST will be service name "db"
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "api_db"),

		// Security
		JWTSecret:          getEnv("JWT_SECRET", "mot_chuoi_bi_mat_mac_dinh_neu_khong_tim_thay"),
		AccessTokenExpiry:  getDurationEnv("ACCESS_TOKEN_EXPIRY", "15m"),
		RefreshTokenExpiry: getDurationEnv("REFRESH_TOKEN_EXPIRY", "7d"),
		MaxFileSize:        getInt64Env("MAX_FILE_SIZE", 8388608), // Default 8MB
		AllowedFileTypes:   getStringListEnv("ALLOWED_FILE_TYPES", "image/jpeg,image/png,image/gif"),
		StoragePath:        getEnv("STORAGE_PATH", "/tmp"),
	}

	// Validate JWT Secret security
	validateJWTSecret(cfg.JWTSecret)

	return cfg
}

// getEnv is a helper function to get environment variable value,
// if not found, returns default value (defaultValue).
func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		log.Printf("Loaded %s from environment: %s", key, value)
		return value
	}
	log.Printf("%s not found in environment, using default value: %s", key, defaultValue)
	return defaultValue
}

// getDurationEnv gets environment variable and converts to time.Duration
func getDurationEnv(key string, defaultValue string) time.Duration {
	log.Println("Getting duration environment variable: " + key)
	valueStr := getEnv(key, defaultValue)
	duration, err := time.ParseDuration(valueStr)
	if err != nil {
		log.Fatalf("Configuration error: %s is not a valid Duration format (e.g., 15m, 7h, 7d). Error: %v", key, err)
		return time.Minute * 15 // Return safe default value
	}
	log.Println("Loaded " + key + " value: " + duration.String())
	return duration
}

// getInt64Env gets environment variable and converts to int64
func getInt64Env(key string, defaultValue int64) int64 {
	log.Println("Getting int64 environment variable: " + key)
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseInt(valueStr, 10, 64)
	if err != nil {
		log.Printf("WARNING: %s is not a valid integer (int64) format. Using default: %d", key, defaultValue)
		return defaultValue
	}
	log.Printf("Loaded %s value: %d", key, value)
	return value
}

// getStringListEnv gets environment variable and splits into []string slice
func getStringListEnv(key string, defaultValue string) []string {
	log.Println("Getting string list environment variable: " + key)
	valueStr := getEnv(key, defaultValue)
	// Remove whitespace and split by comma
	list := strings.Split(valueStr, ",")
	var result []string
	for _, item := range list {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// validateJWTSecret checks if JWT secret is secure enough
// Logs a warning if default secret is used (should be changed in production)
func validateJWTSecret(secret string) {
	if secret == "" {
		log.Fatal("JWT_SECRET cannot be empty. Please set a secure secret in .env file.")
	}
	if secret == "mot_chuoi_bi_mat_mac_dinh_neu_khong_tim_thay" {
		log.Println("WARNING: Using default JWT_SECRET. Please change it in production!")
	}
	if len(secret) < 32 {
		log.Println("WARNING: JWT_SECRET is too short (recommended: at least 32 characters).")
	}
}
