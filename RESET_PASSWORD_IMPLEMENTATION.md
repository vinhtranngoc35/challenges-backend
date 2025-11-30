# Reset Password Implementation Plan

## Overview
Implement password reset functionality with secure token-based flow.

---

## Step 1: Database Schema Changes

### 1.1 Update User Model
```go
// internal/models/user.go
type User struct {
    ID       uint   `gorm:"primaryKey" json:"id"`
    Username string `gorm:"uniqueIndex;not null" json:"username"`
    Email    string `gorm:"uniqueIndex;not null" json:"email"` // NEW: Add email field
    Password string `gorm:"not null" json:"-"`
    // ... existing fields
}
```

### 1.2 Create PasswordResetToken Model
```go
// internal/models/password_reset.go
type PasswordResetToken struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint      `gorm:"index;not null"`
    Token     string    `gorm:"uniqueIndex;not null"` // Hashed token
    ExpiresAt time.Time `gorm:"not null"`
    IsUsed    bool      `gorm:"default:false"`
    CreatedAt time.Time
}
```

---

## Step 2: Update Repository Interface

### 2.1 Add Methods to Repository Interface
```go
// internal/repository/interface/repository.go
type Repository interface {
    // ... existing methods
    
    // Password Reset operations
    CreatePasswordResetToken(token *models.PasswordResetToken) error
    FindPasswordResetTokenByToken(hashedToken string) (*models.PasswordResetToken, error)
    MarkPasswordResetTokenAsUsed(tokenID uint) error
    FindUserByEmail(email string) (*models.User, error)
    UpdateUserPassword(userID uint, hashedPassword string) error
    DeleteExpiredPasswordResetTokens() error // Cleanup job
}
```

### 2.2 Implement in DBClient
```go
// internal/repository/postgress.go
func (c *DBClient) CreatePasswordResetToken(token *models.PasswordResetToken) error {
    return c.DB.Create(token).Error
}

func (c *DBClient) FindPasswordResetTokenByToken(hashedToken string) (*models.PasswordResetToken, error) {
    var token models.PasswordResetToken
    err := c.DB.Where("token = ? AND is_used = ? AND expires_at > ?", 
        hashedToken, false, time.Now()).First(&token).Error
    return &token, err
}

func (c *DBClient) UpdateUserPassword(userID uint, hashedPassword string) error {
    return c.DB.Model(&models.User{}).Where("id = ?", userID).
        Update("password", hashedPassword).Error
}
```

---

## Step 3: Create Email Service (Interface)

### 3.1 Email Service Interface
```go
// internal/services/interface/email_service.go
package serviceinterface

type EmailServiceInterface interface {
    SendPasswordResetEmail(email, resetLink string) error
}
```

### 3.2 Mock Implementation (for development)
```go
// internal/services/email_service_impl.go
type EmailService struct {
    // In production: inject SMTP config
    // For now: just log
}

func (s *EmailService) SendPasswordResetEmail(email, resetLink string) error {
    log.Printf("Password reset email sent to %s: %s", email, resetLink)
    // In production: use SMTP library (e.g., gomail, sendgrid)
    return nil
}
```

---

## Step 4: Update User Service

### 4.1 Add Methods to UserServiceInterface
```go
// internal/services/interface/user_service.go
type UserServiceInterface interface {
    // ... existing methods
    
    RequestPasswordReset(email string) error
    ResetPassword(token, newPassword string) error
}
```

### 4.2 Implement in UserService
```go
// internal/services/user_service_impl.go

// RequestPasswordReset generates reset token and sends email
func (s *UserService) RequestPasswordReset(email string) error {
    // 1. Find user by email
    user, err := s.Repo.FindUserByEmail(email)
    if err != nil {
        // Security: Don't reveal if email exists
        // Return success even if user not found
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil // Silent success for security
        }
        return models.NewInternalError("Error processing request")
    }
    
    // 2. Generate secure reset token
    resetToken, err := utils.GenerateResetToken()
    if err != nil {
        return models.NewInternalError("Error generating token")
    }
    
    // 3. Hash token before storing
    hashedToken := utils.HashResetToken(resetToken)
    
    // 4. Create token record (expires in 1 hour)
    resetTokenRecord := models.PasswordResetToken{
        UserID:    user.ID,
        Token:     hashedToken,
        ExpiresAt: time.Now().Add(1 * time.Hour),
        IsUsed:    false,
    }
    
    if err := s.Repo.CreatePasswordResetToken(&resetTokenRecord); err != nil {
        return models.NewInternalError("Error saving token")
    }
    
    // 5. Generate reset link
    resetLink := fmt.Sprintf("%s/reset-password?token=%s", 
        s.Cfg.FrontendURL, resetToken)
    
    // 6. Send email (inject EmailService)
    // emailService.SendPasswordResetEmail(user.Email, resetLink)
    
    return nil
}

// ResetPassword validates token and updates password
func (s *UserService) ResetPassword(token, newPassword string) error {
    // 1. Validate password strength
    if len(newPassword) < 6 {
        return models.NewBadRequestError("Password must be at least 6 characters")
    }
    
    // 2. Hash token and find in database
    hashedToken := utils.HashResetToken(token)
    tokenRecord, err := s.Repo.FindPasswordResetTokenByToken(hashedToken)
    if err != nil {
        return models.NewBadRequestError("Invalid or expired reset token")
    }
    
    // 3. Check if token already used
    if tokenRecord.IsUsed {
        return models.NewBadRequestError("Reset token has already been used")
    }
    
    // 4. Hash new password
    hashedPassword, err := bcrypt.GenerateFromPassword(
        []byte(newPassword), bcrypt.DefaultCost)
    if err != nil {
        return models.NewInternalError("Error encrypting password")
    }
    
    // 5. Update user password
    if err := s.Repo.UpdateUserPassword(
        tokenRecord.UserID, string(hashedPassword)); err != nil {
        return models.NewInternalError("Error updating password")
    }
    
    // 6. Mark token as used
    if err := s.Repo.MarkPasswordResetTokenAsUsed(tokenRecord.ID); err != nil {
        log.Printf("Warning: Failed to mark token as used: %v", err)
    }
    
    // 7. Revoke all existing sessions (force relogin)
    s.Repo.SetUserForceRelogin(tokenRecord.UserID, time.Now())
    
    return nil
}
```

---

## Step 5: Add Utility Functions

### 5.1 Reset Token Generation
```go
// internal/utils/token.go

// GenerateResetToken creates a secure random token for password reset
func GenerateResetToken() (string, error) {
    b := make([]byte, 32)
    _, err := rand.Read(b)
    if err != nil {
        return "", err
    }
    return base64.URLEncoding.EncodeToString(b), nil
}

// HashResetToken hashes the reset token for storage
func HashResetToken(token string) string {
    hasher := sha256.New()
    hasher.Write([]byte(token))
    return hex.EncodeToString(hasher.Sum(nil))
}
```

---

## Step 6: Create Handlers

### 6.1 Add Request Models
```go
// internal/models/user.go

type RequestPasswordResetRequest struct {
    Email string `json:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
    Token       string `json:"token" binding:"required"`
    NewPassword string `json:"new_password" binding:"required,min=6"`
}
```

### 6.2 Add Handlers
```go
// internal/handlers/handler.go

// RequestPasswordReset handles POST /request-password-reset
func (h *Handler) RequestPasswordReset(c *gin.Context) {
    var req models.RequestPasswordResetRequest
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email"})
        return
    }
    
    err := h.UserService.RequestPasswordReset(req.Email)
    if err != nil {
        c.Error(err)
        return
    }
    
    // Always return success (security: don't reveal if email exists)
    c.JSON(http.StatusOK, gin.H{
        "message": "If the email exists, a password reset link has been sent",
    })
}

// ResetPassword handles POST /reset-password
func (h *Handler) ResetPassword(c *gin.Context) {
    var req models.ResetPasswordRequest
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
        return
    }
    
    err := h.UserService.ResetPassword(req.Token, req.NewPassword)
    if err != nil {
        c.Error(err)
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "message": "Password reset successful. Please login with your new password.",
    })
}
```

---

## Step 7: Add Routes

### 7.1 Update main.go
```go
// cmd/main.go

// Public API
router.POST("/register", h.RegisterUser)
router.POST("/login", h.LoginUser)
router.POST("/refresh", h.RefreshToken)
router.POST("/request-password-reset", h.RequestPasswordReset) // NEW
router.POST("/reset-password", h.ResetPassword)                 // NEW
```

---

## Step 8: Update Config

### 8.1 Add Frontend URL
```go
// internal/config/config.go
type Config struct {
    // ... existing fields
    FrontendURL string // For generating reset links
}
```

---

## Step 9: Security Considerations

### 9.1 Rate Limiting
- Limit password reset requests per email/IP (e.g., 3 per hour)
- Use middleware or service-level tracking

### 9.2 Token Security
- Tokens expire after 1 hour
- Tokens are single-use only
- Tokens are hashed before storage
- Tokens are cryptographically secure (32 bytes random)

### 9.3 Email Security
- Don't reveal if email exists in system
- Reset link should be HTTPS only
- Include user identification in email

### 9.4 Password Requirements
- Minimum 6 characters (match existing requirement)
- Consider adding complexity requirements

---

## Step 10: Testing Checklist

- [ ] Request reset with valid email → receives email
- [ ] Request reset with invalid email → silent success (security)
- [ ] Use valid token → password updated
- [ ] Use expired token → error
- [ ] Use used token → error
- [ ] Use invalid token → error
- [ ] After reset, all sessions revoked (force relogin)
- [ ] Rate limiting works

---

## Step 11: Database Migration

```go
// AutoMigrate will handle new fields/tables
db.AutoMigrate(
    &models.User{},
    &models.UserToken{},
    &models.FileMetadata{},
    &models.PasswordResetToken{}, // NEW
)
```

---

## Summary of Files to Create/Modify

### New Files:
1. `internal/models/password_reset.go` - PasswordResetToken model
2. `internal/services/interface/email_service.go` - Email service interface
3. `internal/services/email_service_impl.go` - Email service implementation

### Modified Files:
1. `internal/models/user.go` - Add Email field, add request models
2. `internal/repository/interface/repository.go` - Add password reset methods
3. `internal/repository/postgress.go` - Implement password reset methods
4. `internal/services/interface/user_service.go` - Add reset password methods
5. `internal/services/user_service_impl.go` - Implement reset password logic
6. `internal/utils/token.go` - Add reset token utilities
7. `internal/handlers/handler.go` - Add reset password handlers
8. `cmd/main.go` - Add routes
9. `internal/config/config.go` - Add FrontendURL config

---

## Interview Talking Points

1. **Security First**: Token hashing, expiration, single-use, rate limiting
2. **User Experience**: Silent success for non-existent emails (security)
3. **Architecture**: Follows existing patterns (Handler → Service → Repository)
4. **Error Handling**: Proper error types and messages
5. **Testing**: Unit tests for service layer, integration tests for flow
6. **Scalability**: Can add email queue for high volume
7. **Maintainability**: Clean separation of concerns, interfaces for testability

