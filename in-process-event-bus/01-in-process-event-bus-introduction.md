# In-Process Event Bus: Introduction

## Table of Contents
- [What is an In-Process Event Bus?](#what-is-an-in-process-event-bus)
- [Core Concepts](#core-concepts)
- [Architecture Overview](#architecture-overview)
- [When to Use In-Process Event Bus](#when-to-use-in-process-event-bus)
- [Comparison with Other Patterns](#comparison-with-other-patterns)
- [Key Benefits](#key-benefits)

---

## What is an In-Process Event Bus?

An **In-Process Event Bus** is a messaging pattern that enables communication between different components or modules within the same application process. Unlike distributed message brokers (like RabbitMQ or Kafka), all event publishing and handling happens within the same memory space and process.

### Key Characteristics

- **Same Process**: All publishers and subscribers run in the same Go process
- **In-Memory**: Events are stored and routed in memory, not persisted to disk
- **Fast**: No network overhead, direct function calls or goroutines
- **Simple**: No external dependencies or infrastructure required
- **Decoupled**: Components communicate through events, not direct function calls

---

## Core Concepts

### 1. Event

An **Event** represents something that has happened in your system. It's a data structure that carries information about what occurred.

```go
// Example: User Created Event
type UserCreatedEvent struct {
    UserID    string
    Email     string
    Username  string
    CreatedAt time.Time
}

func (e UserCreatedEvent) Type() string {
    return "user.created"
}
```

### 2. Event Bus

The **Event Bus** is the central component that:
- Receives events from publishers
- Routes events to appropriate subscribers
- Manages subscriptions
- Handles event delivery (sync or async)

### 3. Publisher

A **Publisher** is any component that emits events when something happens.

```go
// User Service publishes an event when a user is created
func (s *UserService) CreateUser(email, password string) error {
    user := // ... create user logic
    
    // Publish event
    event := UserCreatedEvent{
        UserID:    user.ID,
        Email:     user.Email.String(),
        Username:  user.Username.String(),
        CreatedAt: time.Now(),
    }
    s.eventBus.Publish(context.Background(), event)
    
    return nil
}
```

### 4. Subscriber/Handler

A **Subscriber** (or Handler) is a component that listens for specific events and reacts to them.

```go
// Auth Service subscribes to user creation events
func (s *AuthService) Initialize() {
    s.eventBus.Subscribe("user.created", func(ctx context.Context, event Event) error {
        userCreated := event.(UserCreatedEvent)
        // Send welcome email, create auth tokens, etc.
        return s.sendWelcomeEmail(userCreated.Email)
    })
}
```

---

## Architecture Overview

### Basic Flow

```mermaid
graph LR
    A[UserService] -->|Publish Event| B[EventBus]
    B -->|Route Event| C[AuthService Handler]
    B -->|Route Event| D[NotificationService Handler]
    B -->|Route Event| E[AnalyticsService Handler]
    
    style B fill:#e1f5ff
    style A fill:#fff4e1
    style C fill:#e8f5e9
    style D fill:#e8f5e9
    style E fill:#e8f5e9
```

### Detailed Architecture

```mermaid
graph TB
    subgraph Application["Application Process"]
        subgraph UserService["User Service"]
            US1[CreateUser]
            US2[UpdateUser]
        end
        
        subgraph EventBus["Event Bus"]
            EB1[Event Registry]
            EB2[Handler Registry]
            EB3[Event Router]
        end
        
        subgraph AuthService["Auth Service"]
            AS1[UserCreatedHandler]
            AS2[UserUpdatedHandler]
        end
        
        subgraph NotificationService["Notification Service"]
            NS1[WelcomeEmailHandler]
            NS2[PasswordResetHandler]
        end
        
        US1 -->|Publish| EB1
        US2 -->|Publish| EB1
        EB3 -->|Deliver| AS1
        EB3 -->|Deliver| AS2
        EB3 -->|Deliver| NS1
        EB3 -->|Deliver| NS2
    end
    
    style EventBus fill:#e1f5ff
```

### Event Flow Sequence

```mermaid
sequenceDiagram
    participant UserService
    participant EventBus
    participant AuthService
    participant NotificationService
    participant AnalyticsService
    
    UserService->>EventBus: Publish(UserCreatedEvent)
    EventBus->>EventBus: Route to subscribers
    EventBus->>AuthService: Handle(UserCreatedEvent)
    EventBus->>NotificationService: Handle(UserCreatedEvent)
    EventBus->>AnalyticsService: Handle(UserCreatedEvent)
    
    AuthService->>AuthService: Create auth tokens
    NotificationService->>NotificationService: Send welcome email
    AnalyticsService->>AnalyticsService: Track user signup
```

---

## When to Use In-Process Event Bus

### Ideal Scenarios

1. **Modular Monolith Architecture**
   - Multiple services/modules in the same process
   - Need decoupling between modules
   - Want to prepare for future microservices migration

2. **Event-Driven Features**
   - User registration triggers multiple actions
   - Order creation triggers inventory updates, notifications, analytics
   - Need to add new features without modifying existing code

3. **Development Speed**
   - Quick iteration without infrastructure setup
   - No need for message broker setup in development
   - Simple testing and debugging

4. **Low to Medium Throughput**
   - Events processed within seconds
   - No need for event persistence
   - Can tolerate event loss on application crash

### Example Use Cases

**Expense Tracker Application:**
- User registers → Send welcome email, create default categories, initialize budget
- Expense created → Update analytics, check budget limits, send notifications
- Receipt uploaded → Process with AI, extract data, create expense
- Budget exceeded → Send alert, suggest optimizations

---

## Comparison with Other Patterns

### In-Process Event Bus vs Direct Function Calls

| Aspect | In-Process Event Bus | Direct Function Calls |
|--------|---------------------|----------------------|
| **Coupling** | Loose coupling | Tight coupling |
| **Flexibility** | Easy to add/remove handlers | Requires code changes |
| **Performance** | Slightly slower (routing overhead) | Fastest (direct call) |
| **Testability** | Easy to mock event bus | Need to mock dependencies |
| **Scalability** | Easy to add new subscribers | Need to modify caller |

**When to use Direct Calls:**
- Simple, synchronous operations
- Performance is critical
- Tight coupling is acceptable

**When to use Event Bus:**
- Multiple actions triggered by one event
- Need to add features without modifying existing code
- Want to decouple modules

### In-Process Event Bus vs Message Broker

| Aspect | In-Process Event Bus | Message Broker (Redis/RabbitMQ) |
|--------|---------------------|--------------------------------|
| **Deployment** | No infrastructure needed | Requires broker setup |
| **Performance** | Very fast (in-memory) | Network latency |
| **Persistence** | No persistence | Can persist events |
| **Scalability** | Limited to one process | Can scale across processes |
| **Complexity** | Simple | More complex |
| **Reliability** | Events lost on crash | Can guarantee delivery |
| **Use Case** | Monolith, same process | Distributed systems, microservices |

**When to use In-Process:**
- All components in same process
- Don't need event persistence
- Want simplicity and speed
- Building modular monolith

**When to use Message Broker:**
- Need event persistence
- Planning microservices migration
- Need guaranteed delivery
- Multiple processes/containers

### In-Process Event Bus vs Observer Pattern

The Event Bus is essentially a **generalized Observer Pattern**:

| Aspect | Observer Pattern | Event Bus |
|--------|------------------|-----------|
| **Scope** | One-to-many (one subject, many observers) | Many-to-many (many publishers, many subscribers) |
| **Type Safety** | Compile-time type checking | Runtime type checking |
| **Flexibility** | Less flexible | More flexible |
| **Complexity** | Simpler | More complex |

---

## Key Benefits

### 1. Decoupling

Components don't need to know about each other. The User Service doesn't need to know about the Email Service or Analytics Service.

**Without Event Bus:**
```go
func (s *UserService) CreateUser(email, password string) error {
    user := // create user
    
    // Tight coupling - UserService knows about all these services
    emailService.SendWelcomeEmail(user.Email)
    analyticsService.TrackSignup(user.ID)
    categoryService.CreateDefaultCategories(user.ID)
    
    return nil
}
```

**With Event Bus:**
```go
func (s *UserService) CreateUser(email, password string) error {
    user := // create user
    
    // Loose coupling - just publish an event
    s.eventBus.Publish(context.Background(), UserCreatedEvent{
        UserID: user.ID,
        Email:  user.Email,
    })
    
    return nil
}
```

### 2. Extensibility

Add new features without modifying existing code:

```go
// New feature: Send SMS on user creation
// Just add a new handler - no need to modify UserService
eventBus.Subscribe("user.created", func(ctx context.Context, event Event) error {
    userCreated := event.(UserCreatedEvent)
    return smsService.SendWelcomeSMS(userCreated.Email)
})
```

### 3. Testability

Easy to test components in isolation:

```go
func TestUserService_CreateUser(t *testing.T) {
    // Mock event bus
    mockEventBus := &MockEventBus{}
    
    userService := NewUserService(mockEventBus, userRepo)
    
    err := userService.CreateUser("test@example.com", "password")
    
    assert.NoError(t, err)
    assert.True(t, mockEventBus.Published("user.created"))
}
```

### 4. Asynchronous Processing

Handle events asynchronously without blocking the main flow:

```go
// User creation returns immediately
// Email sending happens in background
eventBus.Publish(ctx, UserCreatedEvent{...}) // Non-blocking
```

---

## Next Steps

Now that you understand the basics of In-Process Event Bus, continue reading:

- **[Pros and Cons](./02-in-process-event-bus-pros-cons.md)** - Detailed analysis of advantages and disadvantages
- **[Implementation Guide](./03-in-process-event-bus-implementation.md)** - Step-by-step implementation in Go
- **[Advanced Topics](./04-in-process-event-bus-advanced.md)** - Async patterns, middleware, testing strategies

---

## Summary

An In-Process Event Bus is a powerful pattern for building decoupled, extensible applications within a single process. It provides the benefits of event-driven architecture without the complexity of distributed message brokers, making it ideal for modular monoliths that may evolve into microservices later.

**Key Takeaways:**
- Events represent things that happened
- Event Bus routes events to subscribers
- Publishers emit events, subscribers handle them
- Provides decoupling and extensibility
- Perfect for modular monoliths
- Simple, fast, and easy to test


