# Production-Ready Event Bus Implementation

## Table of Contents
- [Introduction](#introduction)
- [Basic In-Memory Event Bus Implementation](#basic-in-memory-event-bus-implementation)
- [Event Persistence Strategies](#event-persistence-strategies)
- [Guaranteed Delivery](#guaranteed-delivery)
- [Monitoring and Observability](#monitoring-and-observability)
- [Scalability Optimizations](#scalability-optimizations)
- [Error Handling and Resilience](#error-handling-and-resilience)
- [Best Practices](#best-practices)
- [Complete Production Implementation](#complete-production-implementation)

---

## Introduction

### Production-Ready Requirements

A production-ready event bus must address the limitations of basic in-process implementations:

| Disadvantage | Production Solution |
|--------------|-------------------|
| **No Persistence** | Database transactions + Outbox pattern |
| **No Guaranteed Delivery** | Retry logic + Dead letter queue |
| **Limited Scalability** | Handler pooling + Batch processing |
| **No Monitoring** | Metrics + Logging + Tracing |

### Production vs Development

**Development Event Bus:**
- Simple in-memory implementation
- No persistence
- Basic error handling
- No monitoring

**Production Event Bus:**
- Event persistence with database
- Guaranteed delivery with retries
- Comprehensive monitoring
- Scalability optimizations
- Resilience patterns

### Architecture Overview

```mermaid
graph TB
    subgraph Application["Application"]
        A[Service] -->|Publish| B[Event Bus]
    end
    
    subgraph EventBus["Production Event Bus"]
        B --> C[Outbox Pattern]
        B --> D[Retry Logic]
        B --> E[Dead Letter Queue]
        B --> F[Metrics]
        B --> G[Handler Pool]
    end
    
    subgraph Persistence["Persistence Layer"]
        C --> H[(Database)]
        E --> H
    end
    
    subgraph Observability["Observability"]
        F --> I[Prometheus]
        F --> J[Logging]
        F --> K[Tracing]
    end
    
    style B fill:#e1f5ff
    style C fill:#fff9c4
    style F fill:#e8f5e9
```

---

## Basic In-Memory Event Bus Implementation

Before diving into production-ready enhancements, it's essential to understand the foundation: the basic in-memory event bus. This section explains the core implementation that all production features build upon.

### Core Interfaces

The event bus is built on three fundamental interfaces:

#### Event Interface

All events in the system must implement the `Event` interface:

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

**Key Points:**
- `Type()` returns a unique string identifier for the event type (e.g., "user.created", "order.placed")
- Events are simple data structures that implement this interface
- The `EventHandler` is a function type that processes events and can return errors

#### Event Bus Interface

The `EventBus` interface defines the contract for publishing and subscribing to events:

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

**Responsibilities:**
- **Publish**: Delivers an event to all handlers subscribed to that event type
- **Subscribe**: Registers a handler function to be called when events of a specific type are published
- **Unsubscribe**: Removes a previously registered handler (useful for cleanup or dynamic handler management)

### In-Memory Event Bus Implementation

The `InMemoryEventBus` is a concrete implementation that stores handlers in memory and routes events synchronously or asynchronously.

#### Structure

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
    handlers map[string][]EventHandler  // Maps event type to list of handlers
    mu       sync.RWMutex                // Protects handlers map from concurrent access
    async    bool                        // If true, handlers run in goroutines
}
```

**Field Explanations:**

1. **`handlers`**: A map where:
   - **Key**: Event type string (e.g., "user.created")
   - **Value**: Slice of `EventHandler` functions that process this event type
   - Multiple handlers can subscribe to the same event type

2. **`mu`**: A read-write mutex (`sync.RWMutex`) that:
   - Allows multiple concurrent reads (when looking up handlers)
   - Ensures exclusive writes (when subscribing/unsubscribing)
   - Prevents race conditions in concurrent environments

3. **`async`**: A boolean flag that determines execution mode:
   - `true`: Handlers execute in separate goroutines (fire-and-forget)
   - `false`: Handlers execute sequentially (synchronous, error propagation)

#### Constructor

```go
// NewInMemoryEventBus creates a new in-memory event bus
func NewInMemoryEventBus(async bool) *InMemoryEventBus {
    return &InMemoryEventBus{
        handlers: make(map[string][]EventHandler),
        async:    async,
    }
}
```

**Usage:**
```go
// Synchronous event bus
syncBus := NewInMemoryEventBus(false)

// Asynchronous event bus
asyncBus := NewInMemoryEventBus(true)
```

#### Publish Method

The `Publish` method is the core of the event bus - it routes events to all subscribed handlers:

```go
// Publish sends an event to all subscribed handlers
func (b *InMemoryEventBus) Publish(ctx context.Context, event Event) error {
    eventType := event.Type()
    
    // 1. Acquire read lock to safely read handlers map
    b.mu.RLock()
    handlers := b.handlers[eventType]
    b.mu.RUnlock()
    
    // 2. If no handlers registered, nothing to do
    if len(handlers) == 0 {
        return nil
    }
    
    // 3. Create a copy of handlers to avoid locking during execution
    // This allows handlers to subscribe/unsubscribe while others are executing
    handlersCopy := make([]EventHandler, len(handlers))
    copy(handlersCopy, handlers)
    
    // 4. Execute handlers based on async flag
    if b.async {
        // Asynchronous execution: each handler runs in its own goroutine
        for _, handler := range handlersCopy {
            go func(h EventHandler) {
                if err := h(ctx, event); err != nil { 
                    // Log error (in production, use proper logging)
                    fmt.Printf("Error handling event %s: %v\n", eventType, err)
                }
            }(handler)
        }
    } else {
        // Synchronous execution: handlers run sequentially
        for _, handler := range handlersCopy {
            if err := handler(ctx, event); err != nil {
                // Return first error encountered
                return fmt.Errorf("error handling event %s: %w", eventType, err)
            }
        }
    }
    
    return nil
}
```

**Key Design Decisions:**

1. **Read Lock for Lookup**: Uses `RLock()` to allow concurrent reads while protecting writes
2. **Handler Copying**: Creates a copy of the handlers slice before execution to:
   - Release the lock quickly
   - Prevent deadlocks if handlers try to subscribe/unsubscribe
   - Ensure handlers don't change during execution
3. **Error Handling**:
   - **Async mode**: Errors are logged but don't stop execution
   - **Sync mode**: First error stops execution and is returned

#### Subscribe Method

Registers a handler for a specific event type:

```go
// Subscribe registers a handler for an event type
func (b *InMemoryEventBus) Subscribe(eventType string, handler EventHandler) {
    b.mu.Lock()
    defer b.mu.Unlock()
    
    b.handlers[eventType] = append(b.handlers[eventType], handler)
}
```

**How It Works:**
- Acquires exclusive write lock
- Appends handler to the slice for the given event type
- Multiple handlers can be registered for the same event type
- All registered handlers will be called when an event of that type is published

**Example:**
```go
bus.Subscribe("user.created", func(ctx context.Context, event Event) error {
    // Handler 1: Send welcome email
    return sendEmail(event)
})

bus.Subscribe("user.created", func(ctx context.Context, event Event) error {
    // Handler 2: Update analytics
    return updateAnalytics(event)
})
```

#### Unsubscribe Method

Removes a previously registered handler:

```go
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

**Note:** This is a simplified implementation. In production, you'd typically use handler IDs or registration tokens for more reliable unsubscribe operations.

### Execution Modes

The event bus supports two execution modes, controlled by the `async` flag:

#### Synchronous Execution (`async = false`)

**Characteristics:**
- Handlers execute sequentially, one after another
- If a handler returns an error, execution stops immediately
- The error is returned to the publisher
- Publisher can react to errors synchronously

**Use Cases:**
- When order matters (handlers must complete in sequence)
- When you need to know if processing succeeded before continuing
- When handlers are fast and you want immediate feedback

**Example:**
```go
bus := NewInMemoryEventBus(false) // Synchronous

bus.Subscribe("order.placed", validateOrder)
bus.Subscribe("order.placed", reserveInventory)
bus.Subscribe("order.placed", chargePayment)

// If validateOrder fails, reserveInventory and chargePayment won't run
err := bus.Publish(ctx, OrderPlacedEvent{...})
if err != nil {
    // Handle error immediately
}
```

#### Asynchronous Execution (`async = true`)

**Characteristics:**
- Each handler runs in its own goroutine
- Handlers execute concurrently and independently
- Errors are logged but don't stop other handlers
- Publisher doesn't wait for handlers to complete
- Fire-and-forget pattern

**Use Cases:**
- When handlers are independent and order doesn't matter
- When you want maximum throughput
- For side effects (logging, notifications, analytics)
- When handlers might be slow and shouldn't block the publisher

**Example:**
```go
bus := NewInMemoryEventBus(true) // Asynchronous

bus.Subscribe("user.created", sendWelcomeEmail)    // Might take 2 seconds
bus.Subscribe("user.created", updateAnalytics)    // Might take 1 second
bus.Subscribe("user.created", sendSlackNotification) // Might take 500ms

// All handlers run concurrently, publisher doesn't wait
bus.Publish(ctx, UserCreatedEvent{...})
// Returns immediately, handlers run in background
```

### How It Works Internally

#### Handler Registration Flow

```mermaid
graph LR
    A[Subscribe Called] -->|1. Acquire Lock| B[Get Handler List]
    B -->|2. Append Handler| C[Update Map]
    C -->|3. Release Lock| D[Handler Registered]
    
    style A fill:#e1f5ff
    style D fill:#e8f5e9
```

**Step-by-Step:**
1. `Subscribe()` is called with event type and handler function
2. Write lock is acquired (`Lock()`)
3. Handler is appended to the slice for that event type
4. Lock is released
5. Handler is now registered and will receive future events

#### Event Publishing Flow

```mermaid
graph TB
    A[Publish Called] -->|1. Get Event Type| B[Acquire Read Lock]
    B -->|2. Lookup Handlers| C{Handlers Found?}
    C -->|No| D[Return nil]
    C -->|Yes| E[Copy Handler List]
    E -->|3. Release Lock| F{Async Mode?}
    F -->|Yes| G[Launch Goroutines]
    F -->|No| H[Execute Sequentially]
    G --> I[All Handlers Run Concurrently]
    H --> J[Execute One by One]
    I --> K[Complete]
    J --> L{Error?}
    L -->|Yes| M[Return Error]
    L -->|No| K
    
    style A fill:#e1f5ff
    style K fill:#e8f5e9
    style M fill:#ffebee
```

**Detailed Flow:**

1. **Event Type Extraction**: `event.Type()` returns the event type string
2. **Handler Lookup**: Read lock acquired, handlers retrieved from map
3. **Handler Copying**: Create a copy of the handlers slice (avoids holding lock during execution)
4. **Lock Release**: Release read lock immediately
5. **Execution**:
   - **Async**: Launch goroutine for each handler
   - **Sync**: Call handlers sequentially, return on first error

#### Internal Data Structure

```
handlers map[string][]EventHandler
├── "user.created" → [Handler1, Handler2, Handler3]
├── "order.placed" → [Handler1]
└── "payment.completed" → [Handler1, Handler2]
```

**Key Points:**
- Map key: Event type string (unique identifier)
- Map value: Slice of handler functions (multiple handlers per type)
- Thread-safe access via `sync.RWMutex`
- Handlers are stored as function references

### Limitations

The basic in-memory event bus has several limitations that production systems must address:

#### 1. No Persistence

**Problem:** Events are stored only in memory. If the application crashes:
- Events in transit are lost
- No audit trail
- Cannot replay events

**Impact:** Critical events (e.g., payment processing) cannot be lost.

**Production Solution:** Outbox pattern with database persistence (covered in [Event Persistence Strategies](#event-persistence-strategies)).

#### 2. No Guaranteed Delivery

**Problem:** If a handler fails:
- In async mode: Error is logged but event is lost
- In sync mode: Error stops execution, but event isn't retried
- No mechanism to ensure eventual delivery

**Impact:** Important side effects (e.g., sending emails) might not happen.

**Production Solution:** Retry logic with exponential backoff and Dead Letter Queue (covered in [Guaranteed Delivery](#guaranteed-delivery)).

#### 3. No Retry Mechanism

**Problem:** Transient failures (network timeouts, temporary database locks) cause permanent failures.

**Impact:** System becomes brittle under load or during partial outages.

**Production Solution:** Automatic retries with exponential backoff.

#### 4. No Monitoring/Observability

**Problem:** No visibility into:
- How many events are published
- How many events are processed successfully
- How long handlers take to execute
- Which handlers are failing
- Queue depth or backlog

**Impact:** Difficult to debug issues, no performance metrics, no alerting.

**Production Solution:** Prometheus metrics, structured logging, distributed tracing (covered in [Monitoring and Observability](#monitoring-and-observability)).

#### 5. Limited Scalability

**Problem:**
- Each async handler creates a new goroutine (no pooling)
- No rate limiting
- No batch processing
- No prioritization

**Impact:** Under high load, system can be overwhelmed with goroutines.

**Production Solution:** Handler pooling, batch processing, rate limiting (covered in [Scalability Optimizations](#scalability-optimizations)).

#### 6. Basic Error Handling

**Problem:**
- Async mode: Errors are only logged, no recovery
- Sync mode: First error stops all handlers
- No circuit breaker pattern
- No timeout handling
- No graceful degradation

**Impact:** Cascading failures, no resilience patterns.

**Production Solution:** Circuit breakers, timeouts, graceful degradation (covered in [Error Handling and Resilience](#error-handling-and-resilience)).

#### 7. No Idempotency

**Problem:** If an event is published twice (due to retries or bugs), handlers process it twice.

**Impact:** Duplicate side effects (e.g., sending two emails, charging twice).

**Production Solution:** Idempotency keys and deduplication.

### Usage Example

Here's a complete example showing both synchronous and asynchronous modes:

```go
package main

import (
    "context"
    "fmt"
    "time"
)

// Define events
type UserCreatedEvent struct {
    UserID  string
    Email   string
    CreatedAt time.Time
}

func (e UserCreatedEvent) Type() string {
    return "user.created"
}

type OrderPlacedEvent struct {
    OrderID string
    UserID  string
    Amount  float64
}

func (e OrderPlacedEvent) Type() string {
    return "order.placed"
}

func main() {
    ctx := context.Background()
    
    // Example 1: Synchronous Event Bus
    fmt.Println("=== Synchronous Event Bus ===")
    syncBus := NewInMemoryEventBus(false)
    
    syncBus.Subscribe("user.created", func(ctx context.Context, event Event) error {
        userEvent := event.(UserCreatedEvent)
        fmt.Printf("Handler 1: Sending welcome email to %s\n", userEvent.Email)
        time.Sleep(100 * time.Millisecond) // Simulate work
        return nil
    })
    
    syncBus.Subscribe("user.created", func(ctx context.Context, event Event) error {
        userEvent := event.(UserCreatedEvent)
        fmt.Printf("Handler 2: Creating user profile for %s\n", userEvent.UserID)
        time.Sleep(50 * time.Millisecond)
        return nil
    })
    
    // Publish event - handlers execute sequentially
    start := time.Now()
    err := syncBus.Publish(ctx, UserCreatedEvent{
        UserID:    "123",
        Email:     "user@example.com",
        CreatedAt: time.Now(),
    })
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    }
    fmt.Printf("Synchronous execution took: %v\n\n", time.Since(start))
    
    // Example 2: Asynchronous Event Bus
    fmt.Println("=== Asynchronous Event Bus ===")
    asyncBus := NewInMemoryEventBus(true)
    
    asyncBus.Subscribe("order.placed", func(ctx context.Context, event Event) error {
        orderEvent := event.(OrderPlacedEvent)
        fmt.Printf("Handler 1: Processing payment for order %s\n", orderEvent.OrderID)
        time.Sleep(200 * time.Millisecond)
        return nil
    })
    
    asyncBus.Subscribe("order.placed", func(ctx context.Context, event Event) error {
        orderEvent := event.(OrderPlacedEvent)
        fmt.Printf("Handler 2: Sending confirmation email for order %s\n", orderEvent.OrderID)
        time.Sleep(150 * time.Millisecond)
        return nil
    })
    
    asyncBus.Subscribe("order.placed", func(ctx context.Context, event Event) error {
        orderEvent := event.(OrderPlacedEvent)
        fmt.Printf("Handler 3: Updating inventory for order %s\n", orderEvent.OrderID)
        time.Sleep(100 * time.Millisecond)
        return nil
    })
    
    // Publish event - handlers execute concurrently
    start = time.Now()
    err = asyncBus.Publish(ctx, OrderPlacedEvent{
        OrderID: "ORD-456",
        UserID:  "123",
        Amount:  99.99,
    })
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    }
    fmt.Printf("Publish returned immediately, took: %v\n", time.Since(start))
    
    // Wait for async handlers to complete
    time.Sleep(300 * time.Millisecond)
    fmt.Println("All async handlers completed")
}
```

**Expected Output:**
```
=== Synchronous Event Bus ===
Handler 1: Sending welcome email to user@example.com
Handler 2: Creating user profile for 123
Synchronous execution took: 150ms

=== Asynchronous Event Bus ===
Publish returned immediately, took: <1ms
Handler 3: Updating inventory for order ORD-456
Handler 1: Processing payment for order ORD-456
Handler 2: Sending confirmation email for order ORD-456
All async handlers completed
```

**Key Observations:**
- Synchronous: Total time = sum of all handler times (150ms)
- Asynchronous: Publish returns immediately, handlers run concurrently
- Async handlers complete in ~200ms (longest handler), not 450ms (sum)

---

## Event Persistence Strategies

### Problem: No Persistence

Basic in-process event buses lose events on application crash. Production systems need event persistence.

### Solution 1: Database Transaction Integration

Store events in the same transaction as business data.

```go
// shared/events/persistent_bus.go
package events

import (
    "context"
    "database/sql"
    "encoding/json"
    "time"
)

type PersistentEventBus struct {
    bus      *InMemoryEventBus
    db       *sql.DB
    outbox   *OutboxStore
}

type OutboxStore struct {
    db *sql.DB
}

type OutboxEvent struct {
    ID        string
    EventType string
    Payload   []byte
    CreatedAt time.Time
    Status    string // "pending", "published", "failed"
}

func NewPersistentEventBus(db *sql.DB, async bool) *PersistentEventBus {
    return &PersistentEventBus{
        bus:    NewInMemoryEventBus(async),
        db:     db,
        outbox: NewOutboxStore(db),
    }
}

// PublishWithTransaction publishes event within a database transaction
func (b *PersistentEventBus) PublishWithTransaction(ctx context.Context, tx *sql.Tx, event Event) error {
    // Serialize event
    payload, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    // Store in outbox table
    _, err = tx.ExecContext(ctx, `
        INSERT INTO event_outbox (id, event_type, payload, status, created_at)
        VALUES ($1, $2, $3, $4, $5)
    `, generateID(), event.Type(), payload, "pending", time.Now())
    
    if err != nil {
        return fmt.Errorf("failed to store event in outbox: %w", err)
    }
    
    // Commit transaction (event is now persisted)
    // Event will be published by outbox processor
    
    return nil
}
```

### Solution 2: Outbox Pattern

The outbox pattern ensures events are stored atomically with business data.

```go
// Database schema
CREATE TABLE event_outbox (
    id VARCHAR(255) PRIMARY KEY,
    event_type VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    published_at TIMESTAMP,
    retry_count INT DEFAULT 0,
    error_message TEXT
);

CREATE INDEX idx_outbox_status ON event_outbox(status, created_at);
```

**Outbox Processor:**

```go
// shared/events/outbox_processor.go
package events

type OutboxProcessor struct {
    db       *sql.DB
    eventBus *InMemoryEventBus
    interval time.Duration
    stop     chan struct{}
}

func NewOutboxProcessor(db *sql.DB, eventBus *InMemoryEventBus, interval time.Duration) *OutboxProcessor {
    return &OutboxProcessor{
        db:       db,
        eventBus: eventBus,
        interval: interval,
        stop:     make(chan struct{}),
    }
}

func (p *OutboxProcessor) Start(ctx context.Context) {
    ticker := time.NewTicker(p.interval)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            return
        case <-p.stop:
            return
        case <-ticker.C:
            p.processOutbox(ctx)
        }
    }
}

func (p *OutboxProcessor) processOutbox(ctx context.Context) {
    // Fetch pending events
    rows, err := p.db.QueryContext(ctx, `
        SELECT id, event_type, payload, retry_count
        FROM event_outbox
        WHERE status = 'pending'
        ORDER BY created_at ASC
        LIMIT 100
        FOR UPDATE SKIP LOCKED
    `)
    if err != nil {
        log.Printf("Failed to fetch outbox events: %v", err)
        return
    }
    defer rows.Close()
    
    for rows.Next() {
        var eventID, eventType string
        var payload []byte
        var retryCount int
        
        if err := rows.Scan(&eventID, &eventType, &payload, &retryCount); err != nil {
            log.Printf("Failed to scan event: %v", err)
            continue
        }
        
        // Deserialize event
        event := p.deserializeEvent(eventType, payload)
        if event == nil {
            p.markAsFailed(ctx, eventID, "unknown event type")
            continue
        }
        
        // Publish event
        if err := p.eventBus.Publish(ctx, event); err != nil {
            // Increment retry count
            p.incrementRetry(ctx, eventID, retryCount+1)
            continue
        }
        
        // Mark as published
        p.markAsPublished(ctx, eventID)
    }
}

func (p *OutboxProcessor) markAsPublished(ctx context.Context, eventID string) {
    _, err := p.db.ExecContext(ctx, `
        UPDATE event_outbox
        SET status = 'published', published_at = NOW()
        WHERE id = $1
    `, eventID)
    if err != nil {
        log.Printf("Failed to mark event as published: %v", err)
    }
}

func (p *OutboxProcessor) incrementRetry(ctx context.Context, eventID string, retryCount int) {
    if retryCount >= 5 {
        p.markAsFailed(ctx, eventID, "max retries exceeded")
        return
    }
    
    _, err := p.db.ExecContext(ctx, `
        UPDATE event_outbox
        SET retry_count = $1, status = 'pending'
        WHERE id = $2
    `, retryCount, eventID)
    if err != nil {
        log.Printf("Failed to increment retry: %v", err)
    }
}

func (p *OutboxProcessor) markAsFailed(ctx context.Context, eventID, errorMsg string) {
    _, err := p.db.ExecContext(ctx, `
        UPDATE event_outbox
        SET status = 'failed', error_message = $1
        WHERE id = $2
    `, errorMsg, eventID)
    if err != nil {
        log.Printf("Failed to mark event as failed: %v", err)
    }
}
```

**Usage Example:**

```go
// In your service
func (s *UserService) CreateUser(ctx context.Context, email, password string) (*User, error) {
    // Start transaction
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback()
    
    // Create user
    user, err := s.createUserInTx(ctx, tx, email, password)
    if err != nil {
        return nil, err
    }
    
    // Publish event in same transaction
    event := UserCreatedEvent{
        UserID:    user.ID,
        Email:     user.Email,
        CreatedAt: time.Now(),
    }
    if err := s.eventBus.PublishWithTransaction(ctx, tx, event); err != nil {
        return nil, err
    }
    
    // Commit transaction (both user and event are persisted)
    if err := tx.Commit(); err != nil {
        return nil, err
    }
    
    return user, nil
}
```

### Solution 3: Event Store Pattern

Store all events as the source of truth.

```go
// shared/events/event_store.go
package events

type EventStore interface {
    Append(ctx context.Context, streamID string, event Event) error
    GetEvents(ctx context.Context, streamID string) ([]Event, error)
    GetEventsSince(ctx context.Context, streamID string, since time.Time) ([]Event, error)
}

type PostgresEventStore struct {
    db *sql.DB
}

func (s *PostgresEventStore) Append(ctx context.Context, streamID string, event Event) error {
    payload, err := json.Marshal(event)
    if err != nil {
        return err
    }
    
    _, err = s.db.ExecContext(ctx, `
        INSERT INTO event_store (stream_id, event_type, payload, occurred_at)
        VALUES ($1, $2, $3, $4)
    `, streamID, event.Type(), payload, time.Now())
    
    return err
}

// Replay events to reconstruct state
func (s *PostgresEventStore) Replay(ctx context.Context, streamID string, handler EventHandler) error {
    events, err := s.GetEvents(ctx, streamID)
    if err != nil {
        return err
    }
    
    for _, event := range events {
        if err := handler(ctx, event); err != nil {
            return err
        }
    }
    
    return nil
}
```

---

## Guaranteed Delivery

### Problem: No Guaranteed Delivery

Basic event buses don't guarantee delivery. If a handler fails, the event is lost.

### Solution 1: Retry with Exponential Backoff

```go
// shared/events/retry_handler.go
package events

import (
    "context"
    "math"
    "time"
)

type RetryConfig struct {
    MaxRetries    int
    InitialDelay  time.Duration
    MaxDelay      time.Duration
    BackoffFactor float64
}

type RetryHandler struct {
    handler EventHandler
    config  RetryConfig
}

func NewRetryHandler(handler EventHandler, config RetryConfig) *RetryHandler {
    return &RetryHandler{
        handler: handler,
        config:  config,
    }
}

func (r *RetryHandler) Handle(ctx context.Context, event Event) error {
    var lastErr error
    
    for attempt := 0; attempt <= r.config.MaxRetries; attempt++ {
        if attempt > 0 {
            // Calculate delay with exponential backoff
            delay := r.calculateDelay(attempt)
            
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(delay):
                // Continue retry
            }
        }
        
        // Try to handle event
        err := r.handler(ctx, event)
        if err == nil {
            return nil // Success
        }
        
        lastErr = err
        log.Printf("Handler attempt %d failed: %v", attempt+1, err)
    }
    
    return fmt.Errorf("handler failed after %d attempts: %w", r.config.MaxRetries+1, lastErr)
}

func (r *RetryHandler) calculateDelay(attempt int) time.Duration {
    delay := float64(r.config.InitialDelay) * math.Pow(r.config.BackoffFactor, float64(attempt))
    
    if delay > float64(r.config.MaxDelay) {
        delay = float64(r.config.MaxDelay)
    }
    
    return time.Duration(delay)
}
```

### Solution 2: Dead Letter Queue

Store failed events for manual inspection and retry.

```go
// shared/events/dead_letter_queue.go
package events

type DeadLetterQueue struct {
    db *sql.DB
}

type DeadLetterEvent struct {
    ID           string
    EventType    string
    Payload      []byte
    Error        string
    FailedAt     time.Time
    RetryCount   int
    LastAttempt  time.Time
}

func NewDeadLetterQueue(db *sql.DB) *DeadLetterQueue {
    return &DeadLetterQueue{db: db}
}

func (dlq *DeadLetterQueue) Store(ctx context.Context, event Event, err error, retryCount int) error {
    payload, _ := json.Marshal(event)
    
    _, dbErr := dlq.db.ExecContext(ctx, `
        INSERT INTO dead_letter_queue (id, event_type, payload, error, retry_count, failed_at)
        VALUES ($1, $2, $3, $4, $5, $6)
    `, generateID(), event.Type(), payload, err.Error(), retryCount, time.Now())
    
    return dbErr
}

func (dlq *DeadLetterQueue) Retry(ctx context.Context, eventID string, handler EventHandler) error {
    var dlqEvent DeadLetterEvent
    err := dlq.db.QueryRowContext(ctx, `
        SELECT id, event_type, payload, error, retry_count
        FROM dead_letter_queue
        WHERE id = $1
    `, eventID).Scan(&dlqEvent.ID, &dlqEvent.EventType, &dlqEvent.Payload, &dlqEvent.Error, &dlqEvent.RetryCount)
    
    if err != nil {
        return err
    }
    
    // Deserialize and retry
    event := deserializeEvent(dlqEvent.EventType, dlqEvent.Payload)
    if err := handler(ctx, event); err != nil {
        // Update retry count
        dlq.db.ExecContext(ctx, `
            UPDATE dead_letter_queue
            SET retry_count = retry_count + 1, last_attempt = NOW()
            WHERE id = $1
        `, eventID)
        return err
    }
    
    // Remove from DLQ on success
    dlq.db.ExecContext(ctx, `DELETE FROM dead_letter_queue WHERE id = $1`, eventID)
    return nil
}
```

### Solution 3: Handler Acknowledgment

Handlers must explicitly acknowledge successful processing.

```go
// shared/events/acknowledgment_bus.go
package events

type AcknowledgmentEventBus struct {
    bus           *InMemoryEventBus
    pendingEvents map[string]*PendingEvent
    mu            sync.RWMutex
    timeout       time.Duration
}

type PendingEvent struct {
    Event     Event
    HandlerID string
    Published time.Time
    Acked     bool
}

func (b *AcknowledgmentEventBus) Publish(ctx context.Context, event Event) error {
    eventID := generateID()
    
    // Store as pending
    b.mu.Lock()
    b.pendingEvents[eventID] = &PendingEvent{
        Event:     event,
        Published: time.Now(),
        Acked:     false,
    }
    b.mu.Unlock()
    
    // Publish with event ID
    return b.bus.Publish(ctx, event)
}

func (b *AcknowledgmentEventBus) Acknowledge(eventID string) error {
    b.mu.Lock()
    defer b.mu.Unlock()
    
    pending, exists := b.pendingEvents[eventID]
    if !exists {
        return fmt.Errorf("event not found: %s", eventID)
    }
    
    pending.Acked = true
    delete(b.pendingEvents, eventID)
    return nil
}

// Check for unacknowledged events
func (b *AcknowledgmentEventBus) CheckPending(ctx context.Context) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            b.processPending(ctx)
        }
    }
}

func (b *AcknowledgmentEventBus) processPending(ctx context.Context) {
    b.mu.RLock()
    now := time.Now()
    var toRetry []string
    
    for eventID, pending := range b.pendingEvents {
        if !pending.Acked && now.Sub(pending.Published) > b.timeout {
            toRetry = append(toRetry, eventID)
        }
    }
    b.mu.RUnlock()
    
    // Retry unacknowledged events
    for _, eventID := range toRetry {
        b.mu.RLock()
        pending := b.pendingEvents[eventID]
        b.mu.RUnlock()
        
        // Republish
        b.bus.Publish(ctx, pending.Event)
    }
}
```

### Solution 4: Idempotency

Ensure handlers can safely process the same event multiple times.

```go
// shared/events/idempotent_handler.go
package events

type IdempotentHandler struct {
    handler EventHandler
    store   IdempotencyStore
}

type IdempotencyStore interface {
    IsProcessed(ctx context.Context, eventID string) (bool, error)
    MarkProcessed(ctx context.Context, eventID string) error
}

type InMemoryIdempotencyStore struct {
    processed map[string]bool
    mu        sync.RWMutex
}

func (h *IdempotentHandler) Handle(ctx context.Context, event Event) error {
    eventID := getEventID(event) // Extract unique ID from event
    
    // Check if already processed
    processed, err := h.store.IsProcessed(ctx, eventID)
    if err != nil {
        return err
    }
    
    if processed {
        log.Printf("Event %s already processed, skipping", eventID)
        return nil // Already processed, skip
    }
    
    // Process event
    if err := h.handler(ctx, event); err != nil {
        return err
    }
    
    // Mark as processed
    return h.store.MarkProcessed(ctx, eventID)
}
```

---

## Monitoring and Observability

### Problem: No Monitoring

Basic event buses provide no visibility into event processing.

### Solution 1: Prometheus Metrics

```go
// shared/events/metrics.go
package events

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    eventsPublished = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "eventbus_events_published_total",
            Help: "Total number of events published",
        },
        []string{"event_type"},
    )
    
    eventsProcessed = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "eventbus_events_processed_total",
            Help: "Total number of events processed",
        },
        []string{"event_type", "status"},
    )
    
    eventProcessingDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "eventbus_event_processing_duration_seconds",
            Help:    "Time spent processing events",
            Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
        },
        []string{"event_type"},
    )
    
    handlerQueueDepth = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "eventbus_handler_queue_depth",
            Help: "Number of events waiting to be processed",
        },
        []string{"event_type"},
    )
    
    handlerErrors = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "eventbus_handler_errors_total",
            Help: "Total number of handler errors",
        },
        []string{"event_type", "handler", "error_type"},
    )
)

type MetricsMiddleware struct{}

func (m *MetricsMiddleware) Wrap(handler EventHandler) EventHandler {
    return func(ctx context.Context, event Event) error {
        eventType := event.Type()
        start := time.Now()
        
        // Increment queue depth
        handlerQueueDepth.WithLabelValues(eventType).Inc()
        defer handlerQueueDepth.WithLabelValues(eventType).Dec()
        
        // Process event
        err := handler(ctx, event)
        
        // Record metrics
        duration := time.Since(start).Seconds()
        eventProcessingDuration.WithLabelValues(eventType).Observe(duration)
        
        status := "success"
        if err != nil {
            status = "error"
            handlerErrors.WithLabelValues(eventType, "unknown", err.Error()).Inc()
        }
        
        eventsProcessed.WithLabelValues(eventType, status).Inc()
        
        return err
    }
}
```

### Solution 2: Structured Logging

```go
// shared/events/logging.go
package events

import (
    "context"
    "log/slog"
)

type LoggingMiddleware struct {
    logger *slog.Logger
}

func NewLoggingMiddleware(logger *slog.Logger) *LoggingMiddleware {
    return &LoggingMiddleware{logger: logger}
}

func (m *LoggingMiddleware) Wrap(handler EventHandler) EventHandler {
    return func(ctx context.Context, event Event) error {
        eventID := getEventID(event)
        eventType := event.Type()
        
        m.logger.Info("Processing event",
            "event_id", eventID,
            "event_type", eventType,
            "timestamp", time.Now(),
        )
        
        start := time.Now()
        err := handler(ctx, event)
        duration := time.Since(start)
        
        if err != nil {
            m.logger.Error("Event processing failed",
                "event_id", eventID,
                "event_type", eventType,
                "duration", duration,
                "error", err,
            )
        } else {
            m.logger.Info("Event processed successfully",
                "event_id", eventID,
                "event_type", eventType,
                "duration", duration,
            )
        }
        
        return err
    }
}
```

### Solution 3: Distributed Tracing

```go
// shared/events/tracing.go
package events

import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/trace"
)

type TracingMiddleware struct {
    tracer trace.Tracer
}

func NewTracingMiddleware() *TracingMiddleware {
    return &TracingMiddleware{
        tracer: otel.Tracer("eventbus"),
    }
}

func (m *TracingMiddleware) Wrap(handler EventHandler) EventHandler {
    return func(ctx context.Context, event Event) error {
        ctx, span := m.tracer.Start(ctx, "event.process",
            trace.WithAttributes(
                attribute.String("event.type", event.Type()),
                attribute.String("event.id", getEventID(event)),
            ),
        )
        defer span.End()
        
        err := handler(ctx, event)
        
        if err != nil {
            span.RecordError(err)
            span.SetStatus(codes.Error, err.Error())
        } else {
            span.SetStatus(codes.Ok, "success")
        }
        
        return err
    }
}
```

### Solution 4: Health Checks

```go
// shared/events/health.go
package events

type HealthChecker struct {
    bus           *ProductionEventBus
    maxQueueDepth int
    maxLatency    time.Duration
}

func (h *HealthChecker) Check(ctx context.Context) error {
    // Check queue depth
    depth := h.bus.GetQueueDepth()
    if depth > h.maxQueueDepth {
        return fmt.Errorf("queue depth too high: %d", depth)
    }
    
    // Check processing latency
    latency := h.bus.GetAverageLatency()
    if latency > h.maxLatency {
        return fmt.Errorf("latency too high: %v", latency)
    }
    
    // Check dead letter queue size
    dlqSize := h.bus.GetDLQSize()
    if dlqSize > 100 {
        return fmt.Errorf("dead letter queue too large: %d", dlqSize)
    }
    
    return nil
}
```

---

## Scalability Optimizations

### Problem: Limited Scalability

Basic implementations don't scale well under high load.

### Solution 1: Handler Pooling

Reuse goroutines instead of creating new ones.

```go
// shared/events/handler_pool.go
package events

type HandlerPool struct {
    workers    int
    jobQueue   chan Job
    workerPool chan chan Job
    quit       chan bool
}

type Job struct {
    Event   Event
    Handler EventHandler
    Context context.Context
}

func NewHandlerPool(workers int, queueSize int) *HandlerPool {
    return &HandlerPool{
        workers:    workers,
        jobQueue:   make(chan Job, queueSize),
        workerPool: make(chan chan Job, workers),
        quit:       make(chan bool),
    }
}

func (p *HandlerPool) Start() {
    for i := 0; i < p.workers; i++ {
        worker := NewWorker(p.workerPool)
        worker.Start()
    }
    
    go p.dispatch()
}

func (p *HandlerPool) dispatch() {
    for {
        select {
        case job := <-p.jobQueue:
            go func() {
                worker := <-p.workerPool
                worker <- job
            }()
        case <-p.quit:
            return
        }
    }
}

func (p *HandlerPool) Submit(job Job) {
    p.jobQueue <- job
}

type Worker struct {
    workerPool chan chan Job
    jobChannel chan Job
    quit       chan bool
}

func NewWorker(workerPool chan chan Job) *Worker {
    return &Worker{
        workerPool: workerPool,
        jobChannel: make(chan Job),
        quit:       make(chan bool),
    }
}

func (w *Worker) Start() {
    go func() {
        for {
            w.workerPool <- w.jobChannel
            
            select {
            case job := <-w.jobChannel:
                job.Handler(job.Context, job.Event)
            case <-w.quit:
                return
            }
        }
    }()
}
```

### Solution 2: Batch Processing

Process multiple events together.

```go
// shared/events/batch_processor.go
package events

type BatchProcessor struct {
    batchSize    int
    flushInterval time.Duration
    batches      map[string][]Event
    mu           sync.RWMutex
    handlers     map[string][]EventHandler
}

func (p *BatchProcessor) ProcessBatch(ctx context.Context, eventType string) {
    p.mu.Lock()
    batch := p.batches[eventType]
    p.batches[eventType] = []Event{} // Clear batch
    p.mu.Unlock()
    
    if len(batch) == 0 {
        return
    }
    
    handlers := p.handlers[eventType]
    for _, handler := range handlers {
        // Process batch
        for _, event := range batch {
            handler(ctx, event)
        }
    }
}
```

### Solution 3: Event Filtering

Skip unnecessary processing.

```go
// shared/events/filter.go
package events

type EventFilter func(Event) bool

type FilteredEventBus struct {
    bus     *InMemoryEventBus
    filters map[string][]EventFilter
    mu      sync.RWMutex
}

func (b *FilteredEventBus) AddFilter(eventType string, filter EventFilter) {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.filters[eventType] = append(b.filters[eventType], filter)
}

func (b *FilteredEventBus) Publish(ctx context.Context, event Event) error {
    eventType := event.Type()
    
    // Check filters
    b.mu.RLock()
    filters := b.filters[eventType]
    b.mu.RUnlock()
    
    for _, filter := range filters {
        if !filter(event) {
            return nil // Event filtered out
        }
    }
    
    return b.bus.Publish(ctx, event)
}
```

### Solution 4: Rate Limiting

Control event processing rate.

```go
// shared/events/rate_limiter.go
package events

import "golang.org/x/time/rate"

type RateLimitedEventBus struct {
    bus      *InMemoryEventBus
    limiter  *rate.Limiter
}

func NewRateLimitedEventBus(bus *InMemoryEventBus, eventsPerSecond float64) *RateLimitedEventBus {
    return &RateLimitedEventBus{
        bus:     bus,
        limiter: rate.NewLimiter(rate.Limit(eventsPerSecond), int(eventsPerSecond)),
    }
}

func (b *RateLimitedEventBus) Publish(ctx context.Context, event Event) error {
    if err := b.limiter.Wait(ctx); err != nil {
        return err
    }
    return b.bus.Publish(ctx, event)
}
```

---

## Error Handling and Resilience

### Solution 1: Circuit Breaker

Prevent cascading failures.

```go
// shared/events/circuit_breaker.go
package events

type CircuitBreaker struct {
    maxFailures  int
    resetTimeout time.Duration
    failures     int
    lastFailure  time.Time
    state        string // "closed", "open", "half-open"
    mu           sync.RWMutex
}

func (cb *CircuitBreaker) Execute(handler EventHandler) EventHandler {
    return func(ctx context.Context, event Event) error {
        cb.mu.RLock()
        state := cb.state
        cb.mu.RUnlock()
        
        if state == "open" {
            if time.Since(cb.lastFailure) > cb.resetTimeout {
                cb.mu.Lock()
                cb.state = "half-open"
                cb.mu.Unlock()
            } else {
                return errors.New("circuit breaker is open")
            }
        }
        
        err := handler(ctx, event)
        
        cb.mu.Lock()
        if err != nil {
            cb.failures++
            cb.lastFailure = time.Now()
            if cb.failures >= cb.maxFailures {
                cb.state = "open"
            }
        } else {
            cb.failures = 0
            cb.state = "closed"
        }
        cb.mu.Unlock()
        
        return err
    }
}
```

### Solution 2: Timeout Handling

```go
// shared/events/timeout.go
package events

type TimeoutMiddleware struct {
    timeout time.Duration
}

func (m *TimeoutMiddleware) Wrap(handler EventHandler) EventHandler {
    return func(ctx context.Context, event Event) error {
        ctx, cancel := context.WithTimeout(ctx, m.timeout)
        defer cancel()
        
        done := make(chan error, 1)
        go func() {
            done <- handler(ctx, event)
        }()
        
        select {
        case err := <-done:
            return err
        case <-ctx.Done():
            return fmt.Errorf("handler timeout after %v", m.timeout)
        }
    }
}
```

### Solution 3: Graceful Degradation

```go
// shared/events/graceful_degradation.go
package events

type GracefulDegradationHandler struct {
    primary   EventHandler
    fallback  EventHandler
    threshold int
    failures  int
    mu        sync.RWMutex
}

func (h *GracefulDegradationHandler) Handle(ctx context.Context, event Event) error {
    h.mu.RLock()
    useFallback := h.failures >= h.threshold
    h.mu.RUnlock()
    
    var handler EventHandler
    if useFallback {
        handler = h.fallback
    } else {
        handler = h.primary
    }
    
    err := handler(ctx, event)
    
    h.mu.Lock()
    if err != nil {
        h.failures++
    } else {
        h.failures = 0 // Reset on success
    }
    h.mu.Unlock()
    
    return err
}
```

---

## Best Practices

### 1. Code Organization

```
shared/events/
├── event.go              # Event interface
├── event_bus.go          # EventBus interface
├── in_memory_bus.go      # Basic implementation
├── persistent_bus.go     # Persistence layer
├── outbox.go             # Outbox pattern
├── retry.go              # Retry logic
├── dead_letter_queue.go  # DLQ
├── metrics.go            # Metrics
├── logging.go            # Logging
├── tracing.go            # Tracing
├── middleware.go         # Middleware
└── pool.go               # Handler pooling
```

### 2. Configuration Management

```go
// config/event_bus.go
type EventBusConfig struct {
    Async              bool
    MaxRetries         int
    RetryInitialDelay  time.Duration
    RetryMaxDelay      time.Duration
    HandlerTimeout     time.Duration
    WorkerPoolSize     int
    QueueSize          int
    EnableMetrics      bool
    EnableTracing      bool
    OutboxInterval     time.Duration
}

func LoadEventBusConfig() *EventBusConfig {
    return &EventBusConfig{
        Async:             getEnvBool("EVENT_BUS_ASYNC", true),
        MaxRetries:        getEnvInt("EVENT_BUS_MAX_RETRIES", 3),
        RetryInitialDelay: getEnvDuration("EVENT_BUS_RETRY_DELAY", 1*time.Second),
        HandlerTimeout:    getEnvDuration("EVENT_BUS_TIMEOUT", 30*time.Second),
        WorkerPoolSize:    getEnvInt("EVENT_BUS_WORKERS", 10),
        EnableMetrics:     getEnvBool("EVENT_BUS_METRICS", true),
    }
}
```

### 3. Testing

```go
// Test with real database
func TestPersistentEventBus(t *testing.T) {
    db := setupTestDB(t)
    defer db.Close()
    
    bus := NewPersistentEventBus(db, false)
    processor := NewOutboxProcessor(db, bus.bus, 1*time.Second)
    
    ctx := context.Background()
    go processor.Start(ctx)
    
    // Test publishing
    event := UserCreatedEvent{UserID: "123"}
    err := bus.PublishWithTransaction(ctx, db, event)
    assert.NoError(t, err)
    
    // Wait for processing
    time.Sleep(2 * time.Second)
    
    // Verify event was processed
    // ...
}
```

---

## Complete Production Implementation

### Full Production Event Bus

```go
// shared/events/production_bus.go
package events

type ProductionEventBus struct {
    bus            *InMemoryEventBus
    outbox         *OutboxStore
    dlq            *DeadLetterQueue
    metrics        *MetricsMiddleware
    logging        *LoggingMiddleware
    tracing        *TracingMiddleware
    retry          *RetryHandler
    circuitBreaker *CircuitBreaker
    pool           *HandlerPool
    config         *EventBusConfig
}

func NewProductionEventBus(db *sql.DB, config *EventBusConfig) *ProductionEventBus {
    bus := NewInMemoryEventBus(config.Async)
    
    // Initialize components
    outbox := NewOutboxStore(db)
    dlq := NewDeadLetterQueue(db)
    metrics := &MetricsMiddleware{}
    logging := NewLoggingMiddleware(slog.Default())
    tracing := NewTracingMiddleware()
    
    // Apply middleware
    bus.Use(metrics.Wrap)
    bus.Use(logging.Wrap)
    bus.Use(tracing.Wrap)
    
    // Initialize handler pool
    pool := NewHandlerPool(config.WorkerPoolSize, config.QueueSize)
    pool.Start()
    
    return &ProductionEventBus{
        bus:            bus,
        outbox:         outbox,
        dlq:            dlq,
        metrics:        metrics,
        logging:        logging,
        tracing:        tracing,
        pool:           pool,
        config:         config,
    }
}

func (b *ProductionEventBus) Publish(ctx context.Context, event Event) error {
    // Increment published counter
    eventsPublished.WithLabelValues(event.Type()).Inc()
    
    // Publish to in-memory bus
    return b.bus.Publish(ctx, event)
}

func (b *ProductionEventBus) PublishWithPersistence(ctx context.Context, tx *sql.Tx, event Event) error {
    // Store in outbox
    return b.outbox.Store(ctx, tx, event)
}

func (b *ProductionEventBus) Subscribe(eventType string, handler EventHandler) {
    // Wrap handler with all middleware
    wrappedHandler := handler
    
    // Retry
    wrappedHandler = NewRetryHandler(wrappedHandler, RetryConfig{
        MaxRetries:    b.config.MaxRetries,
        InitialDelay:  b.config.RetryInitialDelay,
        MaxDelay:      b.config.RetryMaxDelay,
        BackoffFactor: 2.0,
    }).Handle
    
    // Circuit breaker
    wrappedHandler = b.circuitBreaker.Execute(wrappedHandler)
    
    // Timeout
    wrappedHandler = NewTimeoutMiddleware(b.config.HandlerTimeout).Wrap(wrappedHandler)
    
    // Metrics, logging, tracing
    wrappedHandler = b.metrics.Wrap(wrappedHandler)
    wrappedHandler = b.logging.Wrap(wrappedHandler)
    wrappedHandler = b.tracing.Wrap(wrappedHandler)
    
    // Subscribe
    b.bus.Subscribe(eventType, wrappedHandler)
}

func (b *ProductionEventBus) StartOutboxProcessor(ctx context.Context) {
    processor := NewOutboxProcessor(b.outbox.db, b.bus, b.config.OutboxInterval)
    processor.Start(ctx)
}
```

### Usage Example

```go
// cmd/api/main.go
func main() {
    // Load configuration
    config := config.LoadEventBusConfig()
    
    // Initialize database
    db := setupDatabase()
    
    // Create production event bus
    eventBus := events.NewProductionEventBus(db, config)
    
    // Start outbox processor
    ctx := context.Background()
    go eventBus.StartOutboxProcessor(ctx)
    
    // Subscribe to events
    eventBus.Subscribe("user.created", func(ctx context.Context, event events.Event) error {
        userCreated := event.(userevents.UserCreatedEvent)
        return sendWelcomeEmail(userCreated.Email)
    })
    
    // In your service
    userService := services.NewUserService(eventBus, userRepo)
    
    // Create user with persistence
    tx, _ := db.BeginTx(ctx, nil)
    user, err := userService.CreateUser(ctx, "user@example.com", "password")
    if err != nil {
        tx.Rollback()
        return
    }
    
    // Publish event in transaction
    event := userevents.UserCreatedEvent{UserID: user.ID}
    eventBus.PublishWithPersistence(ctx, tx, event)
    
    tx.Commit()
    
    // Event will be processed by outbox processor
}
```

---

## Summary

A production-ready event bus addresses all disadvantages:

1. ✅ **Persistence**: Outbox pattern + database transactions
2. ✅ **Guaranteed Delivery**: Retry logic + DLQ + acknowledgments
3. ✅ **Monitoring**: Prometheus metrics + structured logging + tracing
4. ✅ **Scalability**: Handler pooling + batch processing + rate limiting
5. ✅ **Resilience**: Circuit breaker + timeouts + graceful degradation

**Key Takeaways:**
- Use outbox pattern for persistence
- Implement retry with exponential backoff
- Add comprehensive monitoring
- Optimize for high throughput
- Build in resilience patterns

---

## Next Steps

- Review your current implementation
- Add persistence layer
- Implement retry logic
- Add monitoring
- Optimize for your workload
- Test thoroughly before production

