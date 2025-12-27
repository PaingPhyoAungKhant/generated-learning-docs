# 🗄️ Database per Service Implementation Guide

## 🚨 **Current Architecture Problem**

The current implementation violates microservice principles by using a single shared database:

```yaml
# Current (WRONG) Implementation
services:
  user-service:
    environment:
      DB_NAME: lms_db  # ❌ All services share same database
  course-service:
    environment:
      DB_NAME: lms_db  # ❌ All services share same database
  enrollment-service:
    environment:
      DB_NAME: lms_db  # ❌ All services share same database
```

**Problems:**
- ❌ **Tight Coupling**: Services share database schema
- ❌ **Data Ownership**: No clear data boundaries
- ❌ **Scaling Issues**: Cannot scale databases independently
- ❌ **Technology Lock-in**: All services must use same database

## ✅ **Correct Database per Service Architecture**

### **Service Database Mapping**

```
┌─────────────────────────────────────────────────────────────────┐
│                    Database per Service                        │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   User      │ │   Course    │ │ Enrollment  │
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ user_db     │ │ course_db   │ │ enrollment_db│
│ Port: 5432  │ │ Port: 5433 │ │ Port: 5434  │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│  Content    │ │  Virtual    │ │ Notification│
│  Service    │ │ Classroom   │ │  Service    │
│             │ │  Service    │ │             │
│ content_db  │ │ classroom_db│ │ notification_db│
│ Port: 5435  │ │ Port: 5436 │ │ Port: 5437  │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🏗️ **Implementation Steps**

### **Step 1: Create Service-Specific Database Migrations**

#### **User Service Database (`user_db`)**

Create `migrations/user/001_create_users_table.sql`:

```sql
-- User Service Database: user_db
-- Contains ONLY user-related data

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'student',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active);

-- Constraints
ALTER TABLE users ADD CONSTRAINT chk_users_role 
CHECK (role IN ('student', 'instructor', 'admin'));

-- Update trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Update trigger
CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

#### **Course Service Database (`course_db`)**

Create `migrations/course/001_create_courses_table.sql`:

```sql
-- Course Service Database: course_db
-- Contains ONLY course-related data

CREATE TABLE IF NOT EXISTS courses (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    instructor_id INTEGER NOT NULL, -- References user in User Service
    price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    is_published BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS course_offerings (
    id SERIAL PRIMARY KEY,
    course_id INTEGER NOT NULL,
    title VARCHAR(255) NOT NULL,
    instructor_id INTEGER NOT NULL, -- References user in User Service
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date TIMESTAMP WITH TIME ZONE NOT NULL,
    max_capacity INTEGER NOT NULL DEFAULT 30,
    current_enrollments INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS course_modules (
    id SERIAL PRIMARY KEY,
    course_id INTEGER NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    order_index INTEGER NOT NULL DEFAULT 0,
    is_published BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_courses_instructor_id ON courses(instructor_id);
CREATE INDEX IF NOT EXISTS idx_courses_is_published ON courses(is_published);
CREATE INDEX IF NOT EXISTS idx_offerings_course_id ON course_offerings(course_id);
CREATE INDEX IF NOT EXISTS idx_offerings_instructor_id ON course_offerings(instructor_id);
CREATE INDEX IF NOT EXISTS idx_modules_course_id ON course_modules(course_id);

-- Constraints
ALTER TABLE courses ADD CONSTRAINT chk_courses_price CHECK (price >= 0);
ALTER TABLE course_offerings ADD CONSTRAINT chk_offerings_capacity CHECK (max_capacity > 0);
ALTER TABLE course_offerings ADD CONSTRAINT chk_offerings_enrollments CHECK (current_enrollments >= 0);

-- Triggers
CREATE TRIGGER update_courses_updated_at 
    BEFORE UPDATE ON courses 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_offerings_updated_at 
    BEFORE UPDATE ON course_offerings 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_modules_updated_at 
    BEFORE UPDATE ON course_modules 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

#### **Enrollment Service Database (`enrollment_db`)**

Create `migrations/enrollment/001_create_enrollments_table.sql`:

```sql
-- Enrollment Service Database: enrollment_db
-- Contains ONLY enrollment-related data

CREATE TABLE IF NOT EXISTS enrollments (
    id SERIAL PRIMARY KEY,
    student_id INTEGER NOT NULL, -- References user in User Service
    course_id INTEGER NOT NULL,  -- References course in Course Service
    offering_id INTEGER,         -- References offering in Course Service
    enrolled_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    progress DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS enrollment_analytics (
    id SERIAL PRIMARY KEY,
    enrollment_id INTEGER NOT NULL,
    student_id INTEGER NOT NULL,
    course_id INTEGER NOT NULL,
    progress DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    time_spent INTEGER NOT NULL DEFAULT 0, -- in minutes
    last_accessed TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    completion_date TIMESTAMP WITH TIME ZONE,
    final_grade DECIMAL(5,2),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_enrollments_student_id ON enrollments(student_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_course_id ON enrollments(course_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_offering_id ON enrollments(offering_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_is_active ON enrollments(is_active);
CREATE INDEX IF NOT EXISTS idx_analytics_enrollment_id ON enrollment_analytics(enrollment_id);
CREATE INDEX IF NOT EXISTS idx_analytics_student_id ON enrollment_analytics(student_id);

-- Constraints
ALTER TABLE enrollments ADD CONSTRAINT chk_enrollments_progress 
CHECK (progress >= 0 AND progress <= 100);

ALTER TABLE enrollments ADD CONSTRAINT uq_enrollments_student_course 
UNIQUE (student_id, course_id);

ALTER TABLE enrollment_analytics ADD CONSTRAINT chk_analytics_progress 
CHECK (progress >= 0 AND progress <= 100);

-- Triggers
CREATE TRIGGER update_enrollments_updated_at 
    BEFORE UPDATE ON enrollments 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_analytics_updated_at 
    BEFORE UPDATE ON enrollment_analytics 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

#### **Content Service Database (`content_db`)**

Create `migrations/content/001_create_content_table.sql`:

```sql
-- Content Service Database: content_db
-- Contains ONLY content-related data

CREATE TABLE IF NOT EXISTS content (
    id SERIAL PRIMARY KEY,
    course_id INTEGER NOT NULL, -- References course in Course Service
    module_id INTEGER,          -- References module in Course Service
    title VARCHAR(255) NOT NULL,
    description TEXT,
    content_type VARCHAR(50) NOT NULL, -- video, document, quiz, etc.
    file_path VARCHAR(500),
    file_size BIGINT,
    duration INTEGER, -- in seconds
    order_index INTEGER NOT NULL DEFAULT 0,
    is_published BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS content_metadata (
    id SERIAL PRIMARY KEY,
    content_id INTEGER NOT NULL,
    key VARCHAR(100) NOT NULL,
    value TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_content_course_id ON content(course_id);
CREATE INDEX IF NOT EXISTS idx_content_module_id ON content(module_id);
CREATE INDEX IF NOT EXISTS idx_content_type ON content(content_type);
CREATE INDEX IF NOT EXISTS idx_content_is_published ON content(is_published);
CREATE INDEX IF NOT EXISTS idx_metadata_content_id ON content_metadata(content_id);

-- Constraints
ALTER TABLE content ADD CONSTRAINT chk_content_duration CHECK (duration >= 0);
ALTER TABLE content ADD CONSTRAINT chk_content_order_index CHECK (order_index >= 0);
ALTER TABLE content ADD CONSTRAINT chk_content_type 
CHECK (content_type IN ('video', 'document', 'quiz', 'assignment', 'text'));

-- Triggers
CREATE TRIGGER update_content_updated_at 
    BEFORE UPDATE ON content 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

#### **Virtual Classroom Service Database (`classroom_db`)**

Create `migrations/classroom/001_create_classrooms_table.sql`:

```sql
-- Virtual Classroom Service Database: classroom_db
-- Contains ONLY classroom-related data

CREATE TABLE IF NOT EXISTS virtual_classrooms (
    id SERIAL PRIMARY KEY,
    course_id INTEGER NOT NULL, -- References course in Course Service
    instructor_id INTEGER NOT NULL, -- References user in User Service
    title VARCHAR(255) NOT NULL,
    description TEXT,
    scheduled_start TIMESTAMP WITH TIME ZONE NOT NULL,
    scheduled_end TIMESTAMP WITH TIME ZONE NOT NULL,
    max_participants INTEGER NOT NULL DEFAULT 30,
    current_participants INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'scheduled', -- scheduled, active, ended, cancelled
    meeting_url VARCHAR(500),
    recording_url VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS classroom_attendance (
    id SERIAL PRIMARY KEY,
    classroom_id INTEGER NOT NULL,
    student_id INTEGER NOT NULL, -- References user in User Service
    joined_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    left_at TIMESTAMP WITH TIME ZONE,
    duration_minutes INTEGER,
    participation_score INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_classrooms_course_id ON virtual_classrooms(course_id);
CREATE INDEX IF NOT EXISTS idx_classrooms_instructor_id ON virtual_classrooms(instructor_id);
CREATE INDEX IF NOT EXISTS idx_classrooms_status ON virtual_classrooms(status);
CREATE INDEX IF NOT EXISTS idx_attendance_classroom_id ON classroom_attendance(classroom_id);
CREATE INDEX IF NOT EXISTS idx_attendance_student_id ON classroom_attendance(student_id);

-- Constraints
ALTER TABLE virtual_classrooms ADD CONSTRAINT chk_classrooms_participants 
CHECK (max_participants > 0 AND current_participants >= 0);

ALTER TABLE virtual_classrooms ADD CONSTRAINT chk_classrooms_status 
CHECK (status IN ('scheduled', 'active', 'ended', 'cancelled'));

ALTER TABLE classroom_attendance ADD CONSTRAINT chk_attendance_duration 
CHECK (duration_minutes >= 0);

-- Triggers
CREATE TRIGGER update_classrooms_updated_at 
    BEFORE UPDATE ON virtual_classrooms 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

#### **Notification Service Database (`notification_db`)**

Create `migrations/notification/001_create_notifications_table.sql`:

```sql
-- Notification Service Database: notification_db
-- Contains ONLY notification-related data

CREATE TABLE IF NOT EXISTS notifications (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- References user in User Service
    type VARCHAR(50) NOT NULL, -- email, sms, push, in_app
    subject VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, sent, delivered, failed
    sent_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    failure_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS notification_templates (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    type VARCHAR(50) NOT NULL,
    subject_template TEXT NOT NULL,
    message_template TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS notification_preferences (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- References user in User Service
    email_enabled BOOLEAN NOT NULL DEFAULT true,
    sms_enabled BOOLEAN NOT NULL DEFAULT false,
    push_enabled BOOLEAN NOT NULL DEFAULT true,
    in_app_enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications(type);
CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications(status);
CREATE INDEX IF NOT EXISTS idx_templates_name ON notification_templates(name);
CREATE INDEX IF NOT EXISTS idx_preferences_user_id ON notification_preferences(user_id);

-- Constraints
ALTER TABLE notifications ADD CONSTRAINT chk_notifications_type 
CHECK (type IN ('email', 'sms', 'push', 'in_app'));

ALTER TABLE notifications ADD CONSTRAINT chk_notifications_status 
CHECK (status IN ('pending', 'sent', 'delivered', 'failed'));

-- Triggers
CREATE TRIGGER update_notifications_updated_at 
    BEFORE UPDATE ON notifications 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_templates_updated_at 
    BEFORE UPDATE ON notification_templates 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_preferences_updated_at 
    BEFORE UPDATE ON notification_preferences 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

### **Step 2: Update Docker Compose Configuration**

Update `docker-compose.yml`:

```yaml
version: '3.8'

services:
  # User Service Database
  postgres-user:
    image: postgres:15-alpine
    container_name: lms-postgres-user
    environment:
      POSTGRES_DB: user_db
      POSTGRES_USER: user_user
      POSTGRES_PASSWORD: user_password
    ports:
      - "5432:5432"
    volumes:
      - user_data:/var/lib/postgresql/data
      - ./migrations/user:/docker-entrypoint-initdb.d
    networks:
      - lms-network

  # Course Service Database
  postgres-course:
    image: postgres:15-alpine
    container_name: lms-postgres-course
    environment:
      POSTGRES_DB: course_db
      POSTGRES_USER: course_user
      POSTGRES_PASSWORD: course_password
    ports:
      - "5433:5432"
    volumes:
      - course_data:/var/lib/postgresql/data
      - ./migrations/course:/docker-entrypoint-initdb.d
    networks:
      - lms-network

  # Enrollment Service Database
  postgres-enrollment:
    image: postgres:15-alpine
    container_name: lms-postgres-enrollment
    environment:
      POSTGRES_DB: enrollment_db
      POSTGRES_USER: enrollment_user
      POSTGRES_PASSWORD: enrollment_password
    ports:
      - "5434:5432"
    volumes:
      - enrollment_data:/var/lib/postgresql/data
      - ./migrations/enrollment:/docker-entrypoint-initdb.d
    networks:
      - lms-network

  # Content Service Database
  postgres-content:
    image: postgres:15-alpine
    container_name: lms-postgres-content
    environment:
      POSTGRES_DB: content_db
      POSTGRES_USER: content_user
      POSTGRES_PASSWORD: content_password
    ports:
      - "5435:5432"
    volumes:
      - content_data:/var/lib/postgresql/data
      - ./migrations/content:/docker-entrypoint-initdb.d
    networks:
      - lms-network

  # Virtual Classroom Service Database
  postgres-classroom:
    image: postgres:15-alpine
    container_name: lms-postgres-classroom
    environment:
      POSTGRES_DB: classroom_db
      POSTGRES_USER: classroom_user
      POSTGRES_PASSWORD: classroom_password
    ports:
      - "5436:5432"
    volumes:
      - classroom_data:/var/lib/postgresql/data
      - ./migrations/classroom:/docker-entrypoint-initdb.d
    networks:
      - lms-network

  # Notification Service Database
  postgres-notification:
    image: postgres:15-alpine
    container_name: lms-postgres-notification
    environment:
      POSTGRES_DB: notification_db
      POSTGRES_USER: notification_user
      POSTGRES_PASSWORD: notification_password
    ports:
      - "5437:5432"
    volumes:
      - notification_data:/var/lib/postgresql/data
      - ./migrations/notification:/docker-entrypoint-initdb.d
    networks:
      - lms-network

  # User Service
  user-service:
    build: .
    container_name: lms-user
    command: ["./user"]
    environment:
      DB_HOST: postgres-user
      DB_PORT: 5432
      DB_USER: user_user
      DB_PASSWORD: user_password
      DB_NAME: user_db
      USER_PORT: 8082
    ports:
      - "8082:8082"
    depends_on:
      - postgres-user
    networks:
      - lms-network

  # Course Service
  course-service:
    build: .
    container_name: lms-course
    command: ["./course"]
    environment:
      DB_HOST: postgres-course
      DB_PORT: 5432
      DB_USER: course_user
      DB_PASSWORD: course_password
      DB_NAME: course_db
      COURSE_PORT: 8083
    ports:
      - "8083:8083"
    depends_on:
      - postgres-course
    networks:
      - lms-network

  # Enrollment Service
  enrollment-service:
    build: .
    container_name: lms-enrollment
    command: ["./enrollment"]
    environment:
      DB_HOST: postgres-enrollment
      DB_PORT: 5432
      DB_USER: enrollment_user
      DB_PASSWORD: enrollment_password
      DB_NAME: enrollment_db
      ENROLLMENT_PORT: 8084
    ports:
      - "8084:8084"
    depends_on:
      - postgres-enrollment
    networks:
      - lms-network

  # Content Service
  content-service:
    build: .
    container_name: lms-content
    command: ["./content"]
    environment:
      DB_HOST: postgres-content
      DB_PORT: 5432
      DB_USER: content_user
      DB_PASSWORD: content_password
      DB_NAME: content_db
      CONTENT_PORT: 8085
    ports:
      - "8085:8085"
    depends_on:
      - postgres-content
    networks:
      - lms-network

  # Virtual Classroom Service
  classroom-service:
    build: .
    container_name: lms-classroom
    command: ["./classroom"]
    environment:
      DB_HOST: postgres-classroom
      DB_PORT: 5432
      DB_USER: classroom_user
      DB_PASSWORD: classroom_password
      DB_NAME: classroom_db
      CLASSROOM_PORT: 8086
    ports:
      - "8086:8086"
    depends_on:
      - postgres-classroom
    networks:
      - lms-network

  # Notification Service
  notification-service:
    build: .
    container_name: lms-notification
    command: ["./notification"]
    environment:
      DB_HOST: postgres-notification
      DB_PORT: 5432
      DB_USER: notification_user
      DB_PASSWORD: notification_password
      DB_NAME: notification_db
      NOTIFICATION_PORT: 8087
    ports:
      - "8087:8087"
    depends_on:
      - postgres-notification
    networks:
      - lms-network

volumes:
  user_data:
  course_data:
  enrollment_data:
  content_data:
  classroom_data:
  notification_data:

networks:
  lms-network:
    driver: bridge
```

### **Step 3: Update Service Configurations**

#### **User Service Configuration**

Update `cmd/user/main.go`:

```go
func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Load configuration
    cfg := config.Load()
    
    // Connect to User Service database
    dbConfig := database.Config{
        Host:     cfg.Database.Host,
        Port:     cfg.Database.Port,
        User:     cfg.Database.User,
        Password: cfg.Database.Password,
        DBName:   cfg.Database.Name, // user_db
        SSLMode:  "disable",
    }
    
    dbConn, err := database.NewConnection(dbConfig)
    if err != nil {
        log.Fatalf("Failed to connect to user database: %v", err)
    }
    defer dbConn.Close()
    
    // Run user service migrations
    migrator := database.NewMigrator(dbConn.DB)
    if err := migrator.RunMigrations("./migrations/user"); err != nil {
        log.Fatalf("Failed to run user migrations: %v", err)
    }
    
    // Initialize user service components
    userRepo := repository.NewUserRepository(dbConn.DB)
    userService := service.NewUserService(userRepo)
    userHandler := handler.NewUserHandler(userService)
    
    // Start user service
    startUserService(userHandler, cfg)
}
```

#### **Course Service Configuration**

Update `cmd/course/main.go`:

```go
func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Load configuration
    cfg := config.Load()
    
    // Connect to Course Service database
    dbConfig := database.Config{
        Host:     cfg.Database.Host,
        Port:     cfg.Database.Port,
        User:     cfg.Database.User,
        Password: cfg.Database.Password,
        DBName:   cfg.Database.Name, // course_db
        SSLMode:  "disable",
    }
    
    dbConn, err := database.NewConnection(dbConfig)
    if err != nil {
        log.Fatalf("Failed to connect to course database: %v", err)
    }
    defer dbConn.Close()
    
    // Run course service migrations
    migrator := database.NewMigrator(dbConn.DB)
    if err := migrator.RunMigrations("./migrations/course"); err != nil {
        log.Fatalf("Failed to run course migrations: %v", err)
    }
    
    // Initialize course service components
    courseRepo := repository.NewCourseRepository(dbConn.DB)
    courseService := service.NewCourseService(courseRepo)
    courseHandler := handler.NewCourseHandler(courseService)
    
    // Start course service
    startCourseService(courseHandler, cfg)
}
```

### **Step 4: Implement Service Communication**

#### **HTTP Client for Service Communication**

Create `internal/shared/clients/user_client.go`:

```go
package clients

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

type UserClient struct {
    baseURL    string
    httpClient *http.Client
}

type User struct {
    ID        int    `json:"id"`
    Email     string `json:"email"`
    Username  string `json:"username"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Role      string `json:"role"`
    IsActive  bool   `json:"is_active"`
}

func NewUserClient(baseURL string) *UserClient {
    return &UserClient{
        baseURL: baseURL,
        httpClient: &http.Client{
            Timeout: 5 * time.Second,
        },
    }
}

func (c *UserClient) GetUser(userID int) (*User, error) {
    url := fmt.Sprintf("%s/api/v1/users/%d", c.baseURL, userID)
    
    resp, err := c.httpClient.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("user not found: %d", resp.StatusCode)
    }
    
    var user User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("failed to decode user: %w", err)
    }
    
    return &user, nil
}

func (c *UserClient) ValidateInstructor(instructorID int) error {
    user, err := c.GetUser(instructorID)
    if err != nil {
        return err
    }
    
    if user.Role != "instructor" {
        return fmt.Errorf("user is not an instructor")
    }
    
    if !user.IsActive {
        return fmt.Errorf("instructor account is not active")
    }
    
    return nil
}
```

#### **Course Service with User Validation**

Update `internal/course/service/course_service.go`:

```go
package service

import (
    "fmt"
    "microservice-lms-learning/internal/shared/clients"
    "microservice-lms-learning/internal/shared/models"
    "microservice-lms-learning/internal/course/repository"
)

type CourseService struct {
    courseRepo    *repository.CourseRepository
    userClient    *clients.UserClient
}

func NewCourseService(courseRepo *repository.CourseRepository, userClient *clients.UserClient) *CourseService {
    return &CourseService{
        courseRepo: courseRepo,
        userClient: userClient,
    }
}

func (s *CourseService) CreateCourse(course *models.Course) error {
    // Validate instructor exists and is active
    if err := s.userClient.ValidateInstructor(course.InstructorID); err != nil {
        return fmt.Errorf("instructor validation failed: %w", err)
    }
    
    // Create course in course database
    return s.courseRepo.Create(course)
}

func (s *CourseService) GetCourse(id int) (*models.Course, error) {
    return s.courseRepo.GetByID(id)
}

func (s *CourseService) UpdateCourse(course *models.Course) error {
    // Validate instructor if changed
    if err := s.userClient.ValidateInstructor(course.InstructorID); err != nil {
        return fmt.Errorf("instructor validation failed: %w", err)
    }
    
    return s.courseRepo.Update(course)
}
```

### **Step 5: Implement Event-Driven Communication**

#### **Event Publisher**

Create `internal/shared/events/publisher.go`:

```go
package events

import (
    "encoding/json"
    "fmt"
    "time"
)

type Event struct {
    EventType string      `json:"event_type"`
    EventID   string      `json:"event_id"`
    Timestamp string      `json:"timestamp"`
    Source    string      `json:"source"`
    Version   string      `json:"version"`
    Data      interface{} `json:"data"`
}

type Publisher struct {
    redisClient *redis.Client
}

func NewPublisher(redisClient *redis.Client) *Publisher {
    return &Publisher{
        redisClient: redisClient,
    }
}

func (p *Publisher) PublishEvent(eventType string, source string, data interface{}) error {
    event := Event{
        EventType: eventType,
        EventID:   generateEventID(),
        Timestamp: time.Now().UTC().Format(time.RFC3339),
        Source:    source,
        Version:   "1.0",
        Data:      data,
    }
    
    eventJSON, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    return p.redisClient.Publish(context.Background(), "events", eventJSON).Err()
}

func generateEventID() string {
    return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}
```

#### **Event Consumer**

Create `internal/shared/events/consumer.go`:

```go
package events

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
)

type Consumer struct {
    redisClient *redis.Client
    handlers    map[string]EventHandler
}

type EventHandler func(data interface{}) error

func NewConsumer(redisClient *redis.Client) *Consumer {
    return &Consumer{
        redisClient: redisClient,
        handlers:    make(map[string]EventHandler),
    }
}

func (c *Consumer) RegisterHandler(eventType string, handler EventHandler) {
    c.handlers[eventType] = handler
}

func (c *Consumer) StartConsuming() {
    pubsub := c.redisClient.Subscribe(context.Background(), "events")
    defer pubsub.Close()
    
    for {
        msg, err := pubsub.ReceiveMessage(context.Background())
        if err != nil {
            log.Printf("Error receiving message: %v", err)
            continue
        }
        
        var event Event
        if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
            log.Printf("Error unmarshaling event: %v", err)
            continue
        }
        
        if handler, exists := c.handlers[event.EventType]; exists {
            if err := handler(event.Data); err != nil {
                log.Printf("Error handling event %s: %v", event.EventType, err)
            }
        }
    }
}
```

## 🎯 **Benefits of Database per Service**

### **1. True Microservice Independence**
- ✅ Each service owns its data completely
- ✅ Independent database schema evolution
- ✅ Technology diversity (different databases per service)
- ✅ Independent scaling and optimization

### **2. Data Ownership**
- ✅ Clear data boundaries
- ✅ Service-specific optimizations
- ✅ Independent backup and recovery
- ✅ Data privacy and security

### **3. Fault Isolation**
- ✅ Database failures don't affect other services
- ✅ Independent recovery procedures
- ✅ Service-specific monitoring

### **4. Team Autonomy**
- ✅ Independent development teams
- ✅ Service-specific database expertise
- ✅ Faster development cycles

## 🚀 **Migration Strategy**

### **Phase 1: Database Separation**
1. Create separate databases for each service
2. Move service-specific tables to their databases
3. Update service configurations

### **Phase 2: Event Implementation**
1. Implement event publishing in each service
2. Add event consumption for cross-service data
3. Implement data synchronization

### **Phase 3: Service Communication**
1. Add HTTP clients for real-time validation
2. Implement caching strategies
3. Add circuit breakers and retry logic

This implementation ensures true microservice independence while maintaining data consistency through events and service communication patterns.
