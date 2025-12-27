# 📚 Lesson 19: RabbitMQ Production Patterns - Advanced Messaging

## 🎯 Learning Objectives

By the end of this lesson, you will:
- **Master production RabbitMQ patterns** for enterprise systems
- **Implement advanced message routing** with complex topologies
- **Build message persistence** and durability strategies
- **Create cluster management** and high availability
- **Implement message compression** and optimization
- **Build monitoring and alerting** for message queues
- **Design disaster recovery** and backup strategies
- **Implement message encryption** and security
- **Create performance tuning** strategies
- **Build production deployment** patterns

## 🏗️ Production Architecture Overview

### Enterprise RabbitMQ Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Production RabbitMQ Architecture              │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Load      │ │   RabbitMQ  │ │   Message   │
│   Balancer  │ │   Cluster   │ │   Storage   │
│   (HAProxy) │ │   (3 nodes) │ │   (Persistent) │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Monitoring│ │   Backup    │ │   Security  │
│   (Prometheus)│ │   (Automated)│ │   (TLS/Encryption)│
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

### Message Flow Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Production Message Flow                      │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Publisher │ │   Exchange  │ │   Queue     │
│   (Service) │ │   (Routing) │ │   (Storage) │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Consumer  │ │   Dead     │ │   Monitoring│
│   (Service) │ │   Letter   │ │   (Metrics) │
│             │ │   Queue    │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🔄 Advanced Message Routing

### Complex Exchange Topologies

```go
package messaging

import (
    "context"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type AdvancedRouter struct {
    channel *amqp091.Channel
    logger  *logrus.Logger
    metrics *MessagingMetrics
}

type RoutingConfig struct {
    ExchangeName    string
    ExchangeType    string
    RoutingKey      string
    Durable         bool
    AutoDelete      bool
    Internal        bool
    Arguments       amqp091.Table
}

type MessageRoute struct {
    Source      string            `json:"source"`
    Destination string            `json:"destination"`
    RoutingKey  string            `json:"routing_key"`
    Priority    int               `json:"priority"`
    TTL         time.Duration     `json:"ttl"`
    Headers     map[string]string `json:"headers"`
}

func NewAdvancedRouter(channel *amqp091.Channel, logger *logrus.Logger) *AdvancedRouter {
    return &AdvancedRouter{
        channel: channel,
        logger:  logger,
    }
}

func (ar *AdvancedRouter) SetupComplexTopology() error {
    // Create main exchange
    if err := ar.createExchange("lms.events", "topic", true, false, false, nil); err != nil {
        return fmt.Errorf("failed to create main exchange: %w", err)
    }
    
    // Create service-specific exchanges
    services := []string{"user", "auth", "course", "enrollment", "notification"}
    for _, service := range services {
        exchangeName := fmt.Sprintf("lms.%s.events", service)
        if err := ar.createExchange(exchangeName, "direct", true, false, false, nil); err != nil {
            return fmt.Errorf("failed to create %s exchange: %w", service, err)
        }
        
        // Bind to main exchange
        if err := ar.bindExchange(exchangeName, "lms.events", fmt.Sprintf("%s.*", service)); err != nil {
            return fmt.Errorf("failed to bind %s exchange: %w", service, err)
        }
    }
    
    // Create dead letter exchanges
    if err := ar.createDeadLetterExchanges(); err != nil {
        return fmt.Errorf("failed to create dead letter exchanges: %w", err)
    }
    
    // Create priority queues
    if err := ar.createPriorityQueues(); err != nil {
        return fmt.Errorf("failed to create priority queues: %w", err)
    }
    
    ar.logger.Info("Complex topology setup completed")
    return nil
}

func (ar *AdvancedRouter) createExchange(name, exchangeType string, durable, autoDelete, internal bool, arguments amqp091.Table) error {
    return ar.channel.ExchangeDeclare(
        name,
        exchangeType,
        durable,
        autoDelete,
        internal,
        false, // no-wait
        arguments,
    )
}

func (ar *AdvancedRouter) bindExchange(source, destination, routingKey string) error {
    return ar.channel.ExchangeBind(
        source,
        routingKey,
        destination,
        false, // no-wait
        nil,   // arguments
    )
}

func (ar *AdvancedRouter) createDeadLetterExchanges() error {
    // Create dead letter exchange for each service
    services := []string{"user", "auth", "course", "enrollment", "notification"}
    
    for _, service := range services {
        dlxName := fmt.Sprintf("lms.%s.dlx", service)
        if err := ar.createExchange(dlxName, "direct", true, false, false, nil); err != nil {
            return fmt.Errorf("failed to create DLX for %s: %w", service, err)
        }
        
        // Create dead letter queue
        dlqName := fmt.Sprintf("lms.%s.dlq", service)
        if err := ar.createDeadLetterQueue(dlqName, dlxName); err != nil {
            return fmt.Errorf("failed to create DLQ for %s: %w", service, err)
        }
    }
    
    return nil
}

func (ar *AdvancedRouter) createDeadLetterQueue(queueName, dlxName string) error {
    args := amqp091.Table{
        "x-message-ttl":           60000, // 1 minute TTL
        "x-max-retries":           3,
        "x-dead-letter-exchange":   dlxName,
        "x-dead-letter-routing-key": "failed",
    }
    
    _, err := ar.channel.QueueDeclare(
        queueName,
        true,  // durable
        false, // delete when unused
        false, // exclusive
        false, // no-wait
        args,
    )
    
    return err
}

func (ar *AdvancedRouter) createPriorityQueues() error {
    // Create high priority queue
    highPriorityArgs := amqp091.Table{
        "x-max-priority": 10,
        "x-message-ttl": 300000, // 5 minutes
    }
    
    _, err := ar.channel.QueueDeclare(
        "lms.high.priority",
        true,  // durable
        false, // delete when unused
        false, // exclusive
        false, // no-wait
        highPriorityArgs,
    )
    if err != nil {
        return fmt.Errorf("failed to create high priority queue: %w", err)
    }
    
    // Create normal priority queue
    normalPriorityArgs := amqp091.Table{
        "x-max-priority": 5,
        "x-message-ttl": 600000, // 10 minutes
    }
    
    _, err = ar.channel.QueueDeclare(
        "lms.normal.priority",
        true,  // durable
        false, // delete when unused
        false, // exclusive
        false, // no-wait
        normalPriorityArgs,
    )
    if err != nil {
        return fmt.Errorf("failed to create normal priority queue: %w", err)
    }
    
    // Bind priority queues to main exchange
    if err := ar.channel.QueueBind("lms.high.priority", "high.*", "lms.events", false, nil); err != nil {
        return fmt.Errorf("failed to bind high priority queue: %w", err)
    }
    
    if err := ar.channel.QueueBind("lms.normal.priority", "normal.*", "lms.events", false, nil); err != nil {
        return fmt.Errorf("failed to bind normal priority queue: %w", err)
    }
    
    return nil
}
```

## 🔒 Message Persistence and Durability

### Advanced Message Persistence

```go
package messaging

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type MessagePersistence struct {
    channel *amqp091.Channel
    logger  *logrus.Logger
    metrics *MessagingMetrics
}

type PersistentMessage struct {
    ID          string                 `json:"id"`
    Type        string                 `json:"type"`
    Source      string                 `json:"source"`
    Data        interface{}            `json:"data"`
    Timestamp   time.Time              `json:"timestamp"`
    Priority    int                    `json:"priority"`
    TTL         time.Duration          `json:"ttl"`
    Headers     map[string]interface{} `json:"headers"`
    RetryCount  int                    `json:"retry_count"`
    Persistence bool                   `json:"persistence"`
}

type PersistenceConfig struct {
    Durable         bool
    Persistent      bool
    Mandatory       bool
    Immediate       bool
    DeliveryMode    uint8
    Priority        uint8
    TTL             time.Duration
    RetryPolicy     RetryPolicy
}

type RetryPolicy struct {
    MaxRetries      int
    InitialDelay    time.Duration
    MaxDelay        time.Duration
    BackoffFactor   float64
    ExponentialBackoff bool
}

func NewMessagePersistence(channel *amqp091.Channel, logger *logrus.Logger) *MessagePersistence {
    return &MessagePersistence{
        channel: channel,
        logger:  logger,
    }
}

func (mp *MessagePersistence) PublishPersistentMessage(ctx context.Context, config PersistenceConfig, message *PersistentMessage) error {
    start := time.Now()
    
    // Serialize message
    data, err := json.Marshal(message)
    if err != nil {
        mp.logger.WithError(err).Error("Failed to marshal persistent message")
        mp.metrics.RecordPublishFailure("marshal_error")
        return fmt.Errorf("failed to marshal message: %w", err)
    }
    
    // Set message properties
    publishing := amqp091.Publishing{
        ContentType:     "application/json",
        Body:           data,
        Timestamp:      time.Now(),
        MessageId:      message.ID,
        Type:           message.Type,
        Priority:       message.Priority,
        DeliveryMode:   config.DeliveryMode,
        Headers:        message.Headers,
        Expiration:     fmt.Sprintf("%d", int64(message.TTL.Milliseconds())),
    }
    
    // Add retry information
    if message.RetryCount > 0 {
        publishing.Headers["x-retry-count"] = message.RetryCount
        publishing.Headers["x-retry-delay"] = mp.calculateRetryDelay(message.RetryCount, config.RetryPolicy)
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
            "message_id":   message.ID,
            "message_type": message.Type,
            "retry_count":  message.RetryCount,
        }).Error("Failed to publish persistent message")
        
        mp.metrics.RecordPublishFailure("publish_error")
        return fmt.Errorf("failed to publish persistent message: %w", err)
    }
    
    duration := time.Since(start)
    mp.metrics.RecordPublishSuccess()
    mp.metrics.RecordPublishDuration(duration.Seconds())
    
    mp.logger.WithFields(logrus.Fields{
        "message_id":   message.ID,
        "message_type": message.Type,
        "priority":     message.Priority,
        "ttl":          message.TTL,
        "retry_count":  message.RetryCount,
        "duration_ms":  duration.Milliseconds(),
    }).Info("Persistent message published successfully")
    
    return nil
}

func (mp *MessagePersistence) calculateRetryDelay(retryCount int, policy RetryPolicy) time.Duration {
    if !policy.ExponentialBackoff {
        return policy.InitialDelay
    }
    
    delay := time.Duration(float64(policy.InitialDelay) * 
        math.Pow(policy.BackoffFactor, float64(retryCount)))
    
    if delay > policy.MaxDelay {
        delay = policy.MaxDelay
    }
    
    return delay
}

func (mp *MessagePersistence) SetupPersistentQueues() error {
    // Create persistent queues for each service
    services := []string{"user", "auth", "course", "enrollment", "notification"}
    
    for _, service := range services {
        queueName := fmt.Sprintf("lms.%s.persistent", service)
        
        args := amqp091.Table{
            "x-message-ttl":           3600000, // 1 hour
            "x-max-length":           10000,    // Max 10k messages
            "x-overflow":             "reject-publish",
            "x-dead-letter-exchange": fmt.Sprintf("lms.%s.dlx", service),
            "x-dead-letter-routing-key": "failed",
        }
        
        _, err := mp.channel.QueueDeclare(
            queueName,
            true,  // durable
            false, // delete when unused
            false, // exclusive
            false, // no-wait
            args,
        )
        if err != nil {
            return fmt.Errorf("failed to create persistent queue for %s: %w", service, err)
        }
        
        // Bind to service exchange
        err = mp.channel.QueueBind(
            queueName,
            "persistent",
            fmt.Sprintf("lms.%s.events", service),
            false, // no-wait
            nil,   // arguments
        )
        if err != nil {
            return fmt.Errorf("failed to bind persistent queue for %s: %w", service, err)
        }
    }
    
    mp.logger.Info("Persistent queues setup completed")
    return nil
}
```

## 🏢 Cluster Management and High Availability

### RabbitMQ Cluster Management

```go
package messaging

import (
    "context"
    "fmt"
    "time"

    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type ClusterManager struct {
    nodes    []ClusterNode
    logger   *logrus.Logger
    metrics  *MessagingMetrics
    current  int
}

type ClusterNode struct {
    Name        string
    Host        string
    Port        int
    Username    string
    Password    string
    VHost       string
    Connection  *amqp091.Connection
    Channel     *amqp091.Channel
    IsHealthy   bool
    LastCheck   time.Time
}

type ClusterConfig struct {
    Nodes           []ClusterNode
    HealthCheckInterval time.Duration
    FailoverTimeout    time.Duration
    LoadBalancing      string
}

func NewClusterManager(config ClusterConfig, logger *logrus.Logger) *ClusterManager {
    return &ClusterManager{
        nodes:   config.Nodes,
        logger:  logger,
        current: 0,
    }
}

func (cm *ClusterManager) ConnectToCluster() error {
    for i, node := range cm.nodes {
        conn, err := amqp091.Dial(fmt.Sprintf("amqp://%s:%s@%s:%d%s",
            node.Username, node.Password, node.Host, node.Port, node.VHost))
        if err != nil {
            cm.logger.WithError(err).WithFields(logrus.Fields{
                "node": node.Name,
                "host": node.Host,
                "port": node.Port,
            }).Warn("Failed to connect to cluster node")
            continue
        }
        
        channel, err := conn.Channel()
        if err != nil {
            cm.logger.WithError(err).WithField("node", node.Name).Warn("Failed to open channel")
            conn.Close()
            continue
        }
        
        cm.nodes[i].Connection = conn
        cm.nodes[i].Channel = channel
        cm.nodes[i].IsHealthy = true
        cm.nodes[i].LastCheck = time.Now()
        
        cm.logger.WithFields(logrus.Fields{
            "node": node.Name,
            "host": node.Host,
            "port": node.Port,
        }).Info("Connected to cluster node")
    }
    
    // Start health monitoring
    go cm.monitorClusterHealth()
    
    return nil
}

func (cm *ClusterManager) monitorClusterHealth() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        for i, node := range cm.nodes {
            if node.Connection == nil {
                continue
            }
            
            // Check connection health
            if node.Connection.IsClosed() {
                cm.nodes[i].IsHealthy = false
                cm.logger.WithField("node", node.Name).Warn("Node connection is closed")
                continue
            }
            
            // Test channel health
            if err := node.Channel.Confirm(false); err != nil {
                cm.nodes[i].IsHealthy = false
                cm.logger.WithError(err).WithField("node", node.Name).Warn("Node channel is unhealthy")
                continue
            }
            
            cm.nodes[i].IsHealthy = true
            cm.nodes[i].LastCheck = time.Now()
        }
    }
}

func (cm *ClusterManager) GetHealthyNode() (*ClusterNode, error) {
    for i, node := range cm.nodes {
        if node.IsHealthy && node.Connection != nil && !node.Connection.IsClosed() {
            cm.current = i
            return &node, nil
        }
    }
    
    return nil, fmt.Errorf("no healthy nodes available")
}

func (cm *ClusterManager) PublishWithFailover(ctx context.Context, exchange, routingKey string, publishing amqp091.Publishing) error {
    maxRetries := len(cm.nodes)
    
    for attempt := 0; attempt < maxRetries; attempt++ {
        node, err := cm.GetHealthyNode()
        if err != nil {
            return fmt.Errorf("no healthy nodes available: %w", err)
        }
        
        err = node.Channel.PublishWithContext(
            ctx,
            exchange,
            routingKey,
            true,  // mandatory
            false, // immediate
            publishing,
        )
        
        if err == nil {
            cm.logger.WithFields(logrus.Fields{
                "node":        node.Name,
                "exchange":    exchange,
                "routing_key": routingKey,
            }).Debug("Message published successfully")
            return nil
        }
        
        cm.logger.WithError(err).WithFields(logrus.Fields{
            "node":    node.Name,
            "attempt": attempt + 1,
        }).Warn("Failed to publish message, trying next node")
        
        // Mark node as unhealthy
        for i, n := range cm.nodes {
            if n.Name == node.Name {
                cm.nodes[i].IsHealthy = false
                break
            }
        }
    }
    
    return fmt.Errorf("failed to publish message after trying all nodes")
}

func (cm *ClusterManager) GetClusterStatus() ClusterStatus {
    healthyNodes := 0
    totalNodes := len(cm.nodes)
    
    for _, node := range cm.nodes {
        if node.IsHealthy {
            healthyNodes++
        }
    }
    
    return ClusterStatus{
        TotalNodes:   totalNodes,
        HealthyNodes: healthyNodes,
        CurrentNode:  cm.current,
        Nodes:        cm.nodes,
    }
}

type ClusterStatus struct {
    TotalNodes   int           `json:"total_nodes"`
    HealthyNodes int           `json:"healthy_nodes"`
    CurrentNode  int           `json:"current_node"`
    Nodes        []ClusterNode `json:"nodes"`
}
```

## 📊 Advanced Monitoring and Alerting

### Production Monitoring System

```go
package messaging

import (
    "context"
    "fmt"
    "time"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/rabbitmq/amqp091-go"
    "github.com/sirupsen/logrus"
)

type ProductionMonitor struct {
    channel *amqp091.Channel
    logger  *logrus.Logger
    metrics *ProductionMetrics
    alerts  *AlertManager
}

type ProductionMetrics struct {
    messagesPublished     prometheus.Counter
    messagesConsumed     prometheus.Counter
    messagesFailed       prometheus.Counter
    messagesRetried      prometheus.Counter
    publishDuration      prometheus.Histogram
    consumeDuration      prometheus.Histogram
    queueDepth           prometheus.Gauge
    connectionStatus     prometheus.Gauge
    clusterHealth        prometheus.Gauge
    memoryUsage          prometheus.Gauge
    diskUsage            prometheus.Gauge
    cpuUsage             prometheus.Gauge
}

type AlertManager struct {
    thresholds AlertThresholds
    logger     *logrus.Logger
}

type AlertThresholds struct {
    MaxQueueDepth        int
    MaxMemoryUsage       float64
    MaxDiskUsage         float64
    MaxCPUUsage          float64
    MinHealthyNodes      int
    MaxPublishLatency    time.Duration
    MaxConsumeLatency    time.Duration
}

func NewProductionMonitor(channel *amqp091.Channel, logger *logrus.Logger) *ProductionMonitor {
    return &ProductionMonitor{
        channel: channel,
        logger:  logger,
        metrics: NewProductionMetrics(),
        alerts:  NewAlertManager(logger),
    }
}

func (pm *ProductionMonitor) StartMonitoring() {
    // Start queue monitoring
    go pm.monitorQueues()
    
    // Start cluster monitoring
    go pm.monitorCluster()
    
    // Start resource monitoring
    go pm.monitorResources()
    
    // Start alert processing
    go pm.processAlerts()
    
    pm.logger.Info("Production monitoring started")
}

func (pm *ProductionMonitor) monitorQueues() {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        // Get queue information
        queues := []string{
            "lms.user.events",
            "lms.auth.events",
            "lms.course.events",
            "lms.enrollment.events",
            "lms.notification.events",
        }
        
        for _, queueName := range queues {
            queue, err := pm.channel.QueueInspect(queueName)
            if err != nil {
                pm.logger.WithError(err).WithField("queue", queueName).Warn("Failed to inspect queue")
                continue
            }
            
            // Update metrics
            pm.metrics.queueDepth.WithLabelValues(queueName).Set(float64(queue.Messages))
            
            // Check for alerts
            if queue.Messages > pm.alerts.thresholds.MaxQueueDepth {
                pm.alerts.triggerQueueDepthAlert(queueName, queue.Messages)
            }
        }
    }
}

func (pm *ProductionMonitor) monitorCluster() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        // Check cluster health
        // Implementation would check cluster status
        pm.metrics.clusterHealth.Set(1) // 1 = healthy, 0 = unhealthy
    }
}

func (pm *ProductionMonitor) monitorResources() {
    ticker := time.NewTicker(60 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        // Monitor memory usage
        memoryUsage := pm.getMemoryUsage()
        pm.metrics.memoryUsage.Set(memoryUsage)
        
        if memoryUsage > pm.alerts.thresholds.MaxMemoryUsage {
            pm.alerts.triggerMemoryAlert(memoryUsage)
        }
        
        // Monitor disk usage
        diskUsage := pm.getDiskUsage()
        pm.metrics.diskUsage.Set(diskUsage)
        
        if diskUsage > pm.alerts.thresholds.MaxDiskUsage {
            pm.alerts.triggerDiskAlert(diskUsage)
        }
        
        // Monitor CPU usage
        cpuUsage := pm.getCPUUsage()
        pm.metrics.cpuUsage.Set(cpuUsage)
        
        if cpuUsage > pm.alerts.thresholds.MaxCPUUsage {
            pm.alerts.triggerCPUAlert(cpuUsage)
        }
    }
}

func (pm *ProductionMonitor) processAlerts() {
    // Implementation would process and send alerts
    // Email, Slack, PagerDuty, etc.
}

func (pm *ProductionMonitor) getMemoryUsage() float64 {
    // Implementation would get actual memory usage
    return 0.0
}

func (pm *ProductionMonitor) getDiskUsage() float64 {
    // Implementation would get actual disk usage
    return 0.0
}

func (pm *ProductionMonitor) getCPUUsage() float64 {
    // Implementation would get actual CPU usage
    return 0.0
}

func NewAlertManager(logger *logrus.Logger) *AlertManager {
    return &AlertManager{
        thresholds: AlertThresholds{
            MaxQueueDepth:     1000,
            MaxMemoryUsage:    0.8,
            MaxDiskUsage:      0.9,
            MaxCPUUsage:       0.8,
            MinHealthyNodes:   2,
            MaxPublishLatency: 100 * time.Millisecond,
            MaxConsumeLatency: 200 * time.Millisecond,
        },
        logger: logger,
    }
}

func (am *AlertManager) triggerQueueDepthAlert(queueName string, depth int) {
    am.logger.WithFields(logrus.Fields{
        "queue": queueName,
        "depth": depth,
        "threshold": am.thresholds.MaxQueueDepth,
    }).Error("Queue depth alert triggered")
    
    // Send alert to monitoring system
}

func (am *AlertManager) triggerMemoryAlert(usage float64) {
    am.logger.WithFields(logrus.Fields{
        "usage":     usage,
        "threshold": am.thresholds.MaxMemoryUsage,
    }).Error("Memory usage alert triggered")
}

func (am *AlertManager) triggerDiskAlert(usage float64) {
    am.logger.WithFields(logrus.Fields{
        "usage":     usage,
        "threshold": am.thresholds.MaxDiskUsage,
    }).Error("Disk usage alert triggered")
}

func (am *AlertManager) triggerCPUAlert(usage float64) {
    am.logger.WithFields(logrus.Fields{
        "usage":     usage,
        "threshold": am.thresholds.MaxCPUUsage,
    }).Error("CPU usage alert triggered")
}
```

## 🔐 Message Encryption and Security

### Production Security Implementation

```go
package messaging

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "crypto/rsa"
    "crypto/sha256"
    "crypto/x509"
    "encoding/base64"
    "encoding/pem"
    "fmt"
    "io"
)

type MessageEncryption struct {
    privateKey *rsa.PrivateKey
    publicKey  *rsa.PublicKey
    aesKey     []byte
}

type EncryptedMessage struct {
    EncryptedData string `json:"encrypted_data"`
    EncryptedKey  string `json:"encrypted_key"`
    IV            string `json:"iv"`
    Signature     string `json:"signature"`
}

func NewMessageEncryption(privateKeyPEM, publicKeyPEM string) (*MessageEncryption, error) {
    // Parse private key
    privateKey, err := parsePrivateKey(privateKeyPEM)
    if err != nil {
        return nil, fmt.Errorf("failed to parse private key: %w", err)
    }
    
    // Parse public key
    publicKey, err := parsePublicKey(publicKeyPEM)
    if err != nil {
        return nil, fmt.Errorf("failed to parse public key: %w", err)
    }
    
    // Generate AES key
    aesKey := make([]byte, 32)
    if _, err := rand.Read(aesKey); err != nil {
        return nil, fmt.Errorf("failed to generate AES key: %w", err)
    }
    
    return &MessageEncryption{
        privateKey: privateKey,
        publicKey:  publicKey,
        aesKey:     aesKey,
    }, nil
}

func (me *MessageEncryption) EncryptMessage(message []byte) (*EncryptedMessage, error) {
    // Encrypt message with AES
    encryptedData, iv, err := me.encryptAES(message)
    if err != nil {
        return nil, fmt.Errorf("failed to encrypt message: %w", err)
    }
    
    // Encrypt AES key with RSA
    encryptedKey, err := me.encryptRSA(me.aesKey)
    if err != nil {
        return nil, fmt.Errorf("failed to encrypt AES key: %w", err)
    }
    
    // Create signature
    signature, err := me.createSignature(message)
    if err != nil {
        return nil, fmt.Errorf("failed to create signature: %w", err)
    }
    
    return &EncryptedMessage{
        EncryptedData: base64.StdEncoding.EncodeToString(encryptedData),
        EncryptedKey:  base64.StdEncoding.EncodeToString(encryptedKey),
        IV:            base64.StdEncoding.EncodeToString(iv),
        Signature:     base64.StdEncoding.EncodeToString(signature),
    }, nil
}

func (me *MessageEncryption) DecryptMessage(encryptedMessage *EncryptedMessage) ([]byte, error) {
    // Decode base64
    encryptedData, err := base64.StdEncoding.DecodeString(encryptedMessage.EncryptedData)
    if err != nil {
        return nil, fmt.Errorf("failed to decode encrypted data: %w", err)
    }
    
    encryptedKey, err := base64.StdEncoding.DecodeString(encryptedMessage.EncryptedKey)
    if err != nil {
        return nil, fmt.Errorf("failed to decode encrypted key: %w", err)
    }
    
    iv, err := base64.StdEncoding.DecodeString(encryptedMessage.IV)
    if err != nil {
        return nil, fmt.Errorf("failed to decode IV: %w", err)
    }
    
    // Decrypt AES key
    aesKey, err := me.decryptRSA(encryptedKey)
    if err != nil {
        return nil, fmt.Errorf("failed to decrypt AES key: %w", err)
    }
    
    // Decrypt message
    message, err := me.decryptAES(encryptedData, aesKey, iv)
    if err != nil {
        return nil, fmt.Errorf("failed to decrypt message: %w", err)
    }
    
    // Verify signature
    if err := me.verifySignature(message, encryptedMessage.Signature); err != nil {
        return nil, fmt.Errorf("failed to verify signature: %w", err)
    }
    
    return message, nil
}

func (me *MessageEncryption) encryptAES(data []byte) ([]byte, []byte, error) {
    block, err := aes.NewCipher(me.aesKey)
    if err != nil {
        return nil, nil, err
    }
    
    iv := make([]byte, aes.BlockSize)
    if _, err := rand.Read(iv); err != nil {
        return nil, nil, err
    }
    
    stream := cipher.NewCTR(block, iv)
    encrypted := make([]byte, len(data))
    stream.XORKeyStream(encrypted, data)
    
    return encrypted, iv, nil
}

func (me *MessageEncryption) decryptAES(data, key, iv []byte) ([]byte, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return nil, err
    }
    
    stream := cipher.NewCTR(block, iv)
    decrypted := make([]byte, len(data))
    stream.XORKeyStream(decrypted, data)
    
    return decrypted, nil
}

func (me *MessageEncryption) encryptRSA(data []byte) ([]byte, error) {
    return rsa.EncryptOAEP(sha256.New(), rand.Reader, me.publicKey, data, nil)
}

func (me *MessageEncryption) decryptRSA(data []byte) ([]byte, error) {
    return rsa.DecryptOAEP(sha256.New(), rand.Reader, me.privateKey, data, nil)
}

func (me *MessageEncryption) createSignature(data []byte) ([]byte, error) {
    hash := sha256.Sum256(data)
    return rsa.SignPKCS1v15(rand.Reader, me.privateKey, crypto.SHA256, hash[:])
}

func (me *MessageEncryption) verifySignature(data []byte, signature []byte) error {
    hash := sha256.Sum256(data)
    return rsa.VerifyPKCS1v15(me.publicKey, crypto.SHA256, hash[:], signature)
}
```

## 🚀 Production Configuration

### Production Environment Setup

```bash
# Production RabbitMQ Configuration
RABBITMQ_CLUSTER_NODES=rabbit1,rabbit2,rabbit3
RABBITMQ_CLUSTER_DISC=true
RABBITMQ_ERLANG_COOKIE=your-secret-cookie
RABBITMQ_DEFAULT_USER=admin
RABBITMQ_DEFAULT_PASS=secure-password
RABBITMQ_DEFAULT_VHOST=/

# Security Configuration
RABBITMQ_SSL_ENABLED=true
RABBITMQ_SSL_CERTFILE=/etc/ssl/certs/rabbitmq.crt
RABBITMQ_SSL_KEYFILE=/etc/ssl/private/rabbitmq.key
RABBITMQ_SSL_CACERTFILE=/etc/ssl/certs/ca.crt

# Performance Configuration
RABBITMQ_DISK_FREE_LIMIT=2GB
RABBITMQ_VM_MEMORY_HIGH_WATERMARK=0.6
RABBITMQ_CHANNEL_MAX=2000
RABBITMQ_FRAME_MAX=131072

# Monitoring Configuration
RABBITMQ_MANAGEMENT_ENABLED=true
RABBITMQ_MANAGEMENT_PORT=15672
RABBITMQ_PROMETHEUS_ENABLED=true
RABBITMQ_PROMETHEUS_PORT=15692
```

This lesson provides comprehensive production RabbitMQ patterns with enterprise-level features including advanced routing, persistence, clustering, monitoring, security, and performance optimization!
