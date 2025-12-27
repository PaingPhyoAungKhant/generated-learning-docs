# Message Broker: Deployment Guide

## Table of Contents
- [Local Development Setup](#local-development-setup)
- [Docker Compose Configurations](#docker-compose-configurations)
- [Production Deployment](#production-deployment)
- [Monitoring and Observability](#monitoring-and-observability)
- [Troubleshooting Guide](#troubleshooting-guide)
- [CI/CD Integration](#cicd-integration)
- [Security Best Practices](#security-best-practices)

---

## Local Development Setup

### Redis Local Setup

#### Option 1: Docker (Recommended)

```bash
# Run Redis container
docker run -d \
  --name redis \
  -p 6379:6379 \
  redis:7-alpine

# Or use Docker Compose (see below)
```

#### Option 2: Homebrew (macOS)

```bash
brew install redis
brew services start redis
```

#### Option 3: Direct Installation

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install redis-server

# Start Redis
sudo systemctl start redis-server
```

#### Verify Installation

```bash
# Test connection
redis-cli ping
# Should return: PONG

# Connect to Redis
redis-cli

# Test commands
> SET test "hello"
> GET test
"hello"
```

### RabbitMQ Local Setup

#### Option 1: Docker (Recommended)

```bash
# Run RabbitMQ container
docker run -d \
  --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  -e RABBITMQ_DEFAULT_USER=admin \
  -e RABBITMQ_DEFAULT_PASS=admin \
  rabbitmq:3-management

# Management UI: http://localhost:15672
```

#### Option 2: Homebrew (macOS)

```bash
brew install rabbitmq
brew services start rabbitmq
```

#### Option 3: Direct Installation

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install rabbitmq-server

# Start RabbitMQ
sudo systemctl start rabbitmq-server
```

#### Verify Installation

```bash
# Check status
sudo rabbitmqctl status

# Enable management plugin
sudo rabbitmq-plugins enable rabbitmq_management
```

---

## Docker Compose Configurations

### Redis Setup

```yaml
# docker-compose.yml
version: '3.8'

services:
  redis:
    image: redis:7-alpine
    container_name: expense-tracker-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    command: redis-server --appendonly yes
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 3
    networks:
      - expense-tracker-network

volumes:
  redis_data:

networks:
  expense-tracker-network:
    driver: bridge
```

### RabbitMQ Setup

```yaml
# docker-compose.yml
version: '3.8'

services:
  rabbitmq:
    image: rabbitmq:3-management
    container_name: expense-tracker-rabbitmq
    ports:
      - "5672:5672"   # AMQP port
      - "15672:15672" # Management UI
    environment:
      RABBITMQ_DEFAULT_USER: admin
      RABBITMQ_DEFAULT_PASS: admin
      RABBITMQ_DEFAULT_VHOST: /
    volumes:
      - rabbitmq_data:/var/lib/rabbitmq
    healthcheck:
      test: rabbitmq-diagnostics -q ping
      interval: 30s
      timeout: 10s
      retries: 5
    networks:
      - expense-tracker-network

volumes:
  rabbitmq_data:

networks:
  expense-tracker-network:
    driver: bridge
```

### Combined Setup (Redis + RabbitMQ)

```yaml
# docker-compose.yml
version: '3.8'

services:
  redis:
    image: redis:7-alpine
    container_name: expense-tracker-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    command: redis-server --appendonly yes
    networks:
      - expense-tracker-network

  rabbitmq:
    image: rabbitmq:3-management
    container_name: expense-tracker-rabbitmq
    ports:
      - "5672:5672"
      - "15672:15672"
    environment:
      RABBITMQ_DEFAULT_USER: admin
      RABBITMQ_DEFAULT_PASS: admin
    volumes:
      - rabbitmq_data:/var/lib/rabbitmq
    networks:
      - expense-tracker-network

  # Your application
  backend:
    build: ./backend
    depends_on:
      - redis
      - rabbitmq
    environment:
      REDIS_URL: redis://redis:6379
      RABBITMQ_URL: amqp://admin:admin@rabbitmq:5672/
    networks:
      - expense-tracker-network

volumes:
  redis_data:
  rabbitmq_data:

networks:
  expense-tracker-network:
    driver: bridge
```

### Usage

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f redis
docker-compose logs -f rabbitmq

# Stop services
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

---

## Production Deployment

### Redis Production Deployment

#### Option 1: Managed Service (Recommended)

**AWS ElastiCache:**
```bash
# Create Redis cluster
aws elasticache create-cache-cluster \
  --cache-cluster-id expense-tracker-redis \
  --engine redis \
  --cache-node-type cache.t3.micro \
  --num-cache-nodes 1
```

**Google Cloud Memorystore:**
```bash
# Create Redis instance
gcloud redis instances create expense-tracker-redis \
  --size=1 \
  --region=us-central1
```

**Azure Cache for Redis:**
```bash
# Create Redis cache
az redis create \
  --name expense-tracker-redis \
  --resource-group myResourceGroup \
  --location eastus \
  --sku Basic \
  --vm-size c0
```

#### Option 2: Self-Hosted

**Kubernetes Deployment:**

```yaml
# redis-deployment.yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: redis
spec:
  serviceName: redis
  replicas: 1
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      containers:
      - name: redis
        image: redis:7-alpine
        ports:
        - containerPort: 6379
        volumeMounts:
        - name: redis-data
          mountPath: /data
        command:
        - redis-server
        - --appendonly
        - "yes"
  volumeClaimTemplates:
  - metadata:
      name: redis-data
    spec:
      accessModes: [ "ReadWriteOnce" ]
      resources:
        requests:
          storage: 10Gi
```

**Docker Swarm:**

```yaml
# docker-stack.yml
version: '3.8'

services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    command: redis-server --appendonly yes
    deploy:
      replicas: 1
      resources:
        limits:
          cpus: '0.5'
          memory: 512M
        reservations:
          cpus: '0.25'
          memory: 256M

volumes:
  redis_data:
```

### RabbitMQ Production Deployment

#### Option 1: Managed Service

**CloudAMQP:**
- Managed RabbitMQ service
- Automatic backups
- Monitoring included

**AWS MQ:**
```bash
# Create RabbitMQ broker
aws mq create-broker \
  --broker-name expense-tracker-rabbitmq \
  --engine-type RABBITMQ \
  --engine-version 3.11.20 \
  --host-instance-type mq.t3.micro \
  --deployment-mode SINGLE_INSTANCE
```

#### Option 2: Self-Hosted

**Kubernetes Deployment:**

```yaml
# rabbitmq-deployment.yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: rabbitmq
spec:
  serviceName: rabbitmq
  replicas: 1
  selector:
    matchLabels:
      app: rabbitmq
  template:
    metadata:
      labels:
        app: rabbitmq
    spec:
      containers:
      - name: rabbitmq
        image: rabbitmq:3-management
        ports:
        - containerPort: 5672
        - containerPort: 15672
        env:
        - name: RABBITMQ_DEFAULT_USER
          value: admin
        - name: RABBITMQ_DEFAULT_PASS
          valueFrom:
            secretKeyRef:
              name: rabbitmq-secret
              key: password
        volumeMounts:
        - name: rabbitmq-data
          mountPath: /var/lib/rabbitmq
  volumeClaimTemplates:
  - metadata:
      name: rabbitmq-data
    spec:
      accessModes: [ "ReadWriteOnce" ]
      resources:
        requests:
          storage: 20Gi
```

### Environment Configuration

```go
// config/message_broker.go
package config

import (
    "os"
    "github.com/redis/go-redis/v9"
    amqp "github.com/rabbitmq/amqp091-go"
)

type MessageBrokerConfig struct {
    Type     string // "redis" or "rabbitmq"
    RedisURL string
    RabbitMQURL string
}

func LoadMessageBrokerConfig() *MessageBrokerConfig {
    return &MessageBrokerConfig{
        Type:       getEnv("MESSAGE_BROKER_TYPE", "redis"),
        RedisURL:   getEnv("REDIS_URL", "redis://localhost:6379"),
        RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://admin:admin@localhost:5672/"),
    }
}

func NewRedisClient(config *MessageBrokerConfig) (*redis.Client, error) {
    opt, err := redis.ParseURL(config.RedisURL)
    if err != nil {
        return nil, err
    }
    return redis.NewClient(opt), nil
}

func NewRabbitMQConnection(config *MessageBrokerConfig) (*amqp.Connection, error) {
    return amqp.Dial(config.RabbitMQURL)
}
```

### Production Environment Variables

```env
# .env.production
MESSAGE_BROKER_TYPE=redis
REDIS_URL=redis://redis-prod:6379
REDIS_PASSWORD=secure-password-here
REDIS_DB=0

# Or for RabbitMQ
MESSAGE_BROKER_TYPE=rabbitmq
RABBITMQ_URL=amqp://admin:secure-password@rabbitmq-prod:5672/
RABBITMQ_EXCHANGE=expense-tracker-events
```

---

## Monitoring and Observability

### Redis Monitoring

#### Redis CLI Monitoring

```bash
# Monitor commands in real-time
redis-cli MONITOR

# Get info
redis-cli INFO

# Get memory info
redis-cli INFO memory

# Get stats
redis-cli INFO stats
```

#### Prometheus Metrics

```go
// Add Prometheus exporter
import "github.com/oliver006/redis_exporter"

// Expose metrics on :9121
// Metrics available at http://localhost:9121/metrics
```

#### Key Metrics to Monitor

- **Memory Usage**: `used_memory`, `used_memory_peak`
- **Connections**: `connected_clients`
- **Commands**: `total_commands_processed`
- **Keyspace**: `keyspace_hits`, `keyspace_misses`
- **Streams**: `xlen`, `xinfo`

### RabbitMQ Monitoring

#### Management UI

Access at `http://localhost:15672`

**Key Metrics:**
- Message rates (publish, deliver, ack)
- Queue depth
- Consumer count
- Connection count
- Memory usage
- Disk usage

#### Prometheus Metrics

```bash
# Enable Prometheus plugin
rabbitmq-plugins enable rabbitmq_prometheus

# Metrics available at http://localhost:15692/metrics
```

#### Key Metrics to Monitor

- **Message Rates**: `rabbitmq_message_published_total`
- **Queue Depth**: `rabbitmq_queue_messages`
- **Consumer Count**: `rabbitmq_queue_consumers`
- **Connection Count**: `rabbitmq_connections`
- **Memory**: `rabbitmq_node_mem_used`

### Application-Level Monitoring

```go
// shared/events/monitoring.go
package events

import (
    "context"
    "time"
    "github.com/prometheus/client_golang/prometheus"
)

var (
    eventsPublished = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "events_published_total",
            Help: "Total number of events published",
        },
        []string{"event_type"},
    )
    
    eventsProcessed = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "events_processed_total",
            Help: "Total number of events processed",
        },
        []string{"event_type", "status"},
    )
    
    eventProcessingDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "event_processing_duration_seconds",
            Help: "Time spent processing events",
        },
        []string{"event_type"},
    )
)

func init() {
    prometheus.MustRegister(eventsPublished)
    prometheus.MustRegister(eventsProcessed)
    prometheus.MustRegister(eventProcessingDuration)
}

func MonitoringMiddleware() Middleware {
    return func(next EventHandler) EventHandler {
        return func(ctx context.Context, event Event) error {
            eventType := event.Type()
            start := time.Now()
            
            err := next(ctx, event)
            
            duration := time.Since(start).Seconds()
            eventProcessingDuration.WithLabelValues(eventType).Observe(duration)
            
            status := "success"
            if err != nil {
                status = "error"
            }
            eventsProcessed.WithLabelValues(eventType, status).Inc()
            
            return err
        }
    }
}
```

---

## Troubleshooting Guide

### Redis Issues

#### Connection Refused

```bash
# Check if Redis is running
redis-cli ping

# Check Redis logs
docker logs redis
# or
journalctl -u redis-server
```

**Solution:**
- Ensure Redis is running
- Check firewall rules
- Verify connection string

#### Out of Memory

```bash
# Check memory usage
redis-cli INFO memory

# Check max memory setting
redis-cli CONFIG GET maxmemory
```

**Solution:**
- Increase `maxmemory` setting
- Enable eviction policy: `CONFIG SET maxmemory-policy allkeys-lru`
- Use Redis Streams with trimming

#### Slow Performance

```bash
# Check slow log
redis-cli SLOWLOG GET 10

# Monitor commands
redis-cli MONITOR
```

**Solution:**
- Optimize commands
- Use pipelining
- Check network latency
- Monitor CPU usage

### RabbitMQ Issues

#### Connection Refused

```bash
# Check if RabbitMQ is running
sudo rabbitmqctl status

# Check logs
docker logs rabbitmq
# or
journalctl -u rabbitmq-server
```

**Solution:**
- Ensure RabbitMQ is running
- Check firewall rules
- Verify connection credentials

#### Queue Growing

```bash
# Check queue depth
rabbitmqctl list_queues name messages

# Check consumer count
rabbitmqctl list_consumers
```

**Solution:**
- Add more consumers
- Check consumer health
- Investigate slow handlers
- Scale horizontally

#### Memory Issues

```bash
# Check memory usage
rabbitmqctl status

# Check memory alarm
rabbitmqctl list_vhosts
```

**Solution:**
- Increase memory limit
- Enable disk alarms
- Add more nodes (cluster)
- Optimize message size

### Common Application Issues

#### Messages Not Delivered

**Check:**
1. Producer is publishing correctly
2. Consumer is subscribed
3. Routing keys match
4. Queue bindings are correct
5. Consumer is running

**Debug:**
```go
// Add logging
log.Printf("Publishing event: %s", event.Type())
log.Printf("Subscribed to: %s", eventType)
log.Printf("Queue depth: %d", queueDepth)
```

#### Duplicate Messages

**Cause:**
- Network retries
- Consumer crashes before ack
- Acknowledgment failures

**Solution:**
- Implement idempotent handlers
- Use message IDs for deduplication
- Check acknowledgment logic

#### Messages Stuck

**Check:**
1. Consumer is processing
2. No errors in handler
3. Messages are being acked
4. Prefetch count not exceeded

**Solution:**
```go
// Check pending messages
pending, _ := client.XPendingExt(ctx, &redis.XPendingExtArgs{
    Stream: streamName,
    Group:  groupName,
}).Result()

// Process pending messages
for _, p := range pending {
    // Retry processing
}
```

---

## CI/CD Integration

### GitHub Actions

```yaml
# .github/workflows/test.yml
name: Test

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    
    services:
      redis:
        image: redis:7-alpine
        ports:
          - 6379:6379
        options: >-
          --health-cmd "redis-cli ping"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
      
      rabbitmq:
        image: rabbitmq:3-management
        ports:
          - 5672:5672
          - 15672:15672
        env:
          RABBITMQ_DEFAULT_USER: admin
          RABBITMQ_DEFAULT_PASS: admin
        options: >-
          --health-cmd "rabbitmq-diagnostics -q ping"
          --health-interval 30s
          --health-timeout 10s
          --health-retries 5
    
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Run tests
        env:
          REDIS_URL: redis://localhost:6379
          RABBITMQ_URL: amqp://admin:admin@localhost:5672/
        run: go test ./...
```

### GitLab CI

```yaml
# .gitlab-ci.yml
test:
  image: golang:1.21
  services:
    - name: redis:7-alpine
      alias: redis
    - name: rabbitmq:3-management
      alias: rabbitmq
  variables:
    REDIS_URL: redis://redis:6379
    RABBITMQ_URL: amqp://admin:admin@rabbitmq:5672/
  script:
    - go test ./...
```

### Docker Compose for CI

```yaml
# docker-compose.test.yml
version: '3.8'

services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
  
  rabbitmq:
    image: rabbitmq:3-management
    ports:
      - "5672:5672"
    environment:
      RABBITMQ_DEFAULT_USER: admin
      RABBITMQ_DEFAULT_PASS: admin
  
  test:
    build: .
    command: go test ./...
    depends_on:
      - redis
      - rabbitmq
    environment:
      REDIS_URL: redis://redis:6379
      RABBITMQ_URL: amqp://admin:admin@rabbitmq:5672/
```

---

## Security Best Practices

### Redis Security

#### 1. Authentication

```bash
# Set password
redis-cli CONFIG SET requirepass "secure-password"

# Or in redis.conf
requirepass secure-password
```

#### 2. Network Security

```bash
# Bind to specific interface
bind 127.0.0.1

# Or use firewall
ufw allow from 10.0.0.0/8 to any port 6379
```

#### 3. TLS/SSL

```bash
# Enable TLS
redis-server --tls-port 6380 --tls-cert-file cert.pem --tls-key-file key.pem
```

### RabbitMQ Security

#### 1. User Management

```bash
# Create user
rabbitmqctl add_user admin secure-password

# Set permissions
rabbitmqctl set_permissions -p / admin ".*" ".*" ".*"

# Delete default guest user
rabbitmqctl delete_user guest
```

#### 2. Network Security

```bash
# Bind to specific interface
listeners.tcp.local = 127.0.0.1:5672
```

#### 3. TLS/SSL

```yaml
# Enable TLS in rabbitmq.conf
listeners.ssl.default = 5671
ssl_options.cacertfile = /path/to/ca_certificate.pem
ssl_options.certfile = /path/to/server_certificate.pem
ssl_options.keyfile = /path/to/server_key.pem
```

### Application Security

#### 1. Environment Variables

```go
// Never hardcode credentials
password := os.Getenv("REDIS_PASSWORD")
if password == "" {
    log.Fatal("REDIS_PASSWORD not set")
}
```

#### 2. Connection String Validation

```go
func validateRedisURL(url string) error {
    if !strings.HasPrefix(url, "redis://") && !strings.HasPrefix(url, "rediss://") {
        return errors.New("invalid Redis URL")
    }
    // Additional validation
    return nil
}
```

#### 3. Secret Management

Use secret management tools:
- AWS Secrets Manager
- HashiCorp Vault
- Kubernetes Secrets
- Docker Secrets

---

## Summary

### Local Development

1. ✅ Use Docker Compose for easy setup
2. ✅ Use management UIs for monitoring
3. ✅ Keep configuration simple
4. ✅ Use environment variables

### Production Deployment

1. ✅ Use managed services when possible
2. ✅ Implement monitoring and alerting
3. ✅ Set up backups
4. ✅ Configure security properly
5. ✅ Plan for scaling

### Monitoring

1. ✅ Monitor queue depth
2. ✅ Track message rates
3. ✅ Monitor consumer lag
4. ✅ Set up alerts
5. ✅ Use Prometheus + Grafana

### Troubleshooting

1. ✅ Check logs first
2. ✅ Verify connections
3. ✅ Monitor metrics
4. ✅ Test in isolation
5. ✅ Use management UIs

---

## Next Steps

- **[In-Process Event Bus](./01-in-process-event-bus-introduction.md)** - Start simple
- **[Redis Implementation](./06-message-broker-redis.md)** - Simple message broker
- **[RabbitMQ Implementation](./07-message-broker-rabbitmq.md)** - Enterprise-grade
- **[Pros and Cons](./08-message-broker-pros-cons.md)** - Make informed decisions

