# 🏗️ Lesson 4.1: System Architecture Planning

## 📚 Learning Objectives

By the end of this lesson, you will be able to:
- Understand system architecture principles and patterns
- Plan microservice architecture for your Go LMS project
- Design scalable and maintainable system architecture
- Document architecture decisions and trade-offs
- Apply architectural patterns to solve common problems

---

## 🎯 What is System Architecture?

System architecture is the **high-level structure** of a software system, defining how components interact, how data flows, and how the system meets its requirements. It's the blueprint that guides development and ensures the system can scale, maintain, and evolve.

### Key Architecture Concepts

**Architecture vs Design**:
- **Architecture**: High-level structure, major components, and their relationships
- **Design**: Detailed implementation of individual components

**Architecture Patterns**:
- **Monolithic**: Single deployable unit
- **Microservices**: Small, independent services
- **Service-Oriented**: Loosely coupled services
- **Event-Driven**: Asynchronous communication via events

---

## 🏗️ Architecture Planning Process

### Step 1: Requirements Analysis

**Functional Requirements**:
```markdown
What the system must do:
- User authentication and authorization
- Course management and enrollment
- Content delivery and progress tracking
- Payment processing (if applicable)
- Reporting and analytics
```

**Non-Functional Requirements**:
```markdown
How the system must perform:
- Performance: < 200ms response time
- Scalability: Support 10,000 concurrent users
- Availability: 99.9% uptime
- Security: Encrypted data, secure authentication
- Maintainability: Easy to update and extend
```

### Step 2: Identify System Boundaries

**Domain-Driven Design (DDD)**:
```markdown
Identify bounded contexts:
- User Management Domain
- Course Management Domain
- Enrollment Domain
- Content Management Domain
- Payment Domain (if applicable)
- Analytics Domain
```

### Step 3: Choose Architecture Pattern

**For Go Microservice LMS - Microservices Pattern**:
```markdown
Why Microservices:
✅ Independent deployment
✅ Technology diversity
✅ Team autonomy
✅ Fault isolation
✅ Scalability

Considerations:
⚠️ Increased complexity
⚠️ Network latency
⚠️ Data consistency challenges
⚠️ Operational overhead
```

---

## 🏛️ Go Microservice LMS Architecture

### High-Level Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        WEB[Web Application]
        MOBILE[Mobile App]
        API_CLIENT[API Clients]
    end
    
    subgraph "API Gateway"
        GATEWAY[API Gateway]
        AUTH_MW[Authentication Middleware]
        RATE_LIMIT[Rate Limiting]
    end
    
    subgraph "Microservices"
        AUTH[Authentication Service]
        USER[User Management Service]
        COURSE[Course Management Service]
        ENROLL[Enrollment Service]
        CONTENT[Content Management Service]
        PAYMENT[Payment Service]
    end
    
    subgraph "Data Layer"
        AUTH_DB[(Auth Database)]
        USER_DB[(User Database)]
        COURSE_DB[(Course Database)]
        ENROLL_DB[(Enrollment Database)]
        CONTENT_DB[(Content Database)]
        REDIS[(Redis Cache)]
    end
    
    subgraph "Infrastructure"
        MESSAGE[Message Queue]
        MONITOR[Monitoring]
        LOGS[Logging]
    end
    
    WEB --> GATEWAY
    MOBILE --> GATEWAY
    API_CLIENT --> GATEWAY
    
    GATEWAY --> AUTH_MW
    AUTH_MW --> RATE_LIMIT
    RATE_LIMIT --> AUTH
    RATE_LIMIT --> USER
    RATE_LIMIT --> COURSE
    RATE_LIMIT --> ENROLL
    RATE_LIMIT --> CONTENT
    RATE_LIMIT --> PAYMENT
    
    AUTH --> AUTH_DB
    USER --> USER_DB
    COURSE --> COURSE_DB
    ENROLL --> ENROLL_DB
    CONTENT --> CONTENT_DB
    
    AUTH --> REDIS
    USER --> REDIS
    COURSE --> REDIS
    
    AUTH --> MESSAGE
    USER --> MESSAGE
    COURSE --> MESSAGE
    ENROLL --> MESSAGE
    CONTENT --> MESSAGE
    PAYMENT --> MESSAGE
    
    AUTH --> MONITOR
    USER --> MONITOR
    COURSE --> MONITOR
    ENROLL --> MONITOR
    CONTENT --> MONITOR
    PAYMENT --> MONITOR
```

### Service Responsibilities

**Authentication Service**:
```markdown
Responsibilities:
- User registration and login
- JWT token management
- Password reset
- Session management
- OAuth integration

Data:
- User credentials
- Tokens and sessions
- Authentication logs

APIs:
- POST /auth/register
- POST /auth/login
- POST /auth/refresh
- POST /auth/logout
- POST /auth/reset-password
```

**User Management Service**:
```markdown
Responsibilities:
- User profile management
- Role and permission management
- User search and filtering
- User preferences

Data:
- User profiles
- Roles and permissions
- User preferences

APIs:
- GET /users/{id}
- PUT /users/{id}
- GET /users/search
- GET /users/roles
- PUT /users/{id}/role
```

**Course Management Service**:
```markdown
Responsibilities:
- Course CRUD operations
- Course categories
- Course search and filtering
- Instructor management

Data:
- Course information
- Categories
- Instructor assignments

APIs:
- GET /courses
- POST /courses
- PUT /courses/{id}
- DELETE /courses/{id}
- GET /courses/search
- GET /courses/categories
```

**Enrollment Service**:
```markdown
Responsibilities:
- Student enrollment
- Progress tracking
- Enrollment validation
- Completion certificates

Data:
- Enrollments
- Progress records
- Certificates

APIs:
- POST /enrollments
- GET /enrollments/{userId}
- PUT /enrollments/{id}/progress
- GET /enrollments/{id}/certificate
```

**Content Management Service**:
```markdown
Responsibilities:
- Lesson management
- Content upload and storage
- Content delivery
- Media processing

Data:
- Lessons
- Content files
- Media metadata

APIs:
- GET /lessons/{courseId}
- POST /lessons
- PUT /lessons/{id}
- POST /content/upload
- GET /content/{id}
```

---

## 🔄 Communication Patterns

### Synchronous Communication

**HTTP/REST APIs**:
```go
// Example: Course Service calling User Service
type UserService struct {
    client *http.Client
    baseURL string
}

func (u *UserService) GetUser(userID string) (*User, error) {
    resp, err := u.client.Get(u.baseURL + "/users/" + userID)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var user User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, err
    }
    
    return &user, nil
}
```

**gRPC for Internal Communication**:
```go
// Example: High-performance internal service communication
service UserService {
    rpc GetUser(GetUserRequest) returns (User);
    rpc CreateUser(CreateUserRequest) returns (User);
    rpc UpdateUser(UpdateUserRequest) returns (User);
}
```

### Asynchronous Communication

**Event-Driven Architecture**:
```go
// Example: User registration event
type UserRegisteredEvent struct {
    UserID    string    `json:"user_id"`
    Email     string    `json:"email"`
    Timestamp time.Time `json:"timestamp"`
}

// Publisher (Authentication Service)
func (s *AuthService) RegisterUser(req RegisterRequest) error {
    // ... registration logic ...
    
    // Publish event
    event := UserRegisteredEvent{
        UserID:    user.ID,
        Email:     user.Email,
        Timestamp: time.Now(),
    }
    
    return s.eventPublisher.Publish("user.registered", event)
}

// Subscriber (User Service)
func (s *UserService) HandleUserRegistered(event UserRegisteredEvent) error {
    // Create user profile
    profile := UserProfile{
        UserID: event.UserID,
        Email:  event.Email,
        Status: "active",
    }
    
    return s.profileRepo.Create(profile)
}
```

---

## 🗄️ Data Architecture

### Database per Service Pattern

**Service-Specific Databases**:
```markdown
Authentication Service:
- Database: PostgreSQL
- Tables: users, sessions, tokens
- Purpose: Store authentication data

User Management Service:
- Database: PostgreSQL
- Tables: profiles, roles, permissions
- Purpose: Store user profile data

Course Management Service:
- Database: PostgreSQL
- Tables: courses, categories, instructors
- Purpose: Store course information

Enrollment Service:
- Database: PostgreSQL
- Tables: enrollments, progress, certificates
- Purpose: Store enrollment data

Content Management Service:
- Database: PostgreSQL + File Storage
- Tables: lessons, content_metadata
- Files: Videos, documents, images
- Purpose: Store content and metadata
```

### Data Consistency Strategies

**Eventual Consistency**:
```go
// Example: Course enrollment with eventual consistency
func (s *EnrollmentService) EnrollUser(userID, courseID string) error {
    // 1. Create enrollment record
    enrollment := Enrollment{
        UserID:   userID,
        CourseID: courseID,
        Status:   "enrolled",
        Date:     time.Now(),
    }
    
    if err := s.enrollmentRepo.Create(enrollment); err != nil {
        return err
    }
    
    // 2. Publish enrollment event
    event := UserEnrolledEvent{
        UserID:   userID,
        CourseID: courseID,
        Timestamp: time.Now(),
    }
    
    // 3. Other services will eventually update their data
    return s.eventPublisher.Publish("user.enrolled", event)
}
```

**Saga Pattern for Distributed Transactions**:
```go
// Example: Course purchase saga
type CoursePurchaseSaga struct {
    steps []SagaStep
}

type SagaStep struct {
    Name     string
    Execute  func() error
    Compensate func() error
}

func (s *CoursePurchaseSaga) Execute() error {
    for _, step := range s.steps {
        if err := step.Execute(); err != nil {
            // Compensate previous steps
            s.compensate(step)
            return err
        }
    }
    return nil
}
```

---

## 🔒 Security Architecture

### Authentication and Authorization

**JWT Token Flow**:
```go
// Authentication Service
func (s *AuthService) Login(req LoginRequest) (*LoginResponse, error) {
    // Validate credentials
    user, err := s.validateCredentials(req.Email, req.Password)
    if err != nil {
        return nil, err
    }
    
    // Generate JWT token
    token, err := s.jwtService.GenerateToken(user.ID, user.Role)
    if err != nil {
        return nil, err
    }
    
    // Store session
    session := Session{
        UserID:    user.ID,
        Token:     token,
        ExpiresAt: time.Now().Add(24 * time.Hour),
    }
    
    if err := s.sessionRepo.Create(session); err != nil {
        return nil, err
    }
    
    return &LoginResponse{
        Token: token,
        User:  user,
    }, nil
}
```

**API Gateway Authentication Middleware**:
```go
func AuthMiddleware(jwtService *JWTService) gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(401, gin.H{"error": "Authorization header required"})
            c.Abort()
            return
        }
        
        // Remove "Bearer " prefix
        token = strings.TrimPrefix(token, "Bearer ")
        
        // Validate token
        claims, err := jwtService.ValidateToken(token)
        if err != nil {
            c.JSON(401, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        // Add user info to context
        c.Set("user_id", claims.UserID)
        c.Set("user_role", claims.Role)
        
        c.Next()
    }
}
```

### Data Security

**Encryption at Rest**:
```go
// Database encryption
type EncryptedUser struct {
    ID       string `json:"id"`
    Email    string `json:"email"`    // Encrypted
    Password string `json:"password"` // Hashed
}

func (s *UserService) CreateUser(user CreateUserRequest) error {
    // Encrypt sensitive data
    encryptedEmail, err := s.encryptionService.Encrypt(user.Email)
    if err != nil {
        return err
    }
    
    // Hash password
    hashedPassword, err := s.passwordService.Hash(user.Password)
    if err != nil {
        return err
    }
    
    encryptedUser := EncryptedUser{
        ID:       generateID(),
        Email:    encryptedEmail,
        Password: hashedPassword,
    }
    
    return s.userRepo.Create(encryptedUser)
}
```

**Encryption in Transit**:
```go
// HTTPS/TLS configuration
func setupTLS() *tls.Config {
    return &tls.Config{
        MinVersion:         tls.VersionTLS12,
        InsecureSkipVerify: false,
        CipherSuites: []uint16{
            tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
            tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
        },
    }
}
```

---

## 📊 Monitoring and Observability

### Logging Strategy

**Structured Logging**:
```go
import "github.com/sirupsen/logrus"

type Logger struct {
    *logrus.Logger
}

func (l *Logger) LogRequest(method, path string, statusCode int, duration time.Duration) {
    l.WithFields(logrus.Fields{
        "method":      method,
        "path":        path,
        "status_code": statusCode,
        "duration_ms": duration.Milliseconds(),
        "service":     "course-service",
    }).Info("HTTP request completed")
}

func (l *Logger) LogError(err error, context map[string]interface{}) {
    l.WithFields(logrus.Fields{
        "error":   err.Error(),
        "service": "course-service",
    }).WithFields(context).Error("Service error occurred")
}
```

### Metrics Collection

**Prometheus Metrics**:
```go
import "github.com/prometheus/client_golang/prometheus"

var (
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "endpoint", "status"},
    )
    
    httpRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "HTTP request duration in seconds",
        },
        []string{"method", "endpoint"},
    )
)

func init() {
    prometheus.MustRegister(httpRequestsTotal)
    prometheus.MustRegister(httpRequestDuration)
}
```

### Distributed Tracing

**OpenTelemetry Integration**:
```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/trace"
)

func (s *CourseService) GetCourse(ctx context.Context, courseID string) (*Course, error) {
    tracer := otel.Tracer("course-service")
    ctx, span := tracer.Start(ctx, "GetCourse")
    defer span.End()
    
    span.SetAttributes(
        attribute.String("course.id", courseID),
    )
    
    course, err := s.courseRepo.GetByID(ctx, courseID)
    if err != nil {
        span.RecordError(err)
        return nil, err
    }
    
    span.SetAttributes(
        attribute.String("course.title", course.Title),
    )
    
    return course, nil
}
```

---

## 🚀 Scalability Patterns

### Horizontal Scaling

**Load Balancing**:
```yaml
# Kubernetes deployment with horizontal scaling
apiVersion: apps/v1
kind: Deployment
metadata:
  name: course-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: course-service
  template:
    metadata:
      labels:
        app: course-service
    spec:
      containers:
      - name: course-service
        image: course-service:latest
        ports:
        - containerPort: 8080
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
---
apiVersion: v1
kind: Service
metadata:
  name: course-service
spec:
  selector:
    app: course-service
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
```

### Caching Strategy

**Multi-Level Caching**:
```go
type CacheService struct {
    localCache  *cache.Cache
    redisClient *redis.Client
}

func (c *CacheService) Get(key string) (interface{}, error) {
    // Level 1: Local cache
    if value, found := c.localCache.Get(key); found {
        return value, nil
    }
    
    // Level 2: Redis cache
    value, err := c.redisClient.Get(key).Result()
    if err == nil {
        // Store in local cache for next time
        c.localCache.Set(key, value, 5*time.Minute)
        return value, nil
    }
    
    return nil, cache.ErrNotFound
}

func (c *CacheService) Set(key string, value interface{}, expiration time.Duration) error {
    // Set in both caches
    c.localCache.Set(key, value, expiration)
    return c.redisClient.Set(key, value, expiration).Err()
}
```

---

## 📋 Architecture Documentation

### Architecture Decision Records (ADRs)

**Template**:
```markdown
# ADR-001: Microservices Architecture

## Status
Accepted

## Context
We need to build a scalable Learning Management System that can handle multiple teams working independently and support different technology stacks.

## Decision
We will use a microservices architecture with the following services:
- Authentication Service
- User Management Service
- Course Management Service
- Enrollment Service
- Content Management Service

## Consequences
Positive:
- Independent deployment and scaling
- Technology diversity
- Team autonomy
- Fault isolation

Negative:
- Increased operational complexity
- Network latency
- Data consistency challenges
- Distributed system debugging
```

### Service Documentation

**Service Template**:
```markdown
# Course Management Service

## Overview
Manages course information, categories, and instructor assignments.

## Responsibilities
- Course CRUD operations
- Course search and filtering
- Category management
- Instructor assignment

## APIs
- GET /courses - List courses
- POST /courses - Create course
- GET /courses/{id} - Get course details
- PUT /courses/{id} - Update course
- DELETE /courses/{id} - Delete course

## Dependencies
- User Management Service (for instructor validation)
- Content Management Service (for course content)

## Database
- PostgreSQL
- Tables: courses, categories, course_instructors

## Events Published
- course.created
- course.updated
- course.deleted

## Events Consumed
- user.role.changed (for instructor validation)
```

---

## 🎯 Key Takeaways

1. **Architecture is about trade-offs**: Every architectural decision involves balancing different concerns like performance, scalability, complexity, and maintainability.

2. **Start simple, evolve gradually**: Begin with a simple architecture and add complexity as needed based on actual requirements.

3. **Document decisions**: Keep ADRs and architecture documentation up to date to help team members understand the system.

4. **Consider non-functional requirements**: Performance, security, scalability, and maintainability are as important as functional requirements.

5. **Plan for failure**: Design your system to handle failures gracefully with proper error handling, circuit breakers, and fallback mechanisms.

6. **Monitor everything**: Implement comprehensive logging, metrics, and tracing to understand system behavior and troubleshoot issues.

---

## 🚀 Next Steps

1. **Apply to your project**: Use the architecture patterns discussed to plan your Go microservice LMS
2. **Create ADRs**: Document your architectural decisions
3. **Design service interfaces**: Define APIs and data models for each service
4. **Plan deployment**: Consider how you'll deploy and scale your services
5. **Implement monitoring**: Set up logging, metrics, and tracing from the start

**Remember**: Good architecture enables good development practices. Take time to plan your architecture well, and it will pay dividends throughout your project's lifecycle!
