# 🚀 Microservice Implementation Guide

## 📋 Overview

This guide provides a step-by-step implementation of the microservice architecture based on the database design analysis. We'll build each service with proper separation of concerns, event-driven communication, and database per service pattern.

## 🏗️ Architecture Implementation

### 🎯 **Service Boundaries & Responsibilities**

```
┌─────────────────────────────────────────────────────────────────┐
│                    Microservice Architecture                    │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   User      │ │   Course    │ │ Enrollment  │
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ • Auth      │ │ • Courses   │ │ • Enrollments│
│ • Profiles  │ │ • Modules   │ │ • Progress  │
│ • Roles     │ │ • Content   │ │ • Analytics │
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
│ • Media     │ │ • Sessions  │ │ • Events    │
│ • Files     │ │ • Recordings│ │ • Emails    │
│ • Storage   │ │ • Scheduling│ │ • SMS       │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🔧 Implementation Steps

### Step 1: Project Structure Setup

```
microservice-lms/
├── cmd/
│   ├── user-service/
│   ├── course-service/
│   ├── enrollment-service/
│   ├── content-service/
│   ├── virtual-classroom-service/
│   ├── notification-service/
│   └── api-gateway/
├── internal/
│   ├── user/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── events/
│   ├── course/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── events/
│   ├── enrollment/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── events/
│   ├── content/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── events/
│   ├── virtual-classroom/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── events/
│   ├── notification/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── events/
│   └── shared/
│       ├── events/
│       ├── database/
│       ├── middleware/
│       ├── models/
│       └── utils/
├── migrations/
│   ├── user-service/
│   ├── course-service/
│   ├── enrollment-service/
│   ├── content-service/
│   ├── virtual-classroom-service/
│   └── notification-service/
├── k8s/
├── scripts/
└── docker-compose.yml
```

### Step 2: Shared Components

#### Event Bus Implementation

```go
// internal/shared/events/event_bus.go
package events

import (
    "context"
    "encoding/json"
    "log"
    "time"

    "github.com/redis/go-redis/v9"
)

type EventBus interface {
    Publish(ctx context.Context, event Event) error
    Subscribe(ctx context.Context, eventType string, handler EventHandler) error
}

type Event struct {
    ID        string                 `json:"id"`
    Type      string                 `json:"type"`
    Data      map[string]interface{} `json:"data"`
    Timestamp time.Time              `json:"timestamp"`
    Source    string                 `json:"source"`
}

type EventHandler func(ctx context.Context, event Event) error

type RedisEventBus struct {
    client *redis.Client
}

func NewRedisEventBus(client *redis.Client) *RedisEventBus {
    return &RedisEventBus{client: client}
}

func (e *RedisEventBus) Publish(ctx context.Context, event Event) error {
    event.ID = generateID()
    event.Timestamp = time.Now()
    
    data, err := json.Marshal(event)
    if err != nil {
        return err
    }
    
    return e.client.Publish(ctx, event.Type, data).Err()
}

func (e *RedisEventBus) Subscribe(ctx context.Context, eventType string, handler EventHandler) error {
    pubsub := e.client.Subscribe(ctx, eventType)
    
    go func() {
        defer pubsub.Close()
        
        for {
            select {
            case <-ctx.Done():
                return
            case msg := <-pubsub.Channel():
                var event Event
                if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
                    log.Printf("Error unmarshaling event: %v", err)
                    continue
                }
                
                if err := handler(ctx, event); err != nil {
                    log.Printf("Error handling event: %v", err)
                }
            }
        }
    }()
    
    return nil
}

func generateID() string {
    return fmt.Sprintf("%d", time.Now().UnixNano())
}
```

#### Event Types

```go
// internal/shared/events/event_types.go
package events

const (
    // User Events
    EventTypeUserCreated     = "user.created"
    EventTypeUserUpdated     = "user.updated"
    EventTypeUserDeleted     = "user.deleted"
    EventTypeUserActivated   = "user.activated"
    EventTypeUserDeactivated = "user.deactivated"
    
    // Course Events
    EventTypeCourseCreated      = "course.created"
    EventTypeCourseUpdated      = "course.updated"
    EventTypeCourseDeleted      = "course.deleted"
    EventTypeCoursePublished    = "course.published"
    EventTypeCourseOfferingCreated = "course.offering.created"
    
    // Enrollment Events
    EventTypeEnrollmentCreated  = "enrollment.created"
    EventTypeEnrollmentUpdated  = "enrollment.updated"
    EventTypeEnrollmentCompleted = "enrollment.completed"
    EventTypeProgressUpdated    = "progress.updated"
    
    // Content Events
    EventTypeContentCreated     = "content.created"
    EventTypeContentUpdated     = "content.updated"
    EventTypeContentPublished   = "content.published"
    
    // Virtual Classroom Events
    EventTypeClassroomCreated   = "classroom.created"
    EventTypeClassroomStarted   = "classroom.started"
    EventTypeClassroomEnded     = "classroom.ended"
    EventTypeAttendanceRecorded = "attendance.recorded"
    
    // Notification Events
    EventTypeNotificationSent   = "notification.sent"
    EventTypeNotificationRead   = "notification.read"
)
```

### Step 3: User Service Implementation

#### User Service Structure

```go
// internal/user/service/user_service.go
package service

import (
    "context"
    "fmt"
    "time"

    "golang.org/x/crypto/bcrypt"
    "microservice-lms-learning/internal/shared/events"
    "microservice-lms-learning/internal/user/repository"
)

type UserService struct {
    userRepo  *repository.UserRepository
    eventBus  events.EventBus
}

func NewUserService(userRepo *repository.UserRepository, eventBus events.EventBus) *UserService {
    return &UserService{
        userRepo: userRepo,
        eventBus: eventBus,
    }
}

func (s *UserService) CreateUser(ctx context.Context, req *CreateUserRequest) (*User, error) {
    // Validate input
    if err := s.validateCreateUserRequest(req); err != nil {
        return nil, err
    }
    
    // Check if user already exists
    if _, err := s.userRepo.GetByEmail(ctx, req.Email); err == nil {
        return nil, fmt.Errorf("user with email %s already exists", req.Email)
    }
    
    if _, err := s.userRepo.GetByUsername(ctx, req.Username); err == nil {
        return nil, fmt.Errorf("user with username %s already exists", req.Username)
    }
    
    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, fmt.Errorf("failed to hash password: %w", err)
    }
    
    // Create user
    user := &User{
        Username:     req.Username,
        Email:        req.Email,
        PasswordHash: string(hashedPassword),
        FirstName:    req.FirstName,
        LastName:     req.LastName,
        Role:         req.Role,
        IsActive:     true,
        CreatedAt:    time.Now(),
        UpdatedAt:    time.Now(),
    }
    
    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    
    // Publish event
    event := events.Event{
        Type: events.EventTypeUserCreated,
        Data: map[string]interface{}{
            "user_id":  user.ID,
            "email":    user.Email,
            "username": user.Username,
            "role":     user.Role,
        },
        Source: "user-service",
    }
    
    if err := s.eventBus.Publish(ctx, event); err != nil {
        log.Printf("Failed to publish user created event: %v", err)
    }
    
    return user, nil
}

func (s *UserService) GetUser(ctx context.Context, id int) (*User, error) {
    return s.userRepo.GetByID(ctx, id)
}

func (s *UserService) UpdateUser(ctx context.Context, id int, req *UpdateUserRequest) (*User, error) {
    // Get existing user
    user, err := s.userRepo.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }
    
    // Update fields if provided
    if req.Username != nil {
        if existingUser, err := s.userRepo.GetByUsername(ctx, *req.Username); err == nil && existingUser.ID != id {
            return nil, fmt.Errorf("username %s is already taken", *req.Username)
        }
        user.Username = *req.Username
    }
    
    if req.Email != nil {
        if existingUser, err := s.userRepo.GetByEmail(ctx, *req.Email); err == nil && existingUser.ID != id {
            return nil, fmt.Errorf("email %s is already taken", *req.Email)
        }
        user.Email = *req.Email
    }
    
    if req.FirstName != nil {
        user.FirstName = *req.FirstName
    }
    
    if req.LastName != nil {
        user.LastName = *req.LastName
    }
    
    if req.Role != nil {
        if !req.Role.IsValid() {
            return nil, fmt.Errorf("invalid role: %s", *req.Role)
        }
        user.Role = *req.Role
    }
    
    if req.IsActive != nil {
        user.IsActive = *req.IsActive
    }
    
    user.UpdatedAt = time.Now()
    
    // Update in database
    if err := s.userRepo.Update(ctx, user); err != nil {
        return nil, err
    }
    
    // Publish event
    event := events.Event{
        Type: events.EventTypeUserUpdated,
        Data: map[string]interface{}{
            "user_id": user.ID,
            "changes": req,
        },
        Source: "user-service",
    }
    
    if err := s.eventBus.Publish(ctx, event); err != nil {
        log.Printf("Failed to publish user updated event: %v", err)
    }
    
    return user, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id int) error {
    // Check if user exists
    user, err := s.userRepo.GetByID(ctx, id)
    if err != nil {
        return err
    }
    
    // Delete user
    if err := s.userRepo.Delete(ctx, id); err != nil {
        return err
    }
    
    // Publish event
    event := events.Event{
        Type: events.EventTypeUserDeleted,
        Data: map[string]interface{}{
            "user_id": user.ID,
            "email":   user.Email,
        },
        Source: "user-service",
    }
    
    if err := s.eventBus.Publish(ctx, event); err != nil {
        log.Printf("Failed to publish user deleted event: %v", err)
    }
    
    return nil
}

func (s *UserService) validateCreateUserRequest(req *CreateUserRequest) error {
    if req.Username == "" {
        return fmt.Errorf("username is required")
    }
    if req.Email == "" {
        return fmt.Errorf("email is required")
    }
    if req.Password == "" {
        return fmt.Errorf("password is required")
    }
    if req.FirstName == "" {
        return fmt.Errorf("first name is required")
    }
    if req.LastName == "" {
        return fmt.Errorf("last name is required")
    }
    if !req.Role.IsValid() {
        return fmt.Errorf("invalid role: %s", req.Role)
    }
    return nil
}
```

#### User Repository

```go
// internal/user/repository/user_repository.go
package repository

import (
    "context"
    "database/sql"
    "fmt"
    "time"

    "microservice-lms-learning/internal/user/models"
)

type UserRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
    query := `
        INSERT INTO users (username, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id
    `
    
    err := r.db.QueryRowContext(ctx, query,
        user.Username, user.Email, user.PasswordHash, user.FirstName, user.LastName,
        user.Role, user.IsActive, user.CreatedAt, user.UpdatedAt,
    ).Scan(&user.ID)
    
    if err != nil {
        return fmt.Errorf("failed to create user: %w", err)
    }
    
    return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
    query := `
        SELECT id, username, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
        FROM users WHERE id = $1
    `
    
    user := &models.User{}
    err := r.db.QueryRowContext(ctx, query, id).Scan(
        &user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName,
        &user.LastName, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("user not found")
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    return user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
    query := `
        SELECT id, username, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
        FROM users WHERE email = $1
    `
    
    user := &models.User{}
    err := r.db.QueryRowContext(ctx, query, email).Scan(
        &user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName,
        &user.LastName, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("user not found")
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    return user, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
    query := `
        SELECT id, username, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
        FROM users WHERE username = $1
    `
    
    user := &models.User{}
    err := r.db.QueryRowContext(ctx, query, username).Scan(
        &user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName,
        &user.LastName, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("user not found")
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    return user, nil
}

func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
    query := `
        UPDATE users 
        SET username = $2, email = $3, password_hash = $4, first_name = $5, last_name = $6, 
            role = $7, is_active = $8, updated_at = $9
        WHERE id = $1
    `
    
    result, err := r.db.ExecContext(ctx, query,
        user.ID, user.Username, user.Email, user.PasswordHash, user.FirstName,
        user.LastName, user.Role, user.IsActive, user.UpdatedAt,
    )
    
    if err != nil {
        return fmt.Errorf("failed to update user: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("user not found")
    }
    
    return nil
}

func (r *UserRepository) Delete(ctx context.Context, id int) error {
    query := `DELETE FROM users WHERE id = $1`
    
    result, err := r.db.ExecContext(ctx, query, id)
    if err != nil {
        return fmt.Errorf("failed to delete user: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("user not found")
    }
    
    return nil
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]*models.User, error) {
    query := `
        SELECT id, username, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
        FROM users 
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `
    
    rows, err := r.db.QueryContext(ctx, query, limit, offset)
    if err != nil {
        return nil, fmt.Errorf("failed to list users: %w", err)
    }
    defer rows.Close()
    
    var users []*models.User
    for rows.Next() {
        user := &models.User{}
        err := rows.Scan(
            &user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.FirstName,
            &user.LastName, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan user: %w", err)
        }
        users = append(users, user)
    }
    
    return users, rows.Err()
}

func (r *UserRepository) Count(ctx context.Context) (int, error) {
    query := `SELECT COUNT(*) FROM users`
    
    var count int
    err := r.db.QueryRowContext(ctx, query).Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to count users: %w", err)
    }
    
    return count, nil
}
```

### Step 4: Course Service Implementation

#### Course Service

```go
// internal/course/service/course_service.go
package service

import (
    "context"
    "fmt"
    "time"

    "microservice-lms-learning/internal/shared/events"
    "microservice-lms-learning/internal/course/repository"
)

type CourseService struct {
    courseRepo   *repository.CourseRepository
    offeringRepo *repository.OfferingRepository
    moduleRepo   *repository.ModuleRepository
    eventBus     events.EventBus
}

func NewCourseService(
    courseRepo *repository.CourseRepository,
    offeringRepo *repository.OfferingRepository,
    moduleRepo *repository.ModuleRepository,
    eventBus events.EventBus,
) *CourseService {
    return &CourseService{
        courseRepo:   courseRepo,
        offeringRepo: offeringRepo,
        moduleRepo:   moduleRepo,
        eventBus:     eventBus,
    }
}

func (s *CourseService) CreateCourse(ctx context.Context, req *CreateCourseRequest) (*Course, error) {
    // Validate input
    if err := s.validateCreateCourseRequest(req); err != nil {
        return nil, err
    }
    
    // Create course
    course := &Course{
        Name:             req.Name,
        Description:      req.Description,
        Price:            req.Price,
        Status:           "draft",
        Level:            req.Level,
        Thumbnail:        req.Thumbnail,
        DurationWeeks:    req.DurationWeeks,
        LearningOutcomes: req.LearningOutcomes,
        InstructorID:     req.InstructorID,
        CreatedAt:        time.Now(),
        UpdatedAt:        time.Now(),
    }
    
    if err := s.courseRepo.Create(ctx, course); err != nil {
        return nil, fmt.Errorf("failed to create course: %w", err)
    }
    
    // Publish event
    event := events.Event{
        Type: events.EventTypeCourseCreated,
        Data: map[string]interface{}{
            "course_id":     course.ID,
            "title":         course.Name,
            "instructor_id": course.InstructorID,
        },
        Source: "course-service",
    }
    
    if err := s.eventBus.Publish(ctx, event); err != nil {
        log.Printf("Failed to publish course created event: %v", err)
    }
    
    return course, nil
}

func (s *CourseService) CreateCourseOffering(ctx context.Context, req *CreateCourseOfferingRequest) (*CourseOffering, error) {
    // Validate course exists
    course, err := s.courseRepo.GetByID(ctx, req.CourseID)
    if err != nil {
        return nil, fmt.Errorf("course not found: %w", err)
    }
    
    // Create course offering
    offering := &CourseOffering{
        Name:           req.Name,
        StartDate:      req.StartDate,
        EndDate:        req.EndDate,
        Capacity:       req.Capacity,
        MeetingDays:    req.MeetingDays,
        MeetingTime:    req.MeetingTime,
        DeliveryFormat: req.DeliveryFormat,
        Status:         "scheduled",
        CourseID:       req.CourseID,
        InstructorID:   course.InstructorID,
        CreatedAt:      time.Now(),
        UpdatedAt:      time.Now(),
    }
    
    if err := s.offeringRepo.Create(ctx, offering); err != nil {
        return nil, fmt.Errorf("failed to create course offering: %w", err)
    }
    
    // Publish event
    event := events.Event{
        Type: events.EventTypeCourseOfferingCreated,
        Data: map[string]interface{}{
            "offering_id":   offering.ID,
            "course_id":     offering.CourseID,
            "start_date":    offering.StartDate,
            "capacity":      offering.Capacity,
        },
        Source: "course-service",
    }
    
    if err := s.eventBus.Publish(ctx, event); err != nil {
        log.Printf("Failed to publish course offering created event: %v", err)
    }
    
    return offering, nil
}

func (s *CourseService) validateCreateCourseRequest(req *CreateCourseRequest) error {
    if req.Name == "" {
        return fmt.Errorf("course name is required")
    }
    if req.Description == "" {
        return fmt.Errorf("course description is required")
    }
    if req.InstructorID <= 0 {
        return fmt.Errorf("instructor ID is required")
    }
    if req.Price < 0 {
        return fmt.Errorf("price cannot be negative")
    }
    return nil
}
```

### Step 5: Enrollment Service Implementation

#### Enrollment Service

```go
// internal/enrollment/service/enrollment_service.go
package service

import (
    "context"
    "fmt"
    "time"

    "microservice-lms-learning/internal/shared/events"
    "microservice-lms-learning/internal/enrollment/repository"
)

type EnrollmentService struct {
    enrollmentRepo *repository.EnrollmentRepository
    analyticsRepo  *repository.AnalyticsRepository
    eventBus       events.EventBus
}

func NewEnrollmentService(
    enrollmentRepo *repository.EnrollmentRepository,
    analyticsRepo *repository.AnalyticsRepository,
    eventBus events.EventBus,
) *EnrollmentService {
    return &EnrollmentService{
        enrollmentRepo: enrollmentRepo,
        analyticsRepo:  analyticsRepo,
        eventBus:       eventBus,
    }
}

func (s *EnrollmentService) EnrollStudent(ctx context.Context, req *EnrollRequest) (*Enrollment, error) {
    // Validate input
    if err := s.validateEnrollRequest(req); err != nil {
        return nil, err
    }
    
    // Check if already enrolled
    if _, err := s.enrollmentRepo.GetByStudentAndOffering(ctx, req.StudentID, req.CourseOfferingID); err == nil {
        return nil, fmt.Errorf("student is already enrolled in this course offering")
    }
    
    // Create enrollment
    enrollment := &Enrollment{
        StudentID:         req.StudentID,
        CourseOfferingID:  req.CourseOfferingID,
        EnrollmentDate:    time.Now(),
        Status:            "enrolled",
        ProgressPercentage: 0.00,
        CreatedAt:         time.Now(),
        UpdatedAt:         time.Now(),
    }
    
    if err := s.enrollmentRepo.Create(ctx, enrollment); err != nil {
        return nil, fmt.Errorf("failed to create enrollment: %w", err)
    }
    
    // Create analytics record
    analytics := &EnrollmentAnalytics{
        EnrollmentID:      enrollment.ID,
        LastAccessed:      time.Now(),
        TimeSpentMinutes:  0,
        LessonsCompleted:  0,
        QuizScores:        make(map[string]float64),
        CreatedAt:         time.Now(),
        UpdatedAt:         time.Now(),
    }
    
    if err := s.analyticsRepo.Create(ctx, analytics); err != nil {
        log.Printf("Failed to create analytics record: %v", err)
    }
    
    // Publish event
    event := events.Event{
        Type: events.EventTypeEnrollmentCreated,
        Data: map[string]interface{}{
            "enrollment_id":      enrollment.ID,
            "student_id":         enrollment.StudentID,
            "course_offering_id": enrollment.CourseOfferingID,
            "enrollment_date":    enrollment.EnrollmentDate,
        },
        Source: "enrollment-service",
    }
    
    if err := s.eventBus.Publish(ctx, event); err != nil {
        log.Printf("Failed to publish enrollment created event: %v", err)
    }
    
    return enrollment, nil
}

func (s *EnrollmentService) UpdateProgress(ctx context.Context, enrollmentID int, progress float64) error {
    // Get enrollment
    enrollment, err := s.enrollmentRepo.GetByID(ctx, enrollmentID)
    if err != nil {
        return err
    }
    
    // Validate progress
    if progress < 0 || progress > 100 {
        return fmt.Errorf("progress must be between 0 and 100")
    }
    
    // Update progress
    enrollment.ProgressPercentage = progress
    enrollment.UpdatedAt = time.Now()
    
    if progress >= 100 {
        enrollment.Status = "completed"
        enrollment.CompletionDate = &enrollment.UpdatedAt
    }
    
    if err := s.enrollmentRepo.Update(ctx, enrollment); err != nil {
        return fmt.Errorf("failed to update enrollment: %w", err)
    }
    
    // Publish event
    event := events.Event{
        Type: events.EventTypeProgressUpdated,
        Data: map[string]interface{}{
            "enrollment_id": enrollment.ID,
            "student_id":    enrollment.StudentID,
            "progress":      progress,
        },
        Source: "enrollment-service",
    }
    
    if err := s.eventBus.Publish(ctx, event); err != nil {
        log.Printf("Failed to publish progress updated event: %v", err)
    }
    
    return nil
}

func (s *EnrollmentService) validateEnrollRequest(req *EnrollRequest) error {
    if req.StudentID <= 0 {
        return fmt.Errorf("student ID is required")
    }
    if req.CourseOfferingID <= 0 {
        return fmt.Errorf("course offering ID is required")
    }
    return nil
}
```

### Step 6: Event Handlers

#### User Service Event Handlers

```go
// internal/user/events/event_handlers.go
package events

import (
    "context"
    "log"

    "microservice-lms-learning/internal/shared/events"
    "microservice-lms-learning/internal/user/service"
)

type EventHandlers struct {
    userService *service.UserService
}

func NewEventHandlers(userService *service.UserService) *EventHandlers {
    return &EventHandlers{
        userService: userService,
    }
}

func (h *EventHandlers) HandleUserEvents(ctx context.Context, event events.Event) error {
    switch event.Type {
    case events.EventTypeUserCreated:
        return h.handleUserCreated(ctx, event)
    case events.EventTypeUserUpdated:
        return h.handleUserUpdated(ctx, event)
    case events.EventTypeUserDeleted:
        return h.handleUserDeleted(ctx, event)
    default:
        log.Printf("Unknown event type: %s", event.Type)
        return nil
    }
}

func (h *EventHandlers) handleUserCreated(ctx context.Context, event events.Event) error {
    log.Printf("User created event received: %+v", event.Data)
    // Handle user created event (e.g., send welcome email)
    return nil
}

func (h *EventHandlers) handleUserUpdated(ctx context.Context, event events.Event) error {
    log.Printf("User updated event received: %+v", event.Data)
    // Handle user updated event (e.g., update caches)
    return nil
}

func (h *EventHandlers) handleUserDeleted(ctx context.Context, event events.Event) error {
    log.Printf("User deleted event received: %+v", event.Data)
    // Handle user deleted event (e.g., cleanup related data)
    return nil
}
```

### Step 7: API Gateway Implementation

#### API Gateway

```go
// cmd/api-gateway/main.go
package main

import (
    "log"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "microservice-lms-learning/internal/gateway/handler"
    "microservice-lms-learning/internal/gateway/middleware"
    "microservice-lms-learning/internal/gateway/proxy"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Set Gin mode
    gin.SetMode(gin.ReleaseMode)
    
    // Create Gin router
    router := gin.Default()
    
    // Add middleware
    router.Use(middleware.CORS())
    router.Use(middleware.Logger())
    router.Use(middleware.Recovery())
    router.Use(middleware.RateLimit())
    
    // Health check
    router.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "status":  "healthy",
            "service": "api-gateway",
            "time":    time.Now(),
        })
    })
    
    // Initialize proxy
    proxy := proxy.NewProxy()
    
    // Initialize handler
    gatewayHandler := handler.NewGatewayHandler(proxy)
    
    // API routes
    api := router.Group("/api/v1")
    {
        // User routes
        users := api.Group("/users")
        {
            users.GET("", gatewayHandler.ProxyToService("user-service"))
            users.POST("", gatewayHandler.ProxyToService("user-service"))
            users.GET("/:id", gatewayHandler.ProxyToService("user-service"))
            users.PUT("/:id", gatewayHandler.ProxyToService("user-service"))
            users.DELETE("/:id", gatewayHandler.ProxyToService("user-service"))
        }
        
        // Course routes
        courses := api.Group("/courses")
        {
            courses.GET("", gatewayHandler.ProxyToService("course-service"))
            courses.POST("", gatewayHandler.ProxyToService("course-service"))
            courses.GET("/:id", gatewayHandler.ProxyToService("course-service"))
            courses.PUT("/:id", gatewayHandler.ProxyToService("course-service"))
            courses.DELETE("/:id", gatewayHandler.ProxyToService("course-service"))
        }
        
        // Enrollment routes
        enrollments := api.Group("/enrollments")
        {
            enrollments.GET("", gatewayHandler.ProxyToService("enrollment-service"))
            enrollments.POST("", gatewayHandler.ProxyToService("enrollment-service"))
            enrollments.GET("/:id", gatewayHandler.ProxyToService("enrollment-service"))
            enrollments.PUT("/:id", gatewayHandler.ProxyToService("enrollment-service"))
        }
    }
    
    // Start server
    port := ":8080"
    log.Printf("🚀 Starting API Gateway on port %s", port)
    log.Printf("📊 Health check: http://localhost%s/health", port)
    log.Printf("🌐 API: http://localhost%s/api/v1", port)
    
    if err := router.Run(port); err != nil {
        log.Fatalf("❌ Server failed to start: %v", err)
    }
}
```

### Step 8: Docker Compose Configuration

```yaml
# docker-compose.yml
version: '3.8'

services:
  # Redis for Event Bus
  redis:
    image: redis:7-alpine
    container_name: lms-redis
    ports:
      - "6379:6379"
    networks:
      - lms-network

  # PostgreSQL for User Service
  postgres-user:
    image: postgres:15-alpine
    container_name: lms-postgres-user
    environment:
      POSTGRES_DB: user_service_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    ports:
      - "5432:5432"
    volumes:
      - postgres_user_data:/var/lib/postgresql/data
    networks:
      - lms-network

  # PostgreSQL for Course Service
  postgres-course:
    image: postgres:15-alpine
    container_name: lms-postgres-course
    environment:
      POSTGRES_DB: course_service_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    ports:
      - "5433:5432"
    volumes:
      - postgres_course_data:/var/lib/postgresql/data
    networks:
      - lms-network

  # PostgreSQL for Enrollment Service
  postgres-enrollment:
    image: postgres:15-alpine
    container_name: lms-postgres-enrollment
    environment:
      POSTGRES_DB: enrollment_service_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    ports:
      - "5434:5432"
    volumes:
      - postgres_enrollment_data:/var/lib/postgresql/data
    networks:
      - lms-network

  # User Service
  user-service:
    build: .
    container_name: lms-user-service
    command: ["./user-service"]
    environment:
      DB_HOST: postgres-user
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: password
      DB_NAME: user_service_db
      REDIS_HOST: redis
      REDIS_PORT: 6379
      USER_PORT: 8081
      GIN_MODE: release
    ports:
      - "8081:8081"
    depends_on:
      - postgres-user
      - redis
    networks:
      - lms-network
    restart: unless-stopped

  # Course Service
  course-service:
    build: .
    container_name: lms-course-service
    command: ["./course-service"]
    environment:
      DB_HOST: postgres-course
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: password
      DB_NAME: course_service_db
      REDIS_HOST: redis
      REDIS_PORT: 6379
      COURSE_PORT: 8082
      GIN_MODE: release
    ports:
      - "8082:8082"
    depends_on:
      - postgres-course
      - redis
    networks:
      - lms-network
    restart: unless-stopped

  # Enrollment Service
  enrollment-service:
    build: .
    container_name: lms-enrollment-service
    command: ["./enrollment-service"]
    environment:
      DB_HOST: postgres-enrollment
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: password
      DB_NAME: enrollment_service_db
      REDIS_HOST: redis
      REDIS_PORT: 6379
      ENROLLMENT_PORT: 8083
      GIN_MODE: release
    ports:
      - "8083:8083"
    depends_on:
      - postgres-enrollment
      - redis
    networks:
      - lms-network
    restart: unless-stopped

  # API Gateway
  api-gateway:
    build: .
    container_name: lms-api-gateway
    command: ["./api-gateway"]
    environment:
      GATEWAY_PORT: 8080
      USER_SERVICE_URL: http://user-service:8081
      COURSE_SERVICE_URL: http://course-service:8082
      ENROLLMENT_SERVICE_URL: http://enrollment-service:8083
      GIN_MODE: release
    ports:
      - "8080:8080"
    depends_on:
      - user-service
      - course-service
      - enrollment-service
    networks:
      - lms-network
    restart: unless-stopped

volumes:
  postgres_user_data:
  postgres_course_data:
  postgres_enrollment_data:

networks:
  lms-network:
    driver: bridge
```

## 🚀 Deployment Commands

### Start All Services

```bash
# Start all services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f
```

### Run Migrations

```bash
# Run migrations for each service
./scripts/run-microservice-migrations.sh
```

### Test Services

```bash
# Test API Gateway
curl http://localhost:8080/health

# Test User Service
curl http://localhost:8080/api/v1/users

# Test Course Service
curl http://localhost:8080/api/v1/courses
```

## 📊 Benefits of This Implementation

### 1. **Service Independence**
- Each service has its own database
- Independent deployment and scaling
- Technology diversity per service

### 2. **Event-Driven Communication**
- Loose coupling between services
- Asynchronous communication
- Event sourcing capabilities

### 3. **Scalability**
- Horizontal scaling per service
- Load balancing
- Database optimization per service

### 4. **Maintainability**
- Clear service boundaries
- Independent testing
- Easier debugging and monitoring

This implementation provides a solid foundation for a scalable, maintainable microservice architecture that can evolve independently while maintaining data consistency through event-driven communication.
