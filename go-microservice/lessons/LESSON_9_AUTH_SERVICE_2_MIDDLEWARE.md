# 📚 Lesson 9: Authentication Middleware - Production Implementation

## 🎯 Learning Objectives

By the end of this lesson, you will:
- **Master authentication middleware patterns** for microservices
- **Implement JWT middleware** with comprehensive validation
- **Build role-based access control** (RBAC) middleware
- **Create rate limiting middleware** for security
- **Design security headers middleware** for protection
- **Implement middleware composition** and chaining
- **Build middleware testing** strategies
- **Create production monitoring** for middleware
- **Handle middleware errors** gracefully
- **Design middleware performance** optimization

## 🛡️ Middleware Architecture Overview

### Middleware Stack Design

```
┌─────────────────────────────────────────────────────────────────┐
│                    Authentication Middleware Stack               │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   CORS      │ │   Logger    │ │   Rate      │
│ Middleware  │ │ Middleware  │ │ Limiting    │
│             │ │             │ │ Middleware  │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   JWT       │ │   Auth      │ │   Role      │
│ Middleware  │ │ Middleware  │ │ Middleware  │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Your     │ │   Error      │ │   Response  │
│  Handler    │ │  Handler    │ │  Handler    │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

### Middleware Execution Flow

```
Request → CORS → Logger → Rate Limiting → JWT → Auth → Role → Handler → Response
   ↑                                                                      │
   └─────────────────── Error Handler ←───────────────────────────────────┘
```

## 🔐 JWT Authentication Middleware

### Core JWT Middleware Implementation

```go
package middleware

import (
    "context"
    "net/http"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/auth/jwt"
    "microservice-lms-learning/internal/shared/models"
)

type JWTMiddleware struct {
    jwtManager    *jwt.JWTManager
    userClient    *UserServiceClient
    rateLimiter   *RateLimiter
    logger        *logrus.Logger
    metrics       *AuthMetrics
}

type JWTMiddlewareConfig struct {
    JWTManager    *jwt.JWTManager
    UserClient    *UserServiceClient
    RateLimiter   *RateLimiter
    Logger        *logrus.Logger
    Metrics       *AuthMetrics
    SkipPaths     []string
    SkipMethods   []string
}

func NewJWTMiddleware(config JWTMiddlewareConfig) *JWTMiddleware {
    return &JWTMiddleware{
        jwtManager:  config.JWTManager,
        userClient:  config.UserClient,
        rateLimiter: config.RateLimiter,
        logger:      config.Logger,
        metrics:     config.Metrics,
    }
}

func (m *JWTMiddleware) Authenticate() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        // Skip authentication for certain paths
        if m.shouldSkipAuth(c) {
            c.Next()
            return
        }
        
        // Extract token from request
        token := m.extractToken(c)
        if token == "" {
            m.logger.WithFields(logrus.Fields{
                "path":   c.Request.URL.Path,
                "method": c.Request.Method,
                "ip":     c.ClientIP(),
            }).Warn("No authorization token provided")
            
            m.metrics.RecordAuthFailure("no_token")
            c.JSON(http.StatusUnauthorized, gin.H{
                "error":   "Authorization token required",
                "code":    "AUTH_TOKEN_REQUIRED",
                "message": "Please provide a valid authorization token",
            })
            c.Abort()
            return
        }
        
        // Validate token
        claims, err := m.jwtManager.ValidateToken(token)
        if err != nil {
            m.logger.WithError(err).WithFields(logrus.Fields{
                "path":   c.Request.URL.Path,
                "method": c.Request.Method,
                "ip":     c.ClientIP(),
            }).Warn("Invalid JWT token")
            
            m.metrics.RecordAuthFailure("invalid_token")
            c.JSON(http.StatusUnauthorized, gin.H{
                "error":   "Invalid token",
                "code":    "AUTH_TOKEN_INVALID",
                "message": "The provided token is invalid or expired",
            })
            c.Abort()
            return
        }
        
        // Check token expiration
        if time.Now().Unix() > claims.ExpiresAt {
            m.logger.WithFields(logrus.Fields{
                "user_id": claims.UserID,
                "path":    c.Request.URL.Path,
                "method":  c.Request.Method,
                "ip":      c.ClientIP(),
            }).Warn("JWT token expired")
            
            m.metrics.RecordAuthFailure("token_expired")
            c.JSON(http.StatusUnauthorized, gin.H{
                "error":   "Token expired",
                "code":    "AUTH_TOKEN_EXPIRED",
                "message": "Please refresh your token",
            })
            c.Abort()
            return
        }
        
        // Rate limiting check
        if !m.rateLimiter.Allow(claims.UserID, c.ClientIP()) {
            m.logger.WithFields(logrus.Fields{
                "user_id": claims.UserID,
                "path":    c.Request.URL.Path,
                "method":  c.Request.Method,
                "ip":      c.ClientIP(),
            }).Warn("Rate limit exceeded")
            
            m.metrics.RecordAuthFailure("rate_limit_exceeded")
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error":   "Rate limit exceeded",
                "code":    "AUTH_RATE_LIMIT_EXCEEDED",
                "message": "Too many requests, please try again later",
            })
            c.Abort()
            return
        }
        
        // Get fresh user data from User Service
        user, err := m.userClient.GetUser(claims.UserID)
        if err != nil {
            m.logger.WithError(err).WithFields(logrus.Fields{
                "user_id": claims.UserID,
                "path":    c.Request.URL.Path,
                "method":  c.Request.Method,
            }).Error("Failed to get user from User Service")
            
            m.metrics.RecordAuthFailure("user_service_error")
            c.JSON(http.StatusInternalServerError, gin.H{
                "error":   "Internal server error",
                "code":    "AUTH_USER_SERVICE_ERROR",
                "message": "Unable to verify user information",
            })
            c.Abort()
            return
        }
        
        // Check if user is still active
        if !user.IsActive {
            m.logger.WithFields(logrus.Fields{
                "user_id": claims.UserID,
                "path":    c.Request.URL.Path,
                "method":  c.Request.Method,
                "ip":      c.ClientIP(),
            }).Warn("User account is inactive")
            
            m.metrics.RecordAuthFailure("user_inactive")
            c.JSON(http.StatusUnauthorized, gin.H{
                "error":   "Account inactive",
                "code":    "AUTH_USER_INACTIVE",
                "message": "Your account has been deactivated",
            })
            c.Abort()
            return
        }
        
        // Set user context
        c.Set("user", user)
        c.Set("user_id", claims.UserID)
        c.Set("user_role", claims.Role)
        c.Set("user_permissions", claims.Permissions)
        c.Set("session_id", claims.SessionID)
        
        // Record successful authentication
        m.metrics.RecordAuthSuccess()
        m.logger.WithFields(logrus.Fields{
            "user_id": claims.UserID,
            "email":   claims.Email,
            "role":    claims.Role,
            "path":    c.Request.URL.Path,
            "method":  c.Request.Method,
            "ip":      c.ClientIP(),
            "duration_ms": time.Since(start).Milliseconds(),
        }).Info("User authenticated successfully")
        
        c.Next()
    }
}

func (m *JWTMiddleware) shouldSkipAuth(c *gin.Context) bool {
    path := c.Request.URL.Path
    method := c.Request.Method
    
    // Skip paths
    skipPaths := []string{
        "/health",
        "/metrics",
        "/api/v1/auth/login",
        "/api/v1/auth/register",
        "/api/v1/auth/refresh",
    }
    
    for _, skipPath := range skipPaths {
        if path == skipPath {
            return true
        }
    }
    
    // Skip methods
    skipMethods := []string{"OPTIONS"}
    for _, skipMethod := range skipMethods {
        if method == skipMethod {
            return true
        }
    }
    
    return false
}

func (m *JWTMiddleware) extractToken(c *gin.Context) string {
    // Try Authorization header first
    authHeader := c.GetHeader("Authorization")
    if authHeader != "" {
        parts := strings.Split(authHeader, " ")
        if len(parts) == 2 && parts[0] == "Bearer" {
            return parts[1]
        }
    }
    
    // Try query parameter
    token := c.Query("token")
    if token != "" {
        return token
    }
    
    // Try cookie
    token, err := c.Cookie("auth_token")
    if err == nil && token != "" {
        return token
    }
    
    return ""
}
```

## 🔒 Role-Based Access Control Middleware

### RBAC Middleware Implementation

```go
package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
)

type RBACMiddleware struct {
    logger *logrus.Logger
    metrics *AuthMetrics
}

type RBACConfig struct {
    Logger  *logrus.Logger
    Metrics *AuthMetrics
}

func NewRBACMiddleware(config RBACConfig) *RBACMiddleware {
    return &RBACMiddleware{
        logger:  config.Logger,
        metrics: config.Metrics,
    }
}

func (m *RBACMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole, exists := c.Get("user_role")
        if !exists {
            m.logger.WithFields(logrus.Fields{
                "path":   c.Request.URL.Path,
                "method": c.Request.Method,
                "ip":     c.ClientIP(),
            }).Warn("User role not found in context")
            
            m.metrics.RecordAuthFailure("role_not_found")
            c.JSON(http.StatusUnauthorized, gin.H{
                "error":   "User role not found",
                "code":    "AUTH_ROLE_NOT_FOUND",
                "message": "User role information is missing",
            })
            c.Abort()
            return
        }
        
        role := userRole.(string)
        for _, requiredRole := range roles {
            if role == requiredRole {
                m.logger.WithFields(logrus.Fields{
                    "user_role": role,
                    "required_role": requiredRole,
                    "path": c.Request.URL.Path,
                    "method": c.Request.Method,
                }).Debug("Role-based access granted")
                
                c.Next()
                return
            }
        }
        
        m.logger.WithFields(logrus.Fields{
            "user_role": role,
            "required_roles": roles,
            "path": c.Request.URL.Path,
            "method": c.Request.Method,
            "ip": c.ClientIP(),
        }).Warn("Insufficient permissions")
        
        m.metrics.RecordAuthFailure("insufficient_permissions")
        c.JSON(http.StatusForbidden, gin.H{
            "error":   "Insufficient permissions",
            "code":    "AUTH_INSUFFICIENT_PERMISSIONS",
            "message": "You don't have the required permissions to access this resource",
        })
        c.Abort()
    }
}

func (m *RBACMiddleware) RequirePermission(permissions ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userPermissions, exists := c.Get("user_permissions")
        if !exists {
            m.logger.WithFields(logrus.Fields{
                "path":   c.Request.URL.Path,
                "method": c.Request.Method,
                "ip":     c.ClientIP(),
            }).Warn("User permissions not found in context")
            
            m.metrics.RecordAuthFailure("permissions_not_found")
            c.JSON(http.StatusUnauthorized, gin.H{
                "error":   "User permissions not found",
                "code":    "AUTH_PERMISSIONS_NOT_FOUND",
                "message": "User permission information is missing",
            })
            c.Abort()
            return
        }
        
        userPerms := userPermissions.([]string)
        for _, requiredPermission := range permissions {
            if m.hasPermission(userPerms, requiredPermission) {
                m.logger.WithFields(logrus.Fields{
                    "user_permissions": userPerms,
                    "required_permission": requiredPermission,
                    "path": c.Request.URL.Path,
                    "method": c.Request.Method,
                }).Debug("Permission-based access granted")
                
                c.Next()
                return
            }
        }
        
        m.logger.WithFields(logrus.Fields{
            "user_permissions": userPerms,
            "required_permissions": permissions,
            "path": c.Request.URL.Path,
            "method": c.Request.Method,
            "ip": c.ClientIP(),
        }).Warn("Insufficient permissions")
        
        m.metrics.RecordAuthFailure("insufficient_permissions")
        c.JSON(http.StatusForbidden, gin.H{
            "error":   "Insufficient permissions",
            "code":    "AUTH_INSUFFICIENT_PERMISSIONS",
            "message": "You don't have the required permissions to access this resource",
        })
        c.Abort()
    }
}

func (m *RBACMiddleware) hasPermission(userPermissions []string, requiredPermission string) bool {
    for _, permission := range userPermissions {
        if permission == requiredPermission {
            return true
        }
        
        // Check wildcard permissions
        if strings.HasSuffix(permission, "*") {
            prefix := strings.TrimSuffix(permission, "*")
            if strings.HasPrefix(requiredPermission, prefix) {
                return true
            }
        }
    }
    return false
}

// Usage examples:
// router.GET("/admin/users", jwtMiddleware.Authenticate(), rbacMiddleware.RequireRole("admin"), getUsers)
// router.POST("/courses", jwtMiddleware.Authenticate(), rbacMiddleware.RequirePermission("write:courses"), createCourse)
// router.DELETE("/users/:id", jwtMiddleware.Authenticate(), rbacMiddleware.RequireRole("admin", "moderator"), deleteUser)
```

## ⚡ Rate Limiting Middleware

### Advanced Rate Limiting Implementation

```go
package middleware

import (
    "context"
    "fmt"
    "net/http"
    "strconv"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
)

type RateLimiter struct {
    redis  *redis.Client
    logger *logrus.Logger
    metrics *AuthMetrics
}

type RateLimitConfig struct {
    Window    time.Duration
    Limit     int
    Redis     *redis.Client
    Logger    *logrus.Logger
    Metrics   *AuthMetrics
}

func NewRateLimiter(config RateLimitConfig) *RateLimiter {
    return &RateLimiter{
        redis:   config.Redis,
        logger:  config.Logger,
        metrics: config.Metrics,
    }
}

func (rl *RateLimiter) Allow(userID int, ipAddress string) bool {
    // Create rate limit keys
    userKey := fmt.Sprintf("rate_limit:user:%d", userID)
    ipKey := fmt.Sprintf("rate_limit:ip:%s", ipAddress)
    
    // Check user-based rate limit
    if !rl.checkRateLimit(userKey, 100, time.Minute) { // 100 requests per minute per user
        rl.logger.WithFields(logrus.Fields{
            "user_id": userID,
            "ip":      ipAddress,
        }).Warn("User rate limit exceeded")
        
        rl.metrics.RecordRateLimitExceeded("user")
        return false
    }
    
    // Check IP-based rate limit
    if !rl.checkRateLimit(ipKey, 1000, time.Minute) { // 1000 requests per minute per IP
        rl.logger.WithFields(logrus.Fields{
            "user_id": userID,
            "ip":      ipAddress,
        }).Warn("IP rate limit exceeded")
        
        rl.metrics.RecordRateLimitExceeded("ip")
        return false
    }
    
    return true
}

func (rl *RateLimiter) checkRateLimit(key string, limit int, window time.Duration) bool {
    ctx := context.Background()
    
    // Use Redis pipeline for atomic operations
    pipe := rl.redis.Pipeline()
    
    // Increment counter
    incr := pipe.Incr(ctx, key)
    
    // Set expiration if this is the first request
    pipe.Expire(ctx, key, window)
    
    // Execute pipeline
    _, err := pipe.Exec(ctx)
    if err != nil {
        rl.logger.WithError(err).Error("Failed to check rate limit")
        return true // Allow on error
    }
    
    count, err := incr.Result()
    if err != nil {
        rl.logger.WithError(err).Error("Failed to get rate limit count")
        return true // Allow on error
    }
    
    return count <= int64(limit)
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        userID, exists := c.Get("user_id")
        if !exists {
            // For unauthenticated requests, use IP-based rate limiting
            ipAddress := c.ClientIP()
            if !rl.Allow(0, ipAddress) {
                c.JSON(http.StatusTooManyRequests, gin.H{
                    "error":   "Rate limit exceeded",
                    "code":    "RATE_LIMIT_EXCEEDED",
                    "message": "Too many requests, please try again later",
                })
                c.Abort()
                return
            }
            c.Next()
            return
        }
        
        userIDInt := userID.(int)
        ipAddress := c.ClientIP()
        
        if !rl.Allow(userIDInt, ipAddress) {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error":   "Rate limit exceeded",
                "code":    "RATE_LIMIT_EXCEEDED",
                "message": "Too many requests, please try again later",
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

## 🛡️ Security Headers Middleware

### Comprehensive Security Middleware

```go
package middleware

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
)

type SecurityMiddleware struct {
    logger *logrus.Logger
}

func NewSecurityMiddleware(logger *logrus.Logger) *SecurityMiddleware {
    return &SecurityMiddleware{
        logger: logger,
    }
}

func (sm *SecurityMiddleware) SecurityHeaders() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Set security headers
        c.Header("X-Content-Type-Options", "nosniff")
        c.Header("X-Frame-Options", "DENY")
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
        c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
        c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
        c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'")
        
        // Remove server information
        c.Header("Server", "")
        
        c.Next()
    }
}

func (sm *SecurityMiddleware) RequestSizeLimit(maxSize int64) gin.HandlerFunc {
    return func(c *gin.Context) {
        if c.Request.ContentLength > maxSize {
            sm.logger.WithFields(logrus.Fields{
                "content_length": c.Request.ContentLength,
                "max_size":       maxSize,
                "path":           c.Request.URL.Path,
                "method":         c.Request.Method,
                "ip":             c.ClientIP(),
            }).Warn("Request size exceeded")
            
            c.JSON(http.StatusRequestEntityTooLarge, gin.H{
                "error":   "Request too large",
                "code":    "REQUEST_TOO_LARGE",
                "message": "Request size exceeds the maximum allowed limit",
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}

func (sm *SecurityMiddleware) Timeout(timeout time.Duration) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Set timeout context
        ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
        defer cancel()
        
        c.Request = c.Request.WithContext(ctx)
        
        // Create a channel to signal completion
        done := make(chan struct{})
        
        go func() {
            c.Next()
            close(done)
        }()
        
        select {
        case <-done:
            // Request completed successfully
        case <-ctx.Done():
            sm.logger.WithFields(logrus.Fields{
                "path":    c.Request.URL.Path,
                "method":  c.Request.Method,
                "timeout": timeout,
                "ip":      c.ClientIP(),
            }).Warn("Request timeout")
            
            c.JSON(http.StatusRequestTimeout, gin.H{
                "error":   "Request timeout",
                "code":    "REQUEST_TIMEOUT",
                "message": "Request took too long to process",
            })
            c.Abort()
        }
    }
}
```

## 📊 Middleware Monitoring

### Auth Metrics Implementation

```go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

type AuthMetrics struct {
    authAttempts      prometheus.Counter
    authSuccesses     prometheus.Counter
    authFailures      prometheus.Counter
    authDuration      prometheus.Histogram
    rateLimitHits     prometheus.Counter
    roleCheckFailures prometheus.Counter
    permissionDenied  prometheus.Counter
}

func NewAuthMetrics() *AuthMetrics {
    return &AuthMetrics{
        authAttempts: promauto.NewCounter(prometheus.CounterOpts{
            Name: "auth_attempts_total",
            Help: "Total number of authentication attempts",
        }),
        authSuccesses: promauto.NewCounter(prometheus.CounterOpts{
            Name: "auth_successes_total",
            Help: "Total number of successful authentications",
        }),
        authFailures: promauto.NewCounter(prometheus.CounterOpts{
            Name: "auth_failures_total",
            Help: "Total number of failed authentications",
        }),
        authDuration: promauto.NewHistogram(prometheus.HistogramOpts{
            Name: "auth_duration_seconds",
            Help: "Duration of authentication process",
        }),
        rateLimitHits: promauto.NewCounter(prometheus.CounterOpts{
            Name: "rate_limit_hits_total",
            Help: "Total number of rate limit hits",
        }),
        roleCheckFailures: promauto.NewCounter(prometheus.CounterOpts{
            Name: "role_check_failures_total",
            Help: "Total number of role check failures",
        }),
        permissionDenied: promauto.NewCounter(prometheus.CounterOpts{
            Name: "permission_denied_total",
            Help: "Total number of permission denials",
        }),
    }
}

func (m *AuthMetrics) RecordAuthAttempt() {
    m.authAttempts.Inc()
}

func (m *AuthMetrics) RecordAuthSuccess() {
    m.authSuccesses.Inc()
}

func (m *AuthMetrics) RecordAuthFailure(reason string) {
    m.authFailures.Inc()
}

func (m *AuthMetrics) RecordAuthDuration(duration float64) {
    m.authDuration.Observe(duration)
}

func (m *AuthMetrics) RecordRateLimitExceeded(limitType string) {
    m.rateLimitHits.Inc()
}

func (m *AuthMetrics) RecordRoleCheckFailure() {
    m.roleCheckFailures.Inc()
}

func (m *AuthMetrics) RecordPermissionDenied() {
    m.permissionDenied.Inc()
}
```

## 🧪 Middleware Testing

### Comprehensive Test Suite

```go
package middleware_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "microservice-lms-learning/internal/auth/middleware"
    "microservice-lms-learning/internal/shared/models"
)

func TestJWTMiddleware_Authenticate(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    
    // Mock dependencies
    mockJWTManager := &MockJWTManager{}
    mockUserClient := &MockUserServiceClient{}
    mockRateLimiter := &MockRateLimiter{}
    mockLogger := &MockLogger{}
    mockMetrics := &MockAuthMetrics{}
    
    // Setup middleware
    jwtMiddleware := middleware.NewJWTMiddleware(middleware.JWTMiddlewareConfig{
        JWTManager:  mockJWTManager,
        UserClient:  mockUserClient,
        RateLimiter: mockRateLimiter,
        Logger:      mockLogger,
        Metrics:     mockMetrics,
    })
    
    // Setup router
    router := gin.New()
    router.Use(jwtMiddleware.Authenticate())
    router.GET("/protected", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "success"})
    })
    
    t.Run("Valid Token", func(t *testing.T) {
        // Mock successful token validation
        mockJWTManager.On("ValidateToken", "valid-token").Return(&models.LMSClaims{
            UserID: 1,
            Email:  "test@example.com",
            Role:   "student",
        }, nil)
        
        // Mock rate limiter
        mockRateLimiter.On("Allow", 1, "127.0.0.1").Return(true)
        
        // Mock user client
        mockUserClient.On("GetUser", 1).Return(&models.User{
            ID:       1,
            Email:    "test@example.com",
            Username: "testuser",
            Role:     "student",
            IsActive: true,
        }, nil)
        
        // Mock metrics
        mockMetrics.On("RecordAuthSuccess").Return()
        
        // Make request
        req := httptest.NewRequest("GET", "/protected", nil)
        req.Header.Set("Authorization", "Bearer valid-token")
        
        w := httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        // Assertions
        assert.Equal(t, 200, w.Code)
        
        var response map[string]interface{}
        json.Unmarshal(w.Body.Bytes(), &response)
        assert.Equal(t, "success", response["message"])
        
        // Verify mocks
        mockJWTManager.AssertExpectations(t)
        mockUserClient.AssertExpectations(t)
        mockRateLimiter.AssertExpectations(t)
        mockMetrics.AssertExpectations(t)
    })
    
    t.Run("Invalid Token", func(t *testing.T) {
        // Mock failed token validation
        mockJWTManager.On("ValidateToken", "invalid-token").Return(nil, assert.AnError)
        
        // Mock metrics
        mockMetrics.On("RecordAuthFailure", "invalid_token").Return()
        
        // Make request
        req := httptest.NewRequest("GET", "/protected", nil)
        req.Header.Set("Authorization", "Bearer invalid-token")
        
        w := httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        // Assertions
        assert.Equal(t, 401, w.Code)
        
        var response map[string]interface{}
        json.Unmarshal(w.Body.Bytes(), &response)
        assert.Equal(t, "Invalid token", response["error"])
        assert.Equal(t, "AUTH_TOKEN_INVALID", response["code"])
    })
    
    t.Run("No Token", func(t *testing.T) {
        // Mock metrics
        mockMetrics.On("RecordAuthFailure", "no_token").Return()
        
        // Make request
        req := httptest.NewRequest("GET", "/protected", nil)
        
        w := httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        // Assertions
        assert.Equal(t, 401, w.Code)
        
        var response map[string]interface{}
        json.Unmarshal(w.Body.Bytes(), &response)
        assert.Equal(t, "Authorization token required", response["error"])
        assert.Equal(t, "AUTH_TOKEN_REQUIRED", response["code"])
    })
}

func TestRBACMiddleware_RequireRole(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    
    mockLogger := &MockLogger{}
    mockMetrics := &MockAuthMetrics{}
    
    rbacMiddleware := middleware.NewRBACMiddleware(middleware.RBACConfig{
        Logger:  mockLogger,
        Metrics: mockMetrics,
    })
    
    router := gin.New()
    router.Use(func(c *gin.Context) {
        // Mock user context
        c.Set("user_role", "student")
    })
    router.Use(rbacMiddleware.RequireRole("admin"))
    router.GET("/admin-only", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "success"})
    })
    
    t.Run("Insufficient Role", func(t *testing.T) {
        // Mock metrics
        mockMetrics.On("RecordAuthFailure", "insufficient_permissions").Return()
        
        // Make request
        req := httptest.NewRequest("GET", "/admin-only", nil)
        
        w := httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        // Assertions
        assert.Equal(t, 403, w.Code)
        
        var response map[string]interface{}
        json.Unmarshal(w.Body.Bytes(), &response)
        assert.Equal(t, "Insufficient permissions", response["error"])
        assert.Equal(t, "AUTH_INSUFFICIENT_PERMISSIONS", response["code"])
    })
}
```

## 🚀 Production Configuration

### Middleware Configuration

```go
package config

import (
    "time"
    "github.com/redis/go-redis/v9"
)

type MiddlewareConfig struct {
    JWT      JWTConfig
    RBAC     RBACConfig
    RateLimit RateLimitConfig
    Security SecurityConfig
}

type JWTConfig struct {
    Secret        string
    AccessExpiry  time.Duration
    RefreshExpiry time.Duration
    Issuer        string
    Audience      string
}

type RBACConfig struct {
    DefaultRole      string
    AdminRole        string
    ModeratorRole    string
    StudentRole      string
    InstructorRole   string
}

type RateLimitConfig struct {
    UserLimit    int
    IPLimit      int
    Window       time.Duration
    Redis        *redis.Client
}

type SecurityConfig struct {
    MaxRequestSize int64
    Timeout        time.Duration
    EnableCORS     bool
    CORSOrigins    []string
}
```

This lesson provides comprehensive authentication middleware implementation with production-level features including JWT validation, RBAC, rate limiting, security headers, monitoring, and comprehensive testing!
