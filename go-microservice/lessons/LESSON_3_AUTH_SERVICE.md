# 📚 Lesson 3: Authentication Service & JWT - Complete Implementation Guide

## 🎯 Learning Objectives

By the end of this lesson, you will:

- **Master JWT implementation** with detailed code examples
- **Build a production-ready Authentication Service** with all components
- **Implement comprehensive password security** with bcrypt and validation
- **Create JWT token lifecycle management** (generation, validation, refresh, revocation)
- **Design event-driven authentication** with Redis pub/sub
- **Build authentication middleware** for all services
- **Implement service-to-service authentication** patterns
- **Handle security best practices** (rate limiting, brute force protection)
- **Integrate with User Service** via HTTP and events
- **Deploy and monitor** authentication systems

## 🔐 JWT Authentication Deep Dive

### What is JWT?

**JWT (JSON Web Token)** is a compact, URL-safe way to represent claims between two parties. It's perfect for microservices because:

- ✅ **Stateless** - No server-side session storage needed
- ✅ **Self-contained** - All user info is in the token
- ✅ **Secure** - Cryptographically signed
- ✅ **Scalable** - Works across multiple services
- ✅ **Standard** - Industry standard format

### JWT Structure

```
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c
```

**Three parts separated by dots (.)**:

1. **Header** - Algorithm and token type
2. **Payload** - Claims (user data)
3. **Signature** - Verification signature

### JWT Claims

```json
{
  "sub": "1234567890",        // Subject (user ID)
  "name": "John Doe",          // User name
  "email": "john@example.com", // User email
  "role": "student",           // User role
  "iat": 1516239022,          // Issued at
  "exp": 1516242622,          // Expires at
  "iss": "auth-service"       // Issuer
}
```

## 🏗️ Auth Service Architecture

### Service Responsibilities

**Auth Service handles:**

- User registration and login
- Password hashing and verification
- JWT token generation and validation
- Token refresh and revocation
- Authentication middleware
- Service-to-service authentication
- Event publishing for authentication events

### Database Design

**Auth Service Database (auth_db):**

```sql
-- Sessions table for active sessions
CREATE TABLE sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- References user in User Service (no FK constraint)
    session_token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Refresh tokens table
CREATE TABLE refresh_tokens (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- References user in User Service (no FK constraint)
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    is_revoked BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Failed login attempts for security
CREATE TABLE failed_login_attempts (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    ip_address INET NOT NULL,
    attempted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    user_agent TEXT
);

-- Indexes for performance
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_token ON sessions(session_token);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_failed_logins_email ON failed_login_attempts(email);
CREATE INDEX idx_failed_logins_ip ON failed_login_attempts(ip_address);
```

## 🔄 Service Communication Patterns

### Auth Service → User Service Communication

```
┌─────────────────┐    HTTP Request    ┌─────────────────┐
│   Auth Service  │ ──────────────────► │   User Service  │
│                 │                    │                 │
│ - Login/Register│                    │ - Get User Data │
│ - JWT Generation│                    │ - Update Profile│
│ - Token Validation│                  │ - User Management│
└─────────────────┘                    └─────────────────┘
```

### Event-Driven Communication Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Event-Driven Authentication                   │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Auth      │ │   Redis     │ │ Notification│
│  Service    │ │  Pub/Sub    │ │  Service    │
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │Publish  │ │ │ │Channels │ │ │ │Consume  │ │
│ │Events   │ │ │ │Events   │ │ │ │Events   │ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Course    │ │ Enrollment  │ │   Content   │
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │Consume  │ │ │ │Consume  │ │ │ │Consume  │ │
│ │Events   │ │ │ │Events   │ │ │ │Events   │ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🎯 Detailed Event Architecture Implementation

### Redis Event System Design

**Event Types and Channels:**

```go
// Event Types
const (
    EventTypeUserCreated     = "user.created"
    EventTypeUserLoggedIn    = "user.logged_in"
    EventTypeUserLoggedOut   = "user.logged_out"
    EventTypeTokenRevoked    = "token.revoked"
    EventTypePasswordChanged = "password.changed"
    EventTypeAccountLocked   = "account.locked"
    EventTypeFailedLogin     = "login.failed"
)

// Redis Channels
const (
    ChannelUserEvents     = "user.events"
    ChannelAuthEvents     = "auth.events"
    ChannelSecurityEvents = "security.events"
)
```

**Event Publisher Implementation:**

```go
type EventPublisher struct {
    client *redis.Client
    logger *logrus.Logger
}

func (p *EventPublisher) PublishUserCreated(user *User) error {
    event := &UserCreatedEvent{
        Type:      EventTypeUserCreated,
        UserID:    user.ID,
        Email:     user.Email,
        Username:  user.Username,
        Role:      user.Role,
        Timestamp: time.Now(),
    }
    
    return p.publishEvent(ChannelUserEvents, event)
}

func (p *EventPublisher) PublishUserLoggedIn(user *User, ip string) error {
    event := &UserLoggedInEvent{
        Type:      EventTypeUserLoggedIn,
        UserID:    user.ID,
        Email:     user.Email,
        IPAddress: ip,
        Timestamp: time.Now(),
    }
    
    return p.publishEvent(ChannelAuthEvents, event)
}

func (p *EventPublisher) PublishFailedLogin(email, ip string) error {
    event := &FailedLoginEvent{
        Type:      EventTypeFailedLogin,
        Email:     email,
        IPAddress: ip,
        Timestamp: time.Now(),
    }
    
    return p.publishEvent(ChannelSecurityEvents, event)
}

func (p *EventPublisher) publishEvent(channel string, event interface{}) error {
    data, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    return p.client.Publish(context.Background(), channel, data).Err()
}
```

**Event Consumer Implementation:**

```go
type EventConsumer struct {
    client *redis.Client
    logger *logrus.Logger
}

func (c *EventConsumer) StartConsuming() {
    pubsub := c.client.Subscribe(ChannelUserEvents, ChannelAuthEvents, ChannelSecurityEvents)
    defer pubsub.Close()
    
    for {
        msg, err := pubsub.ReceiveMessage()
        if err != nil {
            c.logger.Error("Failed to receive message:", err)
            continue
        }
        
        c.handleEvent(msg.Channel, msg.Payload)
    }
}

func (c *EventConsumer) handleEvent(channel, payload string) {
    switch channel {
    case ChannelUserEvents:
        c.handleUserEvent(payload)
    case ChannelAuthEvents:
        c.handleAuthEvent(payload)
    case ChannelSecurityEvents:
        c.handleSecurityEvent(payload)
    }
}

func (c *EventConsumer) handleUserEvent(payload string) {
    var event UserCreatedEvent
    if err := json.Unmarshal([]byte(payload), &event); err != nil {
        c.logger.Error("Failed to unmarshal user event:", err)
        return
    }
    
    // Send welcome email
    c.sendWelcomeEmail(event.Email, event.Username)
    
    // Update user cache
    c.updateUserCache(event.UserID, event.Email)
}

func (c *EventConsumer) handleAuthEvent(payload string) {
    var event UserLoggedInEvent
    if err := json.Unmarshal([]byte(payload), &event); err != nil {
        c.logger.Error("Failed to unmarshal auth event:", err)
        return
    }
    
    // Log user activity
    c.logUserActivity(event.UserID, event.IPAddress)
    
    // Update last login time
    c.updateLastLogin(event.UserID)
}

func (c *EventConsumer) handleSecurityEvent(payload string) {
    var event FailedLoginEvent
    if err := json.Unmarshal([]byte(payload), &event); err != nil {
        c.logger.Error("Failed to unmarshal security event:", err)
        return
    }
    
    // Check for brute force attempts
    c.checkBruteForceAttempts(event.Email, event.IPAddress)
    
    // Send security alert if needed
    c.sendSecurityAlert(event.Email, event.IPAddress)
}
```

## 🛡️ Comprehensive Authentication Middleware

### Middleware Architecture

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

### JWT Authentication Middleware

**Complete Implementation:**

```go
type JWTMiddleware struct {
    jwtManager    *JWTManager
    userClient    *UserServiceClient
    rateLimiter   *RateLimiter
    logger        *logrus.Logger
}

func (m *JWTMiddleware) Authenticate() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. Extract token from header
        token := m.extractToken(c)
        if token == "" {
            c.JSON(401, gin.H{"error": "Authorization token required"})
            c.Abort()
            return
        }
        
        // 2. Validate token
        claims, err := m.jwtManager.ValidateToken(token)
        if err != nil {
            m.logger.Warn("Invalid token:", err)
            c.JSON(401, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        // 3. Check token expiration
        if time.Now().Unix() > claims.ExpiresAt {
            c.JSON(401, gin.H{"error": "Token expired"})
            c.Abort()
            return
        }
        
        // 4. Rate limiting check
        if !m.rateLimiter.Allow(claims.UserID) {
            c.JSON(429, gin.H{"error": "Rate limit exceeded"})
            c.Abort()
            return
        }
        
        // 5. Get fresh user data from User Service
        user, err := m.userClient.GetUser(claims.UserID)
        if err != nil {
            m.logger.Error("Failed to get user:", err)
            c.JSON(500, gin.H{"error": "Internal server error"})
            c.Abort()
            return
        }
        
        // 6. Check if user is still active
        if !user.IsActive {
            c.JSON(401, gin.H{"error": "User account is inactive"})
            c.Abort()
            return
        }
        
        // 7. Set user context
        c.Set("user", user)
        c.Set("user_id", claims.UserID)
        c.Set("user_role", claims.Role)
        
        c.Next()
    }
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
    return c.Query("token")
}
```

### Role-Based Access Control Middleware

```go
func (m *JWTMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole, exists := c.Get("user_role")
        if !exists {
            c.JSON(401, gin.H{"error": "User role not found"})
            c.Abort()
            return
        }
        
        role := userRole.(string)
        for _, requiredRole := range roles {
            if role == requiredRole {
                c.Next()
                return
            }
        }
        
        c.JSON(403, gin.H{"error": "Insufficient permissions"})
        c.Abort()
    }
}

// Usage examples:
// router.GET("/admin/users", jwtMiddleware.RequireRole("admin"), getUsers)
// router.POST("/courses", jwtMiddleware.RequireRole("instructor", "admin"), createCourse)
```

### Rate Limiting Middleware

```go
type RateLimiter struct {
    redis  *redis.Client
    window time.Duration
    limit  int
}

func (r *RateLimiter) Allow(userID int) bool {
    key := fmt.Sprintf("rate_limit:%d", userID)
    
    // Get current count
    count, err := r.redis.Get(context.Background(), key).Int()
    if err != nil && err != redis.Nil {
        return true // Allow on error
    }
    
    if count >= r.limit {
        return false
    }
    
    // Increment counter
    pipe := r.redis.Pipeline()
    pipe.Incr(context.Background(), key)
    pipe.Expire(context.Background(), key, r.window)
    _, err = pipe.Exec(context.Background())
    
    return err == nil
}
```

### Security Middleware

```go
func SecurityMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. Set security headers
        c.Header("X-Content-Type-Options", "nosniff")
        c.Header("X-Frame-Options", "DENY")
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        
        // 2. Log security events
        if c.Request.Method == "POST" || c.Request.Method == "PUT" {
            logSecurityEvent(c)
        }
        
        c.Next()
    }
}

func logSecurityEvent(c *gin.Context) {
    event := SecurityEvent{
        Type:        "api_access",
        IP:          c.ClientIP(),
        UserAgent:   c.GetHeader("User-Agent"),
        Method:      c.Request.Method,
        Path:        c.Request.URL.Path,
        Timestamp:   time.Now(),
    }
    
    // Publish to security events channel
    publishSecurityEvent(event)
}
```

## 🔐 Password Security Implementation

### Password Hashing with bcrypt

```go
type PasswordManager struct {
    cost int
}

func NewPasswordManager() *PasswordManager {
    return &PasswordManager{
        cost: 12, // High cost for security
    }
}

func (p *PasswordManager) HashPassword(password string) (string, error) {
    hash, err := bcrypt.GenerateFromPassword([]byte(password), p.cost)
    if err != nil {
        return "", fmt.Errorf("failed to hash password: %w", err)
    }
    return string(hash), nil
}

func (p *PasswordManager) VerifyPassword(hashedPassword, password string) error {
    return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func (p *PasswordManager) ValidatePasswordStrength(password string) error {
    if len(password) < 8 {
        return fmt.Errorf("password must be at least 8 characters long")
    }
    
    if !regexp.MustCompile(`[A-Z]`).MatchString(password) {
        return fmt.Errorf("password must contain at least one uppercase letter")
    }
    
    if !regexp.MustCompile(`[a-z]`).MatchString(password) {
        return fmt.Errorf("password must contain at least one lowercase letter")
    }
    
    if !regexp.MustCompile(`[0-9]`).MatchString(password) {
        return fmt.Errorf("password must contain at least one number")
    }
    
    if !regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password) {
        return fmt.Errorf("password must contain at least one special character")
    }
    
    return nil
}
```

## 🚀 JWT Implementation

### JWT Manager

```go
type JWTManager struct {
    secret     string
    expiryTime time.Duration
}

func NewJWTManager(secret string, expiryTime time.Duration) *JWTManager {
    return &JWTManager{
        secret:     secret,
        expiryTime: expiryTime,
    }
}

func (j *JWTManager) GenerateToken(user *User) (string, error) {
    now := time.Now()
    claims := &JWTClaims{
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

func (j *JWTManager) ValidateToken(tokenString string) (*JWTClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(j.secret), nil
    })
    
    if err != nil {
        return nil, fmt.Errorf("failed to parse token: %w", err)
    }
    
    if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, fmt.Errorf("invalid token")
}
```

## 🔄 Service Integration

### User Service Client

```go
type UserServiceClient struct {
    client  *http.Client
    baseURL string
}

func NewUserServiceClient(baseURL string) *UserServiceClient {
    return &UserServiceClient{
        client:  &http.Client{Timeout: 30 * time.Second},
        baseURL: baseURL,
    }
}

func (c *UserServiceClient) GetUser(id int) (*User, error) {
    resp, err := c.client.Get(fmt.Sprintf("%s/users/%d", c.baseURL, id))
    if err != nil {
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("user not found")
    }
    
    var user User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("failed to decode user: %w", err)
    }
    
    return &user, nil
}

func (c *UserServiceClient) CreateUser(req *CreateUserRequest) (*User, error) {
    data, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }
    
    resp, err := c.client.Post(fmt.Sprintf("%s/users", c.baseURL), "application/json", bytes.NewBuffer(data))
    if err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusCreated {
        return nil, fmt.Errorf("failed to create user: status %d", resp.StatusCode)
    }
    
    var user User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("failed to decode user: %w", err)
    }
    
    return &user, nil
}
```

## 🛡️ Security Best Practices

### Rate Limiting Implementation

```go
type BruteForceProtection struct {
    redis *redis.Client
}

func (b *BruteForceProtection) CheckFailedAttempts(email, ip string) (bool, error) {
    // Check email-based attempts
    emailKey := fmt.Sprintf("failed_attempts:email:%s", email)
    emailCount, err := b.redis.Get(context.Background(), emailKey).Int()
    if err != nil && err != redis.Nil {
        return false, err
    }
    
    // Check IP-based attempts
    ipKey := fmt.Sprintf("failed_attempts:ip:%s", ip)
    ipCount, err := b.redis.Get(context.Background(), ipKey).Int()
    if err != nil && err != redis.Nil {
        return false, err
    }
    
    // Allow if under limits
    return emailCount < 5 && ipCount < 10, nil
}

func (b *BruteForceProtection) RecordFailedAttempt(email, ip string) error {
    // Record email attempt
    emailKey := fmt.Sprintf("failed_attempts:email:%s", email)
    if err := b.redis.Incr(context.Background(), emailKey).Err(); err != nil {
        return err
    }
    b.redis.Expire(context.Background(), emailKey, time.Hour)
    
    // Record IP attempt
    ipKey := fmt.Sprintf("failed_attempts:ip:%s", ip)
    if err := b.redis.Incr(context.Background(), ipKey).Err(); err != nil {
        return err
    }
    b.redis.Expire(context.Background(), ipKey, time.Hour)
    
    return nil
}
```

### Session Management

```go
type SessionManager struct {
    redis *redis.Client
}

func (s *SessionManager) CreateSession(userID int, ip string) (string, error) {
    sessionID := generateSessionID()
    
    session := Session{
        ID:        sessionID,
        UserID:    userID,
        IPAddress: ip,
        ExpiresAt: time.Now().Add(24 * time.Hour),
    }
    
    data, err := json.Marshal(session)
    if err != nil {
        return "", err
    }
    
    key := fmt.Sprintf("session:%s", sessionID)
    return sessionID, s.redis.Set(context.Background(), key, data, 24*time.Hour).Err()
}

func (s *SessionManager) ValidateSession(sessionID string) (*Session, error) {
    key := fmt.Sprintf("session:%s", sessionID)
    data, err := s.redis.Get(context.Background(), key).Result()
    if err != nil {
        return nil, err
    }
    
    var session Session
    if err := json.Unmarshal([]byte(data), &session); err != nil {
        return nil, err
    }
    
    if time.Now().After(session.ExpiresAt) {
        s.redis.Del(context.Background(), key)
        return nil, fmt.Errorf("session expired")
    }
    
    return &session, nil
}
```

## 📊 Monitoring and Logging

### Authentication Metrics

```go
type AuthMetrics struct {
    loginAttempts    prometheus.Counter
    loginSuccesses   prometheus.Counter
    loginFailures    prometheus.Counter
    tokenGenerations prometheus.Counter
    tokenValidations prometheus.Counter
}

func NewAuthMetrics() *AuthMetrics {
    return &AuthMetrics{
        loginAttempts: prometheus.NewCounter(prometheus.CounterOpts{
            Name: "auth_login_attempts_total",
            Help: "Total number of login attempts",
        }),
        loginSuccesses: prometheus.NewCounter(prometheus.CounterOpts{
            Name: "auth_login_successes_total",
            Help: "Total number of successful logins",
        }),
        loginFailures: prometheus.NewCounter(prometheus.CounterOpts{
            Name: "auth_login_failures_total",
            Help: "Total number of failed logins",
        }),
        tokenGenerations: prometheus.NewCounter(prometheus.CounterOpts{
            Name: "auth_token_generations_total",
            Help: "Total number of tokens generated",
        }),
        tokenValidations: prometheus.NewCounter(prometheus.CounterOpts{
            Name: "auth_token_validations_total",
            Help: "Total number of token validations",
        }),
    }
}
```

## 🚀 Deployment Considerations

### Environment Configuration

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5433
DB_USER=auth_user
DB_PASSWORD=auth_password
DB_NAME=auth_db

# Redis Configuration
REDIS_URL=redis://localhost:6379

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-here
JWT_EXPIRY=1h

# Service URLs
USER_SERVICE_URL=http://localhost:8082
NOTIFICATION_SERVICE_URL=http://localhost:8084

# Security Configuration
RATE_LIMIT_WINDOW=1m
RATE_LIMIT_MAX_REQUESTS=100
BRUTE_FORCE_MAX_ATTEMPTS=5

# Monitoring
PROMETHEUS_ENABLED=true
PROMETHEUS_PORT=9090
```

### Health Checks

```go
func (s *AuthService) HealthCheck() gin.HandlerFunc {
    return func(c *gin.Context) {
        health := map[string]interface{}{
            "status": "healthy",
            "timestamp": time.Now(),
            "version": "1.0.0",
        }
        
        // Check database connection
        if err := s.db.Ping(); err != nil {
            health["status"] = "unhealthy"
            health["database"] = "disconnected"
        } else {
            health["database"] = "connected"
        }
        
        // Check Redis connection
        if err := s.redis.Ping(context.Background()).Err(); err != nil {
            health["status"] = "unhealthy"
            health["redis"] = "disconnected"
        } else {
            health["redis"] = "connected"
        }
        
        // Check User Service
        if _, err := s.userClient.HealthCheck(); err != nil {
            health["status"] = "degraded"
            health["user_service"] = "unreachable"
        } else {
            health["user_service"] = "connected"
        }
        
        statusCode := 200
        if health["status"] == "unhealthy" {
            statusCode = 503
        }
        
        c.JSON(statusCode, health)
    }
}
```

This comprehensive lesson now provides detailed implementation guidance for every aspect of authentication in microservices, including event architecture, middleware patterns, security best practices, and monitoring!
