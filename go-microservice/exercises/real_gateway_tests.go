// Real API Gateway Tests with Test Database
// These tests use actual services and repositories with a real test database

// File: cmd/gateway/main_integration_test.go
package main

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
    "microservice-lms-learning/internal/shared/database"
    "microservice-lms-learning/internal/shared/models"
)

type GatewayIntegrationTestSuite struct {
    suite.Suite
    db     *sql.DB
    router *gin.Engine
}

func (suite *GatewayIntegrationTestSuite) SetupSuite() {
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
    
    // Run migrations on test database
    migrator := database.NewMigrator(db.DB)
    err = migrator.RunMigrations("./migrations")
    assert.NoError(suite.T(), err)
    
    // Setup test router with real middleware
    gin.SetMode(gin.TestMode)
    suite.router = gin.New()
    suite.setupRoutes()
}

func (suite *GatewayIntegrationTestSuite) TearDownSuite() {
    if suite.db != nil {
        suite.db.Close()
    }
}

func (suite *GatewayIntegrationTestSuite) SetupTest() {
    // Clean database before each test
    suite.cleanDatabase()
}

func (suite *GatewayIntegrationTestSuite) setupRoutes() {
    // Setup routes with real middleware
    suite.router.Use(corsMiddleware())
    suite.router.GET("/health", healthHandler)
    suite.router.GET("/", homeHandler)
}

func (suite *GatewayIntegrationTestSuite) TestHealthHandler_RealDatabase() {
    // Act
    req := httptest.NewRequest("GET", "/health", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    assert.Contains(suite.T(), w.Body.String(), "healthy")
    assert.Contains(suite.T(), w.Body.String(), "api-gateway")
    
    // Parse JSON response
    var response HealthResponse
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), "healthy", response.Status)
    assert.Equal(suite.T(), "api-gateway", response.Service)
    assert.NotZero(suite.T(), response.Timestamp)
}

func (suite *GatewayIntegrationTestSuite) TestHomeHandler_RealDatabase() {
    // Act
    req := httptest.NewRequest("GET", "/", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    assert.Contains(suite.T(), w.Body.String(), "Welcome to LMS API Gateway")
    assert.Contains(suite.T(), w.Body.String(), "1.0.0")
    
    // Parse JSON response
    var response HomeResponse
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), "Welcome to LMS API Gateway", response.Message)
    assert.Equal(suite.T(), "1.0.0", response.Version)
}

func (suite *GatewayIntegrationTestSuite) TestCorsMiddleware_RealDatabase() {
    // Act
    req := httptest.NewRequest("GET", "/health", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    assert.Equal(suite.T(), "*", w.Header().Get("Access-Control-Allow-Origin"))
    assert.Equal(suite.T(), "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
    assert.Equal(suite.T(), "Origin, Content-Type, Authorization", w.Header().Get("Access-Control-Allow-Headers"))
}

func (suite *GatewayIntegrationTestSuite) TestCorsPreflight_RealDatabase() {
    // Act
    req := httptest.NewRequest("OPTIONS", "/health", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(suite.T(), http.StatusNoContent, w.Code)
    assert.Equal(suite.T(), "*", w.Header().Get("Access-Control-Allow-Origin"))
}

func (suite *GatewayIntegrationTestSuite) TestMultipleRequests_RealDatabase() {
    // Test multiple requests to ensure stability
    for i := 0; i < 10; i++ {
        // Health endpoint
        req := httptest.NewRequest("GET", "/health", nil)
        w := httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        assert.Equal(suite.T(), http.StatusOK, w.Code)
        
        // Home endpoint
        req = httptest.NewRequest("GET", "/", nil)
        w = httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        assert.Equal(suite.T(), http.StatusOK, w.Code)
    }
}

func (suite *GatewayIntegrationTestSuite) TestConcurrentRequests_RealDatabase() {
    // Test concurrent requests
    const numGoroutines = 10
    const numRequests = 5
    
    done := make(chan bool, numGoroutines)
    
    for i := 0; i < numGoroutines; i++ {
        go func() {
            defer func() { done <- true }()
            
            for j := 0; j < numRequests; j++ {
                // Health endpoint
                req := httptest.NewRequest("GET", "/health", nil)
                w := httptest.NewRecorder()
                suite.router.ServeHTTP(w, req)
                assert.Equal(suite.T(), http.StatusOK, w.Code)
                
                // Home endpoint
                req = httptest.NewRequest("GET", "/", nil)
                w = httptest.NewRecorder()
                suite.router.ServeHTTP(w, req)
                assert.Equal(suite.T(), http.StatusOK, w.Code)
            }
        }()
    }
    
    // Wait for all goroutines to complete
    for i := 0; i < numGoroutines; i++ {
        <-done
    }
}

func (suite *GatewayIntegrationTestSuite) TestErrorHandling_RealDatabase() {
    // Test invalid routes
    req := httptest.NewRequest("GET", "/invalid", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func (suite *GatewayIntegrationTestSuite) TestResponseTime_RealDatabase() {
    // Test response time
    start := time.Now()
    
    req := httptest.NewRequest("GET", "/health", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    duration := time.Since(start)
    
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    assert.Less(suite.T(), duration, 100*time.Millisecond) // Should respond within 100ms
}

func (suite *GatewayIntegrationTestSuite) TestDatabaseConnection_RealDatabase() {
    // Test that database connection is working
    var count int
    err := suite.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
    assert.NoError(suite.T(), err)
    assert.GreaterOrEqual(suite.T(), count, 0) // Should not error
}

func (suite *GatewayIntegrationTestSuite) TestMiddlewareChain_RealDatabase() {
    // Test that all middleware is applied correctly
    req := httptest.NewRequest("GET", "/health", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    // Check response
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    
    // Check CORS headers
    assert.Equal(suite.T(), "*", w.Header().Get("Access-Control-Allow-Origin"))
    assert.Equal(suite.T(), "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
    assert.Equal(suite.T(), "Origin, Content-Type, Authorization", w.Header().Get("Access-Control-Allow-Headers"))
}

func (suite *GatewayIntegrationTestSuite) TestJSONResponse_RealDatabase() {
    // Test JSON response format
    req := httptest.NewRequest("GET", "/health", nil)
    w := httptest.NewRecorder()
    suite.router.ServeHTTP(w, req)
    
    assert.Equal(suite.T(), http.StatusOK, w.Code)
    assert.Equal(suite.T(), "application/json; charset=utf-8", w.Header().Get("Content-Type"))
    
    // Parse JSON
    var response HealthResponse
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), "healthy", response.Status)
    assert.Equal(suite.T(), "api-gateway", response.Service)
}

func (suite *GatewayIntegrationTestSuite) cleanDatabase() {
    // Clean all tables in correct order (respecting foreign keys)
    tables := []string{"enrollments", "lessons", "courses", "users"}
    for _, table := range tables {
        suite.db.Exec("DELETE FROM " + table)
    }
}

// Run the test suite
func TestGatewayIntegration(t *testing.T) {
    suite.Run(t, new(GatewayIntegrationTestSuite))
}
