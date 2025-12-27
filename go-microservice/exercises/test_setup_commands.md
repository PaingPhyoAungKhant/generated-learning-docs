# Real Testing Setup Commands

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

## Running Real Tests

### 1. Unit Tests with Real Database

```bash
# Run user service tests with real database
go test ./internal/user/service/... -v -tags=integration

# Run user handler tests with real database
go test ./internal/user/handler/... -v -tags=integration

# Run gateway tests with real database
go test ./cmd/gateway/... -v -tags=integration
```

### 2. Integration Tests

```bash
# Run all integration tests
go test ./... -v -tags=integration

# Run specific integration test
go test ./internal/user/service/... -v -tags=integration -run TestUserServiceIntegration

# Run with coverage
go test ./... -v -tags=integration -cover
```

### 3. Test Commands

```bash
# Run tests with test database
DB_NAME=lms_test_db go test ./... -v -tags=integration

# Run tests with specific test database
DB_HOST=localhost DB_PORT=5432 DB_USER=test_user DB_PASSWORD=test_password DB_NAME=lms_test_db go test ./... -v -tags=integration

# Run tests with verbose output
go test ./... -v -tags=integration -count=1

# Run tests with race detection
go test ./... -v -tags=integration -race

# Run tests with timeout
go test ./... -v -tags=integration -timeout=30s
```

## Test Database Management

### 1. Reset Test Database

```bash
# Drop and recreate test database
dropdb lms_test_db
createdb lms_test_db
psql -c "GRANT ALL PRIVILEGES ON DATABASE lms_test_db TO test_user;"
```

### 2. Run Migrations on Test Database

```bash
# Run migrations on test database
DB_NAME=lms_test_db go run cmd/migrate/main.go
```

### 3. Clean Test Database

```bash
# Clean all tables in test database
psql -d lms_test_db -c "DELETE FROM enrollments; DELETE FROM lessons; DELETE FROM courses; DELETE FROM users;"
```

## Test Configuration

### 1. Test Database Connection

```go
// In your test files
config := database.Config{
    Host:     "localhost",
    Port:     "5432",
    User:     "test_user",
    Password: "test_password",
    DBName:   "lms_test_db",
    SSLMode:  "disable",
}
```

### 2. Test Environment Setup

```go
// Set test environment
os.Setenv("GIN_MODE", "test")
os.Setenv("DB_NAME", "lms_test_db")
```

## Test Data Management

### 1. Create Test Data

```go
// Create test users
func createTestUsers(t *testing.T, svc *service.UserService) []*models.User {
    users := []*models.CreateUserRequest{
        {
            Email:     "test1@example.com",
            Username:  "testuser1",
            Password:  "password123",
            FirstName: "Test",
            LastName:  "User1",
            Role:      "student",
        },
        {
            Email:     "test2@example.com",
            Username:  "testuser2",
            Password:  "password123",
            FirstName: "Test",
            LastName:  "User2",
            Role:      "instructor",
        },
    }
    
    var createdUsers []*models.User
    for _, userReq := range users {
        user, err := svc.CreateUser(userReq)
        assert.NoError(t, err)
        createdUsers = append(createdUsers, user)
    }
    
    return createdUsers
}
```

### 2. Clean Test Data

```go
// Clean test data after each test
func (suite *TestSuite) cleanDatabase() {
    tables := []string{"enrollments", "lessons", "courses", "users"}
    for _, table := range tables {
        suite.db.Exec("DELETE FROM " + table)
    }
}
```

## Continuous Integration

### 1. GitHub Actions

```yaml
# .github/workflows/test.yml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: postgres
          POSTGRES_DB: lms_test_db
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v3
        with:
          go-version: '1.21'
      - name: Install dependencies
        run: go mod download
      - name: Run tests
        run: go test ./... -v -tags=integration
        env:
          DB_HOST=localhost
          DB_PORT=5432
          DB_USER=postgres
          DB_PASSWORD=postgres
          DB_NAME=lms_test_db
```

### 2. Local Test Script

```bash
#!/bin/bash
# test.sh

# Set test environment
export DB_NAME=lms_test_db
export GIN_MODE=test

# Run tests
echo "Running unit tests..."
go test ./... -v -tags=integration

# Run tests with coverage
echo "Running tests with coverage..."
go test ./... -v -tags=integration -cover

# Run tests with race detection
echo "Running tests with race detection..."
go test ./... -v -tags=integration -race
```

## Test Best Practices

### 1. Test Isolation

- Each test should be independent
- Clean database before each test
- Use unique test data for each test

### 2. Test Data

- Use realistic test data
- Test edge cases and error conditions
- Test with different user roles and permissions

### 3. Test Performance

- Test with concurrent requests
- Test response times
- Test database connection limits

### 4. Test Coverage

- Aim for high test coverage
- Test all code paths
- Test error conditions

## Troubleshooting

### 1. Database Connection Issues

```bash
# Check database connection
psql -h localhost -U test_user -d lms_test_db -c "SELECT 1;"

# Check database permissions
psql -h localhost -U test_user -d lms_test_db -c "SELECT current_user;"
```

### 2. Test Failures

```bash
# Run tests with verbose output
go test ./... -v -tags=integration -count=1

# Run specific test
go test ./internal/user/service/... -v -tags=integration -run TestUserServiceIntegration

# Run tests with timeout
go test ./... -v -tags=integration -timeout=60s
```

### 3. Database Issues

```bash
# Check database status
pg_isready -h localhost -p 5432

# Check database size
psql -d lms_test_db -c "SELECT pg_size_pretty(pg_database_size('lms_test_db'));"

# Check table sizes
psql -d lms_test_db -c "SELECT schemaname,tablename,pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size FROM pg_tables WHERE schemaname='public' ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;"
```
