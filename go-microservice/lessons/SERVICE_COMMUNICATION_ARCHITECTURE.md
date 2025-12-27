# 🔄 Service Communication Architecture

## 📋 Overview

This document details the complete service communication patterns, event flows, and inter-service dependencies for the Learning Management System microservices architecture.

## 🎯 Communication Patterns

### **1. Synchronous Communication**
- **HTTP/REST APIs**: Direct service-to-service calls
- **API Gateway**: Centralized request routing
- **Service Discovery**: Dynamic service location

### **2. Asynchronous Communication**
- **Event-Driven**: Redis/Kafka for event messaging
- **Event Sourcing**: State changes captured as events
- **Saga Pattern**: Distributed transaction management

## 🏗️ Service Communication Map

```
┌─────────────────────────────────────────────────────────────────┐
│                    Service Communication Map                   │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   User      │ │   Course    │ │ Enrollment  │
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ 🔄 Events   │ │ 🔄 Events   │ │ 🔄 Events   │
│ 📡 HTTP     │ │ 📡 HTTP     │ │ 📡 HTTP     │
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
│ 🔄 Events   │ │ 🔄 Events   │ │ 🔄 Events   │
│ 📡 HTTP     │ │ 📡 HTTP     │ │ 📡 HTTP     │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🔄 Event-Driven Communication

### **Event Bus Architecture**

```
┌─────────────────────────────────────────────────────────────────┐
│                        Event Bus (Redis/Kafka)                │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   User      │ │   Course    │ │ Enrollment  │
│  Service    │ │  Service    │ │  Service    │
│             │ │             │ │             │
│ 📤 Publishes│ │ 📤 Publishes│ │ 📤 Publishes│
│ 📥 Consumes │ │ 📥 Consumes │ │ 📥 Consumes │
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
│ 📤 Publishes│ │ 📤 Publishes│ │ 📤 Publishes│
│ 📥 Consumes │ │ 📥 Consumes │ │ 📥 Consumes │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 📤 Event Publishing Patterns

### **User Service Events**

#### **1. User Created Event**
```json
{
  "event_type": "user.created",
  "event_id": "evt_123456789",
  "timestamp": "2024-01-15T10:30:00Z",
  "source": "user-service",
  "version": "1.0",
  "data": {
    "user_id": 123,
    "email": "student@example.com",
    "username": "student123",
    "first_name": "John",
    "last_name": "Doe",
    "role": "student",
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

**When Published**: After successful user registration
**Consumers**: 
- Notification Service (welcome email)
- Course Service (instructor validation)
- Enrollment Service (student validation)

#### **2. User Updated Event**
```json
{
  "event_type": "user.updated",
  "event_id": "evt_123456790",
  "timestamp": "2024-01-15T11:00:00Z",
  "source": "user-service",
  "version": "1.0",
  "data": {
    "user_id": 123,
    "email": "student@example.com",
    "username": "student123",
    "first_name": "John",
    "last_name": "Smith",
    "role": "student",
    "is_active": true,
    "updated_at": "2024-01-15T11:00:00Z",
    "changes": ["last_name"]
  }
}
```

**When Published**: After user profile update
**Consumers**: 
- Notification Service (profile update notification)
- Course Service (instructor info update)
- Enrollment Service (student info update)

#### **3. User Activated Event**
```json
{
  "event_type": "user.activated",
  "event_id": "evt_123456791",
  "timestamp": "2024-01-15T12:00:00Z",
  "source": "user-service",
  "version": "1.0",
  "data": {
    "user_id": 123,
    "email": "student@example.com",
    "username": "student123",
    "role": "student",
    "activated_at": "2024-01-15T12:00:00Z"
  }
}
```

**When Published**: After user account activation
**Consumers**: 
- Notification Service (activation confirmation)
- Course Service (instructor validation)
- Enrollment Service (enrollment eligibility)

### **Course Service Events**

#### **1. Course Created Event**
```json
{
  "event_type": "course.created",
  "event_id": "evt_123456792",
  "timestamp": "2024-01-15T13:00:00Z",
  "source": "course-service",
  "version": "1.0",
  "data": {
    "course_id": 456,
    "title": "Introduction to Go Programming",
    "description": "Learn Go programming from scratch",
    "instructor_id": 789,
    "category": "programming",
    "is_published": false,
    "created_at": "2024-01-15T13:00:00Z"
  }
}
```

**When Published**: After course creation
**Consumers**: 
- Notification Service (course creation notification)
- Content Service (content organization)
- Virtual Classroom Service (classroom setup)

#### **2. Course Published Event**
```json
{
  "event_type": "course.published",
  "event_id": "evt_123456793",
  "timestamp": "2024-01-15T14:00:00Z",
  "source": "course-service",
  "version": "1.0",
  "data": {
    "course_id": 456,
    "title": "Introduction to Go Programming",
    "instructor_id": 789,
    "published_at": "2024-01-15T14:00:00Z",
    "enrollment_open": true
  }
}
```

**When Published**: After course publication
**Consumers**: 
- Notification Service (course availability notification)
- Enrollment Service (enrollment eligibility)
- Virtual Classroom Service (classroom availability)

#### **3. Course Offering Created Event**
```json
{
  "event_type": "course.offering.created",
  "event_id": "evt_123456794",
  "timestamp": "2024-01-15T15:00:00Z",
  "source": "course-service",
  "version": "1.0",
  "data": {
    "offering_id": 101,
    "course_id": 456,
    "title": "Introduction to Go Programming",
    "instructor_id": 789,
    "start_date": "2024-02-01T09:00:00Z",
    "end_date": "2024-02-28T17:00:00Z",
    "max_capacity": 30,
    "current_enrollments": 0,
    "created_at": "2024-01-15T15:00:00Z"
  }
}
```

**When Published**: After course offering creation
**Consumers**: 
- Notification Service (offering announcement)
- Enrollment Service (enrollment opening)
- Virtual Classroom Service (classroom scheduling)

### **Enrollment Service Events**

#### **1. Enrollment Created Event**
```json
{
  "event_type": "enrollment.created",
  "event_id": "evt_123456795",
  "timestamp": "2024-01-15T16:00:00Z",
  "source": "enrollment-service",
  "version": "1.0",
  "data": {
    "enrollment_id": 201,
    "student_id": 123,
    "course_id": 456,
    "offering_id": 101,
    "enrolled_at": "2024-01-15T16:00:00Z",
    "status": "active",
    "progress": 0
  }
}
```

**When Published**: After successful enrollment
**Consumers**: 
- Notification Service (enrollment confirmation)
- Course Service (enrollment count update)
- Virtual Classroom Service (classroom access)
- Content Service (content access)

#### **2. Enrollment Progress Updated Event**
```json
{
  "event_type": "enrollment.progress.updated",
  "event_id": "evt_123456796",
  "timestamp": "2024-01-15T17:00:00Z",
  "source": "enrollment-service",
  "version": "1.0",
  "data": {
    "enrollment_id": 201,
    "student_id": 123,
    "course_id": 456,
    "progress": 25,
    "updated_at": "2024-01-15T17:00:00Z",
    "milestone": "module_1_completed"
  }
}
```

**When Published**: After progress update
**Consumers**: 
- Notification Service (progress notification)
- Course Service (progress tracking)
- Virtual Classroom Service (classroom analytics)

#### **3. Enrollment Completed Event**
```json
{
  "event_type": "enrollment.completed",
  "event_id": "evt_123456797",
  "timestamp": "2024-01-15T18:00:00Z",
  "source": "enrollment-service",
  "version": "1.0",
  "data": {
    "enrollment_id": 201,
    "student_id": 123,
    "course_id": 456,
    "completion_date": "2024-01-15T18:00:00Z",
    "final_grade": 85,
    "certificate_eligible": true
  }
}
```

**When Published**: After course completion
**Consumers**: 
- Notification Service (completion notification)
- Course Service (completion statistics)
- Virtual Classroom Service (completion analytics)

### **Content Service Events**

#### **1. Content Created Event**
```json
{
  "event_type": "content.created",
  "event_id": "evt_123456798",
  "timestamp": "2024-01-15T19:00:00Z",
  "source": "content-service",
  "version": "1.0",
  "data": {
    "content_id": 301,
    "title": "Go Basics Video",
    "type": "video",
    "course_id": 456,
    "module_id": 501,
    "file_size": 52428800,
    "duration": 1800,
    "created_at": "2024-01-15T19:00:00Z"
  }
}
```

**When Published**: After content creation
**Consumers**: 
- Notification Service (content availability)
- Course Service (content organization)
- Virtual Classroom Service (content integration)

#### **2. Content Published Event**
```json
{
  "event_type": "content.published",
  "event_id": "evt_123456799",
  "timestamp": "2024-01-15T20:00:00Z",
  "source": "content-service",
  "version": "1.0",
  "data": {
    "content_id": 301,
    "title": "Go Basics Video",
    "course_id": 456,
    "module_id": 501,
    "published_at": "2024-01-15T20:00:00Z",
    "access_level": "enrolled_students"
  }
}
```

**When Published**: After content publication
**Consumers**: 
- Notification Service (content availability notification)
- Enrollment Service (content access)
- Virtual Classroom Service (content integration)

### **Virtual Classroom Service Events**

#### **1. Classroom Session Created Event**
```json
{
  "event_type": "classroom.session.created",
  "event_id": "evt_123456800",
  "timestamp": "2024-01-15T21:00:00Z",
  "source": "virtual-classroom-service",
  "version": "1.0",
  "data": {
    "session_id": 401,
    "course_id": 456,
    "instructor_id": 789,
    "title": "Go Programming Live Session",
    "scheduled_start": "2024-01-20T10:00:00Z",
    "scheduled_end": "2024-01-20T12:00:00Z",
    "max_participants": 30,
    "created_at": "2024-01-15T21:00:00Z"
  }
}
```

**When Published**: After session creation
**Consumers**: 
- Notification Service (session announcement)
- Course Service (session integration)
- Enrollment Service (session access)

#### **2. Classroom Session Started Event**
```json
{
  "event_type": "classroom.session.started",
  "event_id": "evt_123456801",
  "timestamp": "2024-01-20T10:00:00Z",
  "source": "virtual-classroom-service",
  "version": "1.0",
  "data": {
    "session_id": 401,
    "course_id": 456,
    "instructor_id": 789,
    "started_at": "2024-01-20T10:00:00Z",
    "participant_count": 25
  }
}
```

**When Published**: When session starts
**Consumers**: 
- Notification Service (session start notification)
- Course Service (session tracking)
- Enrollment Service (attendance tracking)

#### **3. Classroom Attendance Recorded Event**
```json
{
  "event_type": "classroom.attendance.recorded",
  "event_id": "evt_123456802",
  "timestamp": "2024-01-20T10:30:00Z",
  "source": "virtual-classroom-service",
  "version": "1.0",
  "data": {
    "session_id": 401,
    "student_id": 123,
    "course_id": 456,
    "attendance_time": "2024-01-20T10:30:00Z",
    "duration_minutes": 120,
    "participation_score": 85
  }
}
```

**When Published**: After attendance recording
**Consumers**: 
- Notification Service (attendance notification)
- Course Service (attendance tracking)
- Enrollment Service (progress update)

### **Notification Service Events**

#### **1. Notification Sent Event**
```json
{
  "event_type": "notification.sent",
  "event_id": "evt_123456803",
  "timestamp": "2024-01-15T22:00:00Z",
  "source": "notification-service",
  "version": "1.0",
  "data": {
    "notification_id": 501,
    "user_id": 123,
    "type": "email",
    "subject": "Welcome to LMS",
    "status": "sent",
    "sent_at": "2024-01-15T22:00:00Z"
  }
}
```

**When Published**: After notification delivery
**Consumers**: 
- User Service (notification history)
- Course Service (notification tracking)
- Enrollment Service (notification tracking)

## 📥 Event Consumption Patterns

### **User Service Event Consumption**

**Consumes**: None (Core service)
**Publishes**: 
- `user.created`
- `user.updated`
- `user.activated`
- `user.deactivated`

### **Course Service Event Consumption**

**Consumes**:
- `user.created` → Validate instructor existence
- `user.updated` → Update instructor information
- `user.activated` → Enable instructor functionality

**Publishes**:
- `course.created`
- `course.updated`
- `course.published`
- `course.offering.created`
- `course.offering.updated`

### **Enrollment Service Event Consumption**

**Consumes**:
- `user.created` → Validate student existence
- `user.updated` → Update student information
- `user.activated` → Enable enrollment functionality
- `course.published` → Enable enrollment
- `course.offering.created` → Enable enrollment
- `classroom.attendance.recorded` → Update progress

**Publishes**:
- `enrollment.created`
- `enrollment.updated`
- `enrollment.progress.updated`
- `enrollment.completed`
- `enrollment.cancelled`

### **Content Service Event Consumption**

**Consumes**:
- `course.created` → Organize content
- `course.updated` → Update content organization
- `enrollment.created` → Grant content access
- `enrollment.completed` → Update content analytics

**Publishes**:
- `content.created`
- `content.updated`
- `content.published`
- `content.accessed`

### **Virtual Classroom Service Event Consumption**

**Consumes**:
- `user.created` → Validate instructor/student
- `user.updated` → Update user information
- `course.created` → Organize sessions
- `course.offering.created` → Schedule sessions
- `enrollment.created` → Grant session access
- `enrollment.completed` → Update session analytics

**Publishes**:
- `classroom.session.created`
- `classroom.session.updated`
- `classroom.session.started`
- `classroom.session.ended`
- `classroom.attendance.recorded`
- `classroom.recording.available`

### **Notification Service Event Consumption**

**Consumes**:
- `user.created` → Send welcome notification
- `user.updated` → Send profile update notification
- `user.activated` → Send activation confirmation
- `course.created` → Send course creation notification
- `course.published` → Send course availability notification
- `course.offering.created` → Send offering announcement
- `enrollment.created` → Send enrollment confirmation
- `enrollment.progress.updated` → Send progress notification
- `enrollment.completed` → Send completion notification
- `content.created` → Send content availability notification
- `content.published` → Send content availability notification
- `classroom.session.created` → Send session announcement
- `classroom.session.started` → Send session start notification
- `classroom.attendance.recorded` → Send attendance notification

**Publishes**:
- `notification.sent`
- `notification.delivered`
- `notification.failed`

## 🔄 Service-to-Service HTTP Communication

### **Direct Service Calls**

#### **1. User Service → Course Service**
```
GET /api/v1/users/{user_id}/validate
POST /api/v1/users/{user_id}/instructor-info
```

**When**: Course creation, instructor validation
**Purpose**: Validate instructor existence and get instructor details

#### **2. User Service → Enrollment Service**
```
GET /api/v1/users/{user_id}/validate
POST /api/v1/users/{user_id}/student-info
```

**When**: Enrollment creation, student validation
**Purpose**: Validate student existence and get student details

#### **3. Course Service → Enrollment Service**
```
GET /api/v1/courses/{course_id}/capacity
PUT /api/v1/courses/{course_id}/enrollment-count
```

**When**: Enrollment creation, capacity management
**Purpose**: Check course capacity and update enrollment count

#### **4. Course Service → Content Service**
```
GET /api/v1/courses/{course_id}/content-organization
POST /api/v1/courses/{course_id}/content-structure
```

**When**: Course creation, content organization
**Purpose**: Organize content within course structure

#### **5. Course Service → Virtual Classroom Service**
```
GET /api/v1/courses/{course_id}/session-schedule
POST /api/v1/courses/{course_id}/session-planning
```

**When**: Course offering creation, session planning
**Purpose**: Plan and schedule classroom sessions

#### **6. Enrollment Service → Content Service**
```
GET /api/v1/enrollments/{enrollment_id}/content-access
POST /api/v1/enrollments/{enrollment_id}/content-permissions
```

**When**: Enrollment creation, content access
**Purpose**: Grant content access to enrolled students

#### **7. Enrollment Service → Virtual Classroom Service**
```
GET /api/v1/enrollments/{enrollment_id}/session-access
POST /api/v1/enrollments/{enrollment_id}/session-permissions
```

**When**: Enrollment creation, session access
**Purpose**: Grant session access to enrolled students

## 🔄 Event Flow Examples

### **Example 1: User Registration Flow**

```
1. User Service: user.created event
   ↓
2. Notification Service: Send welcome email
   ↓
3. Course Service: Validate instructor (if role=instructor)
   ↓
4. Enrollment Service: Enable enrollment (if role=student)
```

### **Example 2: Course Enrollment Flow**

```
1. Course Service: course.published event
   ↓
2. Notification Service: Course availability notification
   ↓
3. Enrollment Service: Enable enrollment for course
   ↓
4. User Service: Validate student existence
   ↓
5. Enrollment Service: enrollment.created event
   ↓
6. Content Service: Grant content access
   ↓
7. Virtual Classroom Service: Grant session access
   ↓
8. Notification Service: Send enrollment confirmation
```

### **Example 3: Course Completion Flow**

```
1. Enrollment Service: enrollment.completed event
   ↓
2. Notification Service: Send completion notification
   ↓
3. Course Service: Update completion statistics
   ↓
4. Virtual Classroom Service: Update session analytics
   ↓
5. Content Service: Update content analytics
```

## 🚀 Event Processing Patterns

### **1. Event Sourcing**
- All state changes captured as events
- Event replay for system recovery
- Audit trail for all operations

### **2. CQRS (Command Query Responsibility Segregation)**
- Commands: Write operations
- Queries: Read operations
- Separate read and write models

### **3. Saga Pattern**
- Distributed transaction management
- Compensation for failed operations
- Eventual consistency guarantee

### **4. Circuit Breaker**
- Prevent cascading failures
- Service health monitoring
- Automatic recovery mechanisms

## 📊 Event Monitoring and Analytics

### **Event Metrics**
- Event throughput per service
- Event processing latency
- Event failure rates
- Event replay statistics

### **Business Analytics**
- User registration trends
- Course enrollment patterns
- Content consumption analytics
- Session attendance rates

### **System Health**
- Service availability
- Event processing health
- Database performance
- Network latency

This comprehensive service communication architecture ensures loose coupling, high availability, and eventual consistency across all microservices while maintaining clear event flows and service dependencies.
