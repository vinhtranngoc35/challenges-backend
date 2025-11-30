package services

import (
	"challenges-backend/internal/config"
	"challenges-backend/internal/models"
	"challenges-backend/internal/repository/interface"
	"challenges-backend/internal/services/interface"
	"challenges-backend/internal/utils"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService defines business methods related to User
// It implements UserServiceInterface
type UserService struct {
	Repo repointerface.Repository // Use interface instead of concrete type
	Cfg  *config.Config
}

// NewUserService creates a new UserService instance
// Accepts Repository interface for dependency injection
func NewUserService(repo repointerface.Repository, cfg *config.Config) *UserService {
	return &UserService{Repo: repo, Cfg: cfg}
}

// Ensure UserService implements UserServiceInterface at compile time
var _ serviceinterface.UserServiceInterface = (*UserService)(nil)

// RegisterUser performs the complete user registration logic
// Returns the created User object or a custom error *models.APIError
func (s *UserService) RegisterUser(req *models.RegisterRequest) (*models.User, error) {

	// 1. Check if Username already exists
	_, err := s.Repo.FindUserByUsername(req.Username)

	// If err == nil, user was found
	if err == nil {
		// Return 409 Conflict error
		return nil, models.NewConflictError("Username already exists.")
	}

	// 2. Check DB error (only occurs if error is not ErrRecordNotFound)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		// Return 500 Internal Server Error
		return nil, models.NewInternalError("Database check error.")
	}

	// 3. Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		// Error hashing password (500 Internal Error)
		return nil, models.NewInternalError("Password encryption error.")
	}

	// 4. Create User object
	user := models.User{
		Username:  req.Username,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 5. Save to DB
	if err := s.Repo.CreateUser(&user); err != nil {
		// Handle DB error when creating (e.g., Unique Constraint on Username)
		return nil, models.NewInternalError("Cannot create user. Username may already be in use.")
	}

	// 6. Return successfully created user object
	return &user, nil
}

// LoginUser: Creates a NEW FamilyID and saves it to UserToken table
func (s *UserService) LoginUser(username, password string) (*models.TokenResponse, error) {
	// 1. Check User
	user, err := s.Repo.FindUserByUsername(username)
	if err != nil {
		// ... handle error ...
		return nil, models.NewBadRequestError("Invalid login credentials")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, models.NewBadRequestError("Invalid username or password.")
	}

	// 2. Create Access Token
	accessToken, err := utils.GenerateAccessToken(user, s.Cfg)
	if err != nil {
		return nil, err
	}

	// 3. Create Refresh Token
	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	refreshTokenHash := utils.HashRefreshToken(refreshToken)

	// 4. --- NEW LOGIC: CREATE FAMILY ID & SAVE TO UserToken ---
	familyID := uuid.NewString() // Create new identifier for this login session

	userToken := models.UserToken{
		UserID:           user.ID,
		FamilyID:         familyID,
		RefreshTokenHash: refreshTokenHash,
		IsUsed:           false, // Newly created, not used yet
		ExpiresAt:        time.Now().Add(s.Cfg.RefreshTokenExpiry),
	}
	if err := s.Repo.CreateUserToken(&userToken); err != nil {
		return nil, models.NewInternalError("Error saving token to DB.")
	}

	// 5. Ensure ForceRelogin state is valid
	s.Repo.SetUserForceRelogin(user.ID, time.Time{})

	return &models.TokenResponse{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: userToken.ExpiresAt,
	}, nil
}

// RefreshToken: Logic Reuse Detection
func (s *UserService) RefreshToken(incomingRefreshToken string) (*models.TokenResponse, error) {
	hashedToken := utils.HashRefreshToken(incomingRefreshToken)
	// Find token in database
	storedToken, err := s.Repo.FindUserTokenByHash(hashedToken)
	if err != nil {
		return nil, models.NewBadRequestError("Token does not exist.")
	}

	// 2. --- CHECK: HAS TOKEN EXPIRED? ---
	if time.Now().After(storedToken.ExpiresAt) {
		return nil, models.NewBadRequestError("Refresh token has expired. Please login again.")
	}

	// 3. --- REUSE DETECTION (IMPORTANT) ---
	if storedToken.IsUsed {
		// !!! HACKER DETECTED !!!
		// Revoke entire Family
		err := s.Repo.RevokeTokenFamily(storedToken.FamilyID)
		if err != nil {
			return nil, models.NewInternalError("System error during security processing.")
		}

		// Force real user to login immediately (old access token also becomes invalid)
		err = s.Repo.SetUserForceRelogin(storedToken.UserID, time.Now())
		if err != nil {
			return nil, models.NewInternalError("System error during security processing.")
		}

		return nil, models.NewUnauthorizedError("WARNING: Unusual login session detected. Please login again.")
	}

	// 4. --- HAPPY PATH (ROTATION) ---

	// A. Mark old token as USED
	err = s.Repo.UpdateTokenUsed(storedToken.ID)
	if err != nil {
		return nil, models.NewInternalError("System error updating token.")
	}

	// B. Find User to create new Access Token
	user, err := s.Repo.FindUserByID(storedToken.UserID)
	if err != nil {
		return nil, models.NewInternalError("System error finding user.")
	}

	// C. Create New Access Token
	newAccessToken, err := utils.GenerateAccessToken(user, s.Cfg)
	if err != nil {
		return nil, models.NewInternalError("System error creating access token.")
	}

	// D. Create New Refresh Token (INHERIT FAMILY ID)
	newRefreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return nil, models.NewInternalError("System error creating refresh token.")
	}
	newHash := utils.HashRefreshToken(newRefreshToken) // Note hash function

	newTokenRecord := models.UserToken{
		UserID:           user.ID,
		FamilyID:         storedToken.FamilyID, // KEEP SAME FAMILY ID
		RefreshTokenHash: newHash,
		IsUsed:           false,
		ExpiresAt:        time.Now().Add(s.Cfg.RefreshTokenExpiry),
	}

	if err := s.Repo.CreateUserToken(&newTokenRecord); err != nil {
		return nil, models.NewInternalError("Error creating new token.")
	}

	return &models.TokenResponse{
		AccessToken:           newAccessToken,
		RefreshToken:          newRefreshToken,
		RefreshTokenExpiresAt: newTokenRecord.ExpiresAt,
	}, nil
}

// LogoutUser performs logout logic, requires UserID
// It will find the active Refresh Token Family of the user and revoke all tokens.
func (s *UserService) LogoutUser(userID uint) error {

	log.Printf("User %d has logged out. Revoking all token family...", userID)

	// 1. Find latest unused token to get FamilyID.
	// If no token is found (user already logged out or token expired),
	// consider logout process completed.
	latestToken, err := s.Repo.FindLatestUnusedTokenByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("No active token family found for user %s. Consider logout successful.", userID)
			return nil
		}
		return models.NewInternalError("Access DB error")
	}

	// 2. Revoke entire token family (logout all devices)
	err = s.Repo.RevokeTokenFamily(latestToken.FamilyID)
	if err != nil {
		return models.NewInternalError("Remove Token Failed")
	}

	log.Printf("Successfully revoked token family %s for user %s", latestToken.FamilyID, userID)

	return nil
}

