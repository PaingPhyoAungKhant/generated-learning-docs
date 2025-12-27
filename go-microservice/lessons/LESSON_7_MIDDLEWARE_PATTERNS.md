# 📚 Lesson 7: Middleware Patterns & Best Practices

## 🎯 Learning Objectives

By the end of this lesson, you will:

- Understand **middleware patterns** in Gin
- Learn to create **custom middleware** for common use cases
- Master **authentication middleware** for JWT validation
- Implement **CORS middleware** for cross-origin requests
- Build **logging middleware** for request tracking
- Understand **rate limiting** and **circuit breaker** patterns
- Learn **error handling** and **recovery** middleware

## 🔧 Middleware Fundamentals

### What is Middleware?

**Middleware** is a function that executes before or after the main handler function. It's perfect for cross-cutting concerns like authentication, logging, and error handling.

**Middleware Flow:**
```
Request → Middleware 1 → Middleware 2 → Handler → Middleware 2 → Middleware 1 → Response
```

### Gin Middleware Structure

```go
func MyMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Before handler execution
        start := time.Now()
        
        // Call next middleware/handler
        c.Next()
        
        // After handler execution
        duration := time.Since(start)
        log.Printf("Request took %v", duration)
    }
}
```

## 🛡️ Authentication Middleware

### JWT Authentication Middleware

```go
package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware validates JWT tokens
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Skip auth for public endpoints
        if isPublicEndpoint(c.Request.URL.Path) {
            c.Next()
            return
        }
        
        // Extract token from Authorization header
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
            c.Abort()
            return
        }
        
        // Parse Bearer token
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        if tokenString == authHeader {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format"})
            c.Abort()
            return
        }
        
        // Validate token
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
            }
            return []byte(jwtSecret), nil
        })
        
        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
            c.Abort()
            return
        }
        
        // Extract claims
        if claims, ok := token.Claims.(jwt.MapClaims); ok {
            c.Set("user_id", claims["user_id"])
            c.Set("user_role", claims["role"])
            c.Set("user_email", claims["email"])
        }
        
        c.Next()
    }
}

// Role-based authorization middleware
func RequireRole(requiredRole string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole, exists := c.Get("user_role")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
            c.Abort()
            return
        }
        
        if userRole != requiredRole && userRole != "admin" {
            c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}

// Check if endpoint is public
func isPublicEndpoint(path string) bool {
    publicPaths := []string{
        "/health",
        "/metrics",
        "/api/v1/auth/register",
        "/api/v1/auth/login",
    }
    
    for _, publicPath := range publicPaths {
        if path == publicPath {
            return true
        }
    }
    
    return false
}
```

## 🌐 CORS Middleware

### Cross-Origin Resource Sharing

```go
package middleware

import (
    "github.com/gin-gonic/gin"
)

// CORS middleware for cross-origin requests
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        origin := c.Request.Header.Get("Origin")
        
        // Allow specific origins in production
        allowedOrigins := []string{
            "http://localhost:3000",
            "http://localhost:8080",
            "https://yourdomain.com",
        }
        
        // Check if origin is allowed
        allowed := false
        for _, allowedOrigin := range allowedOrigins {
            if origin == allowedOrigin {
                allowed = true
                break
            }
        }
        
        if allowed {
            c.Header("Access-Control-Allow-Origin", origin)
        }
        
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Requested-With")
        c.Header("Access-Control-Allow-Credentials", "true")
        c.Header("Access-Control-Max-Age", "86400")
        
        // Handle preflight requests
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}

// CORS for development (allows all origins)
func CORSDev() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Requested-With")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

## 📊 Logging Middleware

### Request Logging and Metrics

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
        raw := c.Request.URL.RawQuery
        
        // Process request
        c.Next()
        
        // Calculate latency
        latency := time.Since(start)
        
        // Get response status
        status := c.Writer.Status()
        
        // Get client IP
        clientIP := c.ClientIP()
        
        // Get user agent
        userAgent := c.Request.UserAgent()
        
        // Get user ID if available
        userID := "anonymous"
        if uid, exists := c.Get("user_id"); exists {
            userID = fmt.Sprintf("%v", uid)
        }
        
        // Log request
        if raw != "" {
            path = path + "?" + raw
        }
        
        log.Printf("[%s] %s %s %d %v %s %s %s",
            time.Now().Format("2006/01/02 - 15:04:05"),
            clientIP,
            c.Request.Method,
            status,
            latency,
            path,
            userAgent,
            userID,
        )
        
        // Record metrics
        recordMetrics(c.Request.Method, path, status, latency)
    }
}

// Structured logging with JSON
func StructuredLogger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        c.Next()
        
        latency := time.Since(start)
        
        logData := map[string]interface{}{
            "timestamp":   start.Format(time.RFC3339),
            "method":      c.Request.Method,
            "path":        c.Request.URL.Path,
            "status":      c.Writer.Status(),
            "latency":     latency.String(),
            "client_ip":   c.ClientIP(),
            "user_agent":  c.Request.UserAgent(),
            "request_id":  c.GetHeader("X-Request-ID"),
        }
        
        // Add user info if available
        if userID, exists := c.Get("user_id"); exists {
            logData["user_id"] = userID
        }
        
        // Log as JSON
        log.Printf("REQUEST: %+v", logData)
    }
}

// Metrics recording
func recordMetrics(method, path string, status int, latency time.Duration) {
    // In production, send to metrics system (Prometheus, etc.)
    // For now, just log
    log.Printf("METRICS: %s %s %d %v", method, path, status, latency)
}
```

## 🚦 Rate Limiting Middleware

### Request Rate Limiting

```go
package middleware

import (
    "net/http"
    "sync"
    "time"

    "github.com/gin-gonic/gin"
)

// RateLimiter implements token bucket algorithm
type RateLimiter struct {
    requests map[string]*TokenBucket
    mutex    sync.RWMutex
    rate     int
    burst    int
}

// TokenBucket represents a token bucket
type TokenBucket struct {
    tokens   int
    lastTime time.Time
    rate     int
    burst    int
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rate, burst int) *RateLimiter {
    return &RateLimiter{
        requests: make(map[string]*TokenBucket),
        rate:     rate,
        burst:    burst,
    }
}

// Allow checks if request is allowed
func (rl *RateLimiter) Allow(key string) bool {
    rl.mutex.Lock()
    defer rl.mutex.Unlock()
    
    now := time.Now()
    
    bucket, exists := rl.requests[key]
    if !exists {
        bucket = &TokenBucket{
            tokens:   rl.burst,
            lastTime: now,
            rate:     rl.rate,
            burst:    rl.burst,
        }
        rl.requests[key] = bucket
    }
    
    // Add tokens based on elapsed time
    elapsed := now.Sub(bucket.lastTime)
    tokensToAdd := int(elapsed.Seconds()) * bucket.rate
    bucket.tokens += tokensToAdd
    
    if bucket.tokens > bucket.burst {
        bucket.tokens = bucket.burst
    }
    
    bucket.lastTime = now
    
    // Check if request is allowed
    if bucket.tokens > 0 {
        bucket.tokens--
        return true
    }
    
    return false
}

// RateLimit middleware
func RateLimit(rate, burst int) gin.HandlerFunc {
    limiter := NewRateLimiter(rate, burst)
    
    return func(c *gin.Context) {
        // Use client IP as key
        key := c.ClientIP()
        
        if !limiter.Allow(key) {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded",
                "retry_after": 60, // seconds
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}

// User-based rate limiting
func UserRateLimit(rate, burst int) gin.HandlerFunc {
    limiter := NewRateLimiter(rate, burst)
    
    return func(c *gin.Context) {
        // Use user ID as key if available, otherwise IP
        key := c.ClientIP()
        if userID, exists := c.Get("user_id"); exists {
            key = fmt.Sprintf("user:%v", userID)
        }
        
        if !limiter.Allow(key) {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded",
                "retry_after": 60,
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

## 🔄 Circuit Breaker Middleware

### Service Resilience

```go
package middleware

import (
    "errors"
    "time"

    "github.com/gin-gonic/gin"
)

// CircuitBreakerState represents the state of a circuit breaker
type CircuitBreakerState int

const (
    StateClosed CircuitBreakerState = iota
    StateOpen
    StateHalfOpen
)

// CircuitBreaker implements circuit breaker pattern
type CircuitBreaker struct {
    maxFailures int
    timeout     time.Duration
    failures    int
    lastFailure time.Time
    state       CircuitBreakerState
    mutex       sync.RWMutex
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, timeout time.Duration) *CircuitBreaker {
    return &CircuitBreaker{
        maxFailures: maxFailures,
        timeout:     timeout,
        state:       StateClosed,
    }
}

// Execute executes a function with circuit breaker protection
func (cb *CircuitBreaker) Execute(fn func() error) error {
    cb.mutex.Lock()
    defer cb.mutex.Unlock()
    
    if cb.state == StateOpen {
        if time.Since(cb.lastFailure) > cb.timeout {
            cb.state = StateHalfOpen
        } else {
            return errors.New("circuit breaker is open")
        }
    }
    
    err := fn()
    if err != nil {
        cb.recordFailure()
        return err
    }
    
    cb.recordSuccess()
    return nil
}

// recordFailure records a failure
func (cb *CircuitBreaker) recordFailure() {
    cb.failures++
    cb.lastFailure = time.Now()
    
    if cb.failures >= cb.maxFailures {
        cb.state = StateOpen
    }
}

// recordSuccess records a success
func (cb *CircuitBreaker) recordSuccess() {
    cb.failures = 0
    cb.state = StateClosed
}

// CircuitBreakerMiddleware creates circuit breaker middleware
func CircuitBreakerMiddleware(maxFailures int, timeout time.Duration) gin.HandlerFunc {
    cb := NewCircuitBreaker(maxFailures, timeout)
    
    return func(c *gin.Context) {
        err := cb.Execute(func() error {
            c.Next()
            return nil
        })
        
        if err != nil {
            c.JSON(503, gin.H{
                "error": "Service temporarily unavailable",
                "message": "Circuit breaker is open",
            })
            c.Abort()
            return
        }
    }
}
```

## 🛠️ Error Handling Middleware

### Global Error Handling

```go
package middleware

import (
    "log"
    "net/http"

    "github.com/gin-gonic/gin"
)

// ErrorHandler middleware for global error handling
func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        
        // Handle errors from handlers
        if len(c.Errors) > 0 {
            err := c.Errors.Last()
            
            // Log error
            log.Printf("Error: %v", err.Error())
            
            // Return appropriate response
            switch err.Type {
            case gin.ErrorTypeBind:
                c.JSON(http.StatusBadRequest, gin.H{
                    "error": "Invalid request format",
                    "details": err.Error(),
                })
            case gin.ErrorTypePublic:
                c.JSON(http.StatusInternalServerError, gin.H{
                    "error": "Internal server error",
                    "details": err.Error(),
                })
            default:
                c.JSON(http.StatusInternalServerError, gin.H{
                    "error": "Internal server error",
                })
            }
        }
    }
}

// Recovery middleware for panic recovery
func Recovery() gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if err := recover(); err != nil {
                // Log panic
                log.Printf("Panic recovered: %v", err)
                
                // Return error response
                c.JSON(http.StatusInternalServerError, gin.H{
                    "error": "Internal server error",
                    "message": "A panic occurred",
                })
                
                c.Abort()
            }
        }()
        
        c.Next()
    }
}
```

## 🔍 Request ID Middleware

### Request Tracing

```go
package middleware

import (
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

// RequestID middleware adds unique request ID
func RequestID() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get request ID from header or generate new one
        requestID := c.GetHeader("X-Request-ID")
        if requestID == "" {
            requestID = uuid.New().String()
        }
        
        // Set in context and response header
        c.Set("request_id", requestID)
        c.Header("X-Request-ID", requestID)
        
        c.Next()
    }
}
```

## 🎯 Middleware Best Practices

### 1. **Order Matters**
```go
// Correct order
router.Use(gin.Recovery())           // Panic recovery first
router.Use(middleware.Logger())      // Logging second
router.Use(middleware.RequestID())   // Request ID third
router.Use(middleware.CORS())        // CORS fourth
router.Use(middleware.Auth())        // Auth last
```

### 2. **Conditional Middleware**
```go
// Apply middleware conditionally
if gin.Mode() == gin.ReleaseMode {
    router.Use(middleware.RateLimit(100, 200))
}

// Skip middleware for certain paths
router.Use(middleware.Auth().SkipPaths("/health", "/metrics"))
```

### 3. **Middleware Groups**
```go
// Public routes
public := router.Group("/")
public.Use(middleware.CORS())
public.Use(middleware.Logger())

// Protected routes
protected := router.Group("/")
protected.Use(middleware.CORS())
protected.Use(middleware.Logger())
protected.Use(middleware.Auth())
```

### 4. **Custom Middleware Factory**
```go
// Middleware factory for different environments
func CreateMiddleware(config *Config) []gin.HandlerFunc {
    middleware := []gin.HandlerFunc{
        gin.Recovery(),
        middleware.Logger(),
        middleware.RequestID(),
    }
    
    if config.EnableCORS {
        middleware = append(middleware, middleware.CORS())
    }
    
    if config.EnableRateLimit {
        middleware = append(middleware, middleware.RateLimit(config.RateLimit, config.BurstLimit))
    }
    
    return middleware
}
```

## 🎯 Key Takeaways

1. **Middleware** provides cross-cutting concerns for HTTP requests
2. **Authentication** middleware validates JWT tokens and user permissions
3. **CORS** middleware handles cross-origin requests
4. **Logging** middleware tracks requests and performance
5. **Rate Limiting** prevents abuse and ensures fair usage
6. **Circuit Breaker** provides resilience against service failures
7. **Error Handling** provides consistent error responses
8. **Request ID** enables request tracing and debugging

## 🔗 Next Steps

In the next exercise, you'll implement these middleware patterns in your microservices to create a production-ready system with proper authentication, logging, and error handling.
