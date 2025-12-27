# 🏋️ Exercise 18: RabbitMQ Fundamentals Implementation

## 🎯 Exercise Objectives

By the end of this exercise, you will:
- **Build RabbitMQ connection management** with production-level reliability
- **Implement message publishing** with comprehensive error handling
- **Create message consumers** with retry logic and dead letter queues
- **Design exchange and queue patterns** for microservices
- **Implement message routing** and filtering
- **Build monitoring and metrics** for message flows
- **Create comprehensive tests** for all components
- **Handle message failures** gracefully with retry mechanisms
- **Implement production configuration** and health checks

## 🚀 **Step 1: Project Setup**

### Create RabbitMQ Structure

```bash
mkdir -p internal/messaging/{publisher,consumer,connection,dlq}
mkdir -p internal/shared/{metrics,config}
mkdir -p tests/messaging/{unit,integration}
```

### Install Dependencies

```bash
# RabbitMQ client
go get github.com/rabbitmq/amqp091-go

# Redis for rate limiting and caching
go get github.com/redis/go-redis/v9

# Prometheus for metrics
go get github.com/prometheus/client_golang

# Testing utilities
go get github.com/stretchr/testify/assert
go get github.com/stretchr/testify/mock
go get github.com/stretchr/testify/suite
```

## 🔧 **Step 2: Implement Connection Management**

### Create Connection Manager

Create `internal/messaging/connection/manager.go`:

```go
package connection

import (
    "context"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type ConnectionManager struct {
    url         string
    conn        *amqp091.Connection
    channel     *amqp091.Channel
    logger      *logrus.Logger
    isConnected bool
    metrics     *ConnectionMetrics
}

type ConnectionConfig struct {
    URL              string
    MaxRetries       int
    RetryInterval    time.Duration
    Heartbeat        time.Duration
    ConnectionTimeout time.Duration
}

type ConnectionMetrics struct {
    connectionAttempts prometheus.Counter
    connectionFailures prometheus.Counter
    connectionStatus   prometheus.Gauge
}

func NewConnectionManager(config ConnectionConfig, logger *logrus.Logger) *ConnectionManager {
    return &ConnectionManager{
        url:    config.URL,
        logger: logger,
    }
}

func (cm *ConnectionManager) Connect() error {
    var err error
    
    for i := 0; i < 3; i++ {
        cm.logger.WithField("attempt", i+1).Info("Attempting to connect to RabbitMQ")
        
        cm.conn, err = amqp091.Dial(cm.url)
        if err == nil {
            break
        }
        
        cm.logger.WithError(err).WithField("attempt", i+1).Warn("Failed to connect to RabbitMQ")
        time.Sleep(time.Second * 2)
    }
    
    if err != nil {
        cm.metrics.connectionFailures.Inc()
        return fmt.Errorf("failed to connect to RabbitMQ after 3 attempts: %w", err)
    }
    
    cm.channel, err = cm.conn.Channel()
    if err != nil {
        return fmt.Errorf("failed to open channel: %w", err)
    }
    
    cm.isConnected = true
    cm.metrics.connectionStatus.Set(1)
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
            cm.metrics.connectionStatus.Set(0)
            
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

func (cm *ConnectionManager) GetChannel() *amqp091.Channel {
    return cm.channel
}

func (cm *ConnectionManager) IsConnected() bool {
    return cm.isConnected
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

## 📤 **Step 3: Implement Message Publisher**

### Create Message Publisher

Create `internal/messaging/publisher/publisher.go`:

```go
package publisher

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/shared/models"
)

type MessagePublisher struct {
    conn     *amqp091.Connection
    channel  *amqp091.Channel
    logger   *logrus.Logger
    metrics  *PublisherMetrics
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

type PublisherMetrics struct {
    messagesPublished   prometheus.Counter
    publishFailures     prometheus.Counter
    publishDuration     prometheus.Histogram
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
    start := time.Now()
    
    // Serialize message
    data, err := json.Marshal(message)
    if err != nil {
        mp.logger.WithError(err).Error("Failed to marshal message")
        mp.metrics.publishFailures.Inc()
        return fmt.Errorf("failed to marshal message: %w", err)
    }
    
    // Set message properties
    publishing := amqp091.Publishing{
        ContentType:   "application/json",
        Body:         data,
        Timestamp:    time.Now(),
        MessageId:    message.ID,
        Type:         message.Type,
        Headers:      message.Headers,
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
            "exchange":     config.Exchange,
            "routing_key":  config.RoutingKey,
            "message_id":   message.ID,
        }).Error("Failed to publish message")
        
        mp.metrics.publishFailures.Inc()
        return fmt.Errorf("failed to publish message: %w", err)
    }
    
    duration := time.Since(start)
    mp.metrics.messagesPublished.Inc()
    mp.metrics.publishDuration.Observe(duration.Seconds())
    
    mp.logger.WithFields(logrus.Fields{
        "exchange":      config.Exchange,
        "routing_key":   config.RoutingKey,
        "message_id":    message.ID,
        "message_type":  message.Type,
        "duration_ms":   duration.Milliseconds(),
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

## 📥 **Step 4: Implement Message Consumer**

### Create Message Consumer

Create `internal/messaging/consumer/consumer.go`:

```go
package consumer

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/shared/models"
)

type MessageConsumer struct {
    conn     *amqp091.Connection
    channel  *amqp091.Channel
    logger   *logrus.Logger
    metrics  *ConsumerMetrics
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

type ConsumerMetrics struct {
    messagesConsumed    prometheus.Counter
    consumeFailures     prometheus.Counter
    consumeDuration     prometheus.Histogram
    dlqMessages         prometheus.Counter
}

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
        mc.metrics.consumeFailures.Inc()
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
        mc.metrics.consumeFailures.Inc()
        return
    }
    
    // Acknowledge message
    delivery.Ack(false)
    
    duration := time.Since(start)
    mc.metrics.messagesConsumed.Inc()
    mc.metrics.consumeDuration.Observe(duration.Seconds())
    
    mc.logger.WithFields(logrus.Fields{
        "message_id":   message.ID,
        "message_type": message.Type,
        "duration_ms":  duration.Milliseconds(),
    }).Info("Message processed successfully")
}
```

## 💀 **Step 5: Implement Dead Letter Queue**

### Create Dead Letter Queue

Create `internal/messaging/dlq/dlq.go`:

```go
package dlq

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type DeadLetterQueue struct {
    channel *amqp091.Channel
    logger  *logrus.Logger
    metrics *DLQMetrics
}

type DLQMetrics struct {
    dlqMessages     prometheus.Counter
    dlqPublishFailures prometheus.Counter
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
        ContentType:   "application/json",
        Body:         data,
        Timestamp:    time.Now(),
        MessageId:    dlqMessage.ID,
        Type:         dlqMessage.Type,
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
        dlq.metrics.dlqPublishFailures.Inc()
        return fmt.Errorf("failed to publish to dead letter queue: %w", err)
    }
    
    dlq.metrics.dlqMessages.Inc()
    dlq.logger.WithFields(logrus.Fields{
        "original_message_id": originalMessage.ID,
        "error":              error.Error(),
    }).Info("Message sent to dead letter queue")
    
    return nil
}
```

## 🔄 **Step 6: Implement Retry Logic**

### Create Retry Handler

Create `internal/messaging/retry/retry.go`:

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

## 📊 **Step 7: Implement Monitoring**

### Create RabbitMQ Metrics

Create `internal/shared/metrics/rabbitmq_metrics.go`:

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

## 🧪 **Step 8: Write Comprehensive Tests**

### Create Publisher Tests

Create `tests/messaging/unit/publisher_test.go`:

```go
package unit

import (
    "context"
    "testing"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "microservice-lms-learning/internal/messaging/publisher"
)

type MockConnection struct {
    mock.Mock
}

func (m *MockConnection) Channel() (*amqp091.Channel, error) {
    args := m.Called()
    return args.Get(0).(*amqp091.Channel), args.Error(1)
}

type MockChannel struct {
    mock.Mock
}

func (m *MockChannel) PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error {
    args := m.Called(ctx, exchange, key, mandatory, immediate, msg)
    return args.Error(0)
}

func TestMessagePublisher_PublishMessage(t *testing.T) {
    // Setup
    mockConn := &MockConnection{}
    mockChannel := &MockChannel{}
    mockLogger := &MockLogger{}
    
    // Mock channel creation
    mockConn.On("Channel").Return(mockChannel, nil)
    
    // Create publisher
    publisher, err := publisher.NewMessagePublisher(mockConn, mockLogger)
    assert.NoError(t, err)
    
    t.Run("Successful Publish", func(t *testing.T) {
        // Mock successful publish
        mockChannel.On("PublishWithContext", 
            mock.Anything, // context
            "user.events", // exchange
            "user.created", // routing key
            true,          // mandatory
            false,         // immediate
            mock.Anything, // publishing
        ).Return(nil)
        
        // Create message
        message := &publisher.Message{
            ID:        "test-msg-1",
            Type:      "user.created",
            Source:    "test-service",
            Timestamp: time.Now(),
            Data: map[string]interface{}{
                "user_id": 1,
                "email":   "test@example.com",
            },
        }
        
        config := publisher.PublishConfig{
            Exchange:   "user.events",
            RoutingKey: "user.created",
            Mandatory:  true,
            Immediate:  false,
        }
        
        // Publish message
        err := publisher.PublishMessage(context.Background(), config, message)
        assert.NoError(t, err)
        
        // Verify mocks
        mockChannel.AssertExpectations(t)
    })
    
    t.Run("Publish Failure", func(t *testing.T) {
        // Mock failed publish
        mockChannel.On("PublishWithContext", 
            mock.Anything, // context
            "user.events", // exchange
            "user.created", // routing key
            true,          // mandatory
            false,         // immediate
            mock.Anything, // publishing
        ).Return(assert.AnError)
        
        // Create message
        message := &publisher.Message{
            ID:        "test-msg-2",
            Type:      "user.created",
            Source:    "test-service",
            Timestamp: time.Now(),
            Data: map[string]interface{}{
                "user_id": 1,
                "email":   "test@example.com",
            },
        }
        
        config := publisher.PublishConfig{
            Exchange:   "user.events",
            RoutingKey: "user.created",
            Mandatory:  true,
            Immediate:  false,
        }
        
        // Publish message
        err := publisher.PublishMessage(context.Background(), config, message)
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "failed to publish message")
        
        // Verify mocks
        mockChannel.AssertExpectations(t)
    })
}
```

### Create Consumer Tests

Create `tests/messaging/unit/consumer_test.go`:

```go
package unit

import (
    "context"
    "testing"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "microservice-lms-learning/internal/messaging/consumer"
)

func TestMessageConsumer_StartConsuming(t *testing.T) {
    // Setup
    mockConn := &MockConnection{}
    mockChannel := &MockChannel{}
    mockLogger := &MockLogger{}
    
    // Mock channel creation
    mockConn.On("Channel").Return(mockChannel, nil)
    
    // Mock exchange declaration
    mockChannel.On("ExchangeDeclare",
        "user.events", // exchange
        "topic",       // type
        true,          // durable
        false,         // auto-delete
        false,         // internal
        false,         // no-wait
        nil,           // arguments
    ).Return(nil)
    
    // Mock queue declaration
    mockChannel.On("QueueDeclare",
        "user.created.queue", // name
        true,                 // durable
        false,                // delete when unused
        false,                // exclusive
        false,                // no-wait
        nil,                  // arguments
    ).Return(amqp091.Queue{
        Name: "user.created.queue",
    }, nil)
    
    // Mock queue bind
    mockChannel.On("QueueBind",
        "user.created.queue", // queue name
        "user.created",       // routing key
        "user.events",        // exchange
        false,                // no-wait
        nil,                  // arguments
    ).Return(nil)
    
    // Mock QoS
    mockChannel.On("Qos", 1, 0, false).Return(nil)
    
    // Mock consume
    mockChannel.On("Consume",
        "user.created.queue", // queue
        "test-consumer",      // consumer
        false,                // auto-ack
        false,                // exclusive
        false,                // no-local
        false,                // no-wait
        nil,                  // args
    ).Return(make(<-chan amqp091.Delivery), nil)
    
    // Create consumer
    consumer, err := consumer.NewMessageConsumer(mockConn, mockLogger)
    assert.NoError(t, err)
    
    // Test handler
    handlerCalled := false
    handler := func(ctx context.Context, message *consumer.Message) error {
        handlerCalled = true
        return nil
    }
    
    config := consumer.ConsumerConfig{
        Exchange:   "user.events",
        Queue:      "user.created.queue",
        RoutingKey: "user.created",
        Consumer:   "test-consumer",
        AutoAck:    false,
    }
    
    // Start consuming
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    err = consumer.StartConsuming(ctx, config, handler)
    assert.NoError(t, err)
    
    // Verify mocks
    mockChannel.AssertExpectations(t)
}
```

## 🚀 **Step 9: Create Main Application**

### Create RabbitMQ Service

Create `cmd/rabbitmq/main.go`:

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/joho/godotenv"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/messaging/connection"
    "microservice-lms-learning/internal/messaging/consumer"
    "microservice-lms-learning/internal/messaging/publisher"
    "microservice-lms-learning/internal/shared/metrics"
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
    
    // Initialize metrics
    rabbitmqMetrics := metrics.NewRabbitMQMetrics()
    
    // Initialize connection manager
    connManager := connection.NewConnectionManager(connection.ConnectionConfig{
        URL:              getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
        MaxRetries:       3,
        RetryInterval:    2 * time.Second,
        Heartbeat:        60 * time.Second,
        ConnectionTimeout: 30 * time.Second,
    }, logger)
    
    // Connect to RabbitMQ
    if err := connManager.Connect(); err != nil {
        logger.Fatal("Failed to connect to RabbitMQ:", err)
    }
    
    // Initialize publisher
    publisher, err := publisher.NewMessagePublisher(connManager.GetChannel(), logger)
    if err != nil {
        logger.Fatal("Failed to create publisher:", err)
    }
    
    // Initialize consumer
    consumer, err := consumer.NewMessageConsumer(connManager.GetChannel(), logger)
    if err != nil {
        logger.Fatal("Failed to create consumer:", err)
    }
    
    // Setup message handlers
    setupMessageHandlers(consumer, logger)
    
    // Setup graceful shutdown
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)
    
    logger.Info("RabbitMQ service started successfully")
    
    // Wait for shutdown signal
    <-c
    logger.Info("Shutting down RabbitMQ service...")
    
    // Close connections
    if err := connManager.Close(); err != nil {
        logger.Error("Failed to close RabbitMQ connection:", err)
    }
    
    logger.Info("RabbitMQ service stopped")
}

func setupMessageHandlers(consumer *consumer.MessageConsumer, logger *logrus.Logger) {
    ctx := context.Background()
    
    // User events consumer
    userConfig := consumer.ConsumerConfig{
        Exchange:   "user.events",
        Queue:      "user.created.queue",
        RoutingKey: "user.created",
        Consumer:   "user-created-consumer",
        AutoAck:    false,
    }
    
    userHandler := func(ctx context.Context, message *consumer.Message) error {
        logger.WithFields(logrus.Fields{
            "message_id":   message.ID,
            "message_type": message.Type,
            "data":         message.Data,
        }).Info("Processing user created event")
        
        // Process user created event
        // Send welcome email, update cache, etc.
        
        return nil
    }
    
    go func() {
        if err := consumer.StartConsuming(ctx, userConfig, userHandler); err != nil {
            logger.Error("Failed to start user events consumer:", err)
        }
    }()
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
```

## 🧪 **Step 10: Run Tests and Start Service**

### Start RabbitMQ

```bash
# Start RabbitMQ with Docker
docker run -d --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  -e RABBITMQ_DEFAULT_USER=admin \
  -e RABBITMQ_DEFAULT_PASS=admin \
  rabbitmq:3-management
```

### Run Tests

```bash
# Run unit tests
go test ./tests/messaging/unit/... -v

# Run integration tests
go test ./tests/messaging/integration/... -v

# Run all tests with coverage
go test ./... -v -cover
```

### Start Service

```bash
# Start the RabbitMQ service
go run cmd/rabbitmq/main.go
```

### Test Message Publishing

```bash
# Test publishing user created event
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123"}'

# Check RabbitMQ management interface
# http://localhost:15672 (admin/admin)
```

## 🎯 **Exercise Completion Checklist**

- [ ] **Connection Manager implemented** with retry logic and monitoring
- [ ] **Message Publisher implemented** with comprehensive error handling
- [ ] **Message Consumer implemented** with retry logic and dead letter queues
- [ ] **Dead Letter Queue implemented** for failed message handling
- [ ] **Retry Logic implemented** with exponential backoff
- [ ] **Monitoring and Metrics implemented** for all components
- [ ] **Comprehensive tests written** for all messaging components
- [ ] **Main application created** with message handling
- [ ] **Service tested** and working correctly
- [ ] **Production-ready features** implemented (monitoring, error handling, retry logic)

## 🚀 **Next Steps**

After completing this exercise, you'll be ready for:
- **LESSON_19_RABBITMQ_2_PRODUCTION.md** - Advanced RabbitMQ patterns
- **EXERCISE_19_RABBITMQ_2_PRODUCTION.md** - Production RabbitMQ implementation
- **LESSON_20_EVENT_SOURCING_PATTERNS.md** - Event sourcing patterns
- **EXERCISE_20_EVENT_SOURCING_PATTERNS.md** - Event sourcing implementation

This exercise provides comprehensive RabbitMQ implementation with production-level features including connection management, message publishing/consuming, dead letter queues, retry logic, monitoring, and testing!
