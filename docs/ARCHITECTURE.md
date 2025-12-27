# LMS Microservices Architecture

This document explains the architecture and design decisions of the Learning Management System (LMS) microservices.

## Overview

The LMS is built using a microservices architecture with the following principles:

- **Single Responsibility**: Each service has a specific business domain
- **Loose Coupling**: Services communicate via HTTP APIs
- **High Cohesion**: Related functionality is grouped together
- **Scalability**: Services can be scaled independently
- **Fault Tolerance**: Failure in one service doesn't affect others

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Client Applications                      │
│              (Web, Mobile, Desktop)                        │
└─────────────────────┬───────────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────┐
│                    API Gateway                              │
│              (Port 8080)                                   │
│  • Request Routing                                         │
│  • Authentication                                          │
│  • Rate Limiting                                           │
│  • Load Balancing                                          │
└─────────────────────┬───────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Auth      │ │    User     │ │   Course    │
│  Service    │ │  Service    │ │  Service    │
│ (Port 8081) │ │ (Port 8082) │ │ (Port 8083) │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│Enrollment   │ │  Content    │ │ PostgreSQL  │
│  Service    │ │  Service    │ │  Database   │
│ (Port 8084) │ │ (Port 8085) │ │ (Port 5432) │
└─────────────┘ └─────────────┘ └─────────────┘
```

## Service Details

### 1. API Gateway
**Port**: 8080  
**Purpose**: Entry point for all client requests

**Responsibilities**:
- Route requests to appropriate microservices
- Handle cross-cutting concerns (CORS, logging)
- Provide a unified API interface
- Load balancing and failover

**Key Components**:
- `ProxyManager`: Manages reverse proxies to services
- `GatewayHandler`: Handles HTTP routing and middleware

### 2. Authentication Service
**Port**: 8081  
**Purpose**: User authentication and authorization

**Responsibilities**:
- User registration and login
- JWT token generation and validation
- Password hashing and verification
- Token refresh functionality

**Key Components**:
- `AuthService`: Core authentication logic
- `AuthHandler`: HTTP request handling
- JWT utilities for token management

**Database Tables**:
- `users`: User accounts and credentials

### 3. User Service
**Port**: 8082  
**Purpose**: User profile and account management

**Responsibilities**:
- User profile CRUD operations
- Password change functionality
- User search and listing (admin)
- Account deactivation

**Key Components**:
- `UserService`: User management logic
- `UserHandler`: HTTP request handling

**Database Tables**:
- `users`: User profiles and information

### 4. Course Service
**Port**: 8083  
**Purpose**: Course creation and management

**Responsibilities**:
- Course CRUD operations
- Course publishing/unpublishing
- Instructor course management
- Course catalog for students

**Key Components**:
- `CourseService`: Course management logic
- `CourseHandler`: HTTP request handling

**Database Tables**:
- `courses`: Course information and metadata

### 5. Enrollment Service
**Port**: 8084  
**Purpose**: Student course enrollments

**Responsibilities**:
- Student enrollment in courses
- Enrollment progress tracking
- Enrollment statistics
- Course access control

**Key Components**:
- `EnrollmentService`: Enrollment management logic
- `EnrollmentHandler`: HTTP request handling

**Database Tables**:
- `enrollments`: Student-course relationships

### 6. Content Service
**Port**: 8085  
**Purpose**: Course content and lessons

**Responsibilities**:
- Lesson creation and management
- Content delivery to students
- Lesson ordering and organization
- Content publishing workflow

**Key Components**:
- `ContentService`: Content management logic
- `ContentHandler`: HTTP request handling

**Database Tables**:
- `lessons`: Course content and materials

## Data Flow

### 1. User Registration Flow
```
Client → API Gateway → Auth Service → Database
                ↓
            JWT Token → Client
```

### 2. Course Enrollment Flow
```
Client → API Gateway → Enrollment Service → Database
                ↓
        Auth Middleware → Auth Service (Token Validation)
```

### 3. Content Access Flow
```
Client → API Gateway → Content Service → Database
                ↓
        Auth Middleware → Auth Service (Token Validation)
                ↓
        Enrollment Check → Enrollment Service
```

## Technology Stack

### Backend
- **Language**: Go 1.21+
- **Framework**: Gin (HTTP web framework)
- **Database**: PostgreSQL 12+
- **Authentication**: JWT (JSON Web Tokens)
- **Password Hashing**: bcrypt

### Infrastructure
- **Containerization**: Docker
- **Orchestration**: Docker Compose
- **Reverse Proxy**: Built-in Go HTTP reverse proxy
- **Process Management**: Built-in Gin server

### Development Tools
- **Dependency Management**: Go Modules
- **Database Migrations**: Custom migration runner
- **Build System**: Make
- **Code Quality**: golangci-lint (optional)

## Design Patterns

### 1. Repository Pattern
Each service has a service layer that abstracts database operations:
```go
type UserService struct {
    db *sql.DB
}

func (s *UserService) GetUserByID(id int) (*User, error) {
    // Database operations
}
```

### 2. Middleware Pattern
Cross-cutting concerns are handled by middleware:
```go
router.Use(middleware.Logger())    // Logging
router.Use(middleware.CORS())      // CORS handling
router.Use(middleware.AuthMiddleware()) // Authentication
```

### 3. Dependency Injection
Services are injected into handlers:
```go
userService := user.NewUserService()
userHandler := user.NewUserHandler(userService)
```

### 4. Configuration Pattern
Configuration is externalized to environment variables:
```go
port := os.Getenv("USER_PORT")
if port == "" {
    port = "8082"
}
```

## Security Considerations

### 1. Authentication
- JWT tokens for stateless authentication
- Token expiration and refresh mechanisms
- Secure password hashing with bcrypt

### 2. Authorization
- Role-based access control (RBAC)
- Resource-level permissions
- Middleware-based authorization

### 3. Data Protection
- SQL injection prevention with parameterized queries
- Input validation and sanitization
- CORS configuration for web security

### 4. Network Security
- Service-to-service communication over internal network
- No direct database access from clients
- API Gateway as single entry point

## Scalability Considerations

### 1. Horizontal Scaling
- Each service can be scaled independently
- Stateless services enable load balancing
- Database connection pooling

### 2. Performance Optimization
- Database indexing on frequently queried columns
- Connection pooling for database connections
- Efficient query patterns

### 3. Monitoring and Observability
- Structured logging across all services
- Health check endpoints
- Service status monitoring

## Deployment Architecture

### Development
- All services run locally
- Single PostgreSQL instance
- Docker Compose for orchestration

### Production (Recommended)
- Container orchestration (Kubernetes)
- Managed database service
- Load balancer in front of API Gateway
- Service mesh for inter-service communication
- Centralized logging and monitoring

## Future Enhancements

### 1. Service Mesh
- Implement Istio or similar for advanced traffic management
- Circuit breakers and retry policies
- Distributed tracing

### 2. Event-Driven Architecture
- Message queues for asynchronous communication
- Event sourcing for audit trails
- CQRS for read/write separation

### 3. Advanced Features
- File upload service for course materials
- Notification service for course updates
- Analytics service for learning metrics
- Payment service for course purchases

### 4. Performance Improvements
- Redis for caching
- CDN for static content
- Database read replicas
- API response compression
