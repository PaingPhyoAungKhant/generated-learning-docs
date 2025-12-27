# 📚 Lesson 18: RabbitMQ Fundamentals - Production Message Broker

## 🎯 Learning Objectives

By the end of this lesson, you will:
- **Master RabbitMQ architecture** and core concepts
- **Understand exchanges, queues, and routing** patterns
- **Implement production-ready message publishing** with error handling
- **Build robust message consumers** with retry logic
- **Design message durability** and persistence strategies
- **Create dead letter queues** for failed message handling
- **Implement message acknowledgment** and rejection patterns
- **Build monitoring and observability** for message flows
- **Design high-availability** RabbitMQ clusters
- **Implement security** and access control

## 🐰 RabbitMQ Architecture Deep Dive

### Core Components

```
┌─────────────────────────────────────────────────────────────────┐
│                    RabbitMQ Message Broker                       │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│  Producer   │ │  Exchange   │ │   Queue     │
│             │ │             │ │             │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │Publish  │ │ │ │Routing  │ │ │ │Messages │ │
│ │Messages │ │ │ │Logic    │ │ │ │Storage  │ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│  Consumer   │ │  Binding     │ │  Dead Letter│
│             │ │             │ │  Queue      │
│ ┌─────────┐ │ │ ┌─────────┐ │ │ ┌─────────┐ │
│ │Consume  │ │ │ │Routing  │ │ │ │Failed   │ │
│ │Messages │ │ │ │Key      │ │ │ │Messages │ │
│ └─────────┘ │ │ └─────────┘ │ │ └─────────┘ │
└─────────────┘ └─────────────┘ └─────────────┘
```

### Exchange Types Explained

**1. Direct Exchange**
```
┌─────────────┐    routing key: "user.created"    ┌─────────────┐
│   Producer   │ ────────────────────────────────► │   Queue     │
│             │                                   │             │
└─────────────┘                                   └─────────────┘
```

**2. Topic Exchange**
```
┌─────────────┐    routing key: "user.*.created"  ┌─────────────┐
│   Producer   │ ────────────────────────────────► │   Queue     │
│             │                                   │             │
└─────────────┘                                   └─────────────┘
```

**3. Fanout Exchange**
```
┌─────────────┐                                   ┌─────────────┐
│   Producer   │ ────────────────────────────────► │   Queue 1   │
│             │                                   │             │
└─────────────┘                                   └─────────────┘
                           │
                           ▼
                   ┌─────────────┐
                   │   Queue 2   │
                   │             │
                   └─────────────┘
                           │
                           ▼
                   ┌─────────────┐
                   │   Queue 3   │
                   │             │
                   └─────────────┘
```

**4. Headers Exchange**
```
┌─────────────┐    headers: {"type": "user"}      ┌─────────────┐
│   Producer   │ ────────────────────────────────► │   Queue     │
│             │                                   │             │
└─────────────┘                                   └─────────────┘
```

## 🏗️ RabbitMQ Producer Implementation

### Connection Management

```go
package rabbitmq

import (
    "context"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type ConnectionManager struct {
    url      string
    conn     *amqp091.Connection
    channel  *amqp091.Channel
    logger   *logrus.Logger
    isConnected bool
}

type ConnectionConfig struct {
    URL            string
    MaxRetries     int
    RetryInterval  time.Duration
    Heartbeat      time.Duration
    ConnectionTimeout time.Duration
}

func NewConnectionManager(config ConnectionConfig, logger *logrus.Logger) *ConnectionManager {
    return &ConnectionManager{
        url:     config.URL,
        logger:  logger,
    }
}

func (cm *ConnectionManager) Connect() error {
    var err error
    
    for i := 0; i < 3; i++ {
        cm.conn, err = amqp091.Dial(cm.url)
        if err == nil {
            break
        }
        
        cm.logger.WithError(err).WithField("attempt", i+1).Warn("Failed to connect to RabbitMQ")
        time.Sleep(time.Second * 2)
    }
    
    if err != nil {
        return fmt.Errorf("failed to connect to RabbitMQ after 3 attempts: %w", err)
    }
    
    cm.channel, err = cm.conn.Channel()
    if err != nil {
        return fmt.Errorf("failed to open channel: %w", err)
    }
    
    cm.isConnected = true
    cm.logger.Info("Connected to RabbitMQ successfully")
    
    // Setup connection monitoring
    go cm.monitorConnection()
    
    return nil
}

func (cm *ConnectionManager) monitorConnection() {
    notify := cm.conn.NotifyClose(make(chan *amqp091.Error))
    
    for err := range notify {
        if err != nil {
            cm.logger.WithError(err).Error("RabbitMQ connection lost")
            cm.isConnected = false
            
            // Attempt to reconnect
            go cm.reconnect()
        }
    }
}

func (cm *ConnectionManager) reconnect() {
    for {
        time.Sleep(5 * time.Second)
        
        if cm.isConnected {
            return
        }
        
        cm.logger.Info("Attempting to reconnect to RabbitMQ...")
        if err := cm.Connect(); err != nil {
            cm.logger.WithError(err).Error("Reconnection failed")
            continue
        }
        
        cm.logger.Info("Reconnected to RabbitMQ successfully")
        return
    }
}

func (cm *ConnectionManager) Close() error {
    if cm.channel != nil {
        cm.channel.Close()
    }
    if cm.conn != nil {
        return cm.conn.Close()
    }
    return nil
}
```

### Message Publisher

```go
package publisher

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type MessagePublisher struct {
    conn     *amqp091.Connection
    channel  *amqp091.Channel
    logger   *logrus.Logger
}

type PublishConfig struct {
    Exchange   string
    RoutingKey string
    Mandatory  bool
    Immediate  bool
}

type Message struct {
    ID        string                 `json:"id"`
    Type      string                 `json:"type"`
    Source    string                 `json:"source"`
    Data      interface{}            `json:"data"`
    Timestamp time.Time              `json:"timestamp"`
    Headers   map[string]interface{} `json:"headers,omitempty"`
}

func NewMessagePublisher(conn *amqp091.Connection, logger *logrus.Logger) (*MessagePublisher, error) {
    channel, err := conn.Channel()
    if err != nil {
        return nil, fmt.Errorf("failed to open channel: %w", err)
    }
    
    return &MessagePublisher{
        conn:    conn,
        channel: channel,
        logger:  logger,
    }, nil
}

func (mp *MessagePublisher) PublishMessage(ctx context.Context, config PublishConfig, message *Message) error {
    // Serialize message
    data, err := json.Marshal(message)
    if err != nil {
        return fmt.Errorf("failed to marshal message: %w", err)
    }
    
    // Set message properties
    publishing := amqp091.Publishing{
        ContentType:  "application/json",
        Body:        data,
        Timestamp:   time.Now(),
        MessageId:   message.ID,
        Type:        message.Type,
        Headers:     message.Headers,
        DeliveryMode: amqp091.Persistent, // Make message persistent
    }
    
    // Publish message
    err = mp.channel.PublishWithContext(
        ctx,
        config.Exchange,
        config.RoutingKey,
        config.Mandatory,
        config.Immediate,
        publishing,
    )
    
    if err != nil {
        mp.logger.WithError(err).WithFields(logrus.Fields{
            "exchange":    config.Exchange,
            "routing_key": config.RoutingKey,
            "message_id":  message.ID,
        }).Error("Failed to publish message")
        return fmt.Errorf("failed to publish message: %w", err)
    }
    
    mp.logger.WithFields(logrus.Fields{
        "exchange":    config.Exchange,
        "routing_key": config.RoutingKey,
        "message_id":  message.ID,
        "message_type": message.Type,
    }).Info("Message published successfully")
    
    return nil
}

func (mp *MessagePublisher) PublishUserCreated(ctx context.Context, userID int, email, username string) error {
    message := &Message{
        ID:        generateMessageID(),
        Type:      "user.created",
        Source:    "auth-service",
        Timestamp: time.Now(),
        Data: map[string]interface{}{
            "user_id":  userID,
            "email":    email,
            "username": username,
        },
        Headers: map[string]interface{}{
            "priority": 1,
            "version":  "1.0",
        },
    }
    
    config := PublishConfig{
        Exchange:   "user.events",
        RoutingKey: "user.created",
        Mandatory:  true,
        Immediate:  false,
    }
    
    return mp.PublishMessage(ctx, config, message)
}

func (mp *MessagePublisher) PublishUserLoggedIn(ctx context.Context, userID int, email, ipAddress string) error {
    message := &Message{
        ID:        generateMessageID(),
        Type:      "user.logged_in",
        Source:    "auth-service",
        Timestamp: time.Now(),
        Data: map[string]interface{}{
            "user_id":    userID,
            "email":      email,
            "ip_address": ipAddress,
        },
        Headers: map[string]interface{}{
            "priority": 2,
            "version":  "1.0",
        },
    }
    
    config := PublishConfig{
        Exchange:   "user.events",
        RoutingKey: "user.logged_in",
        Mandatory:  true,
        Immediate:  false,
    }
    
    return mp.PublishMessage(ctx, config, message)
}

func generateMessageID() string {
    return fmt.Sprintf("msg_%d", time.Now().UnixNano())
}
```

## 🔄 RabbitMQ Consumer Implementation

### Message Consumer

```go
package consumer

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type MessageConsumer struct {
    conn     *amqp091.Connection
    channel  *amqp091.Channel
    logger   *logrus.Logger
}

type ConsumerConfig struct {
    Exchange   string
    Queue      string
    RoutingKey string
    Consumer   string
    AutoAck    bool
    Exclusive  bool
    NoLocal    bool
    NoWait     bool
}

type MessageHandler func(ctx context.Context, message *Message) error

func NewMessageConsumer(conn *amqp091.Connection, logger *logrus.Logger) (*MessageConsumer, error) {
    channel, err := conn.Channel()
    if err != nil {
        return nil, fmt.Errorf("failed to open channel: %w", err)
    }
    
    return &MessageConsumer{
        conn:    conn,
        channel: channel,
        logger:  logger,
    }, nil
}

func (mc *MessageConsumer) StartConsuming(ctx context.Context, config ConsumerConfig, handler MessageHandler) error {
    // Declare exchange
    err := mc.channel.ExchangeDeclare(
        config.Exchange,
        "topic", // Exchange type
        true,    // Durable
        false,   // Auto-delete
        false,   // Internal
        false,   // No-wait
        nil,     // Arguments
    )
    if err != nil {
        return fmt.Errorf("failed to declare exchange: %w", err)
    }
    
    // Declare queue
    queue, err := mc.channel.QueueDeclare(
        config.Queue,
        true,  // Durable
        false, // Delete when unused
        false, // Exclusive
        false, // No-wait
        nil,   // Arguments
    )
    if err != nil {
        return fmt.Errorf("failed to declare queue: %w", err)
    }
    
    // Bind queue to exchange
    err = mc.channel.QueueBind(
        queue.Name,
        config.RoutingKey,
        config.Exchange,
        false, // No-wait
        nil,   // Arguments
    )
    if err != nil {
        return fmt.Errorf("failed to bind queue: %w", err)
    }
    
    // Set QoS
    err = mc.channel.Qos(1, 0, false)
    if err != nil {
        return fmt.Errorf("failed to set QoS: %w", err)
    }
    
    // Start consuming
    msgs, err := mc.channel.Consume(
        queue.Name,
        config.Consumer,
        config.AutoAck,
        config.Exclusive,
        config.NoLocal,
        config.NoWait,
        nil,
    )
    if err != nil {
        return fmt.Errorf("failed to register consumer: %w", err)
    }
    
    mc.logger.WithFields(logrus.Fields{
        "exchange":    config.Exchange,
        "queue":       config.Queue,
        "routing_key": config.RoutingKey,
    }).Info("Started consuming messages")
    
    // Process messages
    go mc.processMessages(ctx, msgs, handler)
    
    return nil
}

func (mc *MessageConsumer) processMessages(ctx context.Context, msgs <-chan amqp091.Delivery, handler MessageHandler) {
    for {
        select {
        case <-ctx.Done():
            mc.logger.Info("Stopping message consumer")
            return
        case msg, ok := <-msgs:
            if !ok {
                mc.logger.Warn("Message channel closed")
                return
            }
            
            mc.handleMessage(ctx, msg, handler)
        }
    }
}

func (mc *MessageConsumer) handleMessage(ctx context.Context, delivery amqp091.Delivery, handler MessageHandler) {
    start := time.Now()
    
    // Parse message
    var message Message
    if err := json.Unmarshal(delivery.Body, &message); err != nil {
        mc.logger.WithError(err).Error("Failed to unmarshal message")
        delivery.Nack(false, false) // Reject and don't requeue
        return
    }
    
    mc.logger.WithFields(logrus.Fields{
        "message_id":   message.ID,
        "message_type": message.Type,
        "routing_key":  delivery.RoutingKey,
    }).Info("Processing message")
    
    // Process message
    if err := handler(ctx, &message); err != nil {
        mc.logger.WithError(err).WithFields(logrus.Fields{
            "message_id":   message.ID,
            "message_type": message.Type,
        }).Error("Failed to process message")
        
        // Reject and requeue for retry
        delivery.Nack(false, true)
        return
    }
    
    // Acknowledge message
    delivery.Ack(false)
    
    duration := time.Since(start)
    mc.logger.WithFields(logrus.Fields{
        "message_id":   message.ID,
        "message_type": message.Type,
        "duration_ms":  duration.Milliseconds(),
    }).Info("Message processed successfully")
}
```

### Dead Letter Queue Implementation

```go
package dlq

import (
    "context"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type DeadLetterQueue struct {
    channel *amqp091.Channel
    logger  *logrus.Logger
}

func NewDeadLetterQueue(channel *amqp091.Channel, logger *logrus.Logger) *DeadLetterQueue {
    return &DeadLetterQueue{
        channel: channel,
        logger:  logger,
    }
}

func (dlq *DeadLetterQueue) SetupDeadLetterQueue(exchange, queue string) error {
    // Declare dead letter exchange
    err := dlq.channel.ExchangeDeclare(
        exchange+".dlx",
        "direct",
        true,  // Durable
        false, // Auto-delete
        false, // Internal
        false, // No-wait
        nil,   // Arguments
    )
    if err != nil {
        return fmt.Errorf("failed to declare dead letter exchange: %w", err)
    }
    
    // Declare dead letter queue
    dlqQueue, err := dlq.channel.QueueDeclare(
        queue+".dlq",
        true,  // Durable
        false, // Delete when unused
        false, // Exclusive
        false, // No-wait
        nil,   // Arguments
    )
    if err != nil {
        return fmt.Errorf("failed to declare dead letter queue: %w", err)
    }
    
    // Bind dead letter queue to dead letter exchange
    err = dlq.channel.QueueBind(
        dlqQueue.Name,
        "failed",
        exchange+".dlx",
        false, // No-wait
        nil,   // Arguments
    )
    if err != nil {
        return fmt.Errorf("failed to bind dead letter queue: %w", err)
    }
    
    dlq.logger.WithFields(logrus.Fields{
        "exchange": exchange,
        "queue":    queue,
    }).Info("Dead letter queue setup completed")
    
    return nil
}

func (dlq *DeadLetterQueue) PublishToDeadLetter(ctx context.Context, originalMessage *Message, error error) error {
    dlqMessage := &Message{
        ID:        generateMessageID(),
        Type:      "message.failed",
        Source:    "dead-letter-queue",
        Timestamp: time.Now(),
        Data: map[string]interface{}{
            "original_message": originalMessage,
            "error":           error.Error(),
            "failed_at":       time.Now(),
        },
    }
    
    data, err := json.Marshal(dlqMessage)
    if err != nil {
        return fmt.Errorf("failed to marshal dead letter message: %w", err)
    }
    
    publishing := amqp091.Publishing{
        ContentType:  "application/json",
        Body:        data,
        Timestamp:   time.Now(),
        MessageId:   dlqMessage.ID,
        Type:        dlqMessage.Type,
        DeliveryMode: amqp091.Persistent,
    }
    
    err = dlq.channel.PublishWithContext(
        ctx,
        "user.events.dlx", // Dead letter exchange
        "failed",          // Routing key
        false,             // Mandatory
        false,             // Immediate
        publishing,
    )
    
    if err != nil {
        dlq.logger.WithError(err).Error("Failed to publish to dead letter queue")
        return fmt.Errorf("failed to publish to dead letter queue: %w", err)
    }
    
    dlq.logger.WithFields(logrus.Fields{
        "original_message_id": originalMessage.ID,
        "error":              error.Error(),
    }).Info("Message sent to dead letter queue")
    
    return nil
}
```

## 🔄 Message Retry Logic

### Retry Mechanism

```go
package retry

import (
    "context"
    "fmt"
    "time"

    "github.com/sirupsen/logrus"
)

type RetryConfig struct {
    MaxRetries    int
    InitialDelay  time.Duration
    MaxDelay      time.Duration
    BackoffFactor float64
}

type RetryHandler struct {
    config RetryConfig
    logger *logrus.Logger
}

func NewRetryHandler(config RetryConfig, logger *logrus.Logger) *RetryHandler {
    return &RetryHandler{
        config: config,
        logger: logger,
    }
}

func (rh *RetryHandler) ExecuteWithRetry(ctx context.Context, operation func() error) error {
    var lastErr error
    
    for attempt := 0; attempt <= rh.config.MaxRetries; attempt++ {
        if attempt > 0 {
            delay := rh.calculateDelay(attempt)
            rh.logger.WithFields(logrus.Fields{
                "attempt": attempt,
                "delay_ms": delay.Milliseconds(),
            }).Info("Retrying operation")
            
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(delay):
            }
        }
        
        err := operation()
        if err == nil {
            if attempt > 0 {
                rh.logger.WithField("attempt", attempt).Info("Operation succeeded after retry")
            }
            return nil
        }
        
        lastErr = err
        rh.logger.WithError(err).WithField("attempt", attempt).Warn("Operation failed")
    }
    
    rh.logger.WithError(lastErr).WithField("max_retries", rh.config.MaxRetries).Error("Operation failed after all retries")
    return fmt.Errorf("operation failed after %d retries: %w", rh.config.MaxRetries, lastErr)
}

func (rh *RetryHandler) calculateDelay(attempt int) time.Duration {
    delay := float64(rh.config.InitialDelay) * rh.config.BackoffFactor
    for i := 1; i < attempt; i++ {
        delay *= rh.config.BackoffFactor
    }
    
    if delay > float64(rh.config.MaxDelay) {
        delay = float64(rh.config.MaxDelay)
    }
    
    return time.Duration(delay)
}
```

## 📊 Monitoring and Metrics

### RabbitMQ Metrics

```go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

type RabbitMQMetrics struct {
    messagesPublished   prometheus.Counter
    messagesConsumed    prometheus.Counter
    messagesFailed      prometheus.Counter
    messagesRetried     prometheus.Counter
    publishDuration     prometheus.Histogram
    consumeDuration     prometheus.Histogram
    queueDepth          prometheus.Gauge
    connectionStatus    prometheus.Gauge
}

func NewRabbitMQMetrics() *RabbitMQMetrics {
    return &RabbitMQMetrics{
        messagesPublished: promauto.NewCounter(prometheus.CounterOpts{
            Name: "rabbitmq_messages_published_total",
            Help: "Total number of messages published",
        }),
        messagesConsumed: promauto.NewCounter(prometheus.CounterOpts{
            Name: "rabbitmq_messages_consumed_total",
            Help: "Total number of messages consumed",
        }),
        messagesFailed: promauto.NewCounter(prometheus.CounterOpts{
            Name: "rabbitmq_messages_failed_total",
            Help: "Total number of messages that failed processing",
        }),
        messagesRetried: promauto.NewCounter(prometheus.CounterOpts{
            Name: "rabbitmq_messages_retried_total",
            Help: "Total number of messages retried",
        }),
        publishDuration: promauto.NewHistogram(prometheus.HistogramOpts{
            Name: "rabbitmq_publish_duration_seconds",
            Help: "Duration of message publishing",
        }),
        consumeDuration: promauto.NewHistogram(prometheus.HistogramOpts{
            Name: "rabbitmq_consume_duration_seconds",
            Help: "Duration of message consumption",
        }),
        queueDepth: promauto.NewGauge(prometheus.GaugeOpts{
            Name: "rabbitmq_queue_depth",
            Help: "Current depth of the message queue",
        }),
        connectionStatus: promauto.NewGauge(prometheus.GaugeOpts{
            Name: "rabbitmq_connection_status",
            Help: "RabbitMQ connection status (1=connected, 0=disconnected)",
        }),
    }
}

func (m *RabbitMQMetrics) RecordMessagePublished() {
    m.messagesPublished.Inc()
}

func (m *RabbitMQMetrics) RecordMessageConsumed() {
    m.messagesConsumed.Inc()
}

func (m *RabbitMQMetrics) RecordMessageFailed() {
    m.messagesFailed.Inc()
}

func (m *RabbitMQMetrics) RecordMessageRetried() {
    m.messagesRetried.Inc()
}

func (m *RabbitMQMetrics) RecordPublishDuration(duration float64) {
    m.publishDuration.Observe(duration)
}

func (m *RabbitMQMetrics) RecordConsumeDuration(duration float64) {
    m.consumeDuration.Observe(duration)
}

func (m *RabbitMQMetrics) SetQueueDepth(depth float64) {
    m.queueDepth.Set(depth)
}

func (m *RabbitMQMetrics) SetConnectionStatus(connected bool) {
    if connected {
        m.connectionStatus.Set(1)
    } else {
        m.connectionStatus.Set(0)
    }
}
```

## 🚀 Production Configuration

### Environment Configuration

```bash
# RabbitMQ Configuration
RABBITMQ_URL=amqp://guest:guest@localhost:5672/
RABBITMQ_VHOST=/
RABBITMQ_HEARTBEAT=60s
RABBITMQ_CONNECTION_TIMEOUT=30s

# Exchange Configuration
USER_EVENTS_EXCHANGE=user.events
AUTH_EVENTS_EXCHANGE=auth.events
NOTIFICATION_EXCHANGE=notifications

# Queue Configuration
USER_CREATED_QUEUE=user.created.queue
USER_LOGGED_IN_QUEUE=user.logged_in.queue
NOTIFICATION_QUEUE=notification.queue

# Dead Letter Queue Configuration
DLQ_ENABLED=true
DLQ_RETRY_COUNT=3
DLQ_RETRY_DELAY=5m

# Monitoring Configuration
METRICS_ENABLED=true
METRICS_PORT=9090
HEALTH_CHECK_INTERVAL=30s
```

### Health Check Implementation

```go
func (cm *ConnectionManager) HealthCheck() gin.HandlerFunc {
    return func(c *gin.Context) {
        health := map[string]interface{}{
            "status":    "healthy",
            "timestamp": time.Now(),
            "service":   "rabbitmq-connection",
        }
        
        // Check connection status
        if !cm.isConnected {
            health["status"] = "unhealthy"
            health["error"] = "Not connected to RabbitMQ"
            c.JSON(503, health)
            return
        }
        
        // Check if channel is open
        if cm.channel == nil {
            health["status"] = "unhealthy"
            health["error"] = "Channel not available"
            c.JSON(503, health)
            return
        }
        
        // Test basic operations
        if err := cm.channel.ExchangeDeclare(
            "health.check",
            "direct",
            false, // Not durable
            true,  // Auto-delete
            false, // Internal
            false, // No-wait
            nil,   // Arguments
        ); err != nil {
            health["status"] = "unhealthy"
            health["error"] = "Failed to declare test exchange"
            c.JSON(503, health)
            return
        }
        
        // Clean up test exchange
        cm.channel.ExchangeDelete("health.check", false, false)
        
        health["rabbitmq"] = "connected"
        c.JSON(200, health)
    }
}
```

This lesson provides comprehensive RabbitMQ fundamentals with production-level features including connection management, message publishing/consuming, dead letter queues, retry logic, monitoring, and health checks!
