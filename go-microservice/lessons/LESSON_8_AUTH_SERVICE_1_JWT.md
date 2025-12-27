# 📚 Lesson 8: Authentication Service - JWT Fundamentals

## 🎯 Learning Objectives

By the end of this lesson, you will:
- **Master JWT structure and claims** with detailed examples
- **Implement JWT token generation** with proper security
- **Build JWT token validation** with comprehensive error handling
- **Create password hashing** with bcrypt and salt
- **Design token refresh mechanism** for security
- **Implement authentication flow** with proper error handling
- **Add comprehensive logging** for security events
- **Build production-ready JWT service** with monitoring

## 🔐 JWT Deep Dive

### JWT Structure Explained

**JWT consists of three parts separated by dots (.)**:
```
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c
```

**1. Header (Algorithm & Token Type)**
```json
{
  "alg": "HS256",
  "typ": "JWT"
}
```

**2. Payload (Claims)**
```json
{
  "sub": "1234567890",           // Subject (user ID)
  "name": "John Doe",             // User name
  "email": "john@example.com",    // User email
  "role": "student",              // User role
  "iat": 1516239022,             // Issued at
  "exp": 1516242622,             // Expires at
  "iss": "auth-service",         // Issuer
  "aud": "lms-api",              // Audience
  "jti": "unique-token-id"       // JWT ID
}
```

**3. Signature (Verification)**
```
HMACSHA256(
  base64UrlEncode(header) + "." +
  base64UrlEncode(payload),
  secret
)
```

### JWT Claims Deep Dive

**Standard Claims (RFC 7519)**:
```go
type StandardClaims struct {
    Issuer    string `json:"iss,omitempty"`    // Who issued the token
    Subject   string `json:"sub,omitempty"`    // Who the token is about
    Audience  string `json:"aud,omitempty"`    // Who the token is for
    ExpiresAt int64  `json:"exp,omitempty"`   // When the token expires
    NotBefore int64  `json:"nbf,omitempty"`  // When the token becomes valid
    IssuedAt  int64  `json:"iat,omitempty"`  // When the token was issued
    JWTID     string `json:"jti,omitempty"`  // Unique token identifier
}
```

**Custom Claims for LMS**:
```go
type LMSClaims struct {
    StandardClaims
    UserID    int    `json:"user_id"`    // Our user ID
    Email     string `json:"email"`      // User email
    Role      string `json:"role"`       // User role (student, instructor, admin)
    Permissions []string `json:"permissions"` // User permissions
    SessionID string `json:"session_id"` // Session identifier
    IPAddress string `json:"ip_address"`  // Client IP
    UserAgent string `json:"user_agent"` // Client user agent
}
```

## 🏗️ JWT Service Architecture

### Service Components

```
┌─────────────────────────────────────────────────────────────────┐
│                    JWT Authentication Service                     │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   JWT       │ │  Password   │ │   Token     │
│  Manager    │ │  Manager    │ │  Storage    │
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │Generate │ │ │ │  Hash    │ │ │ │ Refresh │ │
│ │Validate │ │ │ │ Verify   │ │ │ │ Revoke  │ │
│ │Refresh  │ │ │ │ Strength │ │ │ │ Cleanup │ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Event     │ │   Audit     │ │   Monitor   │
│ Publisher   │ │   Logger    │ │   Metrics   │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🔧 JWT Manager Implementation

### Core JWT Manager

```go
package jwt

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/sirupsen/logrus"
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

func (j *JWTManager) GenerateAccessToken(user *User, sessionID, ipAddress, userAgent string) (string, error) {
    now := time.Now()
    
    claims := &LMSClaims{
        StandardClaims: jwt.StandardClaims{
            Issuer:    j.issuer,
            Subject:   fmt.Sprintf("%d", user.ID),
            Audience:  j.audience,
            IssuedAt:  now.Unix(),
            ExpiresAt: now.Add(j.accessExpiry).Unix(),
            NotBefore: now.Unix(),
            JWTID:     j.generateJWTID(),
        },
        UserID:    user.ID,
        Email:     user.Email,
        Role:      user.Role,
        Permissions: user.Permissions,
        SessionID: sessionID,
        IPAddress: ipAddress,
        UserAgent: userAgent,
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
    
    claims := &RefreshTokenClaims{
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

func (j *JWTManager) ValidateToken(tokenString string) (*LMSClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &LMSClaims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(j.secret), nil
    })
    
    if err != nil {
        j.logger.WithError(err).Warn("Token validation failed")
        return nil, fmt.Errorf("token validation failed: %w", err)
    }
    
    if claims, ok := token.Claims.(*LMSClaims); ok && token.Valid {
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
    newAccessToken, err := j.GenerateAccessToken(&User{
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

## 🔐 Password Security Implementation

### Password Manager

```go
package password

import (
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

## 🔄 Token Storage and Management

### Token Storage Interface

```go
package storage

import (
    "context"
    "time"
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

## 📊 Monitoring and Metrics

### JWT Metrics

```go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

type JWTMetrics struct {
    tokensGenerated    prometheus.Counter
    tokensValidated    prometheus.Counter
    tokensRefreshed    prometheus.Counter
    tokensRevoked      prometheus.Counter
    validationFailures prometheus.Counter
    generationDuration prometheus.Histogram
    validationDuration prometheus.Histogram
}

func NewJWTMetrics() *JWTMetrics {
    return &JWTMetrics{
        tokensGenerated: promauto.NewCounter(prometheus.CounterOpts{
            Name: "jwt_tokens_generated_total",
            Help: "Total number of JWT tokens generated",
        }),
        tokensValidated: promauto.NewCounter(prometheus.CounterOpts{
            Name: "jwt_tokens_validated_total",
            Help: "Total number of JWT tokens validated",
        }),
        tokensRefreshed: promauto.NewCounter(prometheus.CounterOpts{
            Name: "jwt_tokens_refreshed_total",
            Help: "Total number of JWT tokens refreshed",
        }),
        tokensRevoked: promauto.NewCounter(prometheus.CounterOpts{
            Name: "jwt_tokens_revoked_total",
            Help: "Total number of JWT tokens revoked",
        }),
        validationFailures: promauto.NewCounter(prometheus.CounterOpts{
            Name: "jwt_validation_failures_total",
            Help: "Total number of JWT validation failures",
        }),
        generationDuration: promauto.NewHistogram(prometheus.HistogramOpts{
            Name: "jwt_generation_duration_seconds",
            Help: "Duration of JWT token generation",
        }),
        validationDuration: promauto.NewHistogram(prometheus.HistogramOpts{
            Name: "jwt_validation_duration_seconds",
            Help: "Duration of JWT token validation",
        }),
    }
}

func (m *JWTMetrics) RecordTokenGenerated() {
    m.tokensGenerated.Inc()
}

func (m *JWTMetrics) RecordTokenValidated() {
    m.tokensValidated.Inc()
}

func (m *JWTMetrics) RecordTokenRefreshed() {
    m.tokensRefreshed.Inc()
}

func (m *JWTMetrics) RecordTokenRevoked() {
    m.tokensRevoked.Inc()
}

func (m *JWTMetrics) RecordValidationFailure() {
    m.validationFailures.Inc()
}

func (m *JWTMetrics) RecordGenerationDuration(duration float64) {
    m.generationDuration.Observe(duration)
}

func (m *JWTMetrics) RecordValidationDuration(duration float64) {
    m.validationDuration.Observe(duration)
}
```

## 🚀 Production Configuration

### Environment Configuration

```bash
# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-here-must-be-at-least-32-characters
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=7d
JWT_ISSUER=auth-service
JWT_AUDIENCE=lms-api

# Password Configuration
PASSWORD_MIN_LENGTH=8
PASSWORD_MAX_LENGTH=128
PASSWORD_REQUIRE_UPPERCASE=true
PASSWORD_REQUIRE_LOWERCASE=true
PASSWORD_REQUIRE_NUMBERS=true
PASSWORD_REQUIRE_SPECIAL=true
PASSWORD_BCRYPT_COST=12

# Token Storage Configuration
REDIS_URL=redis://localhost:6379
TOKEN_CLEANUP_INTERVAL=1h
TOKEN_CLEANUP_BATCH_SIZE=1000

# Security Configuration
MAX_LOGIN_ATTEMPTS=5
LOCKOUT_DURATION=15m
SESSION_TIMEOUT=24h
```

### Health Check Implementation

```go
func (j *JWTManager) HealthCheck() gin.HandlerFunc {
    return func(c *gin.Context) {
        health := map[string]interface{}{
            "status":    "healthy",
            "timestamp": time.Now(),
            "version":   "1.0.0",
            "service":   "jwt-manager",
        }
        
        // Test JWT generation and validation
        testUser := &User{
            ID:    1,
            Email: "test@example.com",
            Role:  "admin",
        }
        
        start := time.Now()
        token, err := j.GenerateAccessToken(testUser, "test-session", "127.0.0.1", "test-agent")
        if err != nil {
            health["status"] = "unhealthy"
            health["error"] = "JWT generation failed"
            c.JSON(503, health)
            return
        }
        
        _, err = j.ValidateToken(token)
        if err != nil {
            health["status"] = "unhealthy"
            health["error"] = "JWT validation failed"
            c.JSON(503, health)
            return
        }
        
        health["jwt_test_duration_ms"] = time.Since(start).Milliseconds()
        health["jwt_test"] = "passed"
        
        c.JSON(200, health)
    }
}
```

This lesson provides comprehensive JWT implementation with production-level features including security, monitoring, error handling, and performance considerations!
