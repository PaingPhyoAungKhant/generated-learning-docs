# 🎯 Exercise 5: Build Course Service with Business Logic

## 🎯 Goal

Build the **Course Service** - the business logic core of your LMS with:
- **Database per Service**: Own dedicated PostgreSQL database (`course_db`)
- Course CRUD operations with business rules
- Authorization and validation patterns
- Event publishing for course lifecycle
- Pagination and filtering
- Service integration patterns
- Performance optimization

## 📋 What You'll Build

A complete Course Service that:
- **Connects to its own PostgreSQL database** (`course_db` on port 5434)
- **Manages course data independently** (no shared database)
- Manages course lifecycle (draft → published → archived)
- Enforces business rules and authorization
- Publishes events for course changes
- Provides search and filtering capabilities
- Integrates with User Service for authorization via HTTP
- Handles errors gracefully with proper HTTP responses

## 🗄️ Database per Service Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Course Service Architecture                  │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   User      │ │   Course    │ │ Enrollment  │
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │user_db  │ │ │ │course_db│ │ │ │enroll_db│ │
│ │Port:5432│ │ │ │Port:5434│ │ │ │Port:5435│ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│  Content    │ │  Virtual    │ │ Notification│
│  Service    │ │ Classroom   │ │  Service    │
│             │ │  Service    │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │content_db│ │ │ │classroom_db│ │ │notify_db│ │
│ │Port:5436│ │ │ │Port:5437│ │ │ │Port:5438│ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
```

**Key Benefits:**
- ✅ **Data Ownership**: Course Service owns all course data
- ✅ **Independent Scaling**: Scale course database separately
- ✅ **Fault Isolation**: Course database failure doesn't affect other services
- ✅ **Schema Evolution**: Change course schema without affecting other services
- ✅ **Service Communication**: HTTP calls to User Service for instructor validation

## 🚀 Step-by-Step Instructions

### Step 1: Create Course Models

Create `internal/shared/models/course.go`:

```go
package models

import (
    "time"
)

// CourseStatus represents the lifecycle status of a course
type CourseStatus string

const (
    StatusDraft     CourseStatus = "draft"
    StatusPublished CourseStatus = "published"
    StatusArchived  CourseStatus = "archived"
)

// Course represents a course entity
type Course struct {
    ID           int           `json:"id" db:"id"`
    Title        string        `json:"title" db:"title"`
    Description  string        `json:"description" db:"description"`
    Price        float64       `json:"price" db:"price"`
    Status       CourseStatus  `json:"status" db:"status"`
    InstructorID int           `json:"instructor_id" db:"instructor_id"`
    CreatedAt    time.Time     `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time     `json:"updated_at" db:"updated_at"`
    PublishedAt  *time.Time    `json:"published_at,omitempty" db:"published_at"`
}

// CreateCourseRequest represents course creation request
type CreateCourseRequest struct {
    Title        string  `json:"title" validate:"required,min=5,max=200"`
    Description  string  `json:"description" validate:"required,min=50"`
    Price        float64 `json:"price" validate:"min=0"`
    InstructorID int     `json:"instructor_id" validate:"required"`
}

// UpdateCourseRequest represents course update request
type UpdateCourseRequest struct {
    Title       string  `json:"title,omitempty" validate:"omitempty,min=5,max=200"`
    Description string  `json:"description,omitempty" validate:"omitempty,min=50"`
    Price       float64 `json:"price,omitempty" validate:"omitempty,min=0"`
}

// CourseResponse represents course API response
type CourseResponse struct {
    *Course
    Instructor *UserResponse `json:"instructor,omitempty"`
}

// CourseFilters for filtering courses
type CourseFilters struct {
    Title        string        `json:"title"`
    InstructorID int           `json:"instructor_id"`
    Status       CourseStatus  `json:"status"`
    MinPrice     float64       `json:"min_price"`
    MaxPrice     float64       `json:"max_price"`
    CreatedFrom  time.Time     `json:"created_from"`
    CreatedTo    time.Time     `json:"created_to"`
}

// PaginationParams for pagination
type PaginationParams struct {
    Page     int `json:"page"`
    PageSize int `json:"page_size"`
    Offset   int `json:"offset"`
}

// PaginatedResponse wraps paginated data
type PaginatedResponse struct {
    Data       interface{} `json:"data"`
    Pagination Pagination  `json:"pagination"`
}

// Pagination metadata
type Pagination struct {
    Page       int  `json:"page"`
    PageSize   int  `json:"page_size"`
    Total      int  `json:"total"`
    TotalPages int  `json:"total_pages"`
    HasNext    bool `json:"has_next"`
    HasPrev    bool `json:"has_prev"`
}

// CourseEvent represents course lifecycle events
type CourseEvent struct {
    Type      string      `json:"type"`
    CourseID  int         `json:"course_id"`
    Course    *Course     `json:"course"`
    Timestamp time.Time   `json:"timestamp"`
}

// IsPublished checks if course is published
func (c *Course) IsPublished() bool {
    return c.Status == StatusPublished
}

// CanEdit checks if course can be edited
func (c *Course) CanEdit() bool {
    return c.Status == StatusDraft
}

// ToResponse converts course to response format
func (c *Course) ToResponse() *CourseResponse {
    return &CourseResponse{Course: c}
}
```

### Step 2: Create Course Repository

Create `internal/course/repository/course_repository.go`:

```go
package repository

import (
    "database/sql"
    "fmt"
    "time"

    "microservice-lms-learning/internal/shared/models"
)

// CourseRepository handles course database operations
type CourseRepository struct {
    db *sql.DB
}

// NewCourseRepository creates a new course repository
func NewCourseRepository(db *sql.DB) *CourseRepository {
    return &CourseRepository{db: db}
}

// Create creates a new course
func (r *CourseRepository) Create(course *models.Course) error {
    query := `
        INSERT INTO courses (title, description, price, instructor_id, status, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id
    `
    
    now := time.Now()
    course.CreatedAt = now
    course.UpdatedAt = now
    course.Status = models.StatusDraft
    
    err := r.db.QueryRow(
        query,
        course.Title, course.Description, course.Price,
        course.InstructorID, course.Status, course.CreatedAt, course.UpdatedAt,
    ).Scan(&course.ID)
    
    if err != nil {
        return fmt.Errorf("failed to create course: %w", err)
    }
    
    return nil
}

// GetByID retrieves a course by ID
func (r *CourseRepository) GetByID(id int) (*models.Course, error) {
    query := `
        SELECT id, title, description, price, status, instructor_id,
               created_at, updated_at, published_at
        FROM courses WHERE id = $1
    `
    
    course := &models.Course{}
    err := r.db.QueryRow(query, id).Scan(
        &course.ID, &course.Title, &course.Description, &course.Price,
        &course.Status, &course.InstructorID, &course.CreatedAt,
        &course.UpdatedAt, &course.PublishedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("course not found")
        }
        return nil, fmt.Errorf("failed to get course: %w", err)
    }
    
    return course, nil
}

// Update updates a course
func (r *CourseRepository) Update(course *models.Course) error {
    query := `
        UPDATE courses 
        SET title = $2, description = $3, price = $4, status = $5, 
            updated_at = $6, published_at = $7
        WHERE id = $1
    `
    
    course.UpdatedAt = time.Now()
    
    result, err := r.db.Exec(
        query,
        course.ID, course.Title, course.Description, course.Price,
        course.Status, course.UpdatedAt, course.PublishedAt,
    )
    
    if err != nil {
        return fmt.Errorf("failed to update course: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("course not found")
    }
    
    return nil
}

// Delete deletes a course
func (r *CourseRepository) Delete(id int) error {
    query := `DELETE FROM courses WHERE id = $1`
    
    result, err := r.db.Exec(query, id)
    if err != nil {
        return fmt.Errorf("failed to delete course: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("course not found")
    }
    
    return nil
}

// List retrieves courses with filtering and pagination
func (r *CourseRepository) List(filters models.CourseFilters, offset, limit int) ([]*models.Course, error) {
    query := "SELECT id, title, description, price, status, instructor_id, created_at, updated_at, published_at FROM courses WHERE 1=1"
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
    
    // Add ordering and pagination
    query += " ORDER BY created_at DESC"
    query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
    args = append(args, limit, offset)
    
    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, fmt.Errorf("failed to list courses: %w", err)
    }
    defer rows.Close()
    
    var courses []*models.Course
    for rows.Next() {
        course := &models.Course{}
        err := rows.Scan(
            &course.ID, &course.Title, &course.Description, &course.Price,
            &course.Status, &course.InstructorID, &course.CreatedAt,
            &course.UpdatedAt, &course.PublishedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan course: %w", err)
        }
        courses = append(courses, course)
    }
    
    return courses, nil
}

// Count returns total count of courses matching filters
func (r *CourseRepository) Count(filters models.CourseFilters) (int, error) {
    query := "SELECT COUNT(*) FROM courses WHERE 1=1"
    args := []interface{}{}
    argIndex := 1
    
    // Build dynamic WHERE clause (same as List method)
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
    
    var count int
    err := r.db.QueryRow(query, args...).Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to count courses: %w", err)
    }
    
    return count, nil
}

// GetByInstructor retrieves courses by instructor ID
func (r *CourseRepository) GetByInstructor(instructorID int) ([]*models.Course, error) {
    query := `
        SELECT id, title, description, price, status, instructor_id,
               created_at, updated_at, published_at
        FROM courses WHERE instructor_id = $1
        ORDER BY created_at DESC
    `
    
    rows, err := r.db.Query(query, instructorID)
    if err != nil {
        return nil, fmt.Errorf("failed to get courses by instructor: %w", err)
    }
    defer rows.Close()
    
    var courses []*models.Course
    for rows.Next() {
        course := &models.Course{}
        err := rows.Scan(
            &course.ID, &course.Title, &course.Description, &course.Price,
            &course.Status, &course.InstructorID, &course.CreatedAt,
            &course.UpdatedAt, &course.PublishedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan course: %w", err)
        }
        courses = append(courses, course)
    }
    
    return courses, nil
}

// TitleExists checks if a course title already exists
func (r *CourseRepository) TitleExists(title string) bool {
    query := "SELECT EXISTS(SELECT 1 FROM courses WHERE title = $1)"
    
    var exists bool
    r.db.QueryRow(query, title).Scan(&exists)
    
    return exists
}
```

### Step 3: Create Course Service

Create `internal/course/service/course_service.go`:

```go
package service

import (
    "fmt"
    "strings"
    "time"

    "microservice-lms-learning/internal/course/repository"
    "microservice-lms-learning/internal/shared/models"
)

// CourseService handles course business logic
type CourseService struct {
    repo repository.CourseRepository
    userService UserServiceClient
}

// UserServiceClient interface for user service communication
type UserServiceClient interface {
    GetUser(id int) (*models.User, error)
    IsInstructor(userID int) (bool, error)
}

// NewCourseService creates a new course service
func NewCourseService(repo *repository.CourseRepository, userService UserServiceClient) *CourseService {
    return &CourseService{
        repo: *repo,
        userService: userService,
    }
}

// CreateCourse creates a new course with business logic validation
func (s *CourseService) CreateCourse(req *models.CreateCourseRequest, currentUserID int) (*models.Course, error) {
    // Validate business rules
    if err := s.validateCreateRequest(req); err != nil {
        return nil, err
    }
    
    // Check authorization - only instructors can create courses
    if req.InstructorID != currentUserID {
        return nil, fmt.Errorf("cannot create course for another instructor")
    }
    
    isInstructor, err := s.userService.IsInstructor(currentUserID)
    if err != nil {
        return nil, fmt.Errorf("failed to verify instructor status: %w", err)
    }
    
    if !isInstructor {
        return nil, fmt.Errorf("only instructors can create courses")
    }
    
    // Check title uniqueness
    if s.repo.TitleExists(req.Title) {
        return nil, fmt.Errorf("course title already exists")
    }
    
    // Create course
    course := &models.Course{
        Title:        req.Title,
        Description:  req.Description,
        Price:        req.Price,
        InstructorID: req.InstructorID,
    }
    
    if err := s.repo.Create(course); err != nil {
        return nil, fmt.Errorf("failed to create course: %w", err)
    }
    
    return course, nil
}

// GetCourse retrieves a course by ID
func (s *CourseService) GetCourse(id int) (*models.Course, error) {
    return s.repo.GetByID(id)
}

// UpdateCourse updates a course with business logic validation
func (s *CourseService) UpdateCourse(id int, req *models.UpdateCourseRequest, currentUserID int) (*models.Course, error) {
    // Get existing course
    course, err := s.repo.GetByID(id)
    if err != nil {
        return nil, err
    }
    
    // Check authorization
    if !s.canEditCourse(course, currentUserID) {
        return nil, fmt.Errorf("not authorized to edit this course")
    }
    
    // Validate business rules
    if err := s.validateUpdateRequest(course, req); err != nil {
        return nil, err
    }
    
    // Apply updates
    if req.Title != "" {
        if req.Title != course.Title && s.repo.TitleExists(req.Title) {
            return nil, fmt.Errorf("course title already exists")
        }
        course.Title = req.Title
    }
    
    if req.Description != "" {
        course.Description = req.Description
    }
    
    if req.Price >= 0 {
        course.Price = req.Price
    }
    
    if err := s.repo.Update(course); err != nil {
        return nil, fmt.Errorf("failed to update course: %w", err)
    }
    
    return course, nil
}

// DeleteCourse deletes a course with business logic validation
func (s *CourseService) DeleteCourse(id int, currentUserID int) error {
    course, err := s.repo.GetByID(id)
    if err != nil {
        return err
    }
    
    // Check authorization
    if !s.canDeleteCourse(course, currentUserID) {
        return fmt.Errorf("not authorized to delete this course")
    }
    
    // Business rule: cannot delete published courses
    if course.IsPublished() {
        return fmt.Errorf("cannot delete published course")
    }
    
    return s.repo.Delete(id)
}

// PublishCourse publishes a course
func (s *CourseService) PublishCourse(id int, currentUserID int) (*models.Course, error) {
    course, err := s.repo.GetByID(id)
    if err != nil {
        return nil, err
    }
    
    // Check authorization
    if !s.canEditCourse(course, currentUserID) {
        return nil, fmt.Errorf("not authorized to publish this course")
    }
    
    // Business rule: can only publish draft courses
    if course.Status != models.StatusDraft {
        return nil, fmt.Errorf("can only publish draft courses")
    }
    
    // Update status
    course.Status = models.StatusPublished
    now := time.Now()
    course.PublishedAt = &now
    
    if err := s.repo.Update(course); err != nil {
        return nil, fmt.Errorf("failed to publish course: %w", err)
    }
    
    return course, nil
}

// ListCourses retrieves courses with filtering and pagination
func (s *CourseService) ListCourses(filters models.CourseFilters, pagination models.PaginationParams) (*models.PaginatedResponse, error) {
    // Validate and set defaults for pagination
    if pagination.Page <= 0 {
        pagination.Page = 1
    }
    if pagination.PageSize <= 0 {
        pagination.PageSize = 10
    }
    if pagination.PageSize > 100 {
        pagination.PageSize = 100
    }
    
    pagination.Offset = (pagination.Page - 1) * pagination.PageSize
    
    // Get courses
    courses, err := s.repo.List(filters, pagination.Offset, pagination.PageSize)
    if err != nil {
        return nil, err
    }
    
    // Get total count
    total, err := s.repo.Count(filters)
    if err != nil {
        return nil, err
    }
    
    // Build pagination info
    totalPages := (total + pagination.PageSize - 1) / pagination.PageSize
    
    paginationInfo := models.Pagination{
        Page:       pagination.Page,
        PageSize:   pagination.PageSize,
        Total:      total,
        TotalPages: totalPages,
        HasNext:    pagination.Page < totalPages,
        HasPrev:    pagination.Page > 1,
    }
    
    return &models.PaginatedResponse{
        Data:       courses,
        Pagination: paginationInfo,
    }, nil
}

// GetInstructorCourses retrieves courses by instructor
func (s *CourseService) GetInstructorCourses(instructorID int) ([]*models.Course, error) {
    return s.repo.GetByInstructor(instructorID)
}

// Validation methods
func (s *CourseService) validateCreateRequest(req *models.CreateCourseRequest) error {
    if strings.TrimSpace(req.Title) == "" {
        return fmt.Errorf("course title is required")
    }
    
    if len(req.Title) < 5 || len(req.Title) > 200 {
        return fmt.Errorf("course title must be between 5 and 200 characters")
    }
    
    if len(req.Description) < 50 {
        return fmt.Errorf("course description must be at least 50 characters")
    }
    
    if req.Price < 0 {
        return fmt.Errorf("course price cannot be negative")
    }
    
    return nil
}

func (s *CourseService) validateUpdateRequest(course *models.Course, req *models.UpdateCourseRequest) error {
    // Cannot modify published courses
    if course.IsPublished() {
        return fmt.Errorf("cannot modify published course")
    }
    
    if req.Title != "" && (len(req.Title) < 5 || len(req.Title) > 200) {
        return fmt.Errorf("course title must be between 5 and 200 characters")
    }
    
    if req.Description != "" && len(req.Description) < 50 {
        return fmt.Errorf("course description must be at least 50 characters")
    }
    
    if req.Price < 0 {
        return fmt.Errorf("course price cannot be negative")
    }
    
    return nil
}

// Authorization methods
func (s *CourseService) canEditCourse(course *models.Course, userID int) bool {
    // Course owner can edit their own courses
    if course.InstructorID == userID {
        return true
    }
    
    // Admins can edit any course
    user, err := s.userService.GetUser(userID)
    if err != nil {
        return false
    }
    
    return user.Role == models.RoleAdmin
}

func (s *CourseService) canDeleteCourse(course *models.Course, userID int) bool {
    // Cannot delete published courses
    if course.IsPublished() {
        return false
    }
    
    return s.canEditCourse(course, userID)
}
```

### Step 4: Create Course Handler

Create `internal/course/handler/course_handler.go`:

```go
package handler

import (
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
    "microservice-lms-learning/internal/course/service"
    "microservice-lms-learning/internal/shared/models"
)

// CourseHandler handles HTTP requests for courses
type CourseHandler struct {
    courseService *service.CourseService
}

// NewCourseHandler creates a new course handler
func NewCourseHandler(courseService *service.CourseService) *CourseHandler {
    return &CourseHandler{
        courseService: courseService,
    }
}

// CreateCourse handles course creation
func (h *CourseHandler) CreateCourse(c *gin.Context) {
    var req models.CreateCourseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    // Get user ID from context (set by auth middleware)
    userID := h.getUserIDFromContext(c)
    if userID == 0 {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    
    req.InstructorID = userID
    
    course, err := h.courseService.CreateCourse(&req, userID)
    if err != nil {
        h.handleError(c, err)
        return
    }
    
    c.JSON(http.StatusCreated, course.ToResponse())
}

// GetCourse handles course retrieval
func (h *CourseHandler) GetCourse(c *gin.Context) {
    id, err := h.getIDFromParam(c)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
        return
    }
    
    course, err := h.courseService.GetCourse(id)
    if err != nil {
        h.handleError(c, err)
        return
    }
    
    c.JSON(http.StatusOK, course.ToResponse())
}

// UpdateCourse handles course updates
func (h *CourseHandler) UpdateCourse(c *gin.Context) {
    id, err := h.getIDFromParam(c)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
        return
    }
    
    var req models.UpdateCourseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    userID := h.getUserIDFromContext(c)
    if userID == 0 {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    
    course, err := h.courseService.UpdateCourse(id, &req, userID)
    if err != nil {
        h.handleError(c, err)
        return
    }
    
    c.JSON(http.StatusOK, course.ToResponse())
}

// DeleteCourse handles course deletion
func (h *CourseHandler) DeleteCourse(c *gin.Context) {
    id, err := h.getIDFromParam(c)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
        return
    }
    
    userID := h.getUserIDFromContext(c)
    if userID == 0 {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    
    if err := h.courseService.DeleteCourse(id, userID); err != nil {
        h.handleError(c, err)
        return
    }
    
    c.Status(http.StatusNoContent)
}

// ListCourses handles course listing with filters and pagination
func (h *CourseHandler) ListCourses(c *gin.Context) {
    // Parse query parameters
    filters := models.CourseFilters{
        Title:  c.Query("title"),
        Status: models.CourseStatus(c.Query("status")),
    }
    
    if instructorID := c.Query("instructor_id"); instructorID != "" {
        if id, err := strconv.Atoi(instructorID); err == nil {
            filters.InstructorID = id
        }
    }
    
    pagination := models.PaginationParams{
        Page:     1,
        PageSize: 10,
    }
    
    if page := c.Query("page"); page != "" {
        if p, err := strconv.Atoi(page); err == nil && p > 0 {
            pagination.Page = p
        }
    }
    
    if pageSize := c.Query("page_size"); pageSize != "" {
        if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 {
            pagination.PageSize = ps
        }
    }
    
    response, err := h.courseService.ListCourses(filters, pagination)
    if err != nil {
        h.handleError(c, err)
        return
    }
    
    c.JSON(http.StatusOK, response)
}

// PublishCourse handles course publishing
func (h *CourseHandler) PublishCourse(c *gin.Context) {
    id, err := h.getIDFromParam(c)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
        return
    }
    
    userID := h.getUserIDFromContext(c)
    if userID == 0 {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    
    course, err := h.courseService.PublishCourse(id, userID)
    if err != nil {
        h.handleError(c, err)
        return
    }
    
    c.JSON(http.StatusOK, course.ToResponse())
}

// Helper methods
func (h *CourseHandler) getIDFromParam(c *gin.Context) (int, error) {
    idStr := c.Param("id")
    return strconv.Atoi(idStr)
}

func (h *CourseHandler) getUserIDFromContext(c *gin.Context) int {
    userIDStr := c.GetHeader("X-User-ID")
    if userIDStr == "" {
        return 0
    }
    
    userID, err := strconv.Atoi(userIDStr)
    if err != nil {
        return 0
    }
    
    return userID
}

func (h *CourseHandler) handleError(c *gin.Context, err error) {
    message := err.Error()
    statusCode := http.StatusInternalServerError
    
    // Determine status code based on error message
    if strings.Contains(message, "not found") {
        statusCode = http.StatusNotFound
    } else if strings.Contains(message, "unauthorized") || strings.Contains(message, "not authorized") {
        statusCode = http.StatusForbidden
    } else if strings.Contains(message, "already exists") || 
              strings.Contains(message, "cannot") ||
              strings.Contains(message, "must be") ||
              strings.Contains(message, "required") {
        statusCode = http.StatusBadRequest
    }
    
    c.JSON(statusCode, gin.H{"error": message})
}
```

### Step 5: Create User Service Client

Create `internal/course/client/user_client.go`:

```go
package client

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "microservice-lms-learning/internal/shared/models"
)

// UserServiceClient handles communication with User Service
type UserServiceClient struct {
    baseURL string
    client  *http.Client
}

// NewUserServiceClient creates a new user service client
func NewUserServiceClient(baseURL string) *UserServiceClient {
    return &UserServiceClient{
        baseURL: baseURL,
        client: &http.Client{
            Timeout: 10 * time.Second,
        },
    }
}

// GetUser retrieves a user by ID
func (c *UserServiceClient) GetUser(id int) (*models.User, error) {
    url := fmt.Sprintf("%s/users/%d", c.baseURL, id)
    
    resp, err := c.client.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("user not found")
    }
    
    var user models.User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("failed to decode user response: %w", err)
    }
    
    return &user, nil
}

// IsInstructor checks if a user is an instructor
func (c *UserServiceClient) IsInstructor(userID int) (bool, error) {
    user, err := c.GetUser(userID)
    if err != nil {
        return false, err
    }
    
    return user.Role == models.RoleInstructor || user.Role == models.RoleAdmin, nil
}
```

### Step 6: Create Course Main

Create `cmd/course/main.go`:

```go
package main

import (
    "log"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "microservice-lms-learning/internal/course/client"
    "microservice-lms-learning/internal/course/handler"
    "microservice-lms-learning/internal/course/repository"
    "microservice-lms-learning/internal/course/service"
    "microservice-lms-learning/internal/shared/config"
    "microservice-lms-learning/internal/shared/database"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Load configuration
    cfg := config.Load()
    
    // Connect to database
    dbConfig := database.Config{
        Host:     cfg.Database.Host,
        Port:     cfg.Database.Port,
        User:     cfg.Database.User,
        Password: cfg.Database.Password,
        DBName:   cfg.Database.Name,
        SSLMode:  "disable",
    }
    
    dbConn, err := database.NewConnection(dbConfig)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer dbConn.Close()
    
    // Run migrations
    migrator := database.NewMigrator(dbConn.DB)
    if err := migrator.RunMigrations("./migrations"); err != nil {
        log.Fatalf("Failed to run migrations: %v", err)
    }
    
    // Initialize repository
    courseRepo := repository.NewCourseRepository(dbConn.DB)
    
    // Initialize clients
    userClient := client.NewUserServiceClient(cfg.Services.UserServiceURL)
    
    // Initialize service
    courseService := service.NewCourseService(courseRepo, userClient)
    
    // Initialize handler
    courseHandler := handler.NewCourseHandler(courseService)
    
    // Set Gin mode
    gin.SetMode(cfg.GinMode)
    
    // Create Gin router
    router := gin.Default()
    
    // Add middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    
    // Health check endpoint
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "status":  "healthy",
            "service": "course-service",
        })
    })
    
    // API routes
    api := router.Group("/api/v1")
    {
        // Course routes
        courses := api.Group("/courses")
        {
            courses.GET("", courseHandler.ListCourses)
            courses.POST("", courseHandler.CreateCourse)
            courses.GET("/:id", courseHandler.GetCourse)
            courses.PUT("/:id", courseHandler.UpdateCourse)
            courses.DELETE("/:id", courseHandler.DeleteCourse)
            courses.POST("/:id/publish", courseHandler.PublishCourse)
        }
    }
    
    // Start server
    port := ":" + cfg.Server.Port
    log.Printf("🚀 Starting Course Service on port %s", port)
    log.Printf("📊 Health check: http://localhost%s/health", port)
    log.Printf("📚 Courses API: http://localhost%s/api/v1/courses", port)
    
    if err := router.Run(port); err != nil {
        log.Fatalf("❌ Server failed to start: %v", err)
    }
}

// CORS middleware
func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-User-ID")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

### Step 7: Create Database Migration

Create `migrations/002_create_courses_table.sql`:

```sql
-- Create courses table
CREATE TABLE IF NOT EXISTS courses (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) UNIQUE NOT NULL,
    description TEXT NOT NULL,
    price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    instructor_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    published_at TIMESTAMP NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_courses_instructor_id ON courses(instructor_id);
CREATE INDEX IF NOT EXISTS idx_courses_status ON courses(status);
CREATE INDEX IF NOT EXISTS idx_courses_price ON courses(price);
CREATE INDEX IF NOT EXISTS idx_courses_created_at ON courses(created_at);
CREATE INDEX IF NOT EXISTS idx_courses_title ON courses(title);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_courses_instructor_status ON courses(instructor_id, status);
CREATE INDEX IF NOT EXISTS idx_courses_status_price ON courses(status, price);

-- Add constraints
ALTER TABLE courses ADD CONSTRAINT chk_courses_price CHECK (price >= 0);
ALTER TABLE courses ADD CONSTRAINT chk_courses_status CHECK (status IN ('draft', 'published', 'archived'));

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_courses_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for updated_at
CREATE TRIGGER trigger_update_courses_updated_at
    BEFORE UPDATE ON courses
    FOR EACH ROW
    EXECUTE FUNCTION update_courses_updated_at();

-- Insert sample data
INSERT INTO courses (title, description, price, instructor_id, status) VALUES
('Introduction to Go Programming', 'Learn the basics of Go programming language with hands-on examples and projects. This comprehensive course covers everything from basic syntax to advanced concepts.', 49.99, 1, 'published'),
('Advanced Microservices Architecture', 'Deep dive into microservices patterns, design principles, and best practices for building scalable distributed systems.', 99.99, 1, 'published'),
('Database Design Fundamentals', 'Master the art of database design, normalization, and optimization techniques for modern applications.', 79.99, 1, 'draft')
ON CONFLICT (title) DO NOTHING;
```

### Step 8: Update Configuration

Update `internal/shared/config/config.go` to include Course service port and Gin mode:

```go
// Add to Config struct
type Config struct {
    Database DatabaseConfig
    Server   ServerConfig
    JWT      JWTConfig
    Services ServicesConfig
    GinMode  string
}

// Add to Load function
Server: ServerConfig{
    Port: getEnv("COURSE_PORT", "8083"),
    Host: getEnv("COURSE_HOST", "localhost"),
},
GinMode: getEnv("GIN_MODE", "debug"),
```

### Step 9: Update Environment File

Update `.env`:

```bash
# Service Ports
COURSE_PORT=8083
COURSE_HOST=localhost

# Service URLs  
COURSE_SERVICE_URL=http://localhost:8083
```

### Step 10: Test Your Course Service

```bash
# Start Course Service
go run cmd/course/main.go

# Test endpoints
curl http://localhost:8083/health

# Create a course (requires auth)
curl -X POST http://localhost:8083/api/v1/courses \
  -H "Content-Type: application/json" \
  -H "X-User-ID: 1" \
  -d '{
    "title": "Test Course",
    "description": "This is a test course with detailed description that meets the minimum length requirement.",
    "price": 29.99
  }'

# List courses
curl "http://localhost:8083/api/v1/courses?page=1&page_size=10"

# Get a specific course
curl http://localhost:8083/api/v1/courses/1

# Update a course
curl -X PUT http://localhost:8083/api/v1/courses/1 \
  -H "Content-Type: application/json" \
  -H "X-User-ID: 1" \
  -d '{
    "title": "Updated Course Title",
    "price": 39.99
  }'

# Publish a course
curl -X POST http://localhost:8083/api/v1/courses/1/publish \
  -H "X-User-ID: 1"
```

## 🎯 Learning Objectives Check

After completing this exercise, you should understand:

- [ ] How to implement business logic in microservices
- [ ] How to enforce business rules and authorization
- [ ] How to implement CRUD operations with validation
- [ ] How to handle pagination and filtering
- [ ] How to integrate services with HTTP clients
- [ ] How to structure service layers and repositories
- [ ] How to handle errors gracefully

## 🚀 Next Steps

1. **Add Event Publishing** - Publish course lifecycle events
2. **Add Caching** - Implement Redis caching for course data
3. **Add Search** - Implement full-text search for courses
4. **Add Categories** - Add course categorization
5. **Add Testing** - Write comprehensive business logic tests

## 🤔 Questions to Answer

1. What are business rules and how do we enforce them?
2. How do we handle authorization in microservices?
3. What patterns help us structure service layers?
4. How do we implement pagination efficiently?
5. How do services communicate with each other?

## 🎉 Congratulations!

You've built a complete Course Service with business logic! This service demonstrates:

**What you've learned:**
- Business logic patterns and validation
- Repository and service layer patterns
- Authorization and access control
- Pagination and filtering implementation
- Service-to-service communication
- Error handling and HTTP responses

**Next lesson**: We'll build the Enrollment Service to handle student-course relationships!

Keep practicing and don't hesitate to ask questions! 🚀
