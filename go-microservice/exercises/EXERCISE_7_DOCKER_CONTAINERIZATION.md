# 🎯 Exercise 7: Docker Containerization & Production Deployment

## 🎯 Goal

Containerize your microservices with Docker and create a production-ready deployment environment with:

- Multi-stage Docker builds
- Docker Compose for development and production
- Container security best practices
- Health checks and monitoring
- Resource management and optimization

## 📋 What You'll Build

A complete containerized microservices environment that:

- Builds optimized Docker images for all services
- Sets up development environment with Docker Compose
- Implements production deployment strategies
- Includes security hardening and monitoring
- Provides easy local development workflow

## 🚀 Step-by-Step Instructions

### Step 1: Create Production Dockerfile

Create `Dockerfile`:

```dockerfile
# Multi-stage Dockerfile for production
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files first (for better caching)
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build all services with optimizations
RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o bin/gateway ./cmd/gateway

RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o bin/auth ./cmd/auth

RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o bin/user ./cmd/user

RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o bin/course ./cmd/course

RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o bin/enrollment ./cmd/enrollment

RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o bin/content ./cmd/content

# Final stage - minimal Alpine image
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

# Change ownership to non-root user
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose ports for all services
EXPOSE 8080 8081 8082 8083 8084 8085

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Default command
CMD ["./gateway"]
```

### Step 2: Create Development Docker Compose

Create `docker-compose.dev.yml`:

```yaml
version: '3.8'

services:
  # PostgreSQL Database
  postgres:
    image: postgres:15-alpine
    container_name: lms-postgres-dev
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
    container_name: lms-redis-dev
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
    container_name: lms-gateway-dev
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
    container_name: lms-auth-dev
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
    container_name: lms-user-dev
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
    container_name: lms-course-dev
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
    container_name: lms-enrollment-dev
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
    container_name: lms-content-dev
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

### Step 3: Create Production Docker Compose

Create `docker-compose.prod.yml`:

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

### Step 4: Create Environment Files

Create `.env.dev`:

```bash
# Development Environment Variables
DB_USER=postgres
DB_PASSWORD=password
JWT_SECRET=your-super-secret-jwt-key-here
GIN_MODE=debug
```

Create `.env.prod`:

```bash
# Production Environment Variables
DB_USER=lms_user
DB_PASSWORD=your-secure-production-password
JWT_SECRET=your-super-secure-production-jwt-secret
GIN_MODE=release
```

### Step 5: Create Docker Ignore

Create `.dockerignore`:

```
# Git
.git
.gitignore

# Documentation
README.md
*.md

# Environment files
.env
env.example

# IDE files
.vscode/
.idea/
*.swp
*.swo

# OS files
.DS_Store
Thumbs.db

# Logs
*.log

# Test files
*_test.go
test/

# Build artifacts
bin/
dist/

# Docker files
Dockerfile
docker-compose.yml
.dockerignore
```

### Step 6: Create Build Scripts

Create `scripts/build.sh`:

```bash
#!/bin/bash

# Build script for Docker images
set -e

echo "🐳 Building Docker images..."

# Build the main image
docker build -t lms-microservices:latest .

echo "✅ Build completed successfully!"

# Optional: Tag with version
if [ ! -z "$1" ]; then
    docker tag lms-microservices:latest lms-microservices:$1
    echo "📦 Tagged image with version: $1"
fi

# Show image size
echo "📊 Image size:"
docker images lms-microservices:latest --format "table {{.Repository}}\t{{.Tag}}\t{{.Size}}"
```

Create `scripts/deploy-dev.sh`:

```bash
#!/bin/bash

# Development deployment script
set -e

echo "🚀 Starting development environment..."

# Stop existing containers
docker-compose -f docker-compose.dev.yml down

# Build and start services
docker-compose -f docker-compose.dev.yml up --build -d

echo "✅ Development environment started!"
echo "🌐 API Gateway: http://localhost:8080"
echo "📊 Health Check: http://localhost:8080/health"
echo "📈 Services:"
echo "  - Auth Service: http://localhost:8081"
echo "  - User Service: http://localhost:8082"
echo "  - Course Service: http://localhost:8083"
echo "  - Enrollment Service: http://localhost:8084"
echo "  - Content Service: http://localhost:8085"
```

Create `scripts/deploy-prod.sh`:

```bash
#!/bin/bash

# Production deployment script
set -e

echo "🚀 Starting production environment..."

# Check if .env.prod exists
if [ ! -f .env.prod ]; then
    echo "❌ .env.prod file not found!"
    echo "Please create .env.prod with production environment variables"
    exit 1
fi

# Stop existing containers
docker-compose -f docker-compose.prod.yml down

# Build and start services
docker-compose -f docker-compose.prod.yml up --build -d

echo "✅ Production environment started!"
echo "🌐 API Gateway: http://localhost:80"
echo "📊 Health Check: http://localhost:80/health"
```

### Step 7: Create Health Check Scripts

Create `scripts/health-check.sh`:

```bash
#!/bin/bash

# Health check script for all services
set -e

echo "🔍 Checking service health..."

# Function to check service health
check_service() {
    local service_name=$1
    local url=$2
    
    echo "Checking $service_name..."
    if curl -f -s "$url" > /dev/null; then
        echo "✅ $service_name is healthy"
    else
        echo "❌ $service_name is unhealthy"
        return 1
    fi
}

# Check all services
check_service "API Gateway" "http://localhost:8080/health"
check_service "Auth Service" "http://localhost:8081/health"
check_service "User Service" "http://localhost:8082/health"
check_service "Course Service" "http://localhost:8083/health"
check_service "Enrollment Service" "http://localhost:8084/health"
check_service "Content Service" "http://localhost:8085/health"

echo "🎉 All services are healthy!"
```

### Step 8: Create Makefile

Create `Makefile`:

```makefile
# Makefile for Docker operations
.PHONY: help build dev prod clean logs health

# Default target
help:
 @echo "Available commands:"
 @echo "  build         - Build Docker image"
 @echo "  dev           - Start development environment"
 @echo "  prod          - Start production environment"
 @echo "  clean         - Clean up containers and images"
 @echo "  logs          - View logs from all services"
 @echo "  health        - Check health of all services"
 @echo "  stop          - Stop all services"

# Build Docker image
build:
 @echo "🐳 Building Docker image..."
 docker build -t lms-microservices:latest .
 @echo "✅ Build completed!"

# Start development environment
dev:
 @echo "🚀 Starting development environment..."
 docker-compose -f docker-compose.dev.yml up --build -d
 @echo "✅ Development environment started!"
 @echo "🌐 API Gateway: http://localhost:8080"

# Start production environment
prod:
 @echo "🚀 Starting production environment..."
 docker-compose -f docker-compose.prod.yml up --build -d
 @echo "✅ Production environment started!"
 @echo "🌐 API Gateway: http://localhost:80"

# Clean up containers and images
clean:
 @echo "🧹 Cleaning up..."
 docker-compose -f docker-compose.dev.yml down
 docker-compose -f docker-compose.prod.yml down
 docker system prune -f
 @echo "✅ Cleanup completed!"

# View logs from all services
logs:
 @echo "📋 Viewing logs from all services..."
 docker-compose -f docker-compose.dev.yml logs -f

# Check health of all services
health:
 @echo "🔍 Checking service health..."
 @./scripts/health-check.sh

# Stop all services
stop:
 @echo "🛑 Stopping all services..."
 docker-compose -f docker-compose.dev.yml down
 docker-compose -f docker-compose.prod.yml down
 @echo "✅ All services stopped!"

# Run tests in containers
test:
 @echo "🧪 Running tests in containers..."
 docker run --rm -v $(PWD):/app -w /app golang:1.21-alpine go test ./...

# Security scan
scan:
 @echo "🔒 Scanning for security vulnerabilities..."
 docker scan lms-microservices:latest
```

### Step 9: Test Your Containerized Services

```bash
# Make scripts executable
chmod +x scripts/*.sh

# Build the Docker image
make build

# Start development environment
make dev

# Check health of all services
make health

# View logs
make logs

# Test the API
curl http://localhost:8080/health

# Create a user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "username": "testuser",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User",
    "role": "student"
  }'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### Step 10: Production Deployment

```bash
# Set up production environment
cp .env.prod .env

# Start production environment
make prod

# Check production health
make health

# Test production API
curl http://localhost:80/health
```

## 🎯 Learning Objectives Check

After completing this exercise, you should understand:

- ✅ **Docker Fundamentals** - Containerization and image building
- ✅ **Multi-stage Builds** - Optimized image creation
- ✅ **Docker Compose** - Service orchestration and networking
- ✅ **Security Best Practices** - Non-root users and security scanning
- ✅ **Health Checks** - Container monitoring and reliability
- ✅ **Resource Management** - Memory and CPU limits
- ✅ **Production Deployment** - Scalable and secure deployment
- ✅ **Development Workflow** - Easy local development setup

## 🚀 Next Steps

You've now containerized your microservices with Docker! Next, you'll learn about:

- **Kubernetes Orchestration** - Container orchestration at scale
- **Service Mesh** - Advanced networking and security
- **Monitoring & Observability** - Production monitoring and alerting
- **CI/CD Pipelines** - Automated testing and deployment

## 🤔 Questions to Answer

1. Why do we use multi-stage builds?
2. What are the benefits of non-root users in containers?
3. How does Docker Compose help with development?
4. What's the difference between development and production configurations?
5. How do health checks improve container reliability?

## 🎉 Congratulations

You've successfully containerized your microservices with Docker! This provides a solid foundation for production deployment and scaling.

**What you've learned:**

- Docker containerization best practices
- Multi-stage builds for optimization
- Docker Compose for service orchestration
- Security hardening and monitoring
- Production deployment strategies
- Development workflow automation
