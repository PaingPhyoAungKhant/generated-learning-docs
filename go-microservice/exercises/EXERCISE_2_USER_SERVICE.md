# 🎯 Exercise 2: Build Your First Microservice with Database

## 🎯 Goal

Build the **User Service** - your first real microservice with:

- **Database per Service**: Own dedicated PostgreSQL database (`user_db`)
- Repository pattern implementation
- CRUD operations
- Event publishing
- Proper testing
- Docker containerization

## 📋 What You'll Build

A complete User Service that:

- **Connects to its own PostgreSQL database** (`user_db` on port 5432)
- **Manages user data independently** (no shared database)
- **Publishes events** when users are created/updated
- **Has proper error handling** and validation
- **Includes comprehensive tests**
- **Can be containerized** with Docker

## 🗄️ Database per Service Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    User Service Architecture                    │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   User      │ │   Course    │ │ Enrollment  │
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │user_db  │ │ │ │course_db│ │ │ │enroll_db│ │
│ │Port:5432│ │ │ │Port:5433│ │ │ │Port:5434│ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
```

**Key Benefits:**

- ✅ **Data Ownership**: User Service owns all user data
- ✅ **Independent Scaling**: Scale user database separately
- ✅ **Fault Isolation**: User database failure doesn't affect other services
- ✅ **Schema Evolution**: Change user schema without affecting other services

## 🚀 Step-by-Step Instructions

### Step 1: Set Up Dependencies

First, add the required dependencies to your `go.mod`:

```bash
# Add PostgreSQL driver
go get github.com/lib/pq

# Add environment variable support
go get github.com/joho/godotenv

# Add Redis for events (we'll use this later)
go get github.com/redis/go-redis    v9

# Add JWT for authentication
go get github.com/golang-jwt/jwt/v5

# Add password hashing
go get golang.org/x/crypto/bcrypt
```

### Step 2: Set Up golang-migrate/migrate for User Service

First, install the golang-migrate/migrate tool:

```bash
# Install the migrate CLI tool
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Add to your go.mod
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file
```

Create migration files for User Service:

```bash
# Create migration files for User Service
migrate create -ext sql -dir migrations/user -seq create_users_table
migrate create -ext sql -dir migrations/user -seq add_user_indexes
```

This creates the following files:

- `migrations/user/000001_create_users_table.up.sql`
- `migrations/user/000001_create_users_table.down.sql`
- `migrations/user/000002_add_user_indexes.up.sql`
- `migrations/user/000002_add_user_indexes.down.sql`

Now edit the migration files:

**`migrations/user/000001_create_users_table.up.sql`:**

```sql
-- User Service Database: user_db
-- This database contains ONLY user-related data
-- No foreign keys to other services (database per service pattern)

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'student',
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger to automatically update updated_at
CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

**`migrations/user/000001_create_users_table.down.sql`:**

```sql
-- Rollback: Drop users table and related objects
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS users;
```

**`migrations/user/000002_add_user_indexes.up.sql`:**

```sql
-- Add indexes for better performance
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_active ON users(active);

-- Add check constraint to ensure role is valid
ALTER TABLE users ADD CONSTRAINT chk_users_role 
CHECK (role IN ('student', 'instructor', 'admin'));
```

**`migrations/user/000002_add_user_indexes.down.sql`:**

```sql
-- Rollback: Remove indexes and constraints
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_role;
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_username;
DROP INDEX IF EXISTS idx_users_role;
DROP INDEX IF EXISTS idx_users_active;
```

### Step 3: Create User Model

Create `internal/shared/models/user.go`:

```go
package models

import (
    "time"
)

// User represents a user in the system
type User struct {
    ID           int       `json:"id" db:"id"`
    Username     string    `json:"username" db:"username"`
    Email        string    `json:"email" db:"email"`
    PasswordHash string    `json:"-" db:"password_hash"` // Never expose password hash
    FirstName    string    `json:"first_name" db:"first_name"`
    LastName     string    `json:"last_name" db:"last_name"`
    Role         UserRole  `json:"role" db:"role"`
    Active       bool      `json:"active" db:"active"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// UserRole represents the possible user roles
type UserRole string

const (
    RoleStudent    UserRole = "student"
    RoleInstructor UserRole = "instructor"
    RoleAdmin      UserRole = "admin"
)

// IsValidRole checks if the role is valid  
func (r UserRole) IsValid() bool {
    return r == RoleStudent || r == RoleInstructor || r == RoleAdmin
}

// String returns the string representation of the role
func (r UserRole) String() string {
    return string(r)
}

// GetDisplayName returns the user's display name
func (u *User) GetDisplayName() string {
    if u.FirstName != "" && u.LastName != "" {
        return u.FirstName + " " + u.LastName
    }
    return u.Username
}

// IsActive checks if the user is active
func (u *User) IsActive() bool {
    return u.Active
}

// CanAccess checks if the user has the required role
func (u *User) CanAccess(requiredRole UserRole) bool {
    if !u.IsActive() {
        return false
    }
    
    // Admin can access everything
    if u.Role == RoleAdmin {
        return true
    }
    
    // Instructor can access student-level content
    if u.Role == RoleInstructor && requiredRole == RoleStudent {
        return true
    }
    
    // Exact role match
    return u.Role == requiredRole
}

// CreateUserRequest represents the request to create a user
type CreateUserRequest struct {
    Username  string   `json:"username" validate:"required,min=3,max=50"`
    Email     string   `json:"email" validate:"required,email"`
    Password  string   `json:"password" validate:"required,min=6"`
    FirstName string   `json:"first_name" validate:"required,min=1,max=50"`
    LastName  string   `json:"last_name" validate:"required,min=1,max=50"`
    Role      UserRole `json:"role" validate:"required"`
}

// UpdateUserRequest represents the request to update a user
type UpdateUserRequest struct {
    Username  *string   `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
    Email     *string   `json:"email,omitempty" validate:"omitempty,email"`
    FirstName *string   `json:"first_name,omitempty" validate:"omitempty,min=1,max=50"`
    LastName  *string   `json:"last_name,omitempty" validate:"omitempty,min=1,max=50"`
    Role      *UserRole `json:"role,omitempty"`
    Active    *bool     `json:"active,omitempty"`
}

// UserResponse represents the response when returning user data
type UserResponse struct {
    ID        int       `json:"id"`
    Username  string    `json:"username"`
    Email     string    `json:"email"`
    FirstName string    `json:"first_name"`
    LastName  string    `json:"last_name"`
    Role      UserRole  `json:"role"`
    Active    bool      `json:"active"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// ToResponse converts a User to UserResponse
func (u *User) ToResponse() *UserResponse {
    return &UserResponse{
        ID:        u.ID,
        Username:  u.Username,
        Email:     u.Email,
        FirstName: u.FirstName,
        LastName:  u.LastName,
        Role:      u.Role,
        Active:    u.Active,
        CreatedAt: u.CreatedAt,
        UpdatedAt: u.UpdatedAt,
    }
}
```

### Step 4: Create Database Connection

Create `internal/shared/database/connection.go`:

```go
package database

import (
    "database/sql"
    "fmt"
    "log"
    "time"

    _ "github.com/lib/pq" // PostgreSQL driver
)

// Config holds database configuration
type Config struct {
    Host     string
    Port     int
    User     string
    Password string
    DBName   string
    SSLMode  string
}

// Connection represents a database connection
type Connection struct {
    DB *sql.DB
}

// NewConnection creates a new database connection
func NewConnection(cfg Config) (*Connection, error) {
    // Build connection string
    dsn := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
    )

    // Open connection
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // Configure connection pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)

    // Test connection
    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    log.Printf("✅ Connected to database: %s", cfg.DBName)
    return &Connection{DB: db}, nil
}

// Close closes the database connection
func (c *Connection) Close() error {
    if c.DB != nil {
        return c.DB.Close()
    }
    return nil
}

// Health checks if the database is healthy
func (c *Connection) Health() error {
    return c.DB.Ping()
}
```

### Step 5: Create User Repository

Create `internal/user/repository/user_repository.go`:

```go
package repository

import (
    "database/sql"
    "fmt"
    "time"

    "microservice-lms-learning/internal/shared/models"
)

// UserRepository handles user database operations
type UserRepository struct {
    db *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(user *models.User) error {
    query := `
        INSERT INTO users (username, email, password_hash, first_name, last_name, role, active, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id
    `
    
    now := time.Now()
    user.CreatedAt = now
    user.UpdatedAt = now
    
    err := r.db.QueryRow(
        query,
        user.Username, user.Email, user.PasswordHash, user.FirstName, user.LastName,
        user.Role, user.Active, user.CreatedAt, user.UpdatedAt,
    ).Scan(&user.ID)
    
    if err != nil {
        return fmt.Errorf("failed to create user: %w", err)
    }
    
    return nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(id int) (*models.User, error) {
    query := `
        SELECT id, username, email, password_hash, first_name, last_name, role, active, created_at, updated_at
        FROM users WHERE id = $1
    `
    
    user := &models.User{}
    err := r.db.QueryRow(query, id).Scan(
        &user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName,
        &user.LastName, &user.Role, &user.Active, &user.CreatedAt, &user.UpdatedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("user not found")
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    return user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
    query := `
        SELECT id, username, email, password_hash, first_name, last_name, role, active, created_at, updated_at
        FROM users WHERE email = $1
    `
    
    user := &models.User{}
    err := r.db.QueryRow(query, email).Scan(
        &user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName,
        &user.LastName, &user.Role, &user.Active, &user.CreatedAt, &user.UpdatedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("user not found")
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    return user, nil
}

// GetByUsername retrieves a user by username
func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
    query := `
        SELECT id, username, email, password_hash, first_name, last_name, role, active, created_at, updated_at
        FROM users WHERE username = $1
    `
    
    user := &models.User{}
    err := r.db.QueryRow(query, username).Scan(
        &user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName,
        &user.LastName, &user.Role, &user.Active, &user.CreatedAt, &user.UpdatedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("user not found")
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    return user, nil
}

// Update updates a user
func (r *UserRepository) Update(user *models.User) error {
    query := `
        UPDATE users 
        SET username = $2, email = $3, password_hash = $4, first_name = $5, last_name = $6, 
            role = $7, active = $8, updated_at = $9
        WHERE id = $1
    `
    
    user.UpdatedAt = time.Now()
    
    result, err := r.db.Exec(
        query,
        user.ID, user.Username, user.Email, user.PasswordHash, user.FirstName,
        user.LastName, user.Role, user.Active, user.UpdatedAt,
    )
    
    if err != nil {
        return fmt.Errorf("failed to update user: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("user not found")
    }
    
    return nil
}

// Delete deletes a user
func (r *UserRepository) Delete(id int) error {
    query := `DELETE FROM users WHERE id = $1`
    
    result, err := r.db.Exec(query, id)
    if err != nil {
        return fmt.Errorf("failed to delete user: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("user not found")
    }
    
    return nil
}

// List retrieves users with pagination
func (r *UserRepository) List(limit, offset int) ([]*models.User, error) {
    query := `
        SELECT id, username, email, password_hash, first_name, last_name, role, active, created_at, updated_at
        FROM users 
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `
    
    rows, err := r.db.Query(query, limit, offset)
    if err != nil {
        return nil, fmt.Errorf("failed to list users: %w", err)
    }
    defer rows.Close()
    
    var users []*models.User
    for rows.Next() {
        user := &models.User{}
        err := rows.Scan(
            &user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName,
            &user.LastName, &user.Role, &user.Active, &user.CreatedAt, &user.UpdatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan user: %w", err)
        }
        users = append(users, user)
    }
    
    return users, rows.Err()
}

// Count returns the total number of users
func (r *UserRepository) Count() (int, error) {
    query := `SELECT COUNT(*) FROM users`
    
    var count int
    err := r.db.QueryRow(query).Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to count users: %w", err)
    }
    
    return count, nil
}
```

### Step 6: Create User Service

Create `internal/user/service/user_service.go`:

```go
package service

import (
    "fmt"
    "time"

    "golang.org/x/crypto/bcrypt"
    "microservice-lms-learning/internal/shared/models"
    "microservice-lms-learning/internal/user/repository"
)

// UserService handles user business logic
type UserService struct {
    userRepo *repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo *repository.UserRepository) *UserService {
    return &UserService{
        userRepo: userRepo,
    }
}

// CreateUser creates a new user
func (s *UserService) CreateUser(req *models.CreateUserRequest) (*models.User, error) {
    // Validate role
    if !req.Role.IsValid() {
        return nil, fmt.Errorf("invalid role: %s", req.Role)
    }
    
    // Check if user already exists
    if _, err := s.userRepo.GetByEmail(req.Email); err == nil {
        return nil, fmt.Errorf("user with email %s already exists", req.Email)
    }
    
    if _, err := s.userRepo.GetByUsername(req.Username); err == nil {
        return nil, fmt.Errorf("user with username %s already exists", req.Username)
    }
    
    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, fmt.Errorf("failed to hash password: %w", err)
    }
    
    // Create user
    user := &models.User{
        Username:     req.Username,
        Email:        req.Email,
        PasswordHash: string(hashedPassword),
        FirstName:    req.FirstName,
        LastName:     req.LastName,
        Role:         req.Role,
        Active:       true,
    }
    
    if err := s.userRepo.Create(user); err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    
    return user, nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(id int) (*models.User, error) {
    return s.userRepo.GetByID(id)
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
    return s.userRepo.GetByEmail(email)
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(id int, req *models.UpdateUserRequest) (*models.User, error) {
    // Get existing user
    user, err := s.userRepo.GetByID(id)
    if err != nil {
        return nil, err
    }
    
    // Update fields if provided
    if req.Username != nil {
        // Check if username is already taken
        if existingUser, err := s.userRepo.GetByUsername(*req.Username); err == nil && existingUser.ID != id {
            return nil, fmt.Errorf("username %s is already taken", *req.Username)
        }
        user.Username = *req.Username
    }
    
    if req.Email != nil {
        // Check if email is already taken
        if existingUser, err := s.userRepo.GetByEmail(*req.Email); err == nil && existingUser.ID != id {
            return nil, fmt.Errorf("email %s is already taken", *req.Email)
        }
        user.Email = *req.Email
    }
    
    if req.FirstName != nil {
        user.FirstName = *req.FirstName
    }
    
    if req.LastName != nil {
        user.LastName = *req.LastName
    }
    
    if req.Role != nil {
        if !req.Role.IsValid() {
            return nil, fmt.Errorf("invalid role: %s", *req.Role)
        }
        user.Role = *req.Role
    }
    
    if req.Active != nil {
        user.Active = *req.Active
    }
    
    // Update in database
    if err := s.userRepo.Update(user); err != nil {
        return nil, err
    }
    
    return user, nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(id int) error {
    return s.userRepo.Delete(id)
}

// ListUsers retrieves users with pagination
func (s *UserService) ListUsers(limit, offset int) ([]*models.User, int, error) {
    users, err := s.userRepo.List(limit, offset)
    if err != nil {
        return nil, 0, err
    }
    
    total, err := s.userRepo.Count()
    if err != nil {
        return nil, 0, err
    }
    
    return users, total, nil
}

// VerifyPassword verifies a user's password
func (s *UserService) VerifyPassword(user *models.User, password string) error {
    return bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
}

// ChangePassword changes a user's password
func (s *UserService) ChangePassword(userID int, oldPassword, newPassword string) error {
    // Get user
    user, err := s.userRepo.GetByID(userID)
    if err != nil {
        return err
    }
    
    // Verify old password
    if err := s.VerifyPassword(user, oldPassword); err != nil {
        return fmt.Errorf("invalid old password")
    }
    
    // Hash new password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
    if err != nil {
        return fmt.Errorf("failed to hash new password: %w", err)
    }
    
    // Update password
    user.PasswordHash = string(hashedPassword)
    return s.userRepo.Update(user)
}
```

### Step 7: Create User Handler

Create `internal/user/handler/user_handler.go`:

```go
package handler

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "microservice-lms-learning/internal/shared/models"
    "microservice-lms-learning/internal/user/service"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
    userService *service.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *service.UserService) *UserHandler {
    return &UserHandler{
        userService: userService,
    }
}

// CreateUser handles user creation
func (h *UserHandler) CreateUser(c *gin.Context) {
    var req models.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    user, err := h.userService.CreateUser(&req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, user.ToResponse())
}

// GetUser handles getting a user by ID
func (h *UserHandler) GetUser(c *gin.Context) {
    idStr := c.Param("id")
    if idStr == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }
    
    id, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }
    
    user, err := h.userService.GetUser(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, user.ToResponse())
}

// UpdateUser handles updating a user
func (h *UserHandler) UpdateUser(c *gin.Context) {
    idStr := c.Param("id")
    if idStr == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }
    
    id, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }
    
    var req models.UpdateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    user, err := h.userService.UpdateUser(id, &req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, user.ToResponse())
}

// DeleteUser handles deleting a user
func (h *UserHandler) DeleteUser(c *gin.Context) {
    idStr := c.Param("id")
    if idStr == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }
    
    id, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }
    
    if err := h.userService.DeleteUser(id); err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    
    c.Status(http.StatusNoContent)
}

// ListUsers handles listing users with pagination
func (h *UserHandler) ListUsers(c *gin.Context) {
    limitStr := c.DefaultQuery("limit", "10")
    offsetStr := c.DefaultQuery("offset", "0")
    
    limit := 10 // default
    offset := 0 // default
    
    if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
        limit = l
    }
    
    if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
        offset = o
    }
    
    users, total, err := h.userService.ListUsers(limit, offset)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    response := gin.H{
        "users": users,
        "total": total,
        "limit": limit,
        "offset": offset,
    }
    
    c.JSON(http.StatusOK, response)
}
```

### Step 8: Create User Service Main

Create `cmd/user/main.go`:

```go
package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "microservice-lms-learning/internal/shared/config"
    "microservice-lms-learning/internal/shared/database"
    "microservice-lms-learning/internal/user/handler"
    "microservice-lms-learning/internal/user/repository"
    "microservice-lms-learning/internal/user/service"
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
    
    // Initialize repository
    userRepo := repository.NewUserRepository(dbConn.DB)
    
    // Initialize service
    userService := service.NewUserService(userRepo)
    
    // Initialize handler
    userHandler := handler.NewUserHandler(userService)
    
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
            "service": "user-service",
        })
    })
    
    // API routes
    api := router.Group("/api/v1")
    {
        // User routes
        users := api.Group("/users")
        {
            users.GET("", userHandler.ListUsers)
            users.POST("", userHandler.CreateUser)
            users.GET("/:id", userHandler.GetUser)
            users.PUT("/:id", userHandler.UpdateUser)
            users.DELETE("/:id", userHandler.DeleteUser)
        }
    }
    
    // Start server
    port := ":" + cfg.Server.Port
    log.Printf("🚀 Starting User Service on port %s", port)
    log.Printf("📊 Health check: http://localhost%s/health", port)
    log.Printf("👥 Users API: http://localhost%s/api/v1/users", port)
    
    if err := router.Run(port); err != nil {
        log.Fatalf("❌ Server failed to start: %v", err)
    }
}

// CORS middleware
func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-User-ID")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

### Step 9: Update Configuration for Database per Service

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
}

// DatabaseConfig holds database-specific configuration
type DatabaseConfig struct {
    Host     string
    Port     int
    User     string
    Password string
    Name     string  // Service-specific database name
}

// ServerConfig holds server-specific configuration
type ServerConfig struct {
    Port string
    Host string
}

// Load loads configuration from environment variables
func Load() *Config {
    return &Config{
        Database: DatabaseConfig{
            Host:     getEnv("DB_HOST", "localhost"),
            Port:     getEnvAsInt("DB_PORT", 5432),  // User Service database port
            User:     getEnv("DB_USER", "user_user"), // User Service database user
            Password: getEnv("DB_PASSWORD", "user_password"), // User Service database password
            Name:     getEnv("DB_NAME", "user_db"),   // User Service database name
        },
        Server: ServerConfig{
            Port: getEnv("USER_PORT", "8082"),
            Host: getEnv("USER_HOST", "localhost"),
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

### Step 10: Create Environment File for User Service

Create `.env`:

```bash
# User Service Database Configuration (Database per Service)
DB_HOST=localhost
DB_PORT=5432
DB_USER=user_user
DB_PASSWORD=user_password
DB_NAME=user_db

# Service Ports
USER_PORT=8082
USER_HOST=localhost

# Environment
GIN_MODE=debug
```

**Note**: Each service will have its own `.env` file with service-specific database configuration.

### Step 11: Test Your User Service - Choose Your Database Setup

You have **two options** for setting up the database. Choose based on your learning goals:

## 🎯 **Option A: Local PostgreSQL (Recommended for Exercise 2)**

**Best for**: Learning database fundamentals, understanding connections, and getting started quickly.

### Setup Local PostgreSQL

```bash
# 1. Install PostgreSQL locally (if not already installed)
# Windows: Download from https://www.postgresql.org/download/windows/
# macOS: brew install postgresql
# Ubuntu: sudo apt-get install postgresql postgresql-contrib

# 2. Start PostgreSQL service
# Windows: Start PostgreSQL service from Services
# macOS: brew services start postgresql
# Ubuntu: sudo systemctl start postgresql

# 3. Create user database and user
sudo -u postgres psql
```

In PostgreSQL prompt:

```sql
-- Create user database
CREATE DATABASE user_db;

-- Create user for the database
CREATE USER user_user WITH PASSWORD 'user_password';

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE user_db TO user_user;
GRANT ALL ON SCHEMA public TO user_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO user_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO user_user;

-- Exit
\q
```

### Run User Service with Local PostgreSQL

```bash
# Run User Service migrations using golang-migrate
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up

# Check migration status
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" version

# Run your User Service
go run cmd/user/main.go

# Test endpoints
curl http://localhost:8082/health
curl http://localhost:8082/api/v1/users
curl -X POST http://localhost:8082/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123","first_name":"Test","last_name":"User","role":"student"}'
```

## 🐳 **Option B: Docker PostgreSQL (For Containerization Learning)**

**Best for**: Learning Docker concepts and preparing for later exercises with multiple services.

### Setup Docker PostgreSQL

```bash
# Start PostgreSQL for User Service (Database per Service)
docker run -d --name postgres-user \
  -e POSTGRES_DB=user_db \
  -e POSTGRES_USER=user_user \
  -e POSTGRES_PASSWORD=user_password \
  -p 5432:5432 postgres:15

# Run User Service migrations using golang-migrate
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up

# Check migration status
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" version

# Run your User Service
go run cmd/user/main.go

# Test endpoints
curl http://localhost:8082/health
curl http://localhost:8082/api/v1/users
curl -X POST http://localhost:8082/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123","first_name":"Test","last_name":"User","role":"student"}'
```

## 📚 **Learning Progression Guide**

### **Exercise 2 (User Service)**

- **Recommended**: Local PostgreSQL
- **Focus**: Database fundamentals, migrations, Go database connections
- **Why**: Simpler setup, focus on learning Go and database concepts

### **Exercise 3 (Auth Service)**

- **Recommended**: Docker PostgreSQL
- **Focus**: Multiple services, service communication
- **Why**: Start learning containerization, multiple databases

### **Exercise 4 (API Gateway)**

- **Recommended**: Docker for all services
- **Focus**: Service orchestration, load balancing
- **Why**: Real microservices environment

### **Exercise 5+ (Course, Enrollment Services)**

- **Required**: Docker for all services
- **Focus**: Full microservices architecture
- **Why**: Production-like environment with multiple services

## 🎯 **My Recommendation for Exercise 2**

**Start with Local PostgreSQL** because:

- ✅ **Simpler Setup**: Focus on learning Go and database concepts
- ✅ **Faster Development**: No Docker overhead
- ✅ **Better Learning**: Understand database connections first
- ✅ **Easier Debugging**: Direct database access for troubleshooting

**Switch to Docker in Exercise 3** when you start working with multiple services.

**Database per Service Benefits:**

- ✅ User Service has its own database (`user_db`)
- ✅ No shared database with other services
- ✅ Independent scaling and optimization
- ✅ Fault isolation
- ✅ Professional migration management with golang-migrate/migrate

### Step 12: Add Comprehensive Tests

Create `internal/user/service/user_service_test.go`:

```go
package service

import (
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "microservice-lms-learning/internal/shared/models"
)

// MockUserRepository for testing
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) CreateUser(user *models.User) (*models.User, error) {
    args := m.Called(user)
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByID(id int) (*models.User, error) {
    args := m.Called(id)
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByEmail(email string) (*models.User, error) {
    args := m.Called(email)
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) UpdateUser(user *models.User) (*models.User, error) {
    args := m.Called(user)
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) DeleteUser(id int) error {
    args := m.Called(id)
    return args.Error(0)
}

func (m *MockUserRepository) ListUsers(filters models.UserFilters, pagination models.PaginationParams) ([]*models.User, int, error) {
    args := m.Called(filters, pagination)
    return args.Get(0).([]*models.User), args.Int(1), args.Error(2)
}

func TestUserService_CreateUser(t *testing.T) {
    t.Run("should create user successfully", func(t *testing.T) {
        // Arrange
        mockRepo := &MockUserRepository{}
        service := NewUserService(mockRepo)
        
        req := &models.CreateUserRequest{
            Email:     "test@example.com",
            Username:  "testuser",
            Password:  "password123",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
        }
        
        expectedUser := &models.User{
            ID:        1,
            Email:     "test@example.com",
            Username:  "testuser",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
            CreatedAt: time.Now(),
        }
        
        mockRepo.On("CreateUser", mock.AnythingOfType("*models.User")).Return(expectedUser, nil)
        
        // Act
        user, err := service.CreateUser(req)
        
        // Assert
        assert.NoError(t, err)
        assert.Equal(t, expectedUser.Email, user.Email)
        assert.Equal(t, expectedUser.Username, user.Username)
        assert.Equal(t, expectedUser.FirstName, user.FirstName)
        assert.Equal(t, expectedUser.LastName, user.LastName)
        assert.Equal(t, expectedUser.Role, user.Role)
        mockRepo.AssertExpectations(t)
    })
    
    t.Run("should return error for invalid email", func(t *testing.T) {
        // Arrange
        mockRepo := &MockUserRepository{}
        service := NewUserService(mockRepo)
        
        req := &models.CreateUserRequest{
            Email:     "invalid-email",
            Username:  "testuser",
            Password:  "password123",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
        }
        
        // Act
        user, err := service.CreateUser(req)
        
        // Assert
        assert.Error(t, err)
        assert.Nil(t, user)
        assert.Contains(t, err.Error(), "invalid email")
    })
    
    t.Run("should return error for weak password", func(t *testing.T) {
        // Arrange
        mockRepo := &MockUserRepository{}
        service := NewUserService(mockRepo)
        
        req := &models.CreateUserRequest{
            Email:     "test@example.com",
            Username:  "testuser",
            Password:  "123",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
        }
        
        // Act
        user, err := service.CreateUser(req)
        
        // Assert
        assert.Error(t, err)
        assert.Nil(t, user)
        // assert.Contains(t, err.Error(), "password too weak")
    })
}

func TestUserService_GetUser(t *testing.T) {
    t.Run("should return user by ID", func(t *testing.T) {
        // Arrange
        mockRepo := &MockUserRepository{}
        service := NewUserService(mockRepo)
        
        expectedUser := &models.User{
            ID:        1,
            Email:     "test@example.com",
            Username:  "testuser",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
        }
        
        mockRepo.On("GetUserByID", 1).Return(expectedUser, nil)
        
        // Act
        user, err := service.GetUser(1)
        
        // Assert
        assert.NoError(t, err)
        assert.Equal(t, expectedUser.ID, user.ID)
        assert.Equal(t, expectedUser.Email, user.Email)
        mockRepo.AssertExpectations(t)
    })
    
    t.Run("should return error for non-existent user", func(t *testing.T) {
        // Arrange
        mockRepo := &MockUserRepository{}
        service := NewUserService(mockRepo)
        
        mockRepo.On("GetUserByID", 999).Return((*models.User)(nil), assert.AnError)
        
        // Act
        user, err := service.GetUser(999)
        
        // Assert
        assert.Error(t, err)
        assert.Nil(t, user)
        mockRepo.AssertExpectations(t)
    })
}

func TestUserService_UpdateUser(t *testing.T) {
    t.Run("should update user successfully", func(t *testing.T) {
        // Arrange
        mockRepo := &MockUserRepository{}
        service := NewUserService(mockRepo)
        
        existingUser := &models.User{
            ID:        1,
            Email:     "test@example.com",
            Username:  "testuser",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
        }
        
        updatedUser := &models.User{
            ID:        1,
            Email:     "test@example.com",
            Username:  "testuser",
            FirstName: "Updated",
            LastName:  "Name",
            Role:      "student",
        }
        
        req := &models.UpdateUserRequest{
            FirstName: "Updated",
            LastName:  "Name",
        }
        
        mockRepo.On("GetUserByID", 1).Return(existingUser, nil)
        mockRepo.On("UpdateUser", mock.AnythingOfType("*models.User")).Return(updatedUser, nil)
        
        // Act
        user, err := service.UpdateUser(1, req)
        
        // Assert
        assert.NoError(t, err)
        assert.Equal(t, "Updated", user.FirstName)
        assert.Equal(t, "Name", user.LastName)
        mockRepo.AssertExpectations(t)
    })
}

func TestUserService_DeleteUser(t *testing.T) {
    t.Run("should delete user successfully", func(t *testing.T) {
        // Arrange
        mockRepo := &MockUserRepository{}
        service := NewUserService(mockRepo)
        
        existingUser := &models.User{
            ID:   1,
            Email: "test@example.com",
        }
        
        mockRepo.On("GetUserByID", 1).Return(existingUser, nil)
        mockRepo.On("DeleteUser", 1).Return(nil)
        
        // Act
        err := service.DeleteUser(1)
        
        // Assert
        assert.NoError(t, err)
        mockRepo.AssertExpectations(t)
    })
    
    t.Run("should return error for non-existent user", func(t *testing.T) {
        // Arrange
        mockRepo := &MockUserRepository{}
        service := NewUserService(mockRepo)
        
        mockRepo.On("GetUserByID", 999).Return((*models.User)(nil), assert.AnError)
        
        // Act
        err := service.DeleteUser(999)
        
        // Assert
        assert.Error(t, err)
        mockRepo.AssertExpectations(t)
    })
}
```

Create `internal/user/handler/user_handler_test.go`:

```go
package handler

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "microservice-lms-learning/internal/shared/models"
)

// MockUserService for testing
type MockUserService struct {
    mock.Mock
}

func (m *MockUserService) CreateUser(req *models.CreateUserRequest) (*models.User, error) {
    args := m.Called(req)
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) GetUser(id int) (*models.User, error) {
    args := m.Called(id)
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) UpdateUser(id int, req *models.UpdateUserRequest) (*models.User, error) {
    args := m.Called(id, req)
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) DeleteUser(id int) error {
    args := m.Called(id)
    return args.Error(0)
}

func (m *MockUserService) ListUsers(filters models.UserFilters, pagination models.PaginationParams) ([]*models.User, int, error) {
    args := m.Called(filters, pagination)
    return args.Get(0).([]*models.User), args.Int(1), args.Error(2)
}

func TestUserHandler_CreateUser(t *testing.T) {
    t.Run("should create user successfully", func(t *testing.T) {
        // Arrange
        gin.SetMode(gin.TestMode)
        mockService := &MockUserService{}
        handler := NewUserHandler(mockService)
        
        router := gin.New()
        router.POST("/users", handler.CreateUser)
        
        reqBody := models.CreateUserRequest{
            Email:     "test@example.com",
            Username:  "testuser",
            Password:  "password123",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
        }
        
        expectedUser := &models.User{
            ID:        1,
            Email:     "test@example.com",
            Username:  "testuser",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
        }
        
        mockService.On("CreateUser", mock.AnythingOfType("*models.CreateUserRequest")).Return(expectedUser, nil)
        
        jsonBody, _ := json.Marshal(reqBody)
        req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
        req.Header.Set("Content-Type", "application/json")
        w := httptest.NewRecorder()
        
        // Act
        router.ServeHTTP(w, req)
        
        // Assert
        assert.Equal(t, http.StatusCreated, w.Code)
        
        var response models.UserResponse
        err := json.Unmarshal(w.Body.Bytes(), &response)
        assert.NoError(t, err)
        assert.Equal(t, expectedUser.Email, response.Email)
        assert.Equal(t, expectedUser.Username, response.Username)
        
        mockService.AssertExpectations(t)
    })
    
    t.Run("should return error for invalid request body", func(t *testing.T) {
        // Arrange
        gin.SetMode(gin.TestMode)
        mockService := &MockUserService{}
        handler := NewUserHandler(mockService)
        
        router := gin.New()
        router.POST("/users", handler.CreateUser)
        
        req := httptest.NewRequest("POST", "/users", bytes.NewBufferString("invalid json"))
        req.Header.Set("Content-Type", "application/json")
        w := httptest.NewRecorder()
        
        // Act
        router.ServeHTTP(w, req)
        
        // Assert
        assert.Equal(t, http.StatusBadRequest, w.Code)
        assert.Contains(t, w.Body.String(), "Invalid request body")
    })
}

func TestUserHandler_GetUser(t *testing.T) {
    t.Run("should return user by ID", func(t *testing.T) {
        // Arrange
        gin.SetMode(gin.TestMode)
        mockService := &MockUserService{}
        handler := NewUserHandler(mockService)
        
        router := gin.New()
        router.GET("/users/:id", handler.GetUser)
        
        expectedUser := &models.User{
            ID:        1,
            Email:     "test@example.com",
            Username:  "testuser",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
        }
        
        mockService.On("GetUser", 1).Return(expectedUser, nil)
        
        req := httptest.NewRequest("GET", "/users/1", nil)
        w := httptest.NewRecorder()
        
        // Act
        router.ServeHTTP(w, req)
        
        // Assert
        assert.Equal(t, http.StatusOK, w.Code)
        
        var response models.UserResponse
        err := json.Unmarshal(w.Body.Bytes(), &response)
        assert.NoError(t, err)
        assert.Equal(t, expectedUser.ID, response.ID)
        assert.Equal(t, expectedUser.Email, response.Email)
        
        mockService.AssertExpectations(t)
    })
    
    t.Run("should return error for non-existent user", func(t *testing.T) {
        // Arrange
        gin.SetMode(gin.TestMode)
        mockService := &MockUserService{}
        handler := NewUserHandler(mockService)
        
        router := gin.New()
        router.GET("/users/:id", handler.GetUser)
        
        mockService.On("GetUser", 999).Return((*models.User)(nil), assert.AnError)
        
        req := httptest.NewRequest("GET", "/users/999", nil)
        w := httptest.NewRecorder()
        
        // Act
        router.ServeHTTP(w, req)
        
        // Assert
        assert.Equal(t, http.StatusNotFound, w.Code)
        assert.Contains(t, w.Body.String(), "User not found")
        
        mockService.AssertExpectations(t)
    })
}
```

### Step 13: Run Tests

```bash
# Run tests
go test ./internal/user/... -v

# Run tests with coverage
go test ./internal/user/... -cover

# Run all tests
go test ./... -v
```

## 🎯 Learning Objectives Check

After completing this exercise, you should understand:

- [ ] How to set up database connections in Go
- [ ] How to implement the Repository pattern
- [ ] How to create and run database migrations
- [ ] How to structure a microservice with layers
- [ ] How to handle database errors properly
- [ ] How to implement CRUD operations
- [ ] How to use environment variables for configuration
- [ ] How to structure Go code with packages

## 🚀 Next Steps

1. **Add Tests** - Write comprehensive tests for your service
2. **Add Validation** - Implement input validation
3. **Add Events** - Publish events when users are created/updated
4. **Dockerize** - Create Dockerfile for the service
5. **Add Logging** - Implement structured logging

## 🤔 Questions to Answer

1. Why do we use the Repository pattern?
2. What are the benefits of database per service?
3. How does connection pooling work?
4. Why do we hash passwords?
5. What's the difference between a service and a handler?

## 🎉 Congratulations

You've built your first real microservice with a database! This is the foundation for the complete system.

**What you've learned:**

- Database connections and migrations
- Repository pattern implementation
- Service layer architecture
- HTTP handlers and routing
- Error handling and validation
- Configuration management

**Next lesson**: We'll add the Auth Service and JWT authentication!

Keep practicing and don't hesitate to ask questions! 🚀
