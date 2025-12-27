# 📚 Lesson 5: Course Service & Business Logic

## 🎯 Learning Objectives

By the end of this lesson, you will:
- Understand **business logic patterns** in microservices
- Learn **domain modeling** and **entity relationships**
- Implement **CRUD operations** with business rules
- Understand **service boundaries** and **data consistency**
- Learn **validation patterns** and **error handling**
- Master **pagination** and **filtering** strategies
- Understand **event publishing** for business events

## 🏗️ Course Service Architecture

### What is a Course Service?

The **Course Service** manages the core business logic for courses in your LMS. It handles course creation, management, and business rules that ensure data integrity and consistency.

**Key Responsibilities:**
- ✅ **Course Management** - Create, read, update, delete courses
- ✅ **Business Rules** - Enforce course creation and modification rules
- ✅ **Data Validation** - Ensure course data integrity
- ✅ **Event Publishing** - Notify other services of course changes
- ✅ **Search & Filtering** - Find courses by various criteria
- ✅ **Pagination** - Handle large datasets efficiently
- ✅ **Authorization** - Ensure only authorized users can manage courses

## 🎓 Domain Modeling

### Course Entity Design

```
┌─────────────────────────────────────────────────────────────────┐
│                        Course Entity                            │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  Core Attributes                                        │   │
│  │  • ID (Primary Key)                                     │   │
│  │  • Title (Required, Unique)                            │   │
│  │  • Description (Required)                              │   │
│  │  • Price (Decimal, >= 0)                              │   │
│  │  • Status (Draft, Published, Archived)                 │   │
│  │  • Instructor ID (Foreign Key)                         │   │
│  └─────────────────────────────────────────────────────────┘   │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  Metadata                                              │   │
│  │  • Created At                                          │   │
│  │  • Updated At                                         │   │
│  │  • Published At                                        │   │
│  │  • Version                                             │   │
│  └─────────────────────────────────────────────────────────┘   │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  Business Rules                                        │   │
│  │  • Only instructors can create courses                 │   │
│  │  • Courses must have valid pricing                     │   │
│  │  • Published courses cannot be deleted                │   │
│  │  • Course titles must be unique                        │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

### Course Status Lifecycle

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│    Draft    │───▶│  Published  │───▶│  Archived   │
│             │    │             │    │             │
│ • Editable  │    │ • Read-only │    │ • Read-only │
│ • Private   │    │ • Public    │    │ • Hidden    │
│ • Testable  │    │ • Enrollable│    │ • Historical│
└─────────────┘    └─────────────┘    └─────────────┘
       ▲                   │                   │
       └───────────────────┴───────────────────┘
                    (Can be reverted)
```

## 🏛️ Service Architecture Patterns

### Repository Pattern Implementation

```go
// CourseRepository interface defines data access operations
type CourseRepository interface {
    Create(course *Course) error
    GetByID(id int) (*Course, error)
    GetByTitle(title string) (*Course, error)
    Update(course *Course) error
    Delete(id int) error
    List(filters CourseFilters) ([]*Course, error)
    Count(filters CourseFilters) (int, error)
    GetByInstructor(instructorID int) ([]*Course, error)
    GetPublished() ([]*Course, error)
}
```

### Service Layer Pattern

```go
// CourseService handles business logic
type CourseService struct {
    repo        CourseRepository
    eventPublisher EventPublisher
    validator   CourseValidator
}

// Business logic methods
func (s *CourseService) CreateCourse(req *CreateCourseRequest) (*Course, error) {
    // 1. Validate business rules
    if err := s.validator.ValidateCreate(req); err != nil {
        return nil, err
    }
    
    // 2. Check authorization
    if !s.canCreateCourse(req.InstructorID) {
        return nil, errors.New("unauthorized to create course")
    }
    
    // 3. Create course entity
    course := &Course{
        Title:       req.Title,
        Description: req.Description,
        Price:       req.Price,
        InstructorID: req.InstructorID,
        Status:      StatusDraft,
    }
    
    // 4. Persist to database
    if err := s.repo.Create(course); err != nil {
        return nil, err
    }
    
    // 5. Publish event
    s.eventPublisher.PublishCourseCreated(course)
    
    return course, nil
}
```

## 🔍 Business Logic Patterns

### 1. **Validation Patterns**

```go
type CourseValidator struct{}

func (v *CourseValidator) ValidateCreate(req *CreateCourseRequest) error {
    // Title validation
    if strings.TrimSpace(req.Title) == "" {
        return errors.New("course title is required")
    }
    
    if len(req.Title) > 200 {
        return errors.New("course title too long")
    }
    
    // Price validation
    if req.Price < 0 {
        return errors.New("course price cannot be negative")
    }
    
    // Description validation
    if len(req.Description) < 50 {
        return errors.New("course description too short")
    }
    
    return nil
}

func (v *CourseValidator) ValidateUpdate(course *Course, updates *UpdateCourseRequest) error {
    // Cannot modify published courses
    if course.Status == StatusPublished {
        return errors.New("cannot modify published course")
    }
    
    // Title uniqueness check
    if updates.Title != "" && updates.Title != course.Title {
        if v.repo.TitleExists(updates.Title) {
            return errors.New("course title already exists")
        }
    }
    
    return nil
}
```

### 2. **Authorization Patterns**

```go
type CourseAuthorizer struct {
    userService UserServiceClient
}

func (a *CourseAuthorizer) CanCreateCourse(userID int, role UserRole) bool {
    return role == RoleInstructor || role == RoleAdmin
}

func (a *CourseAuthorizer) CanEditCourse(userID int, course *Course) bool {
    // Instructors can edit their own courses
    if course.InstructorID == userID {
        return true
    }
    
    // Admins can edit any course
    user, err := a.userService.GetUser(userID)
    if err != nil {
        return false
    }
    
    return user.Role == RoleAdmin
}

func (a *CourseAuthorizer) CanDeleteCourse(userID int, course *Course) bool {
    // Cannot delete published courses
    if course.Status == StatusPublished {
        return false
    }
    
    return a.CanEditCourse(userID, course)
}
```

### 3. **Event Publishing Patterns**

```go
type EventPublisher interface {
    PublishCourseCreated(course *Course) error
    PublishCourseUpdated(course *Course) error
    PublishCourseDeleted(courseID int) error
    PublishCoursePublished(course *Course) error
}

type CourseEventPublisher struct {
    redisClient *redis.Client
}

func (p *CourseEventPublisher) PublishCourseCreated(course *Course) error {
    event := CourseCreatedEvent{
        CourseID:     course.ID,
        Title:        course.Title,
        InstructorID: course.InstructorID,
        Price:        course.Price,
        CreatedAt:    course.CreatedAt,
    }
    
    return p.publishEvent("course.created", event)
}

func (p *CourseEventPublisher) publishEvent(eventType string, data interface{}) error {
    event := Event{
        Type:      eventType,
        Data:      data,
        Timestamp: time.Now(),
    }
    
    jsonData, err := json.Marshal(event)
    if err != nil {
        return err
    }
    
    return p.redisClient.Publish(context.Background(), "course_events", jsonData).Err()
}
```

## 📊 Data Access Patterns

### 1. **Pagination Implementation**

```go
type PaginationParams struct {
    Page     int `json:"page"`
    PageSize int `json:"page_size"`
    Offset   int `json:"offset"`
}

type PaginatedResponse struct {
    Data       interface{} `json:"data"`
    Pagination Pagination  `json:"pagination"`
}

type Pagination struct {
    Page       int   `json:"page"`
    PageSize   int   `json:"page_size"`
    Total      int   `json:"total"`
    TotalPages int   `json:"total_pages"`
    HasNext    bool  `json:"has_next"`
    HasPrev    bool  `json:"has_prev"`
}

func (s *CourseService) ListCourses(params ListCoursesParams) (*PaginatedResponse, error) {
    // Calculate pagination
    if params.Page <= 0 {
        params.Page = 1
    }
    if params.PageSize <= 0 {
        params.PageSize = 10
    }
    if params.PageSize > 100 {
        params.PageSize = 100
    }
    
    params.Offset = (params.Page - 1) * params.PageSize
    
    // Get courses
    courses, err := s.repo.List(params.Filters, params.Offset, params.PageSize)
    if err != nil {
        return nil, err
    }
    
    // Get total count
    total, err := s.repo.Count(params.Filters)
    if err != nil {
        return nil, err
    }
    
    // Build pagination info
    totalPages := (total + params.PageSize - 1) / params.PageSize
    
    pagination := Pagination{
        Page:       params.Page,
        PageSize:   params.PageSize,
        Total:      total,
        TotalPages: totalPages,
        HasNext:    params.Page < totalPages,
        HasPrev:    params.Page > 1,
    }
    
    return &PaginatedResponse{
        Data:       courses,
        Pagination: pagination,
    }, nil
}
```

### 2. **Filtering Implementation**

```go
type CourseFilters struct {
    Title       string    `json:"title"`
    InstructorID int      `json:"instructor_id"`
    Status      string    `json:"status"`
    MinPrice    float64   `json:"min_price"`
    MaxPrice    float64   `json:"max_price"`
    CreatedFrom time.Time `json:"created_from"`
    CreatedTo   time.Time `json:"created_to"`
}

func (r *CourseRepository) List(filters CourseFilters, offset, limit int) ([]*Course, error) {
    query := "SELECT * FROM courses WHERE 1=1"
    args := []interface{}{}
    argIndex := 1
    
    // Build dynamic WHERE clause
    if filters.Title != "" {
        query += fmt.Sprintf(" AND title ILIKE $%d", argIndex)
        args = append(args, "%"+filters.Title+"%")
        argIndex++
    }
    
    if filters.InstructorID > 0 {
        query += fmt.Sprintf(" AND instructor_id = $%d", argIndex)
        args = append(args, filters.InstructorID)
        argIndex++
    }
    
    if filters.Status != "" {
        query += fmt.Sprintf(" AND status = $%d", argIndex)
        args = append(args, filters.Status)
        argIndex++
    }
    
    if filters.MinPrice > 0 {
        query += fmt.Sprintf(" AND price >= $%d", argIndex)
        args = append(args, filters.MinPrice)
        argIndex++
    }
    
    if filters.MaxPrice > 0 {
        query += fmt.Sprintf(" AND price <= $%d", argIndex)
        args = append(args, filters.MaxPrice)
        argIndex++
    }
    
    if !filters.CreatedFrom.IsZero() {
        query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
        args = append(args, filters.CreatedFrom)
        argIndex++
    }
    
    if !filters.CreatedTo.IsZero() {
        query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
        args = append(args, filters.CreatedTo)
        argIndex++
    }
    
    // Add ordering and pagination
    query += " ORDER BY created_at DESC"
    query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
    args = append(args, limit, offset)
    
    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var courses []*Course
    for rows.Next() {
        course := &Course{}
        err := rows.Scan(
            &course.ID, &course.Title, &course.Description,
            &course.Price, &course.Status, &course.InstructorID,
            &course.CreatedAt, &course.UpdatedAt, &course.PublishedAt,
        )
        if err != nil {
            return nil, err
        }
        courses = append(courses, course)
    }
    
    return courses, nil
}
```

## 🔄 Service Communication Patterns

### 1. **User Service Integration**

```go
type UserServiceClient struct {
    baseURL string
    client  *http.Client
}

func (c *UserServiceClient) GetUser(id int) (*User, error) {
    url := fmt.Sprintf("%s/users/%d", c.baseURL, id)
    
    resp, err := c.client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("user not found")
    }
    
    var user User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, err
    }
    
    return &user, nil
}

func (c *UserServiceClient) IsInstructor(userID int) (bool, error) {
    user, err := c.GetUser(userID)
    if err != nil {
        return false, err
    }
    
    return user.Role == RoleInstructor || user.Role == RoleAdmin, nil
}
```

### 2. **Event-Driven Communication**

```go
type CourseEventHandler struct {
    enrollmentService EnrollmentServiceClient
    notificationService NotificationServiceClient
}

func (h *CourseEventHandler) HandleCoursePublished(event CoursePublishedEvent) error {
    // Notify enrolled students
    enrollments, err := h.enrollmentService.GetCourseEnrollments(event.CourseID)
    if err != nil {
        return err
    }
    
    for _, enrollment := range enrollments {
        notification := Notification{
            UserID:    enrollment.UserID,
            Type:      "course_published",
            Title:     "Course Published",
            Message:   fmt.Sprintf("The course '%s' has been published!", event.Title),
            CourseID:  event.CourseID,
        }
        
        h.notificationService.SendNotification(notification)
    }
    
    return nil
}
```

## 🛡️ Error Handling Patterns

### 1. **Business Logic Errors**

```go
type CourseError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Field   string `json:"field,omitempty"`
}

func (e *CourseError) Error() string {
    return e.Message
}

var (
    ErrCourseNotFound     = &CourseError{Code: "COURSE_NOT_FOUND", Message: "Course not found"}
    ErrCourseTitleExists  = &CourseError{Code: "TITLE_EXISTS", Message: "Course title already exists"}
    ErrUnauthorizedEdit   = &CourseError{Code: "UNAUTHORIZED", Message: "Not authorized to edit this course"}
    ErrCannotDeletePublished = &CourseError{Code: "CANNOT_DELETE", Message: "Cannot delete published course"}
    ErrInvalidPrice       = &CourseError{Code: "INVALID_PRICE", Message: "Invalid course price"}
)
```

### 2. **Error Response Formatting**

```go
func (h *CourseHandler) handleError(w http.ResponseWriter, err error) {
    var courseErr *CourseError
    if errors.As(err, &courseErr) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(getStatusCode(courseErr.Code))
        json.NewEncoder(w).Encode(courseErr)
        return
    }
    
    // Generic error
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusInternalServerError)
    json.NewEncoder(w).Encode(map[string]string{
        "error": "Internal server error",
    })
}

func getStatusCode(code string) int {
    switch code {
    case "COURSE_NOT_FOUND":
        return http.StatusNotFound
    case "TITLE_EXISTS":
        return http.StatusConflict
    case "UNAUTHORIZED":
        return http.StatusUnauthorized
    case "CANNOT_DELETE":
        return http.StatusBadRequest
    case "INVALID_PRICE":
        return http.StatusBadRequest
    default:
        return http.StatusInternalServerError
    }
}
```

## 📈 Performance Optimization

### 1. **Database Indexing**

```sql
-- Course table indexes
CREATE INDEX idx_courses_instructor_id ON courses(instructor_id);
CREATE INDEX idx_courses_status ON courses(status);
CREATE INDEX idx_courses_price ON courses(price);
CREATE INDEX idx_courses_created_at ON courses(created_at);
CREATE INDEX idx_courses_title ON courses(title);

-- Composite indexes for common queries
CREATE INDEX idx_courses_instructor_status ON courses(instructor_id, status);
CREATE INDEX idx_courses_status_price ON courses(status, price);
```

### 2. **Caching Strategy**

```go
type CourseCache struct {
    redis *redis.Client
    ttl   time.Duration
}

func (c *CourseCache) GetCourse(id int) (*Course, error) {
    key := fmt.Sprintf("course:%d", id)
    
    data, err := c.redis.Get(context.Background(), key).Result()
    if err != nil {
        return nil, err
    }
    
    var course Course
    if err := json.Unmarshal([]byte(data), &course); err != nil {
        return nil, err
    }
    
    return &course, nil
}

func (c *CourseCache) SetCourse(course *Course) error {
    key := fmt.Sprintf("course:%d", course.ID)
    
    data, err := json.Marshal(course)
    if err != nil {
        return err
    }
    
    return c.redis.Set(context.Background(), key, data, c.ttl).Err()
}
```

## 🎯 Key Learning Points

### 1. **Business Logic Patterns**
- Domain modeling and entity relationships
- Business rule enforcement
- Data validation and integrity
- Authorization and access control

### 2. **Service Design Patterns**
- Repository pattern for data access
- Service layer for business logic
- Event-driven communication
- Error handling and validation

### 3. **Data Management**
- CRUD operations with business rules
- Pagination and filtering
- Database optimization
- Caching strategies

### 4. **Integration Patterns**
- Service-to-service communication
- Event publishing and handling
- Error propagation and handling
- Performance optimization

## 🚀 Next Steps

1. **Build Course Service** - Complete implementation
2. **Add Business Rules** - Implement course lifecycle management
3. **Add Event Publishing** - Notify other services of changes
4. **Add Caching** - Implement Redis caching for performance
5. **Add Testing** - Write comprehensive business logic tests

## 🤔 Questions to Think About

1. **How do we model business entities?** - Domain modeling principles
2. **What are business rules?** - Rule enforcement and validation
3. **How do services communicate?** - Event-driven patterns
4. **How do we handle errors?** - Error handling strategies
5. **How do we optimize performance?** - Caching and database optimization

## 🎯 Ready for Exercise 5?

Now you'll build the complete **Course Service** that handles all the business logic for course management:

- **Course CRUD operations** with business rules
- **Authorization and validation** for course management
- **Event publishing** for course lifecycle events
- **Pagination and filtering** for course discovery
- **Service integration** with User Service
- **Error handling** and business logic validation
- **Performance optimization** with caching

This is the **business logic layer** that powers your LMS platform!

Ready to start building? 🚀
