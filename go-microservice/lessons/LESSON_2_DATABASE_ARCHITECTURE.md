# 📚 Lesson 2: Database Architecture & Microservice Patterns

## 🎯 Learning Objectives

By the end of this lesson, you will:

- Understand **Database per Service** pattern
- Set up PostgreSQL connections in Go
- Create database migrations
- Understand the **Repository Pattern**
- Learn about **Event-Driven Architecture**
- See how we'll build toward **Kubernetes + Nginx** architecture

## 🏗️ The Full Architecture We're Building

```
┌─────────────────────────────────────────────────────────────────┐
│                    Client Applications                          │
│                    (Web, Mobile, API)                          │
└─────────────────────┬───────────────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────────┐
│                    Nginx Load Balancer                          │
│              (SSL Termination, Rate Limiting)                   │
└─────────────────────┬───────────────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────────┐
│                    API Gateway                                  │
│              (Kubernetes Service)                               │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Auth      │ │    User     │ │   Course    │
│  Service    │ │  Service    │ │  Service    │
│ (K8s Pod)   │ │ (K8s Pod)   │ │ (K8s Pod)   │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│Enrollment   │ │  Content    │ │    Redis    │
│  Service    │ │  Service    │ │  (Events)   │
│ (K8s Pod)   │ │ (K8s Pod)   │ │ (K8s Pod)   │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│ Auth DB     │ │ User DB     │ │ Course DB   │
│(PostgreSQL) │ │(PostgreSQL) │ │(PostgreSQL) │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│Enrollment   │ │ Content DB  │ │   k9s       │
│    DB       │ │(PostgreSQL) │ │Management   │
│(PostgreSQL) │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🗄️ Database per Service Pattern

### Why Database per Service?

**❌ WRONG: Shared Database (Current Implementation):**

```
┌─────────────────────────────────────┐
│        All Services                 │
│  ┌─────────────────────────────────┐│
│  │        Single Database          ││
│  │  ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐││
│  │  │Users│ │Auth │ │Course│ │Enroll│││
│  │  └─────┘ └─────┘ └─────┘ └─────┘││
│  └─────────────────────────────────┘│
└─────────────────────────────────────┘
```

**Problems with Shared Database:**

- ❌ **Tight Coupling**: Services share database schema
- ❌ **Data Ownership**: No clear data boundaries
- ❌ **Scaling Issues**: Cannot scale databases independently
- ❌ **Technology Lock-in**: All services must use same database
- ❌ **Schema Coupling**: Changes in one service affect others
- ❌ **Single Point of Failure**: Database failure affects all services

**✅ CORRECT: Database per Service:**

```
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│ Auth Service│ │ User Service│ │Course Service│
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │auth_db  │ │ │ │user_db  │ │ │ │course_db│ │
│ │Port:5432│ │ │ │Port:5433│ │ │ │Port:5434│ │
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

**Benefits of Database per Service:**

- ✅ **Loose Coupling**: Services don't share database schema
- ✅ **Data Ownership**: Each service owns its data completely
- ✅ **Independent Evolution**: Schema changes don't affect other services
- ✅ **Service-Specific Optimizations**: Each database optimized for its service
- ✅ **Independent Scaling**: Scale databases based on service needs
- ✅ **Technology Diversity**: Different databases per service if needed
- ✅ **Fault Isolation**: Database failures don't affect other services
- ✅ **Team Autonomy**: Independent development and deployment

## 🚀 Step-by-Step: Building the Database Layer

### Step 1: Database Connection Package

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

// Config holds database configuration for each service
type Config struct {
    Host     string
    Port     int
    User     string
    Password string
    DBName   string  // Service-specific database name
    SSLMode  string
}

// Service-specific database configurations
const (
    // User Service Database
    UserDBName     = "user_db"
    UserDBPort     = 5432
    UserDBUser     = "user_user"
    UserDBPassword = "user_password"
    
    // Auth Service Database
    AuthDBName     = "auth_db"
    AuthDBPort     = 5433
    AuthDBUser     = "auth_user"
    AuthDBPassword = "auth_password"
    
    // Course Service Database
    CourseDBName     = "course_db"
    CourseDBPort     = 5434
    CourseDBUser     = "course_user"
    CourseDBPassword = "course_password"
    
    // Enrollment Service Database
    EnrollmentDBName     = "enrollment_db"
    EnrollmentDBPort     = 5435
    EnrollmentDBUser     = "enrollment_user"
    EnrollmentDBPassword = "enrollment_password"
    
    // Content Service Database
    ContentDBName     = "content_db"
    ContentDBPort     = 5436
    ContentDBUser     = "content_user"
    ContentDBPassword = "content_password"
    
    // Notification Service Database
    NotificationDBName     = "notification_db"
    NotificationDBPort     = 5437
    NotificationDBUser     = "notification_user"
    NotificationDBPassword = "notification_password"
)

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

### Step 2: Database Migration with golang-migrate/migrate

We'll use the industry-standard `golang-migrate/migrate` tool for database migrations instead of a custom solution.

#### Install golang-migrate/migrate

```bash
# Install the migrate CLI tool
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Add to your go.mod
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file
```

#### Migration File Structure

Create the following directory structure for each service:

```
migrations/
├── user/
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   ├── 000002_add_user_indexes.up.sql
│   └── 000002_add_user_indexes.down.sql
├── auth/
│   ├── 000001_create_sessions_table.up.sql
│   ├── 000001_create_sessions_table.down.sql
│   ├── 000002_create_tokens_table.up.sql
│   └── 000002_create_tokens_table.down.sql
├── course/
│   ├── 000001_create_courses_table.up.sql
│   ├── 000001_create_courses_table.down.sql
│   ├── 000002_create_offerings_table.up.sql
│   └── 000002_create_offerings_table.down.sql
└── enrollment/
    ├── 000001_create_enrollments_table.up.sql
    ├── 000001_create_enrollments_table.down.sql
    ├── 000002_create_analytics_table.up.sql
    └── 000002_create_analytics_table.down.sql
```

#### Migration Helper Package

Create `internal/shared/database/migrate.go`:

```go
package database

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    "os/exec"
    "path/filepath"
    "strconv"
)

// MigrationConfig holds migration configuration
type MigrationConfig struct {
    DatabaseURL string
    MigrationsPath string
    ServiceName string
}

// Migrator handles database migrations using golang-migrate/migrate
type Migrator struct {
    config MigrationConfig
}

// NewMigrator creates a new migrator
func NewMigrator(config MigrationConfig) *Migrator {
    return &Migrator{config: config}
}

// RunMigrations runs all pending migrations
func (m *Migrator) RunMigrations() error {
    log.Printf("🔄 Running migrations for %s service...", m.config.ServiceName)
    
    // Check if migrate command exists
    if err := m.checkMigrateCommand(); err != nil {
        return fmt.Errorf("migrate command not found: %w", err)
    }
    
    // Run migrations
    cmd := exec.Command("migrate", 
        "-path", m.config.MigrationsPath,
        "-database", m.config.DatabaseURL,
        "up")
    
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to run migrations: %w", err)
    }
    
    log.Printf("✅ Migrations completed for %s service", m.config.ServiceName)
    return nil
}

// RollbackMigrations rolls back the last migration
func (m *Migrator) RollbackMigrations() error {
    log.Printf("🔄 Rolling back migrations for %s service...", m.config.ServiceName)
    
    cmd := exec.Command("migrate", 
        "-path", m.config.MigrationsPath,
        "-database", m.config.DatabaseURL,
        "down", "1")
    
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to rollback migrations: %w", err)
    }
    
    log.Printf("✅ Rollback completed for %s service", m.config.ServiceName)
    return nil
}

// CheckMigrationStatus checks the current migration status
func (m *Migrator) CheckMigrationStatus() error {
    log.Printf("📊 Checking migration status for %s service...", m.config.ServiceName)
    
    cmd := exec.Command("migrate", 
        "-path", m.config.MigrationsPath,
        "-database", m.config.DatabaseURL,
        "version")
    
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to check migration status: %w", err)
    }
    
    return nil
}

// checkMigrateCommand checks if migrate command is available
func (m *Migrator) checkMigrateCommand() error {
    _, err := exec.LookPath("migrate")
    if err != nil {
        return fmt.Errorf("migrate command not found. Install with: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest")
    }
    return nil
}

// CreateMigrationFiles creates migration files for a service
func (m *Migrator) CreateMigrationFiles(serviceName, migrationName string) error {
    migrationsDir := filepath.Join("migrations", serviceName)
    
    // Create migrations directory if it doesn't exist
    if err := os.MkdirAll(migrationsDir, 0755); err != nil {
        return fmt.Errorf("failed to create migrations directory: %w", err)
    }
    
    // Get next migration version
    version, err := m.getNextMigrationVersion(migrationsDir)
    if err != nil {
        return fmt.Errorf("failed to get next migration version: %w", err)
    }
    
    // Create up migration file
    upFile := filepath.Join(migrationsDir, fmt.Sprintf("%06d_%s.up.sql", version, migrationName))
    if err := os.WriteFile(upFile, []byte("-- Add your migration here\n"), 0644); err != nil {
        return fmt.Errorf("failed to create up migration file: %w", err)
    }
    
    // Create down migration file
    downFile := filepath.Join(migrationsDir, fmt.Sprintf("%06d_%s.down.sql", version, migrationName))
    if err := os.WriteFile(downFile, []byte("-- Add your rollback here\n"), 0644); err != nil {
        return fmt.Errorf("failed to create down migration file: %w", err)
    }
    
    log.Printf("✅ Created migration files for %s: %s", serviceName, migrationName)
    return nil
}

// getNextMigrationVersion gets the next migration version number
func (m *Migrator) getNextMigrationVersion(migrationsDir string) (int, error) {
    files, err := filepath.Glob(filepath.Join(migrationsDir, "*.up.sql"))
    if err != nil {
        return 1, nil // Start with version 1 if no files exist
    }
    
    maxVersion := 0
    for _, file := range files {
        filename := filepath.Base(file)
        if len(filename) >= 6 {
            version := filename[:6]
            if v, err := strconv.Atoi(version); err == nil && v > maxVersion {
                maxVersion = v
            }
        }
    }
    
    return maxVersion + 1, nil
}
```

#### Usage Examples

**1. Create Migration Files:**

```bash
# Create migration files for User Service
migrate create -ext sql -dir migrations/user -seq create_users_table

# Create migration files for Auth Service  
migrate create -ext sql -dir migrations/auth -seq create_sessions_table

# Create migration files for Course Service
migrate create -ext sql -dir migrations/course -seq create_courses_table
```

**2. Run Migrations:**

```bash
# Run User Service migrations
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up

# Run Auth Service migrations
migrate -path migrations/auth -database "postgres://auth_user:auth_password@localhost:5433/auth_db?sslmode=disable" up

# Run Course Service migrations
migrate -path migrations/course -database "postgres://course_user:course_password@localhost:5434/course_db?sslmode=disable" up
```

**3. Rollback Migrations:**

```bash
# Rollback last migration
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" down 1

# Rollback all migrations
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" down
```

**4. Check Migration Status:**

```bash
# Check current migration version
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" version
```

#### Service Integration

**User Service with golang-migrate:**

```go
// cmd/user/main.go
func main() {
    // Load configuration
    cfg := config.Load()
    
    // Connect to User Service database
    dbConfig := database.Config{
        Host:     cfg.Database.Host,
        Port:     cfg.Database.Port,
        User:     cfg.Database.User,
        Password: cfg.Database.Password,
        DBName:   cfg.Database.Name, // user_db
        SSLMode:  "disable",
    }
    
    dbConn, err := database.NewConnection(dbConfig)
    if err != nil {
        log.Fatalf("Failed to connect to user database: %v", err)
    }
    defer dbConn.Close()
    
    // Run migrations using golang-migrate
    databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
        dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.DBName)
    
    migrator := database.NewMigrator(database.MigrationConfig{
        DatabaseURL:    databaseURL,
        MigrationsPath: "./migrations/user",
        ServiceName:    "user",
    })
    
    if err := migrator.RunMigrations(); err != nil {
        log.Fatalf("Failed to run user migrations: %v", err)
    }
    
    // Start user service
    startUserService(dbConn.DB, cfg)
}
```

### Step 3: Repository Pattern

Create `internal/shared/database/repository.go`:

```go
package database

import (
    "database/sql"
    "fmt"
)

// Repository provides common database operations
type Repository struct {
    db *sql.DB
}

// NewRepository creates a new repository
func NewRepository(db *sql.DB) *Repository {
    return &Repository{db: db}
}

// Exec executes a query without returning rows
func (r *Repository) Exec(query string, args ...interface{}) (sql.Result, error) {
    return r.db.Exec(query, args...)
}

// Query executes a query that returns rows
func (r *Repository) Query(query string, args ...interface{}) (*sql.Rows, error) {
    return r.db.Query(query, args...)
}

// QueryRow executes a query that returns a single row
func (r *Repository) QueryRow(query string, args ...interface{}) *sql.Row {
    return r.db.QueryRow(query, args...)
}

// Begin starts a new transaction
func (r *Repository) Begin() (*sql.Tx, error) {
    return r.db.Begin()
}

// WithTransaction executes a function within a transaction
func (r *Repository) WithTransaction(fn func(*sql.Tx) error) error {
    tx, err := r.db.Begin()
    if err != nil {
        return fmt.Errorf("failed to begin transaction: %w", err)
    }

    defer func() {
        if p := recover(); p != nil {
            tx.Rollback()
            panic(p)
        } else if err != nil {
            tx.Rollback()
        } else {
            err = tx.Commit()
        }
    }()

    err = fn(tx)
    return err
}
```

### Step 4: User Repository (Example)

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
        INSERT INTO users (username, email, first_name, last_name, role, active, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id
    `
    
    now := time.Now()
    user.CreatedAt = now
    user.UpdatedAt = now
    
    err := r.db.QueryRow(
        query,
        user.Username, user.Email, user.FirstName, user.LastName,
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
        SELECT id, username, email, first_name, last_name, role, active, created_at, updated_at
        FROM users WHERE id = $1
    `
    
    user := &models.User{}
    err := r.db.QueryRow(query, id).Scan(
        &user.ID, &user.Username, &user.Email, &user.FirstName,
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
        SELECT id, username, email, first_name, last_name, role, active, created_at, updated_at
        FROM users WHERE email = $1
    `
    
    user := &models.User{}
    err := r.db.QueryRow(query, email).Scan(
        &user.ID, &user.Username, &user.Email, &user.FirstName,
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
        SET username = $2, email = $3, first_name = $4, last_name = $5, 
            role = $6, active = $7, updated_at = $8
        WHERE id = $1
    `
    
    user.UpdatedAt = time.Now()
    
    result, err := r.db.Exec(
        query,
        user.ID, user.Username, user.Email, user.FirstName,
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
        SELECT id, username, email, first_name, last_name, role, active, created_at, updated_at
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
            &user.ID, &user.Username, &user.Email, &user.FirstName,
            &user.LastName, &user.Role, &user.Active, &user.CreatedAt, &user.UpdatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan user: %w", err)
        }
        users = append(users, user)
    }
    
    return users, rows.Err()
}
```

## 🔄 Event-Driven Architecture

### Step 5: Event System

Create `internal/shared/events/event.go`:

```go
package events

import (
    "encoding/json"
    "time"
)

// EventType represents the type of event
type EventType string

const (
    EventTypeUserCreated     EventType = "user.created"
    EventTypeUserUpdated     EventType = "user.updated"
    EventTypeUserDeleted     EventType = "user.deleted"
    EventTypeCourseCreated   EventType = "course.created"
    EventTypeCourseUpdated   EventType = "course.updated"
    EventTypeEnrollmentCreated EventType = "enrollment.created"
)

// Event represents a domain event
type Event struct {
    ID        string      `json:"id"`
    Type      EventType   `json:"type"`
    Data      interface{} `json:"data"`
    Timestamp time.Time   `json:"timestamp"`
    Source    string      `json:"source"`
}

// EventBus defines the interface for event publishing
type EventBus interface {
    Publish(event *Event) error
    Subscribe(eventType EventType, handler EventHandler) error
}

// EventHandler defines the interface for event handling
type EventHandler interface {
    Handle(event *Event) error
}

// NewEvent creates a new event
func NewEvent(eventType EventType, data interface{}, source string) *Event {
    return &Event{
        ID:        generateID(),
        Type:      eventType,
        Data:      data,
        Timestamp: time.Now(),
        Source:    source,
    }
}

// ToJSON converts event to JSON
func (e *Event) ToJSON() ([]byte, error) {
    return json.Marshal(e)
}

// FromJSON creates event from JSON
func FromJSON(data []byte) (*Event, error) {
    var event Event
    err := json.Unmarshal(data, &event)
    return &event, err
}

// generateID generates a unique event ID
func generateID() string {
    return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}
```

## 🐳 Docker & Kubernetes Integration

### Step 6: Database Configuration for Each Service

Each service will have its own database configuration:

**Auth Service Database:**

```yaml
# k8s/postgres-auth.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: auth-db-config
  namespace: lms-microservices
data:
  DB_HOST: "auth-postgres"
  DB_PORT: "5432"
  DB_NAME: "auth_db"
  DB_USER: "auth_user"
  DB_SSL_MODE: "disable"
```

**User Service Database:**

```yaml
# k8s/postgres-user.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: user-db-config
  namespace: lms-microservices
data:
  DB_HOST: "user-postgres"
  DB_PORT: "5432"
  DB_NAME: "user_db"
  DB_USER: "user_user"
  DB_SSL_MODE: "disable"
```

## 🌐 Nginx Load Balancer

### Step 7: Nginx Configuration

```nginx
# nginx.conf
upstream api_gateway {
    server api-gateway-1:8080;
    server api-gateway-2:8080;
    server api-gateway-3:8080;
}

server {
    listen 80;
    server_name lms-api.example.com;

    # Rate limiting
    limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
    limit_req zone=api burst=20 nodelay;

    # SSL termination
    location / {
        proxy_pass http://api_gateway;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Timeouts
        proxy_connect_timeout 30s;
        proxy_send_timeout 30s;
        proxy_read_timeout 30s;
    }

    # Health check endpoint
    location /health {
        proxy_pass http://api_gateway/health;
        access_log off;
    }
}
```

## 🎯 Your Next Exercise

Now you'll build the **User Service** with its own database:

1. **Create User Service** with database connection
2. **Implement User Repository** with CRUD operations
3. **Add Event Publishing** when users are created/updated
4. **Write Tests** for all functionality
5. **Dockerize** the service

## 🤔 Key Concepts to Understand

1. **Why Database per Service?** - Independence, scalability, fault isolation
2. **Repository Pattern** - Clean separation of data access logic
3. **Migration System** - Version control for database schema
4. **Event-Driven Architecture** - Loose coupling between services
5. **Connection Pooling** - Efficient database connection management

## 🚀 Next Steps

1. **Complete Exercise 2** - Build the User Service with database
2. **Understand the patterns** - Repository, Events, Configuration
3. **Think about scaling** - How will this work with Kubernetes?
4. **Plan the architecture** - How do services communicate?

Remember: We're building the **exact same production system** I provided, but you're learning every concept step by step!

Ready for Exercise 2? 🚀
