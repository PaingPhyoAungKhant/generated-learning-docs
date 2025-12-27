# 📚 Lesson 4: API Gateway & Service Orchestration

## 🎯 Learning Objectives

By the end of this lesson, you will:

- Understand **API Gateway patterns** and their role in microservices
- Learn **request routing** and **load balancing** strategies
- Implement **authentication middleware** for service protection
- Understand **service discovery** and **health checking**
- Learn **rate limiting** and **circuit breaker** patterns
- Master **request/response transformation** and **aggregation**
- Understand **monitoring** and **observability** in gateways

## 🌐 API Gateway Deep Dive

### What is an API Gateway?

An **API Gateway** is a single entry point for all client requests in a microservices architecture. It acts as a reverse proxy, routing requests to appropriate backend services.

**Key Responsibilities:**

- ✅ **Request Routing** - Route requests to correct services
- ✅ **Authentication** - Validate JWT tokens and authorize requests
- ✅ **Load Balancing** - Distribute traffic across service instances
- ✅ **Rate Limiting** - Prevent abuse and ensure fair usage
- ✅ **Circuit Breaking** - Handle service failures gracefully
- ✅ **Request/Response Transformation** - Modify data as needed
- ✅ **Monitoring** - Track requests, errors, and performance
- ✅ **Caching** - Cache responses for better performance

## 🏗️ API Gateway Architecture

### Gateway Patterns

```
┌─────────────────────────────────────────────────────────────────┐
│                    Client Applications                          │
│                    (Web, Mobile, API)                          │
└─────────────────────┬───────────────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────────┐
│                    API Gateway                                  │
│              (Single Entry Point)                               │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  Request Processing Pipeline                             │   │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐      │   │
│  │  │Routing  │ │Auth     │ │Rate     │ │Circuit   │      │   │
│  │  │         │ │Check    │ │Limit    │ │Breaker   │      │   │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘      │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Auth      │ │    User     │ │   Course    │
│  Service    │ │  Service    │ │  Service    │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│Enrollment   │ │  Content    │ │   Events    │
│  Service    │ │  Service    │ │   (Redis)   │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🔄 Request Processing Pipeline

### 1. **Request Reception**

```go
func (g *Gateway) SetupRoutes() *gin.Engine {
    router := gin.Default()
    
    // Add middleware
    router.Use(g.authenticateMiddleware())
    router.Use(g.rateLimitMiddleware())
    router.Use(g.circuitBreakerMiddleware())
    router.Use(g.loggingMiddleware())
    
    // API routes
    api := router.Group("/api/v1")
    {
        // Auth routes
        auth := api.Group("/auth")
        {
            auth.POST("/register", g.routeToService("auth"))
            auth.POST("/login", g.routeToService("auth"))
            auth.POST("/refresh", g.routeToService("auth"))
            auth.POST("/logout", g.routeToService("auth"))
        }
        
        // User routes
        users := api.Group("/users")
        {
            users.GET("", g.routeToService("user"))
            users.GET("/:id", g.routeToService("user"))
            users.PUT("/:id", g.routeToService("user"))
        }
        
        // Course routes
        courses := api.Group("/courses")
        {
            courses.GET("", g.routeToService("course"))
            courses.POST("", g.routeToService("course"))
            courses.GET("/:id", g.routeToService("course"))
            courses.PUT("/:id", g.routeToService("course"))
        }
    }
    
    return router
}
```

### 2. **Authentication Middleware**

```go
func (g *Gateway) authenticateMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Skip auth for public endpoints
        if g.isPublicEndpoint(c.Request.URL.Path) {
            c.Next()
            return
        }
        
        // Extract JWT token
        token := g.extractToken(c.Request)
        if token == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization required"})
            c.Abort()
            return
        }
        
        // Validate token with Auth Service
        claims, err := g.authService.ValidateToken(token)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        // Add user context
        c.Set("user", claims)
        c.Next()
    }
}
```

### 3. **Rate Limiting**

```go
func (g *Gateway) rateLimitMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        clientIP := g.getClientIP(c.Request)
        
        // Check rate limit
        if !g.rateLimiter.Allow(clientIP) {
            c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

### 4. **Service Routing**

```go
func (g *Gateway) routeToService(serviceName string) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get service instance
        service := g.serviceRegistry.GetService(serviceName)
        if service == nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
            return
        }
        
        // Check service health
        if !service.IsHealthy() {
            c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Service unavailable"})
            return
        }
        
        // Forward request to service
        g.forwardRequest(c, service)
    }
}
```

## 🔧 Service Discovery & Health Checking

### Service Registry

```go
type ServiceRegistry struct {
    services map[string]*Service
    mutex    sync.RWMutex
}

type Service struct {
    Name     string
    URL      string
    Healthy  bool
    LastCheck time.Time
    Instances []ServiceInstance
}

type ServiceInstance struct {
    URL     string
    Healthy bool
    Load    int
}
```

### Health Check Implementation

```go
func (g *Gateway) checkServiceHealth(service *Service) {
    for _, instance := range service.Instances {
        go func(inst *ServiceInstance) {
            client := &http.Client{Timeout: 5 * time.Second}
            resp, err := client.Get(inst.URL + "/health")
            if err != nil || resp.StatusCode != 200 {
                inst.Healthy = false
            } else {
                inst.Healthy = true
            }
            if resp != nil {
                resp.Body.Close()
            }
            inst.LastCheck = time.Now()
        }(inst)
    }
}
```

## 🛡️ Circuit Breaker Pattern

### Circuit Breaker Implementation

```go
type CircuitBreaker struct {
    name        string
    maxRequests uint32
    interval    time.Duration
    timeout     time.Duration
    
    state       State
    requests    uint32
    failures    uint32
    lastFailure time.Time
}

type State int

const (
    StateClosed State = iota
    StateOpen
    StateHalfOpen
)

func (cb *CircuitBreaker) Execute(fn func() error) error {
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
```

## 📊 Request/Response Transformation

### Request Transformation

```go
func (g *Gateway) transformRequest(r *http.Request, service *Service) *http.Request {
    // Add service-specific headers
    r.Header.Set("X-Service-Name", service.Name)
    r.Header.Set("X-Request-ID", g.generateRequestID())
    
    // Transform URL path
    newPath := g.transformPath(r.URL.Path, service)
    r.URL.Path = newPath
    
    // Add authentication headers for service-to-service calls
    if service.RequiresAuth {
        r.Header.Set("Authorization", g.getServiceToken())
    }
    
    return r
}
```

### Response Transformation

```go
func (g *Gateway) forwardRequest(c *gin.Context, service *Service) {
    // Create HTTP client
    client := &http.Client{Timeout: 30 * time.Second}
    
    // Build target URL
    targetURL := service.GetHealthyInstance().URL + c.Request.URL.Path
    if c.Request.URL.RawQuery != "" {
        targetURL += "?" + c.Request.URL.RawQuery
    }
    
    // Create request
    req, err := http.NewRequest(c.Request.Method, targetURL, c.Request.Body)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
        return
    }
    
    // Copy headers
    for key, values := range c.Request.Header {
        for _, value := range values {
            req.Header.Add(key, value)
        }
    }
    
    // Add gateway headers
    req.Header.Set("X-Gateway-Version", "1.0.0")
    req.Header.Set("X-Forwarded-For", c.ClientIP())
    
    // Execute request
    resp, err := client.Do(req)
    if err != nil {
        c.JSON(http.StatusBadGateway, gin.H{"error": "Service unavailable"})
        return
    }
    defer resp.Body.Close()
    
    // Copy response headers
    for key, values := range resp.Header {
        for _, value := range values {
            c.Header(key, value)
        }
    }
    
    // Set status and copy body
    c.Status(resp.StatusCode)
    c.DataFromReader(resp.StatusCode, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Body, nil)
}
```

## 🔄 Load Balancing Strategies

### Round Robin Load Balancer

```go
type RoundRobinBalancer struct {
    services []*ServiceInstance
    current  int
    mutex    sync.Mutex
}

func (rr *RoundRobinBalancer) GetNext() *ServiceInstance {
    rr.mutex.Lock()
    defer rr.mutex.Unlock()
    
    if len(rr.services) == 0 {
        return nil
    }
    
    instance := rr.services[rr.current]
    rr.current = (rr.current + 1) % len(rr.services)
    
    return instance
}
```

### Weighted Round Robin

```go
type WeightedBalancer struct {
    services []*WeightedService
    totalWeight int
}

type WeightedService struct {
    Instance *ServiceInstance
    Weight   int
    Current  int
}

func (wb *WeightedBalancer) GetNext() *ServiceInstance {
    for _, service := range wb.services {
        service.Current += service.Weight
        if service.Current >= wb.totalWeight {
            service.Current -= wb.totalWeight
            return service.Instance
        }
    }
    return nil
}
```

## 📈 Monitoring & Observability

### Metrics Collection

```go
type GatewayMetrics struct {
    RequestCount    prometheus.Counter
    RequestDuration prometheus.Histogram
    ErrorCount      prometheus.Counter
    ActiveConnections prometheus.Gauge
}

func (g *Gateway) recordMetrics(method, path string, duration time.Duration, status int) {
    g.metrics.RequestCount.WithLabelValues(method, path).Inc()
    g.metrics.RequestDuration.WithLabelValues(method, path).Observe(duration.Seconds())
    
    if status >= 400 {
        g.metrics.ErrorCount.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
    }
}
```

### Logging Strategy

```go
func (g *Gateway) loggingMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        // Process request
        c.Next()
        
        // Log request
        duration := time.Since(start)
        g.logger.Info("Request processed",
            "method", c.Request.Method,
            "path", c.Request.URL.Path,
            "duration", duration,
            "status", c.Writer.Status(),
            "client", c.ClientIP(),
        )
    }
}
```

## 🚀 Advanced Gateway Features

### Request Aggregation

```go
func (g *Gateway) aggregateUserData(userID int) (*AggregatedUserData, error) {
    var wg sync.WaitGroup
    var userData AggregatedUserData
    var errors []error
    
    // Fetch user profile
    wg.Add(1)
    go func() {
        defer wg.Done()
        user, err := g.userService.GetUser(userID)
        if err != nil {
            errors = append(errors, err)
            return
        }
        userData.User = user
    }()
    
    // Fetch user enrollments
    wg.Add(1)
    go func() {
        defer wg.Done()
        enrollments, err := g.enrollmentService.GetUserEnrollments(userID)
        if err != nil {
            errors = append(errors, err)
            return
        }
        userData.Enrollments = enrollments
    }()
    
    wg.Wait()
    
    if len(errors) > 0 {
        return nil, fmt.Errorf("aggregation failed: %v", errors)
    }
    
    return &userData, nil
}
```

### Caching Strategy

```go
type CacheManager struct {
    cache map[string]*CacheEntry
    mutex sync.RWMutex
    ttl   time.Duration
}

type CacheEntry struct {
    Data      interface{}
    ExpiresAt time.Time
}

func (cm *CacheManager) Get(key string) (interface{}, bool) {
    cm.mutex.RLock()
    defer cm.mutex.RUnlock()
    
    entry, exists := cm.cache[key]
    if !exists || time.Now().After(entry.ExpiresAt) {
        return nil, false
    }
    
    return entry.Data, true
}
```

## 🎯 Key Learning Points

### 1. **API Gateway Patterns**

- Single entry point for all requests
- Request routing and load balancing
- Authentication and authorization
- Rate limiting and circuit breaking

### 2. **Service Communication**

- HTTP client implementation
- Service discovery patterns
- Health checking strategies
- Error handling and retries

### 3. **Performance Optimization**

- Request/response caching
- Connection pooling
- Request aggregation
- Response compression

### 4. **Monitoring & Observability**

- Metrics collection and analysis
- Request tracing and logging
- Performance monitoring
- Error tracking and alerting

## 🚀 Next Steps

1. **Build API Gateway** - Complete implementation
2. **Add Middleware** - Authentication, rate limiting, logging
3. **Implement Service Discovery** - Dynamic service registration
4. **Add Monitoring** - Metrics, logging, health checks
5. **Test Integration** - End-to-end testing with all services

## 🤔 Questions to Think About

1. **Why use an API Gateway?** - Benefits and trade-offs
2. **How to handle service failures?** - Circuit breaker patterns
3. **What about performance?** - Caching and optimization strategies
4. **How to monitor everything?** - Observability and debugging
5. **What about security?** - Authentication and authorization

## 🎯 Ready for Exercise 4?

Now you'll build the complete **API Gateway** that orchestrates all your microservices:

- **Request routing** to appropriate services
- **Authentication middleware** using your Auth Service
- **Load balancing** across service instances
- **Rate limiting** and **circuit breaking**
- **Health checking** and **service discovery**
- **Monitoring** and **logging**
- **Request/response transformation**

This is the **orchestration layer** that brings all your microservices together into a cohesive system!

Ready to start building? 🚀
