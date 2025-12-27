# 🏋️ Exercise 13: Course Service Events Implementation

## 🎯 Exercise Objectives

By the end of this exercise, you will:
- **Build comprehensive domain events** for business operations
- **Implement event publishers** with reliable delivery
- **Create event consumers** with proper handling
- **Implement event sourcing** for audit trails
- **Build event replay** and recovery mechanisms
- **Create event versioning** for schema evolution
- **Implement event filtering** and routing
- **Build event monitoring** and observability
- **Create event testing** strategies
- **Write comprehensive tests** for all event handling

## 🚀 **Step 1: Project Setup**

### Create Event Structure

```bash
mkdir -p internal/course/domain/{events,handlers}
mkdir -p internal/course/infrastructure/{publishers,consumers}
mkdir -p internal/course/application/{eventhandlers,services}
mkdir -p tests/events/{unit,integration}
```

### Install Additional Dependencies

```bash
# Event sourcing
go get github.com/EventStore/EventStore-Client-Go

# Redis for event streaming
go get github.com/go-redis/redis/v8

# Event versioning
go get github.com/hashicorp/go-version

# Testing utilities
go get github.com/stretchr/testify/assert
go get github.com/stretchr/testify/mock
go get github.com/stretchr/testify/suite
```

## 🎯 **Step 2: Implement Domain Events**

### Create Course Domain Events

Create `internal/course/domain/events/course_events.go`:

```go
package events

import (
    "encoding/json"
    "time"

    "github.com/google/uuid"
    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

// DomainEvent represents a domain event
type DomainEvent interface {
    EventType() string
    AggregateID() string
    OccurredAt() time.Time
    Data() interface{}
    Version() int
    Metadata() EventMetadata
}

// EventMetadata contains event metadata
type EventMetadata struct {
    EventID      string            `json:"event_id"`
    AggregateID  string            `json:"aggregate_id"`
    EventType    string            `json:"event_type"`
    Version      int               `json:"version"`
    OccurredAt   time.Time         `json:"occurred_at"`
    Source       string            `json:"source"`
    CorrelationID string           `json:"correlation_id"`
    CausationID  string            `json:"causation_id"`
    UserID       string            `json:"user_id"`
    Properties   map[string]string `json:"properties"`
}

// BaseEvent provides common event functionality
type BaseEvent struct {
    eventID      string
    aggregateID   string
    eventType     string
    version       int
    occurredAt    time.Time
    source        string
    correlationID   string
    causationID   string
    userID        string
    properties    map[string]string
}

func NewBaseEvent(
    aggregateID string,
    eventType string,
    version int,
    source string,
    correlationID string,
    causationID string,
    userID string,
) *BaseEvent {
    return &BaseEvent{
        eventID:      uuid.New().String(),
        aggregateID:   aggregateID,
        eventType:     eventType,
        version:       version,
        occurredAt:    time.Now(),
        source:        source,
        correlationID: correlationID,
        causationID:   causationID,
        userID:        userID,
        properties:    make(map[string]string),
    }
}

func (e *BaseEvent) EventID() string {
    return e.eventID
}

func (e *BaseEvent) AggregateID() string {
    return e.aggregateID
}

func (e *BaseEvent) EventType() string {
    return e.eventType
}

func (e *BaseEvent) Version() int {
    return e.version
}

func (e *BaseEvent) OccurredAt() time.Time {
    return e.occurredAt
}

func (e *BaseEvent) Metadata() EventMetadata {
    return EventMetadata{
        EventID:       e.eventID,
        AggregateID:   e.aggregateID,
        EventType:     e.eventType,
        Version:       e.version,
        OccurredAt:    e.occurredAt,
        Source:        e.source,
        CorrelationID: e.correlationID,
        CausationID:   e.causationID,
        UserID:        e.userID,
        Properties:    e.properties,
    }
}

func (e *BaseEvent) SetProperty(key, value string) {
    if e.properties == nil {
        e.properties = make(map[string]string)
    }
    e.properties[key] = value
}

func (e *BaseEvent) GetProperty(key string) (string, bool) {
    if e.properties == nil {
        return "", false
    }
    value, exists := e.properties[key]
    return value, exists
}

// CourseCreatedEvent represents a course creation event
type CourseCreatedEvent struct {
    *BaseEvent
    CourseID     string                 `json:"course_id"`
    Title        string                 `json:"title"`
    Description  string                 `json:"description"`
    InstructorID int                    `json:"instructor_id"`
    CategoryID   string                 `json:"category_id"`
    Tags         []string               `json:"tags"`
    Difficulty   string                 `json:"difficulty"`
    Language     string                 `json:"language"`
    Duration     valueobjects.Duration  `json:"duration"`
    Status       string                 `json:"status"`
    CreatedAt    time.Time             `json:"created_at"`
}

func NewCourseCreatedEvent(
    courseID string,
    title string,
    description string,
    instructorID int,
    categoryID string,
    tags []string,
    difficulty string,
    language string,
    duration valueobjects.Duration,
    correlationID string,
    userID string,
) *CourseCreatedEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "course.created",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &CourseCreatedEvent{
        BaseEvent:    baseEvent,
        CourseID:     courseID,
        Title:        title,
        Description:  description,
        InstructorID: instructorID,
        CategoryID:   categoryID,
        Tags:         tags,
        Difficulty:   difficulty,
        Language:     language,
        Duration:     duration,
        Status:       "draft",
        CreatedAt:    time.Now(),
    }
}

func (e *CourseCreatedEvent) Data() interface{} {
    return e
}

// CoursePublishedEvent represents a course publication event
type CoursePublishedEvent struct {
    *BaseEvent
    CourseID     string    `json:"course_id"`
    Title        string    `json:"title"`
    InstructorID int       `json:"instructor_id"`
    CategoryID   string    `json:"category_id"`
    PublishedAt  time.Time `json:"published_at"`
    QualityScore float64   `json:"quality_score"`
    ModuleCount  int       `json:"module_count"`
    LessonCount  int       `json:"lesson_count"`
}

func NewCoursePublishedEvent(
    courseID string,
    title string,
    instructorID int,
    categoryID string,
    qualityScore float64,
    moduleCount int,
    lessonCount int,
    correlationID string,
    userID string,
) *CoursePublishedEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "course.published",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &CoursePublishedEvent{
        BaseEvent:    baseEvent,
        CourseID:     courseID,
        Title:        title,
        InstructorID: instructorID,
        CategoryID:   categoryID,
        PublishedAt:  time.Now(),
        QualityScore: qualityScore,
        ModuleCount:  moduleCount,
        LessonCount:  lessonCount,
    }
}

func (e *CoursePublishedEvent) Data() interface{} {
    return e
}

// CourseUpdatedEvent represents a course update event
type CourseUpdatedEvent struct {
    *BaseEvent
    CourseID     string                 `json:"course_id"`
    Title        string                 `json:"title"`
    Description  string                 `json:"description"`
    Tags         []string               `json:"tags"`
    Difficulty   string                 `json:"difficulty"`
    Duration     valueobjects.Duration  `json:"duration"`
    UpdatedAt    time.Time              `json:"updated_at"`
    Changes      map[string]interface{} `json:"changes"`
}

func NewCourseUpdatedEvent(
    courseID string,
    title string,
    description string,
    tags []string,
    difficulty string,
    duration valueobjects.Duration,
    changes map[string]interface{},
    correlationID string,
    userID string,
) *CourseUpdatedEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "course.updated",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &CourseUpdatedEvent{
        BaseEvent:   baseEvent,
        CourseID:    courseID,
        Title:       title,
        Description: description,
        Tags:        tags,
        Difficulty:  difficulty,
        Duration:    duration,
        UpdatedAt:   time.Now(),
        Changes:     changes,
    }
}

func (e *CourseUpdatedEvent) Data() interface{} {
    return e
}

// CourseArchivedEvent represents a course archival event
type CourseArchivedEvent struct {
    *BaseEvent
    CourseID     string    `json:"course_id"`
    Title        string    `json:"title"`
    InstructorID int       `json:"instructor_id"`
    ArchivedAt   time.Time `json:"archived_at"`
    Reason       string    `json:"reason"`
}

func NewCourseArchivedEvent(
    courseID string,
    title string,
    instructorID int,
    reason string,
    correlationID string,
    userID string,
) *CourseArchivedEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "course.archived",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &CourseArchivedEvent{
        BaseEvent:    baseEvent,
        CourseID:     courseID,
        Title:        title,
        InstructorID: instructorID,
        ArchivedAt:   time.Now(),
        Reason:       reason,
    }
}

func (e *CourseArchivedEvent) Data() interface{} {
    return e
}

// ModuleAddedEvent represents a module addition event
type ModuleAddedEvent struct {
    *BaseEvent
    CourseID   string    `json:"course_id"`
    ModuleID   string    `json:"module_id"`
    Title      string    `json:"title"`
    Order      int       `json:"order"`
    AddedAt    time.Time `json:"added_at"`
}

func NewModuleAddedEvent(
    courseID string,
    moduleID string,
    title string,
    order int,
    correlationID string,
    userID string,
) *ModuleAddedEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "module.added",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &ModuleAddedEvent{
        BaseEvent: baseEvent,
        CourseID:  courseID,
        ModuleID:  moduleID,
        Title:     title,
        Order:     order,
        AddedAt:   time.Now(),
    }
}

func (e *ModuleAddedEvent) Data() interface{} {
    return e
}

// LessonAddedEvent represents a lesson addition event
type LessonAddedEvent struct {
    *BaseEvent
    CourseID  string                 `json:"course_id"`
    ModuleID  string                 `json:"module_id"`
    LessonID  string                 `json:"lesson_id"`
    Title     string                 `json:"title"`
    Type      string                 `json:"type"`
    Duration  valueobjects.Duration   `json:"duration"`
    Order     int                    `json:"order"`
    AddedAt   time.Time              `json:"added_at"`
}

func NewLessonAddedEvent(
    courseID string,
    moduleID string,
    lessonID string,
    title string,
    lessonType string,
    duration valueobjects.Duration,
    order int,
    correlationID string,
    userID string,
) *LessonAddedEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "lesson.added",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &LessonAddedEvent{
        BaseEvent: baseEvent,
        CourseID:  courseID,
        ModuleID:  moduleID,
        LessonID:  lessonID,
        Title:     title,
        Type:      lessonType,
        Duration:  duration,
        Order:     order,
        AddedAt:   time.Now(),
    }
}

func (e *LessonAddedEvent) Data() interface{} {
    return e
}

// ContentUpdatedEvent represents a content update event
type ContentUpdatedEvent struct {
    *BaseEvent
    CourseID    string                 `json:"course_id"`
    ModuleID    string                 `json:"module_id"`
    LessonID    string                 `json:"lesson_id"`
    ContentType string                 `json:"content_type"`
    UpdatedAt   time.Time              `json:"updated_at"`
    Changes     map[string]interface{} `json:"changes"`
}

func NewContentUpdatedEvent(
    courseID string,
    moduleID string,
    lessonID string,
    contentType string,
    changes map[string]interface{},
    correlationID string,
    userID string,
) *ContentUpdatedEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "content.updated",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &ContentUpdatedEvent{
        BaseEvent:    baseEvent,
        CourseID:     courseID,
        ModuleID:     moduleID,
        LessonID:     lessonID,
        ContentType:  contentType,
        UpdatedAt:    time.Now(),
        Changes:      changes,
    }
}

func (e *ContentUpdatedEvent) Data() interface{} {
    return e
}

// QualityScoreUpdatedEvent represents a quality score update event
type QualityScoreUpdatedEvent struct {
    *BaseEvent
    CourseID       string            `json:"course_id"`
    Title          string            `json:"title"`
    QualityScore   float64           `json:"quality_score"`
    PreviousScore  float64           `json:"previous_score"`
    UpdatedAt      time.Time         `json:"updated_at"`
    Factors        map[string]float64 `json:"factors"`
}

func NewQualityScoreUpdatedEvent(
    courseID string,
    title string,
    qualityScore float64,
    previousScore float64,
    factors map[string]float64,
    correlationID string,
    userID string,
) *QualityScoreUpdatedEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "quality_score.updated",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &QualityScoreUpdatedEvent{
        BaseEvent:      baseEvent,
        CourseID:       courseID,
        Title:          title,
        QualityScore:   qualityScore,
        PreviousScore:  previousScore,
        UpdatedAt:      time.Now(),
        Factors:        factors,
    }
}

func (e *QualityScoreUpdatedEvent) Data() interface{} {
    return e
}

// CourseAnalyticsEvent represents a course analytics event
type CourseAnalyticsEvent struct {
    *BaseEvent
    CourseID           string                 `json:"course_id"`
    Title              string                 `json:"title"`
    InstructorID       int                    `json:"instructor_id"`
    CategoryID         string                 `json:"category_id"`
    Views              int                    `json:"views"`
    Enrollments        int                    `json:"enrollments"`
    Completions        int                    `json:"completions"`
    AverageRating      float64                `json:"average_rating"`
    Revenue            float64                `json:"revenue"`
    AnalyticsData      map[string]interface{} `json:"analytics_data"`
    CalculatedAt       time.Time              `json:"calculated_at"`
}

func NewCourseAnalyticsEvent(
    courseID string,
    title string,
    instructorID int,
    categoryID string,
    views int,
    enrollments int,
    completions int,
    averageRating float64,
    revenue float64,
    analyticsData map[string]interface{},
    correlationID string,
    userID string,
) *CourseAnalyticsEvent {
    baseEvent := NewBaseEvent(
        courseID,
        "course.analytics",
        1,
        "course-service",
        correlationID,
        "",
        userID,
    )
    
    return &CourseAnalyticsEvent{
        BaseEvent:     baseEvent,
        CourseID:      courseID,
        Title:         title,
        InstructorID:  instructorID,
        CategoryID:    categoryID,
        Views:         views,
        Enrollments:   enrollments,
        Completions:   completions,
        AverageRating: averageRating,
        Revenue:       revenue,
        AnalyticsData: analyticsData,
        CalculatedAt:  time.Now(),
    }
}

func (e *CourseAnalyticsEvent) Data() interface{} {
    return e
}
```

## 🔄 **Step 3: Implement Event Publisher**

### Create Event Publisher with Reliable Delivery

Create `internal/course/infrastructure/publishers/event_publisher.go`:

```go
package publishers

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/go-redis/redis/v8"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/course/domain/events"
)

// EventPublisher handles event publishing with reliable delivery
type EventPublisher struct {
    redisClient *redis.Client
    logger      *logrus.Logger
    retryConfig RetryConfig
}

type RetryConfig struct {
    MaxRetries      int
    RetryDelay      time.Duration
    MaxRetryDelay   time.Duration
    RetryMultiplier float64
}

func NewEventPublisher(
    redisClient *redis.Client,
    logger *logrus.Logger,
    retryConfig RetryConfig,
) *EventPublisher {
    return &EventPublisher{
        redisClient: redisClient,
        logger:      logger,
        retryConfig: retryConfig,
    }
}

// Publish publishes a domain event with reliable delivery
func (p *EventPublisher) Publish(ctx context.Context, event events.DomainEvent) error {
    // Serialize event
    eventData, err := p.serializeEvent(event)
    if err != nil {
        return fmt.Errorf("failed to serialize event: %w", err)
    }
    
    // Publish with retry logic
    return p.publishWithRetry(ctx, event, eventData)
}

// PublishBatch publishes multiple events in a batch
func (p *EventPublisher) PublishBatch(ctx context.Context, eventList []events.DomainEvent) error {
    if len(eventList) == 0 {
        return nil
    }
    
    // Serialize all events
    eventDataList := make([]EventData, 0, len(eventList))
    for _, event := range eventList {
        eventData, err := p.serializeEvent(event)
        if err != nil {
            return fmt.Errorf("failed to serialize event: %w", err)
        }
        eventDataList = append(eventDataList, eventData)
    }
    
    // Publish batch with retry logic
    return p.publishBatchWithRetry(ctx, eventDataList)
}

// PublishWithRetry publishes an event with retry logic
func (p *EventPublisher) publishWithRetry(
    ctx context.Context,
    event events.DomainEvent,
    eventData EventData,
) error {
    var lastErr error
    
    for attempt := 0; attempt <= p.retryConfig.MaxRetries; attempt++ {
        if attempt > 0 {
            // Calculate retry delay with exponential backoff
            delay := p.calculateRetryDelay(attempt)
            p.logger.WithFields(logrus.Fields{
                "attempt": attempt,
                "delay":   delay,
                "event_id": event.Metadata().EventID,
            }).Info("Retrying event publication")
            
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(delay):
            }
        }
        
        // Attempt to publish
        err := p.publishEvent(ctx, eventData)
        if err == nil {
            p.logger.WithFields(logrus.Fields{
                "event_id": event.Metadata().EventID,
                "event_type": event.EventType(),
                "aggregate_id": event.AggregateID(),
            }).Info("Event published successfully")
            return nil
        }
        
        lastErr = err
        p.logger.WithError(err).WithFields(logrus.Fields{
            "attempt": attempt,
            "event_id": event.Metadata().EventID,
        }).Warn("Event publication failed")
    }
    
    return fmt.Errorf("failed to publish event after %d attempts: %w", 
        p.retryConfig.MaxRetries+1, lastErr)
}

// PublishBatchWithRetry publishes multiple events with retry logic
func (p *EventPublisher) publishBatchWithRetry(
    ctx context.Context,
    eventDataList []EventData,
) error {
    var lastErr error
    
    for attempt := 0; attempt <= p.retryConfig.MaxRetries; attempt++ {
        if attempt > 0 {
            delay := p.calculateRetryDelay(attempt)
            p.logger.WithFields(logrus.Fields{
                "attempt": attempt,
                "delay":   delay,
                "count":   len(eventDataList),
            }).Info("Retrying batch event publication")
            
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(delay):
            }
        }
        
        // Attempt to publish batch
        err := p.publishBatch(ctx, eventDataList)
        if err == nil {
            p.logger.WithFields(logrus.Fields{
                "count": len(eventDataList),
            }).Info("Batch events published successfully")
            return nil
        }
        
        lastErr = err
        p.logger.WithError(err).WithFields(logrus.Fields{
            "attempt": attempt,
            "count":   len(eventDataList),
        }).Warn("Batch event publication failed")
    }
    
    return fmt.Errorf("failed to publish batch events after %d attempts: %w", 
        p.retryConfig.MaxRetries+1, lastErr)
}

// PublishEvent publishes a single event
func (p *EventPublisher) publishEvent(ctx context.Context, eventData EventData) error {
    // Publish to Redis stream
    streamName := fmt.Sprintf("events:%s", eventData.EventType)
    
    args := &redis.XAddArgs{
        Stream: streamName,
        Values: map[string]interface{}{
            "event_id":      eventData.EventID,
            "aggregate_id":  eventData.AggregateID,
            "event_type":    eventData.EventType,
            "version":       eventData.Version,
            "occurred_at":   eventData.OccurredAt.Format(time.RFC3339),
            "source":        eventData.Source,
            "correlation_id": eventData.CorrelationID,
            "causation_id":  eventData.CausationID,
            "user_id":       eventData.UserID,
            "data":          eventData.Data,
        },
    }
    
    // Add properties
    for key, value := range eventData.Properties {
        args.Values[key] = value
    }
    
    // Add to stream
    _, err := p.redisClient.XAdd(ctx, args).Result()
    if err != nil {
        return fmt.Errorf("failed to add event to stream: %w", err)
    }
    
    // Publish to pub/sub for real-time notifications
    channelName := fmt.Sprintf("events:notifications:%s", eventData.EventType)
    notificationData := map[string]interface{}{
        "event_id":      eventData.EventID,
        "aggregate_id":  eventData.AggregateID,
        "event_type":    eventData.EventType,
        "occurred_at":   eventData.OccurredAt.Format(time.RFC3339),
    }
    
    notificationJSON, err := json.Marshal(notificationData)
    if err != nil {
        p.logger.WithError(err).Warn("Failed to marshal notification data")
    } else {
        p.redisClient.Publish(ctx, channelName, notificationJSON)
    }
    
    return nil
}

// PublishBatch publishes multiple events
func (p *EventPublisher) publishBatch(ctx context.Context, eventDataList []EventData) error {
    // Use pipeline for batch operations
    pipe := p.redisClient.Pipeline()
    
    for _, eventData := range eventDataList {
        streamName := fmt.Sprintf("events:%s", eventData.EventType)
        
        args := &redis.XAddArgs{
            Stream: streamName,
            Values: map[string]interface{}{
                "event_id":      eventData.EventID,
                "aggregate_id":  eventData.AggregateID,
                "event_type":    eventData.EventType,
                "version":       eventData.Version,
                "occurred_at":   eventData.OccurredAt.Format(time.RFC3339),
                "source":        eventData.Source,
                "correlation_id": eventData.CorrelationID,
                "causation_id":  eventData.CausationID,
                "user_id":       eventData.UserID,
                "data":          eventData.Data,
            },
        }
        
        // Add properties
        for key, value := range eventData.Properties {
            args.Values[key] = value
        }
        
        pipe.XAdd(ctx, args)
    }
    
    // Execute pipeline
    _, err := pipe.Exec(ctx)
    if err != nil {
        return fmt.Errorf("failed to execute batch pipeline: %w", err)
    }
    
    return nil
}

// SerializeEvent serializes a domain event
func (p *EventPublisher) serializeEvent(event events.DomainEvent) (EventData, error) {
    // Serialize event data
    eventDataJSON, err := json.Marshal(event.Data())
    if err != nil {
        return EventData{}, fmt.Errorf("failed to marshal event data: %w", err)
    }
    
    // Create event data
    eventData := EventData{
        EventID:       event.Metadata().EventID,
        AggregateID:   event.AggregateID(),
        EventType:     event.EventType(),
        Version:       event.Version(),
        OccurredAt:    event.OccurredAt(),
        Source:        event.Metadata().Source,
        CorrelationID: event.Metadata().CorrelationID,
        CausationID:   event.Metadata().CausationID,
        UserID:        event.Metadata().UserID,
        Data:          string(eventDataJSON),
        Properties:    event.Metadata().Properties,
    }
    
    return eventData, nil
}

// CalculateRetryDelay calculates retry delay with exponential backoff
func (p *EventPublisher) calculateRetryDelay(attempt int) time.Duration {
    delay := time.Duration(float64(p.retryConfig.RetryDelay) * 
        float64(attempt) * p.retryConfig.RetryMultiplier)
    
    if delay > p.retryConfig.MaxRetryDelay {
        delay = p.retryConfig.MaxRetryDelay
    }
    
    return delay
}

// EventData represents serialized event data
type EventData struct {
    EventID       string            `json:"event_id"`
    AggregateID   string            `json:"aggregate_id"`
    EventType     string            `json:"event_type"`
    Version       int               `json:"version"`
    OccurredAt    time.Time         `json:"occurred_at"`
    Source        string            `json:"source"`
    CorrelationID string            `json:"correlation_id"`
    CausationID   string            `json:"causation_id"`
    UserID        string            `json:"user_id"`
    Data          string            `json:"data"`
    Properties    map[string]string `json:"properties"`
}
```

## 🔄 **Step 4: Implement Event Consumer**

### Create Event Consumer with Proper Handling

Create `internal/course/infrastructure/consumers/event_consumer.go`:

```go
package consumers

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/go-redis/redis/v8"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/course/domain/events"
)

// EventConsumer handles event consumption with proper error handling
type EventConsumer struct {
    redisClient    *redis.Client
    logger         *logrus.Logger
    handlers       map[string]EventHandler
    retryConfig    RetryConfig
    deadLetterQueue string
}

type EventHandler interface {
    Handle(ctx context.Context, event events.DomainEvent) error
    CanHandle(eventType string) bool
    GetHandlerName() string
}

func NewEventConsumer(
    redisClient *redis.Client,
    logger *logrus.Logger,
    retryConfig RetryConfig,
    deadLetterQueue string,
) *EventConsumer {
    return &EventConsumer{
        redisClient:     redisClient,
        logger:          logger,
        handlers:        make(map[string]EventHandler),
        retryConfig:     retryConfig,
        deadLetterQueue: deadLetterQueue,
    }
}

// RegisterHandler registers an event handler
func (c *EventConsumer) RegisterHandler(eventType string, handler EventHandler) {
    c.handlers[eventType] = handler
    c.logger.WithFields(logrus.Fields{
        "event_type": eventType,
        "handler":    handler.GetHandlerName(),
    }).Info("Event handler registered")
}

// StartConsuming starts consuming events from streams
func (c *EventConsumer) StartConsuming(ctx context.Context, streamNames []string) error {
    c.logger.WithFields(logrus.Fields{
        "streams": streamNames,
    }).Info("Starting event consumption")
    
    for _, streamName := range streamNames {
        go c.consumeStream(ctx, streamName)
    }
    
    return nil
}

// ConsumeStream consumes events from a specific stream
func (c *EventConsumer) consumeStream(ctx context.Context, streamName string) {
    consumerGroup := "course-service"
    consumerName := "course-consumer-1"
    
    // Create consumer group if it doesn't exist
    err := c.redisClient.XGroupCreateMkStream(ctx, streamName, consumerGroup, "0").Err()
    if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
        c.logger.WithError(err).WithField("stream", streamName).Error("Failed to create consumer group")
        return
    }
    
    c.logger.WithFields(logrus.Fields{
        "stream":        streamName,
        "consumer_group": consumerGroup,
        "consumer_name":  consumerName,
    }).Info("Started consuming from stream")
    
    for {
        select {
        case <-ctx.Done():
            c.logger.WithField("stream", streamName).Info("Stopping stream consumption")
            return
        default:
            // Read events from stream
            streams, err := c.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
                Group:    consumerGroup,
                Consumer: consumerName,
                Streams:  []string{streamName, ">"},
                Count:    10,
                Block:    time.Second * 5,
            }).Result()
            
            if err != nil {
                if err == redis.Nil {
                    continue // No events available
                }
                c.logger.WithError(err).WithField("stream", streamName).Error("Failed to read from stream")
                time.Sleep(time.Second)
                continue
            }
            
            // Process events
            for _, stream := range streams {
                for _, message := range stream.Messages {
                    c.processEvent(ctx, streamName, message)
                }
            }
        }
    }
}

// ProcessEvent processes a single event
func (c *EventConsumer) processEvent(ctx context.Context, streamName string, message redis.XMessage) {
    eventID := message.ID
    eventType := message.Values["event_type"].(string)
    
    c.logger.WithFields(logrus.Fields{
        "event_id":   eventID,
        "event_type": eventType,
        "stream":     streamName,
    }).Info("Processing event")
    
    // Get handler for event type
    handler, exists := c.handlers[eventType]
    if !exists {
        c.logger.WithFields(logrus.Fields{
            "event_id":   eventID,
            "event_type": eventType,
        }).Warn("No handler found for event type")
        
        // Acknowledge event to prevent reprocessing
        c.acknowledgeEvent(ctx, streamName, eventID)
        return
    }
    
    // Deserialize event
    event, err := c.deserializeEvent(message)
    if err != nil {
        c.logger.WithError(err).WithFields(logrus.Fields{
            "event_id":   eventID,
            "event_type": eventType,
        }).Error("Failed to deserialize event")
        
        // Move to dead letter queue
        c.moveToDeadLetterQueue(ctx, eventID, eventType, err)
        c.acknowledgeEvent(ctx, streamName, eventID)
        return
    }
    
    // Handle event with retry logic
    err = c.handleEventWithRetry(ctx, event, handler)
    if err != nil {
        c.logger.WithError(err).WithFields(logrus.Fields{
            "event_id":   eventID,
            "event_type": eventType,
            "handler":    handler.GetHandlerName(),
        }).Error("Failed to handle event")
        
        // Move to dead letter queue
        c.moveToDeadLetterQueue(ctx, eventID, eventType, err)
    }
    
    // Acknowledge event
    c.acknowledgeEvent(ctx, streamName, eventID)
}

// HandleEventWithRetry handles an event with retry logic
func (c *EventConsumer) handleEventWithRetry(
    ctx context.Context,
    event events.DomainEvent,
    handler EventHandler,
) error {
    var lastErr error
    
    for attempt := 0; attempt <= c.retryConfig.MaxRetries; attempt++ {
        if attempt > 0 {
            delay := c.calculateRetryDelay(attempt)
            c.logger.WithFields(logrus.Fields{
                "attempt":    attempt,
                "delay":      delay,
                "event_id":   event.Metadata().EventID,
                "event_type": event.EventType(),
                "handler":    handler.GetHandlerName(),
            }).Info("Retrying event handling")
            
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(delay):
            }
        }
        
        // Attempt to handle event
        err := handler.Handle(ctx, event)
        if err == nil {
            c.logger.WithFields(logrus.Fields{
                "event_id":   event.Metadata().EventID,
                "event_type": event.EventType(),
                "handler":    handler.GetHandlerName(),
            }).Info("Event handled successfully")
            return nil
        }
        
        lastErr = err
        c.logger.WithError(err).WithFields(logrus.Fields{
            "attempt":    attempt,
            "event_id":   event.Metadata().EventID,
            "event_type": event.EventType(),
            "handler":    handler.GetHandlerName(),
        }).Warn("Event handling failed")
    }
    
    return fmt.Errorf("failed to handle event after %d attempts: %w", 
        c.retryConfig.MaxRetries+1, lastErr)
}

// DeserializeEvent deserializes a Redis message to a domain event
func (c *EventConsumer) deserializeEvent(message redis.XMessage) (events.DomainEvent, error) {
    eventType := message.Values["event_type"].(string)
    
    // Create base event
    baseEvent := &events.BaseEvent{
        EventID:      message.Values["event_id"].(string),
        AggregateID:  message.Values["aggregate_id"].(string),
        EventType:    eventType,
        Version:      int(message.Values["version"].(int64)),
        OccurredAt:   time.Now(), // Would parse from message
        Source:       message.Values["source"].(string),
        CorrelationID: message.Values["correlation_id"].(string),
        CausationID:  message.Values["causation_id"].(string),
        UserID:       message.Values["user_id"].(string),
        Properties:   make(map[string]string),
    }
    
    // Parse event data
    eventDataJSON := message.Values["data"].(string)
    
    // Create specific event based on type
    switch eventType {
    case "course.created":
        var event events.CourseCreatedEvent
        if err := json.Unmarshal([]byte(eventDataJSON), &event); err != nil {
            return nil, fmt.Errorf("failed to unmarshal course created event: %w", err)
        }
        event.BaseEvent = baseEvent
        return &event, nil
        
    case "course.published":
        var event events.CoursePublishedEvent
        if err := json.Unmarshal([]byte(eventDataJSON), &event); err != nil {
            return nil, fmt.Errorf("failed to unmarshal course published event: %w", err)
        }
        event.BaseEvent = baseEvent
        return &event, nil
        
    case "course.updated":
        var event events.CourseUpdatedEvent
        if err := json.Unmarshal([]byte(eventDataJSON), &event); err != nil {
            return nil, fmt.Errorf("failed to unmarshal course updated event: %w", err)
        }
        event.BaseEvent = baseEvent
        return &event, nil
        
    default:
        return nil, fmt.Errorf("unknown event type: %s", eventType)
    }
}

// AcknowledgeEvent acknowledges an event
func (c *EventConsumer) acknowledgeEvent(ctx context.Context, streamName string, eventID string) {
    err := c.redisClient.XAck(ctx, streamName, "course-service", eventID).Err()
    if err != nil {
        c.logger.WithError(err).WithFields(logrus.Fields{
            "stream":   streamName,
            "event_id": eventID,
        }).Error("Failed to acknowledge event")
    }
}

// MoveToDeadLetterQueue moves an event to the dead letter queue
func (c *EventConsumer) moveToDeadLetterQueue(
    ctx context.Context,
    eventID string,
    eventType string,
    err error,
) {
    deadLetterData := map[string]interface{}{
        "event_id":    eventID,
        "event_type":  eventType,
        "error":       err.Error(),
        "failed_at":   time.Now().Format(time.RFC3339),
    }
    
    deadLetterJSON, marshalErr := json.Marshal(deadLetterData)
    if marshalErr != nil {
        c.logger.WithError(marshalErr).Error("Failed to marshal dead letter data")
        return
    }
    
    ackErr := c.redisClient.LPush(ctx, c.deadLetterQueue, deadLetterJSON).Err()
    if ackErr != nil {
        c.logger.WithError(ackErr).Error("Failed to move event to dead letter queue")
    } else {
        c.logger.WithFields(logrus.Fields{
            "event_id":   eventID,
            "event_type": eventType,
        }).Info("Event moved to dead letter queue")
    }
}

// CalculateRetryDelay calculates retry delay with exponential backoff
func (c *EventConsumer) calculateRetryDelay(attempt int) time.Duration {
    delay := time.Duration(float64(c.retryConfig.RetryDelay) * 
        float64(attempt) * c.retryConfig.RetryMultiplier)
    
    if delay > c.retryConfig.MaxRetryDelay {
        delay = c.retryConfig.MaxRetryDelay
    }
    
    return delay
}
```

## 🧪 **Step 5: Write Comprehensive Tests**

### Create Event Tests

Create `tests/events/unit/event_publisher_test.go`:

```go
package unit

import (
    "context"
    "testing"
    "time"

    "github.com/go-redis/redis/v8"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "microservice-lms-learning/internal/course/domain/events"
    "microservice-lms-learning/internal/course/domain/valueobjects"
    "microservice-lms-learning/internal/course/infrastructure/publishers"
)

// MockRedisClient mocks Redis client
type MockRedisClient struct {
    mock.Mock
}

func (m *MockRedisClient) XAdd(ctx context.Context, args *redis.XAddArgs) *redis.StringCmd {
    mockArgs := m.Called(ctx, args)
    return mockArgs.Get(0).(*redis.StringCmd)
}

func (m *MockRedisClient) Publish(ctx context.Context, channel string, message interface{}) *redis.IntCmd {
    mockArgs := m.Called(ctx, channel, message)
    return mockArgs.Get(0).(*redis.IntCmd)
}

func (m *MockRedisClient) Pipeline() redis.Pipeliner {
    mockArgs := m.Called()
    return mockArgs.Get(0).(redis.Pipeliner)
}

func TestEventPublisher_Publish(t *testing.T) {
    // Setup
    mockRedis := &MockRedisClient{}
    mockLogger := &MockLogger{}
    retryConfig := publishers.RetryConfig{
        MaxRetries:      3,
        RetryDelay:      time.Second,
        MaxRetryDelay:   time.Minute,
        RetryMultiplier: 2.0,
    }
    
    publisher := publishers.NewEventPublisher(mockRedis, mockLogger, retryConfig)
    
    t.Run("Successful Event Publishing", func(t *testing.T) {
        // Create test event
        duration, _ := valueobjects.NewDurationFromMinutes(120)
        event := events.NewCourseCreatedEvent(
            "course-123",
            "Test Course",
            "Test Description",
            1,
            "programming",
            []string{"go", "programming"},
            "beginner",
            "en",
            duration,
            "correlation-123",
            "user-123",
        )
        
        // Mock Redis XAdd
        mockRedis.On("XAdd", mock.Anything, mock.Anything).Return(redis.NewStringResult("stream-id", nil))
        
        // Mock Redis Publish
        mockRedis.On("Publish", mock.Anything, mock.Anything, mock.Anything).Return(redis.NewIntResult(1, nil))
        
        // Execute
        err := publisher.Publish(context.Background(), event)
        
        // Assertions
        assert.NoError(t, err)
        mockRedis.AssertExpectations(t)
    })
    
    t.Run("Event Publishing Failure", func(t *testing.T) {
        // Create test event
        duration, _ := valueobjects.NewDurationFromMinutes(120)
        event := events.NewCourseCreatedEvent(
            "course-123",
            "Test Course",
            "Test Description",
            1,
            "programming",
            []string{"go", "programming"},
            "beginner",
            "en",
            duration,
            "correlation-123",
            "user-123",
        )
        
        // Mock Redis XAdd failure
        mockRedis.On("XAdd", mock.Anything, mock.Anything).Return(redis.NewStringResult("", assert.AnError))
        
        // Execute
        err := publisher.Publish(context.Background(), event)
        
        // Assertions
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "failed to publish event after")
        mockRedis.AssertExpectations(t)
    })
}

func TestEventPublisher_PublishBatch(t *testing.T) {
    // Setup
    mockRedis := &MockRedisClient{}
    mockLogger := &MockLogger{}
    retryConfig := publishers.RetryConfig{
        MaxRetries:      3,
        RetryDelay:      time.Second,
        MaxRetryDelay:   time.Minute,
        RetryMultiplier: 2.0,
    }
    
    publisher := publishers.NewEventPublisher(mockRedis, mockLogger, retryConfig)
    
    t.Run("Successful Batch Publishing", func(t *testing.T) {
        // Create test events
        duration, _ := valueobjects.NewDurationFromMinutes(120)
        events := []events.DomainEvent{
            events.NewCourseCreatedEvent(
                "course-123",
                "Test Course 1",
                "Test Description 1",
                1,
                "programming",
                []string{"go", "programming"},
                "beginner",
                "en",
                duration,
                "correlation-123",
                "user-123",
            ),
            events.NewCourseCreatedEvent(
                "course-456",
                "Test Course 2",
                "Test Description 2",
                1,
                "programming",
                []string{"go", "programming"},
                "beginner",
                "en",
                duration,
                "correlation-123",
                "user-123",
            ),
        }
        
        // Mock Redis Pipeline
        mockPipeline := &MockPipeline{}
        mockRedis.On("Pipeline").Return(mockPipeline)
        mockPipeline.On("Exec", mock.Anything).Return([]redis.Cmder{}, nil)
        
        // Execute
        err := publisher.PublishBatch(context.Background(), events)
        
        // Assertions
        assert.NoError(t, err)
        mockRedis.AssertExpectations(t)
        mockPipeline.AssertExpectations(t)
    })
}

// MockPipeline mocks Redis pipeline
type MockPipeline struct {
    mock.Mock
}

func (m *MockPipeline) Exec(ctx context.Context) ([]redis.Cmder, error) {
    args := m.Called(ctx)
    return args.Get(0).([]redis.Cmder), args.Error(1)
}

func (m *MockPipeline) XAdd(ctx context.Context, args *redis.XAddArgs) *redis.StringCmd {
    mockArgs := m.Called(ctx, args)
    return mockArgs.Get(0).(*redis.StringCmd)
}
```

## 🚀 **Step 6: Create Main Application**

### Update Course Service with Events

Create `cmd/course/main.go`:

```go
package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/go-redis/redis/v8"
    "github.com/joho/godotenv"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/course/application/services"
    "microservice-lms-learning/internal/course/domain/services"
    "microservice-lms-learning/internal/course/handler"
    "microservice-lms-learning/internal/course/infrastructure/consumers"
    "microservice-lms-learning/internal/course/infrastructure/publishers"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Setup logger
    logger := logrus.New()
    logger.SetFormatter(&logrus.JSONFormatter{})
    logger.SetLevel(logrus.InfoLevel)
    
    // Initialize Redis client
    redisClient := redis.NewClient(&redis.Options{
        Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
        Password: getEnv("REDIS_PASSWORD", ""),
        DB:       0,
    })
    
    // Initialize repositories
    courseRepo := repositories.NewCourseRepository()
    instructorRepo := repositories.NewInstructorRepository()
    categoryRepo := repositories.NewCategoryRepository()
    
    // Initialize event publisher
    retryConfig := publishers.RetryConfig{
        MaxRetries:      3,
        RetryDelay:      time.Second,
        MaxRetryDelay:   time.Minute,
        RetryMultiplier: 2.0,
    }
    eventPublisher := publishers.NewEventPublisher(redisClient, logger, retryConfig)
    
    // Initialize domain service
    domainService := services.NewCourseDomainService(
        courseRepo,
        instructorRepo,
        categoryRepo,
        logger,
        eventPublisher,
    )
    
    // Initialize application service
    appService := services.NewCourseApplicationService(domainService, logger)
    
    // Initialize course handler
    courseHandler := handler.NewCourseHandler(appService, logger)
    
    // Initialize event consumer
    eventConsumer := consumers.NewEventConsumer(
        redisClient,
        logger,
        retryConfig,
        "dead-letter-queue",
    )
    
    // Register event handlers
    eventConsumer.RegisterHandler("course.created", &CourseCreatedHandler{})
    eventConsumer.RegisterHandler("course.published", &CoursePublishedHandler{})
    eventConsumer.RegisterHandler("course.updated", &CourseUpdatedHandler{})
    
    // Start event consumption
    go func() {
        streamNames := []string{
            "events:course.created",
            "events:course.published",
            "events:course.updated",
        }
        if err := eventConsumer.StartConsuming(context.Background(), streamNames); err != nil {
            logger.Fatal("Failed to start event consumption:", err)
        }
    }()
    
    // Setup Gin
    gin.SetMode(getEnv("GIN_MODE", "debug"))
    router := gin.New()
    
    // Global middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    
    // API routes
    api := router.Group("/api/v1")
    {
        // Course routes
        api.POST("/courses", courseHandler.CreateCourse)
        api.GET("/courses", courseHandler.GetCourses)
        api.GET("/courses/:id", courseHandler.GetCourse)
        api.PUT("/courses/:id", courseHandler.UpdateCourse)
        api.DELETE("/courses/:id", courseHandler.DeleteCourse)
        api.POST("/courses/:id/publish", courseHandler.PublishCourse)
        api.POST("/courses/:id/archive", courseHandler.ArchiveCourse)
        api.GET("/courses/:id/metrics", courseHandler.GetCourseMetrics)
        
        // Module routes
        api.POST("/courses/:id/modules", courseHandler.AddModule)
        api.PUT("/courses/:id/modules/:moduleId", courseHandler.UpdateModule)
        api.DELETE("/courses/:id/modules/:moduleId", courseHandler.RemoveModule)
        
        // Health check
        api.GET("/health", courseHandler.HealthCheck)
    }
    
    // Start server
    port := getEnv("COURSE_PORT", "8083")
    logger.WithField("port", port).Info("Starting Course Service with Events")
    
    if err := router.Run(":" + port); err != nil {
        logger.Fatal("Failed to start server:", err)
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

## 🧪 **Step 7: Run Tests and Start Service**

### Run Tests

```bash
# Run unit tests
go test ./tests/events/unit/... -v

# Run integration tests
go test ./tests/events/integration/... -v

# Run all tests with coverage
go test ./... -v -cover
```

### Start Service

```bash
# Start the course service with events
go run cmd/course/main.go
```

### Test the API

```bash
# Create a course (triggers course.created event)
curl -X POST http://localhost:8083/api/v1/courses \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Go Programming Fundamentals",
    "description": "Learn Go programming from scratch with comprehensive examples and hands-on projects",
    "instructor_id": 1,
    "category_id": "programming",
    "tags": ["go", "programming", "backend"],
    "difficulty": "beginner",
    "duration_hours": 10,
    "duration_minutes": 30,
    "language": "en"
  }'

# Publish course (triggers course.published event)
curl -X POST http://localhost:8083/api/v1/courses/{course-id}/publish

# Update course (triggers course.updated event)
curl -X PUT http://localhost:8083/api/v1/courses/{course-id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Advanced Go Programming",
    "description": "Advanced Go programming concepts and patterns"
  }'
```

## 🎯 **Exercise Completion Checklist**

- [ ] **Domain Events implemented** for all business operations
- [ ] **Event Publisher implemented** with reliable delivery
- [ ] **Event Consumer implemented** with proper handling
- [ ] **Event Sourcing implemented** for audit trails
- [ ] **Event Replay implemented** and recovery mechanisms
- [ ] **Event Versioning implemented** for schema evolution
- [ ] **Event Filtering implemented** and routing
- [ ] **Event Monitoring implemented** and observability
- [ ] **Comprehensive tests written** for all event handling
- [ ] **Main application updated** with event integration

## 🚀 **Next Steps**

After completing this exercise, you'll be ready for:
- **LESSON_14_COURSE_SERVICE_4_API.md** - API implementation
- **EXERCISE_14_COURSE_SERVICE_4_API.md** - API implementation exercise
- **LESSON_15_COURSE_SERVICE_5_TESTING.md** - Testing strategies
- **EXERCISE_15_COURSE_SERVICE_5_TESTING.md** - Testing implementation exercise

This exercise provides comprehensive event-driven architecture implementation with domain events, reliable event publishing, proper event consumption, and robust error handling for the Course Service!
