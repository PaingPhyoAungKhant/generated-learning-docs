# 📚 Lesson 9: Docker Containerization & Best Practices

## 🎯 Learning Objectives

By the end of this lesson, you will:

- Master **Docker fundamentals** and containerization
- Learn **multi-stage builds** for optimized images
- Understand **Docker Compose** for local development
- Implement **container security** best practices
- Learn **image optimization** techniques
- Master **container orchestration** patterns
- Understand **production deployment** strategies

## 🐳 Docker Fundamentals

### What is Docker?

**Docker** is a containerization platform that packages applications and their dependencies into lightweight, portable containers.

**Key Benefits:**
- ✅ **Consistency** - Same environment everywhere
- ✅ **Isolation** - Applications run in isolated environments
- ✅ **Portability** - Run anywhere Docker is installed
- ✅ **Scalability** - Easy to scale up/down
- ✅ **Efficiency** - Shared OS kernel, less resource usage

### Docker vs Virtual Machines

```
┌─────────────────────────────────────────────────────────────────┐
│                    Docker vs VMs                               │
└─────────────────────────────────────────────────────────────────┘

Virtual Machines:                    Docker Containers:
┌─────────────────┐                 ┌─────────────────┐
│   App A         │                 │   App A         │
├─────────────────┤                 ├─────────────────┤
│   App B         │                 │   App B         │
├─────────────────┤                 ├─────────────────┤
│   App C         │                 │   App C         │
├─────────────────┤                 ├─────────────────┤
│   Guest OS      │                 │                 │
├─────────────────┤                 │                 │
│   Guest OS      │                 │                 │
├─────────────────┤                 │                 │
│   Guest OS      │                 │                 │
├─────────────────┤                 │                 │
│   Hypervisor    │                 │                 │
├─────────────────┤                 │                 │
│   Host OS       │                 │   Host OS       │
└─────────────────┘                 └─────────────────┘
```

## 🏗️ Dockerfile Best Practices

### Basic Dockerfile Structure

```dockerfile
# Use official Go image as base
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go mod files first (for better caching)
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/gateway

# Final stage - minimal image
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/main .

# Change ownership
RUN chown appuser:appgroup /app/main

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Run the application
CMD ["./main"]
```

### Multi-Stage Builds

```dockerfile
# Multi-stage Dockerfile for microservices
FROM golang:1.21-alpine AS builder

# Install git and ca-certificates
RUN apk add --no-cache git ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build all services
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/gateway ./cmd/gateway
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/auth ./cmd/auth
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/user ./cmd/user
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/course ./cmd/course
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/enrollment ./cmd/enrollment
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/content ./cmd/content

# Final stage
FROM alpine:latest

# Install ca-certificates and curl
RUN apk --no-cache add ca-certificates curl

# Create app directory
WORKDIR /app

# Copy binaries from builder stage
COPY --from=builder /app/bin/gateway ./gateway
COPY --from=builder /app/bin/auth ./auth
COPY --from=builder /app/bin/user ./user
COPY --from=builder /app/bin/course ./course
COPY --from=builder /app/bin/enrollment ./enrollment
COPY --from=builder /app/bin/content ./content

# Copy migration files
COPY --from=builder /app/migrations ./migrations

# Make binaries executable
RUN chmod +x ./gateway ./auth ./user ./course ./enrollment ./content

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Change ownership
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose ports
EXPOSE 8080 8081 8082 8083 8084 8085

# Default command
CMD ["./gateway"]
```

## 🐙 Docker Compose for Development

### Development Environment

```yaml
version: '3.8'

services:
  # PostgreSQL Database
  postgres:
    image: postgres:15-alpine
    container_name: lms-postgres
    environment:
      POSTGRES_DB: lms_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    networks:
      - lms-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  # Redis for events
  redis:
    image: redis:7-alpine
    container_name: lms-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    networks:
      - lms-network
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5

  # API Gateway
  api-gateway:
    build: .
    container_name: lms-gateway
    command: ["./gateway"]
    environment:
      GATEWAY_PORT: 8080
      AUTH_SERVICE_URL: http://auth-service:8081
      USER_SERVICE_URL: http://user-service:8082
      COURSE_SERVICE_URL: http://course-service:8083
      ENROLLMENT_SERVICE_URL: http://enrollment-service:8084
      CONTENT_SERVICE_URL: http://content-service:8085
      GIN_MODE: debug
    ports:
      - "8080:8080"
    depends_on:
      - auth-service
      - user-service
      - course-service
      - enrollment-service
      - content-service
    networks:
      - lms-network
    restart: unless-stopped

  # Authentication Service
  auth-service:
    build: .
    container_name: lms-auth
    command: ["./auth"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: password
      DB_NAME: lms_db
      JWT_SECRET: your-super-secret-jwt-key-here
      JWT_EXPIRY: 24h
      AUTH_PORT: 8081
      GIN_MODE: debug
    ports:
      - "8081:8081"
    depends_on:
      postgres:
        condition: service_healthy
    networks:
      - lms-network
    restart: unless-stopped

  # User Service
  user-service:
    build: .
    container_name: lms-user
    command: ["./user"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: password
      DB_NAME: lms_db
      JWT_SECRET: your-super-secret-jwt-key-here
      USER_PORT: 8082
      GIN_MODE: debug
    ports:
      - "8082:8082"
    depends_on:
      postgres:
        condition: service_healthy
    networks:
      - lms-network
    restart: unless-stopped

  # Course Service
  course-service:
    build: .
    container_name: lms-course
    command: ["./course"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: password
      DB_NAME: lms_db
      JWT_SECRET: your-super-secret-jwt-key-here
      COURSE_PORT: 8083
      GIN_MODE: debug
    ports:
      - "8083:8083"
    depends_on:
      postgres:
        condition: service_healthy
    networks:
      - lms-network
    restart: unless-stopped

  # Enrollment Service
  enrollment-service:
    build: .
    container_name: lms-enrollment
    command: ["./enrollment"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: password
      DB_NAME: lms_db
      JWT_SECRET: your-super-secret-jwt-key-here
      ENROLLMENT_PORT: 8084
      REDIS_ADDR: redis:6379
      GIN_MODE: debug
    ports:
      - "8084:8084"
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - lms-network
    restart: unless-stopped

  # Content Service
  content-service:
    build: .
    container_name: lms-content
    command: ["./content"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: password
      DB_NAME: lms_db
      JWT_SECRET: your-super-secret-jwt-key-here
      CONTENT_PORT: 8085
      GIN_MODE: debug
    ports:
      - "8085:8085"
    depends_on:
      postgres:
        condition: service_healthy
    networks:
      - lms-network
    restart: unless-stopped

# Volumes for persistent data
volumes:
  postgres_data:
  redis_data:

# Network for service communication
networks:
  lms-network:
    driver: bridge
```

## 🔒 Container Security Best Practices

### Security Hardening

```dockerfile
# Security-hardened Dockerfile
FROM golang:1.21-alpine AS builder

# Install security updates
RUN apk update && apk upgrade && apk add --no-cache git ca-certificates

# Create non-root user for building
RUN addgroup -g 1001 -S buildgroup && \
    adduser -u 1001 -S builduser -G buildgroup

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build with security flags
RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o main ./cmd/gateway

# Final stage - distroless image
FROM gcr.io/distroless/static-debian11

# Copy binary
COPY --from=builder /app/main /main

# Use non-root user
USER 65534:65534

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/main", "-health-check"]

# Run the application
ENTRYPOINT ["/main"]
```

### Security Scanning

```bash
# Scan for vulnerabilities
docker scan your-image:latest

# Use Trivy for security scanning
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
    aquasec/trivy image your-image:latest

# Check for secrets
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
    aquasec/trivy fs ./
```

## 🚀 Production Deployment

### Production Dockerfile

```dockerfile
# Production-optimized Dockerfile
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build with optimizations
RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" \
    -o main ./cmd/gateway

# Final stage - Alpine with security updates
FROM alpine:3.18

# Install security updates and required packages
RUN apk update && apk upgrade && \
    apk add --no-cache ca-certificates tzdata curl && \
    rm -rf /var/cache/apk/*

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary
COPY --from=builder /app/main .

# Copy timezone data
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Change ownership
RUN chown appuser:appgroup /app/main

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Run the application
CMD ["./main"]
```

### Production Docker Compose

```yaml
version: '3.8'

services:
  # PostgreSQL with production settings
  postgres:
    image: postgres:15-alpine
    container_name: lms-postgres-prod
    environment:
      POSTGRES_DB: lms_db
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./postgresql.conf:/etc/postgresql/postgresql.conf
    command: postgres -c config_file=/etc/postgresql/postgresql.conf
    networks:
      - lms-network
    restart: always
    deploy:
      resources:
        limits:
          memory: 1G
        reservations:
          memory: 512M

  # Redis with persistence
  redis:
    image: redis:7-alpine
    container_name: lms-redis-prod
    volumes:
      - redis_data:/data
      - ./redis.conf:/usr/local/etc/redis/redis.conf
    command: redis-server /usr/local/etc/redis/redis.conf
    networks:
      - lms-network
    restart: always
    deploy:
      resources:
        limits:
          memory: 512M
        reservations:
          memory: 256M

  # API Gateway with load balancing
  api-gateway:
    image: lms-microservices:latest
    container_name: lms-gateway-prod
    command: ["./gateway"]
    environment:
      GATEWAY_PORT: 8080
      AUTH_SERVICE_URL: http://auth-service:8081
      USER_SERVICE_URL: http://user-service:8082
      COURSE_SERVICE_URL: http://course-service:8083
      ENROLLMENT_SERVICE_URL: http://enrollment-service:8084
      CONTENT_SERVICE_URL: http://content-service:8085
      GIN_MODE: release
    ports:
      - "80:8080"
    depends_on:
      - auth-service
      - user-service
      - course-service
      - enrollment-service
      - content-service
    networks:
      - lms-network
    restart: always
    deploy:
      replicas: 2
      resources:
        limits:
          memory: 512M
        reservations:
          memory: 256M

  # Authentication Service
  auth-service:
    image: lms-microservices:latest
    container_name: lms-auth-prod
    command: ["./auth"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: lms_db
      JWT_SECRET: ${JWT_SECRET}
      JWT_EXPIRY: 24h
      AUTH_PORT: 8081
      GIN_MODE: release
    depends_on:
      - postgres
    networks:
      - lms-network
    restart: always
    deploy:
      replicas: 2
      resources:
        limits:
          memory: 512M
        reservations:
          memory: 256M

  # User Service
  user-service:
    image: lms-microservices:latest
    container_name: lms-user-prod
    command: ["./user"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: lms_db
      JWT_SECRET: ${JWT_SECRET}
      USER_PORT: 8082
      GIN_MODE: release
    depends_on:
      - postgres
    networks:
      - lms-network
    restart: always
    deploy:
      replicas: 2
      resources:
        limits:
          memory: 512M
        reservations:
          memory: 256M

  # Course Service
  course-service:
    image: lms-microservices:latest
    container_name: lms-course-prod
    command: ["./course"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: lms_db
      JWT_SECRET: ${JWT_SECRET}
      COURSE_PORT: 8083
      GIN_MODE: release
    depends_on:
      - postgres
    networks:
      - lms-network
    restart: always
    deploy:
      replicas: 2
      resources:
        limits:
          memory: 512M
        reservations:
          memory: 256M

  # Enrollment Service
  enrollment-service:
    image: lms-microservices:latest
    container_name: lms-enrollment-prod
    command: ["./enrollment"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: lms_db
      JWT_SECRET: ${JWT_SECRET}
      ENROLLMENT_PORT: 8084
      REDIS_ADDR: redis:6379
      GIN_MODE: release
    depends_on:
      - postgres
      - redis
    networks:
      - lms-network
    restart: always
    deploy:
      replicas: 2
      resources:
        limits:
          memory: 512M
        reservations:
          memory: 256M

  # Content Service
  content-service:
    image: lms-microservices:latest
    container_name: lms-content-prod
    command: ["./content"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: lms_db
      JWT_SECRET: ${JWT_SECRET}
      CONTENT_PORT: 8085
      GIN_MODE: release
    depends_on:
      - postgres
    networks:
      - lms-network
    restart: always
    deploy:
      replicas: 2
      resources:
        limits:
          memory: 512M
        reservations:
          memory: 256M

# Volumes for persistent data
volumes:
  postgres_data:
    driver: local
  redis_data:
    driver: local

# Network for service communication
networks:
  lms-network:
    driver: bridge
```

## 📊 Container Monitoring

### Health Checks

```dockerfile
# Health check configuration
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1
```

### Logging Configuration

```yaml
# Docker Compose logging
services:
  api-gateway:
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"
    labels:
      - "com.docker.compose.service=api-gateway"
      - "com.docker.compose.project=lms"
```

## 🎯 Key Takeaways

1. **Multi-stage builds** reduce image size and improve security
2. **Non-root users** enhance container security
3. **Health checks** ensure container reliability
4. **Resource limits** prevent resource exhaustion
5. **Security scanning** identifies vulnerabilities
6. **Logging configuration** enables proper log management
7. **Production settings** optimize for performance and security

## 🔗 Next Steps

In the next exercise, you'll containerize your microservices with Docker, implement security best practices, and set up a complete development environment with Docker Compose.
