# Learning Guide: Building Microservices with Go

This guide explains the key concepts and patterns used in building this LMS microservice system. It's designed to help you understand how to build similar systems.

## Table of Contents

1. [Microservices Architecture](#microservices-architecture)
2. [Go Web Development](#go-web-development)
3. [Database Design](#database-design)
4. [Authentication & Authorization](#authentication--authorization)
5. [API Design](#api-design)
6. [Middleware Patterns](#middleware-patterns)
7. [Error Handling](#error-handling)
8. [Testing Strategies](#testing-strategies)
9. [Deployment & DevOps](#deployment--devops)
10. [Best Practices](#best-practices)

## Microservices Architecture

### What are Microservices?

Microservices are an architectural approach where applications are built as a collection of loosely coupled, independently deployable services. Each service:

- Has a single responsibility
- Can be developed, deployed, and scaled independently
- Communicates with other services via well-defined APIs
- Has its own database (in this case, we share a database for simplicity)

### Benefits of Microservices

1. **Scalability**: Scale individual services based on demand
2. **Technology Diversity**: Use different technologies for different services
3. **Fault Isolation**: Failure in one service doesn't bring down the entire system
4. **Team Autonomy**: Different teams can work on different services
5. **Deployment Independence**: Deploy services independently

### Challenges of Microservices

1. **Complexity**: More moving parts to manage
2. **Network Latency**: Inter-service communication overhead
3. **Data Consistency**: Maintaining consistency across services
4. **Distributed Debugging**: Harder to trace issues across services
5. **Service Discovery**: Finding and connecting to services

### Service Communication Patterns

In this project, we use:

1. **Synchronous Communication**: HTTP REST APIs
2. **API Gateway Pattern**: Single entry point for all client requests
3. **Database per Service**: Each service has its own data (we share for simplicity)

## Go Web Development

### Why Go for Microservices?

Go is excellent for microservices because:

1. **Fast Compilation**: Quick build times
2. **Small Binary Size**: Efficient resource usage
3. **Built-in Concurrency**: Goroutines for handling many requests
4. **Strong Typing**: Reduces runtime errors
5. **Great Standard Library**: HTTP server, JSON handling, etc.
6. **Cross-platform**: Easy deployment anywhere

### HTTP Servers in Go

```go
// Basic HTTP server
http.HandleFunc("/", handler)
http.ListenAndServe(":8080", nil)

// Using Gin framework (what we use)
router := gin.Default()
router.GET("/", handler)
router.Run(":8080")
```

### Request Handling

```go
func handler(c *gin.Context) {
    // Get request data
    var req RequestStruct
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    // Process request
    result := processRequest(req)
    
    // Send response
    c.JSON(200, gin.H{"data": result})
}
```

### Struct Tags for Validation

```go
type CreateUserRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Username string `json:"username" binding:"required,min=3"`
    Password string `json:"password" binding:"required,min=6"`
}
```

## Database Design

### Why PostgreSQL?

PostgreSQL is chosen because:

1. **ACID Compliance**: Ensures data consistency
2. **Rich Data Types**: JSON, arrays, custom types
3. **Advanced Features**: Full-text search, indexing, constraints
4. **Scalability**: Handles large datasets well
5. **Open Source**: No licensing costs

### Database Connection Patterns

```go
// Connection pooling
db.SetMaxOpenConns(25)  // Maximum connections
db.SetMaxIdleConns(5)   // Idle connections

// Prepared statements (automatic with database/sql)
query := "SELECT * FROM users WHERE id = $1"
row := db.QueryRow(query, userID)
```

### Migration Strategy

```go
// Migration runner
func runMigrations(db *sql.DB) error {
    files := getMigrationFiles("migrations")
    for _, file := range files {
        if !alreadyExecuted(file) {
            executeMigration(file)
            recordMigration(file)
        }
    }
}
```

### SQL Best Practices

1. **Use Parameterized Queries**: Prevent SQL injection
2. **Index Frequently Queried Columns**: Improve performance
3. **Use Transactions**: Ensure data consistency
4. **Normalize Data**: Reduce redundancy
5. **Add Constraints**: Ensure data integrity

## Authentication & Authorization

### JWT (JSON Web Tokens)

JWTs are stateless tokens that contain user information:

```go
// Creating a JWT
claims := jwt.MapClaims{
    "user_id": userID,
    "email": email,
    "role": role,
    "exp": time.Now().Add(time.Hour * 24).Unix(),
}
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
tokenString, _ := token.SignedString([]byte(secret))
```

### Password Security

```go
// Hashing passwords
hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)

// Verifying passwords
err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
```

### Role-Based Access Control (RBAC)

```go
// Middleware for role checking
func RoleMiddleware(requiredRole string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole := c.GetString("user_role")
        if !hasRequiredRole(userRole, requiredRole) {
            c.JSON(403, gin.H{"error": "Insufficient permissions"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

## API Design

### RESTful Principles

1. **Resource-Based URLs**: `/users`, `/courses`, `/enrollments`
2. **HTTP Methods**: GET, POST, PUT, DELETE
3. **Status Codes**: 200, 201, 400, 401, 403, 404, 500
4. **JSON Format**: Consistent request/response format

### API Versioning

```go
// Versioned API routes
v1 := router.Group("/api/v1")
v1.GET("/users", getUsers)
```

### Response Format

```go
// Consistent response format
type APIResponse struct {
    Message string      `json:"message,omitempty"`
    Data    interface{} `json:"data,omitempty"`
    Error   string      `json:"error,omitempty"`
}
```

### Pagination

```go
type PaginationResponse struct {
    Data       interface{} `json:"data"`
    Pagination struct {
        Page       int  `json:"page"`
        Limit      int  `json:"limit"`
        Total      int  `json:"total"`
        TotalPages int  `json:"total_pages"`
        HasNext    bool `json:"has_next"`
        HasPrev    bool `json:"has_prev"`
    } `json:"pagination"`
}
```

## Middleware Patterns

### What is Middleware?

Middleware are functions that execute before or after the main handler:

```go
// Logging middleware
func Logger() gin.HandlerFunc {
    return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
        return fmt.Sprintf("[%s] %s %s %d %s\n",
            param.TimeStamp.Format(time.RFC3339),
            param.Method,
            param.Path,
            param.StatusCode,
            param.Latency,
        )
    })
}
```

### CORS Middleware

```go
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
        c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    }
}
```

### Authentication Middleware

```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := extractToken(c)
        claims, err := validateToken(token)
        if err != nil {
            c.JSON(401, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        // Store user info in context
        c.Set("user_id", claims.UserID)
        c.Set("user_role", claims.Role)
        c.Next()
    }
}
```

## Error Handling

### Error Types

```go
// Custom error types
type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("validation error on field %s: %s", e.Field, e.Message)
}
```

### Error Response Format

```go
type ErrorResponse struct {
    Error   string `json:"error"`
    Details string `json:"details,omitempty"`
    Code    int    `json:"code"`
}
```

### Centralized Error Handling

```go
func handleError(c *gin.Context, err error) {
    switch e := err.(type) {
    case ValidationError:
        c.JSON(400, ErrorResponse{
            Error:   "Validation failed",
            Details: e.Message,
            Code:    400,
        })
    case NotFoundError:
        c.JSON(404, ErrorResponse{
            Error: "Resource not found",
            Code:  404,
        })
    default:
        c.JSON(500, ErrorResponse{
            Error: "Internal server error",
            Code:  500,
        })
    }
}
```

## Testing Strategies

### Unit Testing

```go
func TestUserService_CreateUser(t *testing.T) {
    // Arrange
    service := NewUserService(mockDB)
    req := &CreateUserRequest{
        Email:    "test@example.com",
        Username: "testuser",
        Password: "password123",
    }
    
    // Act
    user, err := service.CreateUser(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, "test@example.com", user.Email)
}
```

### Integration Testing

```go
func TestUserAPI_CreateUser(t *testing.T) {
    // Setup test server
    router := setupTestRouter()
    
    // Make request
    req := `{"email":"test@example.com","username":"testuser","password":"password123"}`
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/users", strings.NewReader(req))
    req.Header.Set("Content-Type", "application/json")
    
    router.ServeHTTP(w, req)
    
    // Assert response
    assert.Equal(t, 201, w.Code)
}
```

### Test Database

```go
func setupTestDB() *sql.DB {
    db, err := sql.Open("postgres", "test_db_connection_string")
    if err != nil {
        panic(err)
    }
    
    // Run migrations
    runMigrations(db)
    
    return db
}
```

## Deployment & DevOps

### Docker Containerization

```dockerfile
# Multi-stage build
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o app ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/app .
CMD ["./app"]
```

### Docker Compose

```yaml
version: '3.8'
services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=postgres
    depends_on:
      - postgres
  
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: myapp
    volumes:
      - postgres_data:/var/lib/postgresql/data
```

### Environment Configuration

```go
// Load environment variables
func loadConfig() Config {
    return Config{
        DBHost:     getEnv("DB_HOST", "localhost"),
        DBPort:     getEnv("DB_PORT", "5432"),
        DBUser:     getEnv("DB_USER", "postgres"),
        DBPassword: getEnv("DB_PASSWORD", ""),
        DBName:     getEnv("DB_NAME", "myapp"),
        Port:       getEnv("PORT", "8080"),
    }
}
```

## Best Practices

### Code Organization

1. **Package Structure**: Group related functionality
2. **Interface Segregation**: Small, focused interfaces
3. **Dependency Injection**: Pass dependencies explicitly
4. **Error Handling**: Handle errors at the appropriate level
5. **Logging**: Use structured logging

### Database Best Practices

1. **Connection Pooling**: Configure appropriate pool sizes
2. **Prepared Statements**: Use parameterized queries
3. **Transactions**: Use for multi-statement operations
4. **Indexing**: Index frequently queried columns
5. **Migrations**: Version control database changes

### Security Best Practices

1. **Input Validation**: Validate all inputs
2. **SQL Injection**: Use parameterized queries
3. **Password Security**: Hash passwords with bcrypt
4. **JWT Security**: Use strong secrets, set expiration
5. **HTTPS**: Use TLS in production
6. **CORS**: Configure appropriately

### Performance Best Practices

1. **Connection Pooling**: Reuse database connections
2. **Caching**: Cache frequently accessed data
3. **Pagination**: Limit result sets
4. **Indexing**: Optimize database queries
5. **Monitoring**: Track performance metrics

### Monitoring & Observability

1. **Logging**: Structured logs with correlation IDs
2. **Metrics**: Track key performance indicators
3. **Health Checks**: Monitor service health
4. **Tracing**: Track requests across services
5. **Alerting**: Set up alerts for critical issues

## Next Steps

### Learning Path

1. **Master Go Basics**: Understand Go syntax and idioms
2. **Web Development**: Learn HTTP servers and frameworks
3. **Database Design**: Understand relational databases
4. **Microservices**: Learn distributed systems concepts
5. **DevOps**: Learn containerization and deployment
6. **Monitoring**: Learn observability practices

### Recommended Resources

1. **Go Documentation**: <https://golang.org/doc/>
2. **Gin Framework**: <https://gin-gonic.com/>
3. **PostgreSQL Docs**: <https://www.postgresql.org/docs/>
4. **Docker Docs**: <https://docs.docker.com/>
5. **Microservices Patterns**: "Building Microservices" by Sam Newman

### Practice Projects

1. **Blog API**: Simple CRUD operations
2. **E-commerce**: Product catalog and orders
3. **Social Media**: Users, posts, and interactions
4. **Real-time Chat**: WebSocket-based communication
5. **File Storage**: File upload and management

Remember: The best way to learn is by building! Start with simple projects and gradually add complexity. Focus on understanding the concepts rather than memorizing syntax.
