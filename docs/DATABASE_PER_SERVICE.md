# Database per Service Refactoring Guide

This guide shows how to refactor the current shared database approach to the recommended "Database per Service" pattern.

## Current Architecture (Shared Database)

```
All Services → Shared PostgreSQL Database
├── users table (used by auth + user services)
├── courses table (used by course service)
├── enrollments table (used by enrollment service)
└── lessons table (used by content service)
```

## Target Architecture (Database per Service)

```
Auth Service → Auth Database (PostgreSQL)
├── users table (authentication data only)
└── sessions table (optional)

User Service → User Database (PostgreSQL)
├── profiles table (user profile data)
└── preferences table (user settings)

Course Service → Course Database (PostgreSQL)
├── courses table
└── course_categories table

Enrollment Service → Enrollment Database (PostgreSQL)
├── enrollments table
└── progress_tracking table

Content Service → Content Database (PostgreSQL)
├── lessons table
└── course_materials table
```

## Step-by-Step Refactoring

### 1. Create Separate Database Configurations

```go
// internal/shared/database/connection.go
package database

import (
    "database/sql"
    "fmt"
    "os"
    _ "github.com/lib/pq"
)

// ServiceDB holds database connections for each service
type ServiceDB struct {
    Auth       *sql.DB
    User       *sql.DB
    Course     *sql.DB
    Enrollment *sql.DB
    Content    *sql.DB
}

var DB *ServiceDB

// ConnectAll connects to all service databases
func ConnectAll() error {
    DB = &ServiceDB{}
    
    var err error
    
    // Connect to each service database
    DB.Auth, err = connectToService("AUTH")
    if err != nil {
        return fmt.Errorf("failed to connect to auth database: %w", err)
    }
    
    DB.User, err = connectToService("USER")
    if err != nil {
        return fmt.Errorf("failed to connect to user database: %w", err)
    }
    
    DB.Course, err = connectToService("COURSE")
    if err != nil {
        return fmt.Errorf("failed to connect to course database: %w", err)
    }
    
    DB.Enrollment, err = connectToService("ENROLLMENT")
    if err != nil {
        return fmt.Errorf("failed to connect to enrollment database: %w", err)
    }
    
    DB.Content, err = connectToService("CONTENT")
    if err != nil {
        return fmt.Errorf("failed to connect to content database: %w", err)
    }
    
    return nil
}

func connectToService(serviceName string) (*sql.DB, error) {
    host := getEnv(fmt.Sprintf("%s_DB_HOST", serviceName), "localhost")
    port := getEnv(fmt.Sprintf("%s_DB_PORT", serviceName), "5432")
    user := getEnv(fmt.Sprintf("%s_DB_USER", serviceName), "postgres")
    password := getEnv(fmt.Sprintf("%s_DB_PASSWORD", serviceName), "password")
    dbname := getEnv(fmt.Sprintf("%s_DB_NAME", serviceName), fmt.Sprintf("%s_db", strings.ToLower(serviceName)))
    
    connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        host, port, user, password, dbname)
    
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, err
    }
    
    if err := db.Ping(); err != nil {
        return nil, err
    }
    
    return db, nil
}
```

### 2. Update Environment Configuration

```bash
# .env file
# Auth Service Database
AUTH_DB_HOST=localhost
AUTH_DB_PORT=5432
AUTH_DB_USER=postgres
AUTH_DB_PASSWORD=password
AUTH_DB_NAME=auth_db

# User Service Database
USER_DB_HOST=localhost
USER_DB_PORT=5432
USER_DB_USER=postgres
USER_DB_PASSWORD=password
USER_DB_NAME=user_db

# Course Service Database
COURSE_DB_HOST=localhost
COURSE_DB_PORT=5432
COURSE_DB_USER=postgres
COURSE_DB_PASSWORD=password
COURSE_DB_NAME=course_db

# Enrollment Service Database
ENROLLMENT_DB_HOST=localhost
ENROLLMENT_DB_PORT=5432
ENROLLMENT_DB_USER=postgres
ENROLLMENT_DB_PASSWORD=password
ENROLLMENT_DB_NAME=enrollment_db

# Content Service Database
CONTENT_DB_HOST=localhost
CONTENT_DB_PORT=5432
CONTENT_DB_USER=postgres
CONTENT_DB_PASSWORD=password
CONTENT_DB_NAME=content_db
```

### 3. Create Service-Specific Database Schemas

#### Auth Service Database Schema


```sql
-- migrations/auth/001_create_users_table.sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'student',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Only authentication-related data
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);
```


#### User Service Database Schema

```sql
-- migrations/user/001_create_profiles_table.sql
CREATE TABLE profiles (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- References auth service user
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    bio TEXT,
    avatar_url VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_preferences (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    theme VARCHAR(20) DEFAULT 'light',
    language VARCHAR(10) DEFAULT 'en',
    notifications_enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### 4. Handle Data Synchronization

Since services now have separate databases, you need to handle data synchronization:


#### Option A: Event-Driven Architecture

```go
// When user is created in auth service, publish event
type UserCreatedEvent struct {
    UserID    int    `json:"user_id"`
    Email     string `json:"email"`
    Username  string `json:"username"`
    Role      string `json:"role"`
    CreatedAt time.Time `json:"created_at"`
}

// User service subscribes to this event
func (s *UserService) HandleUserCreated(event UserCreatedEvent) error {
    // Create user profile in user database
    query := `INSERT INTO profiles (user_id, first_name, last_name) 
              VALUES ($1, $2, $3)`
    _, err := s.db.Exec(query, event.UserID, "Unknown", "User")
    return err
}

```

#### Option B: API Calls Between Services

```go
// In user service, call auth service to get user data
func (s *UserService) GetUserProfile(userID int) (*UserProfile, error) {
    // Get user data from auth service
    authUser, err := s.authClient.GetUser(userID)
    if err != nil {
        return nil, err
    }
    
    // Get profile data from user database
    profile, err := s.getProfileFromDB(userID)
    if err != nil {
        return nil, err
    }
    
    // Combine data
    return &UserProfile{
        ID:        authUser.ID,
        Email:     authUser.Email,
        Username:  authUser.Username,
        FirstName: profile.FirstName,
        LastName:  profile.LastName,
        Bio:       profile.Bio,
    }, nil
}
```

### 5. Update Docker Compose

```yaml
version: '3.8'

services:
  # Auth Service Database
  auth-db:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: auth_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    volumes:
      - auth_data:/var/lib/postgresql/data
    networks:
      - lms-network

  # User Service Database
  user-db:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: user_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    volumes:
      - user_data:/var/lib/postgresql/data
    networks:
      - lms-network

  # Course Service Database
  course-db:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: course_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    volumes:
      - course_data:/var/lib/postgresql/data
    networks:
      - lms-network

  # Enrollment Service Database
  enrollment-db:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: enrollment_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    volumes:
      - enrollment_data:/var/lib/postgresql/data
    networks:
      - lms-network

  # Content Service Database
  content-db:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: content_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    volumes:
      - content_data:/var/lib/postgresql/data
    networks:
      - lms-network

  # Services with their own databases
  auth-service:
    build: .
    command: ["./auth"]
    environment:
      AUTH_DB_HOST: auth-db
      AUTH_DB_PORT: 5432
      AUTH_DB_USER: postgres
      AUTH_DB_PASSWORD: password
      AUTH_DB_NAME: auth_db
    depends_on:
      - auth-db
    networks:
      - lms-network

  user-service:
    build: .
    command: ["./user"]
    environment:
      USER_DB_HOST: user-db
      USER_DB_PORT: 5432
      USER_DB_USER: postgres
      USER_DB_PASSWORD: password
      USER_DB_NAME: user_db
    depends_on:
      - user-db
    networks:
      - lms-network

volumes:
  auth_data:
  user_data:
  course_data:
  enrollment_data:
  content_data:
```



## Trade-offs

### Shared Database (Current)

✅ **Pros:**


- Simpler setup and development
- Easier data consistency
- No data synchronization issues
- Better for learning and small projects

❌ **Cons:**


- Not true microservices

- Tight coupling between services
- Single point of failure
- Harder to scale independently
- Technology lock-in

### Database per Service (Recommended)


✅ **Pros:**

- True microservices architecture
- Independent scaling and deployment
- Technology diversity
- Better fault isolation
- Clear data ownership

❌ **Cons:**


- More complex setup
- Data synchronization challenges
- Distributed transaction complexity
- More infrastructure to manage
- Eventual consistency issues


## Recommendation

For **learning purposes**, the shared database approach is perfect because:

1. You can focus on microservices concepts
2. Simpler to understand and debug
3. Faster development cycle

4. Easier to run locally

For **production systems**, use database per service because:

1. True microservices benefits
2. Better scalability
3. Independent team ownership
4. Technology flexibility

## Hybrid Approach

You could also use a hybrid approach:

- **Auth Service**: Own database (security critical)
- **Other Services**: Shared database (simpler for related data)

This gives you the security benefits where needed while keeping complexity manageable.
