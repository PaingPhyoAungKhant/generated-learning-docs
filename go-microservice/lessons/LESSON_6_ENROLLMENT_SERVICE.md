# 📚 Lesson 6: Enrollment Service & Event-Driven Architecture

## 🎯 Learning Objectives

By the end of this lesson, you will:

- Understand **Event-Driven Architecture** patterns
- Learn **Redis** for event messaging and caching
- Build an **Enrollment Service** with business logic
- Implement **event publishing** and **event handling**
- Understand **eventual consistency** in microservices
- Learn **Saga pattern** for distributed transactions
- Master **service-to-service communication** patterns

## 🔄 Event-Driven Architecture Deep Dive

### What is Event-Driven Architecture?

**Event-Driven Architecture (EDA)** is a design pattern where services communicate through events rather than direct API calls. This creates loose coupling and better scalability.

**Key Benefits:**

- ✅ **Loose Coupling** - Services don't need to know about each other
- ✅ **Scalability** - Services can scale independently
- ✅ **Resilience** - If one service is down, others continue working
- ✅ **Flexibility** - Easy to add new services that react to events
- ✅ **Audit Trail** - All events are logged for debugging

### Event Flow in Our LMS

```
┌─────────────────────────────────────────────────────────────────┐
│                    Event Flow Example                          │
└─────────────────────────────────────────────────────────────────┘

1. User enrolls in course
   ↓
2. Enrollment Service publishes "enrollment.created" event
   ↓
3. Multiple services react:
   ├── Course Service: Update enrollment count
   ├── User Service: Update user's enrolled courses
   ├── Notification Service: Send welcome email
   └── Analytics Service: Track enrollment metrics
```

## 🗄️ Redis as Event Bus

### Redis Pub/Sub Pattern

Redis provides a **Publish/Subscribe** mechanism perfect for event-driven architecture:

```go
// Publisher (Enrollment Service)
func (s *EnrollmentService) CreateEnrollment(req *CreateEnrollmentRequest) (*Enrollment, error) {
    // Create enrollment in database
    enrollment, err := s.repository.CreateEnrollment(req)
    if err != nil {
        return nil, err
    }
    
    // Publish event
    event := Event{
        Type:      "enrollment.created",
        Data:      enrollment,
        Timestamp: time.Now(),
    }
    
    s.eventPublisher.Publish("enrollments", event)
    
    return enrollment, nil
}

// Subscriber (Course Service)
func (s *CourseService) handleEnrollmentCreated(event Event) {
    enrollment := event.Data.(Enrollment)
    
    // Update course enrollment count
    s.repository.IncrementEnrollmentCount(enrollment.CourseID)
    
    // Update course popularity metrics
    s.updateCourseMetrics(enrollment.CourseID)
}
```

### Redis Streams for Reliable Messaging

For production systems, Redis Streams provide better reliability:

```go
// Publisher
func (s *EnrollmentService) publishEvent(event Event) error {
    return s.redisClient.XAdd(ctx, &redis.XAddArgs{
        Stream: "enrollment-events",
        Values: map[string]interface{}{
            "type":      event.Type,
            "data":      event.Data,
            "timestamp": event.Timestamp,
        },
    }).Err()
}

// Consumer
func (s *CourseService) consumeEvents() {
    for {
        streams, err := s.redisClient.XRead(ctx, &redis.XReadArgs{
            Streams: []string{"enrollment-events", "$"},
            Count:   10,
            Block:   time.Second,
        }).Result()
        
        if err != nil {
            continue
        }
        
        for _, stream := range streams {
            for _, message := range stream.Messages {
                s.processEvent(message)
            }
        }
    }
}
```

## 🏗️ Enrollment Service Architecture

### Service Responsibilities

The **Enrollment Service** manages the relationship between users and courses:

- **Core Functions:**
  - Create enrollments
  - Track enrollment progress
  - Handle enrollment status changes
  - Manage enrollment metadata

- **Business Rules:**
  - Prevent duplicate enrollments
  - Validate course availability
  - Check user eligibility
  - Handle payment processing

- **Event Publishing:**
  - `enrollment.created`
  - `enrollment.completed`
  - `enrollment.cancelled`
  - `enrollment.progress_updated`

### Database Design

```sql
-- Enrollments table
CREATE TABLE enrollments (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    course_id INTEGER NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    progress INTEGER NOT NULL DEFAULT 0,
    enrolled_at TIMESTAMP NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP,
    metadata JSONB,
    UNIQUE(user_id, course_id)
);

-- Enrollment events table (for audit)
CREATE TABLE enrollment_events (
    id SERIAL PRIMARY KEY,
    enrollment_id INTEGER NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    event_data JSONB NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

## 🔄 Event Patterns

### 1. **Event Sourcing**

Store all state changes as events:

```go
type EnrollmentEvent struct {
    ID        int       `json:"id"`
    Type      string    `json:"type"`
    Data      EventData `json:"data"`
    Timestamp time.Time `json:"timestamp"`
}

type EventData struct {
    UserID    int    `json:"user_id"`
    CourseID  int    `json:"course_id"`
    Status    string `json:"status"`
    Progress  int    `json:"progress"`
    Metadata  map[string]interface{} `json:"metadata"`
}
```

### 2. **CQRS (Command Query Responsibility Segregation)**

Separate read and write operations:

```go
// Command side (writes)
type EnrollmentCommandService struct {
    repository EnrollmentRepository
    eventBus   EventBus
}

func (s *EnrollmentCommandService) CreateEnrollment(cmd CreateEnrollmentCommand) error {
    // Validate command
    if err := s.validateCommand(cmd); err != nil {
        return err
    }
    
    // Create enrollment
    enrollment := &Enrollment{
        UserID:   cmd.UserID,
        CourseID: cmd.CourseID,
        Status:   "active",
    }
    
    if err := s.repository.Save(enrollment); err != nil {
        return err
    }
    
    // Publish event
    event := EnrollmentCreatedEvent{
        EnrollmentID: enrollment.ID,
        UserID:       enrollment.UserID,
        CourseID:     enrollment.CourseID,
        Timestamp:    time.Now(),
    }
    
    return s.eventBus.Publish("enrollment.created", event)
}

// Query side (reads)
type EnrollmentQueryService struct {
    readModel EnrollmentReadModel
}

func (s *EnrollmentQueryService) GetUserEnrollments(userID int) ([]EnrollmentView, error) {
    return s.readModel.GetByUserID(userID)
}
```

### 3. **Saga Pattern**

Handle distributed transactions:

```go
type EnrollmentSaga struct {
    steps []SagaStep
}

type SagaStep struct {
    Name        string
    Execute     func() error
    Compensate  func() error
}

func (s *EnrollmentSaga) Execute() error {
    executedSteps := []SagaStep{}
    
    for _, step := range s.steps {
        if err := step.Execute(); err != nil {
            // Compensate for executed steps
            for i := len(executedSteps) - 1; i >= 0; i-- {
                executedSteps[i].Compensate()
            }
            return err
        }
        executedSteps = append(executedSteps, step)
    }
    
    return nil
}
```

## 🔧 Service Integration Patterns

### 1. **Event-Driven Communication**

```go
// Enrollment Service publishes event
func (s *EnrollmentService) CompleteEnrollment(enrollmentID int) error {
    enrollment, err := s.repository.GetByID(enrollmentID)
    if err != nil {
        return err
    }
    
    enrollment.Status = "completed"
    enrollment.CompletedAt = time.Now()
    
    if err := s.repository.Update(enrollment); err != nil {
        return err
    }
    
    // Publish completion event
    event := EnrollmentCompletedEvent{
        EnrollmentID: enrollment.ID,
        UserID:       enrollment.UserID,
        CourseID:     enrollment.CourseID,
        CompletedAt:  enrollment.CompletedAt,
    }
    
    return s.eventBus.Publish("enrollment.completed", event)
}

// Course Service reacts to event
func (s *CourseService) HandleEnrollmentCompleted(event EnrollmentCompletedEvent) error {
    // Update course completion statistics
    return s.repository.IncrementCompletionCount(event.CourseID)
}

// User Service reacts to event
func (s *UserService) HandleEnrollmentCompleted(event EnrollmentCompletedEvent) error {
    // Update user's completed courses
    return s.repository.AddCompletedCourse(event.UserID, event.CourseID)
}
```

### 2. **Request-Response Communication**

For synchronous operations:

```go
// Enrollment Service calls Course Service
func (s *EnrollmentService) ValidateCourseAvailability(courseID int) error {
    course, err := s.courseClient.GetCourse(courseID)
    if err != nil {
        return err
    }
    
    if course.Status != "published" {
        return errors.New("course not available for enrollment")
    }
    
    if course.MaxEnrollments > 0 && course.CurrentEnrollments >= course.MaxEnrollments {
        return errors.New("course enrollment limit reached")
    }
    
    return nil
}
```

### 3. **Circuit Breaker Pattern**

Handle service failures gracefully:

```go
type CircuitBreaker struct {
    maxFailures int
    timeout     time.Duration
    failures    int
    lastFailure time.Time
    state       State
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
    if cb.state == Open {
        if time.Since(cb.lastFailure) > cb.timeout {
            cb.state = HalfOpen
        } else {
            return errors.New("circuit breaker is open")
        }
    }
    
    err := fn()
    if err != nil {
        cb.recordFailure()
        return err
    }
    
    cb.recordSuccess()
    return nil
}
```

## 📊 Event Monitoring and Observability

### Event Metrics

Track event processing:

```go
type EventMetrics struct {
    EventsPublished   int64
    EventsProcessed   int64
    EventsFailed      int64
    ProcessingLatency time.Duration
}

func (s *EnrollmentService) publishEventWithMetrics(event Event) error {
    start := time.Now()
    
    err := s.eventBus.Publish(event.Type, event)
    
    // Record metrics
    s.metrics.EventsPublished++
    s.metrics.ProcessingLatency = time.Since(start)
    
    if err != nil {
        s.metrics.EventsFailed++
    }
    
    return err
}
```

### Event Tracing

Add correlation IDs for tracing:

```go
type Event struct {
    ID            string                 `json:"id"`
    Type          string                 `json:"type"`
    Data          interface{}            `json:"data"`
    Timestamp     time.Time              `json:"timestamp"`
    CorrelationID string                 `json:"correlation_id"`
    Metadata      map[string]interface{} `json:"metadata"`
}

func (s *EnrollmentService) CreateEnrollment(req *CreateEnrollmentRequest) (*Enrollment, error) {
    // Generate correlation ID
    correlationID := uuid.New().String()
    
    // Create enrollment
    enrollment, err := s.repository.CreateEnrollment(req)
    if err != nil {
        return nil, err
    }
    
    // Publish event with correlation ID
    event := Event{
        ID:            uuid.New().String(),
        Type:          "enrollment.created",
        Data:          enrollment,
        Timestamp:     time.Now(),
        CorrelationID: correlationID,
        Metadata: map[string]interface{}{
            "service": "enrollment-service",
            "version": "1.0.0",
        },
    }
    
    return enrollment, s.eventBus.Publish("enrollments", event)
}
```

## 🚀 Advanced Patterns

### 1. **Event Replay**

Replay events for debugging or recovery:

```go
func (s *EnrollmentService) ReplayEvents(fromTimestamp time.Time) error {
    events, err := s.eventStore.GetEventsAfter(fromTimestamp)
    if err != nil {
        return err
    }
    
    for _, event := range events {
        if err := s.processEvent(event); err != nil {
            log.Printf("Failed to replay event %s: %v", event.ID, err)
        }
    }
    
    return nil
}
```

### 2. **Event Versioning**

Handle event schema evolution:

```go
type EventV1 struct {
    Type      string    `json:"type"`
    Data      EventData `json:"data"`
    Timestamp time.Time `json:"timestamp"`
}

type EventV2 struct {
    Type          string                 `json:"type"`
    Data          EventData              `json:"data"`
    Timestamp     time.Time              `json:"timestamp"`
    CorrelationID string                 `json:"correlation_id"`
    Metadata      map[string]interface{} `json:"metadata"`
}

func (s *EnrollmentService) processEvent(event interface{}) error {
    switch e := event.(type) {
    case EventV1:
        return s.processEventV1(e)
    case EventV2:
        return s.processEventV2(e)
    default:
        return errors.New("unknown event version")
    }
}
```

### 3. **Dead Letter Queue**

Handle failed events:

```go
func (s *EnrollmentService) processEventWithRetry(event Event) error {
    maxRetries := 3
    
    for i := 0; i < maxRetries; i++ {
        if err := s.processEvent(event); err != nil {
            if i == maxRetries-1 {
                // Send to dead letter queue
                return s.sendToDeadLetterQueue(event, err)
            }
            
            // Wait before retry
            time.Sleep(time.Duration(i+1) * time.Second)
            continue
        }
        
        return nil
    }
    
    return nil
}
```

## 🎯 Key Takeaways

1. **Event-Driven Architecture** enables loose coupling and better scalability
2. **Redis** provides reliable event messaging with Pub/Sub and Streams
3. **Event Sourcing** stores all state changes as events
4. **CQRS** separates read and write operations
5. **Saga Pattern** handles distributed transactions
6. **Circuit Breaker** provides resilience against service failures
7. **Event Monitoring** is crucial for observability
8. **Event Versioning** handles schema evolution
9. **Dead Letter Queue** handles failed events gracefully

## 🔗 Next Steps

In the next exercise, you'll build the **Enrollment Service** with:

- Redis event publishing and consumption
- Business logic for enrollment management
- Event-driven communication with other services
- Error handling and resilience patterns
- Monitoring and observability

This will complete the core microservices of your LMS and prepare you for advanced topics like containerization and Kubernetes deployment.
