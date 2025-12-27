# 🗄️ Microservice Database Migrations

## 📋 Database per Service Implementation

This document provides the complete database migrations for each microservice, implementing the "Database per Service" pattern.

## 🏗️ Service Database Structure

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
└─────────────┘ └─────────────┘ └─────────────┘
```

## 1. 🧑‍💼 User Service Database

### Database: `user_service_db`

```sql
-- migrations/user_service/001_create_users_table.sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'student',
    phone VARCHAR(20),
    profile_picture VARCHAR(500),
    bio TEXT,
    date_of_birth DATE,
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

-- Triggers
CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/user_service/002_create_student_profiles_table.sql
CREATE TABLE IF NOT EXISTS student_profiles (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    enrollment_date DATE NOT NULL,
    level VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_student_profiles_user_id ON student_profiles(user_id);
CREATE INDEX IF NOT EXISTS idx_student_profiles_level ON student_profiles(level);

-- Triggers
CREATE TRIGGER update_student_profiles_updated_at 
    BEFORE UPDATE ON student_profiles 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/user_service/003_create_instructor_profiles_table.sql
CREATE TABLE IF NOT EXISTS instructor_profiles (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hire_date DATE NOT NULL,
    expertise TEXT[],
    qualifications TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_instructor_profiles_user_id ON instructor_profiles(user_id);
CREATE INDEX IF NOT EXISTS idx_instructor_profiles_hire_date ON instructor_profiles(hire_date);

-- Triggers
CREATE TRIGGER update_instructor_profiles_updated_at 
    BEFORE UPDATE ON instructor_profiles 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

## 2. 📚 Course Service Database

### Database: `course_service_db`

```sql
-- migrations/course_service/001_create_courses_table.sql
CREATE TABLE IF NOT EXISTS courses (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    level VARCHAR(50),
    thumbnail VARCHAR(500),
    duration_weeks INTEGER NOT NULL DEFAULT 0,
    learning_outcomes TEXT[],
    instructor_id INTEGER NOT NULL, -- Reference to User Service
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_courses_instructor_id ON courses(instructor_id);
CREATE INDEX IF NOT EXISTS idx_courses_status ON courses(status);
CREATE INDEX IF NOT EXISTS idx_courses_level ON courses(level);
CREATE INDEX IF NOT EXISTS idx_courses_name ON courses(name);

-- Constraints
ALTER TABLE courses ADD CONSTRAINT chk_courses_price CHECK (price >= 0);
ALTER TABLE courses ADD CONSTRAINT chk_courses_status 
CHECK (status IN ('draft', 'published', 'archived'));
ALTER TABLE courses ADD CONSTRAINT chk_courses_duration_weeks 
CHECK (duration_weeks >= 0);

-- Triggers
CREATE TRIGGER update_courses_updated_at 
    BEFORE UPDATE ON courses 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/course_service/002_create_course_offerings_table.sql
CREATE TABLE IF NOT EXISTS course_offerings (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    capacity INTEGER NOT NULL DEFAULT 0,
    meeting_days VARCHAR(100),
    meeting_time TIME,
    delivery_format VARCHAR(50) NOT NULL DEFAULT 'online',
    status VARCHAR(20) NOT NULL DEFAULT 'scheduled',
    course_id INTEGER NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    instructor_id INTEGER NOT NULL, -- Reference to User Service
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_course_offerings_course_id ON course_offerings(course_id);
CREATE INDEX IF NOT EXISTS idx_course_offerings_instructor_id ON course_offerings(instructor_id);
CREATE INDEX IF NOT EXISTS idx_course_offerings_status ON course_offerings(status);
CREATE INDEX IF NOT EXISTS idx_course_offerings_start_date ON course_offerings(start_date);

-- Constraints
ALTER TABLE course_offerings ADD CONSTRAINT chk_course_offerings_capacity 
CHECK (capacity >= 0);
ALTER TABLE course_offerings ADD CONSTRAINT chk_course_offerings_dates 
CHECK (end_date >= start_date);
ALTER TABLE course_offerings ADD CONSTRAINT chk_course_offerings_status 
CHECK (status IN ('scheduled', 'ongoing', 'completed', 'cancelled'));
ALTER TABLE course_offerings ADD CONSTRAINT chk_course_offerings_delivery_format 
CHECK (delivery_format IN ('online', 'in-person', 'hybrid'));

-- Triggers
CREATE TRIGGER update_course_offerings_updated_at 
    BEFORE UPDATE ON course_offerings 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/course_service/003_create_course_modules_table.sql
CREATE TABLE IF NOT EXISTS course_modules (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    course_id INTEGER NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_course_modules_course_id ON course_modules(course_id);
CREATE INDEX IF NOT EXISTS idx_course_modules_name ON course_modules(name);

-- Triggers
CREATE TRIGGER update_course_modules_updated_at 
    BEFORE UPDATE ON course_modules 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/course_service/004_create_categories_table.sql
CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_categories_name ON categories(name);

-- Triggers
CREATE TRIGGER update_categories_updated_at 
    BEFORE UPDATE ON categories 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/course_service/005_create_course_categories_table.sql
CREATE TABLE IF NOT EXISTS course_categories (
    course_id INTEGER NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (course_id, category_id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_course_categories_course_id ON course_categories(course_id);
CREATE INDEX IF NOT EXISTS idx_course_categories_category_id ON course_categories(category_id);
```

```sql
-- migrations/course_service/006_create_course_prerequisites_table.sql
CREATE TABLE IF NOT EXISTS course_prerequisites (
    course_id INTEGER NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    prerequisite_course_id INTEGER NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (course_id, prerequisite_course_id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_course_prerequisites_course_id ON course_prerequisites(course_id);
CREATE INDEX IF NOT EXISTS idx_course_prerequisites_prerequisite_id ON course_prerequisites(prerequisite_course_id);

-- Constraints
ALTER TABLE course_prerequisites ADD CONSTRAINT chk_course_prerequisites_no_self_reference 
CHECK (course_id != prerequisite_course_id);
```

## 3. 🎓 Enrollment Service Database

### Database: `enrollment_service_db`

```sql
-- migrations/enrollment_service/001_create_enrollments_table.sql
CREATE TABLE IF NOT EXISTS enrollments (
    id SERIAL PRIMARY KEY,
    student_id INTEGER NOT NULL, -- Reference to User Service
    course_offering_id INTEGER NOT NULL, -- Reference to Course Service
    enrollment_date TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(20) NOT NULL DEFAULT 'enrolled',
    completion_date TIMESTAMP WITH TIME ZONE,
    grade DECIMAL(5,2),
    progress_percentage DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_enrollments_student_id ON enrollments(student_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_course_offering_id ON enrollments(course_offering_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_status ON enrollments(status);
CREATE INDEX IF NOT EXISTS idx_enrollments_enrollment_date ON enrollments(enrollment_date);

-- Constraints
ALTER TABLE enrollments ADD CONSTRAINT chk_enrollments_progress 
CHECK (progress_percentage >= 0 AND progress_percentage <= 100);
ALTER TABLE enrollments ADD CONSTRAINT chk_enrollments_grade 
CHECK (grade IS NULL OR (grade >= 0 AND grade <= 100));
ALTER TABLE enrollments ADD CONSTRAINT chk_enrollments_status 
CHECK (status IN ('enrolled', 'completed', 'dropped', 'suspended'));

-- Unique constraint to prevent duplicate enrollments
ALTER TABLE enrollments ADD CONSTRAINT uq_enrollments_student_course_offering 
UNIQUE (student_id, course_offering_id);

-- Triggers
CREATE TRIGGER update_enrollments_updated_at 
    BEFORE UPDATE ON enrollments 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/enrollment_service/002_create_enrollment_analytics_table.sql
CREATE TABLE IF NOT EXISTS enrollment_analytics (
    id SERIAL PRIMARY KEY,
    enrollment_id INTEGER NOT NULL REFERENCES enrollments(id) ON DELETE CASCADE,
    last_accessed TIMESTAMP WITH TIME ZONE,
    time_spent_minutes INTEGER DEFAULT 0,
    lessons_completed INTEGER DEFAULT 0,
    quiz_scores JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_enrollment_analytics_enrollment_id ON enrollment_analytics(enrollment_id);
CREATE INDEX IF NOT EXISTS idx_enrollment_analytics_last_accessed ON enrollment_analytics(last_accessed);
CREATE INDEX IF NOT EXISTS idx_enrollment_analytics_time_spent ON enrollment_analytics(time_spent_minutes);

-- Constraints
ALTER TABLE enrollment_analytics ADD CONSTRAINT chk_enrollment_analytics_time_spent 
CHECK (time_spent_minutes >= 0);
ALTER TABLE enrollment_analytics ADD CONSTRAINT chk_enrollment_analytics_lessons_completed 
CHECK (lessons_completed >= 0);

-- Triggers
CREATE TRIGGER update_enrollment_analytics_updated_at 
    BEFORE UPDATE ON enrollment_analytics 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

## 4. 📄 Content Service Database

### Database: `content_service_db`

```sql
-- migrations/content_service/001_create_content_table.sql
CREATE TABLE IF NOT EXISTS content (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    content_type VARCHAR(50) NOT NULL,
    file_path VARCHAR(500),
    external_url VARCHAR(500),
    text_content TEXT,
    is_published BOOLEAN NOT NULL DEFAULT false,
    publish_date TIMESTAMP WITH TIME ZONE,
    sequence INTEGER NOT NULL DEFAULT 0,
    description TEXT,
    course_module_id INTEGER, -- Reference to Course Service
    course_offering_id INTEGER, -- Reference to Course Service
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_content_course_module_id ON content(course_module_id);
CREATE INDEX IF NOT EXISTS idx_content_course_offering_id ON content(course_offering_id);
CREATE INDEX IF NOT EXISTS idx_content_content_type ON content(content_type);
CREATE INDEX IF NOT EXISTS idx_content_is_published ON content(is_published);
CREATE INDEX IF NOT EXISTS idx_content_sequence ON content(course_module_id, sequence);

-- Constraints
ALTER TABLE content ADD CONSTRAINT chk_content_content_type 
CHECK (content_type IN ('video', 'document', 'text', 'quiz', 'assignment'));
ALTER TABLE content ADD CONSTRAINT chk_content_sequence 
CHECK (sequence >= 0);
ALTER TABLE content ADD CONSTRAINT chk_content_has_content 
CHECK (
    (file_path IS NOT NULL) OR 
    (external_url IS NOT NULL) OR 
    (text_content IS NOT NULL)
);

-- Triggers
CREATE TRIGGER update_content_updated_at 
    BEFORE UPDATE ON content 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/content_service/002_create_content_metadata_table.sql
CREATE TABLE IF NOT EXISTS content_metadata (
    id SERIAL PRIMARY KEY,
    content_id INTEGER NOT NULL REFERENCES content(id) ON DELETE CASCADE,
    file_size BIGINT,
    duration_seconds INTEGER,
    resolution VARCHAR(20),
    format VARCHAR(20),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_content_metadata_content_id ON content_metadata(content_id);
CREATE INDEX IF NOT EXISTS idx_content_metadata_format ON content_metadata(format);

-- Constraints
ALTER TABLE content_metadata ADD CONSTRAINT chk_content_metadata_file_size 
CHECK (file_size IS NULL OR file_size >= 0);
ALTER TABLE content_metadata ADD CONSTRAINT chk_content_metadata_duration 
CHECK (duration_seconds IS NULL OR duration_seconds >= 0);

-- Triggers
CREATE TRIGGER update_content_metadata_updated_at 
    BEFORE UPDATE ON content_metadata 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

## 5. 🎥 Virtual Classroom Service Database

### Database: `virtual_classroom_service_db`

```sql
-- migrations/virtual_classroom_service/001_create_virtual_classrooms_table.sql
CREATE TABLE IF NOT EXISTS virtual_classrooms (
    id SERIAL PRIMARY KEY,
    session_title VARCHAR(255) NOT NULL,
    session_date DATE NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    meeting_url VARCHAR(500),
    recording_url VARCHAR(500),
    notes TEXT,
    is_recurring BOOLEAN NOT NULL DEFAULT false,
    recurrence_pattern VARCHAR(100),
    course_offering_id INTEGER NOT NULL, -- Reference to Course Service
    instructor_id INTEGER NOT NULL, -- Reference to User Service
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_virtual_classrooms_course_offering_id ON virtual_classrooms(course_offering_id);
CREATE INDEX IF NOT EXISTS idx_virtual_classrooms_instructor_id ON virtual_classrooms(instructor_id);
CREATE INDEX IF NOT EXISTS idx_virtual_classrooms_session_date ON virtual_classrooms(session_date);
CREATE INDEX IF NOT EXISTS idx_virtual_classrooms_is_recurring ON virtual_classrooms(is_recurring);

-- Constraints
ALTER TABLE virtual_classrooms ADD CONSTRAINT chk_virtual_classrooms_time 
CHECK (end_time > start_time);

-- Triggers
CREATE TRIGGER update_virtual_classrooms_updated_at 
    BEFORE UPDATE ON virtual_classrooms 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/virtual_classroom_service/002_create_classroom_attendance_table.sql
CREATE TABLE IF NOT EXISTS classroom_attendance (
    id SERIAL PRIMARY KEY,
    classroom_id INTEGER NOT NULL REFERENCES virtual_classrooms(id) ON DELETE CASCADE,
    student_id INTEGER NOT NULL, -- Reference to User Service
    joined_at TIMESTAMP WITH TIME ZONE,
    left_at TIMESTAMP WITH TIME ZONE,
    duration_minutes INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_classroom_attendance_classroom_id ON classroom_attendance(classroom_id);
CREATE INDEX IF NOT EXISTS idx_classroom_attendance_student_id ON classroom_attendance(student_id);
CREATE INDEX IF NOT EXISTS idx_classroom_attendance_joined_at ON classroom_attendance(joined_at);

-- Constraints
ALTER TABLE classroom_attendance ADD CONSTRAINT chk_classroom_attendance_duration 
CHECK (duration_minutes >= 0);
ALTER TABLE classroom_attendance ADD CONSTRAINT chk_classroom_attendance_time 
CHECK (left_at IS NULL OR left_at >= joined_at);

-- Unique constraint to prevent duplicate attendance records
ALTER TABLE classroom_attendance ADD CONSTRAINT uq_classroom_attendance_student_classroom 
UNIQUE (classroom_id, student_id);

-- Triggers
CREATE TRIGGER update_classroom_attendance_updated_at 
    BEFORE UPDATE ON classroom_attendance 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

## 6. 🔔 Notification Service Database

### Database: `notification_service_db`

```sql
-- migrations/notification_service/001_create_notifications_table.sql
CREATE TABLE IF NOT EXISTS notifications (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL, -- Reference to User Service
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    notification_type VARCHAR(50) NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT false,
    sent_at TIMESTAMP WITH TIME ZONE,
    read_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_notification_type ON notifications(notification_type);
CREATE INDEX IF NOT EXISTS idx_notifications_is_read ON notifications(is_read);
CREATE INDEX IF NOT EXISTS idx_notifications_sent_at ON notifications(sent_at);

-- Constraints
ALTER TABLE notifications ADD CONSTRAINT chk_notifications_type 
CHECK (notification_type IN ('email', 'sms', 'push', 'in_app'));

-- Triggers
CREATE TRIGGER update_notifications_updated_at 
    BEFORE UPDATE ON notifications 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

```sql
-- migrations/notification_service/002_create_notification_templates_table.sql
CREATE TABLE IF NOT EXISTS notification_templates (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    subject VARCHAR(255),
    body TEXT NOT NULL,
    notification_type VARCHAR(50) NOT NULL,
    variables JSONB,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_notification_templates_name ON notification_templates(name);
CREATE INDEX IF NOT EXISTS idx_notification_templates_type ON notification_templates(notification_type);
CREATE INDEX IF NOT EXISTS idx_notification_templates_is_active ON notification_templates(is_active);

-- Constraints
ALTER TABLE notification_templates ADD CONSTRAINT chk_notification_templates_type 
CHECK (notification_type IN ('email', 'sms', 'push', 'in_app'));

-- Triggers
CREATE TRIGGER update_notification_templates_updated_at 
    BEFORE UPDATE ON notification_templates 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

## 🔧 Common Functions and Triggers

### Update Timestamp Function

```sql
-- This function should be created in each database
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';
```

## 🚀 Database Setup Scripts

### Create Databases Script

```bash
#!/bin/bash
# scripts/create-microservice-databases.sh

# Create databases for each service
createdb user_service_db
createdb course_service_db
createdb enrollment_service_db
createdb content_service_db
createdb virtual_classroom_service_db
createdb notification_service_db

echo "✅ All microservice databases created successfully!"
```

### Run Migrations Script

```bash
#!/bin/bash
# scripts/run-microservice-migrations.sh

# Run migrations for each service
echo "Running User Service migrations..."
psql -d user_service_db -f migrations/user_service/001_create_users_table.sql
psql -d user_service_db -f migrations/user_service/002_create_student_profiles_table.sql
psql -d user_service_db -f migrations/user_service/003_create_instructor_profiles_table.sql

echo "Running Course Service migrations..."
psql -d course_service_db -f migrations/course_service/001_create_courses_table.sql
psql -d course_service_db -f migrations/course_service/002_create_course_offerings_table.sql
psql -d course_service_db -f migrations/course_service/003_create_course_modules_table.sql
psql -d course_service_db -f migrations/course_service/004_create_categories_table.sql
psql -d course_service_db -f migrations/course_service/005_create_course_categories_table.sql
psql -d course_service_db -f migrations/course_service/006_create_course_prerequisites_table.sql

echo "Running Enrollment Service migrations..."
psql -d enrollment_service_db -f migrations/enrollment_service/001_create_enrollments_table.sql
psql -d enrollment_service_db -f migrations/enrollment_service/002_create_enrollment_analytics_table.sql

echo "Running Content Service migrations..."
psql -d content_service_db -f migrations/content_service/001_create_content_table.sql
psql -d content_service_db -f migrations/content_service/002_create_content_metadata_table.sql

echo "Running Virtual Classroom Service migrations..."
psql -d virtual_classroom_service_db -f migrations/virtual_classroom_service/001_create_virtual_classrooms_table.sql
psql -d virtual_classroom_service_db -f migrations/virtual_classroom_service/002_create_classroom_attendance_table.sql

echo "Running Notification Service migrations..."
psql -d notification_service_db -f migrations/notification_service/001_create_notifications_table.sql
psql -d notification_service_db -f migrations/notification_service/002_create_notification_templates_table.sql

echo "✅ All microservice migrations completed successfully!"
```

## 📊 Benefits of This Design

### 1. **Service Independence**
- Each service owns its data
- No direct database dependencies
- Independent scaling and deployment

### 2. **Data Consistency**
- Event-driven synchronization
- Saga pattern for transactions
- Eventual consistency model

### 3. **Performance**
- Optimized indexes per service
- Reduced cross-service queries
- Better caching strategies

### 4. **Security**
- Service-specific access controls
- Encrypted inter-service communication
- Audit trails per service

This database design provides a solid foundation for a scalable, maintainable microservice architecture while preserving data integrity and enabling independent service evolution.
