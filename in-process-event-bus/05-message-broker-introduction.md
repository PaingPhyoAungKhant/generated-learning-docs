# Message Broker in Monolith: Introduction

## Table of Contents
- [What are Message Brokers?](#what-are-message-brokers)
- [Why Use Message Brokers in Monoliths?](#why-use-message-brokers-in-monoliths)
- [Message Broker Comparison](#message-broker-comparison)
- [Architecture Patterns](#architecture-patterns)
- [When to Use Message Brokers](#when-to-use-message-brokers)
- [Key Concepts](#key-concepts)

---

## What are Message Brokers?

A **Message Broker** is an intermediary program that enables applications, services, and systems to communicate with each other by translating messages between formal messaging protocols. In the context of a modular monolith, message brokers provide a way to decouple services even when they run in the same process, with the added benefits of persistence, guaranteed delivery, and future scalability.

### Key Characteristics

- **Persistence**: Messages are stored and can survive application restarts
- **Guaranteed Delivery**: Messages are delivered even if the consumer is temporarily unavailable
- **Decoupling**: Producers and consumers don't need to know about each other
- **Scalability**: Can handle high throughput and distribute load
- **Reliability**: Built-in retry mechanisms and dead letter queues

---

## Why Use Message Brokers in Monoliths?

### 1. Event Persistence

Unlike in-process event buses, message brokers persist events to disk or memory, allowing you to:
- Replay events after application crashes
- Audit event history
- Debug issues by examining event logs
- Recover from failures

```go
// Event is persisted even if application crashes
messageBroker.Publish(ctx, UserCreatedEvent{...})
// Application crashes
// Event is still available when application restarts
```

### 2. Guaranteed Delivery

Message brokers ensure events are delivered:
- Even if the consumer is temporarily down
- With retry mechanisms
- With acknowledgment systems
- With dead letter queues for failed messages

### 3. Future-Proofing

Using message brokers prepares your monolith for:
- Microservices migration
- Distributed deployment
- Independent service scaling
- Multi-region deployment

### 4. Better Observability

Message brokers provide:
- Message queue depth metrics
- Throughput statistics
- Consumer lag monitoring
- Failed message tracking

### 5. Cross-Language Support

Message brokers enable:
- Integration with services in other languages
- Standard message formats (JSON, Protobuf)
- Protocol compatibility (AMQP, MQTT, etc.)

---

## Message Broker Comparison

### Redis vs RabbitMQ vs Kafka

| Feature | Redis | RabbitMQ | Kafka |
|---------|-------|----------|-------|
| **Type** | In-memory data store | Message broker | Distributed streaming platform |
| **Persistence** | Optional (AOF/RDB) | Yes (disk) | Yes (disk, distributed) |
| **Message Model** | Pub/Sub, Streams | Queues, Exchanges | Topics, Partitions |
| **Throughput** | Very High | High | Extremely High |
| **Latency** | Very Low (ms) | Low (ms) | Low (ms) |
| **Complexity** | Simple | Medium | Complex |
| **Use Case** | Caching, real-time | Task queues, routing | Event streaming, logs |
| **Best For** | Simple pub/sub, caching | Complex routing, reliability | High throughput, event sourcing |

### Detailed Comparison

#### Redis

**Pros:**
- ✅ Very fast (in-memory)
- ✅ Simple setup and usage
- ✅ Pub/Sub for real-time events
- ✅ Streams for persistent events
- ✅ Already used for caching? Use it for events too

**Cons:**
- ❌ Limited message routing
- ❌ No built-in dead letter queues
- ❌ Memory limits (unless using persistence)
- ❌ Less feature-rich than RabbitMQ

**Best For:**
- Simple pub/sub needs
- High-performance requirements
- Already using Redis for caching
- Real-time event distribution

#### RabbitMQ

**Pros:**
- ✅ Rich routing capabilities (exchanges, bindings)
- ✅ Guaranteed delivery
- ✅ Dead letter queues
- ✅ Message acknowledgments
- ✅ Management UI
- ✅ Mature and stable

**Cons:**
- ❌ More complex setup
- ❌ Slower than Redis
- ❌ Requires more resources
- ❌ Steeper learning curve

**Best For:**
- Complex routing requirements
- Need guaranteed delivery
- Task queues and job processing
- Enterprise-grade reliability

#### Kafka

**Pros:**
- ✅ Extremely high throughput
- ✅ Distributed and scalable
- ✅ Event streaming capabilities
- ✅ Event replay
- ✅ Long-term storage

**Cons:**
- ❌ Very complex
- ❌ Overkill for monoliths
- ❌ Requires Zookeeper/KRaft
- ❌ High resource requirements
- ❌ Steep learning curve

**Best For:**
- Event sourcing
- High-volume event streaming
- Microservices at scale
- Real-time analytics

### Decision Matrix

```mermaid
flowchart TD
    A[Need Message Broker?] --> B{Need high throughput?}
    B -->|Yes > 100k msgs/sec| C[Kafka]
    B -->|No| D{Need complex routing?}
    D -->|Yes| E[RabbitMQ]
    D -->|No| F{Already using Redis?}
    F -->|Yes| G[Redis]
    F -->|No| H{Need guaranteed delivery?}
    H -->|Yes| E
    H -->|No| G
    
    style C fill:#ffebee
    style E fill:#e3f2fd
    style G fill:#e8f5e9
```

---

## Architecture Patterns

### Pattern 1: Pub/Sub (Publish-Subscribe)

Multiple consumers receive the same message.

```mermaid
graph LR
    A[Publisher] -->|Publish| B[Message Broker]
    B -->|Deliver| C[Consumer 1]
    B -->|Deliver| D[Consumer 2]
    B -->|Deliver| E[Consumer 3]
    
    style B fill:#e1f5ff
```

**Use Case:** User created event → Send email, update analytics, create default data

### Pattern 2: Work Queue

One message is consumed by one worker (load balancing).

```mermaid
graph LR
    A[Producer 1] -->|Publish| B[Queue]
    C[Producer 2] -->|Publish| B
    B -->|Consume| D[Worker 1]
    B -->|Consume| E[Worker 2]
    B -->|Consume| F[Worker 3]
    
    style B fill:#e1f5ff
```

**Use Case:** Receipt processing → Multiple workers process receipts in parallel

### Pattern 3: Request-Reply

Send a message and wait for a response.

```mermaid
sequenceDiagram
    participant Client
    participant Broker
    participant Worker
    
    Client->>Broker: Request Message
    Broker->>Worker: Deliver Request
    Worker->>Broker: Reply Message
    Broker->>Client: Deliver Reply
```

**Use Case:** Validate expense data → Wait for validation result

### Pattern 4: Event Sourcing

Store all events as the source of truth.

```mermaid
graph LR
    A[Service] -->|Events| B[Event Store]
    B -->|Replay| C[Reconstruct State]
    B -->|Query| D[Event Stream]
    
    style B fill:#e1f5ff
```

**Use Case:** Expense history → Replay all events to reconstruct current state

---

## When to Use Message Brokers

### ✅ Use Message Brokers When:

1. **Need Event Persistence**
   - Must survive application crashes
   - Need event history
   - Compliance/audit requirements

2. **Guaranteed Delivery Required**
   - Critical business events
   - Financial transactions
   - Cannot lose events

3. **Preparing for Microservices**
   - Planning to split services
   - Need independent scaling
   - Different deployment cycles

4. **High Throughput**
   - Millions of events per second
   - Need distributed processing
   - Beyond single process capacity

5. **Complex Routing**
   - Different consumers for different events
   - Message filtering and transformation
   - Priority queues

6. **Cross-Language Integration**
   - Services in different languages
   - Third-party integrations
   - Legacy system integration

### ❌ Don't Use Message Brokers When:

1. **Simple In-Process Needs**
   - All services in same process
   - Don't need persistence
   - Low latency critical

2. **Development Speed Priority**
   - Quick iteration needed
   - No infrastructure setup time
   - Simple requirements

3. **Cost Constraints**
   - No budget for infrastructure
   - Small scale application
   - Minimal operational overhead needed

---

## Key Concepts

### 1. Producer/Publisher

Application that sends messages.

```go
type MessageProducer interface {
    Publish(ctx context.Context, topic string, message []byte) error
}
```

### 2. Consumer/Subscriber

Application that receives messages.

```go
type MessageConsumer interface {
    Subscribe(ctx context.Context, topic string, handler MessageHandler) error
}

type MessageHandler func(ctx context.Context, message []byte) error
```

### 3. Topic/Queue/Stream

Channel where messages are sent and received.

- **Topic** (Kafka): Category of messages
- **Queue** (RabbitMQ): Buffer that holds messages
- **Stream** (Redis): Log-like data structure

### 4. Message Acknowledgment

Consumer confirms message was processed.

```go
// Auto-ack: Message removed immediately after delivery
// Manual-ack: Message removed after explicit acknowledgment
consumer.Ack(messageID)
```

### 5. Dead Letter Queue (DLQ)

Queue for messages that couldn't be processed.

```go
// Message failed after retries → Move to DLQ
deadLetterQueue.Publish(failedMessage)
```

### 6. Message Routing

How messages are delivered to consumers.

- **Direct**: Exact match (RabbitMQ direct exchange)
- **Topic**: Pattern matching (RabbitMQ topic exchange)
- **Fanout**: Broadcast to all (RabbitMQ fanout exchange)

---

## Architecture Diagram

### Message Broker in Modular Monolith

```mermaid
graph TB
    subgraph Application["Go Application Process"]
        A[User Service] -->|Publish| B[Event Bus Interface]
        C[Expense Service] -->|Publish| B
        D[Auth Service] -->|Subscribe| B
        E[Notification Service] -->|Subscribe| B
    end
    
    B -->|Delegate| F[Message Broker]
    
    subgraph Broker["Message Broker Redis/RabbitMQ"]
        F --> G[Topics/Queues]
        G --> H[Consumers]
    end
    
    H -->|Deliver| D
    H -->|Deliver| E
    
    style F fill:#e1f5ff
    style G fill:#fff9c4
```

### Event Flow

```mermaid
sequenceDiagram
    participant UserService
    participant EventBus
    participant MessageBroker
    participant AuthService
    participant NotificationService
    
    UserService->>EventBus: Publish(UserCreatedEvent)
    EventBus->>MessageBroker: Send to "user.created" topic
    MessageBroker->>MessageBroker: Persist message
    MessageBroker->>AuthService: Deliver message
    MessageBroker->>NotificationService: Deliver message
    AuthService->>MessageBroker: Ack
    NotificationService->>MessageBroker: Ack
    MessageBroker->>MessageBroker: Remove message
```

---

## Integration with In-Process Event Bus

You can use both patterns together:

```go
// Hybrid approach
type CompositeEventBus struct {
    local  *InMemoryEventBus  // Fast local delivery
    remote *RedisEventBus      // Persistent remote delivery
}

func (c *CompositeEventBus) Publish(ctx context.Context, event Event) error {
    // Fast local delivery
    c.local.Publish(ctx, event)
    
    // Persistent remote delivery
    c.remote.Publish(ctx, event)
    
    return nil
}
```

**Benefits:**
- Fast local handlers (in-process)
- Persistent events (message broker)
- Best of both worlds

---

## Summary

Message brokers in monoliths provide:

1. **Persistence**: Events survive crashes
2. **Reliability**: Guaranteed delivery
3. **Scalability**: Prepare for microservices
4. **Observability**: Better monitoring
5. **Flexibility**: Complex routing and patterns

**Choose Redis** for simple, high-performance needs.
**Choose RabbitMQ** for complex routing and reliability.
**Choose Kafka** for high-throughput event streaming.

---

## Next Steps

- **[Redis Implementation](./06-message-broker-redis.md)** - Learn how to implement Redis Pub/Sub and Streams
- **[RabbitMQ Implementation](./07-message-broker-rabbitmq.md)** - Learn RabbitMQ setup and usage
- **[Pros and Cons](./08-message-broker-pros-cons.md)** - Detailed analysis of message brokers
- **[Deployment Guide](./09-message-broker-deployment.md)** - How to deploy and operate message brokers


