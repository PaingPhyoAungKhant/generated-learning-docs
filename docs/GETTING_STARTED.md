# Getting Started with LMS Microservices

This guide will help you set up and run the Learning Management System (LMS) microservices locally.

## Prerequisites

Before you begin, ensure you have the following installed:

- **Go 1.21 or later** - [Download Go](https://golang.org/dl/)
- **PostgreSQL 12 or later** - [Download PostgreSQL](https://www.postgresql.org/download/)
- **Docker and Docker Compose** (optional) - [Download Docker](https://www.docker.com/get-started)
- **Git** - [Download Git](https://git-scm.com/downloads)

## Quick Start with Docker (Recommended)

The easiest way to get started is using Docker Compose:

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd microservice-lms
   ```

2. **Start all services**
   ```bash
   make docker-up
   # or
   docker-compose up -d
   ```

3. **Check service status**
   ```bash
   make docker-status
   # or
   docker-compose ps
   ```

4. **Access the API**
   - API Gateway: http://localhost:8080
   - Health Check: http://localhost:8080/health
   - Service Status: http://localhost:8080/status

## Manual Setup (Without Docker)

If you prefer to run the services manually:

1. **Set up PostgreSQL**
   ```bash
   # Create database
   createdb lms_db
   
   # Or using psql
   psql -U postgres
   CREATE DATABASE lms_db;
   \q
   ```

2. **Configure environment variables**
   ```bash
   cp env.example .env
   # Edit .env with your database credentials
   ```

3. **Install dependencies**
   ```bash
   make deps
   # or
   go mod tidy
   ```

4. **Run database migrations**
   ```bash
   make migrate
   # or
   go run cmd/migrate/main.go
   ```

5. **Start services**
   ```bash
   # Option 1: Start all services at once
   make run-all
   
   # Option 2: Start services individually (in separate terminals)
   go run cmd/auth/main.go      # Port 8081
   go run cmd/user/main.go      # Port 8082
   go run cmd/course/main.go    # Port 8083
   go run cmd/enrollment/main.go # Port 8084
   go run cmd/content/main.go   # Port 8085
   go run cmd/gateway/main.go   # Port 8080
   ```

## API Endpoints

### Authentication Service (Port 8081)
- `POST /auth/register` - Register new user
- `POST /auth/login` - Login user
- `POST /auth/refresh` - Refresh JWT token
- `GET /auth/validate` - Validate JWT token

### User Service (Port 8082)
- `GET /users/profile` - Get user profile (Auth required)
- `PUT /users/profile` - Update user profile (Auth required)
- `PUT /users/change-password` - Change password (Auth required)
- `GET /users` - Get all users (Admin only)
- `GET /users/:id` - Get specific user (Admin only)
- `PUT /users/:id` - Update specific user (Admin only)
- `DELETE /users/:id` - Delete specific user (Admin only)

### Course Service (Port 8083)
- `GET /courses` - Get all published courses
- `GET /courses/:id` - Get specific course
- `POST /courses` - Create new course (Instructor only)
- `GET /courses/my` - Get my courses (Instructor only)
- `PUT /courses/:id` - Update my course (Instructor only)
- `DELETE /courses/:id` - Delete my course (Instructor only)
- `PUT /courses/:id/publish` - Publish course (Instructor only)
- `PUT /courses/:id/unpublish` - Unpublish course (Instructor only)

### Enrollment Service (Port 8084)
- `POST /enrollments` - Enroll in course (Auth required)
- `GET /enrollments/my` - Get my enrollments (Auth required)
- `PUT /enrollments/:id` - Update my enrollment (Auth required)
- `DELETE /enrollments/course/:courseId` - Unenroll from course (Auth required)
- `GET /enrollments/course/:courseId` - Get course enrollments (Instructor only)
- `GET /enrollments/stats/:courseId` - Get enrollment statistics (Instructor only)

### Content Service (Port 8085)
- `GET /lessons/:id` - Get specific lesson
- `GET /lessons/course/:courseId` - Get course lessons
- `POST /lessons` - Create new lesson (Instructor only)
- `PUT /lessons/:id` - Update my lesson (Instructor only)
- `DELETE /lessons/:id` - Delete my lesson (Instructor only)
- `PUT /lessons/:id/publish` - Publish lesson (Instructor only)
- `PUT /lessons/:id/unpublish` - Unpublish lesson (Instructor only)
- `PUT /lessons/reorder/:courseId` - Reorder lessons (Instructor only)
- `GET /lessons/stats/:courseId` - Get lesson statistics (Instructor only)

## Testing the API

### 1. Register a new user
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "student@example.com",
    "username": "student",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "role": "student"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "student@example.com",
    "password": "password123"
  }'
```

### 3. Create a course (as instructor)
```bash
# First, register as instructor
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "instructor@example.com",
    "username": "instructor",
    "password": "password123",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "instructor"
  }'

# Login as instructor
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "instructor@example.com",
    "password": "password123"
  }'

# Create course (use JWT token from login response)
curl -X POST http://localhost:8080/api/courses \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "title": "Introduction to Go",
    "description": "Learn the basics of Go programming language",
    "price": 99.99
  }'
```

## Development Commands

```bash
# Build all services
make build

# Run tests
make test

# Format code
make fmt

# Lint code
make lint

# Clean build artifacts
make clean

# View Docker logs
make docker-logs

# Stop all services
make docker-down
```

## Troubleshooting

### Common Issues

1. **Database connection errors**
   - Ensure PostgreSQL is running
   - Check database credentials in `.env` file
   - Verify database exists

2. **Port already in use**
   - Check if services are already running
   - Use `docker-compose ps` to see running containers
   - Kill processes using the ports

3. **JWT token errors**
   - Ensure JWT_SECRET is set in environment
   - Check token format (Bearer <token>)
   - Verify token hasn't expired

4. **Service not responding**
   - Check service logs: `make docker-logs`
   - Verify all dependencies are running
   - Check network connectivity

### Logs

View logs for all services:
```bash
make docker-logs
```

View logs for specific service:
```bash
make docker-logs-service SERVICE=auth-service
```

## Next Steps

- Read the [API Documentation](API.md) for detailed endpoint information
- Check the [Architecture Guide](ARCHITECTURE.md) to understand the system design
- Explore the [Database Schema](DATABASE.md) for data structure details
- See [Deployment Guide](DEPLOYMENT.md) for production setup
