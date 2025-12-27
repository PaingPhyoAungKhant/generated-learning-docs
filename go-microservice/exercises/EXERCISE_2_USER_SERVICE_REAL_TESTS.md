# EXERCISE 2: User Service - Real Testing Implementation

## Real Testing with Test Database

This exercise shows how to implement **real testing** using actual services and repositories with a test database, instead of mocks.

## Test Database Setup

### 1. Create Test Database

```bash
# Create test database
createdb lms_test_db

# Create test user
psql -c "CREATE USER test_user WITH PASSWORD 'test_password';"
psql -c "GRANT ALL PRIVILEGES ON DATABASE lms_test_db TO test_user;"
psql -c "GRANT ALL ON SCHEMA public TO test_user;"
psql -c "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO test_user;"
psql -c "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO test_user;"
psql -c "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON FUNCTIONS TO test_user;"
```

### 2. Environment Variables for Tests

Create `.env.test`:

```bash
# Test Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=test_user
DB_PASSWORD=test_password
DB_NAME=lms_test_db
DB_SSLMODE=disable

# Test JWT Configuration
JWT_SECRET=test-jwt-secret-key
JWT_EXPIRY=1h

# Test Service Ports
GATEWAY_PORT=8080
AUTH_PORT=8081
USER_PORT=8082
COURSE_PORT=8083
ENROLLMENT_PORT=8084
CONTENT_PORT=8085

# Test Environment
GIN_MODE=test
```

## Real Service Tests

### 1. User Service Integration Tests

Create `internal/user/service/user_service_integration_test.go`:

```go
package service

import (
    "database/sql"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
    "microservice-lms-learning/internal/shared/database"
    "microservice-lms-learning/internal/shared/models"
    "microservice-lms-learning/internal/user/repository"
)

type UserServiceIntegrationTestSuite struct {
    suite.Suite
    db     *sql.DB
    repo   *repository.UserRepository
    svc    *UserService
}

func (suite *UserServiceIntegrationTestSuite) SetupSuite() {
    // Setup test database connection
    config := database.Config{
        Host:     "localhost",
        Port:     "5432",
        User:     "test_user",
        Password: "test_password",
        DBName:   "lms_test_db",
        SSLMode:  "disable",
    }
    
    db, err := database.NewConnection(config)
    assert.NoError(suite.T(), err)
    
    suite.db = db.DB
    suite.repo = repository.NewUserRepository(db.DB)
    suite.svc = NewUserService(suite.repo)
    
    // Run migrations on test database
    migrator := database.NewMigrator(db.DB)
    err = migrator.RunMigrations("./migrations")
    assert.NoError(suite.T(), err)
}

func (suite *UserServiceIntegrationTestSuite) TearDownSuite() {
    if suite.db != nil {
        suite.db.Close()
    }
}

func (suite *UserServiceIntegrationTestSuite) SetupTest() {
    // Clean database before each test
    suite.cleanDatabase()
}

func (suite *UserServiceIntegrationTestSuite) TestCreateUser_RealDatabase() {
    // Arrange
    req := &models.CreateUserRequest{
        Email:     "real@test.com",
        Username:  "realuser",
        Password:  "password123",
        FirstName: "Real",
        LastName:  "User",
        Role:      "student",
    }
    
    // Act
    user, err := suite.svc.CreateUser(req)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.NotNil(suite.T(), user)
    assert.Equal(suite.T(), req.Email, user.Email)
    assert.Equal(suite.T(), req.Username, user.Username)
    assert.Equal(suite.T(), req.FirstName, user.FirstName)
    assert.Equal(suite.T(), req.LastName, user.LastName)
    assert.Equal(suite.T(), req.Role, user.Role)
    assert.NotZero(suite.T(), user.ID)
    assert.NotZero(suite.T(), user.CreatedAt)
    
    // Verify password is hashed
    assert.NotEqual(suite.T(), req.Password, user.PasswordHash)
    assert.NotEmpty(suite.T(), user.PasswordHash)
}

func (suite *UserServiceIntegrationTestSuite) TestGetUser_RealDatabase() {
    // Arrange - create a user first
    req := &models.CreateUserRequest{
        Email:     "getuser@test.com",
        Username:  "getuser",
        Password:  "password123",
        FirstName: "Get",
        LastName:  "User",
        Role:      "student",
    }
    
    createdUser, err := suite.svc.CreateUser(req)
    assert.NoError(suite.T(), err)
    
    // Act
    user, err := suite.svc.GetUser(createdUser.ID)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), createdUser.ID, user.ID)
    assert.Equal(suite.T(), createdUser.Email, user.Email)
    assert.Equal(suite.T(), createdUser.Username, user.Username)
    assert.Equal(suite.T(), createdUser.FirstName, user.FirstName)
    assert.Equal(suite.T(), createdUser.LastName, user.LastName)
    assert.Equal(suite.T(), createdUser.Role, user.Role)
}

func (suite *UserServiceIntegrationTestSuite) TestUpdateUser_RealDatabase() {
    // Arrange - create a user first
    req := &models.CreateUserRequest{
        Email:     "updateuser@test.com",
        Username:  "updateuser",
        Password:  "password123",
        FirstName: "Update",
        LastName:  "User",
        Role:      "student",
    }
    
    createdUser, err := suite.svc.CreateUser(req)
    assert.NoError(suite.T(), err)
    
    updateReq := &models.UpdateUserRequest{
        FirstName: "Updated",
        LastName:  "Name",
    }
    
    // Act
    updatedUser, err := suite.svc.UpdateUser(createdUser.ID, updateReq)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), "Updated", updatedUser.FirstName)
    assert.Equal(suite.T(), "Name", updatedUser.LastName)
    assert.Equal(suite.T(), createdUser.ID, updatedUser.ID)
    assert.Equal(suite.T(), createdUser.Email, updatedUser.Email) // Email shouldn't change
    assert.Equal(suite.T(), createdUser.Username, updatedUser.Username) // Username shouldn't change
}

func (suite *UserServiceIntegrationTestSuite) TestDeleteUser_RealDatabase() {
    // Arrange - create a user first
    req := &models.CreateUserRequest{
        Email:     "deleteuser@test.com",
        Username:  "deleteuser",
        Password:  "password123",
        FirstName: "Delete",
        LastName:  "User",
        Role:      "student",
    }
    
    createdUser, err := suite.svc.CreateUser(req)
    assert.NoError(suite.T(), err)
    
    // Act
    err = suite.svc.DeleteUser(createdUser.ID)
    
    // Assert
    assert.NoError(suite.T(), err)
    
    // Verify user is deleted
    _, err = suite.svc.GetUser(createdUser.ID)
    assert.Error(suite.T(), err)
    assert.Contains(suite.T(), err.Error(), "user not found")
}

func (suite *UserServiceIntegrationTestSuite) TestListUsers_RealDatabase() {
    // Arrange - create multiple users
    users := []*models.CreateUserRequest{
        {
            Email:     "user1@test.com",
            Username:  "user1",
            Password:  "password123",
            FirstName: "User",
            LastName:  "One",
            Role:      "student",
        },
        {
            Email:     "user2@test.com",
            Username:  "user2",
            Password:  "password123",
            FirstName: "User",
            LastName:  "Two",
            Role:      "instructor",
        },
    }
    
    for _, userReq := range users {
        _, err := suite.svc.CreateUser(userReq)
        assert.NoError(suite.T(), err)
    }
    
    // Act
    filters := models.UserFilters{}
    pagination := models.PaginationParams{
        Page:     1,
        PageSize: 10,
    }
    
    usersList, total, err := suite.svc.ListUsers(filters, pagination)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), 2, total)
    assert.Len(suite.T(), usersList, 2)
    
    // Verify all users are returned
    emails := make([]string, len(usersList))
    for i, user := range usersList {
        emails[i] = user.Email
    }
    assert.Contains(suite.T(), emails, "user1@test.com")
    assert.Contains(suite.T(), emails, "user2@test.com")
}

func (suite *UserServiceIntegrationTestSuite) cleanDatabase() {
    // Clean all tables in correct order (respecting foreign keys)
    tables := []string{"enrollments", "lessons", "courses", "users"}
    for _, table := range tables {
        suite.db.Exec("DELETE FROM " + table)
    }
}

// Run the test suite
func TestUserServiceIntegration(t *testing.T) {
    suite.Run(t, new(UserServiceIntegrationTestSuite))
}
```

### 2. User Handler Integration Tests

Create `internal/user/handler/user_handler_integration_test.go`:

```go
package handler

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
    "microservice-lms-learning/internal/shared/database"
    "microservice-lms-learning/internal/shared/models"
    "microservice-lms-learning/internal/user/repository"
    "microservice-lms-learning/internal/user/service"
)

type UserHandlerIntegrationTestSuite struct {
    suite.Suite
    db     *sql.DB
    repo   *repository.UserRepository
    svc    *service.UserService
    handler *UserHandler
    router *gin.Engine
}

func (suite *UserHandlerIntegrationTestSuite) SetupSuite() {
    // Setup test database connection
    config := database.Config{
        Host:     "localhost",
        Port:     "5432",
        User:     "test_user",
        Password: "test_password",
        DBName:   "lms_test_db",
        SSLMode:  "disable",
    }
    
    db, err := database.NewConnection(config)
    assert.NoError(suite.T(), err)
    
    suite.db = db.DB
    suite.repo = repository.NewUserRepository(db.DB)
    suite.svc = service.NewUserService(suite.repo)
    suite.handler = NewUserHandler(suite.svc)
    
    // Run migrations on test database
    migrator := database.NewMigrator(db.DB)
    err = migrator.RunMigrations("./migrations")
    assert.NoError(suite.T(), err)
    
    // Setup test router
    gin.SetMode(gin.TestMode)
    suite.router = gin.New()
    suite.setupRoutes()
}

func (suite *UserHandlerIntegrationTestSuite) TearDownSuite() {
    if suite.db != nil {
        suite.db.Close()
    }
}

func (suite *UserHandlerIntegrationTestSuite) SetupTest() {
    // Clean database before each test
    suite.cleanDatabase()
}

func (suite *UserHandlerIntegrationTestSuite) setupRoutes() {
    // Setup routes for testing
    suite.router.POST("/users", suite.handler.CreateUser)
    suite.router.GET("/users/:id", suite.handler.GetUser)
    suite.router.PUT("/users/:id", suite.handler.UpdateUser)
    suite.router.DELETE("/users/:id", suite.handler.DeleteUser)
    suite.router.GET("/users", suite.handler.ListUsers)
}

func (suite *UserHandlerIntegrationTestSuite) TestCreateUser_RealDatabase() {
    // Arrange
    reqBody := models.CreateUserRequest{
        Email:     "httptest@example.com",
        Username:  "httptest",
        Password:  "password123",
        FirstName: "HTTP",
        LastName:  "Test",
        Role:      "student",
    }
    
    jsonBody, _ := json.Marshal(reqBody)
    req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    
    // Act
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusCreated, w.Code)
    
    var response models.UserResponse
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), reqBody.Email, response.Email)
    assert.Equal(suite.T(), reqBody.Username, response.Username)
    assert.Equal(suite.T(), reqBody.FirstName, response.FirstName)
    assert.Equal(suite.T(), reqBody.LastName, response.LastName)
    assert.Equal(suite.T(), reqBody.Role, response.Role)
    assert.NotZero(suite.T(), response.ID)
    assert.NotZero(suite.T(), response.CreatedAt)
    
    // Verify user was actually created in database
    user, err := suite.svc.GetUser(response.ID)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), reqBody.Email, user.Email)
}

func (suite *UserHandlerIntegrationTestSuite) TestGetUser_RealDatabase() {
    // Arrange - create a user first
    userReq := &models.CreateUserRequest{
        Email:     "getuser@test.com",
        Username:  "getuser",
        Password:  "password123",
        FirstName: "Get",
        LastName:  "User",
        Role:      "student",
    }
    
    createdUser, err := suite.svc.CreateUser(userReq)
    assert.NoError(suite.T(), err)
    
    // Act
    req := httptest.NewRequest("GET", "/users/"+fmt.Sprintf("%d", createdUser.ID), nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    
    var response models.UserResponse
    err = json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), createdUser.ID, response.ID)
    assert.Equal(suite.T(), createdUser.Email, response.Email)
    assert.Equal(suite.T(), createdUser.Username, response.Username)
}

func (suite *UserHandlerIntegrationTestSuite) TestUpdateUser_RealDatabase() {
    // Arrange - create a user first
    userReq := &models.CreateUserRequest{
        Email:     "updateuser@test.com",
        Username:  "updateuser",
        Password:  "password123",
        FirstName: "Update",
        LastName:  "User",
        Role:      "student",
    }
    
    createdUser, err := suite.svc.CreateUser(userReq)
    assert.NoError(suite.T(), err)
    
    updateReq := models.UpdateUserRequest{
        FirstName: "Updated",
        LastName:  "Name",
    }
    
    jsonBody, _ := json.Marshal(updateReq)
    req := httptest.NewRequest("PUT", "/users/"+fmt.Sprintf("%d", createdUser.ID), bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    
    // Act
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    
    var response models.UserResponse
    err = json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), "Updated", response.FirstName)
    assert.Equal(suite.T(), "Name", response.LastName)
    assert.Equal(suite.T(), createdUser.ID, response.ID)
    
    // Verify user was actually updated in database
    updatedUser, err := suite.svc.GetUser(createdUser.ID)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), "Updated", updatedUser.FirstName)
    assert.Equal(suite.T(), "Name", updatedUser.LastName)
}

func (suite *UserHandlerIntegrationTestSuite) TestDeleteUser_RealDatabase() {
    // Arrange - create a user first
    userReq := &models.CreateUserRequest{
        Email:     "deleteuser@test.com",
        Username:  "deleteuser",
        Password:  "password123",
        FirstName: "Delete",
        LastName:  "User",
        Role:      "student",
    }
    
    createdUser, err := suite.svc.CreateUser(userReq)
    assert.NoError(suite.T(), err)
    
    // Act
    req := httptest.NewRequest("DELETE", "/users/"+fmt.Sprintf("%d", createdUser.ID), nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusNoContent, w.Code)
    
    // Verify user was actually deleted from database
    _, err = suite.svc.GetUser(createdUser.ID)
    assert.Error(suite.T(), err)
    assert.Contains(suite.T(), err.Error(), "user not found")
}

func (suite *UserHandlerIntegrationTestSuite) TestListUsers_RealDatabase() {
    // Arrange - create multiple users
    users := []*models.CreateUserRequest{
        {
            Email:     "user1@test.com",
            Username:  "user1",
            Password:  "password123",
            FirstName: "User",
            LastName:  "One",
            Role:      "student",
        },
        {
            Email:     "user2@test.com",
            Username:  "user2",
            Password:  "password123",
            FirstName: "User",
            LastName:  "Two",
            Role:      "instructor",
        },
    }
    
    for _, userReq := range users {
        _, err := suite.svc.CreateUser(userReq)
        assert.NoError(suite.T(), err)
    }
    
    // Act
    req := httptest.NewRequest("GET", "/users", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    
    var response map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), float64(2), response["total"])
    
    usersList, ok := response["users"].([]interface{})
    assert.True(suite.T(), ok)
    assert.Len(suite.T(), usersList, 2)
}

func (suite *UserHandlerIntegrationTestSuite) cleanDatabase() {
    // Clean all tables in correct order (respecting foreign keys)
    tables := []string{"enrollments", "lessons", "courses", "users"}
    for _, table := range tables {
        suite.db.Exec("DELETE FROM " + table)
    }
}

// Run the test suite
func TestUserHandlerIntegration(t *testing.T) {
    suite.Run(t, new(UserHandlerIntegrationTestSuite))
}
```

## Running Real Tests

### 1. Setup Test Database

```bash
# Create test database
createdb lms_test_db

# Create test user
psql -c "CREATE USER test_user WITH PASSWORD 'test_password';"
psql -c "GRANT ALL PRIVILEGES ON DATABASE lms_test_db TO test_user;"
psql -c "GRANT ALL ON SCHEMA public TO test_user;"
psql -c "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO test_user;"
psql -c "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO test_user;"
psql -c "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON FUNCTIONS TO test_user;"
```

### 2. Run Tests with Real Database

```bash
# Run user service tests with real database
go test ./internal/user/service/... -v -tags=integration

# Run user handler tests with real database
go test ./internal/user/handler/... -v -tags=integration

# Run all integration tests
go test ./... -v -tags=integration

# Run tests with coverage
go test ./... -v -tags=integration -cover

# Run tests with race detection
go test ./... -v -tags=integration -race
```

### 3. Test Commands

```bash
# Run tests with test database
DB_NAME=lms_test_db go test ./... -v -tags=integration

# Run tests with specific test database
DB_HOST=localhost DB_PORT=5432 DB_USER=test_user DB_PASSWORD=test_password DB_NAME=lms_test_db go test ./... -v -tags=integration

# Run tests with verbose output
go test ./... -v -tags=integration -count=1

# Run tests with timeout
go test ./... -v -tags=integration -timeout=30s
```

## Benefits of Real Testing

### 1. **Real Database Operations**

- Tests actual SQL queries
- Tests database constraints
- Tests foreign key relationships
- Tests database performance

### 2. **Real Service Logic**

- Tests actual business logic
- Tests error handling
- Tests validation rules
- Tests data transformation

### 3. **Real HTTP Requests**

- Tests actual HTTP handlers
- Tests JSON serialization/deserialization
- Tests HTTP status codes
- Tests response headers

### 4. **Real Integration**

- Tests service-to-service communication
- Tests database connections
- Tests middleware
- Tests authentication

## Test Data Management

### 1. **Test Isolation**

- Each test is independent
- Clean database before each test
- Use unique test data for each test

### 2. **Test Data**

- Use realistic test data
- Test edge cases and error conditions
- Test with different user roles and permissions

### 3. **Test Performance**

- Test with concurrent requests
- Test response times
- Test database connection limits

### 4. **Test Coverage**

- Aim for high test coverage
- Test all code paths
- Test error conditions

## Troubleshooting

### 1. **Database Connection Issues**

```bash
# Check database connection
psql -h localhost -U test_user -d lms_test_db -c "SELECT 1;"

# Check database permissions
psql -h localhost -U test_user -d lms_test_db -c "SELECT current_user;"
```

### 2. **Test Failures**

```bash
# Run tests with verbose output
go test ./... -v -tags=integration -count=1

# Run specific test
go test ./internal/user/service/... -v -tags=integration -run TestUserServiceIntegration

# Run tests with timeout
go test ./... -v -tags=integration -timeout=60s
```

### 3. **Database Issues**

```bash
# Check database status
pg_isready -h localhost -p 5432

# Check database size
psql -d lms_test_db -c "SELECT pg_size_pretty(pg_database_size('lms_test_db'));"

# Check table sizes
psql -d lms_test_db -c "SELECT schemaname,tablename,pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size FROM pg_tables WHERE schemaname='public' ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;"
```

## Next Steps

1. **Implement the real tests** in your project
2. **Set up the test database** as described
3. **Run the tests** to verify they work
4. **Add more test cases** for edge cases
5. **Set up CI/CD** with automated testing

This approach gives you **real confidence** that your code works correctly in production-like conditions!
