package repository

import (
	"challenges-backend/internal/config"
	"challenges-backend/internal/models"
	repointerface "challenges-backend/internal/repository/interface"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DBClient is a structure containing GORM connection client
// It implements repointerface.Repository interface
type DBClient struct {
	DB *gorm.DB
}

// Ensure DBClient implements Repository interface at compile time
var _ repointerface.Repository = (*DBClient)(nil)

// NewDBClient creates and returns a new DBClient instance
func NewDBClient(cfg *config.Config) *DBClient {
	// 1. Define new Logger
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // Use Go's standard logger to print to console
		logger.Config{
			// Log detail level:
			// logger.Silent: Disable log
			// logger.Error: Log errors only
			// logger.Warn: Log errors and warnings
			// logger.Info: Log everything (including INSERT, UPDATE, DELETE, SELECT)
			SlowThreshold:             time.Second, // Log queries slower than 1 second
			IgnoreRecordNotFoundError: true,        // Ignore "record not found" error
			Colorful:                  true,        // Add color to log (optional)
		},
	)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Ho_Chi_Minh",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		log.Fatalf("Cannot connect to PostgreSQL: %v", err)
	}

	// Automatically create tables if they don't exist (Migration)
	err = db.AutoMigrate(&models.User{}, &models.UserToken{}, &models.FileMetadata{})
	if err != nil {
		log.Fatalf("Cannot auto migrate User table: %v", err)
	}

	fmt.Println("Successfully connected to DB and AutoMigrate completed.")
	return &DBClient{DB: db}
}

// CreateUser saves a new user to database
func (client *DBClient) CreateUser(user *models.User) error {
	// GORM will automatically set CreatedAt, UpdatedAt fields
	result := client.DB.Create(user)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// FindUserByUsername searches for user by Username
func (client *DBClient) FindUserByUsername(username string) (*models.User, error) {
	var user models.User
	result := client.DB.Where("username = ?", username).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// SaveRefreshTokenHash saves refresh token hash to DB
func (client *DBClient) SaveRefreshTokenHash(userID uint, hash string) error {
	result := client.DB.Model(&models.User{}).Where("id = ?", userID).Update("refresh_token_hash", hash)
	return result.Error
}

// FindUserByRefreshTokenHash finds user by refresh token hash
func (client *DBClient) FindUserByRefreshTokenHash(hash string) (*models.User, error) {
	var user models.User
	result := client.DB.Where("refresh_token_hash = ?", hash).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// FindUserByID finds user by ID (Required for Auth Middleware)
func (client *DBClient) FindUserByID(userID uint) (*models.User, error) {
	var user models.User
	result := client.DB.First(&user, userID)
	return &user, result.Error
}

// SetUserForceRelogin sets ForceRelogin time for User
func (client *DBClient) SetUserForceRelogin(userID uint, t time.Time) error {
	result := client.DB.Model(&models.User{}).Where("id = ?", userID).Update("force_relogin_until", t)
	return result.Error
}

// CreateUserToken creates a new refresh token record
func (client *DBClient) CreateUserToken(token *models.UserToken) error {
	return client.DB.Create(token).Error
}

// FindUserTokenByHash finds token in UserToken table
func (client *DBClient) FindUserTokenByHash(hash string) (*models.UserToken, error) {
	var token models.UserToken
	// Preload User to get User information
	err := client.DB.Where("refresh_token_hash = ?", hash).First(&token).Error
	return &token, err
}

// UpdateTokenUsed marks token as used
func (client *DBClient) UpdateTokenUsed(id uint) error {
	return client.DB.Model(&models.UserToken{}).Where("id = ?", id).Update("is_used", true).Error
}

// RevokeTokenFamily deletes (or disables) all tokens of a FamilyID (When hacked)
func (client *DBClient) RevokeTokenFamily(familyID string) error {
	// Hard delete to clean up DB
	return client.DB.Where("family_id = ?", familyID).Delete(&models.UserToken{}).Error
}

// CreateFileMetadata saves file information to DB
func (client *DBClient) CreateFileMetadata(file *models.FileMetadata) error {
	return client.DB.Create(file).Error
}

// FindLatestUnusedTokenByUserID finds the latest unused token (IsUsed=false)
// for a User. The token must not be expired.
// This function is used to get FamilyID of the most recent active session.
func (c *DBClient) FindLatestUnusedTokenByUserID(userID uint) (*models.UserToken, error) {
	var token models.UserToken

	// Find token:
	// 1. Belongs to userID
	// 2. Not used (is_used = false)
	// 3. Not expired (expires_at > now())
	// 4. Get the LATEST one (ORDER BY created_at DESC)
	result := c.DB.Where("user_id = ? AND is_used = ? AND expires_at > ?", userID, false, time.Now()).
		Order("created_at DESC").
		First(&token)

	if result.Error != nil {
		return nil, result.Error
	}
	return &token, nil
}
