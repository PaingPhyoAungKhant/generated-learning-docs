# 🗄️ Database Migration Setup Guide with golang-migrate/migrate

## 🎯 Overview

This guide shows you how to set up and use `golang-migrate/migrate` for database migrations in your microservices LMS project. This is the industry-standard tool for Go database migrations.

## 📋 Prerequisites

- Go 1.19+ installed
- PostgreSQL running locally or in Docker
- Basic understanding of SQL

## 🚀 Installation

### 1. Install golang-migrate/migrate CLI

```bash
# Install the migrate CLI tool
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Verify installation
migrate -version
```

### 2. Add Dependencies to Your Project

```bash
# Add to your go.mod
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file
```

## 🏗️ Project Structure

Create the following directory structure for your microservices:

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

## 🛠️ Migration Commands

### Create Migration Files

```bash
# User Service migrations
migrate create -ext sql -dir migrations/user -seq create_users_table
migrate create -ext sql -dir migrations/user -seq add_user_indexes

# Auth Service migrations
migrate create -ext sql -dir migrations/auth -seq create_sessions_table
migrate create -ext sql -dir migrations/auth -seq create_tokens_table

# Course Service migrations
migrate create -ext sql -dir migrations/course -seq create_courses_table
migrate create -ext sql -dir migrations/course -seq create_offerings_table

# Enrollment Service migrations
migrate create -ext sql -dir migrations/enrollment -seq create_enrollments_table
migrate create -ext sql -dir migrations/enrollment -seq create_analytics_table
```

### Run Migrations

```bash
# User Service
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up

# Auth Service
migrate -path migrations/auth -database "postgres://auth_user:auth_password@localhost:5433/auth_db?sslmode=disable" up

# Course Service
migrate -path migrations/course -database "postgres://course_user:course_password@localhost:5434/course_db?sslmode=disable" up

# Enrollment Service
migrate -path migrations/enrollment -database "postgres://enrollment_user:enrollment_password@localhost:5435/enrollment_db?sslmode=disable" up
```

### Rollback Migrations

```bash
# Rollback last migration
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" down 1

# Rollback all migrations
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" down
```

### Check Migration Status

```bash
# Check current migration version
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" version

# Force set migration version (use with caution)
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" force 1
```

## 🐳 Docker Setup for Database per Service

### Start All Service Databases

```bash
# User Service Database
docker run -d --name postgres-user \
  -e POSTGRES_DB=user_db \
  -e POSTGRES_USER=user_user \
  -e POSTGRES_PASSWORD=user_password \
  -p 5432:5432 postgres:15

# Auth Service Database
docker run -d --name postgres-auth \
  -e POSTGRES_DB=auth_db \
  -e POSTGRES_USER=auth_user \
  -e POSTGRES_PASSWORD=auth_password \
  -p 5433:5432 postgres:15

# Course Service Database
docker run -d --name postgres-course \
  -e POSTGRES_DB=course_db \
  -e POSTGRES_USER=course_user \
  -e POSTGRES_PASSWORD=course_password \
  -p 5434:5432 postgres:15

# Enrollment Service Database
docker run -d --name postgres-enrollment \
  -e POSTGRES_DB=enrollment_db \
  -e POSTGRES_USER=enrollment_user \
  -e POSTGRES_PASSWORD=enrollment_password \
  -p 5435:5432 postgres:15
```

### Run All Migrations

```bash
# Run all service migrations
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up
migrate -path migrations/auth -database "postgres://auth_user:auth_password@localhost:5433/auth_db?sslmode=disable" up
migrate -path migrations/course -database "postgres://course_user:course_password@localhost:5434/course_db?sslmode=disable" up
migrate -path migrations/enrollment -database "postgres://enrollment_user:enrollment_password@localhost:5435/enrollment_db?sslmode=disable" up
```

## 🔧 Integration with Go Services

### Migration Helper Package

Create `internal/shared/database/migrate.go`:

```go
package database

import (
    "fmt"
    "log"
    "os"
    "os/exec"
)

// MigrationConfig holds migration configuration
type MigrationConfig struct {
    DatabaseURL    string
    MigrationsPath string
    ServiceName    string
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
```

### Service Integration Example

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

## 📝 Migration Best Practices

### 1. Naming Conventions

- Use descriptive names: `create_users_table`, `add_user_indexes`
- Use sequential numbering: `000001`, `000002`, etc.
- Always provide both `.up.sql` and `.down.sql` files

### 2. Migration Content

**Up Migration (`.up.sql`):**

```sql
-- Create table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add indexes
CREATE INDEX idx_users_email ON users(email);
```

**Down Migration (`.down.sql`):**

```sql
-- Remove indexes
DROP INDEX IF EXISTS idx_users_email;

-- Drop table
DROP TABLE IF EXISTS users;
```

### 3. Database per Service Considerations

- **No Foreign Keys**: Don't create foreign key constraints between services
- **Service References**: Use integer IDs to reference other services
- **Data Validation**: Validate data through HTTP calls to other services
- **Event-Driven**: Use events for data consistency between services

### 4. Testing Migrations

```bash
# Test migration up
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up

# Test migration down
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" down 1

# Test migration up again
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up
```

## 🚨 Common Issues and Solutions

### Issue 1: Migration Command Not Found

**Error:** `migrate: command not found`

**Solution:**

```bash
# Install migrate command
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Add to PATH if needed
export PATH=$PATH:$(go env GOPATH)/bin
```

### Issue 2: Database Connection Failed

**Error:** `dial tcp: connection refused`

**Solution:**

```bash
# Check if PostgreSQL is running
docker ps | grep postgres

# Start PostgreSQL if not running
docker run -d --name postgres-user \
  -e POSTGRES_DB=user_db \
  -e POSTGRES_USER=user_user \
  -e POSTGRES_PASSWORD=user_password \
  -p 5432:5432 postgres:15
```

### Issue 3: Migration Already Applied

**Error:** `dirty database version`

**Solution:**

```bash
# Force set migration version
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" force 1

# Then run migrations again
migrate -path migrations/user -database "postgres://user_user:user_password@localhost:5432/user_db?sslmode=disable" up
```

## 🎯 Summary

With `golang-migrate/migrate`, you get:

- ✅ **Professional Migration Management**: Industry-standard tool
- ✅ **Version Control**: Track migration versions
- ✅ **Rollback Support**: Easy rollback of migrations
- ✅ **Database per Service**: Separate migrations for each service
- ✅ **Team Collaboration**: Consistent migration management
- ✅ **Production Ready**: Battle-tested in production environments

This setup ensures your microservices have proper database migration management while maintaining the database per service pattern!
