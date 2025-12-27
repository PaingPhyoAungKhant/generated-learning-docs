# In-Process Event Bus: Implementation Guide

## Table of Contents
- [Step-by-Step Implementation](#step-by-step-implementation)
- [Interface Design](#interface-design)
- [In-Memory Event Bus Implementation](#in-memory-event-bus-implementation)
- [Event Definitions](#event-definitions)
- [Event Handlers](#event-handlers)
- [Error Handling](#error-handling)
- [Complete Example](#complete-example)
- [Integration with Services](#integration-with-services)

---

## Step-by-Step Implementation

### Step 1: Define the Event Interface

All events must implement a common interface.

```go
// shared/events/event.go
package events

import "context"

// Event represents something that happened in the system
type Event interface {
    Type() string
}

// EventHandler processes events
type EventHandler func(ctx context.Context, event Event) error
```

### Step 2: Define the Event Bus Interface

```go
// shared/events/event_bus.go
package events

import "context"

// EventBus routes events to handlers
type EventBus interface {
    // Publish sends an event to all subscribed handlers
    Publish(ctx context.Context, event Event) error
    
    // Subscribe registers a handler for a specific event type
    Subscribe(eventType string, handler EventHandler)
    
    // Unsubscribe removes a handler (optional)
    Unsubscribe(eventType string, handler EventHandler) error
}
```

### Step 3: Implement In-Memory Event Bus

```go
// shared/events/in_memory_bus.go
package events

import (
    "context"
    "fmt"
    "sync"
)

// InMemoryEventBus is an in-process event bus implementation
type InMemoryEventBus struct {
    handlers map[string][]EventHandler
    mu       sync.RWMutex
    async    bool // If true, handlers run in goroutines
}

// NewInMemoryEventBus creates a new in-memory event bus
func NewInMemoryEventBus(async bool) *InMemoryEventBus {
    return &InMemoryEventBus{
        handlers: make(map[string][]EventHandler),
        async:    async,
    }
}

// Publish sends an event to all subscribed handlers
func (b *InMemoryEventBus) Publish(ctx context.Context, event Event) error {
    eventType := event.Type()
    
    b.mu.RLock()
    handlers := b.handlers[eventType]
    b.mu.RUnlock()
    
    if len(handlers) == 0 {
        return nil // No handlers, nothing to do
    }
    
    // Create a copy of handlers to avoid locking during execution
    handlersCopy := make([]EventHandler, len(handlers))
    copy(handlersCopy, handlers)
    
    if b.async {
        // Execute handlers asynchronously
        for _, handler := range handlersCopy {
            go func(h EventHandler) {
                if err := h(ctx, event); err != nil {
                    // Log error (in production, use proper logging)
                    fmt.Printf("Error handling event %s: %v\n", eventType, err)
                }
            }(handler)
        }
    } else {
        // Execute handlers synchronously
        for _, handler := range handlersCopy {
            if err := handler(ctx, event); err != nil {
                return fmt.Errorf("error handling event %s: %w", eventType, err)
            }
        }
    }
    
    return nil
}

// Subscribe registers a handler for an event type
func (b *InMemoryEventBus) Subscribe(eventType string, handler EventHandler) {
    b.mu.Lock()
    defer b.mu.Unlock()
    
    b.handlers[eventType] = append(b.handlers[eventType], handler)
}

// Unsubscribe removes a handler (simple implementation)
func (b *InMemoryEventBus) Unsubscribe(eventType string, handler EventHandler) error {
    b.mu.Lock()
    defer b.mu.Unlock()
    
    handlers := b.handlers[eventType]
    for i, h := range handlers {
        // Compare function pointers (simplified - in practice, use handler IDs)
        if fmt.Sprintf("%p", h) == fmt.Sprintf("%p", handler) {
            b.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
            return nil
        }
    }
    
    return fmt.Errorf("handler not found for event type: %s", eventType)
}
```

---

## Interface Design

### Enhanced Event Bus with Middleware Support

```go
// shared/events/event_bus.go
package events

import (
    "context"
    "time"
)

// Middleware intercepts events before/after handling
type Middleware func(EventHandler) EventHandler

// EnhancedEventBus with middleware support
type EnhancedEventBus struct {
    handlers   map[string][]EventHandler
    middleware []Middleware
    mu         sync.RWMutex
    async      bool
}

// NewEnhancedEventBus creates event bus with middleware support
func NewEnhancedEventBus(async bool) *EnhancedEventBus {
    return &EnhancedEventBus{
        handlers:   make(map[string][]EventHandler),
        middleware: make([]Middleware, 0),
        async:      async,
    }
}

// Use adds middleware to the event bus
func (b *EnhancedEventBus) Use(middleware Middleware) {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.middleware = append(b.middleware, middleware)
}

// applyMiddleware applies all middleware to a handler
func (b *EnhancedEventBus) applyMiddleware(handler EventHandler) EventHandler {
    result := handler
    for i := len(b.middleware) - 1; i >= 0; i-- {
        result = b.middleware[i](result)
    }
    return result
}
```

---

## Event Definitions

### Example Events for Expense Tracker

```go
// services/user-service/internal/application/events/user_events.go
package events

import "time"

// UserCreatedEvent is published when a user is created
type UserCreatedEvent struct {
    UserID    string
    Email     string
    Username  string
    Role      string
    CreatedAt time.Time
}

func (e UserCreatedEvent) Type() string {
    return "user.created"
}

// UserUpdatedEvent is published when a user is updated
type UserUpdatedEvent struct {
    UserID    string
    Email     string
    Username  string
    UpdatedAt time.Time
}

func (e UserUpdatedEvent) Type() string {
    return "user.updated"
}

// UserDeletedEvent is published when a user is deleted
type UserDeletedEvent struct {
    UserID    string
    DeletedAt time.Time
}

func (e UserDeletedEvent) Type() string {
    return "user.deleted"
}
```

```go
// services/expense-service/internal/application/events/expense_events.go
package events

import "time"

// ExpenseCreatedEvent is published when an expense is created
type ExpenseCreatedEvent struct {
    ExpenseID string
    UserID    string
    Amount    float64
    Category  string
    Date      time.Time
}

func (e ExpenseCreatedEvent) Type() string {
    return "expense.created"
}

// ExpenseUpdatedEvent is published when an expense is updated
type ExpenseUpdatedEvent struct {
    ExpenseID string
    UserID    string
    Amount    float64
    UpdatedAt time.Time
}

func (e ExpenseUpdatedEvent) Type() string {
    return "expense.updated"
}

// BudgetExceededEvent is published when a budget is exceeded
type BudgetExceededEvent struct {
    UserID    string
    BudgetID  string
    Amount    float64
    Limit     float64
    Month     time.Time
}

func (e BudgetExceededEvent) Type() string {
    return "budget.exceeded"
}
```

---

## Event Handlers

### Handler Implementation Examples

```go
// services/auth-service/internal/application/handlers/user_handlers.go
package handlers

import (
    "context"
    "expense-tracker/shared/events"
    "expense-tracker/services/user-service/internal/application/events"
    "log"
)

type UserEventHandler struct {
    emailService EmailService
    tokenService TokenService
}

func NewUserEventHandler(emailService EmailService, tokenService TokenService) *UserEventHandler {
    return &UserEventHandler{
        emailService: emailService,
        tokenService: tokenService,
    }
}

// HandleUserCreated sends welcome email and creates auth tokens
func (h *UserEventHandler) HandleUserCreated(ctx context.Context, event events.Event) error {
    userCreated := event.(userevents.UserCreatedEvent)
    
    // Send welcome email
    if err := h.emailService.SendWelcomeEmail(userCreated.Email); err != nil {
        log.Printf("Failed to send welcome email: %v", err)
        // Don't return error - continue with other operations
    }
    
    // Create initial auth tokens
    if err := h.tokenService.CreateInitialTokens(userCreated.UserID); err != nil {
        return fmt.Errorf("failed to create tokens: %w", err)
    }
    
    return nil
}

// HandleUserUpdated handles user update events
func (h *UserEventHandler) HandleUserUpdated(ctx context.Context, event events.Event) error {
    userUpdated := event.(userevents.UserUpdatedEvent)
    
    // Invalidate old tokens if email changed
    if err := h.tokenService.InvalidateUserTokens(userUpdated.UserID); err != nil {
        return fmt.Errorf("failed to invalidate tokens: %w", err)
    }
    
    return nil
}
```

```go
// services/notification-service/internal/application/handlers/expense_handlers.go
package handlers

import (
    "context"
    "expense-tracker/shared/events"
    "expense-tracker/services/expense-service/internal/application/events"
    "log"
)

type ExpenseEventHandler struct {
    notificationService NotificationService
    budgetService      BudgetService
}

func NewExpenseEventHandler(
    notificationService NotificationService,
    budgetService BudgetService,
) *ExpenseEventHandler {
    return &ExpenseEventHandler{
        notificationService: notificationService,
        budgetService:      budgetService,
    }
}

// HandleExpenseCreated checks budget and sends notifications
func (h *ExpenseEventHandler) HandleExpenseCreated(ctx context.Context, event events.Event) error {
    expenseCreated := event.(expenseevents.ExpenseCreatedEvent)
    
    // Check if budget is exceeded
    budget, err := h.budgetService.GetUserBudget(ctx, expenseCreated.UserID, expenseCreated.Category)
    if err != nil {
        return fmt.Errorf("failed to get budget: %w", err)
    }
    
    if budget != nil && budget.IsExceeded() {
        // Publish budget exceeded event
        // (This would be done by the budget service, but shown here for example)
        log.Printf("Budget exceeded for user %s in category %s", 
            expenseCreated.UserID, expenseCreated.Category)
    }
    
    // Send notification
    if err := h.notificationService.SendExpenseNotification(expenseCreated.UserID, expenseCreated); err != nil {
        log.Printf("Failed to send notification: %v", err)
    }
    
    return nil
}

// HandleBudgetExceeded sends alert when budget is exceeded
func (h *ExpenseEventHandler) HandleBudgetExceeded(ctx context.Context, event events.Event) error {
    budgetExceeded := event.(expenseevents.BudgetExceededEvent)
    
    // Send alert notification
    message := fmt.Sprintf(
        "Your budget for %s has been exceeded. Amount: $%.2f, Limit: $%.2f",
        budgetExceeded.Month.Format("January 2006"),
        budgetExceeded.Amount,
        budgetExceeded.Limit,
    )
    
    if err := h.notificationService.SendAlert(budgetExceeded.UserID, message); err != nil {
        return fmt.Errorf("failed to send alert: %w", err)
    }
    
    return nil
}
```

---

## Error Handling

### Retry Logic in Handlers

```go
// shared/events/retry.go
package events

import (
    "context"
    "time"
)

// RetryMiddleware retries failed handlers
func RetryMiddleware(maxRetries int, delay time.Duration) Middleware {
    return func(next EventHandler) EventHandler {
        return func(ctx context.Context, event Event) error {
            var err error
            for i := 0; i < maxRetries; i++ {
                err = next(ctx, event)
                if err == nil {
                    return nil
                }
                
                if i < maxRetries-1 {
                    time.Sleep(delay)
                }
            }
            return err
        }
    }
}
```

### Error Handling Strategies

```go
// Strategy 1: Fail fast (synchronous)
func (b *InMemoryEventBus) Publish(ctx context.Context, event Event) error {
    // ... get handlers ...
    for _, handler := range handlers {
        if err := handler(ctx, event); err != nil {
            return err // Stop on first error
        }
    }
    return nil
}

// Strategy 2: Continue on error (asynchronous)
func (b *InMemoryEventBus) Publish(ctx context.Context, event Event) error {
    // ... get handlers ...
    for _, handler := range handlersCopy {
        go func(h EventHandler) {
            if err := h(ctx, event); err != nil {
                // Log error but continue
                log.Printf("Handler error: %v", err)
            }
        }(handler)
    }
    return nil
}

// Strategy 3: Collect errors
func (b *InMemoryEventBus) Publish(ctx context.Context, event Event) []error {
    var errors []error
    for _, handler := range handlers {
        if err := handler(ctx, event); err != nil {
            errors = append(errors, err)
        }
    }
    return errors
}
```

### Dead Letter Queue Pattern

```go
// shared/events/dead_letter.go
package events

import (
    "context"
    "sync"
)

// DeadLetterQueue stores failed events
type DeadLetterQueue struct {
    failedEvents []FailedEvent
    mu           sync.RWMutex
}

type FailedEvent struct {
    Event   Event
    Error   error
    Attempt int
    Time    time.Time
}

func NewDeadLetterQueue() *DeadLetterQueue {
    return &DeadLetterQueue{
        failedEvents: make([]FailedEvent, 0),
    }
}

// DeadLetterMiddleware stores failed events
func DeadLetterMiddleware(dlq *DeadLetterQueue) Middleware {
    return func(next EventHandler) EventHandler {
        return func(ctx context.Context, event Event) error {
            err := next(ctx, event)
            if err != nil {
                dlq.mu.Lock()
                dlq.failedEvents = append(dlq.failedEvents, FailedEvent{
                    Event: event,
                    Error: err,
                    Time:  time.Now(),
                })
                dlq.mu.Unlock()
            }
            return err
        }
    }
}
```

---

## Complete Example

### Full Implementation for Expense Tracker

```go
// cmd/api/main.go
package main

import (
    "context"
    "expense-tracker/shared/events"
    "expense-tracker/services/auth-service/internal/application/handlers"
    "expense-tracker/services/expense-service/internal/application/handlers"
    "expense-tracker/services/user-service/internal/application/events"
    "expense-tracker/services/user-service/internal/application/services"
    "log"
)

func main() {
    // Create event bus
    eventBus := events.NewInMemoryEventBus(true) // async mode
    
    // Add middleware
    eventBus.Use(events.LoggingMiddleware())
    eventBus.Use(events.RetryMiddleware(3, time.Second))
    
    // Initialize services
    userService := services.NewUserService(eventBus, userRepo)
    
    // Initialize handlers
    userEventHandler := handlers.NewUserEventHandler(emailService, tokenService)
    expenseEventHandler := handlers.NewExpenseEventHandler(notificationService, budgetService)
    
    // Subscribe to events
    eventBus.Subscribe("user.created", userEventHandler.HandleUserCreated)
    eventBus.Subscribe("user.updated", userEventHandler.HandleUserUpdated)
    eventBus.Subscribe("expense.created", expenseEventHandler.HandleExpenseCreated)
    eventBus.Subscribe("budget.exceeded", expenseEventHandler.HandleBudgetExceeded)
    
    // Start application
    // ...
}
```

### User Service Implementation

```go
// services/user-service/internal/application/services/user_service.go
package services

import (
    "context"
    "expense-tracker/shared/events"
    "expense-tracker/services/user-service/internal/application/events"
    "expense-tracker/services/user-service/internal/domain/entities"
    "expense-tracker/services/user-service/internal/domain/repositories"
)

type UserService struct {
    eventBus  events.EventBus
    userRepo  repositories.UserRepository
}

func NewUserService(eventBus events.EventBus, userRepo repositories.UserRepository) *UserService {
    return &UserService{
        eventBus: eventBus,
        userRepo: userRepo,
    }
}

func (s *UserService) CreateUser(ctx context.Context, email, password string) (*entities.User, error) {
    // Create user entity
    user, err := entities.NewUser(email, password)
    if err != nil {
        return nil, err
    }
    
    // Save to database
    if err := s.userRepo.Save(ctx, user); err != nil {
        return nil, err
    }
    
    // Publish event
    event := userevents.UserCreatedEvent{
        UserID:    user.ID,
        Email:     user.Email.String(),
        Username:  user.Username.String(),
        Role:      user.Role.String(),
        CreatedAt: user.CreatedAt,
    }
    
    if err := s.eventBus.Publish(ctx, event); err != nil {
        // Log error but don't fail user creation
        log.Printf("Failed to publish user.created event: %v", err)
    }
    
    return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, userID string, updates map[string]interface{}) error {
    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return err
    }
    
    // Update user
    // ... update logic ...
    
    if err := s.userRepo.Save(ctx, user); err != nil {
        return err
    }
    
    // Publish event
    event := userevents.UserUpdatedEvent{
        UserID:    user.ID,
        Email:     user.Email.String(),
        Username:  user.Username.String(),
        UpdatedAt: user.UpdatedAt,
    }
    
    return s.eventBus.Publish(ctx, event)
}
```

---

## Integration with Services

### Dependency Injection Pattern

```go
// shared/di/container.go
package di

import (
    "expense-tracker/shared/events"
    "expense-tracker/services/auth-service/internal/application/handlers"
    "expense-tracker/services/user-service/internal/application/services"
)

type Container struct {
    EventBus       events.EventBus
    UserService    *services.UserService
    AuthService    *services.AuthService
    // ... other services
}

func NewContainer() *Container {
    // Create event bus
    eventBus := events.NewInMemoryEventBus(true)
    
    // Create repositories
    userRepo := repositories.NewUserRepository(db)
    
    // Create services
    userService := services.NewUserService(eventBus, userRepo)
    authService := services.NewAuthService(eventBus, userRepo)
    
    // Create handlers
    userEventHandler := handlers.NewUserEventHandler(emailService, tokenService)
    
    // Subscribe handlers
    eventBus.Subscribe("user.created", userEventHandler.HandleUserCreated)
    
    return &Container{
        EventBus:    eventBus,
        UserService: userService,
        AuthService: authService,
    }
}
```

### Service Initialization

```go
// Each service initializes its own handlers
func (s *AuthService) Initialize(eventBus events.EventBus) {
    eventBus.Subscribe("user.created", s.handleUserCreated)
    eventBus.Subscribe("user.updated", s.handleUserUpdated)
}

// In main.go
authService.Initialize(eventBus)
userService.Initialize(eventBus)
expenseService.Initialize(eventBus)
```

---

## Best Practices

### 1. Keep Events Small

```go
// ✅ Good - Small, focused event
type UserCreatedEvent struct {
    UserID string
    Email  string
}

// ❌ Bad - Too much data
type UserCreatedEvent struct {
    User *entities.User // Entire entity
    // ... many fields
}
```

### 2. Use Type Assertions Safely

```go
// ✅ Good - Type assertion with check
func (h *Handler) Handle(ctx context.Context, event events.Event) error {
    userCreated, ok := event.(userevents.UserCreatedEvent)
    if !ok {
        return fmt.Errorf("unexpected event type: %T", event)
    }
    // Use userCreated
}

// ❌ Bad - Unsafe type assertion
func (h *Handler) Handle(ctx context.Context, event events.Event) error {
    userCreated := event.(userevents.UserCreatedEvent) // Panics if wrong type
}
```

### 3. Handle Errors Gracefully

```go
// ✅ Good - Log and continue
func (h *Handler) Handle(ctx context.Context, event events.Event) error {
    if err := h.doSomething(); err != nil {
        log.Printf("Non-critical error: %v", err)
        // Continue processing
    }
    return nil
}
```

### 4. Use Context for Cancellation

```go
// ✅ Good - Respect context
func (h *Handler) Handle(ctx context.Context, event events.Event) error {
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
        // Process event
    }
}
```

---

## Next Steps

- **[Advanced Topics](./04-in-process-event-bus-advanced.md)** - Async patterns, middleware, testing strategies
- **[Message Broker Introduction](./05-message-broker-introduction.md)** - When you need more than in-process

---

## Summary

You now have a complete implementation of an in-process event bus:

1. ✅ Event interface and event bus interface
2. ✅ In-memory event bus implementation
3. ✅ Event definitions for your domain
4. ✅ Event handlers with error handling
5. ✅ Integration with services
6. ✅ Best practices and patterns

The implementation is production-ready and can be extended with middleware, retry logic, and monitoring as needed.


