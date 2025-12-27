# 🧪 Lesson 4.2: Quality Assurance and Testing Strategies

## 📚 Learning Objectives

By the end of this lesson, you will be able to:
- Understand different types of testing and their purposes
- Design comprehensive testing strategies for microservices
- Implement automated testing pipelines
- Apply quality assurance practices to your Go microservice project
- Use testing tools and frameworks effectively

---

## 🎯 What is Quality Assurance?

Quality Assurance (QA) is the systematic process of ensuring that software meets specified requirements and quality standards. It involves planning, implementing, and monitoring activities to prevent defects and ensure the software works as expected.

### Quality vs Testing

**Quality Assurance**:
- Process-oriented approach
- Focuses on preventing defects
- Involves the entire development lifecycle
- Includes standards, processes, and methodologies

**Testing**:
- Product-oriented approach
- Focuses on finding defects
- Specific activity within QA
- Validates that software works correctly

---

## 🧪 Testing Pyramid

The testing pyramid is a visual representation of how tests should be distributed across different levels of testing.

### Traditional Testing Pyramid

```mermaid
graph TD
    A[UI Tests - Few] --> B[Integration Tests - Some]
    B --> C[Unit Tests - Many]
    
    style A fill:#ff9999
    style B fill:#ffcc99
    style C fill:#99ff99
```

**Unit Tests (70%)**:
- Test individual functions or methods
- Fast execution (< 1ms per test)
- High coverage
- Isolated from external dependencies

**Integration Tests (20%)**:
- Test interaction between components
- Medium execution time (1-100ms per test)
- Test real integrations
- Use test databases and services

**End-to-End Tests (10%)**:
- Test complete user workflows
- Slow execution (seconds to minutes)
- Test real user scenarios
- Use real browsers and services

### Microservices Testing Pyramid

```mermaid
graph TD
    A[Contract Tests] --> B[Integration Tests]
    B --> C[Unit Tests]
    D[End-to-End Tests] --> A
    
    style A fill:#ffcc99
    style B fill:#ffcc99
    style C fill:#99ff99
    style D fill:#ff9999
```

**Additional Test Types for Microservices**:
- **Contract Tests**: Verify API contracts between services
- **Component Tests**: Test individual services in isolation
- **Contract Testing**: Ensure service compatibility

---

## 🔧 Testing Types and Strategies

### 1. Unit Testing

**Purpose**: Test individual functions, methods, or classes in isolation.

**Go Unit Testing Example**:
```go
// user_service.go
type UserService struct {
    repo UserRepository
}

func (s *UserService) CreateUser(req CreateUserRequest) (*User, error) {
    if req.Email == "" {
        return nil, errors.New("email is required")
    }
    
    if !isValidEmail(req.Email) {
        return nil, errors.New("invalid email format")
    }
    
    user := &User{
        ID:    generateID(),
        Email: req.Email,
        Name:  req.Name,
    }
    
    return s.repo.Create(user)
}

// user_service_test.go
func TestUserService_CreateUser(t *testing.T) {
    tests := []struct {
        name    string
        request CreateUserRequest
        want    *User
        wantErr bool
        errMsg  string
    }{
        {
            name: "valid user creation",
            request: CreateUserRequest{
                Email: "test@example.com",
                Name:  "Test User",
            },
            want: &User{
                Email: "test@example.com",
                Name:  "Test User",
            },
            wantErr: false,
        },
        {
            name: "empty email",
            request: CreateUserRequest{
                Email: "",
                Name:  "Test User",
            },
            wantErr: true,
            errMsg:  "email is required",
        },
        {
            name: "invalid email format",
            request: CreateUserRequest{
                Email: "invalid-email",
                Name:  "Test User",
            },
            wantErr: true,
            errMsg:  "invalid email format",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Create mock repository
            mockRepo := &MockUserRepository{}
            service := &UserService{repo: mockRepo}
            
            // Execute
            got, err := service.CreateUser(tt.request)
            
            // Assert
            if tt.wantErr {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.errMsg)
                assert.Nil(t, got)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, got)
                assert.Equal(t, tt.want.Email, got.Email)
                assert.Equal(t, tt.want.Name, got.Name)
                assert.NotEmpty(t, got.ID)
            }
        })
    }
}
```

**Mock Implementation**:
```go
// mock_user_repository.go
type MockUserRepository struct {
    users map[string]*User
    createError error
}

func (m *MockUserRepository) Create(user *User) (*User, error) {
    if m.createError != nil {
        return nil, m.createError
    }
    
    if m.users == nil {
        m.users = make(map[string]*User)
    }
    
    m.users[user.ID] = user
    return user, nil
}

func (m *MockUserRepository) GetByID(id string) (*User, error) {
    user, exists := m.users[id]
    if !exists {
        return nil, errors.New("user not found")
    }
    return user, nil
}
```

### 2. Integration Testing

**Purpose**: Test the interaction between different components or services.

**Database Integration Test**:
```go
func TestUserRepository_Integration(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)
    
    repo := NewUserRepository(db)
    
    t.Run("create and retrieve user", func(t *testing.T) {
        // Create user
        user := &User{
            ID:    "test-123",
            Email: "test@example.com",
            Name:  "Test User",
        }
        
        created, err := repo.Create(user)
        assert.NoError(t, err)
        assert.Equal(t, user.Email, created.Email)
        
        // Retrieve user
        retrieved, err := repo.GetByID("test-123")
        assert.NoError(t, err)
        assert.Equal(t, user.Email, retrieved.Email)
        assert.Equal(t, user.Name, retrieved.Name)
    })
    
    t.Run("duplicate email error", func(t *testing.T) {
        user1 := &User{
            ID:    "test-1",
            Email: "duplicate@example.com",
            Name:  "User 1",
        }
        
        user2 := &User{
            ID:    "test-2",
            Email: "duplicate@example.com",
            Name:  "User 2",
        }
        
        _, err := repo.Create(user1)
        assert.NoError(t, err)
        
        _, err = repo.Create(user2)
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "duplicate")
    })
}

func setupTestDB(t *testing.T) *sql.DB {
    // Use test database (e.g., testcontainers or in-memory)
    db, err := sql.Open("postgres", "postgres://test:test@localhost:5432/test_db?sslmode=disable")
    if err != nil {
        t.Fatalf("Failed to connect to test database: %v", err)
    }
    
    // Run migrations
    if err := runMigrations(db); err != nil {
        t.Fatalf("Failed to run migrations: %v", err)
    }
    
    return db
}
```

**Service Integration Test**:
```go
func TestUserService_Integration(t *testing.T) {
    // Setup test environment
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)
    
    repo := NewUserRepository(db)
    service := NewUserService(repo)
    
    t.Run("complete user creation flow", func(t *testing.T) {
        req := CreateUserRequest{
            Email: "integration@example.com",
            Name:  "Integration Test User",
        }
        
        // Create user
        user, err := service.CreateUser(req)
        assert.NoError(t, err)
        assert.NotNil(t, user)
        
        // Verify user exists in database
        retrieved, err := repo.GetByID(user.ID)
        assert.NoError(t, err)
        assert.Equal(t, user.Email, retrieved.Email)
        
        // Test user update
        updateReq := UpdateUserRequest{
            Name: "Updated Name",
        }
        
        updated, err := service.UpdateUser(user.ID, updateReq)
        assert.NoError(t, err)
        assert.Equal(t, "Updated Name", updated.Name)
    })
}
```

### 3. Contract Testing

**Purpose**: Ensure that services can communicate with each other correctly.

**Pact Contract Testing**:
```go
// user_service_contract_test.go
func TestUserServiceContract(t *testing.T) {
    // Create Pact
    pact := &dsl.Pact{
        Consumer: "CourseService",
        Provider: "UserService",
    }
    defer pact.Teardown()
    
    t.Run("get user by ID", func(t *testing.T) {
        // Define expected interaction
        pact.
            AddInteraction().
            Given("user exists").
            UponReceiving("a request for user details").
            WithRequest(dsl.Request{
                Method: "GET",
                Path:   dsl.String("/users/123"),
                Headers: dsl.MapMatcher{
                    "Content-Type": dsl.String("application/json"),
                },
            }).
            WillRespondWith(dsl.Response{
                Status: 200,
                Headers: dsl.MapMatcher{
                    "Content-Type": dsl.String("application/json"),
                },
                Body: dsl.Match(map[string]interface{}{
                    "id":    dsl.String("123"),
                    "email": dsl.String("test@example.com"),
                    "name":  dsl.String("Test User"),
                }),
            })
        
        // Verify contract
        err := pact.Verify(func() error {
            client := NewUserServiceClient(pact.Server.URL)
            user, err := client.GetUser("123")
            if err != nil {
                return err
            }
            
            assert.Equal(t, "123", user.ID)
            assert.Equal(t, "test@example.com", user.Email)
            return nil
        })
        
        assert.NoError(t, err)
    })
}
```

### 4. End-to-End Testing

**Purpose**: Test complete user workflows from start to finish.

**API End-to-End Test**:
```go
func TestUserRegistrationE2E(t *testing.T) {
    // Setup test environment
    server := setupTestServer(t)
    defer server.Close()
    
    t.Run("complete registration flow", func(t *testing.T) {
        // Step 1: Register user
        registerReq := RegisterRequest{
            Email:    "e2e@example.com",
            Password: "password123",
            Name:     "E2E Test User",
        }
        
        resp, err := http.Post(
            server.URL+"/auth/register",
            "application/json",
            strings.NewReader(toJSON(registerReq)),
        )
        assert.NoError(t, err)
        assert.Equal(t, 201, resp.StatusCode)
        
        var registerResp RegisterResponse
        err = json.NewDecoder(resp.Body).Decode(&registerResp)
        assert.NoError(t, err)
        assert.NotEmpty(t, registerResp.UserID)
        
        // Step 2: Login user
        loginReq := LoginRequest{
            Email:    "e2e@example.com",
            Password: "password123",
        }
        
        resp, err = http.Post(
            server.URL+"/auth/login",
            "application/json",
            strings.NewReader(toJSON(loginReq)),
        )
        assert.NoError(t, err)
        assert.Equal(t, 200, resp.StatusCode)
        
        var loginResp LoginResponse
        err = json.NewDecoder(resp.Body).Decode(&loginResp)
        assert.NoError(t, err)
        assert.NotEmpty(t, loginResp.Token)
        
        // Step 3: Access protected resource
        req, err := http.NewRequest("GET", server.URL+"/users/profile", nil)
        assert.NoError(t, err)
        req.Header.Set("Authorization", "Bearer "+loginResp.Token)
        
        client := &http.Client{}
        resp, err = client.Do(req)
        assert.NoError(t, err)
        assert.Equal(t, 200, resp.StatusCode)
        
        var profile UserProfile
        err = json.NewDecoder(resp.Body).Decode(&profile)
        assert.NoError(t, err)
        assert.Equal(t, "E2E Test User", profile.Name)
    })
}
```

---

## 🚀 Test Automation and CI/CD

### Test Automation Pipeline

**GitHub Actions Example**:
```yaml
name: Test Pipeline

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  test:
    runs-on: ubuntu-latest
    
    services:
      postgres:
        image: postgres:13
        env:
          POSTGRES_PASSWORD: postgres
          POSTGRES_DB: test_db
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 5432:5432
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.21
    
    - name: Install dependencies
      run: go mod download
    
    - name: Run linters
      run: |
        go vet ./...
        golangci-lint run
    
    - name: Run unit tests
      run: go test -v -race -coverprofile=coverage.out ./...
    
    - name: Run integration tests
      run: go test -v -tags=integration ./...
      env:
        DATABASE_URL: postgres://postgres:postgres@localhost:5432/test_db?sslmode=disable
    
    - name: Generate coverage report
      run: go tool cover -html=coverage.out -o coverage.html
    
    - name: Upload coverage to Codecov
      uses: codecov/codecov-action@v3
      with:
        file: ./coverage.out
```

### Test Data Management

**Test Data Builder Pattern**:
```go
type UserBuilder struct {
    user *User
}

func NewUserBuilder() *UserBuilder {
    return &UserBuilder{
        user: &User{
            ID:    generateID(),
            Email: "test@example.com",
            Name:  "Test User",
        },
    }
}

func (b *UserBuilder) WithEmail(email string) *UserBuilder {
    b.user.Email = email
    return b
}

func (b *UserBuilder) WithName(name string) *UserBuilder {
    b.user.Name = name
    return b
}

func (b *UserBuilder) WithRole(role string) *UserBuilder {
    b.user.Role = role
    return b
}

func (b *UserBuilder) Build() *User {
    return b.user
}

// Usage in tests
func TestUserService(t *testing.T) {
    user := NewUserBuilder().
        WithEmail("admin@example.com").
        WithName("Admin User").
        WithRole("admin").
        Build()
    
    // Use user in test...
}
```

**Test Fixtures**:
```go
// fixtures.go
func LoadTestUsers() []User {
    return []User{
        {
            ID:    "user-1",
            Email: "user1@example.com",
            Name:  "User One",
            Role:  "student",
        },
        {
            ID:    "user-2",
            Email: "user2@example.com",
            Name:  "User Two",
            Role:  "instructor",
        },
    }
}

func LoadTestCourses() []Course {
    return []Course{
        {
            ID:          "course-1",
            Title:       "Go Programming",
            Description: "Learn Go programming language",
            InstructorID: "user-2",
        },
    }
}
```

---

## 📊 Quality Metrics and Monitoring

### Code Coverage

**Coverage Goals**:
```go
// coverage_test.go
func TestCoverage(t *testing.T) {
    // Ensure minimum coverage
    coverage := getCoverage()
    if coverage < 80.0 {
        t.Errorf("Code coverage is %.2f%%, expected at least 80%%", coverage)
    }
}

func getCoverage() float64 {
    // Run tests with coverage
    cmd := exec.Command("go", "test", "-coverprofile=coverage.out", "./...")
    cmd.Run()
    
    // Parse coverage file
    cmd = exec.Command("go", "tool", "cover", "-func=coverage.out")
    output, _ := cmd.Output()
    
    // Extract coverage percentage
    lines := strings.Split(string(output), "\n")
    lastLine := lines[len(lines)-2] // Second to last line contains total
    parts := strings.Fields(lastLine)
    coverage, _ := strconv.ParseFloat(strings.TrimSuffix(parts[len(parts)-1], "%"), 64)
    
    return coverage
}
```

### Performance Testing

**Benchmark Tests**:
```go
func BenchmarkUserService_CreateUser(b *testing.B) {
    service := setupUserService()
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        req := CreateUserRequest{
            Email: fmt.Sprintf("user%d@example.com", i),
            Name:  fmt.Sprintf("User %d", i),
        }
        
        _, err := service.CreateUser(req)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkUserService_GetUser(b *testing.B) {
    service := setupUserService()
    userID := createTestUser(service)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := service.GetUser(userID)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

**Load Testing**:
```go
func TestUserService_LoadTest(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping load test in short mode")
    }
    
    service := setupUserService()
    concurrency := 100
    requests := 1000
    
    var wg sync.WaitGroup
    errors := make(chan error, requests)
    
    start := time.Now()
    
    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            
            for j := 0; j < requests/concurrency; j++ {
                req := CreateUserRequest{
                    Email: fmt.Sprintf("load%d@example.com", j),
                    Name:  fmt.Sprintf("Load User %d", j),
                }
                
                _, err := service.CreateUser(req)
                if err != nil {
                    errors <- err
                }
            }
        }()
    }
    
    wg.Wait()
    close(errors)
    
    duration := time.Since(start)
    
    // Check for errors
    var errorCount int
    for err := range errors {
        errorCount++
        t.Logf("Error: %v", err)
    }
    
    // Assertions
    assert.Equal(t, 0, errorCount, "No errors should occur during load test")
    assert.Less(t, duration, 30*time.Second, "Load test should complete within 30 seconds")
    
    t.Logf("Load test completed: %d requests in %v", requests, duration)
    t.Logf("Requests per second: %.2f", float64(requests)/duration.Seconds())
}
```

---

## 🔍 Testing Best Practices

### 1. Test Organization

**Test Structure**:
```go
// user_service_test.go
func TestUserService_CreateUser(t *testing.T) {
    // Arrange
    mockRepo := &MockUserRepository{}
    service := &UserService{repo: mockRepo}
    req := CreateUserRequest{
        Email: "test@example.com",
        Name:  "Test User",
    }
    
    // Act
    result, err := service.CreateUser(req)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.Equal(t, req.Email, result.Email)
}
```

### 2. Test Naming

**Good Test Names**:
```go
func TestUserService_CreateUser_WithValidData_ReturnsUser(t *testing.T) {}
func TestUserService_CreateUser_WithEmptyEmail_ReturnsError(t *testing.T) {}
func TestUserService_CreateUser_WithDuplicateEmail_ReturnsError(t *testing.T) {}
```

### 3. Test Data Management

**Test Data Isolation**:
```go
func TestUserService_CreateUser(t *testing.T) {
    // Each test gets its own database transaction
    tx := beginTestTransaction(t)
    defer tx.Rollback()
    
    repo := NewUserRepository(tx)
    service := NewUserService(repo)
    
    // Test implementation...
}
```

### 4. Error Testing

**Comprehensive Error Testing**:
```go
func TestUserService_CreateUser_ErrorCases(t *testing.T) {
    tests := []struct {
        name    string
        request CreateUserRequest
        setup   func(*MockUserRepository)
        wantErr string
    }{
        {
            name: "database error",
            request: CreateUserRequest{
                Email: "test@example.com",
                Name:  "Test User",
            },
            setup: func(m *MockUserRepository) {
                m.createError = errors.New("database connection failed")
            },
            wantErr: "database connection failed",
        },
        {
            name: "validation error",
            request: CreateUserRequest{
                Email: "",
                Name:  "Test User",
            },
            setup: func(m *MockUserRepository) {
                // No setup needed
            },
            wantErr: "email is required",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockRepo := &MockUserRepository{}
            tt.setup(mockRepo)
            
            service := &UserService{repo: mockRepo}
            _, err := service.CreateUser(tt.request)
            
            assert.Error(t, err)
            assert.Contains(t, err.Error(), tt.wantErr)
        })
    }
}
```

---

## 🎯 Key Takeaways

1. **Test early and often**: Start writing tests from the beginning of development, not as an afterthought.

2. **Follow the testing pyramid**: Focus on unit tests, add integration tests where needed, and use E2E tests sparingly.

3. **Automate everything**: Use CI/CD pipelines to run tests automatically on every code change.

4. **Measure quality**: Track code coverage, performance metrics, and other quality indicators.

5. **Test behavior, not implementation**: Focus on what the code does, not how it does it.

6. **Keep tests simple**: Each test should have a single responsibility and be easy to understand.

7. **Use meaningful test data**: Create realistic test data that represents real-world scenarios.

8. **Maintain test independence**: Tests should not depend on each other and should be able to run in any order.

---

## 🚀 Next Steps

1. **Set up testing framework**: Choose and configure testing tools for your Go microservice project
2. **Write unit tests**: Start with unit tests for your core business logic
3. **Add integration tests**: Test database interactions and service integrations
4. **Implement CI/CD**: Set up automated testing in your deployment pipeline
5. **Monitor quality metrics**: Track code coverage and test performance over time

**Remember**: Good testing practices lead to more reliable software, faster development cycles, and higher confidence in your code changes!
