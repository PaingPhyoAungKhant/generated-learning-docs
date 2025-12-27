# Message Broker: RabbitMQ Implementation

## Table of Contents
- [RabbitMQ Overview](#rabbitmq-overview)
- [Core Concepts](#core-concepts)
- [Setup and Installation](#setup-and-installation)
- [Implementation Guide](#implementation-guide)
- [Code Examples](#code-examples)
- [Best Practices](#best-practices)
- [Advanced Patterns](#advanced-patterns)

---

## RabbitMQ Overview

RabbitMQ is a robust, open-source message broker that implements the Advanced Message Queuing Protocol (AMQP). It provides reliable message delivery, complex routing, and enterprise-grade features.

### Why RabbitMQ?

- ✅ **Reliability**: Guaranteed message delivery
- ✅ **Flexible Routing**: Exchanges, queues, bindings
- ✅ **Management UI**: Web-based management interface
- ✅ **Dead Letter Queues**: Built-in error handling
- ✅ **Message Acknowledgments**: Reliable processing
- ✅ **Mature**: Production-tested, widely used

---

## Core Concepts

### 1. Exchange

An **exchange** receives messages and routes them to queues based on routing rules.

**Exchange Types:**
- **Direct**: Routes to queue with exact routing key match
- **Topic**: Routes based on pattern matching (wildcards)
- **Fanout**: Broadcasts to all bound queues
- **Headers**: Routes based on message headers

```mermaid
graph LR
    A[Producer] -->|Publish| B[Exchange]
    B -->|Route| C[Queue 1]
    B -->|Route| D[Queue 2]
    B -->|Route| E[Queue 3]
    
    style B fill:#e1f5ff
```

### 2. Queue

A **queue** stores messages until they are consumed by a consumer.

### 3. Binding

A **binding** connects an exchange to a queue with a routing key.

### 4. Routing Key

A **routing key** is used by the exchange to decide which queue(s) to route the message to.

### Architecture Diagram

```mermaid
graph TB
    A[Producer] -->|Publish with routing key| B[Exchange]
    B -->|Binding: user.created| C[User Queue]
    B -->|Binding: user.*| D[All User Events Queue]
    B -->|Binding: *.created| E[All Created Events Queue]
    
    C --> F[Consumer 1]
    D --> G[Consumer 2]
    E --> H[Consumer 3]
    
    style B fill:#e1f5ff
    style C fill:#fff9c4
    style D fill:#fff9c4
    style E fill:#fff9c4
```

---

## Setup and Installation

### Docker Setup (Recommended)

```yaml
# docker-compose.yml
version: '3.8'

services:
  rabbitmq:
    image: rabbitmq:3-management
    ports:
      - "5672:5672"     # AMQP port
      - "15672:15672"   # Management UI
    environment:
      RABBITMQ_DEFAULT_USER: admin
      RABBITMQ_DEFAULT_PASS: admin
    volumes:
      - rabbitmq_data:/var/lib/rabbitmq

volumes:
  rabbitmq_data:
```

```bash
docker-compose up -d
```

### Go Dependencies

```bash
go get github.com/rabbitmq/amqp091-go
```

---

## Implementation Guide

### Basic RabbitMQ Event Bus

```go
// shared/events/rabbitmq_bus.go
package events

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "time"
    
    amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQEventBus struct {
    conn    *amqp.Connection
    channel *amqp.Channel
    exchange string
}

func NewRabbitMQEventBus(url, exchange string) (*RabbitMQEventBus, error) {
    conn, err := amqp.Dial(url)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
    }
    
    ch, err := conn.Channel()
    if err != nil {
        return nil, fmt.Errorf("failed to open channel: %w", err)
    }
    
    // Declare exchange
    err = ch.ExchangeDeclare(
        exchange, // name
        "topic",  // type
        true,     // durable
        false,    // auto-deleted
        false,    // internal
        false,    // no-wait
        nil,      // arguments
    )
    if err != nil {
        return nil, fmt.Errorf("failed to declare exchange: %w", err)
    }
    
    return &RabbitMQEventBus{
        conn:    conn,
        channel: ch,
        exchange: exchange,
    }, nil
}

// Publish sends an event to the exchange
func (b *RabbitMQEventBus) Publish(ctx context.Context, event Event) error {
    data, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    routingKey := event.Type()
    
    err = b.channel.PublishWithContext(
        ctx,
        b.exchange,  // exchange
        routingKey,  // routing key
        false,       // mandatory
        false,       // immediate
        amqp.Publishing{
            ContentType:  "application/json",
            Body:         data,
            DeliveryMode: amqp.Persistent, // Make message persistent
            Timestamp:    time.Now(),
        },
    )
    
    if err != nil {
        return fmt.Errorf("failed to publish message: %w", err)
    }
    
    return nil
}

// Subscribe creates a queue and binds it to the exchange
func (b *RabbitMQEventBus) Subscribe(ctx context.Context, eventType string, handler EventHandler) error {
    // Declare queue
    queue, err := b.channel.QueueDeclare(
        "",    // name (empty = auto-generate)
        true,  // durable
        false, // delete when unused
        false, // exclusive
        false, // no-wait
        nil,   // arguments
    )
    if err != nil {
        return fmt.Errorf("failed to declare queue: %w", err)
    }
    
    // Bind queue to exchange
    err = b.channel.QueueBind(
        queue.Name, // queue name
        eventType,  // routing key
        b.exchange, // exchange
        false,
        nil,
    )
    if err != nil {
        return fmt.Errorf("failed to bind queue: %w", err)
    }
    
    // Consume messages
    msgs, err := b.channel.Consume(
        queue.Name, // queue
        "",         // consumer tag
        false,      // auto-ack (manual ack)
        false,      // exclusive
        false,      // no-local
        false,      // no-wait
        nil,        // arguments
    )
    if err != nil {
        return fmt.Errorf("failed to register consumer: %w", err)
    }
    
    // Process messages in goroutine
    go func() {
        for msg := range msgs {
            if err := b.processMessage(ctx, msg, handler); err != nil {
                log.Printf("Failed to process message: %v", err)
                // Nack message (requeue or send to DLQ)
                msg.Nack(false, true) // requeue
                continue
            }
            
            // Acknowledge message
            msg.Ack(false)
        }
    }()
    
    return nil
}

func (b *RabbitMQEventBus) processMessage(ctx context.Context, msg amqp.Delivery, handler EventHandler) error {
    // Parse event
    var eventData map[string]interface{}
    if err := json.Unmarshal(msg.Body, &eventData); err != nil {
        return fmt.Errorf("failed to unmarshal message: %w", err)
    }
    
    // Create event from data
    event := b.createEventFromData(msg.RoutingKey, eventData)
    
    // Execute handler
    return handler(ctx, event)
}

func (b *RabbitMQEventBus) Close() error {
    if err := b.channel.Close(); err != nil {
        return err
    }
    return b.conn.Close()
}
```

### Enhanced Implementation with Consumer Groups

```go
type RabbitMQEventBus struct {
    conn     *amqp.Connection
    channel  *amqp.Channel
    exchange string
    handlers map[string][]EventHandler
    mu       sync.RWMutex
}

func (b *RabbitMQEventBus) SubscribeWithGroup(ctx context.Context, eventType, queueName, consumerTag string, handler EventHandler) error {
    // Declare named queue (for consumer groups)
    _, err := b.channel.QueueDeclare(
        queueName, // name
        true,      // durable
        false,     // delete when unused
        false,     // exclusive
        false,     // no-wait
        amqp.Table{
            "x-message-ttl": 60000, // TTL in milliseconds
        },
    )
    if err != nil {
        return fmt.Errorf("failed to declare queue: %w", err)
    }
    
    // Bind queue to exchange
    err = b.channel.QueueBind(
        queueName,
        eventType,
        b.exchange,
        false,
        nil,
    )
    if err != nil {
        return fmt.Errorf("failed to bind queue: %w", err)
    }
    
    // Set QoS (prefetch count)
    err = b.channel.Qos(
        1,     // prefetch count
        0,     // prefetch size
        false, // global
    )
    if err != nil {
        return fmt.Errorf("failed to set QoS: %w", err)
    }
    
    // Consume messages
    msgs, err := b.channel.Consume(
        queueName,
        consumerTag,
        false, // manual ack
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return fmt.Errorf("failed to register consumer: %w", err)
    }
    
    // Process messages
    go func() {
        for msg := range msgs {
            if err := b.processMessage(ctx, msg, handler); err != nil {
                log.Printf("Handler error: %v", err)
                msg.Nack(false, true) // Requeue
                continue
            }
            msg.Ack(false)
        }
    }()
    
    return nil
}
```

---

## Code Examples

### Complete Example: Expense Tracker

```go
// cmd/api/main.go
package main

import (
    "context"
    "expense-tracker/shared/events"
    "log"
)

func main() {
    // Create RabbitMQ event bus
    eventBus, err := events.NewRabbitMQEventBus(
        "amqp://admin:admin@localhost:5672/",
        "expense-tracker-events",
    )
    if err != nil {
        log.Fatal(err)
    }
    defer eventBus.Close()
    
    // Subscribe to events
    ctx := context.Background()
    
    // User created event
    eventBus.Subscribe(ctx, "user.created", func(ctx context.Context, event events.Event) error {
        userCreated := event.(events.UserCreatedEvent)
        log.Printf("User created: %s", userCreated.UserID)
        // Send welcome email, etc.
        return nil
    })
    
    // Expense created event
    eventBus.Subscribe(ctx, "expense.created", func(ctx context.Context, event events.Event) error {
        expenseCreated := event.(events.ExpenseCreatedEvent)
        log.Printf("Expense created: %s", expenseCreated.ExpenseID)
        // Update analytics, check budget, etc.
        return nil
    })
    
    // Publish events
    userEvent := events.UserCreatedEvent{
        UserID: "123",
        Email:  "user@example.com",
    }
    if err := eventBus.Publish(ctx, userEvent); err != nil {
        log.Printf("Failed to publish: %v", err)
    }
    
    // Keep application running
    select {}
}
```

### Topic Exchange with Pattern Matching

```go
// Use topic exchange for flexible routing
exchange := "expense-tracker-events"
exchangeType := "topic"

// Bindings:
// "user.created" -> exact match
// "user.*" -> all user events
// "*.created" -> all created events
// "#" -> all events

// Subscribe to all user events
eventBus.Subscribe(ctx, "user.*", handler)

// Subscribe to all created events
eventBus.Subscribe(ctx, "*.created", handler)
```

### Fanout Exchange for Broadcasting

```go
// Fanout exchange broadcasts to all bound queues
err = ch.ExchangeDeclare(
    "notifications", // name
    "fanout",        // type
    true,
    false,
    false,
    false,
    nil,
)

// All queues bound to this exchange receive all messages
// Routing key is ignored in fanout exchanges
```

### Direct Exchange for Point-to-Point

```go
// Direct exchange routes to queue with exact routing key match
err = ch.ExchangeDeclare(
    "tasks",  // name
    "direct", // type
    true,
    false,
    false,
    false,
    nil,
)

// Queue with routing key "task.high" only receives messages with that key
```

---

## Best Practices

### 1. Use Durable Queues and Exchanges

```go
// ✅ Good - Durable (survives broker restart)
ch.QueueDeclare(
    "user-events",
    true,  // durable
    false,
    false,
    false,
    nil,
)

// ❌ Bad - Non-durable (lost on restart)
ch.QueueDeclare(
    "user-events",
    false, // not durable
    false,
    false,
    false,
    nil,
)
```

### 2. Use Persistent Messages

```go
// ✅ Good - Persistent message
ch.PublishWithContext(
    ctx,
    exchange,
    routingKey,
    false,
    false,
    amqp.Publishing{
        DeliveryMode: amqp.Persistent, // Persistent
        Body:         data,
    },
)
```

### 3. Manual Acknowledgments

```go
// ✅ Good - Manual ack (reliable)
msgs, _ := ch.Consume(queue, "", false, false, false, false, nil)
for msg := range msgs {
    process(msg)
    msg.Ack(false) // Acknowledge after processing
}

// ❌ Bad - Auto-ack (message lost if handler crashes)
msgs, _ := ch.Consume(queue, "", true, false, false, false, nil)
```

### 4. Set Prefetch Count

```go
// Limit unacknowledged messages per consumer
ch.Qos(
    10,    // prefetch count (max 10 unacked messages)
    0,
    false,
)
```

### 5. Dead Letter Queue

```go
// Declare DLQ
dlq, _ := ch.QueueDeclare(
    "user-events-dlq",
    true,
    false,
    false,
    false,
    nil,
)

// Declare main queue with DLQ
mainQueue, _ := ch.QueueDeclare(
    "user-events",
    true,
    false,
    false,
    false,
    amqp.Table{
        "x-dead-letter-exchange": "",
        "x-dead-letter-routing-key": "user-events-dlq",
    },
)
```

### 6. Connection Recovery

```go
type RabbitMQEventBus struct {
    conn    *amqp.Connection
    channel *amqp.Channel
    url     string
    // ...
}

func (b *RabbitMQEventBus) reconnect() error {
    conn, err := amqp.Dial(b.url)
    if err != nil {
        return err
    }
    
    ch, err := conn.Channel()
    if err != nil {
        return err
    }
    
    b.conn = conn
    b.channel = ch
    
    // Re-declare exchanges, queues, bindings
    // Re-subscribe to events
    
    return nil
}

// Listen for connection errors
go func() {
    err := <-b.conn.NotifyClose(make(chan *amqp.Error))
    log.Printf("Connection closed: %v", err)
    b.reconnect()
}()
```

---

## Advanced Patterns

### Request-Reply Pattern

```go
// Request queue
requestQueue, _ := ch.QueueDeclare(
    "requests",
    true,
    false,
    false,
    false,
    nil,
)

// Reply queue (exclusive, auto-delete)
replyQueue, _ := ch.QueueDeclare(
    "",    // auto-generate name
    false,
    false,
    true,  // exclusive
    false,
    nil,
)

// Send request with reply-to
ch.PublishWithContext(
    ctx,
    "",
    "requests",
    false,
    false,
    amqp.Publishing{
        Body:       requestData,
        ReplyTo:    replyQueue.Name,
        CorrelationID: correlationID,
    },
)

// Consume replies
msgs, _ := ch.Consume(replyQueue.Name, "", true, false, false, false, nil)
for msg := range msgs {
    if msg.CorrelationID == correlationID {
        // This is our reply
        handleReply(msg.Body)
        break
    }
}
```

### Priority Queues

```go
// Declare queue with priority support
queue, _ := ch.QueueDeclare(
    "priority-tasks",
    true,
    false,
    false,
    false,
    amqp.Table{
        "x-max-priority": 10, // Max priority level
    },
)

// Publish with priority
ch.PublishWithContext(
    ctx,
    "",
    "priority-tasks",
    false,
    false,
    amqp.Publishing{
        Body:     data,
        Priority: 9, // High priority
    },
)
```

### Delayed Messages

```go
// Use rabbitmq-delayed-message-exchange plugin
// Or use TTL + DLQ pattern

// Queue with TTL
queue, _ := ch.QueueDeclare(
    "delayed-tasks",
    true,
    false,
    false,
    false,
    amqp.Table{
        "x-message-ttl": 60000, // 60 seconds
        "x-dead-letter-exchange": "main-exchange",
        "x-dead-letter-routing-key": "tasks",
    },
)

// Publish to delayed queue
ch.PublishWithContext(ctx, "", "delayed-tasks", false, false, amqp.Publishing{
    Body: data,
})
// Message will be moved to main queue after TTL expires
```

---

## Error Handling

### Retry with Exponential Backoff

```go
func (b *RabbitMQEventBus) PublishWithRetry(ctx context.Context, event Event, maxRetries int) error {
    var err error
    for i := 0; i < maxRetries; i++ {
        err = b.Publish(ctx, event)
        if err == nil {
            return nil
        }
        
        if i < maxRetries-1 {
            backoff := time.Duration(1<<uint(i)) * time.Second
            time.Sleep(backoff)
        }
    }
    return fmt.Errorf("failed after %d retries: %w", maxRetries, err)
}
```

### Dead Letter Queue Handling

```go
// Process DLQ messages
func (b *RabbitMQEventBus) ProcessDLQ(ctx context.Context, dlqName string) error {
    msgs, err := b.channel.Consume(
        dlqName,
        "",
        false,
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    for msg := range msgs {
        // Log failed message
        log.Printf("DLQ message: %s, Error: %s", msg.RoutingKey, msg.Headers["x-death"])
        
        // Option 1: Manual retry
        // Option 2: Archive
        // Option 3: Alert
        
        msg.Ack(false)
    }
    
    return nil
}
```

---

## Summary

RabbitMQ provides:

1. **Reliable Delivery**: Guaranteed message delivery
2. **Flexible Routing**: Exchanges, queues, bindings
3. **Management UI**: Web interface for monitoring
4. **Dead Letter Queues**: Built-in error handling
5. **Consumer Groups**: Load balancing across consumers

**Key Takeaways:**
- Use topic exchange for flexible routing
- Always use durable queues and persistent messages
- Use manual acknowledgments for reliability
- Set prefetch count to limit unacked messages
- Implement dead letter queues for failed messages
- Handle connection recovery

---

## Next Steps

- **[Pros and Cons](./08-message-broker-pros-cons.md)** - Detailed analysis of message brokers
- **[Deployment Guide](./09-message-broker-deployment.md)** - Deploy RabbitMQ in production


