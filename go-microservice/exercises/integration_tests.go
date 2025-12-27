// Integration Tests - Real Implementation
// Copy these files to your project structure

// File: internal/user/integration/user_integration_test.go
package integration

import (
    "database/sql"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
    "microservice-lms-learning/internal/user/repository"
    "microservice-lms-learning/internal/user/service"
    "microservice-lms-learning/internal/shared/database"
    "microservice-lms-learning/internal/shared/models"
)

type UserIntegrationTestSuite struct {
    suite.Suite
    db     *sql.DB
    repo   *repository.UserRepository
    svc    *service.UserService
}

func (suite *UserIntegrationTestSuite) SetupSuite() {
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
    suite.svc = service.NewUserService(suite.repo)
    
    // Run migrations
    migrator := database.NewMigrator(db.DB)
    err = migrator.RunMigrations("./migrations")
    assert.NoError(suite.T(), err)
}

func (suite *UserIntegrationTestSuite) TearDownSuite() {
    if suite.db != nil {
        suite.db.Close()
    }
}

func (suite *UserIntegrationTestSuite) SetupTest() {
    // Clean database before each test
    suite.cleanDatabase()
}

func (suite *UserIntegrationTestSuite) TestCreateUser() {
    // Arrange
    req := &models.CreateUserRequest{
        Email:     "integration@test.com",
        Username:  "integrationuser",
        Password:  "password123",
        FirstName: "Integration",
        LastName:  "Test",
        Role:      "student",
    }
    
    // Act
    user, err := suite.svc.CreateUser(req)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.NotNil(suite.T(), user)
    assert.Equal(suite.T(), req.Email, user.Email)
    assert.Equal(suite.T(), req.Username, user.Username)
    assert.NotZero(suite.T(), user.ID)
    assert.NotZero(suite.T(), user.CreatedAt)
}

func (suite *UserIntegrationTestSuite) TestGetUserByID() {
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
}

func (suite *UserIntegrationTestSuite) TestUpdateUser() {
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
}

func (suite *UserIntegrationTestSuite) TestDeleteUser() {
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
}

func (suite *UserIntegrationTestSuite) TestListUsers() {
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
}

func (suite *UserIntegrationTestSuite) cleanDatabase() {
    // Clean all tables
    tables := []string{"users", "courses", "enrollments", "lessons"}
    for _, table := range tables {
        suite.db.Exec("DELETE FROM " + table)
    }
}

// Run the test suite
func TestUserIntegration(t *testing.T) {
    suite.Run(t, new(UserIntegrationTestSuite))
}

// HTTP Integration Tests
// File: internal/user/http/user_http_test.go
package http

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "microservice-lms-learning/internal/user/handler"
    "microservice-lms-learning/internal/user/service"
    "microservice-lms-learning/internal/shared/models"
)

func TestUserHTTPIntegration(t *testing.T) {
    // Setup test server
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    // Initialize your service and routes
    // This would be your actual setup code
    setupUserRoutes(router)
    
    t.Run("POST /api/v1/users", func(t *testing.T) {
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

func setupUserRoutes(router *gin.Engine) {
    // This would be your actual route setup
    // For testing, we'll create a minimal setup
    router.POST("/api/v1/users", func(c *gin.Context) {
        c.JSON(201, gin.H{"id": 1, "email": "test@example.com"})
    })
    router.GET("/api/v1/users/:id", func(c *gin.Context) {
        c.JSON(200, gin.H{"id": 1, "email": "test@example.com"})
    })
}
