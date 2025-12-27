# 🎯 Exercise 3: Build Authentication Service with JWT

## 🎯 Goal

Build the **Authentication Service** - the security foundation of your microservices system with:

- **Database per Service**: Own dedicated PostgreSQL database (`auth_db`)
- JWT token generation and validation
- Password hashing and verification
- Service-to-service communication
- Event publishing
- Comprehensive security
- Integration with User Service

## 📋 What You'll Build

A complete Authentication Service that:

- **Connects to its own PostgreSQL database** (`auth_db` on port 5433)
- **Manages authentication data independently** (no shared database)
- Handles user registration and login
- Generates and validates JWT tokens
- Manages refresh tokens
- Communicates with User Service via HTTP
- Publishes authentication events
- Provides middleware for other services
- Implements security best practices

## 🗄️ Database per Service Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                Authentication Service Architecture              │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Auth      │ │   User      │ │   Course    │
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │auth_db  │ │ │ │user_db  │ │ │ │course_db│ │
│ │Port:5433│ │ │ │Port:5432│ │ │ │Port:5434│ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│Enrollment   │ │  Content    │ │ Notification│
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │enroll_db│ │ │ │content_db│ │ │ │notify_db│ │
│ │Port:5435│ │ │ │Port:5436│ │ │ │Port:5437│ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
```

**Key Benefits:**

- ✅ **Data Ownership**: Auth Service owns all authentication data
- ✅ **Independent Scaling**: Scale auth database separately
- ✅ **Fault Isolation**: Auth database failure doesn't affect other services
- ✅ **Schema Evolution**: Change auth schema without affecting other services
- ✅ **Service Communication**: HTTP calls to User Service for user validation

## 🚀 Step-by-Step Instructions

### Step 1: Set Up Dependencies

Add the required dependencies to your `go.mod`:

```bash
# Add JWT library
go get github.com/golang-jwt/jwt/v5

# Add HTTP client for service communication
go get github.com/go-resty/resty/v2

# Add validation library
go get github.com/go-playground/validator/v10

# Add Redis for events (we'll use this later)
go get github.com/redis/go-redis/v9

# Add golang-migrate/migrate for database migrations
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file
```

### Step 2: Create Auth Models and Events

Create `internal/shared/models/auth.go`:

```go
package models

import (
    "time"
)

// AuthRequest represents authentication request
type AuthRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=6"`
}

// RegisterRequest represents user registration request
type RegisterRequest struct {
    Username  string   `json:"username" validate:"required,min=3,max=50"`
    Email     string   `json:"email" validate:"required,email"`
    Password  string   `json:"password" validate:"required,min=6"`
    FirstName string   `json:"first_name" validate:"required,min=1,max=50"`
    LastName  string   `json:"last_name" validate:"required,min=1,max=50"`
    Role      UserRole `json:"role" validate:"required"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    TokenType    string `json:"token_type"`
    ExpiresIn    int    `json:"expires_in"`
    User         *UserResponse `json:"user"`
}

// RefreshTokenRequest represents refresh token request
type RefreshTokenRequest struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}

// LogoutRequest represents logout request
type LogoutRequest struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}

// JWTClaims represents JWT token claims
type JWTClaims struct {
    UserID int      `json:"sub"`
    Email  string   `json:"email"`
    Role   UserRole `json:"role"`
    IssuedAt int64  `json:"iat"`
    ExpiresAt int64 `json:"exp"`
    Issuer  string  `json:"iss"`
}

// Valid checks if the claims are valid
func (c *JWTClaims) Valid() error {
    if time.Now().Unix() > c.ExpiresAt {
        return fmt.Errorf("token has expired")
    }
    return nil
}

// RefreshToken represents a refresh token
type RefreshToken struct {
    ID        int       `json:"id" db:"id"`
    UserID    int       `json:"user_id" db:"user_id"`
    Token     string    `json:"token" db:"token"`
    ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// IsExpired checks if the refresh token is expired
func (rt *RefreshToken) IsExpired() bool {
    return time.Now().After(rt.ExpiresAt)
}

// ValidateRequest represents token validation request
type ValidateRequest struct {
    Token string `json:"token" validate:"required"`
}

// ValidateResponse represents token validation response
type ValidateResponse struct {
    Valid  bool        `json:"valid"`
    Claims *JWTClaims  `json:"claims,omitempty"`
    Error  string      `json:"error,omitempty"`
}
```

Create `internal/shared/events/events.go`:

```go
package events

import (
    "time"
)

// EventType represents the type of event
type EventType string

const (
    EventTypeUserCreated   EventType = "user.created"
    EventTypeUserLoggedIn  EventType = "user.logged_in"
    EventTypeUserLoggedOut EventType = "user.logged_out"
)

// Event represents a domain event
type Event struct {
    Type      EventType   `json:"type"`
    Source    string      `json:"source"`
    Timestamp time.Time   `json:"timestamp"`
    Data      interface{} `json:"data"`
}

// UserCreatedData represents user created event data
type UserCreatedData struct {
    UserID    int    `json:"user_id"`
    Email     string `json:"email"`
    Username  string `json:"username"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Role      string `json:"role"`
}

// UserLoggedInData represents user logged in event data
type UserLoggedInData struct {
    UserID int    `json:"user_id"`
    Email  string `json:"email"`
    Role   string `json:"role"`
}

// UserLoggedOutData represents user logged out event data
type UserLoggedOutData struct {
    UserID int    `json:"user_id"`
    Email  string `json:"email"`
}

// EventPublisher handles event publishing
type EventPublisher struct {
    redisURL string
}

// NewEventPublisher creates a new event publisher
func NewEventPublisher(redisURL string) *EventPublisher {
    return &EventPublisher{
        redisURL: redisURL,
    }
}

// Publish publishes an event
func (p *EventPublisher) Publish(event *Event) error {
    // TODO: Implement Redis publishing
    // For now, just log the event
    return nil
}
```

### Step 3: Set Up Auth Service Database Migrations

Create migration files for Auth Service:

```bash
# Create migration files for Auth Service
migrate create -ext sql -dir migrations/auth -seq create_sessions_table
migrate create -ext sql -dir migrations/auth -seq create_tokens_table
migrate create -ext sql -dir migrations/auth -seq create_refresh_tokens_table
```

**`migrations/auth/000001_create_sessions_table.up.sql`:**

```sql
-- Auth Service Database: auth_db
-- This database contains ONLY authentication-related data
-- No foreign keys to other services (database per service pattern)

CREATE TABLE IF NOT EXISTS sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- References user in User Service (no FK constraint)
    session_token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_token ON sessions(session_token);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);
```

**`migrations/auth/000001_create_sessions_table.down.sql`:**

```sql
-- Rollback: Drop sessions table
DROP INDEX IF EXISTS idx_sessions_user_id;
DROP INDEX IF EXISTS idx_sessions_token;
DROP INDEX IF EXISTS idx_sessions_expires_at;
DROP TABLE IF EXISTS sessions;
```

**`migrations/auth/000002_create_tokens_table.up.sql`:**

```sql
-- Create tokens table for JWT token management
CREATE TABLE IF NOT EXISTS tokens (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- References user in User Service (no FK constraint)
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    token_type VARCHAR(50) NOT NULL DEFAULT 'access',
    expires_at TIMESTAMP NOT NULL,
    is_revoked BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_tokens_user_id ON tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_tokens_hash ON tokens(token_hash);
CREATE INDEX IF NOT EXISTS idx_tokens_expires_at ON tokens(expires_at);
CREATE INDEX IF NOT EXISTS idx_tokens_is_revoked ON tokens(is_revoked);
```

**`migrations/auth/000002_create_tokens_table.down.sql`:**

```sql
-- Rollback: Drop tokens table
DROP INDEX IF EXISTS idx_tokens_user_id;
DROP INDEX IF EXISTS idx_tokens_hash;
DROP INDEX IF EXISTS idx_tokens_expires_at;
DROP INDEX IF EXISTS idx_tokens_is_revoked;
DROP TABLE IF EXISTS tokens;
```

**`migrations/auth/000003_create_refresh_tokens_table.up.sql`:**

```sql
-- Create refresh tokens table
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- References user in User Service (no FK constraint)
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    is_revoked BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_hash ON refresh_tokens(token_hash);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_is_revoked ON refresh_tokens(is_revoked);
```

**`migrations/auth/000003_create_refresh_tokens_table.down.sql`:**

```sql
-- Rollback: Drop refresh tokens table
DROP INDEX IF EXISTS idx_refresh_tokens_user_id;
DROP INDEX IF EXISTS idx_refresh_tokens_hash;
DROP INDEX IF EXISTS idx_refresh_tokens_expires_at;
DROP INDEX IF EXISTS idx_refresh_tokens_is_revoked;
DROP TABLE IF EXISTS refresh_tokens;
```

### Step 4: Create JWT Utilities

Create `internal/shared/utils/jwt.go`:

```go
package utils

import (
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "microservice-lms-learning/internal/shared/models"
)

// JWTManager handles JWT operations
type JWTManager struct {
    secret     string
    expiryTime time.Duration
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(secret string, expiryTime time.Duration) *JWTManager {
    return &JWTManager{
        secret:     secret,
        expiryTime: expiryTime,
    }
}

// GenerateToken generates a new JWT token
func (j *JWTManager) GenerateToken(user *models.User) (string, error) {
    now := time.Now()
    claims := &models.JWTClaims{
        UserID:    user.ID,
        Email:     user.Email,
        Role:      user.Role,
        IssuedAt:  now.Unix(),
        ExpiresAt: now.Add(j.expiryTime).Unix(),
        Issuer:    "auth-service",
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(j.secret))
}

// ValidateToken validates a JWT token
func (j *JWTManager) ValidateToken(tokenString string) (*models.JWTClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &models.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(j.secret), nil
    })

    if err != nil {
        return nil, fmt.Errorf("failed to parse token: %w", err)
    }

    if claims, ok := token.Claims.(*models.JWTClaims); ok && token.Valid {
        return claims, nil
    }

    return nil, fmt.Errorf("invalid token")
}

// ExtractClaims extracts claims from a token without validation
func (j *JWTManager) ExtractClaims(tokenString string) (*models.JWTClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &models.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(j.secret), nil
    })

    if err != nil {
        return nil, fmt.Errorf("failed to parse token: %w", err)
    }

    if claims, ok := token.Claims.(*models.JWTClaims); ok {
        return claims, nil
    }

    return nil, fmt.Errorf("invalid token claims")
}
```

### Step 4: Create Password Utilities

Create `internal/shared/utils/password.go`:

```go
package utils

import (
    "fmt"
    "golang.org/x/crypto/bcrypt"
)

// PasswordManager handles password operations
type PasswordManager struct {
    cost int
}

// NewPasswordManager creates a new password manager
func NewPasswordManager() *PasswordManager {
    return &PasswordManager{
        cost: bcrypt.DefaultCost,
    }
}

// HashPassword hashes a password
func (p *PasswordManager) HashPassword(password string) (string, error) {
    hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), p.cost)
    if err != nil {
        return "", fmt.Errorf("failed to hash password: %w", err)
    }
    return string(hashedBytes), nil
}

// VerifyPassword verifies a password against its hash
func (p *PasswordManager) VerifyPassword(hashedPassword, password string) error {
    return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// ValidatePasswordStrength validates password strength
func (p *PasswordManager) ValidatePasswordStrength(password string) error {
    if len(password) < 6 {
        return fmt.Errorf("password must be at least 6 characters long")
    }
    
    if len(password) > 128 {
        return fmt.Errorf("password must be less than 128 characters long")
    }
    
    // Add more validation rules as needed
    return nil
}
```

### Step 5: Create Refresh Token Repository

Create `internal/auth/repository/refresh_token_repository.go`:

```go
package repository

import (
    "database/sql"
    "fmt"
    "time"

    "microservice-lms-learning/internal/shared/models"
)

// RefreshTokenRepository handles refresh token database operations
type RefreshTokenRepository struct {
    db *sql.DB
}

// NewRefreshTokenRepository creates a new refresh token repository
func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
    return &RefreshTokenRepository{db: db}
}

// Create creates a new refresh token
func (r *RefreshTokenRepository) Create(token *models.RefreshToken) error {
    query := `
        INSERT INTO refresh_tokens (user_id, token, expires_at, created_at)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `
    
    token.CreatedAt = time.Now()
    
    err := r.db.QueryRow(
        query,
        token.UserID, token.Token, token.ExpiresAt, token.CreatedAt,
    ).Scan(&token.ID)
    
    if err != nil {
        return fmt.Errorf("failed to create refresh token: %w", err)
    }
    
    return nil
}

// GetByToken retrieves a refresh token by token string
func (r *RefreshTokenRepository) GetByToken(token string) (*models.RefreshToken, error) {
    query := `
        SELECT id, user_id, token, expires_at, created_at
        FROM refresh_tokens WHERE token = $1
    `
    
    refreshToken := &models.RefreshToken{}
    err := r.db.QueryRow(query, token).Scan(
        &refreshToken.ID, &refreshToken.UserID, &refreshToken.Token,
        &refreshToken.ExpiresAt, &refreshToken.CreatedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("refresh token not found")
        }
        return nil, fmt.Errorf("failed to get refresh token: %w", err)
    }
    
    return refreshToken, nil
}

// Delete deletes a refresh token
func (r *RefreshTokenRepository) Delete(token string) error {
    query := `DELETE FROM refresh_tokens WHERE token = $1`
    
    result, err := r.db.Exec(query, token)
    if err != nil {
        return fmt.Errorf("failed to delete refresh token: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("refresh token not found")
    }
    
    return nil
}

// DeleteByUserID deletes all refresh tokens for a user
func (r *RefreshTokenRepository) DeleteByUserID(userID int) error {
    query := `DELETE FROM refresh_tokens WHERE user_id = $1`
    
    _, err := r.db.Exec(query, userID)
    if err != nil {
        return fmt.Errorf("failed to delete refresh tokens for user: %w", err)
    }
    
    return nil
}

// CleanupExpired deletes expired refresh tokens
func (r *RefreshTokenRepository) CleanupExpired() error {
    query := `DELETE FROM refresh_tokens WHERE expires_at < NOW()`
    
    _, err := r.db.Exec(query)
    if err != nil {
        return fmt.Errorf("failed to cleanup expired tokens: %w", err)
    }
    
    return nil
}
```

### Step 6: Create User Service Client

Create `internal/auth/client/user_client.go`:

```go
package client

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "microservice-lms-learning/internal/shared/models"
)

// UserServiceClient handles communication with User Service
type UserServiceClient struct {
    baseURL string
    client  *http.Client
}

// NewUserServiceClient creates a new user service client
func NewUserServiceClient(baseURL string) *UserServiceClient {
    return &UserServiceClient{
        baseURL: baseURL,
        client: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

// GetUser retrieves a user by ID
func (c *UserServiceClient) GetUser(id int) (*models.User, error) {
    url := fmt.Sprintf("%s/users?id=%d", c.baseURL, id)
    
    resp, err := c.client.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("user service returned status %d", resp.StatusCode)
    }
    
    var user models.User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("failed to decode user response: %w", err)
    }
    
    return &user, nil
}

// GetUserByEmail retrieves a user by email
func (c *UserServiceClient) GetUserByEmail(email string) (*models.User, error) {
    url := fmt.Sprintf("%s/users?email=%s", c.baseURL, email)
    
    resp, err := c.client.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to get user by email: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("user service returned status %d", resp.StatusCode)
    }
    
    var user models.User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("failed to decode user response: %w", err)
    }
    
    return &user, nil
}

// CreateUser creates a new user
func (c *UserServiceClient) CreateUser(req *models.CreateUserRequest) (*models.User, error) {
    url := fmt.Sprintf("%s/users", c.baseURL)
    
    jsonData, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal user request: %w", err)
    }
    
    resp, err := c.client.Post(url, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusCreated {
        return nil, fmt.Errorf("user service returned status %d", resp.StatusCode)
    }
    
    var user models.User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("failed to decode user response: %w", err)
    }
    
    return &user, nil
}
```

### Step 7: Create Auth Service

Create `internal/auth/service/auth_service.go`:

```go
package service

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "time"

    "microservice-lms-learning/internal/auth/client"
    "microservice-lms-learning/internal/auth/repository"
    "microservice-lms-learning/internal/shared/events"
    "microservice-lms-learning/internal/shared/models"
    "microservice-lms-learning/internal/shared/utils"
)

// AuthService handles authentication business logic
type AuthService struct {
    refreshTokenRepo *repository.RefreshTokenRepository
    userClient       *client.UserServiceClient
    jwtManager       *utils.JWTManager
    passwordManager  *utils.PasswordManager
    eventPublisher   *events.EventPublisher
}

// NewAuthService creates a new auth service
func NewAuthService(
    refreshTokenRepo *repository.RefreshTokenRepository,
    userClient *client.UserServiceClient,
    jwtManager *utils.JWTManager,
    passwordManager *utils.PasswordManager,
    eventPublisher *events.EventPublisher,
) *AuthService {
    return &AuthService{
        refreshTokenRepo: refreshTokenRepo,
        userClient:       userClient,
        jwtManager:       jwtManager,
        passwordManager:  passwordManager,
        eventPublisher:   eventPublisher,
    }
}

// Register handles user registration
func (s *AuthService) Register(req *models.RegisterRequest) (*models.AuthResponse, error) {
    // Validate password strength
    if err := s.passwordManager.ValidatePasswordStrength(req.Password); err != nil {
        return nil, fmt.Errorf("invalid password: %w", err)
    }
    
    // Check if user already exists via User Service
    if _, err := s.userClient.GetUserByEmail(req.Email); err == nil {
        return nil, fmt.Errorf("user with email %s already exists", req.Email)
    }
    
    if _, err := s.userClient.GetUserByUsername(req.Username); err == nil {
        return nil, fmt.Errorf("user with username %s already exists", req.Username)
    }
    
    // Hash password
    hashedPassword, err := s.passwordManager.HashPassword(req.Password)
    if err != nil {
        return nil, fmt.Errorf("failed to hash password: %w", err)
    }
    
    // Create user via User Service
    user, err := s.userClient.CreateUser(&models.CreateUserRequest{
        Username:     req.Username,
        Email:        req.Email,
        Password:     req.Password, // User Service will hash it
        FirstName:    req.FirstName,
        LastName:     req.LastName,
        Role:         req.Role,
    })
    if err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    
    // Publish user created event
    if err := s.publishUserCreatedEvent(user); err != nil {
        // Log error but don't fail registration
        fmt.Printf("Warning: failed to publish user created event: %v\n", err)
    }
    
    // Generate tokens
    return s.generateAuthResponse(user)
}

// Login handles user login
func (s *AuthService) Login(req *models.AuthRequest) (*models.AuthResponse, error) {
    // Get user by email via User Service
    user, err := s.userClient.GetUserByEmail(req.Email)
    if err != nil {
        return nil, fmt.Errorf("invalid credentials")
    }
    
    // Check if user is active
    if !user.IsActive() {
        return nil, fmt.Errorf("user account is inactive")
    }
    
    // Verify password
    if err := s.passwordManager.VerifyPassword(user.PasswordHash, req.Password); err != nil {
        return nil, fmt.Errorf("invalid credentials")
    }
    
    // Publish user logged in event
    if err := s.publishUserLoggedInEvent(user); err != nil {
        // Log error but don't fail login
        fmt.Printf("Warning: failed to publish user logged in event: %v\n", err)
    }
    
    // Generate tokens
    return s.generateAuthResponse(user)
}

// RefreshToken handles token refresh
func (s *AuthService) RefreshToken(req *models.RefreshTokenRequest) (*models.AuthResponse, error) {
    // Get refresh token
    refreshToken, err := s.refreshTokenRepo.GetByToken(req.RefreshToken)
    if err != nil {
        return nil, fmt.Errorf("invalid refresh token")
    }
    
    // Check if token is expired
    if refreshToken.IsExpired() {
        s.refreshTokenRepo.Delete(req.RefreshToken)
        return nil, fmt.Errorf("refresh token has expired")
    }
    
    // Get user
    user, err := s.userRepo.GetByID(refreshToken.UserID)
    if err != nil {
        return nil, fmt.Errorf("user not found")
    }
    
    // Check if user is still active
    if !user.IsActive() {
        s.refreshTokenRepo.DeleteByUserID(user.ID)
        return nil, fmt.Errorf("user account is inactive")
    }
    
    // Delete old refresh token
    s.refreshTokenRepo.Delete(req.RefreshToken)
    
    // Generate new tokens
    return s.generateAuthResponse(user)
}

// Logout handles user logout
func (s *AuthService) Logout(req *models.LogoutRequest) error {
    return s.refreshTokenRepo.Delete(req.RefreshToken)
}

// ValidateToken validates a JWT token
func (s *AuthService) ValidateToken(token string) (*models.JWTClaims, error) {
    return s.jwtManager.ValidateToken(token)
}

// generateAuthResponse generates access and refresh tokens
func (s *AuthService) generateAuthResponse(user *models.User) (*models.AuthResponse, error) {
    // Generate access token
    accessToken, err := s.jwtManager.GenerateToken(user)
    if err != nil {
        return nil, fmt.Errorf("failed to generate access token: %w", err)
    }
    
    // Generate refresh token
    refreshToken, err := s.generateRefreshToken()
    if err != nil {
        return nil, fmt.Errorf("failed to generate refresh token: %w", err)
    }
    
    // Store refresh token
    refreshTokenModel := &models.RefreshToken{
        UserID:    user.ID,
        Token:     refreshToken,
        ExpiresAt: time.Now().Add(7 * 24 * time.Hour), // 7 days
    }
    
    if err := s.refreshTokenRepo.Create(refreshTokenModel); err != nil {
        return nil, fmt.Errorf("failed to store refresh token: %w", err)
    }
    
    return &models.AuthResponse{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        TokenType:    "Bearer",
        ExpiresIn:    3600, // 1 hour
        User:         user.ToResponse(),
    }, nil
}

// generateRefreshToken generates a random refresh token
func (s *AuthService) generateRefreshToken() (string, error) {
    bytes := make([]byte, 32)
    if _, err := rand.Read(bytes); err != nil {
        return "", fmt.Errorf("failed to generate random bytes: %w", err)
    }
    return hex.EncodeToString(bytes), nil
}

// publishUserCreatedEvent publishes user created event
func (s *AuthService) publishUserCreatedEvent(user *models.User) error {
    event := &events.Event{
        Type:      events.EventTypeUserCreated,
        Source:    "auth-service",
        Timestamp: time.Now(),
        Data: events.UserCreatedData{
            UserID:    user.ID,
            Email:     user.Email,
            Username:  user.Username,
            FirstName: user.FirstName,
            LastName:  user.LastName,
            Role:      user.Role,
        },
    }
    
    return s.eventPublisher.Publish(event)
}

// publishUserLoggedInEvent publishes user logged in event
func (s *AuthService) publishUserLoggedInEvent(user *models.User) error {
    event := &events.Event{
        Type:      events.EventTypeUserLoggedIn,
        Source:    "auth-service",
        Timestamp: time.Now(),
        Data: events.UserLoggedInData{
            UserID: user.ID,
            Email:  user.Email,
            Role:   user.Role,
        },
    }
    
    return s.eventPublisher.Publish(event)
}
```

### Step 8: Create Auth Handler

Create `internal/auth/handler/auth_handler.go`:

```go
package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "microservice-lms-learning/internal/auth/service"
    "microservice-lms-learning/internal/shared/models"
)

// AuthHandler handles HTTP requests for authentication
type AuthHandler struct {
    authService *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
    return &AuthHandler{
        authService: authService,
    }
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
    var req models.RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    response, err := h.authService.Register(&req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, response)
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
    var req models.AuthRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    response, err := h.authService.Login(&req)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, response)
}

// Refresh handles token refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
    var req models.RefreshTokenRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    response, err := h.authService.RefreshToken(&req)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, response)
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
    var req models.LogoutRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    if err := h.authService.Logout(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.Status(http.StatusNoContent)
}

// Validate handles token validation
func (h *AuthHandler) Validate(c *gin.Context) {
    var req models.ValidateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    claims, err := h.authService.ValidateToken(req.Token)
    if err != nil {
        response := models.ValidateResponse{
            Valid: false,
            Error: err.Error(),
        }
        c.JSON(http.StatusUnauthorized, response)
        return
    }
    
    response := models.ValidateResponse{
        Valid:  true,
        Claims: claims,
    }
    
    c.JSON(http.StatusOK, response)
}
```

### Step 9: Create Auth Service Main

Create `cmd/auth/main.go`:

```go
package main

import (
    "log"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "microservice-lms-learning/internal/auth/client"
    "microservice-lms-learning/internal/auth/handler"
    "microservice-lms-learning/internal/auth/repository"
    "microservice-lms-learning/internal/auth/service"
    "microservice-lms-learning/internal/shared/config"
    "microservice-lms-learning/internal/shared/database"
    "microservice-lms-learning/internal/shared/events"
    "microservice-lms-learning/internal/shared/utils"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Load configuration
    cfg := config.Load()
    
    // Connect to database
    dbConfig := database.Config{
        Host:     cfg.Database.Host,
        Port:     cfg.Database.Port,
        User:     cfg.Database.User,
        Password: cfg.Database.Password,
        DBName:   cfg.Database.Name,
        SSLMode:  "disable",
    }
    
    dbConn, err := database.NewConnection(dbConfig)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer dbConn.Close()
    
    // Run migrations
    migrator := database.NewMigrator(dbConn.DB)
    if err := migrator.RunMigrations("./migrations"); err != nil {
        log.Fatalf("Failed to run migrations: %v", err)
    }
    
    // Initialize repositories
    refreshTokenRepo := repository.NewRefreshTokenRepository(dbConn.DB)
    
    // Initialize clients
    userClient := client.NewUserServiceClient(cfg.Services.UserServiceURL)
    
    // Initialize utilities
    jwtManager := utils.NewJWTManager(cfg.JWT.Secret, time.Hour)
    passwordManager := utils.NewPasswordManager()
    
    // Initialize event publisher
    eventPublisher := events.NewEventPublisher(cfg.Services.RedisURL)
    
    // Initialize service
    authService := service.NewAuthService(
        refreshTokenRepo,
        userClient,
        jwtManager,
        passwordManager,
        eventPublisher,
    )
    
    // Initialize handler
    authHandler := handler.NewAuthHandler(authService)
    
    // Set Gin mode
    gin.SetMode(cfg.GinMode)
    
    // Create Gin router
    router := gin.Default()
    
    // Add middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    
    // Health check endpoint
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "status":  "healthy",
            "service": "auth-service",
        })
    })
    
    // API routes
    api := router.Group("/api/v1")
    {
        // Auth routes
        auth := api.Group("/auth")
        {
            auth.POST("/register", authHandler.Register)
            auth.POST("/login", authHandler.Login)
            auth.POST("/refresh", authHandler.Refresh)
            auth.POST("/logout", authHandler.Logout)
            auth.POST("/validate", authHandler.Validate)
        }
    }
    
    // Start server
    port := ":" + cfg.Server.Port
    log.Printf("🚀 Starting Auth Service on port %s", port)
    log.Printf("📊 Health check: http://localhost%s/health", port)
    log.Printf("🔐 Auth API: http://localhost%s/api/v1/auth", port)
    
    if err := router.Run(port); err != nil {
        log.Fatalf("❌ Server failed to start: %v", err)
    }
}

// CORS middleware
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

### Step 10: Update Configuration

Update `internal/shared/config/config.go`:

```go
package config

import (
    "os"
    "strconv"
)

// Config holds all configuration for the application
type Config struct {
    Database DatabaseConfig
    Server   ServerConfig
    JWT      JWTConfig
    Services ServicesConfig
}

// DatabaseConfig holds database-specific configuration
type DatabaseConfig struct {
    Host     string
    Port     int
    User     string
    Password string
    Name     string
}

// ServerConfig holds server-specific configuration
type ServerConfig struct {
    Port string
    Host string
}

// JWTConfig holds JWT-specific configuration
type JWTConfig struct {
    Secret string
    Expiry string
}

// ServicesConfig holds service URLs
type ServicesConfig struct {
    UserServiceURL string
    RedisURL       string
}

// Load loads configuration from environment variables
func Load() *Config {
    return &Config{
        Database: DatabaseConfig{
            Host:     getEnv("DB_HOST", "localhost"),
            Port:     getEnvAsInt("DB_PORT", 5432),
            User:     getEnv("DB_USER", "postgres"),
            Password: getEnv("DB_PASSWORD", "password"),
            Name:     getEnv("DB_NAME", "lms_db"),
        },
        Server: ServerConfig{
            Port: getEnv("AUTH_PORT", "8081"),
            Host: getEnv("AUTH_HOST", "localhost"),
        },
        JWT: JWTConfig{
            Secret: getEnv("JWT_SECRET", "your-super-secret-jwt-key-here"),
            Expiry: getEnv("JWT_EXPIRY", "1h"),
        },
        Services: ServicesConfig{
            UserServiceURL: getEnv("USER_SERVICE_URL", "http://localhost:8082"),
            RedisURL:       getEnv("REDIS_URL", "redis://localhost:6379"),
        },
    }
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

// getEnvAsInt gets an environment variable as integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if intValue, err := strconv.Atoi(value); err == nil {
            return intValue
        }
    }
    return defaultValue
}
```

### Step 11: Create Database Migration

Create `migrations/002_create_refresh_tokens_table.sql`:

```sql
-- Create refresh_tokens table
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token ON refresh_tokens(token);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

-- Create function to cleanup expired tokens
CREATE OR REPLACE FUNCTION cleanup_expired_tokens()
RETURNS void AS $$
BEGIN
    DELETE FROM refresh_tokens WHERE expires_at < NOW();
END;
$$ LANGUAGE plpgsql;
```

### Step 12: Update Environment File

Update `.env`:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=lms_db

# Service Ports
AUTH_PORT=8081
AUTH_HOST=localhost
USER_PORT=8082
USER_HOST=localhost

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-here
JWT_EXPIRY=1h

# Service URLs
USER_SERVICE_URL=http://localhost:8082
REDIS_URL=redis://localhost:6379

# Environment
GIN_MODE=debug
```

### Step 13: Test Your Auth Service with golang-migrate

```bash
# Start PostgreSQL for Auth Service (Database per Service)
docker run -d --name postgres-auth \
  -e POSTGRES_DB=auth_db \
  -e POSTGRES_USER=auth_user \
  -e POSTGRES_PASSWORD=auth_password \
  -p 5433:5432 postgres:15

# Run Auth Service migrations using golang-migrate
migrate -path migrations/auth -database "postgres://auth_user:auth_password@localhost:5433/auth_db?sslmode=disable" up

# Check migration status
migrate -path migrations/auth -database "postgres://auth_user:auth_password@localhost:5433/auth_db?sslmode=disable" version

# Start User Service (in one terminal)
go run cmd/user/main.go

# Start Auth Service (in another terminal)
go run cmd/auth/main.go

# Test endpoints
curl http://localhost:8081/health

# Register a user
curl -X POST http://localhost:8081/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User",
    "role": "student"
  }'

# Login
curl -X POST http://localhost:8081/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'

# Validate token
curl -X POST http://localhost:8081/auth/validate \
  -H "Content-Type: application/json" \
  -d '{
    "token": "YOUR_JWT_TOKEN_HERE"
  }'
```

## 🎯 Learning Objectives Check

After completing this exercise, you should understand:

- [ ] How JWT tokens work and are implemented
- [ ] How to hash and verify passwords securely
- [ ] How services communicate with each other
- [ ] How to implement refresh token rotation
- [ ] How to handle authentication errors
- [ ] How to structure authentication services
- [ ] How to implement security best practices

## 🚀 Next Steps

1. **Add Tests** - Write comprehensive tests for authentication
2. **Add Middleware** - Create JWT middleware for other services
3. **Add Events** - Publish authentication events
4. **Add Rate Limiting** - Prevent brute force attacks
5. **Add Logging** - Implement security audit logging

## 🤔 Questions to Answer

1. Why do we use JWT instead of sessions?
2. How do refresh tokens improve security?
3. What are the benefits of service-to-service communication?
4. How do we handle token expiration?
5. What security measures should we implement?

## 🎉 Congratulations

You've built a complete Authentication Service with JWT! This is the security foundation for your microservices system.

**What you've learned:**

- JWT token generation and validation
- Password hashing and verification
- Service-to-service communication
- Refresh token management
- Security best practices
- Error handling and validation

**Next lesson**: We'll add the API Gateway to orchestrate all services!

Keep practicing and don't hesitate to ask questions! 🚀
