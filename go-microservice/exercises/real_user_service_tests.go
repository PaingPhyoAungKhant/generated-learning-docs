// Real User Service Tests with Test Database
// These tests use actual services and repositories with a real test database

// File: internal/user/service/user_service_integration_test.go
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

func (suite *UserServiceIntegrationTestSuite) TestCreateUser_InvalidEmail() {
    // Arrange
    req := &models.CreateUserRequest{
        Email:     "invalid-email",
        Username:  "testuser",
        Password:  "password123",
        FirstName: "Test",
        LastName:  "User",
        Role:      "student",
    }
    
    // Act
    user, err := suite.svc.CreateUser(req)
    
    // Assert
    assert.Error(suite.T(), err)
    assert.Nil(suite.T(), user)
    assert.Contains(suite.T(), err.Error(), "invalid email")
}

func (suite *UserServiceIntegrationTestSuite) TestCreateUser_WeakPassword() {
    // Arrange
    req := &models.CreateUserRequest{
        Email:     "test@example.com",
        Username:  "testuser",
        Password:  "123",
        FirstName: "Test",
        LastName:  "User",
        Role:      "student",
    }
    
    // Act
    user, err := suite.svc.CreateUser(req)
    
    // Assert
    assert.Error(suite.T(), err)
    assert.Nil(suite.T(), user)
    assert.Contains(suite.T(), err.Error(), "password too weak")
}

func (suite *UserServiceIntegrationTestSuite) TestCreateUser_DuplicateEmail() {
    // Arrange - create first user
    req1 := &models.CreateUserRequest{
        Email:     "duplicate@test.com",
        Username:  "user1",
        Password:  "password123",
        FirstName: "User",
        LastName:  "One",
        Role:      "student",
    }
    
    _, err := suite.svc.CreateUser(req1)
    assert.NoError(suite.T(), err)
    
    // Try to create user with same email
    req2 := &models.CreateUserRequest{
        Email:     "duplicate@test.com",
        Username:  "user2",
        Password:  "password123",
        FirstName: "User",
        LastName:  "Two",
        Role:      "student",
    }
    
    // Act
    user, err := suite.svc.CreateUser(req2)
    
    // Assert
    assert.Error(suite.T(), err)
    assert.Nil(suite.T(), user)
    assert.Contains(suite.T(), err.Error(), "email already exists")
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

func (suite *UserServiceIntegrationTestSuite) TestGetUser_NonExistent() {
    // Act
    user, err := suite.svc.GetUser(999)
    
    // Assert
    assert.Error(suite.T(), err)
    assert.Nil(suite.T(), user)
    assert.Contains(suite.T(), err.Error(), "user not found")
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
        {
            Email:     "user3@test.com",
            Username:  "user3",
            Password:  "password123",
            FirstName: "User",
            LastName:  "Three",
            Role:      "admin",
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
    assert.Equal(suite.T(), 3, total)
    assert.Len(suite.T(), usersList, 3)
    
    // Verify all users are returned
    emails := make([]string, len(usersList))
    for i, user := range usersList {
        emails[i] = user.Email
    }
    assert.Contains(suite.T(), emails, "user1@test.com")
    assert.Contains(suite.T(), emails, "user2@test.com")
    assert.Contains(suite.T(), emails, "user3@test.com")
}

func (suite *UserServiceIntegrationTestSuite) TestListUsers_WithFilters() {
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
        {
            Email:     "student2@test.com",
            Username:  "student2",
            Password:  "password123",
            FirstName: "Student",
            LastName:  "Two",
            Role:      "student",
        },
    }
    
    for _, userReq := range users {
        _, err := suite.svc.CreateUser(userReq)
        assert.NoError(suite.T(), err)
    }
    
    // Act - filter by role
    filters := models.UserFilters{
        Role: "student",
    }
    pagination := models.PaginationParams{
        Page:     1,
        PageSize: 10,
    }
    
    usersList, total, err := suite.svc.ListUsers(filters, pagination)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), 2, total) // Only students
    assert.Len(suite.T(), usersList, 2)
    
    // Verify all returned users are students
    for _, user := range usersList {
        assert.Equal(suite.T(), "student", user.Role)
    }
}

func (suite *UserServiceIntegrationTestSuite) TestListUsers_Pagination() {
    // Arrange - create 5 users
    for i := 1; i <= 5; i++ {
        req := &models.CreateUserRequest{
            Email:     fmt.Sprintf("user%d@test.com", i),
            Username:  fmt.Sprintf("user%d", i),
            Password:  "password123",
            FirstName: "User",
            LastName:  fmt.Sprintf("Number%d", i),
            Role:      "student",
        }
        
        _, err := suite.svc.CreateUser(req)
        assert.NoError(suite.T(), err)
    }
    
    // Act - get first page
    filters := models.UserFilters{}
    pagination := models.PaginationParams{
        Page:     1,
        PageSize: 2,
    }
    
    usersList, total, err := suite.svc.ListUsers(filters, pagination)
    
    // Assert
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), 5, total) // Total users
    assert.Len(suite.T(), usersList, 2) // Only 2 per page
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
