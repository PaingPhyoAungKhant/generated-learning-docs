# In-Process Event Bus: Pros and Cons

## Table of Contents
- [Advantages](#advantages)
- [Disadvantages](#disadvantages)
- [Use Case Scenarios](#use-case-scenarios)
- [Decision Matrix](#decision-matrix)
- [When to Choose In-Process Event Bus](#when-to-choose-in-process-event-bus)
- [Migration Path](#migration-path)

---

## Advantages

### 1. **Performance - Extremely Fast**

In-process event bus operates entirely in memory with no network overhead.

**Performance Characteristics:**
- **Latency**: Microseconds (vs milliseconds for message brokers)
- **Throughput**: Can handle millions of events per second
- **No Serialization**: Direct struct passing (no JSON/Protobuf encoding)
- **No Network**: No TCP/IP overhead

```go
// Direct struct passing - no serialization needed
event := UserCreatedEvent{
    UserID: "123",
    Email:  "user@example.com",
}
eventBus.Publish(ctx, event) // Instant delivery
```

**Benchmark Example:**
```
In-Process Event Bus: ~50,000 events/second
Redis Pub/Sub:        ~10,000 events/second
RabbitMQ:            ~5,000 events/second
```

### 2. **Simplicity - No Infrastructure**

No external dependencies or infrastructure setup required.

**What You Don't Need:**
- ❌ Message broker installation
- ❌ Docker containers for Redis/RabbitMQ
- ❌ Network configuration
- ❌ Connection pooling
- ❌ Health checks for external services
- ❌ Monitoring for message brokers

**What You Get:**
- ✅ Just import and use
- ✅ Works immediately
- ✅ No configuration files
- ✅ No environment variables for brokers

```go
// Simple setup - no external dependencies
eventBus := events.NewInMemoryEventBus()
userService := NewUserService(eventBus, userRepo)
```

### 3. **Development Speed**

Faster development and iteration cycles.

**Benefits:**
- **Quick Setup**: Start coding immediately
- **Easy Testing**: Mock or use real event bus in tests
- **No Dev Environment**: No need to run Redis/RabbitMQ locally
- **Fast Feedback**: Immediate event delivery for debugging

```go
// Test setup is trivial
func TestFeature(t *testing.T) {
    eventBus := events.NewInMemoryEventBus()
    // Test your code immediately
}
```

### 4. **Cost Efficiency**

No additional infrastructure costs.

**Cost Savings:**
- No cloud message broker instances
- No additional monitoring tools
- No network bandwidth for event delivery
- Reduced operational complexity

### 5. **Type Safety (Go-specific)**

Compile-time type checking with Go's type system.

```go
// Type-safe event definition
type UserCreatedEvent struct {
    UserID string
    Email  string
}

// Compiler ensures correct types
eventBus.Publish(ctx, UserCreatedEvent{
    UserID: user.ID,  // Type checked
    Email:  user.Email, // Type checked
})
```

### 6. **Easy Testing**

Simple to test and mock.

**Testing Advantages:**
- **Mock Event Bus**: Easy to create test doubles
- **Synchronous Testing**: Can test event flow synchronously
- **Event Verification**: Easy to verify events were published
- **Isolation**: Test handlers independently

```go
type MockEventBus struct {
    publishedEvents []Event
}

func (m *MockEventBus) Publish(ctx context.Context, event Event) error {
    m.publishedEvents = append(m.publishedEvents, event)
    return nil
}

func TestUserService(t *testing.T) {
    mockBus := &MockEventBus{}
    service := NewUserService(mockBus, repo)
    
    service.CreateUser("test@example.com", "pass")
    
    assert.Equal(t, 1, len(mockBus.publishedEvents))
    assert.Equal(t, "user.created", mockBus.publishedEvents[0].Type())
}
```

### 7. **Low Latency**

Immediate event delivery with no network round-trip.

**Latency Comparison:**
- In-Process: < 1 microsecond
- Redis Pub/Sub: 1-5 milliseconds
- RabbitMQ: 2-10 milliseconds
- Kafka: 5-20 milliseconds

### 8. **No Message Serialization Overhead**

Direct struct passing without encoding/decoding.

```go
// No JSON marshaling/unmarshaling needed
event := UserCreatedEvent{UserID: "123", Email: "test@example.com"}
// Direct memory copy - extremely fast
```

### 9. **Simplified Error Handling**

Errors are handled in the same process context.

```go
// Errors can be handled synchronously or asynchronously
eventBus.Publish(ctx, event)
// Can wait for handlers to complete if needed
```

### 10. **Easy Debugging**

All events and handlers in the same process make debugging straightforward.

**Debugging Benefits:**
- Stack traces show full call chain
- Can set breakpoints in handlers
- Easy to inspect event data
- No network debugging needed

---

## Disadvantages

### 1. **No Event Persistence**

Events are lost if the application crashes.

**Impact:**
- ❌ Cannot replay events after crash
- ❌ No event history
- ❌ Cannot recover from failures
- ❌ No audit trail

**Example Scenario:**
```go
// User created
eventBus.Publish(ctx, UserCreatedEvent{UserID: "123"})

// Application crashes before email handler runs
// Event is lost - email never sent
```

**Workaround:**
- Use database transactions with events
- Store critical events in database before publishing
- Use outbox pattern for critical events

### 2. **Tight Coupling to Process Lifecycle**

All components must be in the same process.

**Limitations:**
- Cannot scale services independently
- Cannot deploy services separately
- All services share the same resources
- Single point of failure

**Architecture Constraint:**
```mermaid
graph TB
    A[Single Process] --> B[User Service]
    A --> C[Auth Service]
    A --> D[Notification Service]
    A --> E[Analytics Service]
    
    style A fill:#ffebee
```

### 3. **No Guaranteed Delivery**

If a handler fails, the event might be lost.

**Problem:**
```go
eventBus.Publish(ctx, UserCreatedEvent{...})

// Handler fails
func handleUserCreated(ctx context.Context, event Event) error {
    return errors.New("email service unavailable") // Event lost
}
```

**Solutions:**
- Implement retry logic in handlers
- Use database transactions
- Implement dead letter queue pattern

### 4. **Limited Scalability**

Cannot scale beyond a single process.

**Scaling Limitations:**
- Single server capacity
- Cannot distribute load across machines
- Memory limits of single process
- CPU limits of single machine

**Comparison:**
```
In-Process: 1 process, 1 server
Message Broker: N processes, M servers
```

### 5. **No Event Ordering Guarantees**

In async mode, events might be processed out of order.

**Problem:**
```go
// These might be processed out of order
eventBus.Publish(ctx, UserCreatedEvent{UserID: "1"})
eventBus.Publish(ctx, UserUpdatedEvent{UserID: "1"})
```

**Solution:**
- Use synchronous processing for ordered events
- Implement event versioning
- Use sequence numbers

### 6. **Memory Consumption**

All events and handlers consume application memory.

**Memory Impact:**
- Event handlers stored in memory
- Event data in memory
- No offloading to external storage

**Mitigation:**
- Limit event payload size
- Use pointers for large events
- Implement event cleanup

### 7. **Debugging Distributed Behavior**

Harder to debug when events are processed asynchronously.

**Challenge:**
```go
// Handler runs in goroutine - harder to debug
go func() {
    handler(ctx, event) // Separate stack trace
}()
```

### 8. **No Built-in Monitoring**

No built-in metrics or observability.

**Missing Features:**
- Event throughput metrics
- Handler execution time
- Failed event tracking
- Event queue depth

**Solution:**
- Implement custom metrics
- Add logging
- Use middleware for observability

### 9. **Testing Async Behavior**

Testing asynchronous event handling can be complex.

**Challenge:**
```go
// How to test that async handler completed?
eventBus.Publish(ctx, event)
// Handler runs in goroutine - test might finish before handler
```

**Solution:**
- Use wait groups in tests
- Implement synchronous test mode
- Use channels for coordination

### 10. **No Cross-Language Support**

Tied to the application's programming language.

**Limitation:**
- Cannot integrate with services in other languages
- Cannot use language-specific message formats
- Limited to Go structs

---

## Use Case Scenarios

### ✅ Ideal Use Cases

#### 1. **Modular Monolith**
All services in the same process, need decoupling.

```
✅ All services in Go
✅ Same deployment unit
✅ Want to prepare for microservices
✅ Need loose coupling
```

#### 2. **Feature Flags and Extensibility**
Add features without modifying existing code.

```
✅ Plugin architecture
✅ Third-party integrations
✅ A/B testing features
```

#### 3. **Development and Testing**
Quick iteration without infrastructure.

```
✅ Local development
✅ Unit testing
✅ Integration testing
✅ CI/CD pipelines
```

#### 4. **Low to Medium Throughput**
Events processed within application lifetime.

```
✅ User actions (clicks, form submissions)
✅ Business events (orders, payments)
✅ Not high-frequency trading
✅ Not IoT sensor data
```

### ❌ Not Ideal Use Cases

#### 1. **High Availability Requirements**
Need event persistence and guaranteed delivery.

```
❌ Financial transactions
❌ Critical audit logs
❌ Compliance requirements
```

#### 2. **Distributed Systems**
Services across multiple processes/machines.

```
❌ Microservices architecture
❌ Multi-region deployment
❌ Separate deployment cycles
```

#### 3. **Event Replay Requirements**
Need to replay events for recovery or analytics.

```
❌ Event sourcing
❌ CQRS with event store
❌ Time-travel debugging
```

#### 4. **Very High Throughput**
Millions of events per second.

```
❌ IoT sensor data
❌ Log aggregation
❌ Real-time analytics
```

---

## Decision Matrix

### When to Use In-Process Event Bus

| Requirement | In-Process Event Bus | Message Broker |
|------------|---------------------|----------------|
| **Same Process** | ✅ Perfect | ❌ Overkill |
| **Fast Development** | ✅ Perfect | ❌ Slower setup |
| **Simple Testing** | ✅ Perfect | ❌ Need broker |
| **Low Latency** | ✅ Perfect | ❌ Network overhead |
| **Event Persistence** | ❌ Not supported | ✅ Supported |
| **Guaranteed Delivery** | ❌ Not guaranteed | ✅ Guaranteed |
| **Cross-Process** | ❌ Not supported | ✅ Supported |
| **High Throughput** | ⚠️ Limited | ✅ Better |
| **Event Replay** | ❌ Not supported | ✅ Supported |
| **Independent Scaling** | ❌ Not supported | ✅ Supported |

### Decision Flow

```mermaid
flowchart TD
    A[Need Event-Driven Architecture?] -->|Yes| B{All services in same process?}
    B -->|Yes| C{Need event persistence?}
    B -->|No| D[Use Message Broker]
    C -->|No| E{Need guaranteed delivery?}
    C -->|Yes| D
    E -->|No| F[Use In-Process Event Bus]
    E -->|Yes| G{Can implement retry logic?}
    G -->|Yes| F
    G -->|No| D
    
    style F fill:#c8e6c9
    style D fill:#fff9c4
```

---

## When to Choose In-Process Event Bus

### Choose In-Process Event Bus If:

1. ✅ **Building a Modular Monolith**
   - All services in the same Go process
   - Want to prepare for future microservices
   - Need decoupling between modules

2. ✅ **Development Speed is Priority**
   - Quick iteration cycles
   - No infrastructure setup needed
   - Easy testing

3. ✅ **Performance is Critical**
   - Need microsecond latency
   - High event throughput in single process
   - No network overhead acceptable

4. ✅ **Simple Requirements**
   - Don't need event persistence
   - Can tolerate event loss on crash
   - No cross-process communication

5. ✅ **Cost Constraints**
   - No budget for message broker infrastructure
   - Want to minimize operational complexity
   - Small to medium scale application

### Choose Message Broker If:

1. ❌ **Need Event Persistence**
   - Must replay events
   - Need audit trail
   - Compliance requirements

2. ❌ **Distributed Architecture**
   - Services in different processes
   - Microservices architecture
   - Multi-region deployment

3. ❌ **Guaranteed Delivery Required**
   - Critical business events
   - Financial transactions
   - Cannot lose events

4. ❌ **Independent Scaling**
   - Scale services separately
   - Different resource requirements
   - Different deployment cycles

5. ❌ **Very High Throughput**
   - Millions of events per second
   - Need distributed processing
   - Beyond single process capacity

---

## Migration Path

### From In-Process to Message Broker

If you start with in-process and need to migrate later:

#### Step 1: Abstract the Interface

```go
// Shared interface
type EventBus interface {
    Publish(ctx context.Context, event Event) error
    Subscribe(eventType string, handler EventHandler)
}

// In-process implementation
type InMemoryEventBus struct { ... }

// Message broker implementation
type RedisEventBus struct { ... }
```

#### Step 2: Use Dependency Injection

```go
// Inject event bus - easy to swap implementations
type UserService struct {
    eventBus EventBus // Interface, not concrete type
}
```

#### Step 3: Gradual Migration

```go
// Start with in-process
eventBus := events.NewInMemoryEventBus()

// Later, switch to Redis
eventBus := events.NewRedisEventBus(redisClient)

// No code changes needed in services!
```

#### Step 4: Hybrid Approach

```go
// Use both - publish to in-process and Redis
type CompositeEventBus struct {
    local  *InMemoryEventBus
    remote *RedisEventBus
}

func (c *CompositeEventBus) Publish(ctx context.Context, event Event) error {
    c.local.Publish(ctx, event)   // Fast local delivery
    c.remote.Publish(ctx, event)  // Persistent remote delivery
    return nil
}
```

---

## Summary

### Advantages Summary

| Advantage | Impact | Use When |
|-----------|--------|----------|
| **Performance** | ⭐⭐⭐⭐⭐ | Latency critical |
| **Simplicity** | ⭐⭐⭐⭐⭐ | Quick development |
| **Cost** | ⭐⭐⭐⭐⭐ | Budget constrained |
| **Testing** | ⭐⭐⭐⭐⭐ | Need easy testing |
| **Type Safety** | ⭐⭐⭐⭐ | Go applications |

### Disadvantages Summary

| Disadvantage | Impact | Mitigation |
|--------------|--------|------------|
| **No Persistence** | ⭐⭐⭐⭐ | Use database transactions |
| **Single Process** | ⭐⭐⭐ | Acceptable for monoliths |
| **No Guaranteed Delivery** | ⭐⭐⭐ | Implement retry logic |
| **Limited Scalability** | ⭐⭐ | Acceptable for most apps |
| **No Monitoring** | ⭐⭐ | Add custom metrics |

### Final Recommendation

**Use In-Process Event Bus when:**
- Building a modular monolith
- All services in the same process
- Don't need event persistence
- Want fast development and iteration
- Performance and simplicity are priorities

**Consider Message Broker when:**
- Need event persistence
- Distributed architecture
- Guaranteed delivery required
- Planning microservices migration
- Very high throughput needed

---

## Next Steps

- **[Implementation Guide](./03-in-process-event-bus-implementation.md)** - Learn how to implement in-process event bus
- **[Advanced Topics](./04-in-process-event-bus-advanced.md)** - Async patterns, middleware, testing
- **[Message Broker Introduction](./05-message-broker-introduction.md)** - When you need more than in-process


