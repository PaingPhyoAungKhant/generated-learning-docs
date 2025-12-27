# Advanced Microservices Architecture with Kubernetes

This document explains the advanced microservices architecture using **database per service**, **event-driven communication**, and **Kubernetes orchestration** with **k9s** management.

## 🏗️ Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                    Client Applications                          │
│              (Web, Mobile, Desktop)                            │
└─────────────────────┬───────────────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────────┐
│                    API Gateway                                  │
│              (Kubernetes Service)                              │
│  • Request Routing                                             │
│  • Load Balancing                                              │
│  • Service Discovery                                           │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Auth      │ │    User     │ │   Course    │
│  Service    │ │  Service    │ │  Service    │
│ (K8s Pod)   │ │ (K8s Pod)   │ │ (K8s Pod)   │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│Enrollment   │ │  Content    │ │    Redis    │
│  Service    │ │  Service    │ │  (Events)   │
│ (K8s Pod)   │ │ (K8s Pod)   │ │ (K8s Pod)   │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│ Auth DB     │ │ User DB     │ │ Course DB   │
│(PostgreSQL) │ │(PostgreSQL) │ │(PostgreSQL) │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│Enrollment   │ │ Content DB  │ │   k9s       │
│    DB       │ │(PostgreSQL) │ │Management   │
│(PostgreSQL) │ │             │ │   Tool      │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🔄 Event-Driven Communication

### Event Types
```go
const (
    EventTypeUserCreated     = "user.created"
    EventTypeUserUpdated     = "user.updated"
    EventTypeUserDeleted     = "user.deleted"
    EventTypeCourseCreated   = "course.created"
    EventTypeCourseUpdated   = "course.updated"
    EventTypeCoursePublished = "course.published"
    EventTypeEnrollmentCreated = "enrollment.created"
    EventTypeEnrollmentUpdated = "enrollment.updated"
    EventTypeLessonCreated   = "lesson.created"
    EventTypeLessonPublished = "lesson.published"
)
```

### Event Flow Example
1. **User Registration**:
   ```
   Auth Service → User Created Event → Redis → User Service
   ```

2. **Course Creation**:
   ```
   Course Service → Course Created Event → Redis → Notification Service
   ```

3. **Enrollment**:
   ```
   Enrollment Service → Enrollment Created Event → Redis → Analytics Service
   ```

## 🗄️ Database per Service

### Service Databases
- **Auth Service**: `auth_db` - User authentication data
- **User Service**: `user_db` - User profiles and preferences
- **Course Service**: `course_db` - Course information
- **Enrollment Service**: `enrollment_db` - Enrollment data
- **Content Service**: `content_db` - Lessons and content

### Data Synchronization
Events are used to keep data synchronized across services:

```go
// When user is created in auth service
func (s *AuthService) Register(req *CreateUserRequest) (*User, error) {
    // Create user in auth database
    user, err := s.createUserInDB(req)
    if err != nil {
        return nil, err
    }
    
    // Publish event
    event := events.CreateEvent(
        events.EventTypeUserCreated,
        "auth-service",
        events.UserCreatedData{
            UserID: user.ID,
            Email: user.Email,
            Username: user.Username,
            Role: user.Role,
            CreatedAt: user.CreatedAt,
        },
    )
    
    s.eventBus.Publish(event)
    return user, nil
}
```

## ☸️ Kubernetes Architecture

### Namespace
```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: lms-microservices
```

### Services
- **API Gateway**: LoadBalancer service (external access)
- **Microservices**: ClusterIP services (internal communication)
- **Databases**: ClusterIP services (internal access)
- **Redis**: ClusterIP service (event bus)

### Deployments
- **Replicas**: 2 replicas per service for high availability
- **Resource Limits**: CPU and memory limits defined
- **Health Checks**: Liveness and readiness probes
- **Environment Variables**: ConfigMaps and Secrets

### Persistent Volumes
- **Database Storage**: PersistentVolumeClaims for data persistence
- **Backup Strategy**: Regular database backups

## 🎮 k9s Management

### Installation
```bash
# macOS
brew install k9s

# Linux
curl -sS https://webinstall.dev/k9s | bash

# Windows
scoop install k9s
```

### Configuration
The `.k9s/config.yml` file provides:
- **Custom Hotkeys** for quick service access
- **Namespace Management** for lms-microservices
- **Resource Monitoring** with thresholds
- **Log Viewing** with tail and follow

### k9s Hotkeys
- `Ctrl+A` - View Auth Service pods
- `Ctrl+U` - View User Service pods
- `Ctrl+C` - View Course Service pods
- `Ctrl+E` - View Enrollment Service pods
- `Ctrl+L` - View Content Service pods
- `Ctrl+G` - View API Gateway pods
- `Ctrl+R` - View Redis pods
- `Ctrl+D` - View Database pods
- `Ctrl+S` - View all Services
- `Ctrl+N` - Switch to lms-microservices namespace

## 🚀 Deployment Process

### 1. Prerequisites
```bash
# Install required tools
brew install kubectl k9s docker

# Start Docker
docker --version

# Start Kubernetes cluster (minikube example)
minikube start
```

### 2. Build and Deploy
```bash
# Build Docker image
docker build -t lms-microservices:latest .

# Deploy to Kubernetes
./scripts/deploy.sh
```

### 3. Verify Deployment
```bash
# Check all resources
kubectl get all -n lms-microservices

# Use k9s for management
k9s -n lms-microservices
```

### 4. Access Services
```bash
# Get API Gateway URL
kubectl get service api-gateway -n lms-microservices

# Port forward for local access
kubectl port-forward service/api-gateway 8080:8080 -n lms-microservices
```

## 📊 Monitoring and Observability

### Health Checks
- **Liveness Probes**: HTTP health checks on `/health` endpoint
- **Readiness Probes**: Verify service is ready to accept traffic
- **Resource Monitoring**: CPU and memory usage tracking

### Logging
- **Structured Logs**: JSON format for better parsing
- **Log Aggregation**: Centralized logging with ELK stack
- **Log Levels**: DEBUG, INFO, WARN, ERROR

### Metrics
- **Service Metrics**: Request count, response time, error rate
- **Resource Metrics**: CPU, memory, disk usage
- **Business Metrics**: User registrations, course enrollments

## 🔧 Development Workflow

### Local Development
```bash
# Run services locally
go run cmd/gateway/main.go
go run cmd/auth/main.go
# ... other services

# Use Docker Compose for full stack
docker-compose up -d
```

### Testing
```bash
# Unit tests
go test ./...

# Integration tests
go test ./... -tags=integration

# Load testing
k6 run load-test.js
```

### CI/CD Pipeline
```yaml
# GitHub Actions example
name: Deploy to Kubernetes
on:
  push:
    branches: [main]
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Build Docker image
        run: docker build -t lms-microservices:${{ github.sha }} .
      - name: Deploy to Kubernetes
        run: kubectl apply -f k8s/
```

## 🛡️ Security Considerations

### Network Security
- **Service Mesh**: Istio for traffic management
- **TLS**: Encrypted communication between services
- **Network Policies**: Restrict pod-to-pod communication

### Data Security
- **Secrets Management**: Kubernetes secrets for sensitive data
- **Encryption**: Data encryption at rest and in transit
- **Access Control**: RBAC for Kubernetes resources

### Application Security
- **JWT Tokens**: Secure authentication
- **Input Validation**: Prevent injection attacks
- **Rate Limiting**: Prevent abuse

## 📈 Scaling Strategies

### Horizontal Scaling
- **Pod Replicas**: Increase replica count for high traffic
- **Auto Scaling**: HPA (Horizontal Pod Autoscaler)
- **Load Balancing**: Distribute traffic across pods

### Vertical Scaling
- **Resource Limits**: Increase CPU and memory limits
- **Database Scaling**: Read replicas for read-heavy workloads
- **Caching**: Redis for frequently accessed data

## 🔄 Disaster Recovery

### Backup Strategy
- **Database Backups**: Regular automated backups
- **Configuration Backups**: Git-based configuration management
- **Disaster Recovery**: Multi-region deployment

### High Availability
- **Multi-Zone Deployment**: Deploy across availability zones
- **Health Checks**: Automatic failover
- **Circuit Breakers**: Prevent cascade failures

## 🎯 Best Practices

### Microservices
- **Single Responsibility**: Each service has one purpose
- **Loose Coupling**: Minimize dependencies between services
- **High Cohesion**: Related functionality grouped together

### Kubernetes
- **Resource Management**: Set appropriate limits and requests
- **Health Checks**: Implement proper liveness and readiness probes
- **Security**: Use least privilege principle

### Event-Driven Architecture
- **Event Sourcing**: Store events for audit and replay
- **CQRS**: Separate read and write models
- **Saga Pattern**: Manage distributed transactions

This advanced architecture provides a production-ready microservices system with proper separation of concerns, event-driven communication, and Kubernetes orchestration for scalability and reliability.
