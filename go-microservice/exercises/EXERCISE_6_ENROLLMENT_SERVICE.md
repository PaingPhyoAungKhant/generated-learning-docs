# 🎯 Exercise 6: Build Enrollment Service with Event-Driven Architecture

## 🎯 Goal

Build the **Enrollment Service** - the event-driven core of your LMS with:
- **Database per Service**: Own dedicated PostgreSQL database (`enrollment_db`)
- Redis event publishing and consumption
- Enrollment business logic and validation
- Event-driven communication with other services
- Saga pattern for distributed transactions
- Circuit breaker for resilience

## 📋 What You'll Build

A complete Enrollment Service that:
- **Connects to its own PostgreSQL database** (`enrollment_db` on port 5435)
- **Manages enrollment data independently** (no shared database)
- Manages user-course enrollments
- Publishes events for enrollment lifecycle
- Handles enrollment progress tracking
- Integrates with Course and User services via HTTP
- Provides event-driven communication patterns

## 🗄️ Database per Service Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                Enrollment Service Architecture                  │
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
- ✅ **Data Ownership**: Enrollment Service owns all enrollment data
- ✅ **Independent Scaling**: Scale enrollment database separately
- ✅ **Fault Isolation**: Enrollment database failure doesn't affect other services
- ✅ **Schema Evolution**: Change enrollment schema without affecting other services
- ✅ **Service Communication**: HTTP calls to User and Course services for validation
- ✅ **Event-Driven**: Redis events for loose coupling between services

## 🚀 Step-by-Step Instructions

### Step 1: Create Enrollment Models

Create `internal/shared/models/enrollment.go`:

```go
package models

import (
    "time"
)

// EnrollmentStatus represents the status of an enrollment
type EnrollmentStatus string

const (
    StatusActive    EnrollmentStatus = "active"
    StatusCompleted EnrollmentStatus = "completed"
    StatusCancelled EnrollmentStatus = "cancelled"
    StatusPaused    EnrollmentStatus = "paused"
)

// Enrollment represents an enrollment entity
type Enrollment struct {
    ID          int              `json:"id" db:"id"`
    UserID      int              `json:"user_id" db:"user_id"`
    CourseID    int              `json:"course_id" db:"course_id"`
    Status      EnrollmentStatus `json:"status" db:"status"`
    Progress    int              `json:"progress" db:"progress"`
    EnrolledAt  time.Time        `json:"enrolled_at" db:"enrolled_at"`
    CompletedAt *time.Time       `json:"completed_at,omitempty" db:"completed_at"`
    Metadata    map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
}

// CreateEnrollmentRequest represents the request to create an enrollment
type CreateEnrollmentRequest struct {
    UserID   int                    `json:"user_id" binding:"required"`
    CourseID int                    `json:"course_id" binding:"required"`
    Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// UpdateEnrollmentRequest represents the request to update an enrollment
type UpdateEnrollmentRequest struct {
    Status   *EnrollmentStatus      `json:"status,omitempty"`
    Progress *int                   `json:"progress,omitempty"`
    Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// EnrollmentFilters represents filters for enrollment queries
type EnrollmentFilters struct {
    UserID   *int              `json:"user_id,omitempty"`
    CourseID *int              `json:"course_id,omitempty"`
    Status   *EnrollmentStatus `json:"status,omitempty"`
}

// EnrollmentResponse represents the response for enrollment operations
type EnrollmentResponse struct {
    ID          int              `json:"id"`
    UserID      int              `json:"user_id"`
    CourseID    int              `json:"course_id"`
    Status      EnrollmentStatus `json:"status"`
    Progress    int              `json:"progress"`
    EnrolledAt  time.Time        `json:"enrolled_at"`
    CompletedAt *time.Time       `json:"completed_at,omitempty"`
    Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// ToResponse converts Enrollment to EnrollmentResponse
func (e *Enrollment) ToResponse() *EnrollmentResponse {
    return &EnrollmentResponse{
        ID:          e.ID,
        UserID:      e.UserID,
        CourseID:    e.CourseID,
        Status:      e.Status,
        Progress:    e.Progress,
        EnrolledAt:  e.EnrolledAt,
        CompletedAt: e.CompletedAt,
        Metadata:    e.Metadata,
    }
}
```

### Step 2: Create Event Models

Create `internal/shared/models/events.go`:

```go
package models

import (
    "time"
)

// Event represents a domain event
type Event struct {
    ID            string                 `json:"id"`
    Type          string                 `json:"type"`
    Data          interface{}            `json:"data"`
    Timestamp     time.Time              `json:"timestamp"`
    CorrelationID string                 `json:"correlation_id"`
    Metadata      map[string]interface{} `json:"metadata"`
}

// EnrollmentCreatedEvent represents an enrollment created event
type EnrollmentCreatedEvent struct {
    EnrollmentID int       `json:"enrollment_id"`
    UserID       int       `json:"user_id"`
    CourseID     int       `json:"course_id"`
    EnrolledAt   time.Time `json:"enrolled_at"`
}

// EnrollmentCompletedEvent represents an enrollment completed event
type EnrollmentCompletedEvent struct {
    EnrollmentID int       `json:"enrollment_id"`
    UserID       int       `json:"user_id"`
    CourseID     int       `json:"course_id"`
    CompletedAt  time.Time `json:"completed_at"`
    Progress     int       `json:"progress"`
}

// EnrollmentProgressUpdatedEvent represents an enrollment progress updated event
type EnrollmentProgressUpdatedEvent struct {
    EnrollmentID int `json:"enrollment_id"`
    UserID       int `json:"user_id"`
    CourseID     int `json:"course_id"`
    Progress     int `json:"progress"`
    UpdatedAt    time.Time `json:"updated_at"`
}

// EnrollmentCancelledEvent represents an enrollment cancelled event
type EnrollmentCancelledEvent struct {
    EnrollmentID int       `json:"enrollment_id"`
    UserID       int       `json:"user_id"`
    CourseID     int       `json:"course_id"`
    CancelledAt  time.Time `json:"cancelled_at"`
    Reason       string    `json:"reason"`
}
```

### Step 3: Create Event Publisher

Create `internal/enrollment/events/event_publisher.go`:

```go
package events

import (
    "context"
    "encoding/json"
    "time"

    "github.com/google/uuid"
    "github.com/redis/go-redis/v9"
    "microservice-lms-learning/internal/shared/models"
)

// EventPublisher handles publishing events to Redis
type EventPublisher struct {
    redisClient *redis.Client
}

// NewEventPublisher creates a new event publisher
func NewEventPublisher(redisClient *redis.Client) *EventPublisher {
    return &EventPublisher{
        redisClient: redisClient,
    }
}

// Publish publishes an event to Redis
func (p *EventPublisher) Publish(ctx context.Context, eventType string, data interface{}) error {
    event := models.Event{
        ID:            uuid.New().String(),
        Type:          eventType,
        Data:          data,
        Timestamp:     time.Now(),
        CorrelationID: uuid.New().String(),
        Metadata: map[string]interface{}{
            "service": "enrollment-service",
            "version": "1.0.0",
        },
    }

    eventData, err := json.Marshal(event)
    if err != nil {
        return err
    }

    return p.redisClient.Publish(ctx, "enrollment-events", eventData).Err()
}

// PublishEnrollmentCreated publishes an enrollment created event
func (p *EventPublisher) PublishEnrollmentCreated(ctx context.Context, event models.EnrollmentCreatedEvent) error {
    return p.Publish(ctx, "enrollment.created", event)
}

// PublishEnrollmentCompleted publishes an enrollment completed event
func (p *EventPublisher) PublishEnrollmentCompleted(ctx context.Context, event models.EnrollmentCompletedEvent) error {
    return p.Publish(ctx, "enrollment.completed", event)
}

// PublishEnrollmentProgressUpdated publishes an enrollment progress updated event
func (p *EventPublisher) PublishEnrollmentProgressUpdated(ctx context.Context, event models.EnrollmentProgressUpdatedEvent) error {
    return p.Publish(ctx, "enrollment.progress_updated", event)
}

// PublishEnrollmentCancelled publishes an enrollment cancelled event
func (p *EventPublisher) PublishEnrollmentCancelled(ctx context.Context, event models.EnrollmentCancelledEvent) error {
    return p.Publish(ctx, "enrollment.cancelled", event)
}
```

### Step 4: Create Enrollment Repository

Create `internal/enrollment/repository/enrollment_repository.go`:

```go
package repository

import (
    "database/sql"
    "time"

    "microservice-lms-learning/internal/shared/models"
)

// EnrollmentRepository handles enrollment data operations
type EnrollmentRepository struct {
    db *sql.DB
}

// NewEnrollmentRepository creates a new enrollment repository
func NewEnrollmentRepository(db *sql.DB) *EnrollmentRepository {
    return &EnrollmentRepository{
        db: db,
    }
}

// CreateEnrollment creates a new enrollment
func (r *EnrollmentRepository) CreateEnrollment(req *models.CreateEnrollmentRequest) (*models.Enrollment, error) {
    query := `
        INSERT INTO enrollments (user_id, course_id, status, progress, enrolled_at, metadata)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id, user_id, course_id, status, progress, enrolled_at, completed_at, metadata
    `
    
    enrollment := &models.Enrollment{
        UserID:     req.UserID,
        CourseID:   req.CourseID,
        Status:     models.StatusActive,
        Progress:   0,
        EnrolledAt: time.Now(),
        Metadata:   req.Metadata,
    }
    
    var metadataJSON sql.NullString
    if enrollment.Metadata != nil {
        metadataBytes, _ := json.Marshal(enrollment.Metadata)
        metadataJSON = sql.NullString{String: string(metadataBytes), Valid: true}
    }
    
    err := r.db.QueryRow(
        query,
        enrollment.UserID,
        enrollment.CourseID,
        enrollment.Status,
        enrollment.Progress,
        enrollment.EnrolledAt,
        metadataJSON,
    ).Scan(
        &enrollment.ID,
        &enrollment.UserID,
        &enrollment.CourseID,
        &enrollment.Status,
        &enrollment.Progress,
        &enrollment.EnrolledAt,
        &enrollment.CompletedAt,
        &metadataJSON,
    )
    
    if err != nil {
        return nil, err
    }
    
    // Parse metadata
    if metadataJSON.Valid {
        json.Unmarshal([]byte(metadataJSON.String), &enrollment.Metadata)
    }
    
    return enrollment, nil
}

// GetEnrollmentByID gets an enrollment by ID
func (r *EnrollmentRepository) GetEnrollmentByID(id int) (*models.Enrollment, error) {
    query := `
        SELECT id, user_id, course_id, status, progress, enrolled_at, completed_at, metadata
        FROM enrollments
        WHERE id = $1
    `
    
    enrollment := &models.Enrollment{}
    var metadataJSON sql.NullString
    
    err := r.db.QueryRow(query, id).Scan(
        &enrollment.ID,
        &enrollment.UserID,
        &enrollment.CourseID,
        &enrollment.Status,
        &enrollment.Progress,
        &enrollment.EnrolledAt,
        &enrollment.CompletedAt,
        &metadataJSON,
    )
    
    if err != nil {
        return nil, err
    }
    
    // Parse metadata
    if metadataJSON.Valid {
        json.Unmarshal([]byte(metadataJSON.String), &enrollment.Metadata)
    }
    
    return enrollment, nil
}

// UpdateEnrollment updates an enrollment
func (r *EnrollmentRepository) UpdateEnrollment(id int, req *models.UpdateEnrollmentRequest) (*models.Enrollment, error) {
    // Build dynamic query
    setParts := []string{}
    args := []interface{}{}
    argIndex := 1
    
    if req.Status != nil {
        setParts = append(setParts, fmt.Sprintf("status = $%d", argIndex))
        args = append(args, *req.Status)
        argIndex++
    }
    
    if req.Progress != nil {
        setParts = append(setParts, fmt.Sprintf("progress = $%d", argIndex))
        args = append(args, *req.Progress)
        argIndex++
    }
    
    if req.Metadata != nil {
        setParts = append(setParts, fmt.Sprintf("metadata = $%d", argIndex))
        metadataBytes, _ := json.Marshal(req.Metadata)
        args = append(args, string(metadataBytes))
        argIndex++
    }
    
    if len(setParts) == 0 {
        return r.GetEnrollmentByID(id)
    }
    
    // Add completed_at if status is completed
    if req.Status != nil && *req.Status == models.StatusCompleted {
        setParts = append(setParts, fmt.Sprintf("completed_at = $%d", argIndex))
        args = append(args, time.Now())
        argIndex++
    }
    
    query := fmt.Sprintf(`
        UPDATE enrollments
        SET %s
        WHERE id = $%d
        RETURNING id, user_id, course_id, status, progress, enrolled_at, completed_at, metadata
    `, strings.Join(setParts, ", "), argIndex)
    
    args = append(args, id)
    
    enrollment := &models.Enrollment{}
    var metadataJSON sql.NullString
    
    err := r.db.QueryRow(query, args...).Scan(
        &enrollment.ID,
        &enrollment.UserID,
        &enrollment.CourseID,
        &enrollment.Status,
        &enrollment.Progress,
        &enrollment.EnrolledAt,
        &enrollment.CompletedAt,
        &metadataJSON,
    )
    
    if err != nil {
        return nil, err
    }
    
    // Parse metadata
    if metadataJSON.Valid {
        json.Unmarshal([]byte(metadataJSON.String), &enrollment.Metadata)
    }
    
    return enrollment, nil
}

// ListEnrollments lists enrollments with filters and pagination
func (r *EnrollmentRepository) ListEnrollments(filters models.EnrollmentFilters, pagination models.PaginationParams) ([]*models.Enrollment, int, error) {
    // Build WHERE clause
    whereParts := []string{}
    args := []interface{}{}
    argIndex := 1
    
    if filters.UserID != nil {
        whereParts = append(whereParts, fmt.Sprintf("user_id = $%d", argIndex))
        args = append(args, *filters.UserID)
        argIndex++
    }
    
    if filters.CourseID != nil {
        whereParts = append(whereParts, fmt.Sprintf("course_id = $%d", argIndex))
        args = append(args, *filters.CourseID)
        argIndex++
    }
    
    if filters.Status != nil {
        whereParts = append(whereParts, fmt.Sprintf("status = $%d", argIndex))
        args = append(args, *filters.Status)
        argIndex++
    }
    
    whereClause := ""
    if len(whereParts) > 0 {
        whereClause = "WHERE " + strings.Join(whereParts, " AND ")
    }
    
    // Count total
    countQuery := fmt.Sprintf("SELECT COUNT(*) FROM enrollments %s", whereClause)
    var total int
    err := r.db.QueryRow(countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, err
    }
    
    // Get enrollments
    query := fmt.Sprintf(`
        SELECT id, user_id, course_id, status, progress, enrolled_at, completed_at, metadata
        FROM enrollments
        %s
        ORDER BY enrolled_at DESC
        LIMIT $%d OFFSET $%d
    `, whereClause, argIndex, argIndex+1)
    
    args = append(args, pagination.PageSize, (pagination.Page-1)*pagination.PageSize)
    
    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    
    var enrollments []*models.Enrollment
    for rows.Next() {
        enrollment := &models.Enrollment{}
        var metadataJSON sql.NullString
        
        err := rows.Scan(
            &enrollment.ID,
            &enrollment.UserID,
            &enrollment.CourseID,
            &enrollment.Status,
            &enrollment.Progress,
            &enrollment.EnrolledAt,
            &enrollment.CompletedAt,
            &metadataJSON,
        )
        
        if err != nil {
            return nil, 0, err
        }
        
        // Parse metadata
        if metadataJSON.Valid {
            json.Unmarshal([]byte(metadataJSON.String), &enrollment.Metadata)
        }
        
        enrollments = append(enrollments, enrollment)
    }
    
    return enrollments, total, nil
}

// DeleteEnrollment deletes an enrollment
func (r *EnrollmentRepository) DeleteEnrollment(id int) error {
    query := "DELETE FROM enrollments WHERE id = $1"
    _, err := r.db.Exec(query, id)
    return err
}

// CheckEnrollmentExists checks if an enrollment exists
func (r *EnrollmentRepository) CheckEnrollmentExists(userID, courseID int) (bool, error) {
    query := "SELECT COUNT(*) FROM enrollments WHERE user_id = $1 AND course_id = $2"
    var count int
    err := r.db.QueryRow(query, userID, courseID).Scan(&count)
    return count > 0, err
}
```

### Step 5: Create Service Clients

Create `internal/enrollment/client/course_client.go`:

```go
package client

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

// CourseClient handles communication with Course Service
type CourseClient struct {
    baseURL    string
    httpClient *http.Client
}

// NewCourseClient creates a new course client
func NewCourseClient(baseURL string) *CourseClient {
    return &CourseClient{
        baseURL: baseURL,
        httpClient: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

// Course represents a course from Course Service
type Course struct {
    ID                int     `json:"id"`
    Title             string  `json:"title"`
    Description       string  `json:"description"`
    Status            string  `json:"status"`
    MaxEnrollments    int     `json:"max_enrollments"`
    CurrentEnrollments int    `json:"current_enrollments"`
    Price             float64 `json:"price"`
}

// GetCourse gets a course by ID
func (c *CourseClient) GetCourse(courseID int) (*Course, error) {
    url := fmt.Sprintf("%s/api/v1/courses/%d", c.baseURL, courseID)
    
    resp, err := c.httpClient.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("course service returned status %d", resp.StatusCode)
    }
    
    var course Course
    if err := json.NewDecoder(resp.Body).Decode(&course); err != nil {
        return nil, err
    }
    
    return &course, nil
}

// ValidateCourseAvailability validates if a course is available for enrollment
func (c *CourseClient) ValidateCourseAvailability(courseID int) error {
    course, err := c.GetCourse(courseID)
    if err != nil {
        return err
    }
    
    if course.Status != "published" {
        return fmt.Errorf("course is not available for enrollment")
    }
    
    if course.MaxEnrollments > 0 && course.CurrentEnrollments >= course.MaxEnrollments {
        return fmt.Errorf("course enrollment limit reached")
    }
    
    return nil
}
```

### Step 6: Create Enrollment Service

Create `internal/enrollment/service/enrollment_service.go`:

```go
package service

import (
    "context"
    "errors"
    "fmt"
    "time"

    "microservice-lms-learning/internal/enrollment/client"
    "microservice-lms-learning/internal/enrollment/events"
    "microservice-lms-learning/internal/enrollment/repository"
    "microservice-lms-learning/internal/shared/models"
)

// EnrollmentService handles enrollment business logic
type EnrollmentService struct {
    repository     *repository.EnrollmentRepository
    courseClient   *client.CourseClient
    eventPublisher *events.EventPublisher
}

// NewEnrollmentService creates a new enrollment service
func NewEnrollmentService(
    repository *repository.EnrollmentRepository,
    courseClient *client.CourseClient,
    eventPublisher *events.EventPublisher,
) *EnrollmentService {
    return &EnrollmentService{
        repository:     repository,
        courseClient:   courseClient,
        eventPublisher: eventPublisher,
    }
}

// CreateEnrollment creates a new enrollment
func (s *EnrollmentService) CreateEnrollment(ctx context.Context, req *models.CreateEnrollmentRequest) (*models.Enrollment, error) {
    // Validate request
    if err := s.validateCreateRequest(req); err != nil {
        return nil, err
    }
    
    // Check if enrollment already exists
    exists, err := s.repository.CheckEnrollmentExists(req.UserID, req.CourseID)
    if err != nil {
        return nil, err
    }
    
    if exists {
        return nil, errors.New("user is already enrolled in this course")
    }
    
    // Validate course availability
    if err := s.courseClient.ValidateCourseAvailability(req.CourseID); err != nil {
        return nil, err
    }
    
    // Create enrollment
    enrollment, err := s.repository.CreateEnrollment(req)
    if err != nil {
        return nil, err
    }
    
    // Publish event
    event := models.EnrollmentCreatedEvent{
        EnrollmentID: enrollment.ID,
        UserID:       enrollment.UserID,
        CourseID:     enrollment.CourseID,
        EnrolledAt:   enrollment.EnrolledAt,
    }
    
    if err := s.eventPublisher.PublishEnrollmentCreated(ctx, event); err != nil {
        // Log error but don't fail the operation
        fmt.Printf("Failed to publish enrollment created event: %v\n", err)
    }
    
    return enrollment, nil
}

// GetEnrollment gets an enrollment by ID
func (s *EnrollmentService) GetEnrollment(id int) (*models.Enrollment, error) {
    return s.repository.GetEnrollmentByID(id)
}

// UpdateEnrollment updates an enrollment
func (s *EnrollmentService) UpdateEnrollment(ctx context.Context, id int, req *models.UpdateEnrollmentRequest) (*models.Enrollment, error) {
    // Get existing enrollment
    enrollment, err := s.repository.GetEnrollmentByID(id)
    if err != nil {
        return nil, err
    }
    
    // Validate update request
    if err := s.validateUpdateRequest(req); err != nil {
        return nil, err
    }
    
    // Update enrollment
    updatedEnrollment, err := s.repository.UpdateEnrollment(id, req)
    if err != nil {
        return nil, err
    }
    
    // Publish appropriate events
    if req.Status != nil {
        switch *req.Status {
        case models.StatusCompleted:
            event := models.EnrollmentCompletedEvent{
                EnrollmentID: updatedEnrollment.ID,
                UserID:       updatedEnrollment.UserID,
                CourseID:     updatedEnrollment.CourseID,
                CompletedAt:  *updatedEnrollment.CompletedAt,
                Progress:     updatedEnrollment.Progress,
            }
            s.eventPublisher.PublishEnrollmentCompleted(ctx, event)
        case models.StatusCancelled:
            event := models.EnrollmentCancelledEvent{
                EnrollmentID: updatedEnrollment.ID,
                UserID:       updatedEnrollment.UserID,
                CourseID:     updatedEnrollment.CourseID,
                CancelledAt:  time.Now(),
                Reason:       "User cancelled enrollment",
            }
            s.eventPublisher.PublishEnrollmentCancelled(ctx, event)
        }
    }
    
    if req.Progress != nil {
        event := models.EnrollmentProgressUpdatedEvent{
            EnrollmentID: updatedEnrollment.ID,
            UserID:       updatedEnrollment.UserID,
            CourseID:     updatedEnrollment.CourseID,
            Progress:     *req.Progress,
            UpdatedAt:    time.Now(),
        }
        s.eventPublisher.PublishEnrollmentProgressUpdated(ctx, event)
    }
    
    return updatedEnrollment, nil
}

// ListEnrollments lists enrollments with filters and pagination
func (s *EnrollmentService) ListEnrollments(filters models.EnrollmentFilters, pagination models.PaginationParams) ([]*models.Enrollment, int, error) {
    return s.repository.ListEnrollments(filters, pagination)
}

// DeleteEnrollment deletes an enrollment
func (s *EnrollmentService) DeleteEnrollment(ctx context.Context, id int) error {
    // Get enrollment first
    enrollment, err := s.repository.GetEnrollmentByID(id)
    if err != nil {
        return err
    }
    
    // Delete enrollment
    if err := s.repository.DeleteEnrollment(id); err != nil {
        return err
    }
    
    // Publish cancellation event
    event := models.EnrollmentCancelledEvent{
        EnrollmentID: enrollment.ID,
        UserID:       enrollment.UserID,
        CourseID:     enrollment.CourseID,
        CancelledAt:  time.Now(),
        Reason:       "Enrollment deleted",
    }
    
    s.eventPublisher.PublishEnrollmentCancelled(ctx, event)
    
    return nil
}

// Validate create request
func (s *EnrollmentService) validateCreateRequest(req *models.CreateEnrollmentRequest) error {
    if req.UserID <= 0 {
        return errors.New("user ID is required")
    }
    
    if req.CourseID <= 0 {
        return errors.New("course ID is required")
    }
    
    return nil
}

// Validate update request
func (s *EnrollmentService) validateUpdateRequest(req *models.UpdateEnrollmentRequest) error {
    if req.Progress != nil && (*req.Progress < 0 || *req.Progress > 100) {
        return errors.New("progress must be between 0 and 100")
    }
    
    return nil
}
```

### Step 7: Create Enrollment Handler

Create `internal/enrollment/handler/enrollment_handler.go`:

```go
package handler

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "microservice-lms-learning/internal/enrollment/service"
    "microservice-lms-learning/internal/shared/models"
)

// EnrollmentHandler handles HTTP requests for enrollment operations
type EnrollmentHandler struct {
    enrollmentService *service.EnrollmentService
}

// NewEnrollmentHandler creates a new enrollment handler
func NewEnrollmentHandler(enrollmentService *service.EnrollmentService) *EnrollmentHandler {
    return &EnrollmentHandler{
        enrollmentService: enrollmentService,
    }
}

// CreateEnrollment handles enrollment creation
func (h *EnrollmentHandler) CreateEnrollment(c *gin.Context) {
    var req models.CreateEnrollmentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    enrollment, err := h.enrollmentService.CreateEnrollment(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, enrollment.ToResponse())
}

// GetEnrollment handles getting an enrollment by ID
func (h *EnrollmentHandler) GetEnrollment(c *gin.Context) {
    id, err := h.getIDFromParam(c)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid enrollment ID"})
        return
    }
    
    enrollment, err := h.enrollmentService.GetEnrollment(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Enrollment not found"})
        return
    }
    
    c.JSON(http.StatusOK, enrollment.ToResponse())
}

// UpdateEnrollment handles updating an enrollment
func (h *EnrollmentHandler) UpdateEnrollment(c *gin.Context) {
    id, err := h.getIDFromParam(c)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid enrollment ID"})
        return
    }
    
    var req models.UpdateEnrollmentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }
    
    enrollment, err := h.enrollmentService.UpdateEnrollment(c.Request.Context(), id, &req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, enrollment.ToResponse())
}

// ListEnrollments handles listing enrollments with filters and pagination
func (h *EnrollmentHandler) ListEnrollments(c *gin.Context) {
    // Parse filters
    filters := models.EnrollmentFilters{}
    
    if userIDStr := c.Query("user_id"); userIDStr != "" {
        if userID, err := strconv.Atoi(userIDStr); err == nil {
            filters.UserID = &userID
        }
    }
    
    if courseIDStr := c.Query("course_id"); courseIDStr != "" {
        if courseID, err := strconv.Atoi(courseIDStr); err == nil {
            filters.CourseID = &courseID
        }
    }
    
    if status := c.Query("status"); status != "" {
        enrollmentStatus := models.EnrollmentStatus(status)
        filters.Status = &enrollmentStatus
    }
    
    // Parse pagination
    pagination := models.PaginationParams{
        Page:     1,
        PageSize: 10,
    }
    
    if pageStr := c.Query("page"); pageStr != "" {
        if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
            pagination.Page = page
        }
    }
    
    if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
        if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 {
            pagination.PageSize = pageSize
        }
    }
    
    enrollments, total, err := h.enrollmentService.ListEnrollments(filters, pagination)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    response := gin.H{
        "enrollments": enrollments,
        "total":       total,
        "page":        pagination.Page,
        "page_size":   pagination.PageSize,
    }
    
    c.JSON(http.StatusOK, response)
}

// DeleteEnrollment handles deleting an enrollment
func (h *EnrollmentHandler) DeleteEnrollment(c *gin.Context) {
    id, err := h.getIDFromParam(c)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid enrollment ID"})
        return
    }
    
    if err := h.enrollmentService.DeleteEnrollment(c.Request.Context(), id); err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Enrollment not found"})
        return
    }
    
    c.Status(http.StatusNoContent)
}

// Helper method to get ID from URL parameter
func (h *EnrollmentHandler) getIDFromParam(c *gin.Context) (int, error) {
    idStr := c.Param("id")
    return strconv.Atoi(idStr)
}
```

### Step 8: Create Enrollment Main

Create `cmd/enrollment/main.go`:

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "github.com/redis/go-redis/v9"
    "microservice-lms-learning/internal/enrollment/client"
    "microservice-lms-learning/internal/enrollment/events"
    "microservice-lms-learning/internal/enrollment/handler"
    "microservice-lms-learning/internal/enrollment/repository"
    "microservice-lms-learning/internal/enrollment/service"
    "microservice-lms-learning/internal/shared/config"
    "microservice-lms-learning/internal/shared/database"
    "microservice-lms-learning/internal/shared/middleware"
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
    
    // Connect to Redis
    redisClient := redis.NewClient(&redis.Options{
        Addr:     cfg.Redis.Addr,
        Password: cfg.Redis.Password,
        DB:       cfg.Redis.DB,
    })
    
    // Test Redis connection
    ctx := context.Background()
    if err := redisClient.Ping(ctx).Err(); err != nil {
        log.Fatalf("Failed to connect to Redis: %v", err)
    }
    
    // Initialize repository
    enrollmentRepo := repository.NewEnrollmentRepository(dbConn.DB)
    
    // Initialize clients
    courseClient := client.NewCourseClient(cfg.Services.CourseServiceURL)
    
    // Initialize event publisher
    eventPublisher := events.NewEventPublisher(redisClient)
    
    // Initialize service
    enrollmentService := service.NewEnrollmentService(
        enrollmentRepo,
        courseClient,
        eventPublisher,
    )
    
    // Initialize handler
    enrollmentHandler := handler.NewEnrollmentHandler(enrollmentService)
    
    // Set Gin mode
    gin.SetMode(cfg.GinMode)
    
    // Create Gin router
    router := gin.Default()
    
    // Add middleware
    router.Use(middleware.Logger())
    router.Use(middleware.CORS())
    router.Use(gin.Recovery())
    
    // Health check endpoint
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "status":  "healthy",
            "service": "enrollment-service",
        })
    })
    
    // API routes
    api := router.Group("/api/v1")
    {
        // Enrollment routes
        enrollments := api.Group("/enrollments")
        {
            enrollments.GET("", enrollmentHandler.ListEnrollments)
            enrollments.POST("", enrollmentHandler.CreateEnrollment)
            enrollments.GET("/:id", enrollmentHandler.GetEnrollment)
            enrollments.PUT("/:id", enrollmentHandler.UpdateEnrollment)
            enrollments.DELETE("/:id", enrollmentHandler.DeleteEnrollment)
        }
    }
    
    // Start server
    port := ":" + cfg.Server.Port
    log.Printf("🚀 Starting Enrollment Service on port %s", port)
    log.Printf("📊 Health check: http://localhost%s/health", port)
    log.Printf("🎓 Enrollments API: http://localhost%s/api/v1/enrollments", port)
    
    if err := router.Run(port); err != nil {
        log.Fatalf("❌ Server failed to start: %v", err)
    }
}
```

### Step 9: Update Configuration

Update `internal/shared/config/config.go` to include Redis and Enrollment service:

```go
// Add to Config struct
type Config struct {
    Database DatabaseConfig
    Server   ServerConfig
    JWT      JWTConfig
    Services ServicesConfig
    Redis    RedisConfig
    GinMode  string
}

// Add RedisConfig
type RedisConfig struct {
    Addr     string
    Password string
    DB       int
}

// Add to ServicesConfig
type ServicesConfig struct {
    AuthServiceURL       string
    UserServiceURL       string
    CourseServiceURL     string
    EnrollmentServiceURL string
    ContentServiceURL    string
}

// Update Load function
func Load() *Config {
    return &Config{
        Database: DatabaseConfig{
            Host:     getEnv("DB_HOST", "localhost"),
            Port:     getEnv("DB_PORT", "5432"),
            User:     getEnv("DB_USER", "postgres"),
            Password: getEnv("DB_PASSWORD", "password"),
            Name:     getEnv("DB_NAME", "lms_db"),
        },
        Server: ServerConfig{
            Port: getEnv("ENROLLMENT_PORT", "8084"),
            Host: getEnv("ENROLLMENT_HOST", "localhost"),
        },
        JWT: JWTConfig{
            Secret: getEnv("JWT_SECRET", "your-secret-key"),
            Expiry: getEnv("JWT_EXPIRY", "24h"),
        },
        Services: ServicesConfig{
            AuthServiceURL:       getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
            UserServiceURL:       getEnv("USER_SERVICE_URL", "http://localhost:8082"),
            CourseServiceURL:     getEnv("COURSE_SERVICE_URL", "http://localhost:8083"),
            EnrollmentServiceURL: getEnv("ENROLLMENT_SERVICE_URL", "http://localhost:8084"),
            ContentServiceURL:    getEnv("CONTENT_SERVICE_URL", "http://localhost:8085"),
        },
        Redis: RedisConfig{
            Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
            Password: getEnv("REDIS_PASSWORD", ""),
            DB:       getEnvAsInt("REDIS_DB", 0),
        },
        GinMode: getEnv("GIN_MODE", "debug"),
    }
}
```

### Step 10: Update Environment File

Update `.env`:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=lms_db

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-here
JWT_EXPIRY=24h

# Service Ports
GATEWAY_PORT=8080
AUTH_PORT=8081
USER_PORT=8082
COURSE_PORT=8083
ENROLLMENT_PORT=8084
CONTENT_PORT=8085

# Service URLs
AUTH_SERVICE_URL=http://localhost:8081
USER_SERVICE_URL=http://localhost:8082
COURSE_SERVICE_URL=http://localhost:8083
ENROLLMENT_SERVICE_URL=http://localhost:8084
CONTENT_SERVICE_URL=http://localhost:8085

# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# Environment
GIN_MODE=debug
```

### Step 11: Test Your Enrollment Service

```bash
# Start Enrollment Service
go run cmd/enrollment/main.go

# Test endpoints
curl http://localhost:8084/health

# Create an enrollment
curl -X POST http://localhost:8084/api/v1/enrollments \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "course_id": 1,
    "metadata": {
      "source": "web",
      "campaign": "summer2024"
    }
  }'

# List enrollments
curl "http://localhost:8084/api/v1/enrollments?user_id=1&page=1&page_size=10"

# Get a specific enrollment
curl http://localhost:8084/api/v1/enrollments/1

# Update enrollment progress
curl -X PUT http://localhost:8084/api/v1/enrollments/1 \
  -H "Content-Type: application/json" \
  -d '{
    "progress": 50
  }'

# Complete enrollment
curl -X PUT http://localhost:8084/api/v1/enrollments/1 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "completed"
  }'
```

## 🎯 Learning Objectives Check

After completing this exercise, you should understand:

- ✅ **Event-Driven Architecture** - How services communicate through events
- ✅ **Redis Integration** - Using Redis for event publishing and messaging
- ✅ **Business Logic Patterns** - Validation, error handling, and business rules
- ✅ **Service Communication** - HTTP clients for service-to-service calls
- ✅ **Event Publishing** - Publishing domain events for other services
- ✅ **Repository Pattern** - Data access layer with proper error handling
- ✅ **Gin Framework** - HTTP handlers, middleware, and routing
- ✅ **Configuration Management** - Environment variables and service configuration

## 🚀 Next Steps

You've now built the core microservices of your LMS:
- ✅ **API Gateway** - Request routing and orchestration
- ✅ **Auth Service** - Authentication and JWT management
- ✅ **User Service** - User management and profiles
- ✅ **Course Service** - Course management and business logic
- ✅ **Enrollment Service** - Enrollment management with events

Next, you'll learn about:
- **Content Service** - Lesson and content management
- **Docker Containerization** - Packaging services for deployment
- **Kubernetes Deployment** - Orchestrating services in production
- **Monitoring and Observability** - Tracking service health and performance
