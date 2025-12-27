# Lesson 3.1: Containerization with Docker

## Learning Objectives

By the end of this lesson, you will understand:

- What containerization is and why it matters
- Docker fundamentals (images, containers, Dockerfile)
- How to create and manage Docker containers
- Docker Compose for multi-container applications
- Multi-stage builds for optimization
- Best practices for Docker
- How to containerize the Expense Tracker backend

## What is Containerization?

### Definition

**Containerization** is a method of packaging an application with all its dependencies, libraries, and configuration files into a single, portable unit called a **container**.

### Why Containerization?

**Problems Solved**:
- **"It works on my machine"**: Containers run the same everywhere
- **Dependency conflicts**: Each container has its own dependencies
- **Environment consistency**: Same environment in dev, staging, prod
- **Easy deployment**: Package once, run anywhere

### Containers vs Virtual Machines

**Virtual Machines**:
- Full OS per VM
- Heavy (GBs)
- Slow to start
- High resource usage

**Containers**:
- Share host OS
- Lightweight (MBs)
- Fast to start
- Low resource usage

## Docker Fundamentals

### What is Docker?

**Docker** is a platform for developing, shipping, and running applications in containers.

### Key Concepts

#### 1. Image

An **image** is a read-only template for creating containers. Images are built from Dockerfiles.

**Expense Tracker Example**:
```
expense-tracker-backend:latest
├── Node.js 18
├── Application code
├── Dependencies (node_modules)
└── Configuration
```

#### 2. Container

A **container** is a running instance of an image. Containers are isolated and portable.

#### 3. Dockerfile

A **Dockerfile** is a text file with instructions for building an image.

#### 4. Registry

A **registry** is a repository for storing images (Docker Hub, Google Container Registry, etc.).

## Dockerfile Basics

### Basic Dockerfile Structure

```dockerfile
# Base image
FROM node:18-alpine

# Working directory
WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies
RUN npm ci --only=production

# Copy application code
COPY . .

# Expose port
EXPOSE 3000

# Start application
CMD ["node", "server.js"]
```

### Dockerfile Instructions

**FROM**: Base image
```dockerfile
FROM node:18-alpine
```

**WORKDIR**: Set working directory
```dockerfile
WORKDIR /app
```

**COPY**: Copy files
```dockerfile
COPY package.json ./
COPY . .
```

**RUN**: Execute commands
```dockerfile
RUN npm install
```

**EXPOSE**: Document port
```dockerfile
EXPOSE 3000
```

**CMD**: Default command
```dockerfile
CMD ["node", "server.js"]
```

## Expense Tracker: Backend Dockerfile

### Complete Dockerfile

**File**: `backend/Dockerfile`

```dockerfile
# Use Node.js 18 Alpine (lightweight)
FROM node:18-alpine AS base

# Install dependencies only when needed
FROM base AS deps
WORKDIR /app

# Copy package files
COPY package.json package-lock.json ./

# Install dependencies
RUN npm ci

# Rebuild the source code only when needed
FROM base AS builder
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .

# Build application (if needed)
RUN npm run build || true

# Production image
FROM base AS runner
WORKDIR /app

ENV NODE_ENV=production

# Don't run as root
RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nodejs

# Copy necessary files
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/dist ./dist
COPY --from=builder /app/package.json ./

# Change ownership
RUN chown -R nodejs:nodejs /app

# Switch to non-root user
USER nodejs

# Expose port
EXPOSE 3000

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD node healthcheck.js || exit 1

# Start application
CMD ["node", "dist/server.js"]
```

### Multi-Stage Build Explanation

**Stage 1 (deps)**: Install dependencies
**Stage 2 (builder)**: Build application
**Stage 3 (runner)**: Final production image (small, secure)

**Benefits**:
- Smaller final image (no build tools)
- Better security (no unnecessary packages)
- Faster builds (cached layers)

## Building and Running Containers

### Build Image

```bash
docker build -t expense-tracker-backend:latest ./backend
```

### Run Container

```bash
docker run -p 3000:3000 \
  -e MONGODB_URI=mongodb://localhost:27017/expense-tracker \
  -e JWT_SECRET=your-secret \
  expense-tracker-backend:latest
```

### Run in Background

```bash
docker run -d -p 3000:3000 \
  --name expense-tracker-backend \
  expense-tracker-backend:latest
```

## Docker Compose

### What is Docker Compose?

**Docker Compose** is a tool for defining and running multi-container Docker applications.

### Expense Tracker: docker-compose.yml

**File**: `docker-compose.yml`

```yaml
version: '3.8'

services:
  backend:
    build:
      context: ./backend
      dockerfile: Dockerfile
    ports:
      - "3000:3000"
    environment:
      - NODE_ENV=development
      - MONGODB_URI=mongodb://mongodb:27017/expense-tracker
      - JWT_SECRET=dev-secret-key
      - GOOGLE_VISION_API_KEY=${GOOGLE_VISION_API_KEY}
      - OPENAI_API_KEY=${OPENAI_API_KEY}
    volumes:
      - ./backend:/app
      - /app/node_modules
    depends_on:
      - mongodb
    restart: unless-stopped
    networks:
      - expense-tracker-network

  mongodb:
    image: mongo:6
    ports:
      - "27017:27017"
    environment:
      - MONGO_INITDB_DATABASE=expense-tracker
    volumes:
      - mongodb-data:/data/db
    restart: unless-stopped
    networks:
      - expense-tracker-network

volumes:
  mongodb-data:

networks:
  expense-tracker-network:
    driver: bridge
```

### Docker Compose Commands

**Start services**:
```bash
docker-compose up
```

**Start in background**:
```bash
docker-compose up -d
```

**Stop services**:
```bash
docker-compose down
```

**View logs**:
```bash
docker-compose logs -f backend
```

**Rebuild and start**:
```bash
docker-compose up --build
```

## Docker Best Practices

### 1. Use .dockerignore

**File**: `backend/.dockerignore`

```
node_modules
npm-debug.log
.env
.git
.gitignore
README.md
coverage
.nyc_output
dist
*.log
```

### 2. Use Multi-Stage Builds

Reduces final image size and improves security.

### 3. Don't Run as Root

```dockerfile
RUN adduser --system --uid 1001 nodejs
USER nodejs
```

### 4. Use Specific Tags

```dockerfile
# ✅ Good
FROM node:18-alpine

# ❌ Bad
FROM node:latest
```

### 5. Minimize Layers

```dockerfile
# ✅ Good
RUN apt-get update && \
    apt-get install -y package1 package2 && \
    rm -rf /var/lib/apt/lists/*

# ❌ Bad
RUN apt-get update
RUN apt-get install -y package1
RUN apt-get install -y package2
```

### 6. Use Health Checks

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s \
  CMD curl -f http://localhost:3000/health || exit 1
```

### 7. Optimize Caching

Order Dockerfile instructions from least to most frequently changing:

```dockerfile
# 1. Base image (rarely changes)
FROM node:18-alpine

# 2. Install system dependencies (rarely changes)
RUN apk add --no-cache curl

# 3. Copy package files (changes occasionally)
COPY package*.json ./

# 4. Install dependencies (changes when packages change)
RUN npm ci

# 5. Copy application code (changes frequently)
COPY . .
```

## Docker Commands Cheat Sheet

### Image Commands

```bash
# Build image
docker build -t image-name:tag .

# List images
docker images

# Remove image
docker rmi image-name:tag

# Tag image
docker tag image-name:tag registry/image-name:tag

# Push image
docker push registry/image-name:tag
```

### Container Commands

```bash
# Run container
docker run image-name

# List containers
docker ps
docker ps -a

# Stop container
docker stop container-id

# Remove container
docker rm container-id

# View logs
docker logs container-id

# Execute command in container
docker exec -it container-id sh
```

### Docker Compose Commands

```bash
# Start services
docker-compose up

# Start in background
docker-compose up -d

# Stop services
docker-compose down

# View logs
docker-compose logs

# Rebuild
docker-compose up --build
```

## Expense Tracker: Production Dockerfile

### Optimized Production Dockerfile

```dockerfile
FROM node:18-alpine AS base

# Install dependencies
FROM base AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --only=production && npm cache clean --force

# Build application
FROM base AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Production
FROM base AS runner
WORKDIR /app

ENV NODE_ENV=production

# Create non-root user
RUN addgroup --system --gid 1001 nodejs && \
    adduser --system --uid 1001 nodejs

# Copy files
COPY --from=deps /app/node_modules ./node_modules
COPY --from=builder /app/dist ./dist
COPY --from=builder /app/package.json ./

# Set permissions
RUN chown -R nodejs:nodejs /app

USER nodejs

EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD node -e "require('http').get('http://localhost:3000/health', (r) => {process.exit(r.statusCode === 200 ? 0 : 1)})"

CMD ["node", "dist/server.js"]
```

## Key Takeaways

1. **Containers package applications** with all dependencies
2. **Dockerfile defines** how to build images
3. **Multi-stage builds** reduce image size
4. **Docker Compose** manages multi-container apps
5. **Best practices** improve security and performance
6. **Don't run as root** for security
7. **Use .dockerignore** to exclude unnecessary files

## Common Pitfalls

1. **Large images**: Not using multi-stage builds
2. **Running as root**: Security risk
3. **Not using .dockerignore**: Including unnecessary files
4. **Latest tags**: Unpredictable builds
5. **No health checks**: Can't detect failures

## Further Reading

### Documentation
- Docker Documentation: https://docs.docker.com
- Docker Compose: https://docs.docker.com/compose/

### Best Practices
- Docker Best Practices: https://docs.docker.com/develop/dev-best-practices/
- Node.js Docker Best Practices: https://github.com/nodejs/docker-node/blob/main/docs/BestPractices.md

## Exercises

### Exercise 1: Create Dockerfile

Create a Dockerfile for the Expense Tracker backend:
1. Use Node.js 18 Alpine
2. Multi-stage build
3. Non-root user
4. Health check
5. Optimize for production

### Exercise 2: Docker Compose Setup

Create docker-compose.yml:
1. Backend service
2. MongoDB service
3. Environment variables
4. Volumes
5. Networks

### Exercise 3: Optimize Image Size

Compare image sizes:
1. Single-stage build
2. Multi-stage build
3. Measure size difference

---

**Next Lesson**: [Lesson 3.2: Container Orchestration](LESSON_3_2_CONTAINER_ORCHESTRATION.md)

