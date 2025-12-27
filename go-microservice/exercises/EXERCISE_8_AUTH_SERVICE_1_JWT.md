# 🏋️ Exercise 8: Authentication Service - JWT Implementation

## 🎯 Exercise Objectives

By the end of this exercise, you will:
- **Build a complete JWT authentication service** with production-level features
- **Implement secure password hashing** with bcrypt and validation
- **Create JWT token generation and validation** with comprehensive error handling
- **Build token refresh mechanism** with proper security
- **Add comprehensive logging and monitoring** for security events
- **Implement token storage and management** with Redis
- **Create production-ready configuration** and health checks
- **Write comprehensive tests** for all components

## 🚀 **Step 1: Project Setup**

### Create Project Structure

```bash
mkdir -p cmd/auth
mkdir -p internal/auth/{jwt,password,storage,service,handler}
mkdir -p internal/shared/{models,config,utils,metrics}
mkdir -p migrations/auth
mkdir -p tests/{unit,integration}
```

### Initialize Go Module

```bash
go mod init microservice-lms-learning
```

### Install Dependencies

```bash
# JWT and authentication
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt

# HTTP framework
go get github.com/gin-gonic/gin

# Database and Redis
go get github.com/lib/pq
go get github.com/redis/go-redis/v9

# Configuration
go get github.com/joho/godotenv

# Logging
go get github.com/sirupsen/logrus

# Testing
go get github.com/stretchr/testify/assert
go get github.com/stretchr/testify/mock

# Monitoring
go get github.com/prometheus/client_golang
```

## 🔧 **Step 2: Implement JWT Manager**

### Create JWT Models

Create `internal/shared/models/jwt.go`:

```go
package models

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
)

// LMSClaims represents custom JWT claims for LMS
type LMSClaims struct {
    jwt.StandardClaims
    UserID      int      `json:"user_id"`
    Email       string   `json:"email"`
    Role        string   `json:"role"`
    Permissions []string `json:"permissions"`
    SessionID   string   `json:"session_id"`
    IPAddress   string   `json:"ip_address"`
    UserAgent   string   `json:"user_agent"`
    TokenType   string   `json:"token_type,omitempty"`
}

// RefreshTokenClaims represents refresh token claims
type RefreshTokenClaims struct {
    jwt.StandardClaims
    UserID    int    `json:"user_id"`
    SessionID string `json:"session_id"`
    TokenType string `json:"token_type"`
}

// User represents a user in the system
type User struct {
    ID          int      `json:"id"`
    Email       string   `json:"email"`
    Username    string   `json:"username"`
    Role        string   `json:"role"`
    Permissions []string `json:"permissions"`
    IsActive    bool     `json:"is_active"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// AuthRequest represents login request
type AuthRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=6"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    TokenType    string `json:"token_type"`
    ExpiresIn    int64  `json:"expires_in"`
    User         *User  `json:"user"`
}

// RefreshTokenRequest represents token refresh request
type RefreshTokenRequest struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}

// TokenValidationRequest represents token validation request
type TokenValidationRequest struct {
    Token string `json:"token" validate:"required"`
}

// TokenValidationResponse represents token validation response
type TokenValidationResponse struct {
    Valid  bool        `json:"valid"`
    Claims *LMSClaims  `json:"claims,omitempty"`
    Error  string      `json:"error,omitempty"`
}
```

### Implement JWT Manager

Create `internal/auth/jwt/manager.go`:

```go
package jwt

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/shared/models"
)

type JWTManager struct {
    secret        string
    accessExpiry  time.Duration
    refreshExpiry time.Duration
    issuer        string
    audience      string
    logger        *logrus.Logger
}

type JWTConfig struct {
    Secret        string
    AccessExpiry  time.Duration
    RefreshExpiry time.Duration
    Issuer        string
    Audience      string
}

func NewJWTManager(config JWTConfig, logger *logrus.Logger) *JWTManager {
    return &JWTManager{
        secret:        config.Secret,
        accessExpiry:  config.AccessExpiry,
        refreshExpiry: config.RefreshExpiry,
        issuer:        config.Issuer,
        audience:      config.Audience,
        logger:        logger,
    }
}

func (j *JWTManager) GenerateAccessToken(user *models.User, sessionID, ipAddress, userAgent string) (string, error) {
    now := time.Now()
    
    claims := &models.LMSClaims{
        StandardClaims: jwt.StandardClaims{
            Issuer:    j.issuer,
            Subject:   fmt.Sprintf("%d", user.ID),
            Audience:  j.audience,
            IssuedAt:  now.Unix(),
            ExpiresAt: now.Add(j.accessExpiry).Unix(),
            NotBefore: now.Unix(),
            JWTID:     j.generateJWTID(),
        },
        UserID:      user.ID,
        Email:       user.Email,
        Role:        user.Role,
        Permissions: user.Permissions,
        SessionID:   sessionID,
        IPAddress:   ipAddress,
        UserAgent:   userAgent,
        TokenType:   "access",
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString([]byte(j.secret))
    if err != nil {
        j.logger.WithError(err).Error("Failed to generate access token")
        return "", fmt.Errorf("failed to generate access token: %w", err)
    }
    
    j.logger.WithFields(logrus.Fields{
        "user_id": user.ID,
        "email":   user.Email,
        "role":    user.Role,
    }).Info("Access token generated")
    
    return tokenString, nil
}

func (j *JWTManager) GenerateRefreshToken(userID int, sessionID string) (string, error) {
    now := time.Now()
    
    claims := &models.RefreshTokenClaims{
        StandardClaims: jwt.StandardClaims{
            Issuer:    j.issuer,
            Subject:   fmt.Sprintf("%d", userID),
            Audience:  j.audience,
            IssuedAt:  now.Unix(),
            ExpiresAt: now.Add(j.refreshExpiry).Unix(),
            NotBefore: now.Unix(),
            JWTID:     j.generateJWTID(),
        },
        UserID:    userID,
        SessionID: sessionID,
        TokenType: "refresh",
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString([]byte(j.secret))
    if err != nil {
        j.logger.WithError(err).Error("Failed to generate refresh token")
        return "", fmt.Errorf("failed to generate refresh token: %w", err)
    }
    
    j.logger.WithFields(logrus.Fields{
        "user_id": userID,
        "session_id": sessionID,
    }).Info("Refresh token generated")
    
    return tokenString, nil
}

func (j *JWTManager) ValidateToken(tokenString string) (*models.LMSClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &models.LMSClaims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(j.secret), nil
    })
    
    if err != nil {
        j.logger.WithError(err).Warn("Token validation failed")
        return nil, fmt.Errorf("token validation failed: %w", err)
    }
    
    if claims, ok := token.Claims.(*models.LMSClaims); ok && token.Valid {
        j.logger.WithFields(logrus.Fields{
            "user_id": claims.UserID,
            "email":   claims.Email,
            "role":    claims.Role,
        }).Info("Token validated successfully")
        return claims, nil
    }
    
    j.logger.Warn("Invalid token claims")
    return nil, fmt.Errorf("invalid token claims")
}

func (j *JWTManager) RefreshToken(refreshTokenString string) (string, string, error) {
    claims, err := j.ValidateToken(refreshTokenString)
    if err != nil {
        return "", "", fmt.Errorf("invalid refresh token: %w", err)
    }
    
    // Check if it's actually a refresh token
    if claims.TokenType != "refresh" {
        return "", "", fmt.Errorf("not a refresh token")
    }
    
    // Generate new access token
    newAccessToken, err := j.GenerateAccessToken(&models.User{
        ID:          claims.UserID,
        Email:       claims.Email,
        Role:        claims.Role,
        Permissions: claims.Permissions,
    }, claims.SessionID, claims.IPAddress, claims.UserAgent)
    if err != nil {
        return "", "", fmt.Errorf("failed to generate new access token: %w", err)
    }
    
    // Generate new refresh token
    newRefreshToken, err := j.GenerateRefreshToken(claims.UserID, claims.SessionID)
    if err != nil {
        return "", "", fmt.Errorf("failed to generate new refresh token: %w", err)
    }
    
    j.logger.WithFields(logrus.Fields{
        "user_id": claims.UserID,
        "session_id": claims.SessionID,
    }).Info("Tokens refreshed successfully")
    
    return newAccessToken, newRefreshToken, nil
}

func (j *JWTManager) generateJWTID() string {
    bytes := make([]byte, 16)
    if _, err := rand.Read(bytes); err != nil {
        // Fallback to timestamp-based ID
        return fmt.Sprintf("%d", time.Now().UnixNano())
    }
    return hex.EncodeToString(bytes)
}
```

## 🔐 **Step 3: Implement Password Manager**

Create `internal/auth/password/manager.go`:

```go
package password

import (
    "fmt"
    "regexp"
    "strings"
    "time"

    "golang.org/x/crypto/bcrypt"
    "github.com/sirupsen/logrus"
)

type PasswordManager struct {
    cost  int
    logger *logrus.Logger
}

type PasswordValidationResult struct {
    IsValid bool
    Errors  []string
}

func NewPasswordManager(logger *logrus.Logger) *PasswordManager {
    return &PasswordManager{
        cost:   12, // High cost for security
        logger: logger,
    }
}

func (p *PasswordManager) HashPassword(password string) (string, error) {
    start := time.Now()
    
    hash, err := bcrypt.GenerateFromPassword([]byte(password), p.cost)
    if err != nil {
        p.logger.WithError(err).Error("Failed to hash password")
        return "", fmt.Errorf("failed to hash password: %w", err)
    }
    
    duration := time.Since(start)
    p.logger.WithFields(logrus.Fields{
        "duration_ms": duration.Milliseconds(),
        "cost":        p.cost,
    }).Info("Password hashed successfully")
    
    return string(hash), nil
}

func (p *PasswordManager) VerifyPassword(hashedPassword, password string) error {
    start := time.Now()
    
    err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
    if err != nil {
        p.logger.WithError(err).Warn("Password verification failed")
        return fmt.Errorf("password verification failed: %w", err)
    }
    
    duration := time.Since(start)
    p.logger.WithFields(logrus.Fields{
        "duration_ms": duration.Milliseconds(),
    }).Info("Password verified successfully")
    
    return nil
}

func (p *PasswordManager) ValidatePasswordStrength(password string) *PasswordValidationResult {
    result := &PasswordValidationResult{
        IsValid: true,
        Errors:  []string{},
    }
    
    // Length check
    if len(password) < 8 {
        result.IsValid = false
        result.Errors = append(result.Errors, "password must be at least 8 characters long")
    }
    
    if len(password) > 128 {
        result.IsValid = false
        result.Errors = append(result.Errors, "password must be no more than 128 characters long")
    }
    
    // Character type checks
    if !regexp.MustCompile(`[A-Z]`).MatchString(password) {
        result.IsValid = false
        result.Errors = append(result.Errors, "password must contain at least one uppercase letter")
    }
    
    if !regexp.MustCompile(`[a-z]`).MatchString(password) {
        result.IsValid = false
        result.Errors = append(result.Errors, "password must contain at least one lowercase letter")
    }
    
    if !regexp.MustCompile(`[0-9]`).MatchString(password) {
        result.IsValid = false
        result.Errors = append(result.Errors, "password must contain at least one number")
    }
    
    if !regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password) {
        result.IsValid = false
        result.Errors = append(result.Errors, "password must contain at least one special character")
    }
    
    // Common password check
    if p.isCommonPassword(password) {
        result.IsValid = false
        result.Errors = append(result.Errors, "password is too common, please choose a more unique password")
    }
    
    // Sequential character check
    if p.hasSequentialCharacters(password) {
        result.IsValid = false
        result.Errors = append(result.Errors, "password must not contain sequential characters")
    }
    
    return result
}

func (p *PasswordManager) isCommonPassword(password string) bool {
    commonPasswords := []string{
        "password", "123456", "123456789", "qwerty", "abc123",
        "password123", "admin", "letmein", "welcome", "monkey",
    }
    
    passwordLower := strings.ToLower(password)
    for _, common := range commonPasswords {
        if passwordLower == common {
            return true
        }
    }
    
    return false
}

func (p *PasswordManager) hasSequentialCharacters(password string) bool {
    if len(password) < 3 {
        return false
    }
    
    for i := 0; i < len(password)-2; i++ {
        if password[i]+1 == password[i+1] && password[i+1]+1 == password[i+2] {
            return true
        }
    }
    
    return false
}
```

## 🗄️ **Step 4: Implement Token Storage**

Create `internal/auth/storage/redis.go`:

```go
package storage

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
)

type TokenStorage interface {
    StoreRefreshToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error
    GetRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error)
    RevokeRefreshToken(ctx context.Context, tokenHash string) error
    RevokeAllUserTokens(ctx context.Context, userID int) error
    CleanupExpiredTokens(ctx context.Context) error
}

type RefreshToken struct {
    ID        int       `json:"id"`
    UserID    int       `json:"user_id"`
    TokenHash string    `json:"token_hash"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`
    IsRevoked bool      `json:"is_revoked"`
}

type RedisTokenStorage struct {
    client *redis.Client
    logger *logrus.Logger
}

func NewRedisTokenStorage(client *redis.Client, logger *logrus.Logger) *RedisTokenStorage {
    return &RedisTokenStorage{
        client: client,
        logger: logger,
    }
}

func (r *RedisTokenStorage) StoreRefreshToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error {
    key := fmt.Sprintf("refresh_token:%s", tokenHash)
    
    token := RefreshToken{
        UserID:    userID,
        TokenHash: tokenHash,
        ExpiresAt: expiresAt,
        CreatedAt: time.Now(),
        IsRevoked: false,
    }
    
    data, err := json.Marshal(token)
    if err != nil {
        return fmt.Errorf("failed to marshal token: %w", err)
    }
    
    duration := time.Until(expiresAt)
    if duration <= 0 {
        return fmt.Errorf("token already expired")
    }
    
    err = r.client.Set(ctx, key, data, duration).Err()
    if err != nil {
        r.logger.WithError(err).Error("Failed to store refresh token")
        return fmt.Errorf("failed to store refresh token: %w", err)
    }
    
    r.logger.WithFields(logrus.Fields{
        "user_id": userID,
        "expires_at": expiresAt,
    }).Info("Refresh token stored successfully")
    
    return nil
}

func (r *RedisTokenStorage) GetRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
    key := fmt.Sprintf("refresh_token:%s", tokenHash)
    
    data, err := r.client.Get(ctx, key).Result()
    if err != nil {
        if err == redis.Nil {
            return nil, fmt.Errorf("refresh token not found")
        }
        return nil, fmt.Errorf("failed to get refresh token: %w", err)
    }
    
    var token RefreshToken
    if err := json.Unmarshal([]byte(data), &token); err != nil {
        return nil, fmt.Errorf("failed to unmarshal token: %w", err)
    }
    
    if token.IsRevoked {
        return nil, fmt.Errorf("refresh token is revoked")
    }
    
    if time.Now().After(token.ExpiresAt) {
        return nil, fmt.Errorf("refresh token expired")
    }
    
    return &token, nil
}

func (r *RedisTokenStorage) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
    key := fmt.Sprintf("refresh_token:%s", tokenHash)
    
    // Get token first to check if it exists
    token, err := r.GetRefreshToken(ctx, tokenHash)
    if err != nil {
        return err
    }
    
    // Mark as revoked
    token.IsRevoked = true
    data, err := json.Marshal(token)
    if err != nil {
        return fmt.Errorf("failed to marshal revoked token: %w", err)
    }
    
    // Store with shorter expiry (24 hours for cleanup)
    err = r.client.Set(ctx, key, data, 24*time.Hour).Err()
    if err != nil {
        r.logger.WithError(err).Error("Failed to revoke refresh token")
        return fmt.Errorf("failed to revoke refresh token: %w", err)
    }
    
    r.logger.WithFields(logrus.Fields{
        "user_id": token.UserID,
        "token_hash": tokenHash,
    }).Info("Refresh token revoked successfully")
    
    return nil
}

func (r *RedisTokenStorage) RevokeAllUserTokens(ctx context.Context, userID int) error {
    pattern := fmt.Sprintf("refresh_token:*")
    keys, err := r.client.Keys(ctx, pattern).Result()
    if err != nil {
        return fmt.Errorf("failed to get token keys: %w", err)
    }
    
    revokedCount := 0
    for _, key := range keys {
        data, err := r.client.Get(ctx, key).Result()
        if err != nil {
            continue
        }
        
        var token RefreshToken
        if err := json.Unmarshal([]byte(data), &token); err != nil {
            continue
        }
        
        if token.UserID == userID && !token.IsRevoked {
            token.IsRevoked = true
            revokedData, err := json.Marshal(token)
            if err != nil {
                continue
            }
            
            r.client.Set(ctx, key, revokedData, 24*time.Hour)
            revokedCount++
        }
    }
    
    r.logger.WithFields(logrus.Fields{
        "user_id": userID,
        "revoked_count": revokedCount,
    }).Info("All user tokens revoked successfully")
    
    return nil
}

func (r *RedisTokenStorage) CleanupExpiredTokens(ctx context.Context) error {
    pattern := fmt.Sprintf("refresh_token:*")
    keys, err := r.client.Keys(ctx, pattern).Result()
    if err != nil {
        return fmt.Errorf("failed to get token keys: %w", err)
    }
    
    cleanedCount := 0
    for _, key := range keys {
        data, err := r.client.Get(ctx, key).Result()
        if err != nil {
            continue
        }
        
        var token RefreshToken
        if err := json.Unmarshal([]byte(data), &token); err != nil {
            continue
        }
        
        if time.Now().After(token.ExpiresAt) {
            r.client.Del(ctx, key)
            cleanedCount++
        }
    }
    
    r.logger.WithFields(logrus.Fields{
        "cleaned_count": cleanedCount,
    }).Info("Expired tokens cleaned up successfully")
    
    return nil
}
```

## 🎯 **Step 5: Implement Auth Service**

Create `internal/auth/service/auth_service.go`:

```go
package service

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "time"

    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/auth/jwt"
    "microservice-lms-learning/internal/auth/password"
    "microservice-lms-learning/internal/auth/storage"
    "microservice-lms-learning/internal/shared/models"
)

type AuthService struct {
    jwtManager      *jwt.JWTManager
    passwordManager *password.PasswordManager
    tokenStorage    storage.TokenStorage
    logger          *logrus.Logger
}

func NewAuthService(
    jwtManager *jwt.JWTManager,
    passwordManager *password.PasswordManager,
    tokenStorage storage.TokenStorage,
    logger *logrus.Logger,
) *AuthService {
    return &AuthService{
        jwtManager:      jwtManager,
        passwordManager: passwordManager,
        tokenStorage:    tokenStorage,
        logger:          logger,
    }
}

func (s *AuthService) AuthenticateUser(req *models.AuthRequest, ipAddress, userAgent string) (*models.AuthResponse, error) {
    // This would typically involve calling User Service
    // For now, we'll simulate user authentication
    
    // Simulate user lookup (in real implementation, call User Service)
    user := &models.User{
        ID:          1,
        Email:       req.Email,
        Username:    "testuser",
        Role:        "student",
        Permissions: []string{"read:profile", "write:profile"},
        IsActive:    true,
    }
    
    // Simulate password verification (in real implementation, get from User Service)
    hashedPassword := "$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj4J/8Qz8Qz8" // "password123"
    if err := s.passwordManager.VerifyPassword(hashedPassword, req.Password); err != nil {
        s.logger.WithFields(logrus.Fields{
            "email": req.Email,
            "ip":    ipAddress,
        }).Warn("Authentication failed: invalid password")
        return nil, fmt.Errorf("invalid credentials")
    }
    
    // Generate session ID
    sessionID, err := s.generateSessionID()
    if err != nil {
        return nil, fmt.Errorf("failed to generate session ID: %w", err)
    }
    
    // Generate access token
    accessToken, err := s.jwtManager.GenerateAccessToken(user, sessionID, ipAddress, userAgent)
    if err != nil {
        return nil, fmt.Errorf("failed to generate access token: %w", err)
    }
    
    // Generate refresh token
    refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, sessionID)
    if err != nil {
        return nil, fmt.Errorf("failed to generate refresh token: %w", err)
    }
    
    // Store refresh token
    refreshTokenHash := s.hashToken(refreshToken)
    expiresAt := time.Now().Add(7 * 24 * time.Hour) // 7 days
    if err := s.tokenStorage.StoreRefreshToken(nil, user.ID, refreshTokenHash, expiresAt); err != nil {
        s.logger.WithError(err).Error("Failed to store refresh token")
        // Don't fail authentication, just log the error
    }
    
    s.logger.WithFields(logrus.Fields{
        "user_id": user.ID,
        "email":   user.Email,
        "ip":      ipAddress,
    }).Info("User authenticated successfully")
    
    return &models.AuthResponse{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        TokenType:    "Bearer",
        ExpiresIn:    900, // 15 minutes
        User:         user,
    }, nil
}

func (s *AuthService) RefreshToken(req *models.RefreshTokenRequest) (*models.AuthResponse, error) {
    // Hash the refresh token to look it up
    refreshTokenHash := s.hashToken(req.RefreshToken)
    
    // Get refresh token from storage
    token, err := s.tokenStorage.GetRefreshToken(nil, refreshTokenHash)
    if err != nil {
        s.logger.WithError(err).Warn("Invalid refresh token")
        return nil, fmt.Errorf("invalid refresh token")
    }
    
    // Generate new tokens
    newAccessToken, newRefreshToken, err := s.jwtManager.RefreshToken(req.RefreshToken)
    if err != nil {
        return nil, fmt.Errorf("failed to refresh tokens: %w", err)
    }
    
    // Revoke old refresh token
    if err := s.tokenStorage.RevokeRefreshToken(nil, refreshTokenHash); err != nil {
        s.logger.WithError(err).Error("Failed to revoke old refresh token")
    }
    
    // Store new refresh token
    newRefreshTokenHash := s.hashToken(newRefreshToken)
    expiresAt := time.Now().Add(7 * 24 * time.Hour) // 7 days
    if err := s.tokenStorage.StoreRefreshToken(nil, token.UserID, newRefreshTokenHash, expiresAt); err != nil {
        s.logger.WithError(err).Error("Failed to store new refresh token")
    }
    
    s.logger.WithFields(logrus.Fields{
        "user_id": token.UserID,
    }).Info("Tokens refreshed successfully")
    
    return &models.AuthResponse{
        AccessToken:  newAccessToken,
        RefreshToken: newRefreshToken,
        TokenType:    "Bearer",
        ExpiresIn:    900, // 15 minutes
    }, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*models.TokenValidationResponse, error) {
    claims, err := s.jwtManager.ValidateToken(tokenString)
    if err != nil {
        return &models.TokenValidationResponse{
            Valid: false,
            Error: err.Error(),
        }, nil
    }
    
    return &models.TokenValidationResponse{
        Valid:  true,
        Claims: claims,
    }, nil
}

func (s *AuthService) RevokeToken(tokenString string) error {
    // Hash the token to look it up
    tokenHash := s.hashToken(tokenString)
    
    // Revoke the token
    if err := s.tokenStorage.RevokeRefreshToken(nil, tokenHash); err != nil {
        s.logger.WithError(err).Error("Failed to revoke token")
        return fmt.Errorf("failed to revoke token: %w", err)
    }
    
    s.logger.Info("Token revoked successfully")
    return nil
}

func (s *AuthService) generateSessionID() (string, error) {
    bytes := make([]byte, 32)
    if _, err := rand.Read(bytes); err != nil {
        return "", fmt.Errorf("failed to generate session ID: %w", err)
    }
    return hex.EncodeToString(bytes), nil
}

func (s *AuthService) hashToken(token string) string {
    // In production, use a proper hash function
    return fmt.Sprintf("%x", token)
}
```

## 🌐 **Step 6: Implement HTTP Handlers**

Create `internal/auth/handler/auth_handler.go`:

```go
package handler

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/auth/service"
    "microservice-lms-learning/internal/shared/models"
)

type AuthHandler struct {
    authService *service.AuthService
    logger      *logrus.Logger
}

func NewAuthHandler(authService *service.AuthService, logger *logrus.Logger) *AuthHandler {
    return &AuthHandler{
        authService: authService,
        logger:      logger,
    }
}

func (h *AuthHandler) Login(c *gin.Context) {
    var req models.AuthRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.WithError(err).Warn("Invalid login request")
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
        return
    }
    
    // Get client information
    ipAddress := c.ClientIP()
    userAgent := c.GetHeader("User-Agent")
    
    // Authenticate user
    response, err := h.authService.AuthenticateUser(&req, ipAddress, userAgent)
    if err != nil {
        h.logger.WithFields(logrus.Fields{
            "email": req.Email,
            "ip":    ipAddress,
            "error": err.Error(),
        }).Warn("Authentication failed")
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }
    
    h.logger.WithFields(logrus.Fields{
        "user_id": response.User.ID,
        "email":   response.User.Email,
        "ip":      ipAddress,
    }).Info("User logged in successfully")
    
    c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
    var req models.RefreshTokenRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.WithError(err).Warn("Invalid refresh token request")
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
        return
    }
    
    // Refresh tokens
    response, err := h.authService.RefreshToken(&req)
    if err != nil {
        h.logger.WithError(err).Warn("Token refresh failed")
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
        return
    }
    
    h.logger.Info("Tokens refreshed successfully")
    c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) ValidateToken(c *gin.Context) {
    var req models.TokenValidationRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.WithError(err).Warn("Invalid token validation request")
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
        return
    }
    
    // Validate token
    response, err := h.authService.ValidateToken(req.Token)
    if err != nil {
        h.logger.WithError(err).Error("Token validation failed")
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
        return
    }
    
    c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) Logout(c *gin.Context) {
    var req models.RefreshTokenRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.WithError(err).Warn("Invalid logout request")
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
        return
    }
    
    // Revoke token
    if err := h.authService.RevokeToken(req.RefreshToken); err != nil {
        h.logger.WithError(err).Error("Token revocation failed")
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to revoke token"})
        return
    }
    
    h.logger.Info("User logged out successfully")
    c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func (h *AuthHandler) HealthCheck(c *gin.Context) {
    health := gin.H{
        "status":    "healthy",
        "timestamp": time.Now(),
        "version":   "1.0.0",
        "service":   "auth-service",
    }
    
    c.JSON(http.StatusOK, health)
}
```

## 🚀 **Step 7: Create Main Application**

Create `cmd/auth/main.go`:

```go
package main

import (
    "log"
    "os"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/auth/handler"
    "microservice-lms-learning/internal/auth/jwt"
    "microservice-lms-learning/internal/auth/password"
    "microservice-lms-learning/internal/auth/service"
    "microservice-lms-learning/internal/auth/storage"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Setup logger
    logger := logrus.New()
    logger.SetFormatter(&logrus.JSONFormatter{})
    logger.SetLevel(logrus.InfoLevel)
    
    // Connect to Redis
    redisClient := redis.NewClient(&redis.Options{
        Addr:     getEnv("REDIS_URL", "localhost:6379"),
        Password: getEnv("REDIS_PASSWORD", ""),
        DB:       0,
    })
    
    // Test Redis connection
    if err := redisClient.Ping(nil).Err(); err != nil {
        logger.Fatal("Failed to connect to Redis:", err)
    }
    
    // Initialize JWT Manager
    jwtManager := jwt.NewJWTManager(jwt.JWTConfig{
        Secret:        getEnv("JWT_SECRET", "your-super-secret-jwt-key-here"),
        AccessExpiry:  15 * time.Minute,
        RefreshExpiry: 7 * 24 * time.Hour,
        Issuer:        getEnv("JWT_ISSUER", "auth-service"),
        Audience:      getEnv("JWT_AUDIENCE", "lms-api"),
    }, logger)
    
    // Initialize Password Manager
    passwordManager := password.NewPasswordManager(logger)
    
    // Initialize Token Storage
    tokenStorage := storage.NewRedisTokenStorage(redisClient, logger)
    
    // Initialize Auth Service
    authService := service.NewAuthService(jwtManager, passwordManager, tokenStorage, logger)
    
    // Initialize Auth Handler
    authHandler := handler.NewAuthHandler(authService, logger)
    
    // Setup Gin
    gin.SetMode(getEnv("GIN_MODE", "debug"))
    router := gin.New()
    
    // Middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    
    // Routes
    api := router.Group("/api/v1")
    {
        api.POST("/auth/login", authHandler.Login)
        api.POST("/auth/refresh", authHandler.RefreshToken)
        api.POST("/auth/validate", authHandler.ValidateToken)
        api.POST("/auth/logout", authHandler.Logout)
        api.GET("/health", authHandler.HealthCheck)
    }
    
    // Start server
    port := getEnv("AUTH_PORT", "8081")
    logger.WithField("port", port).Info("Starting Auth Service")
    
    if err := router.Run(":" + port); err != nil {
        logger.Fatal("Failed to start server:", err)
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

## 🧪 **Step 8: Write Comprehensive Tests**

Create `tests/unit/jwt_manager_test.go`:

```go
package unit

import (
    "testing"
    "time"

    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "microservice-lms-learning/internal/auth/jwt"
    "microservice-lms-learning/internal/shared/models"
)

func TestJWTManager_GenerateAccessToken(t *testing.T) {
    logger := logrus.New()
    logger.SetLevel(logrus.ErrorLevel) // Suppress logs during testing
    
    manager := jwt.NewJWTManager(jwt.JWTConfig{
        Secret:        "test-secret-key",
        AccessExpiry:  15 * time.Minute,
        RefreshExpiry: 7 * 24 * time.Hour,
        Issuer:        "test-issuer",
        Audience:      "test-audience",
    }, logger)
    
    user := &models.User{
        ID:          1,
        Email:       "test@example.com",
        Username:    "testuser",
        Role:        "student",
        Permissions: []string{"read:profile"},
        IsActive:    true,
    }
    
    token, err := manager.GenerateAccessToken(user, "session-123", "127.0.0.1", "test-agent")
    assert.NoError(t, err)
    assert.NotEmpty(t, token)
}

func TestJWTManager_ValidateToken(t *testing.T) {
    logger := logrus.New()
    logger.SetLevel(logrus.ErrorLevel)
    
    manager := jwt.NewJWTManager(jwt.JWTConfig{
        Secret:        "test-secret-key",
        AccessExpiry:  15 * time.Minute,
        RefreshExpiry: 7 * 24 * time.Hour,
        Issuer:        "test-issuer",
        Audience:      "test-audience",
    }, logger)
    
    user := &models.User{
        ID:          1,
        Email:       "test@example.com",
        Username:    "testuser",
        Role:        "student",
        Permissions: []string{"read:profile"},
        IsActive:    true,
    }
    
    token, err := manager.GenerateAccessToken(user, "session-123", "127.0.0.1", "test-agent")
    assert.NoError(t, err)
    
    claims, err := manager.ValidateToken(token)
    assert.NoError(t, err)
    assert.Equal(t, user.ID, claims.UserID)
    assert.Equal(t, user.Email, claims.Email)
    assert.Equal(t, user.Role, claims.Role)
}

func TestJWTManager_ValidateExpiredToken(t *testing.T) {
    logger := logrus.New()
    logger.SetLevel(logrus.ErrorLevel)
    
    manager := jwt.NewJWTManager(jwt.JWTConfig{
        Secret:        "test-secret-key",
        AccessExpiry:  -1 * time.Minute, // Expired
        RefreshExpiry: 7 * 24 * time.Hour,
        Issuer:        "test-issuer",
        Audience:      "test-audience",
    }, logger)
    
    user := &models.User{
        ID:          1,
        Email:       "test@example.com",
        Username:    "testuser",
        Role:        "student",
        Permissions: []string{"read:profile"},
        IsActive:    true,
    }
    
    token, err := manager.GenerateAccessToken(user, "session-123", "127.0.0.1", "test-agent")
    assert.NoError(t, err)
    
    _, err = manager.ValidateToken(token)
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "expired")
}
```

Create `tests/integration/auth_service_test.go`:

```go
package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "microservice-lms-learning/internal/auth/handler"
    "microservice-lms-learning/internal/auth/jwt"
    "microservice-lms-learning/internal/auth/password"
    "microservice-lms-learning/internal/auth/service"
    "microservice-lms-learning/internal/auth/storage"
    "microservice-lms-learning/internal/shared/models"
)

func TestAuthService_Integration(t *testing.T) {
    // Setup Redis (use test database)
    redisClient := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
        DB:   1, // Use test database
    })
    
    // Clean up before test
    redisClient.FlushDB(nil)
    defer redisClient.FlushDB(nil)
    
    // Setup logger
    logger := logrus.New()
    logger.SetLevel(logrus.ErrorLevel)
    
    // Initialize components
    jwtManager := jwt.NewJWTManager(jwt.JWTConfig{
        Secret:        "test-secret-key",
        AccessExpiry:  15 * time.Minute,
        RefreshExpiry: 7 * 24 * time.Hour,
        Issuer:        "test-issuer",
        Audience:      "test-audience",
    }, logger)
    
    passwordManager := password.NewPasswordManager(logger)
    tokenStorage := storage.NewRedisTokenStorage(redisClient, logger)
    authService := service.NewAuthService(jwtManager, passwordManager, tokenStorage, logger)
    authHandler := handler.NewAuthHandler(authService, logger)
    
    // Setup Gin
    gin.SetMode(gin.TestMode)
    router := gin.New()
    router.POST("/auth/login", authHandler.Login)
    router.POST("/auth/refresh", authHandler.RefreshToken)
    router.POST("/auth/validate", authHandler.ValidateToken)
    
    t.Run("Login Flow", func(t *testing.T) {
        // Test login
        loginReq := models.AuthRequest{
            Email:    "test@example.com",
            Password: "password123",
        }
        
        reqBody, _ := json.Marshal(loginReq)
        req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(reqBody))
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("User-Agent", "test-agent")
        
        w := httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusOK, w.Code)
        
        var loginResp models.AuthResponse
        err := json.Unmarshal(w.Body.Bytes(), &loginResp)
        assert.NoError(t, err)
        assert.NotEmpty(t, loginResp.AccessToken)
        assert.NotEmpty(t, loginResp.RefreshToken)
        assert.Equal(t, "Bearer", loginResp.TokenType)
        
        // Test token validation
        validateReq := models.TokenValidationRequest{
            Token: loginResp.AccessToken,
        }
        
        reqBody, _ = json.Marshal(validateReq)
        req = httptest.NewRequest("POST", "/auth/validate", bytes.NewBuffer(reqBody))
        req.Header.Set("Content-Type", "application/json")
        
        w = httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusOK, w.Code)
        
        var validateResp models.TokenValidationResponse
        err = json.Unmarshal(w.Body.Bytes(), &validateResp)
        assert.NoError(t, err)
        assert.True(t, validateResp.Valid)
        assert.NotNil(t, validateResp.Claims)
        
        // Test token refresh
        refreshReq := models.RefreshTokenRequest{
            RefreshToken: loginResp.RefreshToken,
        }
        
        reqBody, _ = json.Marshal(refreshReq)
        req = httptest.NewRequest("POST", "/auth/refresh", bytes.NewBuffer(reqBody))
        req.Header.Set("Content-Type", "application/json")
        
        w = httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusOK, w.Code)
        
        var refreshResp models.AuthResponse
        err = json.Unmarshal(w.Body.Bytes(), &refreshResp)
        assert.NoError(t, err)
        assert.NotEmpty(t, refreshResp.AccessToken)
        assert.NotEmpty(t, refreshResp.RefreshToken)
    })
}
```

## 🚀 **Step 9: Create Environment Configuration**

Create `.env`:

```bash
# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-here-must-be-at-least-32-characters
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=7d
JWT_ISSUER=auth-service
JWT_AUDIENCE=lms-api

# Redis Configuration
REDIS_URL=localhost:6379
REDIS_PASSWORD=

# Server Configuration
AUTH_PORT=8081
AUTH_HOST=localhost
GIN_MODE=debug

# Password Configuration
PASSWORD_MIN_LENGTH=8
PASSWORD_MAX_LENGTH=128
PASSWORD_BCRYPT_COST=12
```

## 🧪 **Step 10: Run Tests and Start Service**

### Run Tests

```bash
# Run unit tests
go test ./tests/unit/... -v

# Run integration tests
go test ./tests/integration/... -v

# Run all tests with coverage
go test ./... -v -cover
```

### Start Redis

```bash
# Start Redis (if not already running)
docker run -d --name redis -p 6379:6379 redis:alpine
```

### Start Auth Service

```bash
# Start the service
go run cmd/auth/main.go
```

### Test the Service

```bash
# Test login
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Test token validation
curl -X POST http://localhost:8081/api/v1/auth/validate \
  -H "Content-Type: application/json" \
  -d '{"token":"YOUR_ACCESS_TOKEN_HERE"}'

# Test token refresh
curl -X POST http://localhost:8081/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"YOUR_REFRESH_TOKEN_HERE"}'

# Test health check
curl http://localhost:8081/api/v1/health
```

## 🎯 **Exercise Completion Checklist**

- [ ] **JWT Manager implemented** with token generation and validation
- [ ] **Password Manager implemented** with bcrypt hashing and validation
- [ ] **Token Storage implemented** with Redis integration
- [ ] **Auth Service implemented** with authentication flow
- [ ] **HTTP Handlers implemented** with proper error handling
- [ ] **Main application created** with configuration
- [ ] **Comprehensive tests written** for all components
- [ ] **Environment configuration** set up
- [ ] **Service tested** and working correctly
- [ ] **Production-ready features** implemented (logging, monitoring, error handling)

## 🚀 **Next Steps**

After completing this exercise, you'll be ready for:
- **LESSON_9_AUTH_SERVICE_2_MIDDLEWARE.md** - Authentication middleware implementation
- **LESSON_10_AUTH_SERVICE_3_SECURITY.md** - Production security features
- **EXERCISE_9_AUTH_SERVICE_2_MIDDLEWARE.md** - Middleware implementation exercise
- **EXERCISE_10_AUTH_SERVICE_3_SECURITY.md** - Security implementation exercise

This exercise provides a solid foundation for JWT authentication with production-level features!
