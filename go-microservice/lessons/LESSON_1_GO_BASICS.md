# 📚 Lesson 1: Go Fundamentals & Project Setup

## 🎯 Learning Objectives

By the end of this lesson, you will:
- Understand basic Go syntax and concepts
- Set up a proper Go project structure
- Create your first Go modules and packages
- Understand Go's error handling approach
- Set up basic project configuration

## 📖 Go Fundamentals

### 1. Go Syntax Basics

Go has a simple, clean syntax. Let's start with the basics:

```go
// Package declaration - every Go file starts with this
package main

// Import statements
import (
    "fmt"
    "log"
)

// Main function - entry point of the program
func main() {
    fmt.Println("Hello, Microservices!")
}
```

**Key Points:**
- `package main` - Makes this an executable program
- `import` - Brings in external packages
- `func main()` - Entry point, like `main()` in C/Java

### 2. Variables and Types

```go
// Variable declarations
var name string = "John"
var age int = 25
var isActive bool = true

// Short declaration (most common)
name := "John"
age := 25
isActive := true

// Multiple variables
var (
    firstName string = "John"
    lastName  string = "Doe"
    age       int    = 25
)
```

**Learning Points:**
- Go is statically typed
- `:=` is shorthand for declaration and assignment
- Zero values: `""` for strings, `0` for numbers, `false` for booleans

### 3. Functions

```go
// Basic function
func greet(name string) string {
    return "Hello, " + name
}

// Multiple parameters and return values
func calculate(a, b int) (int, int) {
    sum := a + b
    product := a * b
    return sum, product
}

// Named return values
func divide(a, b float64) (result float64, err error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }
    result = a / b
    return // Returns named values
}
```

**Learning Points:**
- Functions can return multiple values
- Error handling is explicit in Go
- Named return values can make code clearer

### 4. Structs and Methods

```go
// Define a struct
type User struct {
    ID       int    `json:"id"`
    Username string `json:"username"`
    Email    string `json:"email"`
    Active   bool   `json:"active"`
}

// Method on struct
func (u *User) GetDisplayName() string {
    return u.Username
}

// Method to update user
func (u *User) UpdateEmail(email string) error {
    if email == "" {
        return fmt.Errorf("email cannot be empty")
    }
    u.Email = email
    return nil
}
```

**Learning Points:**
- Structs are like classes in other languages
- Methods are functions with receivers
- `*User` means pointer receiver (can modify the struct)
- Tags like `json:"id"` are used for serialization

### 5. Error Handling

Go's approach to error handling is explicit:

```go
func validateUser(user User) error {
    if user.Username == "" {
        return fmt.Errorf("username is required")
    }
    if user.Email == "" {
        return fmt.Errorf("email is required")
    }
    return nil
}

// Using the function
func main() {
    user := User{Username: "john", Email: "john@example.com"}
    
    if err := validateUser(user); err != nil {
        log.Printf("Validation error: %v", err)
        return
    }
    
    fmt.Println("User is valid!")
}
```

**Learning Points:**
- Errors are values, not exceptions
- Always check errors explicitly
- Use `fmt.Errorf` to create formatted errors

## 🏗️ Project Setup

### Step 1: Create Project Structure

```bash
# Create your project directory
mkdir microservice-lms-learning
cd microservice-lms-learning

# Initialize Go module
go mod init microservice-lms-learning

# Create directory structure
mkdir -p cmd/{auth,user,course,enrollment,content,gateway,migrate}
mkdir -p internal/{auth,user,course,enrollment,content,gateway,shared}
mkdir -p internal/shared/{database,models,middleware,utils}
mkdir -p migrations
mkdir -p scripts
mkdir -p docs
```

### Step 2: Create Basic Files

**go.mod** (already created by `go mod init`):
```go
module microservice-lms-learning

go 1.21
```

**cmd/gateway/main.go** (your first service):
```go
package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    // Simple HTTP server
    http.HandleFunc("/health", healthHandler)
    http.HandleFunc("/", homeHandler)
    
    log.Println("Starting API Gateway on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, `{"status": "healthy", "service": "api-gateway"}`)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, `{"message": "Welcome to LMS API Gateway"}`)
}
```

### Step 3: Test Your Setup

```bash
# Run your first service
go run cmd/gateway/main.go

# In another terminal, test it
curl http://localhost:8080/health
curl http://localhost:8080/
```

### Step 4: Create Environment Configuration

**env.example**:
```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=lms_db

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-here
JWT_EXPIRY=24h

# Service Ports
GATEWAY_PORT=8080
AUTH_PORT=8081
USER_PORT=8082
COURSE_PORT=8083
ENROLLMENT_PORT=8084
CONTENT_PORT=8085

# Environment
GIN_MODE=debug
```

**internal/shared/config/config.go**:
```go
package config

import (
    "os"
    "strconv"
)

type Config struct {
    Database DatabaseConfig
    JWT      JWTConfig
    Server   ServerConfig
}

type DatabaseConfig struct {
    Host     string
    Port     int
    User     string
    Password string
    Name     string
}

type JWTConfig struct {
    Secret string
    Expiry string
}

type ServerConfig struct {
    Port string
    Mode string
}

func Load() *Config {
    return &Config{
        Database: DatabaseConfig{
            Host:     getEnv("DB_HOST", "localhost"),
            Port:     getEnvAsInt("DB_PORT", 5432),
            User:     getEnv("DB_USER", "postgres"),
            Password: getEnv("DB_PASSWORD", "password"),
            Name:     getEnv("DB_NAME", "lms_db"),
        },
        JWT: JWTConfig{
            Secret: getEnv("JWT_SECRET", "your-super-secret-jwt-key-here"),
            Expiry: getEnv("JWT_EXPIRY", "24h"),
        },
        Server: ServerConfig{
            Port: getEnv("GATEWAY_PORT", "8080"),
            Mode: getEnv("GIN_MODE", "debug"),
        },
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if intValue, err := strconv.Atoi(value); err == nil {
            return intValue
        }
    }
    return defaultValue
}
```

### Step 5: Create Basic Models

**internal/shared/models/user.go**:
```go
package models

import (
    "time"
)

// User represents a user in the system
type User struct {
    ID        int       `json:"id" db:"id"`
    Username  string    `json:"username" db:"username"`
    Email     string    `json:"email" db:"email"`
    FirstName string    `json:"first_name" db:"first_name"`
    LastName  string    `json:"last_name" db:"last_name"`
    Role      string    `json:"role" db:"role"`
    Active    bool      `json:"active" db:"active"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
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
```

## 🧪 Your First Test

**internal/shared/models/user_test.go**:
```go
package models

import (
    "testing"
    "time"
)

func TestUser_GetDisplayName(t *testing.T) {
    tests := []struct {
        name     string
        user     User
        expected string
    }{
        {
            name: "with first and last name",
            user: User{
                Username:  "johndoe",
                FirstName: "John",
                LastName:  "Doe",
            },
            expected: "John Doe",
        },
        {
            name: "with only username",
            user: User{
                Username:  "johndoe",
                FirstName: "",
                LastName:  "",
            },
            expected: "johndoe",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := tt.user.GetDisplayName()
            if result != tt.expected {
                t.Errorf("GetDisplayName() = %v, want %v", result, tt.expected)
            }
        })
    }
}

func TestUserRole_IsValid(t *testing.T) {
    tests := []struct {
        role     UserRole
        expected bool
    }{
        {RoleStudent, true},
        {RoleInstructor, true},
        {RoleAdmin, true},
        {UserRole("invalid"), false},
        {UserRole(""), false},
    }

    for _, tt := range tests {
        t.Run(string(tt.role), func(t *testing.T) {
            result := tt.role.IsValid()
            if result != tt.expected {
                t.Errorf("IsValid() = %v, want %v", result, tt.expected)
            }
        })
    }
}
```

## 🏃‍♂️ Practice Exercises

### Exercise 1: Create a Course Model
Create a `Course` struct with the following fields:
- ID, Title, Description, InstructorID, Price, Published, CreatedAt, UpdatedAt

### Exercise 2: Add Methods to Course
Add methods to:
- Get the instructor name (you'll need to think about how to get this)
- Check if the course is published
- Calculate a discounted price

### Exercise 3: Write Tests
Write tests for your Course model methods.

## 📝 Key Takeaways

1. **Go is Simple**: Clean syntax, explicit error handling
2. **Structs are Powerful**: Like classes but simpler
3. **Testing is Built-in**: Use the `testing` package
4. **Project Structure Matters**: Organize code logically
5. **Configuration Management**: Use environment variables

## 🎯 Next Steps

1. Complete the practice exercises
2. Run your tests: `go test ./...`
3. Experiment with the code
4. Ask questions if you get stuck
5. Move to Lesson 2: Database Setup

## 🤔 Questions to Think About

1. Why does Go use explicit error handling instead of exceptions?
2. What's the difference between a value receiver and a pointer receiver?
3. How does Go's package system work?
4. Why is testing important in microservices?

Remember: Don't rush! Take time to understand each concept. The goal is deep understanding, not speed.

Happy coding! 🚀
