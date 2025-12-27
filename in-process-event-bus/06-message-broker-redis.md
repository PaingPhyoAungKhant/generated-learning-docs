# Message Broker: Redis Implementation

## Table of Contents
- [Redis Overview](#redis-overview)
- [Redis Pub/Sub Implementation](#redis-pubsub-implementation)
- [Redis Streams for Persistence](#redis-streams-for-persistence)
- [Code Examples](#code-examples)
- [Configuration](#configuration)
- [Error Handling](#error-handling)
- [Best Practices](#best-practices)

---

## Redis Overview

Redis (Remote Dictionary Server) is an in-memory data structure store that can be used as a message broker. It offers two main patterns for messaging:

1. **Pub/Sub**: Simple publish-subscribe pattern (no persistence)
2. **Streams**: Persistent, log-like data structure (Redis 5.0+)

### Why Redis for Message Broker?

- ✅ **Fast**: In-memory, sub-millisecond latency
- ✅ **Simple**: Easy to set up and use
- ✅ **Flexible**: Can be used for caching AND messaging
- ✅ **Streams**: Persistent event storage (Redis 5.0+)
- ✅ **Lightweight**: Lower resource usage than RabbitMQ

---

## Redis Pub/Sub Implementation

### Basic Pub/Sub Pattern

Pub/Sub is fire-and-forget - messages are not persisted.

```go
// shared/events/redis_pubsub.go
package events

import (
    "context"
    "encoding/json"
    "github.com/redis/go-redis/v9"
)

type RedisPubSubEventBus struct {
    client *redis.Client
}

func NewRedisPubSubEventBus(client *redis.Client) *RedisPubSubEventBus {
    return &RedisPubSubEventBus{
        client: client,
    }
}

// Publish sends an event to a channel
func (b *RedisPubSubEventBus) Publish(ctx context.Context, event Event) error {
    data, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    channel := event.Type()
    return b.client.Publish(ctx, channel, data).Err()
}

// Subscribe listens for events on a channel
func (b *RedisPubSubEventBus) Subscribe(ctx context.Context, eventType string, handler EventHandler) error {
    pubsub := b.client.Subscribe(ctx, eventType)
    defer pubsub.Close()
    
    ch := pubsub.Channel()
    
    for msg := range ch {
        var event Event
        if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
            log.Printf("Failed to unmarshal event: %v", err)
            continue
        }
        
        if err := handler(ctx, event); err != nil {
            log.Printf("Handler error: %v", err)
            // Continue processing other messages
        }
    }
    
    return nil
}
```

### Enhanced Pub/Sub with Multiple Channels

```go
type RedisPubSubEventBus struct {
    client    *redis.Client
    pubsubs   map[string]*redis.PubSub
    handlers  map[string][]EventHandler
    mu        sync.RWMutex
    ctx       context.Context
    cancel    context.CancelFunc
}

func NewRedisPubSubEventBus(client *redis.Client) *RedisPubSubEventBus {
    ctx, cancel := context.WithCancel(context.Background())
    return &RedisPubSubEventBus{
        client:   client,
        pubsubs:  make(map[string]*redis.PubSub),
        handlers: make(map[string][]EventHandler),
        ctx:      ctx,
        cancel:   cancel,
    }
}

func (b *RedisPubSubEventBus) Subscribe(eventType string, handler EventHandler) {
    b.mu.Lock()
    defer b.mu.Unlock()
    
    b.handlers[eventType] = append(b.handlers[eventType], handler)
    
    // Subscribe to Redis channel if not already subscribed
    if _, exists := b.pubsubs[eventType]; !exists {
        pubsub := b.client.Subscribe(b.ctx, eventType)
        b.pubsubs[eventType] = pubsub
        
        // Start goroutine to handle messages
        go b.handleMessages(eventType, pubsub)
    }
}

func (b *RedisPubSubEventBus) handleMessages(eventType string, pubsub *redis.PubSub) {
    ch := pubsub.Channel()
    
    for msg := range ch {
        b.mu.RLock()
        handlers := b.handlers[eventType]
        b.mu.RUnlock()
        
        // Parse event (simplified - in practice, use type registry)
        var eventData map[string]interface{}
        if err := json.Unmarshal([]byte(msg.Payload), &eventData); err != nil {
            log.Printf("Failed to unmarshal event: %v", err)
            continue
        }
        
        // Create event from data (simplified)
        event := b.createEventFromData(eventType, eventData)
        
        // Execute handlers
        for _, handler := range handlers {
            if err := handler(b.ctx, event); err != nil {
                log.Printf("Handler error: %v", err)
            }
        }
    }
}

func (b *RedisPubSubEventBus) Shutdown() {
    b.cancel()
    for _, pubsub := range b.pubsubs {
        pubsub.Close()
    }
}
```

---

## Redis Streams for Persistence

Redis Streams provide persistent, ordered event storage - perfect for event sourcing and guaranteed delivery.

### Streams Implementation

```go
// shared/events/redis_streams.go
package events

import (
    "context"
    "encoding/json"
    "github.com/redis/go-redis/v9"
)

type RedisStreamsEventBus struct {
    client *redis.Client
    stream string // Stream name (e.g., "events")
}

func NewRedisStreamsEventBus(client *redis.Client, streamName string) *RedisStreamsEventBus {
    return &RedisStreamsEventBus{
        client: client,
        stream: streamName,
    }
}

// Publish adds an event to the stream
func (b *RedisStreamsEventBus) Publish(ctx context.Context, event Event) error {
    data, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    // Add to stream with event type as field
    args := redis.XAddArgs{
        Stream: b.stream,
        Values: map[string]interface{}{
            "type":    event.Type(),
            "payload": string(data),
        },
    }
    
    _, err = b.client.XAdd(ctx, &args).Result()
    return err
}

// Subscribe reads from stream using consumer groups
func (b *RedisStreamsEventBus) Subscribe(ctx context.Context, groupName, consumerName string, handler EventHandler) error {
    // Create consumer group if it doesn't exist
    err := b.client.XGroupCreateMkStream(ctx, b.stream, groupName, "0").Err()
    if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
        return fmt.Errorf("failed to create consumer group: %w", err)
    }
    
    // Read messages in a loop
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
            // Read pending messages first
            streams, err := b.client.XReadGroup(ctx, &redis.XReadGroupArgs{
                Group:    groupName,
                Consumer: consumerName,
                Streams:  []string{b.stream, ">"},
                Count:    10,
                Block:    time.Second,
            }).Result()
            
            if err == redis.Nil {
                continue // No messages
            }
            if err != nil {
                return fmt.Errorf("failed to read from stream: %w", err)
            }
            
            // Process messages
            for _, stream := range streams {
                for _, message := range stream.Messages {
                    if err := b.processMessage(ctx, message, handler); err != nil {
                        log.Printf("Failed to process message: %v", err)
                        continue
                    }
                    
                    // Acknowledge message
                    if err := b.client.XAck(ctx, b.stream, groupName, message.ID).Err(); err != nil {
                        log.Printf("Failed to ack message: %v", err)
                    }
                }
            }
        }
    }
}

func (b *RedisStreamsEventBus) processMessage(ctx context.Context, message redis.XMessage, handler EventHandler) error {
    eventType, ok := message.Values["type"].(string)
    if !ok {
        return fmt.Errorf("invalid event type")
    }
    
    payload, ok := message.Values["payload"].(string)
    if !ok {
        return fmt.Errorf("invalid payload")
    }
    
    // Create event from payload
    event := b.createEventFromPayload(eventType, []byte(payload))
    
    return handler(ctx, event)
}
```

### Consumer Groups

Consumer groups allow multiple consumers to process messages in parallel:

```go
// Multiple consumers in the same group
// Each message is delivered to only one consumer

// Consumer 1
eventBus.Subscribe(ctx, "user-service-group", "consumer-1", handler1)

// Consumer 2
eventBus.Subscribe(ctx, "user-service-group", "consumer-2", handler2)

// Consumer 3
eventBus.Subscribe(ctx, "user-service-group", "consumer-3", handler3)

// Messages are distributed across consumers
```

---

## Code Examples

### Complete Redis Event Bus Implementation

```go
// shared/events/redis_bus.go
package events

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "sync"
    "time"
    
    "github.com/redis/go-redis/v9"
)

type RedisEventBus struct {
    client     *redis.Client
    streamName string
    handlers   map[string][]EventHandler
    mu         sync.RWMutex
    ctx        context.Context
    cancel     context.CancelFunc
}

func NewRedisEventBus(client *redis.Client, streamName string) *RedisEventBus {
    ctx, cancel := context.WithCancel(context.Background())
    return &RedisEventBus{
        client:     client,
        streamName: streamName,
        handlers:   make(map[string][]EventHandler),
        ctx:        ctx,
        cancel:     cancel,
    }
}

// Publish adds event to Redis stream
func (b *RedisEventBus) Publish(ctx context.Context, event Event) error {
    data, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    args := redis.XAddArgs{
        Stream: b.streamName,
        Values: map[string]interface{}{
            "type":    event.Type(),
            "payload": string(data),
        },
    }
    
    _, err = b.client.XAdd(ctx, &args).Result()
    if err != nil {
        return fmt.Errorf("failed to publish event: %w", err)
    }
    
    return nil
}

// Subscribe registers a handler and starts consuming
func (b *RedisEventBus) Subscribe(eventType string, handler EventHandler) {
    b.mu.Lock()
    b.handlers[eventType] = append(b.handlers[eventType], handler)
    b.mu.Unlock()
}

// StartConsuming starts consuming from stream
func (b *RedisEventBus) StartConsuming(groupName, consumerName string) error {
    // Create consumer group
    err := b.client.XGroupCreateMkStream(b.ctx, b.streamName, groupName, "0").Err()
    if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
        return fmt.Errorf("failed to create consumer group: %w", err)
    }
    
    // Start consuming in goroutine
    go b.consume(groupName, consumerName)
    
    return nil
}

func (b *RedisEventBus) consume(groupName, consumerName string) {
    for {
        select {
        case <-b.ctx.Done():
            return
        default:
            streams, err := b.client.XReadGroup(b.ctx, &redis.XReadGroupArgs{
                Group:    groupName,
                Consumer: consumerName,
                Streams:  []string{b.streamName, ">"},
                Count:    10,
                Block:    time.Second,
            }).Result()
            
            if err == redis.Nil {
                continue
            }
            if err != nil {
                log.Printf("Error reading from stream: %v", err)
                time.Sleep(time.Second)
                continue
            }
            
            for _, stream := range streams {
                for _, message := range stream.Messages {
                    b.processMessage(message, groupName)
                }
            }
        }
    }
}

func (b *RedisEventBus) processMessage(message redis.XMessage, groupName string) {
    eventType, ok := message.Values["type"].(string)
    if !ok {
        log.Printf("Invalid event type in message")
        return
    }
    
    payload, ok := message.Values["payload"].(string)
    if !ok {
        log.Printf("Invalid payload in message")
        return
    }
    
    // Get handlers for this event type
    b.mu.RLock()
    handlers := b.handlers[eventType]
    b.mu.RUnlock()
    
    // Create event from payload
    event := b.createEventFromPayload(eventType, []byte(payload))
    
    // Execute handlers
    for _, handler := range handlers {
        if err := handler(b.ctx, event); err != nil {
            log.Printf("Handler error: %v", err)
            // Don't ack on error - message will be redelivered
            continue
        }
    }
    
    // Acknowledge message
    if err := b.client.XAck(b.ctx, b.streamName, groupName, message.ID).Err(); err != nil {
        log.Printf("Failed to ack message: %v", err)
    }
}

func (b *RedisEventBus) createEventFromPayload(eventType string, payload []byte) Event {
    // Type registry - map event types to struct types
    switch eventType {
    case "user.created":
        var event UserCreatedEvent
        json.Unmarshal(payload, &event)
        return event
    case "user.updated":
        var event UserUpdatedEvent
        json.Unmarshal(payload, &event)
        return event
    // ... more event types
    default:
        return nil
    }
}

func (b *RedisEventBus) Shutdown() {
    b.cancel()
}
```

### Usage Example

```go
// cmd/api/main.go
package main

import (
    "context"
    "expense-tracker/shared/events"
    "github.com/redis/go-redis/v9"
)

func main() {
    // Create Redis client
    rdb := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })
    
    // Create event bus
    eventBus := events.NewRedisEventBus(rdb, "events")
    
    // Subscribe to events
    eventBus.Subscribe("user.created", func(ctx context.Context, event events.Event) error {
        userCreated := event.(events.UserCreatedEvent)
        // Handle event
        return nil
    })
    
    // Start consuming
    eventBus.StartConsuming("user-service-group", "consumer-1")
    
    // Publish events
    event := events.UserCreatedEvent{
        UserID: "123",
        Email:  "user@example.com",
    }
    eventBus.Publish(context.Background(), event)
    
    // ... rest of application
}
```

---

## Configuration

### Redis Client Configuration

```go
// config/redis.go
package config

import "github.com/redis/go-redis/v9"

func NewRedisClient() *redis.Client {
    return redis.NewClient(&redis.Options{
        Addr:         getEnv("REDIS_ADDR", "localhost:6379"),
        Password:     getEnv("REDIS_PASSWORD", ""),
        DB:           getEnvInt("REDIS_DB", 0),
        PoolSize:     getEnvInt("REDIS_POOL_SIZE", 10),
        MinIdleConns: getEnvInt("REDIS_MIN_IDLE", 5),
        MaxRetries:   getEnvInt("REDIS_MAX_RETRIES", 3),
    })
}
```

### Environment Variables

```env
# .env
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_POOL_SIZE=10
REDIS_MIN_IDLE=5
REDIS_MAX_RETRIES=3
REDIS_STREAM_NAME=events
```

### Connection Pooling

```go
// Optimize connection pool for your workload
client := redis.NewClient(&redis.Options{
    PoolSize:     20,      // Max connections
    MinIdleConns: 10,      // Min idle connections
    MaxRetries:   3,       // Retry failed commands
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
})
```

---

## Error Handling

### Retry Logic

```go
func (b *RedisEventBus) PublishWithRetry(ctx context.Context, event Event, maxRetries int) error {
    var err error
    for i := 0; i < maxRetries; i++ {
        err = b.Publish(ctx, event)
        if err == nil {
            return nil
        }
        
        if i < maxRetries-1 {
            time.Sleep(time.Duration(i+1) * time.Second) // Exponential backoff
        }
    }
    return fmt.Errorf("failed to publish after %d retries: %w", maxRetries, err)
}
```

### Dead Letter Queue

```go
type RedisEventBus struct {
    client      *redis.Client
    streamName  string
    dlqStream   string // Dead letter queue stream
    // ... other fields
}

func (b *RedisEventBus) processMessage(message redis.XMessage, groupName string) {
    // ... process message ...
    
    if err != nil {
        // Move to dead letter queue
        b.client.XAdd(b.ctx, &redis.XAddArgs{
            Stream: b.dlqStream,
            Values: map[string]interface{}{
                "original_stream": b.streamName,
                "message_id":      message.ID,
                "error":           err.Error(),
                "payload":         message.Values["payload"],
            },
        })
    }
}
```

### Health Checks

```go
func (b *RedisEventBus) HealthCheck(ctx context.Context) error {
    return b.client.Ping(ctx).Err()
}

// Periodic health check
go func() {
    ticker := time.NewTicker(30 * time.Second)
    for range ticker.C {
        if err := eventBus.HealthCheck(context.Background()); err != nil {
            log.Printf("Redis health check failed: %v", err)
        }
    }
}()
```

---

## Best Practices

### 1. Use Streams for Persistence

```go
// ✅ Good - Use streams for important events
eventBus := NewRedisStreamsEventBus(client, "events")

// ❌ Bad - Pub/Sub loses messages on crash
eventBus := NewRedisPubSubEventBus(client)
```

### 2. Use Consumer Groups for Load Balancing

```go
// ✅ Good - Multiple consumers in group
eventBus.StartConsuming("user-service", "consumer-1")
eventBus.StartConsuming("user-service", "consumer-2")

// ❌ Bad - Single consumer bottleneck
eventBus.StartConsuming("user-service", "single-consumer")
```

### 3. Acknowledge Messages

```go
// ✅ Good - Always ack after processing
handler(ctx, event)
client.XAck(ctx, stream, group, messageID)

// ❌ Bad - Forgot to ack (messages redelivered)
handler(ctx, event)
// Missing ack
```

### 4. Handle Pending Messages

```go
// Check for pending messages on startup
pending, _ := client.XPendingExt(ctx, &redis.XPendingExtArgs{
    Stream: streamName,
    Group:  groupName,
}).Result()

for _, p := range pending {
    // Process pending messages
}
```

### 5. Monitor Stream Length

```go
// Prevent stream from growing too large
length, _ := client.XLen(ctx, streamName).Result()
if length > maxStreamLength {
    // Trim stream or archive old messages
    client.XTrimMaxLen(ctx, streamName, maxStreamLength)
}
```

### 6. Use Type Registry

```go
type EventRegistry map[string]func() Event

var registry = EventRegistry{
    "user.created": func() Event { return &UserCreatedEvent{} },
    "user.updated": func() Event { return &UserUpdatedEvent{} },
}

func (b *RedisEventBus) createEventFromPayload(eventType string, payload []byte) Event {
    factory, ok := registry[eventType]
    if !ok {
        return nil
    }
    event := factory()
    json.Unmarshal(payload, event)
    return event
}
```

---

## Summary

Redis provides two patterns for messaging:

1. **Pub/Sub**: Simple, fast, but no persistence
2. **Streams**: Persistent, ordered, with consumer groups

**Use Pub/Sub for:**
- Real-time notifications
- Non-critical events
- Fire-and-forget patterns

**Use Streams for:**
- Event persistence
- Guaranteed delivery
- Event sourcing
- Consumer groups

---

## Next Steps

- **[RabbitMQ Implementation](./07-message-broker-rabbitmq.md)** - Learn RabbitMQ setup and usage
- **[Pros and Cons](./08-message-broker-pros-cons.md)** - Detailed analysis
- **[Deployment Guide](./09-message-broker-deployment.md)** - Deploy Redis in production


