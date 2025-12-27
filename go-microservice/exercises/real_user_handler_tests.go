// Real User Handler Tests with Test Database
// These tests use actual services and repositories with a real test database

// File: internal/user/handler/user_handler_integration_test.go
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

func (suite *UserHandlerIntegrationTestSuite) TestCreateUser_InvalidJSON() {
    // Arrange
    req := httptest.NewRequest("POST", "/users", bytes.NewBufferString("invalid json"))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    
    // Act
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
    assert.Contains(suite.T(), w.Body.String(), "Invalid request body")
}

func (suite *UserHandlerIntegrationTestSuite) TestCreateUser_InvalidEmail() {
    // Arrange
    reqBody := models.CreateUserRequest{
        Email:     "invalid-email",
        Username:  "testuser",
        Password:  "password123",
        FirstName: "Test",
        LastName:  "User",
        Role:      "student",
    }
    
    jsonBody, _ := json.Marshal(reqBody)
    req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    
    // Act
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
    assert.Contains(suite.T(), w.Body.String(), "invalid email")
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

func (suite *UserHandlerIntegrationTestSuite) TestGetUser_NonExistent() {
    // Act
    req := httptest.NewRequest("GET", "/users/999", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusNotFound, w.Code)
    assert.Contains(suite.T(), w.Body.String(), "User not found")
}

func (suite *UserHandlerIntegrationTestSuite) TestGetUser_InvalidID() {
    // Act
    req := httptest.NewRequest("GET", "/users/invalid", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
    assert.Contains(suite.T(), w.Body.String(), "Invalid user ID")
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

func (suite *UserHandlerIntegrationTestSuite) TestListUsers_WithFilters() {
    // Arrange - create users with different roles
    users := []*models.CreateUserRequest{
        {
            Email:     "student1@test.com",
            Username:  "student1",
            Password:  "password123",
            FirstName: "Student",
            LastName:  "One",
            Role:      "student",
        },
        {
            Email:     "instructor1@test.com",
            Username:  "instructor1",
            Password:  "password123",
            FirstName: "Instructor",
            LastName:  "One",
            Role:      "instructor",
        },
    }
    
    for _, userReq := range users {
        _, err := suite.svc.CreateUser(userReq)
        assert.NoError(suite.T(), err)
    }
    
    // Act - filter by role
    req := httptest.NewRequest("GET", "/users?role=student", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    
    var response map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), float64(1), response["total"]) // Only 1 student
    
    usersList, ok := response["users"].([]interface{})
    assert.True(suite.T(), ok)
    assert.Len(suite.T(), usersList, 1)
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
