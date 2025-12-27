# 🎯 Exercise 1: Your First Microservice

## 🎯 Goal

Build your first simple microservice to understand Go basics and project structure.

## 📋 What You'll Build

A simple API Gateway that can:

- Handle HTTP requests
- Return JSON responses
- Have health check endpoint
- Use proper Go project structure

## 🚀 Step-by-Step Instructions

### Step 1: Set Up Your Environment

```bash
# Create your project directory
mkdir microservice-lms-learning
cd microservice-lms-learning

# Initialize Go module
go mod init microservice-lms-learning

# Create the directory structure
mkdir -p cmd/gateway
mkdir -p internal/shared/{config,models,middleware}
mkdir -p docs
```

### Step 2: Create Your First Service

Create `cmd/gateway/main.go`:

```go
package main

import (
    "log"
    "time"

    "github.com/gin-gonic/gin"
)

// HealthResponse represents the health check response
type HealthResponse struct {
    Status    string    `json:"status"`
    Service   string    `json:"service"`
    Timestamp time.Time `json:"timestamp"`
}

// HomeResponse represents the home endpoint response
type HomeResponse struct {
    Message string `json:"message"`
    Version string `json:"version"`
}

func main() {
    // Set Gin mode
    gin.SetMode(gin.ReleaseMode)
    
    // Create Gin router
    router := gin.Default()
    
    // Add middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    
    // Set up routes
    router.GET("/health", healthHandler)
    router.GET("/", homeHandler)
    
    // Start server
    port := ":8080"
    log.Printf("🚀 Starting API Gateway on port %s", port)
    log.Printf("📊 Health check: http://localhost%s/health", port)
    log.Printf("🏠 Home: http://localhost%s/", port)
    
    if err := router.Run(port); err != nil {
        log.Fatalf("❌ Server failed to start: %v", err)
    }
}

func healthHandler(c *gin.Context) {
    // Create response
    response := HealthResponse{
        Status:    "healthy",
        Service:   "api-gateway", e
        Timestamp: time.Now(),
    }
    
    // Send JSON response
    c.JSON(200, response)
}

func homeHandler(c *gin.Context) {
    // Create response
    response := HomeResponse{
        Message: "Welcome to LMS API Gateway",
        Version: "1.0.0",
    }
    
    // Send JSON response
    c.JSON(200, response)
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

### Step 3: Create Shared Middleware

Create `internal/shared/middleware/cors.go`:

```go
package middleware

import (
    "github.com/gin-gonic/gin"
)

// CORS middleware for cross-origin requests
func CORS() gin.HandlerFunc {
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

Create `internal/shared/middleware/logger.go`:

```go
package middleware

import (
    "log"
    "time"

    "github.com/gin-gonic/gin"
)

// Logger middleware for request logging
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path
        
        // Process request
        c.Next()
        
        // Calculate latency
        latency := time.Since(start)
        
        // Log request
        log.Printf("[%s] %s %s %d %v %s",
            time.Now().Format("2006/01/02 - 15:04:05"),
            c.ClientIP(),
            c.Request.Method,
            c.Writer.Status(),
            latency,
            path,
        )
    }
}
```

```

### Step 4: Add Comprehensive Tests

Create `cmd/gateway/main_test.go`:

```go
package main

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

func TestHealthHandler(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    router := gin.New()
    router.GET("/health", healthHandler)

    // Test
    req := httptest.NewRequest("GET", "/health", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    // Assert
    assert.Equal(t, http.StatusOK, w.Code)
    assert.Contains(t, w.Body.String(), "healthy")
    assert.Contains(t, w.Body.String(), "api-gateway")
}

func TestHomeHandler(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    router := gin.New()
    router.GET("/", homeHandler)

    // Test
    req := httptest.NewRequest("GET", "/", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    // Assert
    assert.Equal(t, http.StatusOK, w.Code)
    assert.Contains(t, w.Body.String(), "Welcome to LMS API Gateway")
    assert.Contains(t, w.Body.String(), "1.0.0")
}

func TestCorsMiddleware(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    router := gin.New()
    router.Use(corsMiddleware())
    router.GET("/test", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "test"})
    })

    // Test CORS headers
    req := httptest.NewRequest("GET", "/test", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    // Assert CORS headers
    assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
    assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
    assert.Equal(t, "Origin, Content-Type, Authorization", w.Header().Get("Access-Control-Allow-Headers"))
}

func TestCorsPreflight(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    router := gin.New()
    router.Use(corsMiddleware())
    router.GET("/test", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "test"})
    })

    // Test OPTIONS request
    req := httptest.NewRequest("OPTIONS", "/test", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    // Assert
    assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestMainIntegration(t *testing.T) {
    // This test would require setting up the full application
    // For now, we'll test individual components
    t.Run("Health endpoint returns correct response", func(t *testing.T) {
        gin.SetMode(gin.TestMode)
        router := gin.New()
        router.GET("/health", healthHandler)

        req := httptest.NewRequest("GET", "/health", nil)
        w := httptest.NewRecorder()
        router.ServeHTTP(w, req)

        assert.Equal(t, http.StatusOK, w.Code)
        
        var response HealthResponse
        err := json.Unmarshal(w.Body.Bytes(), &response)
        assert.NoError(t, err)
        assert.Equal(t, "healthy", response.Status)
        assert.Equal(t, "api-gateway", response.Service)
    })
}
```

### Step 5: Test Your Service

```bash
# Run tests
go test ./cmd/gateway -v

# Run your service
go run cmd/gateway/main.go

# In another terminal, test the endpoints
curl http://localhost:8080/health
curl http://localhost:8080/
```

**Expected Output:**

```json
// Health endpoint
{
  "status": "healthy",
  "service": "api-gateway",
  "timestamp": "2024-01-15T10:30:00Z"
}

// Home endpoint
{
  "message": "Welcome to LMS API Gateway",
  "version": "1.0.0"
}
```

### Step 4: Add Configuration

Create `internal/shared/config/config.go`:

```go
package config

import (
    "os"
    "strconv"
)

// Config holds all configuration for the application
type Config struct {
    Server ServerConfig
}

// ServerConfig holds server-specific configuration
type ServerConfig struct {
    Port string
    Host string
}

// Load loads configuration from environment variables
func Load() *Config {
    return &Config{
        Server: ServerConfig{
            Port: getEnv("GATEWAY_PORT", "8080"),
            Host: getEnv("GATEWAY_HOST", "localhost"),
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

### Step 5: Update Your Main Function

Update `cmd/gateway/main.go` to use configuration:

```go
package main

import (
    "log"
    "microservice-lms-learning/internal/shared/config"
    "time"

    "github.com/gin-gonic/gin"
)

// ... (keep your existing types)

func main() {
    // Load configuration
    cfg := config.Load()
    
    // Set Gin mode
    gin.SetMode(gin.ReleaseMode)
    
    // Create Gin router
    router := gin.Default()
    
    // Add middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    
    // Set up routes
    router.GET("/health", healthHandler)
    router.GET("/", homeHandler)
    
    // Start server
    port := ":" + cfg.Server.Port
    log.Printf("🚀 Starting API Gateway on port %s", port)
    log.Printf("📊 Health check: http://localhost%s/health", port)
    log.Printf("🏠 Home: http://localhost%s/", port)
    
    if err := router.Run(port); err != nil {
        log.Fatalf("❌ Server failed to start: %v", err)
    }
}

// ... (keep your existing handlers)
```

### Step 6: Create Environment File

Create `.env`:

```bash
GATEWAY_PORT=8080
GATEWAY_HOST=localhost
```

### Step 7: Add Your First Test

Create `cmd/gateway/main_test.go`:

```go
package main

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

func TestHealthHandler(t *testing.T) {
    // Set Gin to test mode
    gin.SetMode(gin.TestMode)
    
    // Create Gin router
    router := gin.New()
    router.GET("/health", healthHandler)
    
    // Create test request
    w := performRequest(router, "GET", "/health")
    
    // Check status code
    assert.Equal(t, http.StatusOK, w.Code)
    
    // Check content type
    assert.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
}

func TestHomeHandler(t *testing.T) {
    // Set Gin to test mode
    gin.SetMode(gin.TestMode)
    
    // Create Gin router
    router := gin.New()
    router.GET("/", homeHandler)
    
    // Create test request
    w := performRequest(router, "GET", "/")
    
    // Check status code
    assert.Equal(t, http.StatusOK, w.Code)
    
    // Check content type
    assert.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
}

// Helper function to perform HTTP requests in tests
func performRequest(r http.Handler, method, path string) *httptest.ResponseRecorder {
    req, _ := http.NewRequest(method, path, nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    return w
}
```

### Step 8: Run Tests

```bash
# Run tests
go test ./cmd/gateway/

# Run tests with verbose output
go test -v ./cmd/gateway/

# Run all tests
go test ./...
```

### Step 9: Create a Simple Makefile

Create `Makefile`:

```makefile
# Makefile for LMS Microservices Learning

.PHONY: help run test clean

# Default target
help:
 @echo "Available commands:"
 @echo "  run     - Run the API Gateway"
 @echo "  test    - Run tests"
 @echo "  clean   - Clean build artifacts"

# Run the API Gateway
run:
 @echo "🚀 Starting API Gateway..."
 go run cmd/gateway/main.go

# Run tests
test:
 @echo "🧪 Running tests..."
 go test -v ./...

# Clean build artifacts
clean:
 @echo "🧹 Cleaning build artifacts..."
 go clean
```

### Step 10: Test Everything

```bash
# Test with make
make test
make run

# Test endpoints
curl http://localhost:8080/health
curl http://localhost:8080/
```

## 🎯 Learning Objectives Check

After completing this exercise, you should understand:

- [ ] How to create a Go project structure
- [ ] How to write HTTP handlers in Go
- [ ] How to return JSON responses
- [ ] How to use environment variables for configuration
- [ ] How to write basic tests in Go
- [ ] How to use the `testing` package
- [ ] How to structure a simple microservice

## 🚀 Next Steps

1. **Experiment**: Try adding more endpoints
2. **Test**: Add more test cases
3. **Document**: Add comments to your code
4. **Refactor**: See if you can improve the code structure

## 🤔 Questions to Answer

1. What does `json:"status"` do in the struct tags?
2. Why do we use `json.NewEncoder(w).Encode()` instead of `json.Marshal()`?
3. What's the difference between `http.HandleFunc()` and `http.Handle()`?
4. Why do we check errors in Go instead of using exceptions?

## 🎉 Congratulations

You've built your first microservice! This is the foundation for everything else we'll build.

**What you've learned:**

- Go project structure
- HTTP server basics
- JSON handling
- Configuration management
- Basic testing
- Error handling

**Next lesson**: We'll add a database connection and build the User model.

Keep practicing and don't hesitate to ask questions! 🚀
