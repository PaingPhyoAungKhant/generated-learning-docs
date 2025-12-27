# In-Process Event Bus: Advanced Topics

## Table of Contents
- [Async vs Sync Patterns](#async-vs-sync-patterns)
- [Event Ordering and Guarantees](#event-ordering-and-guarantees)
- [Middleware and Interceptors](#middleware-and-interceptors)
- [Testing Strategies](#testing-strategies)
- [Performance Optimization](#performance-optimization)
- [Real-World Examples](#real-world-examples)

---

## Async vs Sync Patterns

### Synchronous Event Processing

**Characteristics:**
- Handlers execute in the same goroutine
- Publisher waits for all handlers to complete
- Errors propagate back to publisher
- Guaranteed execution order

```go
// Synchronous event bus
type SyncEventBus struct {
    handlers map[string][]EventHandler
    mu       sync.RWMutex
}

func (b *SyncEventBus) Publish(ctx context.Context, event Event) error {
    handlers := b.getHandlers(event.Type())
    
    // Execute handlers synchronously
    for _, handler := range handlers {
        if err := handler(ctx, event); err != nil {
            return err // Stop on first error
        }
    }
    return nil
}
```

**Use Cases:**
- Need to ensure handlers complete before continuing
- Need error propagation
- Need guaranteed execution order
- Transactional operations

**Example:**
```go
// User creation must complete email sending before returning
func (s *UserService) CreateUser(ctx context.Context, email, password string) error {
    user := // create user
    
    // Synchronous - ensures email is sent before returning
    event := UserCreatedEvent{UserID: user.ID}
    if err := s.eventBus.Publish(ctx, event); err != nil {
        // Email failed - rollback user creation?
        return err
    }
    
    return nil
}
```

### Asynchronous Event Processing

**Characteristics:**
- Handlers execute in separate goroutines
- Publisher returns immediately
- Errors don't propagate to publisher
- No execution order guarantee

```go
// Asynchronous event bus
type AsyncEventBus struct {
    handlers map[string][]EventHandler
    mu       sync.RWMutex
    wg       sync.WaitGroup // For graceful shutdown
}

func (b *AsyncEventBus) Publish(ctx context.Context, event Event) error {
    handlers := b.getHandlers(event.Type())
    
    // Execute handlers asynchronously
    for _, handler := range handlers {
        b.wg.Add(1)
        go func(h EventHandler) {
            defer b.wg.Done()
            if err := h(ctx, event); err != nil {
                log.Printf("Handler error: %v", err)
            }
        }(handler)
    }
    return nil // Return immediately
}

func (b *AsyncEventBus) Shutdown() {
    b.wg.Wait() // Wait for all handlers to complete
}
```

**Use Cases:**
- Fire-and-forget operations
- Non-critical handlers
- Performance-critical paths
- Background processing

**Example:**
```go
// User creation returns immediately, email sent in background
func (s *UserService) CreateUser(ctx context.Context, email, password string) error {
    user := // create user
    
    // Asynchronous - returns immediately
    event := UserCreatedEvent{UserID: user.ID}
    s.eventBus.Publish(ctx, event) // Non-blocking
    
    return nil // User creation complete, email will be sent
}
```

### Hybrid Approach

Combine both patterns for different event types.

```go
type HybridEventBus struct {
    syncHandlers  map[string][]EventHandler
    asyncHandlers map[string][]EventHandler
    mu            sync.RWMutex
}

func (b *HybridEventBus) Publish(ctx context.Context, event Event) error {
    eventType := event.Type()
    
    // Execute sync handlers first
    syncHandlers := b.getSyncHandlers(eventType)
    for _, handler := range syncHandlers {
        if err := handler(ctx, event); err != nil {
            return err
        }
    }
    
    // Then execute async handlers
    asyncHandlers := b.getAsyncHandlers(eventType)
    for _, handler := range asyncHandlers {
        go func(h EventHandler) {
            if err := h(ctx, event); err != nil {
                log.Printf("Async handler error: %v", err)
            }
        }(handler)
    }
    
    return nil
}
```

---

## Event Ordering and Guarantees

### The Ordering Problem

In async mode, events might be processed out of order:

```go
// These might be processed out of order
eventBus.Publish(ctx, UserCreatedEvent{UserID: "1"})
eventBus.Publish(ctx, UserUpdatedEvent{UserID: "1"})
// Updated might be processed before Created!
```

### Solution 1: Sequential Processing per Entity

Process events for the same entity sequentially.

```go
type OrderedEventBus struct {
    handlers map[string][]EventHandler
    queues   map[string]chan Event // Queue per entity
    mu       sync.RWMutex
}

func (b *OrderedEventBus) Publish(ctx context.Context, event Event) error {
    // Extract entity ID from event
    entityID := b.getEntityID(event)
    
    // Get or create queue for this entity
    queue := b.getQueue(entityID)
    
    // Send event to queue
    select {
    case queue <- event:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}

func (b *OrderedEventBus) processQueue(entityID string, queue chan Event) {
    for event := range queue {
        handlers := b.getHandlers(event.Type())
        for _, handler := range handlers {
            if err := handler(context.Background(), event); err != nil {
                log.Printf("Handler error: %v", err)
            }
        }
    }
}
```

### Solution 2: Event Versioning

Add version numbers to events.

```go
type VersionedEvent interface {
    Event
    EntityID() string
    Version() int64
}

type UserCreatedEvent struct {
    UserID  string
    Email   string
    Version int64
}

func (b *OrderedEventBus) Publish(ctx context.Context, event VersionedEvent) error {
    entityID := event.EntityID()
    
    // Wait for previous version to complete
    b.waitForVersion(entityID, event.Version()-1)
    
    // Process event
    return b.processEvent(ctx, event)
}
```

### Solution 3: Synchronous Critical Events

Use sync mode for events that require ordering.

```go
// Critical events - synchronous
eventBus.PublishSync(ctx, UserCreatedEvent{...})

// Non-critical events - asynchronous
eventBus.PublishAsync(ctx, AnalyticsEvent{...})
```

---

## Middleware and Interceptors

### Logging Middleware

```go
func LoggingMiddleware() Middleware {
    return func(next EventHandler) EventHandler {
        return func(ctx context.Context, event Event) error {
            start := time.Now()
            eventType := event.Type()
            
            log.Printf("Processing event: %s", eventType)
            
            err := next(ctx, event)
            
            duration := time.Since(start)
            if err != nil {
                log.Printf("Event %s failed after %v: %v", eventType, duration, err)
            } else {
                log.Printf("Event %s completed in %v", eventType, duration)
            }
            
            return err
        }
    }
}
```

### Metrics Middleware

```go
type Metrics struct {
    eventCount    map[string]int64
    eventDuration map[string]time.Duration
    eventErrors   map[string]int64
    mu            sync.RWMutex
}

func MetricsMiddleware(metrics *Metrics) Middleware {
    return func(next EventHandler) EventHandler {
        return func(ctx context.Context, event Event) error {
            eventType := event.Type()
            start := time.Now()
            
            err := next(ctx, event)
            
            duration := time.Since(start)
            
            metrics.mu.Lock()
            metrics.eventCount[eventType]++
            metrics.eventDuration[eventType] += duration
            if err != nil {
                metrics.eventErrors[eventType]++
            }
            metrics.mu.Unlock()
            
            return err
        }
    }
}
```

### Retry Middleware

```go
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
                    select {
                    case <-time.After(delay):
                        // Retry
                    case <-ctx.Done():
                        return ctx.Err()
                    }
                }
            }
            return fmt.Errorf("failed after %d retries: %w", maxRetries, err)
        }
    }
}
```

### Circuit Breaker Middleware

```go
type CircuitBreaker struct {
    failures     int
    maxFailures  int
    resetTimeout time.Duration
    lastFailure  time.Time
    state        string // "closed", "open", "half-open"
    mu           sync.RWMutex
}

func CircuitBreakerMiddleware(cb *CircuitBreaker) Middleware {
    return func(next EventHandler) EventHandler {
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
            
            err := next(ctx, event)
            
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
}
```

### Middleware Chain

```go
type EventBus struct {
    handlers   map[string][]EventHandler
    middleware []Middleware
    mu         sync.RWMutex
}

func (b *EventBus) Use(middleware Middleware) {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.middleware = append(b.middleware, middleware)
}

func (b *EventBus) applyMiddleware(handler EventHandler) EventHandler {
    result := handler
    // Apply middleware in reverse order (last added is first executed)
    for i := len(b.middleware) - 1; i >= 0; i-- {
        result = b.middleware[i](result)
    }
    return result
}

func (b *EventBus) Subscribe(eventType string, handler EventHandler) {
    b.mu.Lock()
    defer b.mu.Unlock()
    
    // Apply middleware to handler
    wrappedHandler := b.applyMiddleware(handler)
    b.handlers[eventType] = append(b.handlers[eventType], wrappedHandler)
}
```

---

## Testing Strategies

### Unit Testing with Mock Event Bus

```go
type MockEventBus struct {
    publishedEvents []Event
    subscriptions  map[string][]EventHandler
    mu             sync.RWMutex
}

func NewMockEventBus() *MockEventBus {
    return &MockEventBus{
        publishedEvents: make([]Event, 0),
        subscriptions:  make(map[string][]EventHandler),
    }
}

func (m *MockEventBus) Publish(ctx context.Context, event Event) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.publishedEvents = append(m.publishedEvents, event)
    
    // Execute subscribed handlers
    handlers := m.subscriptions[event.Type()]
    for _, handler := range handlers {
        handler(ctx, event)
    }
    
    return nil
}

func (m *MockEventBus) Subscribe(eventType string, handler EventHandler) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.subscriptions[eventType] = append(m.subscriptions[eventType], handler)
}

func (m *MockEventBus) PublishedEvents() []Event {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.publishedEvents
}

func (m *MockEventBus) Clear() {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.publishedEvents = make([]Event, 0)
}

// Test example
func TestUserService_CreateUser(t *testing.T) {
    mockBus := NewMockEventBus()
    userService := NewUserService(mockBus, mockUserRepo)
    
    user, err := userService.CreateUser(context.Background(), "test@example.com", "password")
    
    assert.NoError(t, err)
    assert.NotNil(t, user)
    
    events := mockBus.PublishedEvents()
    assert.Len(t, events, 1)
    assert.Equal(t, "user.created", events[0].Type())
    
    userCreated := events[0].(UserCreatedEvent)
    assert.Equal(t, user.ID, userCreated.UserID)
}
```

### Testing Async Handlers

```go
func TestAsyncHandler(t *testing.T) {
    eventBus := NewInMemoryEventBus(true) // async
    
    var wg sync.WaitGroup
    var handled bool
    
    eventBus.Subscribe("test.event", func(ctx context.Context, event Event) error {
        defer wg.Done()
        handled = true
        return nil
    })
    
    wg.Add(1)
    eventBus.Publish(context.Background(), TestEvent{})
    
    // Wait for handler to complete
    done := make(chan bool)
    go func() {
        wg.Wait()
        done <- true
    }()
    
    select {
    case <-done:
        assert.True(t, handled)
    case <-time.After(5 * time.Second):
        t.Fatal("Handler did not complete in time")
    }
}
```

### Integration Testing

```go
func TestEventFlow(t *testing.T) {
    // Setup
    eventBus := NewInMemoryEventBus(false) // sync for testing
    userService := NewUserService(eventBus, userRepo)
    emailService := NewMockEmailService()
    
    // Subscribe
    eventBus.Subscribe("user.created", func(ctx context.Context, event Event) error {
        userCreated := event.(UserCreatedEvent)
        return emailService.SendWelcomeEmail(userCreated.Email)
    })
    
    // Execute
    user, err := userService.CreateUser(context.Background(), "test@example.com", "password")
    
    // Verify
    assert.NoError(t, err)
    assert.True(t, emailService.SentWelcomeEmail("test@example.com"))
}
```

---

## Performance Optimization

### Handler Pooling

Reuse goroutines for better performance.

```go
type PooledEventBus struct {
    handlers map[string][]EventHandler
    pool     *sync.Pool
    mu       sync.RWMutex
}

func NewPooledEventBus() *PooledEventBus {
    return &PooledEventBus{
        handlers: make(map[string][]EventHandler),
        pool: &sync.Pool{
            New: func() interface{} {
                return make(chan Event, 100)
            },
        },
    }
}

func (b *PooledEventBus) Publish(ctx context.Context, event Event) error {
    handlers := b.getHandlers(event.Type())
    
    // Use pooled channel
    ch := b.pool.Get().(chan Event)
    defer func() {
        // Clear channel
        for len(ch) > 0 {
            <-ch
        }
        b.pool.Put(ch)
    }()
    
    // Send to channel
    ch <- event
    
    // Process with pooled workers
    // ...
}
```

### Batch Processing

Process multiple events together.

```go
type BatchEventBus struct {
    handlers map[string][]EventHandler
    batch    []Event
    mu       sync.RWMutex
    ticker   *time.Ticker
}

func NewBatchEventBus(batchSize int, interval time.Duration) *BatchEventBus {
    bus := &BatchEventBus{
        handlers: make(map[string][]EventHandler),
        batch:    make([]Event, 0, batchSize),
        ticker:   time.NewTicker(interval),
    }
    
    go bus.processBatch()
    return bus
}

func (b *BatchEventBus) Publish(ctx context.Context, event Event) error {
    b.mu.Lock()
    b.batch = append(b.batch, event)
    shouldProcess := len(b.batch) >= cap(b.batch)
    b.mu.Unlock()
    
    if shouldProcess {
        b.processBatch()
    }
    
    return nil
}

func (b *BatchEventBus) processBatch() {
    b.mu.Lock()
    batch := make([]Event, len(b.batch))
    copy(batch, b.batch)
    b.batch = b.batch[:0]
    b.mu.Unlock()
    
    // Process batch
    for _, event := range batch {
        handlers := b.getHandlers(event.Type())
        for _, handler := range handlers {
            handler(context.Background(), event)
        }
    }
}
```

### Event Filtering

Skip unnecessary event processing.

```go
type FilteredEventBus struct {
    handlers map[string][]EventHandler
    filters  map[string][]EventFilter
    mu       sync.RWMutex
}

type EventFilter func(Event) bool

func (b *FilteredEventBus) Publish(ctx context.Context, event Event) error {
    eventType := event.Type()
    
    // Check filters
    filters := b.getFilters(eventType)
    for _, filter := range filters {
        if !filter(event) {
            return nil // Event filtered out
        }
    }
    
    // Process handlers
    handlers := b.getHandlers(eventType)
    for _, handler := range handlers {
        handler(ctx, event)
    }
    
    return nil
}
```

---

## Real-World Examples

### Example 1: Expense Tracker - User Registration Flow

```go
// User registers
userService.CreateUser(ctx, email, password)
  → Publishes: UserCreatedEvent

// Multiple handlers react:
1. AuthService: Create auth tokens
2. EmailService: Send welcome email
3. CategoryService: Create default categories
4. BudgetService: Initialize default budgets
5. AnalyticsService: Track signup
```

### Example 2: Expense Creation with Budget Check

```go
// User creates expense
expenseService.CreateExpense(ctx, expense)
  → Publishes: ExpenseCreatedEvent

// Handlers:
1. BudgetService: Check budget limits
   → If exceeded: Publishes BudgetExceededEvent
2. NotificationService: Send expense notification
3. AnalyticsService: Update spending analytics
4. ReceiptService: Process receipt if attached
```

### Example 3: Budget Exceeded Alert

```go
// Budget exceeded
budgetService.CheckBudget(ctx, userID)
  → Publishes: BudgetExceededEvent

// Handlers:
1. NotificationService: Send alert email
2. NotificationService: Send push notification
3. AnalyticsService: Track budget violations
4. RecommendationService: Suggest optimizations
```

### Example 4: Receipt Processing Pipeline

```go
// Receipt uploaded
receiptService.UploadReceipt(ctx, image)
  → Publishes: ReceiptUploadedEvent

// Handlers:
1. OCRService: Extract text from image
   → Publishes: ReceiptTextExtractedEvent
2. AIService: Extract expense data
   → Publishes: ExpenseDataExtractedEvent
3. ExpenseService: Create expense from data
   → Publishes: ExpenseCreatedEvent
```

---

## Summary

Advanced patterns for in-process event bus:

1. **Async vs Sync**: Choose based on requirements
2. **Event Ordering**: Use queues or versioning for ordered processing
3. **Middleware**: Add cross-cutting concerns (logging, metrics, retry)
4. **Testing**: Mock event bus for unit tests, real bus for integration tests
5. **Performance**: Pooling, batching, filtering for optimization
6. **Real-World**: Complex event flows with multiple handlers

These patterns make your event bus production-ready and maintainable.

---

## Next Steps

- **[Message Broker Introduction](./05-message-broker-introduction.md)** - When you need more than in-process
- **[Redis Implementation](./06-message-broker-redis.md)** - Redis Pub/Sub and Streams
- **[RabbitMQ Implementation](./07-message-broker-rabbitmq.md)** - RabbitMQ setup and usage


