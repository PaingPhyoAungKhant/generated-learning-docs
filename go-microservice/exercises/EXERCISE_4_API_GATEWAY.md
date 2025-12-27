# 🎯 Exercise 4: Build API Gateway for Service Orchestration

## 🎯 Goal

Build the **API Gateway** - the orchestration layer that brings all your microservices together with:

- **Database per Service**: Routes to services with separate databases
- Request routing to all services
- Authentication middleware using JWT
- Load balancing and health checking
- Rate limiting and circuit breaking
- Request/response transformation
- Monitoring and logging
- Service discovery and management

## 📋 What You'll Build

A complete API Gateway that:

- **Routes requests to services with separate databases** (no shared database)
- Routes requests to Auth, User, Course, Enrollment, and Content services
- Validates JWT tokens with the Auth Service
- Implements load balancing and health checking
- Provides rate limiting and circuit breaker protection
- Transforms requests and responses as needed
- Monitors all service communications
- Handles service failures gracefully

## 🗄️ Database per Service Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    API Gateway Architecture                     │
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
- ✅ **Service Independence**: Each service has its own database
- ✅ **Fault Isolation**: Database failures don't affect other services
- ✅ **Independent Scaling**: Scale services and databases separately
- ✅ **Service Communication**: HTTP routing to services with separate databases
- ✅ **Load Balancing**: Distribute load across service instances

## 🚀 Step-by-Step Instructions

### Step 1: Set Up Dependencies

Add the required dependencies to your `go.mod`:

```bash
# Add HTTP client for service communication
go get github.com/go-resty/resty/v2

# Add circuit breaker
go get github.com/sony/gobreaker

# Add rate limiting
go get golang.org/x/time/rate

# Add metrics and monitoring
go get github.com/prometheus/client_golang

# Add structured logging
go get github.com/sirupsen/logrus

# Add configuration management
go get github.com/spf13/viper
```

### Step 2: Create Gateway Models

Create `internal/shared/models/gateway.go`:

```go
package models

import (
    "time"
)

// ServiceConfig represents configuration for a backend service
type ServiceConfig struct {
    Name        string   `json:"name"`
    BaseURL     string   `json:"base_url"`
    HealthURL   string   `json:"health_url"`
    Instances   []string `json:"instances"`
    Timeout     int      `json:"timeout"`
    Retries     int      `json:"retries"`
    CircuitBreaker CircuitBreakerConfig `json:"circuit_breaker"`
}

// CircuitBreakerConfig represents circuit breaker configuration
type CircuitBreakerConfig struct {
    MaxRequests uint32        `json:"max_requests"`
    Interval    time.Duration `json:"interval"`
    Timeout     time.Duration `json:"timeout"`
}

// ServiceInstance represents a service instance
type ServiceInstance struct {
    URL     string    `json:"url"`
    Healthy bool      `json:"healthy"`
    Load    int       `json:"load"`
    LastCheck time.Time `json:"last_check"`
}

// RouteConfig represents routing configuration
type RouteConfig struct {
    Path        string   `json:"path"`
    Methods     []string `json:"methods"`
    Service     string   `json:"service"`
    AuthRequired bool    `json:"auth_required"`
    RateLimit   int      `json:"rate_limit"`
}

// GatewayRequest represents a request through the gateway
type GatewayRequest struct {
    ID          string            `json:"id"`
    Method      string            `json:"method"`
    Path        string            `json:"path"`
    Headers     map[string]string `json:"headers"`
    Body        []byte            `json:"body"`
    ClientIP    string            `json:"client_ip"`
    UserID      int               `json:"user_id,omitempty"`
    Timestamp   time.Time         `json:"timestamp"`
}

// GatewayResponse represents a response from the gateway
type GatewayResponse struct {
    StatusCode int               `json:"status_code"`
    Headers    map[string]string `json:"headers"`
    Body       []byte            `json:"body"`
    Duration   time.Duration     `json:"duration"`
}

// HealthCheck represents service health status
type HealthCheck struct {
    Service   string    `json:"service"`
    Healthy   bool      `json:"healthy"`
    Instances []ServiceInstance `json:"instances"`
    LastCheck time.Time `json:"last_check"`
}

// Metrics represents gateway metrics
type Metrics struct {
    TotalRequests    int64         `json:"total_requests"`
    SuccessfulRequests int64       `json:"successful_requests"`
    FailedRequests   int64         `json:"failed_requests"`
    AverageLatency   time.Duration `json:"average_latency"`
    ActiveConnections int         `json:"active_connections"`
}
```

### Step 3: Create Service Registry

Create `internal/gateway/registry/service_registry.go`:

```go
package registry

import (
    "fmt"
    "sync"
    "time"

    "microservice-lms-learning/internal/shared/models"
)

// ServiceRegistry manages service discovery and health checking
type ServiceRegistry struct {
    services map[string]*models.ServiceConfig
    instances map[string][]*models.ServiceInstance
    mutex    sync.RWMutex
    healthChecker *HealthChecker
}

// NewServiceRegistry creates a new service registry
func NewServiceRegistry() *ServiceRegistry {
    registry := &ServiceRegistry{
        services:  make(map[string]*models.ServiceConfig),
        instances: make(map[string][]*models.ServiceInstance),
        healthChecker: NewHealthChecker(),
    }
    
    // Start health checking
    go registry.startHealthChecking()
    
    return registry
}

// RegisterService registers a new service
func (sr *ServiceRegistry) RegisterService(config *models.ServiceConfig) {
    sr.mutex.Lock()
    defer sr.mutex.Unlock()
    
    sr.services[config.Name] = config
    
    // Initialize service instances
    var instances []*models.ServiceInstance
    for _, url := range config.Instances {
        instances = append(instances, &models.ServiceInstance{
            URL:     url,
            Healthy: true,
            Load:    0,
            LastCheck: time.Now(),
        })
    }
    sr.instances[config.Name] = instances
}

// GetService returns service configuration
func (sr *ServiceRegistry) GetService(name string) (*models.ServiceConfig, error) {
    sr.mutex.RLock()
    defer sr.mutex.RUnlock()
    
    service, exists := sr.services[name]
    if !exists {
        return nil, fmt.Errorf("service %s not found", name)
    }
    
    return service, nil
}

// GetHealthyInstances returns healthy instances for a service
func (sr *ServiceRegistry) GetHealthyInstances(serviceName string) ([]*models.ServiceInstance, error) {
    sr.mutex.RLock()
    defer sr.mutex.RUnlock()
    
    instances, exists := sr.instances[serviceName]
    if !exists {
        return nil, fmt.Errorf("service %s not found", serviceName)
    }
    
    var healthy []*models.ServiceInstance
    for _, instance := range instances {
        if instance.Healthy {
            healthy = append(healthy, instance)
        }
    }
    
    if len(healthy) == 0 {
        return nil, fmt.Errorf("no healthy instances for service %s", serviceName)
    }
    
    return healthy, nil
}

// UpdateInstanceHealth updates the health status of a service instance
func (sr *ServiceRegistry) UpdateInstanceHealth(serviceName, instanceURL string, healthy bool) {
    sr.mutex.Lock()
    defer sr.mutex.Unlock()
    
    instances, exists := sr.instances[serviceName]
    if !exists {
        return
    }
    
    for _, instance := range instances {
        if instance.URL == instanceURL {
            instance.Healthy = healthy
            instance.LastCheck = time.Now()
            break
        }
    }
}

// startHealthChecking starts the health checking routine
func (sr *ServiceRegistry) startHealthChecking() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        sr.checkAllServices()
    }
}

// checkAllServices checks health of all services
func (sr *ServiceRegistry) checkAllServices() {
    sr.mutex.RLock()
    services := make(map[string]*models.ServiceConfig)
    for name, config := range sr.services {
        services[name] = config
    }
    sr.mutex.RUnlock()
    
    for name, config := range services {
        go sr.checkServiceHealth(name, config)
    }
}

// checkServiceHealth checks health of a specific service
func (sr *ServiceRegistry) checkServiceHealth(serviceName string, config *models.ServiceConfig) {
    instances, err := sr.GetHealthyInstances(serviceName)
    if err != nil {
        return
    }
    
    for _, instance := range instances {
        go func(inst *models.ServiceInstance) {
            healthy := sr.healthChecker.CheckHealth(inst.URL + config.HealthURL)
            sr.UpdateInstanceHealth(serviceName, inst.URL, healthy)
        }(instance)
    }
}
```

### Step 4: Create Health Checker

Create `internal/gateway/registry/health_checker.go`:

```go
package registry

import (
    "net/http"
    "time"
)

// HealthChecker handles service health checking
type HealthChecker struct {
    client *http.Client
}

// NewHealthChecker creates a new health checker
func NewHealthChecker() *HealthChecker {
    return &HealthChecker{
        client: &http.Client{
            Timeout: 5 * time.Second,
        },
    }
}

// CheckHealth checks if a service is healthy
func (hc *HealthChecker) CheckHealth(url string) bool {
    resp, err := hc.client.Get(url)
    if err != nil {
        return false
    }
    defer resp.Body.Close()
    
    return resp.StatusCode == http.StatusOK
}
```

### Step 5: Create Load Balancer

Create `internal/gateway/balancer/load_balancer.go`:

```go
package balancer

import (
    "math/rand"
    "sync"

    "microservice-lms-learning/internal/shared/models"
)

// LoadBalancer interface for different balancing strategies
type LoadBalancer interface {
    SelectInstance(instances []*models.ServiceInstance) *models.ServiceInstance
}

// RoundRobinBalancer implements round-robin load balancing
type RoundRobinBalancer struct {
    current int
    mutex   sync.Mutex
}

// NewRoundRobinBalancer creates a new round-robin balancer
func NewRoundRobinBalancer() *RoundRobinBalancer {
    return &RoundRobinBalancer{}
}

// SelectInstance selects the next instance using round-robin
func (rr *RoundRobinBalancer) SelectInstance(instances []*models.ServiceInstance) *models.ServiceInstance {
    if len(instances) == 0 {
        return nil
    }
    
    rr.mutex.Lock()
    defer rr.mutex.Unlock()
    
    instance := instances[rr.current]
    rr.current = (rr.current + 1) % len(instances)
    
    return instance
}

// RandomBalancer implements random load balancing
type RandomBalancer struct{}

// NewRandomBalancer creates a new random balancer
func NewRandomBalancer() *RandomBalancer {
    return &RandomBalancer{}
}

// SelectInstance selects a random instance
func (rb *RandomBalancer) SelectInstance(instances []*models.ServiceInstance) *models.ServiceInstance {
    if len(instances) == 0 {
        return nil
    }
    
    return instances[rand.Intn(len(instances))]
}

// LeastConnectionsBalancer implements least connections balancing
type LeastConnectionsBalancer struct{}

// NewLeastConnectionsBalancer creates a new least connections balancer
func NewLeastConnectionsBalancer() *LeastConnectionsBalancer {
    return &LeastConnectionsBalancer{}
}

// SelectInstance selects the instance with least connections
func (lc *LeastConnectionsBalancer) SelectInstance(instances []*models.ServiceInstance) *models.ServiceInstance {
    if len(instances) == 0 {
        return nil
    }
    
    var best *models.ServiceInstance
    minLoad := int(^uint(0) >> 1) // Max int
    
    for _, instance := range instances {
        if instance.Load < minLoad {
            minLoad = instance.Load
            best = instance
        }
    }
    
    return best
}
```

### Step 6: Create Circuit Breaker

Create `internal/gateway/circuit/circuit_breaker.go`:

```go
package circuit

import (
    "errors"
    "sync"
    "time"

    "github.com/sony/gobreaker"
)

// CircuitBreakerManager manages circuit breakers for services
type CircuitBreakerManager struct {
    breakers map[string]*gobreaker.CircuitBreaker
    mutex    sync.RWMutex
}

// NewCircuitBreakerManager creates a new circuit breaker manager
func NewCircuitBreakerManager() *CircuitBreakerManager {
    return &CircuitBreakerManager{
        breakers: make(map[string]*gobreaker.CircuitBreaker),
    }
}

// GetBreaker gets or creates a circuit breaker for a service
func (cbm *CircuitBreakerManager) GetBreaker(serviceName string) *gobreaker.CircuitBreaker {
    cbm.mutex.RLock()
    breaker, exists := cbm.breakers[serviceName]
    cbm.mutex.RUnlock()
    
    if exists {
        return breaker
    }
    
    cbm.mutex.Lock()
    defer cbm.mutex.Unlock()
    
    // Double-check after acquiring write lock
    if breaker, exists := cbm.breakers[serviceName]; exists {
        return breaker
    }
    
    // Create new circuit breaker
    breaker = gobreaker.NewCircuitBreaker(gobreaker.Settings{
        Name:        serviceName,
        MaxRequests: 3,
        Interval:    10 * time.Second,
        Timeout:     30 * time.Second,
        ReadyToTrip: func(counts gobreaker.Counts) bool {
            return counts.ConsecutiveFailures >= 3
        },
        OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
            // Log state changes
        },
    })
    
    cbm.breakers[serviceName] = breaker
    return breaker
}

// Execute executes a function with circuit breaker protection
func (cbm *CircuitBreakerManager) Execute(serviceName string, fn func() (interface{}, error)) (interface{}, error) {
    breaker := cbm.GetBreaker(serviceName)
    
    result, err := breaker.Execute(func() (interface{}, error) {
        return fn()
    })
    
    if err != nil {
        if errors.Is(err, gobreaker.ErrOpenState) {
            return nil, errors.New("circuit breaker is open")
        }
        if errors.Is(err, gobreaker.ErrTooManyRequests) {
            return nil, errors.New("too many requests")
        }
    }
    
    return result, err
}
```

### Step 7: Create Rate Limiter

Create `internal/gateway/ratelimit/rate_limiter.go`:

```go
package ratelimit

import (
    "context"
    "sync"
    "time"

    "golang.org/x/time/rate"
)

// RateLimiter manages rate limiting for clients
type RateLimiter struct {
    limiters map[string]*rate.Limiter
    mutex    sync.RWMutex
    rate     rate.Limit
    burst    int
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerSecond float64, burst int) *RateLimiter {
    return &RateLimiter{
        limiters: make(map[string]*rate.Limiter),
        rate:     rate.Limit(requestsPerSecond),
        burst:    burst,
    }
}

// Allow checks if a request is allowed for a client
func (rl *RateLimiter) Allow(clientIP string) bool {
    limiter := rl.getLimiter(clientIP)
    return limiter.Allow()
}

// AllowN checks if N requests are allowed for a client
func (rl *RateLimiter) AllowN(clientIP string, n int) bool {
    limiter := rl.getLimiter(clientIP)
    return limiter.AllowN(time.Now(), n)
}

// Wait waits for rate limit allowance
func (rl *RateLimiter) Wait(ctx context.Context, clientIP string) error {
    limiter := rl.getLimiter(clientIP)
    return limiter.Wait(ctx)
}

// getLimiter gets or creates a limiter for a client
func (rl *RateLimiter) getLimiter(clientIP string) *rate.Limiter {
    rl.mutex.RLock()
    limiter, exists := rl.limiters[clientIP]
    rl.mutex.RUnlock()
    
    if exists {
        return limiter
    }
    
    rl.mutex.Lock()
    defer rl.mutex.Unlock()
    
    // Double-check after acquiring write lock
    if limiter, exists := rl.limiters[clientIP]; exists {
        return limiter
    }
    
    // Create new limiter
    limiter = rate.NewLimiter(rl.rate, rl.burst)
    rl.limiters[clientIP] = limiter
    
    return limiter
}
```

### Step 8: Create Auth Client

Create `internal/gateway/client/auth_client.go`:

```go
package client

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "microservice-lms-learning/internal/shared/models"
)

// AuthClient handles communication with Auth Service
type AuthClient struct {
    baseURL string
    client  *http.Client
}

// NewAuthClient creates a new auth client
func NewAuthClient(baseURL string) *AuthClient {
    return &AuthClient{
        baseURL: baseURL,
        client: &http.Client{
            Timeout: 10 * time.Second,
        },
    }
}

// ValidateToken validates a JWT token
func (ac *AuthClient) ValidateToken(token string) (*models.JWTClaims, error) {
    url := ac.baseURL + "/auth/validate"
    
    req := models.ValidateRequest{
        Token: token,
    }
    
    jsonData, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }
    
    resp, err := ac.client.Post(url, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, fmt.Errorf("failed to validate token: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("token validation failed with status %d", resp.StatusCode)
    }
    
    var response models.ValidateResponse
    if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
        return nil, fmt.Errorf("failed to decode response: %w", err)
    }
    
    if !response.Valid {
        return nil, fmt.Errorf("invalid token: %s", response.Error)
    }
    
    return response.Claims, nil
}
```

### Step 9: Create Gateway Service

Create `internal/gateway/service/gateway_service.go`:

```go
package service

import (
    "bytes"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"

    "microservice-lms-learning/internal/gateway/balancer"
    "microservice-lms-learning/internal/gateway/circuit"
    "microservice-lms-learning/internal/gateway/client"
    "microservice-lms-learning/internal/gateway/registry"
    "microservice-lms-learning/internal/shared/models"
)

// GatewayService handles request processing and routing
type GatewayService struct {
    serviceRegistry *registry.ServiceRegistry
    loadBalancer    balancer.LoadBalancer
    circuitBreaker  *circuit.CircuitBreakerManager
    authClient      *client.AuthClient
}

// NewGatewayService creates a new gateway service
func NewGatewayService(
    serviceRegistry *registry.ServiceRegistry,
    loadBalancer balancer.LoadBalancer,
    circuitBreaker *circuit.CircuitBreakerManager,
    authClient *client.AuthClient,
) *GatewayService {
    return &GatewayService{
        serviceRegistry: serviceRegistry,
        loadBalancer:    loadBalancer,
        circuitBreaker:  circuitBreaker,
        authClient:      authClient,
    }
}

// ProcessRequest processes an incoming request
func (gs *GatewayService) ProcessRequest(w http.ResponseWriter, r *http.Request) {
    start := time.Now()
    
    // Extract service name from path
    serviceName := gs.extractServiceName(r.URL.Path)
    if serviceName == "" {
        http.Error(w, "Invalid service path", http.StatusNotFound)
        return
    }
    
    // Check if authentication is required
    if gs.requiresAuth(serviceName, r.URL.Path) {
        claims, err := gs.authenticateRequest(r)
        if err != nil {
            http.Error(w, "Authentication failed", http.StatusUnauthorized)
            return
        }
        
        // Add user context to request
        r.Header.Set("X-User-ID", fmt.Sprintf("%d", claims.UserID))
        r.Header.Set("X-User-Role", string(claims.Role))
    }
    
    // Forward request to service
    response, err := gs.forwardRequest(r, serviceName)
    if err != nil {
        http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
        return
    }
    
    // Copy response headers
    for key, values := range response.Header {
        for _, value := range values {
            w.Header().Add(key, value)
        }
    }
    
    // Add gateway headers
    w.Header().Set("X-Gateway-Version", "1.0.0")
    w.Header().Set("X-Response-Time", time.Since(start).String())
    
    // Copy response body
    w.WriteHeader(response.StatusCode)
    io.Copy(w, response.Body)
    response.Body.Close()
}

// extractServiceName extracts service name from path
func (gs *GatewayService) extractServiceName(path string) string {
    parts := strings.Split(strings.Trim(path, "/"), "/")
    if len(parts) == 0 {
        return ""
    }
    
    switch parts[0] {
    case "auth":
        return "auth-service"
    case "users":
        return "user-service"
    case "courses":
        return "course-service"
    case "enrollments":
        return "enrollment-service"
    case "content":
        return "content-service"
    default:
        return ""
    }
}

// requiresAuth checks if a service requires authentication
func (gs *GatewayService) requiresAuth(serviceName, path string) bool {
    // Auth service endpoints don't require authentication
    if serviceName == "auth-service" {
        return false
    }
    
    // Public endpoints don't require authentication
    publicPaths := []string{"/health", "/metrics", "/status"}
    for _, publicPath := range publicPaths {
        if strings.HasPrefix(path, publicPath) {
            return false
        }
    }
    
    return true
}

// authenticateRequest authenticates a request
func (gs *GatewayService) authenticateRequest(r *http.Request) (*models.JWTClaims, error) {
    // Extract token from Authorization header
    authHeader := r.Header.Get("Authorization")
    if authHeader == "" {
        return nil, fmt.Errorf("authorization header missing")
    }
    
    if !strings.HasPrefix(authHeader, "Bearer ") {
        return nil, fmt.Errorf("invalid authorization format")
    }
    
    token := strings.TrimPrefix(authHeader, "Bearer ")
    
    // Validate token with Auth Service
    claims, err := gs.authClient.ValidateToken(token)
    if err != nil {
        return nil, fmt.Errorf("token validation failed: %w", err)
    }
    
    return claims, nil
}

// forwardRequest forwards a request to the appropriate service
func (gs *GatewayService) forwardRequest(r *http.Request, serviceName string) (*http.Response, error) {
    // Get service configuration
    service, err := gs.serviceRegistry.GetService(serviceName)
    if err != nil {
        return nil, fmt.Errorf("service not found: %w", err)
    }
    
    // Get healthy instances
    instances, err := gs.serviceRegistry.GetHealthyInstances(serviceName)
    if err != nil {
        return nil, fmt.Errorf("no healthy instances: %w", err)
    }
    
    // Select instance using load balancer
    instance := gs.loadBalancer.SelectInstance(instances)
    if instance == nil {
        return nil, fmt.Errorf("no available instances")
    }
    
    // Execute request with circuit breaker
    result, err := gs.circuitBreaker.Execute(serviceName, func() (interface{}, error) {
        return gs.makeRequest(r, instance.URL)
    })
    
    if err != nil {
        return nil, err
    }
    
    return result.(*http.Response), nil
}

// makeRequest makes an HTTP request to a service
func (gs *GatewayService) makeRequest(r *http.Request, baseURL string) (*http.Response, error) {
    // Create new request
    url := baseURL + r.URL.Path
    if r.URL.RawQuery != "" {
        url += "?" + r.URL.RawQuery
    }
    
    req, err := http.NewRequest(r.Method, url, r.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }
    
    // Copy headers
    for key, values := range r.Header {
        for _, value := range values {
            req.Header.Add(key, value)
        }
    }
    
    // Add service headers
    req.Header.Set("X-Forwarded-For", r.RemoteAddr)
    req.Header.Set("X-Request-ID", gs.generateRequestID())
    
    // Make request
    client := &http.Client{
        Timeout: 30 * time.Second,
    }
    
    resp, err := client.Do(req)
    if err != nil {
        return nil, fmt.Errorf("request failed: %w", err)
    }
    
    return resp, nil
}

// generateRequestID generates a unique request ID
func (gs *GatewayService) generateRequestID() string {
    return fmt.Sprintf("req_%d", time.Now().UnixNano())
}
```

### Step 10: Create Gateway Handler

Create `internal/gateway/handler/gateway_handler.go`:

```go
package handler

import (
    "time"

    "github.com/gin-gonic/gin"
    "microservice-lms-learning/internal/gateway/service"
    "microservice-lms-learning/internal/shared/models"
)

// GatewayHandler handles HTTP requests for the gateway
type GatewayHandler struct {
    gatewayService *service.GatewayService
}

// NewGatewayHandler creates a new gateway handler
func NewGatewayHandler(gatewayService *service.GatewayService) *GatewayHandler {
    return &GatewayHandler{
        gatewayService: gatewayService,
    }
}

// HandleRequest handles all incoming requests
func (gh *GatewayHandler) HandleRequest(c *gin.Context) {
    gh.gatewayService.ProcessRequest(c)
}

// Health handles health check requests
func (gh *GatewayHandler) Health(c *gin.Context) {
    response := gin.H{
        "status":    "healthy",
        "service":   "api-gateway",
        "timestamp": time.Now(),
        "version":   "1.0.0",
    }
    
    c.JSON(200, response)
}

// Metrics handles metrics requests
func (gh *GatewayHandler) Metrics(c *gin.Context) {
    // TODO: Implement metrics collection
    response := gin.H{
        "total_requests":     0,
        "successful_requests": 0,
        "failed_requests":   0,
        "average_latency":   "0ms",
        "active_connections": 0,
    }
    
    c.JSON(200, response)
}

// Status handles status requests
func (gh *GatewayHandler) Status(c *gin.Context) {
    // TODO: Implement service status checking
    response := gin.H{
        "gateway": "healthy",
        "services": gin.H{
            "auth-service":      "healthy",
            "user-service":       "healthy",
            "course-service":     "healthy",
            "enrollment-service": "healthy",
            "content-service":    "healthy",
        },
    }
    
    c.JSON(200, response)
}
```

### Step 11: Create Gateway Main

Create `cmd/gateway/main.go`:

```go
package main

import (
    "log"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "microservice-lms-learning/internal/gateway/balancer"
    "microservice-lms-learning/internal/gateway/circuit"
    "microservice-lms-learning/internal/gateway/client"
    "microservice-lms-learning/internal/gateway/handler"
    "microservice-lms-learning/internal/gateway/registry"
    "microservice-lms-learning/internal/gateway/service"
    "microservice-lms-learning/internal/shared/config"
    "microservice-lms-learning/internal/shared/models"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Load configuration
    cfg := config.Load()
    
    // Initialize service registry
    serviceRegistry := registry.NewServiceRegistry()
    
    // Register services
    services := []*models.ServiceConfig{
        {
            Name:      "auth-service",
            BaseURL:   cfg.Services.AuthServiceURL,
            HealthURL: "/health",
            Instances: []string{cfg.Services.AuthServiceURL},
            Timeout:   30,
            Retries:   3,
        },
        {
            Name:      "user-service",
            BaseURL:   cfg.Services.UserServiceURL,
            HealthURL: "/health",
            Instances: []string{cfg.Services.UserServiceURL},
            Timeout:   30,
            Retries:   3,
        },
        {
            Name:      "course-service",
            BaseURL:   cfg.Services.CourseServiceURL,
            HealthURL: "/health",
            Instances: []string{cfg.Services.CourseServiceURL},
            Timeout:   30,
            Retries:   3,
        },
        {
            Name:      "enrollment-service",
            BaseURL:   cfg.Services.EnrollmentServiceURL,
            HealthURL: "/health",
            Instances: []string{cfg.Services.EnrollmentServiceURL},
            Timeout:   30,
            Retries:   3,
        },
        {
            Name:      "content-service",
            BaseURL:   cfg.Services.ContentServiceURL,
            HealthURL: "/health",
            Instances: []string{cfg.Services.ContentServiceURL},
            Timeout:   30,
            Retries:   3,
        },
    }
    
    for _, service := range services {
        serviceRegistry.RegisterService(service)
    }
    
    // Initialize load balancer
    loadBalancer := balancer.NewRoundRobinBalancer()
    
    // Initialize circuit breaker
    circuitBreaker := circuit.NewCircuitBreakerManager()
    
    // Initialize auth client
    authClient := client.NewAuthClient(cfg.Services.AuthServiceURL)
    
    // Initialize gateway service
    gatewayService := service.NewGatewayService(
        serviceRegistry,
        loadBalancer,
        circuitBreaker,
        authClient,
    )
    
    // Initialize handler
    gatewayHandler := handler.NewGatewayHandler(gatewayService)
    
    // Set Gin mode
    gin.SetMode(cfg.GinMode)
    
    // Create Gin router
    router := gin.Default()
    
    // Add middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    router.Use(rateLimitMiddleware())
    
    // Health and monitoring endpoints
    router.GET("/health", gatewayHandler.Health)
    router.GET("/metrics", gatewayHandler.Metrics)
    router.GET("/status", gatewayHandler.Status)
    
    // API routes with authentication
    api := router.Group("/api/v1")
    {
        // Auth routes (no auth required)
        auth := api.Group("/auth")
        {
            auth.POST("/register", gatewayHandler.HandleRequest)
            auth.POST("/login", gatewayHandler.HandleRequest)
            auth.POST("/refresh", gatewayHandler.HandleRequest)
            auth.POST("/logout", gatewayHandler.HandleRequest)
            auth.POST("/validate", gatewayHandler.HandleRequest)
        }
        
        // Protected routes (auth required)
        protected := api.Group("/")
        protected.Use(authMiddleware(gatewayService))
        {
            // User routes
            users := protected.Group("/users")
            {
                users.GET("", gatewayHandler.HandleRequest)
                users.POST("", gatewayHandler.HandleRequest)
                users.GET("/:id", gatewayHandler.HandleRequest)
                users.PUT("/:id", gatewayHandler.HandleRequest)
                users.DELETE("/:id", gatewayHandler.HandleRequest)
            }
            
            // Course routes
            courses := protected.Group("/courses")
            {
                courses.GET("", gatewayHandler.HandleRequest)
                courses.POST("", gatewayHandler.HandleRequest)
                courses.GET("/:id", gatewayHandler.HandleRequest)
                courses.PUT("/:id", gatewayHandler.HandleRequest)
                courses.DELETE("/:id", gatewayHandler.HandleRequest)
                courses.POST("/:id/publish", gatewayHandler.HandleRequest)
            }
            
            // Enrollment routes
            enrollments := protected.Group("/enrollments")
            {
                enrollments.GET("", gatewayHandler.HandleRequest)
                enrollments.POST("", gatewayHandler.HandleRequest)
                enrollments.GET("/:id", gatewayHandler.HandleRequest)
                enrollments.DELETE("/:id", gatewayHandler.HandleRequest)
            }
            
            // Content routes
            content := protected.Group("/content")
            {
                content.GET("", gatewayHandler.HandleRequest)
                content.POST("", gatewayHandler.HandleRequest)
                content.GET("/:id", gatewayHandler.HandleRequest)
                content.PUT("/:id", gatewayHandler.HandleRequest)
                content.DELETE("/:id", gatewayHandler.HandleRequest)
            }
        }
    }
    
    // Start server
    port := ":" + cfg.Server.Port
    log.Printf("🚀 Starting API Gateway on port %s", port)
    log.Printf("📊 Health check: http://localhost%s/health", port)
    log.Printf("📈 Metrics: http://localhost%s/metrics", port)
    log.Printf("🔍 Status: http://localhost%s/status", port)
    log.Printf("🌐 Gateway: http://localhost%s/api/v1", port)
    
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

// Rate limiting middleware
func rateLimitMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Simple rate limiting - in production, use Redis or similar
        // For now, just pass through
        c.Next()
    }
}

// Authentication middleware
func authMiddleware(gatewayService *service.GatewayService) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Skip auth for public endpoints
        if isPublicEndpoint(c.Request.URL.Path) {
            c.Next()
            return
        }
        
        // Extract token from Authorization header
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(401, gin.H{"error": "Authorization header required"})
            c.Abort()
            return
        }
        
        // Validate token with auth service
        if !gatewayService.ValidateToken(authHeader) {
            c.JSON(401, gin.H{"error": "Invalid or expired token"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}

// Check if endpoint is public
func isPublicEndpoint(path string) bool {
    publicPaths := []string{
        "/api/v1/auth/register",
        "/api/v1/auth/login",
        "/health",
        "/metrics",
        "/status",
    }
    
    for _, publicPath := range publicPaths {
        if path == publicPath {
            return true
        }
    }
    
    return false
}
```

### Step 12: Update Configuration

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
    AuthServiceURL      string
    UserServiceURL      string
    CourseServiceURL    string
    EnrollmentServiceURL string
    ContentServiceURL   string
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
            Port: getEnv("GATEWAY_PORT", "8080"),
            Host: getEnv("GATEWAY_HOST", "localhost"),
        },
        JWT: JWTConfig{
            Secret: getEnv("JWT_SECRET", "your-super-secret-jwt-key-here"),
            Expiry: getEnv("JWT_EXPIRY", "1h"),
        },
        Services: ServicesConfig{
            AuthServiceURL:      getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
            UserServiceURL:      getEnv("USER_SERVICE_URL", "http://localhost:8082"),
            CourseServiceURL:    getEnv("COURSE_SERVICE_URL", "http://localhost:8083"),
            EnrollmentServiceURL: getEnv("ENROLLMENT_SERVICE_URL", "http://localhost:8084"),
            ContentServiceURL:   getEnv("CONTENT_SERVICE_URL", "http://localhost:8085"),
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

### Step 13: Update Environment File

Update `.env`:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=lms_db

# Service Ports
GATEWAY_PORT=8080
AUTH_PORT=8081
USER_PORT=8082
COURSE_PORT=8083
ENROLLMENT_PORT=8084
CONTENT_PORT=8085

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-here
JWT_EXPIRY=1h

# Service URLs
AUTH_SERVICE_URL=http://localhost:8081
USER_SERVICE_URL=http://localhost:8082
COURSE_SERVICE_URL=http://localhost:8083
ENROLLMENT_SERVICE_URL=http://localhost:8084
CONTENT_SERVICE_URL=http://localhost:8085

# Environment
GIN_MODE=debug
```

### Step 14: Test Your API Gateway

```bash
# Start all services (in separate terminals)
go run cmd/auth/main.go
go run cmd/user/main.go
go run cmd/course/main.go
go run cmd/enrollment/main.go
go run cmd/content/main.go
go run cmd/gateway/main.go

# Test gateway endpoints
curl http://localhost:8080/health
curl http://localhost:8080/metrics
curl http://localhost:8080/status

# Test service routing
curl http://localhost:8080/users
curl http://localhost:8080/courses
curl http://localhost:8080/enrollments
curl http://localhost:8080/content

# Test authentication
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'

# Test authenticated request
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" http://localhost:8080/users
```

## 🎯 Learning Objectives Check

After completing this exercise, you should understand:

- [ ] How API Gateways orchestrate microservices
- [ ] How to implement request routing and load balancing
- [ ] How to integrate authentication middleware
- [ ] How to implement circuit breaker patterns
- [ ] How to handle service discovery and health checking
- [ ] How to implement rate limiting and monitoring
- [ ] How to structure gateway services

## 🚀 Next Steps

1. **Add Monitoring** - Implement comprehensive metrics collection
2. **Add Caching** - Implement response caching for better performance
3. **Add Logging** - Implement structured logging and request tracing
4. **Add Security** - Implement additional security measures
5. **Add Testing** - Write comprehensive tests for the gateway

## 🤔 Questions to Answer

1. Why do we need an API Gateway in microservices?
2. How does load balancing improve performance?
3. What are the benefits of circuit breaker patterns?
4. How do we handle service failures gracefully?
5. What monitoring strategies should we implement?

## 🎉 Congratulations

You've built a complete API Gateway that orchestrates all your microservices! This is the central nervous system of your microservices architecture.

**What you've learned:**

- API Gateway patterns and architecture
- Request routing and load balancing
- Authentication middleware integration
- Circuit breaker and rate limiting
- Service discovery and health checking
- Monitoring and observability
- Service orchestration

**Next lesson**: We'll build the Course Service to handle business logic!

Keep practicing and don't hesitate to ask questions! 🚀
