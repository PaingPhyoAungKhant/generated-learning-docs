# 📚 Lesson 8: Testing Strategies & Best Practices

## 🎯 Learning Objectives

By the end of this lesson, you will:

- Master **unit testing** with Go's testing package
- Learn **integration testing** for microservices
- Understand **test-driven development (TDD)** patterns
- Implement **mocking** and **test doubles**
- Build **end-to-end testing** strategies
- Learn **performance testing** and **load testing**
- Master **test organization** and **maintenance**

## 🧪 Testing Pyramid

### The Testing Strategy

```
        /\
       /  \     E2E Tests (Few)
      /____\    
     /      \   Integration Tests (Some)
    /________\  
   /          \  Unit Tests (Many)
  /____________\
```

**Unit Tests (70%)** - Fast, isolated, test individual functions
**Integration Tests (20%)** - Test service interactions and database
**E2E Tests (10%)** - Test complete user workflows

## 🔬 Unit Testing Fundamentals

### Basic Unit Test Structure

```go
package service

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestUserService_CreateUser(t *testing.T) {
    // Arrange
    mockRepo := &MockUserRepository{}
    service := NewUserService(mockRepo)
    
    req := &CreateUserRequest{
        Email:    "test@example.com",
        Username: "testuser",
        Password: "password123",
    }
    
    expectedUser := &User{
        ID:       1,
        Email:    "test@example.com",
        Username: "testuser",
    }
    
    // Setup mock expectations
    mockRepo.On("CreateUser", mock.AnythingOfType("*User")).Return(expectedUser, nil)
    
    // Act
    user, err := service.CreateUser(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, expectedUser.Email, user.Email)
    assert.Equal(t, expectedUser.Username, user.Username)
    mockRepo.AssertExpectations(t)
}
```

### Test Organization Patterns

```go
// Test suite structure
func TestUserService(t *testing.T) {
    t.Run("CreateUser", func(t *testing.T) {
        t.Run("should create user successfully", func(t *testing.T) {
            // Test implementation
        })
        
        t.Run("should return error for invalid email", func(t *testing.T) {
            // Test implementation
        })
        
        t.Run("should return error for duplicate email", func(t *testing.T) {
            // Test implementation
        })
    })
    
    t.Run("GetUser", func(t *testing.T) {
        t.Run("should return user by ID", func(t *testing.T) {
            // Test implementation
        })
        
        t.Run("should return error for non-existent user", func(t *testing.T) {
            // Test implementation
        })
    })
}
```

### Table-Driven Tests

```go
func TestValidateEmail(t *testing.T) {
    tests := []struct {
        name     string
        email    string
        expected bool
    }{
        {
            name:     "valid email",
            email:    "test@example.com",
            expected: true,
        },
        {
            name:     "invalid email - no @",
            email:    "testexample.com",
            expected: false,
        },
        {
            name:     "invalid email - no domain",
            email:    "test@",
            expected: false,
        },
        {
            name:     "empty email",
            email:    "",
            expected: false,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := validateEmail(tt.email)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

## 🏗️ Integration Testing

### Database Integration Tests

```go
package integration

import (
    "database/sql"
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
    "microservice-lms-learning/internal/user/repository"
    "microservice-lms-learning/internal/shared/database"
)

type UserRepositoryIntegrationTestSuite struct {
    suite.Suite
    db     *sql.DB
    repo   *repository.UserRepository
}

func (suite *UserRepositoryIntegrationTestSuite) SetupSuite() {
    // Setup test database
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
    
    // Run migrations
    migrator := database.NewMigrator(db.DB)
    err = migrator.RunMigrations("./migrations")
    assert.NoError(suite.T(), err)
}

func (suite *UserRepositoryIntegrationTestSuite) TearDownSuite() {
    if suite.db != nil {
        suite.db.Close()
    }
}

func (suite *UserRepositoryIntegrationTestSuite) SetupTest() {
    // Clean database before each test
    suite.cleanDatabase()
}

func (suite *UserRepositoryIntegrationTestSuite) TestCreateUser() {
    // Arrange
    req := &CreateUserRequest{
        Email:    "integration@test.com",
        Username: "integrationuser",
        Password: "password123",
    }
    
    // Act
    user, err := suite.repo.CreateUser(req)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.NotNil(suite.T(), user)
    assert.Equal(suite.T(), req.Email, user.Email)
    assert.Equal(suite.T(), req.Username, user.Username)
    assert.NotZero(suite.T(), user.ID)
    assert.NotZero(suite.T(), user.CreatedAt)
}

func (suite *UserRepositoryIntegrationTestSuite) TestGetUserByID() {
    // Arrange - create a user first
    req := &CreateUserRequest{
        Email:    "getuser@test.com",
        Username: "getuser",
        Password: "password123",
    }
    
    createdUser, err := suite.repo.CreateUser(req)
    assert.NoError(suite.T(), err)
    
    // Act
    user, err := suite.repo.GetUserByID(createdUser.ID)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), createdUser.ID, user.ID)
    assert.Equal(suite.T(), createdUser.Email, user.Email)
}

func (suite *UserRepositoryIntegrationTestSuite) cleanDatabase() {
    // Clean all tables
    tables := []string{"users", "courses", "enrollments", "lessons"}
    for _, table := range tables {
        suite.db.Exec("DELETE FROM " + table)
    }
}

// Run the test suite
func TestUserRepositoryIntegration(t *testing.T) {
    suite.Run(t, new(UserRepositoryIntegrationTestSuite))
}
```

### HTTP Integration Tests

```go
package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "microservice-lms-learning/cmd/user"
    "microservice-lms-learning/internal/shared/models"
)

func TestUserServiceHTTP(t *testing.T) {
    // Setup test server
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    // Initialize your service and routes
    // This would be your actual setup code
    setupUserRoutes(router)
    
    t.Run("POST /api/v1/users", func(t *testing.T) {
        // Arrange
        reqBody := models.CreateUserRequest{
            Email:    "httptest@example.com",
            Username: "httptest",
            Password: "password123",
            FirstName: "HTTP",
            LastName:  "Test",
            Role:     "student",
        }
        
        jsonBody, _ := json.Marshal(reqBody)
        req := httptest.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(jsonBody))
        req.Header.Set("Content-Type", "application/json")
        
        w := httptest.NewRecorder()
        
        // Act
        router.ServeHTTP(w, req)        
        
        // Assert
        assert.Equal(t, http.StatusCreated, w.Code)
        
        var response models.UserResponse
        err := json.Unmarshal(w.Body.Bytes(), &response)
        assert.NoError(t, err)
        assert.Equal(t, reqBody.Email, response.Email)
        assert.Equal(t, reqBody.Username, response.Username)
    })
    
    t.Run("GET /api/v1/users/:id", func(t *testing.T) {
        // First create a user
        userID := createTestUser(t, router)
        
        // Then get the user
        req := httptest.NewRequest("GET", "/api/v1/users/"+userID, nil)
        w := httptest.NewRecorder()
        
        router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusOK, w.Code)
        
        var response models.UserResponse
        err := json.Unmarshal(w.Body.Bytes(), &response)
        assert.NoError(t, err)
        assert.Equal(t, userID, response.ID)
    })
}

func createTestUser(t *testing.T, router *gin.Engine) string {
    reqBody := models.CreateUserRequest{
        Email:     "testuser@example.com",
        Username:  "testuser",
        Password:  "password123",
        FirstName: "Test",
        LastName:  "User",
        Role:      "student",
    }
    
    jsonBody, _ := json.Marshal(reqBody)
    req := httptest.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusCreated, w.Code)
    
    var response models.UserResponse
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(t, err)
    
    return string(response.ID)
}
```

## 🎭 Mocking and Test Doubles

### Interface-Based Mocking

```go
// Define interfaces for dependencies
type UserRepository interface {
    CreateUser(user *User) (*User, error)
    GetUserByID(id int) (*User, error)
    UpdateUser(user *User) (*User, error)
    DeleteUser(id int) error
}

// Mock implementation
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) CreateUser(user *User) (*User, error) {
    args := m.Called(user)
    return args.Get(0).(*User), args.Error(1)
}

func (m *MockUserRepository) GetUserByID(id int) (*User, error) {
    args := m.Called(id)
    return args.Get(0).(*User), args.Error(1)
}

func (m *MockUserRepository) UpdateUser(user *User) (*User, error) {
    args := m.Called(user)
    return args.Get(0).(*User), args.Error(1)
}

func (m *MockUserRepository) DeleteUser(id int) error {
    args := m.Called(id)
    return args.Error(0)
}
```

### HTTP Client Mocking

```go
type MockHTTPClient struct {
    mock.Mock
}

func (m *MockHTTPClient) Get(url string) (*http.Response, error) {
    args := m.Called(url)
    return args.Get(0).(*http.Response), args.Error(1)
}

func (m *MockHTTPClient) Post(url string, body io.Reader) (*http.Response, error) {
    args := m.Called(url, body)
    return args.Get(0).(*http.Response), args.Error(1)
}

// Test with mocked HTTP client
func TestCourseService_ValidateCourse(t *testing.T) {
    // Arrange
    mockClient := &MockHTTPClient{}
    service := NewCourseService(mockClient)
    
    // Setup mock response
    mockResponse := &http.Response{
        StatusCode: http.StatusOK,
        Body:       io.NopCloser(strings.NewReader(`{"id": 1, "title": "Test Course"}`)),
    }
    
    mockClient.On("Get", "http://course-service:8083/api/v1/courses/1").Return(mockResponse, nil)
    
    // Act
    course, err := service.ValidateCourse(1)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, 1, course.ID)
    assert.Equal(t, "Test Course", course.Title)
    mockClient.AssertExpectations(t)
}
```

## 🚀 End-to-End Testing

### E2E Test Structure

```go
package e2e

import (
    "bytes"
    "encoding/json"
    "net/http"
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
)

type LMSE2ETestSuite struct {
    suite.Suite
    gatewayURL string
    client    *http.Client
    authToken string
}

func (suite *LMSE2ETestSuite) SetupSuite() {
    suite.gatewayURL = "http://localhost:8080"
    suite.client = &http.Client{
        Timeout: 30 * time.Second,
    }
}

func (suite *LMSE2ETestSuite) TestCompleteUserJourney() {
    // Step 1: Register a new user
    userID := suite.registerUser()
    assert.NotEmpty(suite.T(), userID)
    
    // Step 2: Login and get token
    token := suite.loginUser()
    assert.NotEmpty(suite.T(), token)
    suite.authToken = token
    
    // Step 3: Create a course
    courseID := suite.createCourse()
    assert.NotEmpty(suite.T(), courseID)
    
    // Step 4: Enroll in course
    enrollmentID := suite.enrollInCourse(courseID)
    assert.NotEmpty(suite.T(), enrollmentID)
    
    // Step 5: Update enrollment progress
    suite.updateEnrollmentProgress(enrollmentID, 50)
    
    // Step 6: Complete enrollment
    suite.completeEnrollment(enrollmentID)
}

func (suite *LMSE2ETestSuite) registerUser() string {
    reqBody := map[string]interface{}{
        "email":      "e2e@test.com",
        "username":   "e2euser",
        "password":   "password123",
        "first_name": "E2E",
        "last_name":  "User",
        "role":       "student",
    }
    
    jsonBody, _ := json.Marshal(reqBody)
    resp, err := suite.client.Post(
        suite.gatewayURL+"/api/v1/auth/register",
        "application/json",
        bytes.NewBuffer(jsonBody),
    )
    
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), http.StatusCreated, resp.StatusCode)
    
    var response map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&response)
    return response["id"].(string)
}

func (suite *LMSE2ETestSuite) loginUser() string {
    reqBody := map[string]string{
        "email":    "e2e@test.com",
        "password": "password123",
    }
    
    jsonBody, _ := json.Marshal(reqBody)
    resp, err := suite.client.Post(
        suite.gatewayURL+"/api/v1/auth/login",
        "application/json",
        bytes.NewBuffer(jsonBody),
    )
    
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)
    
    var response map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&response)
    return response["access_token"].(string)
}

func (suite *LMSE2ETestSuite) createCourse() string {
    reqBody := map[string]interface{}{
        "title":       "E2E Test Course",
        "description": "A course for E2E testing",
        "price":       99.99,
    }
    
    jsonBody, _ := json.Marshal(reqBody)
    req, _ := http.NewRequest("POST", suite.gatewayURL+"/api/v1/courses", bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+suite.authToken)
    
    resp, err := suite.client.Do(req)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), http.StatusCreated, resp.StatusCode)
    
    var response map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&response)
    return response["id"].(string)
}

func (suite *LMSE2ETestSuite) enrollInCourse(courseID string) string {
    reqBody := map[string]interface{}{
        "user_id":   "1", // Assuming user ID from registration
        "course_id": courseID,
    }
    
    jsonBody, _ := json.Marshal(reqBody)
    req, _ := http.NewRequest("POST", suite.gatewayURL+"/api/v1/enrollments", bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+suite.authToken)
    
    resp, err := suite.client.Do(req)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), http.StatusCreated, resp.StatusCode)
    
    var response map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&response)
    return response["id"].(string)
}

func (suite *LMSE2ETestSuite) updateEnrollmentProgress(enrollmentID string, progress int) {
    reqBody := map[string]int{"progress": progress}
    
    jsonBody, _ := json.Marshal(reqBody)
    req, _ := http.NewRequest("PUT", suite.gatewayURL+"/api/v1/enrollments/"+enrollmentID, bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+suite.authToken)
    
    resp, err := suite.client.Do(req)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)
}

func (suite *LMSE2ETestSuite) completeEnrollment(enrollmentID string) {
    reqBody := map[string]string{"status": "completed"}
    
    jsonBody, _ := json.Marshal(reqBody)
    req, _ := http.NewRequest("PUT", suite.gatewayURL+"/api/v1/enrollments/"+enrollmentID, bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+suite.authToken)
    
    resp, err := suite.client.Do(req)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)
}

func TestLMSE2E(t *testing.T) {
    suite.Run(t, new(LMSE2ETestSuite))
}
```

## ⚡ Performance Testing

### Load Testing with Go

```go
package performance

import (
    "bytes"
    "encoding/json"
    "net/http"
    "sync"
    "testing"
    "time"
)

func BenchmarkUserService(b *testing.B) {
    // Setup
    client := &http.Client{Timeout: 30 * time.Second}
    baseURL := "http://localhost:8080"
    
    // Login to get token
    token := getAuthToken(b, client, baseURL)
    
    b.ResetTimer()
    
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            // Test user creation
            reqBody := map[string]interface{}{
                "email":      "perf@test.com",
                "username":   "perfuser",
                "password":   "password123",
                "first_name": "Perf",
                "last_name":  "Test",
                "role":       "student",
            }
            
            jsonBody, _ := json.Marshal(reqBody)
            req, _ := http.NewRequest("POST", baseURL+"/api/v1/users", bytes.NewBuffer(jsonBody))
            req.Header.Set("Content-Type", "application/json")
            req.Header.Set("Authorization", "Bearer "+token)
            
            resp, err := client.Do(req)
            if err != nil {
                b.Error(err)
                continue
            }
            resp.Body.Close()
            
            if resp.StatusCode != http.StatusCreated {
                b.Errorf("Expected status 201, got %d", resp.StatusCode)
            }
        }
    })
}

func TestConcurrentUsers(t *testing.T) {
    const numUsers = 100
    const concurrency = 10
    
    var wg sync.WaitGroup
    semaphore := make(chan struct{}, concurrency)
    
    for i := 0; i < numUsers; i++ {
        wg.Add(1)
        go func(userNum int) {
            defer wg.Done()
            semaphore <- struct{}{} // Acquire
            defer func() { <-semaphore }() // Release
            
            // Simulate user activity
            time.Sleep(time.Millisecond * 100)
            
            // Make API call
            client := &http.Client{Timeout: 5 * time.Second}
            resp, err := client.Get("http://localhost:8080/health")
            if err != nil {
                t.Errorf("User %d: %v", userNum, err)
                return
            }
            resp.Body.Close()
            
            if resp.StatusCode != http.StatusOK {
                t.Errorf("User %d: Expected status 200, got %d", userNum, resp.StatusCode)
            }
        }(i)
    }
    
    wg.Wait()
}

func getAuthToken(t testing.TB, client *http.Client, baseURL string) string {
    reqBody := map[string]string{
        "email":    "admin@test.com",
        "password": "admin123",
    }
    
    jsonBody, _ := json.Marshal(reqBody)
    resp, err := client.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(jsonBody))
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
    
    var response map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&response)
    return response["access_token"].(string)
}
```

## 🧪 Test Utilities and Helpers

### Test Database Setup

```go
package testutils

import (
    "database/sql"
    "testing"
    
    "github.com/stretchr/testify/assert"
    "microservice-lms-learning/internal/shared/database"
)

func SetupTestDB(t *testing.T) *sql.DB {
    config := database.Config{
        Host:     "localhost",
        Port:     "5432",
        User:     "test_user",
        Password: "test_password",
        DBName:   "lms_test_db",
        SSLMode:  "disable",
    }
    
    db, err := database.NewConnection(config)
    assert.NoError(t, err)
    
    // Run migrations
    migrator := database.NewMigrator(db.DB)
    err = migrator.RunMigrations("./migrations")
    assert.NoError(t, err)
    
    t.Cleanup(func() {
        db.Close()
    })
    
    return db.DB
}

func CleanTestDB(t *testing.T, db *sql.DB) {
    tables := []string{"users", "courses", "enrollments", "lessons"}
    for _, table := range tables {
        db.Exec("DELETE FROM " + table)
    }
}
```

### Test Data Builders

```go
package testutils

import (
    "microservice-lms-learning/internal/shared/models"
    "time"
)

type UserBuilder struct {
    user *models.User
}

func NewUserBuilder() *UserBuilder {
    return &UserBuilder{
        user: &models.User{
            Email:     "test@example.com",
            Username:  "testuser",
            FirstName: "Test",
            LastName:  "User",
            Role:      "student",
            CreatedAt: time.Now(),
        },
    }
}

func (b *UserBuilder) WithEmail(email string) *UserBuilder {
    b.user.Email = email
    return b
}

func (b *UserBuilder) WithRole(role string) *UserBuilder {
    b.user.Role = role
    return b
}

func (b *UserBuilder) WithID(id int) *UserBuilder {
    b.user.ID = id
    return b
}

func (b *UserBuilder) Build() *models.User {
    return b.user
}

// Usage in tests
func TestUserService(t *testing.T) {
    user := NewUserBuilder().
        WithEmail("admin@example.com").
        WithRole("admin").
        Build()
    
    // Use user in test
}
```

## 🎯 Test-Driven Development (TDD)

### TDD Cycle: Red → Green → Refactor

```go
// 1. RED: Write failing test
func TestUserService_CreateUser_ValidatesEmail(t *testing.T) {
    service := NewUserService(nil)
    
    req := &CreateUserRequest{
        Email:    "invalid-email",
        Username: "testuser",
        Password: "password123",
    }
    
    _, err := service.CreateUser(req)
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "invalid email")
}

// 2. GREEN: Write minimal code to pass
func (s *UserService) CreateUser(req *CreateUserRequest) (*User, error) {
    if !isValidEmail(req.Email) {
        return nil, errors.New("invalid email")
    }
    
    // ... rest of implementation
}

func isValidEmail(email string) bool {
    return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// 3. REFACTOR: Improve the implementation
func isValidEmail(email string) bool {
    pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
    matched, _ := regexp.MatchString(pattern, email)
    return matched
}
```

## 🏆 Testing Best Practices

### 1. **Test Naming Convention**

```go
func Test[UnitUnderTest]_[Scenario]_[ExpectedResult](t *testing.T) {
    // Test implementation
}

// Examples:
func TestUserService_CreateUser_WithValidData_ReturnsUser(t *testing.T) {}
func TestUserService_CreateUser_WithInvalidEmail_ReturnsError(t *testing.T) {}
func TestUserService_GetUser_WithNonExistentID_ReturnsError(t *testing.T) {}
```

### 2. **Arrange-Act-Assert Pattern**

```go
func TestUserService_CreateUser(t *testing.T) {
    // Arrange
    mockRepo := &MockUserRepository{}
    service := NewUserService(mockRepo)
    req := &CreateUserRequest{Email: "test@example.com"}
    
    // Act
    user, err := service.CreateUser(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, "test@example.com", user.Email)
}
```

### 3. **Test Isolation**

```go
func (suite *UserServiceTestSuite) SetupTest() {
    // Each test gets a fresh setup
    suite.mockRepo = &MockUserRepository{}
    suite.service = NewUserService(suite.mockRepo)
}

func (suite *UserServiceTestSuite) TearDownTest() {
    // Clean up after each test
    suite.mockRepo.AssertExpectations(suite.T())
}
```

### 4. **Test Coverage Goals**

- **Unit Tests**: 80%+ coverage
- **Integration Tests**: Critical paths covered
- **E2E Tests**: Main user journeys covered

### 5. **Test Data Management**

```go
// Use builders for test data
user := NewUserBuilder().
    WithEmail("test@example.com").
    WithRole("admin").
    Build()

// Use factories for complex objects
course := CourseFactory().
    WithTitle("Test Course").
    WithPrice(99.99).
    Build()
```

## 🎯 Key Takeaways

1. **Testing Pyramid** - More unit tests, fewer E2E tests
2. **TDD Cycle** - Red, Green, Refactor
3. **Mocking** - Use interfaces for testable code
4. **Integration Testing** - Test real database and HTTP calls
5. **E2E Testing** - Test complete user workflows
6. **Performance Testing** - Load test critical paths
7. **Test Organization** - Clear naming and structure
8. **Test Data** - Use builders and factories

## 🔗 Next Steps

In the next exercise, you'll implement comprehensive testing for your microservices, including unit tests, integration tests, and E2E tests to ensure your system is robust and reliable.
