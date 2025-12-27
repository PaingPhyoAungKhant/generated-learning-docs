# LMS API Documentation

This document provides comprehensive API documentation for the Learning Management System microservices.

## Base URL

All API endpoints are available through the API Gateway at:
```
http://localhost:8080/api
```

## Authentication

Most endpoints require authentication using JWT tokens. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Response Format

All API responses follow this format:

### Success Response
```json
{
  "message": "Operation successful",
  "data": { ... }
}
```

### Error Response
```json
{
  "error": "Error message",
  "details": "Additional error details"
}
```

## Authentication Service

### Register User
**POST** `/auth/register`

Register a new user account.

**Request Body:**
```json
{
  "email": "user@example.com",
  "username": "username",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "role": "student"
}
```

**Response:**
```json
{
  "message": "User registered successfully",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "username": "username",
    "first_name": "John",
    "last_name": "Doe",
    "role": "student",
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Login
**POST** `/auth/login`

Authenticate user and get JWT token.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "username": "username",
    "first_name": "John",
    "last_name": "Doe",
    "role": "student",
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Refresh Token
**POST** `/auth/refresh`

Get a new JWT token using an existing valid token.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Response:**
```json
{
  "message": "Token refreshed successfully",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Validate Token
**GET** `/auth/validate`

Validate a JWT token and get user information.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Response:**
```json
{
  "message": "Token is valid",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "username": "username",
    "first_name": "John",
    "last_name": "Doe",
    "role": "student",
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

## User Service

### Get Profile
**GET** `/users/profile`

Get current user's profile.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Response:**
```json
{
  "user": {
    "id": 1,
    "email": "user@example.com",
    "username": "username",
    "first_name": "John",
    "last_name": "Doe",
    "role": "student",
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Update Profile
**PUT** `/users/profile`

Update current user's profile.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Request Body:**
```json
{
  "email": "newemail@example.com",
  "first_name": "Jane",
  "last_name": "Smith"
}
```

**Response:**
```json
{
  "message": "Profile updated successfully",
  "user": {
    "id": 1,
    "email": "newemail@example.com",
    "username": "username",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "student",
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Change Password
**PUT** `/users/change-password`

Change current user's password.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Request Body:**
```json
{
  "current_password": "oldpassword123",
  "new_password": "newpassword123"
}
```

**Response:**
```json
{
  "message": "Password changed successfully"
}
```

### Get All Users (Admin Only)
**GET** `/users`

Get all users with pagination.

**Headers:**
```
Authorization: Bearer <admin-jwt-token>
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10)

**Response:**
```json
{
  "users": [
    {
      "id": 1,
      "email": "user@example.com",
      "username": "username",
      "first_name": "John",
      "last_name": "Doe",
      "role": "student",
      "is_active": true,
      "created_at": "2023-01-01T00:00:00Z",
      "updated_at": "2023-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

## Course Service

### Get All Courses
**GET** `/courses`

Get all published courses with pagination.

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10)
- `published` (optional): Show only published courses (default: true)

**Response:**
```json
{
  "courses": [
    {
      "id": 1,
      "title": "Introduction to Go",
      "description": "Learn the basics of Go programming",
      "instructor_id": 2,
      "instructor_name": "Jane Smith",
      "price": 99.99,
      "is_published": true,
      "created_at": "2023-01-01T00:00:00Z",
      "updated_at": "2023-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

### Get Course
**GET** `/courses/:id`

Get specific course details.

**Response:**
```json
{
  "course": {
    "id": 1,
    "title": "Introduction to Go",
    "description": "Learn the basics of Go programming",
    "instructor_id": 2,
    "instructor_name": "Jane Smith",
    "price": 99.99,
    "is_published": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Create Course (Instructor Only)
**POST** `/courses`

Create a new course.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Request Body:**
```json
{
  "title": "Advanced Go Programming",
  "description": "Deep dive into advanced Go concepts",
  "price": 199.99
}
```

**Response:**
```json
{
  "message": "Course created successfully",
  "course": {
    "id": 2,
    "title": "Advanced Go Programming",
    "description": "Deep dive into advanced Go concepts",
    "instructor_id": 2,
    "instructor_name": "Jane Smith",
    "price": 199.99,
    "is_published": false,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Get My Courses (Instructor Only)
**GET** `/courses/my`

Get courses created by current instructor.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10)

**Response:**
```json
{
  "courses": [
    {
      "id": 1,
      "title": "Introduction to Go",
      "description": "Learn the basics of Go programming",
      "instructor_id": 2,
      "instructor_name": "Jane Smith",
      "price": 99.99,
      "is_published": true,
      "created_at": "2023-01-01T00:00:00Z",
      "updated_at": "2023-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

### Update Course (Instructor Only)
**PUT** `/courses/:id`

Update a course.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Request Body:**
```json
{
  "title": "Updated Course Title",
  "description": "Updated course description",
  "price": 149.99
}
```

**Response:**
```json
{
  "message": "Course updated successfully",
  "course": {
    "id": 1,
    "title": "Updated Course Title",
    "description": "Updated course description",
    "instructor_id": 2,
    "instructor_name": "Jane Smith",
    "price": 149.99,
    "is_published": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Publish Course (Instructor Only)
**PUT** `/courses/:id/publish`

Publish a course to make it visible to students.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Response:**
```json
{
  "message": "Course published successfully"
}
```

### Unpublish Course (Instructor Only)
**PUT** `/courses/:id/unpublish`

Unpublish a course to hide it from students.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Response:**
```json
{
  "message": "Course unpublished successfully"
}
```

## Enrollment Service

### Enroll in Course
**POST** `/enrollments`

Enroll in a course.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Request Body:**
```json
{
  "course_id": 1
}
```

**Response:**
```json
{
  "message": "Successfully enrolled in course",
  "enrollment": {
    "id": 1,
    "user_id": 1,
    "course_id": 1,
    "user_name": "John Doe",
    "course_title": "Introduction to Go",
    "enrolled_at": "2023-01-01T00:00:00Z",
    "progress": 0.0,
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Get My Enrollments
**GET** `/enrollments/my`

Get current user's enrollments.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10)

**Response:**
```json
{
  "enrollments": [
    {
      "id": 1,
      "user_id": 1,
      "course_id": 1,
      "user_name": "John Doe",
      "course_title": "Introduction to Go",
      "enrolled_at": "2023-01-01T00:00:00Z",
      "progress": 25.5,
      "is_active": true,
      "created_at": "2023-01-01T00:00:00Z",
      "updated_at": "2023-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

### Update Enrollment
**PUT** `/enrollments/:id`

Update enrollment progress or status.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Request Body:**
```json
{
  "progress": 50.0,
  "is_active": true
}
```

**Response:**
```json
{
  "message": "Enrollment updated successfully",
  "enrollment": {
    "id": 1,
    "user_id": 1,
    "course_id": 1,
    "user_name": "John Doe",
    "course_title": "Introduction to Go",
    "enrolled_at": "2023-01-01T00:00:00Z",
    "progress": 50.0,
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Unenroll from Course
**DELETE** `/enrollments/course/:courseId`

Unenroll from a course.

**Headers:**
```
Authorization: Bearer <your-jwt-token>
```

**Response:**
```json
{
  "message": "Successfully unenrolled from course"
}
```

### Get Course Enrollments (Instructor Only)
**GET** `/enrollments/course/:courseId`

Get all enrollments for a specific course.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10)

**Response:**
```json
{
  "enrollments": [
    {
      "id": 1,
      "user_id": 1,
      "course_id": 1,
      "user_name": "John Doe",
      "course_title": "Introduction to Go",
      "enrolled_at": "2023-01-01T00:00:00Z",
      "progress": 25.5,
      "is_active": true,
      "created_at": "2023-01-01T00:00:00Z",
      "updated_at": "2023-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

### Get Enrollment Statistics (Instructor Only)
**GET** `/enrollments/stats/:courseId`

Get enrollment statistics for a course.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Response:**
```json
{
  "stats": {
    "total_enrollments": 25,
    "active_enrollments": 20,
    "inactive_enrollments": 5,
    "average_progress": 45.5
  }
}
```

## Content Service

### Get Lesson
**GET** `/lessons/:id`

Get specific lesson details.

**Response:**
```json
{
  "lesson": {
    "id": 1,
    "course_id": 1,
    "title": "Introduction to Variables",
    "description": "Learn about Go variables and types",
    "content": "<h1>Variables in Go</h1><p>Go has several types of variables...</p>",
    "video_url": "https://example.com/video1.mp4",
    "duration": 15,
    "order_index": 1,
    "is_published": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Get Course Lessons
**GET** `/lessons/course/:courseId`

Get all lessons for a course.

**Query Parameters:**
- `published` (optional): Show only published lessons (default: true)

**Response:**
```json
{
  "lessons": [
    {
      "id": 1,
      "course_id": 1,
      "title": "Introduction to Variables",
      "description": "Learn about Go variables and types",
      "content": "<h1>Variables in Go</h1><p>Go has several types of variables...</p>",
      "video_url": "https://example.com/video1.mp4",
      "duration": 15,
      "order_index": 1,
      "is_published": true,
      "created_at": "2023-01-01T00:00:00Z",
      "updated_at": "2023-01-01T00:00:00Z"
    }
  ]
}
```

### Create Lesson (Instructor Only)
**POST** `/lessons`

Create a new lesson.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Request Body:**
```json
{
  "course_id": 1,
  "title": "Functions in Go",
  "description": "Learn how to create and use functions",
  "content": "<h1>Functions in Go</h1><p>Functions are first-class citizens...</p>",
  "video_url": "https://example.com/video2.mp4",
  "duration": 20,
  "order_index": 2
}
```

**Response:**
```json
{
  "message": "Lesson created successfully",
  "lesson": {
    "id": 2,
    "course_id": 1,
    "title": "Functions in Go",
    "description": "Learn how to create and use functions",
    "content": "<h1>Functions in Go</h1><p>Functions are first-class citizens...</p>",
    "video_url": "https://example.com/video2.mp4",
    "duration": 20,
    "order_index": 2,
    "is_published": false,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Update Lesson (Instructor Only)
**PUT** `/lessons/:id`

Update a lesson.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Request Body:**
```json
{
  "title": "Updated Lesson Title",
  "description": "Updated lesson description",
  "content": "<h1>Updated Content</h1><p>Updated lesson content...</p>"
}
```

**Response:**
```json
{
  "message": "Lesson updated successfully",
  "lesson": {
    "id": 1,
    "course_id": 1,
    "title": "Updated Lesson Title",
    "description": "Updated lesson description",
    "content": "<h1>Updated Content</h1><p>Updated lesson content...</p>",
    "video_url": "https://example.com/video1.mp4",
    "duration": 15,
    "order_index": 1,
    "is_published": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### Publish Lesson (Instructor Only)
**PUT** `/lessons/:id/publish`

Publish a lesson to make it visible to students.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Response:**
```json
{
  "message": "Lesson published successfully"
}
```

### Unpublish Lesson (Instructor Only)
**PUT** `/lessons/:id/unpublish`

Unpublish a lesson to hide it from students.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Response:**
```json
{
  "message": "Lesson unpublished successfully"
}
```

### Reorder Lessons (Instructor Only)
**PUT** `/lessons/reorder/:courseId`

Reorder lessons within a course.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Request Body:**
```json
{
  "lesson_orders": {
    "1": 2,
    "2": 1,
    "3": 3
  }
}
```

**Response:**
```json
{
  "message": "Lessons reordered successfully"
}
```

### Get Lesson Statistics (Instructor Only)
**GET** `/lessons/stats/:courseId`

Get lesson statistics for a course.

**Headers:**
```
Authorization: Bearer <instructor-jwt-token>
```

**Response:**
```json
{
  "stats": {
    "total_lessons": 10,
    "published_lessons": 8,
    "draft_lessons": 2,
    "total_duration_minutes": 150
  }
}
```

## Error Codes

| Code | Description |
|------|-------------|
| 400 | Bad Request - Invalid request data |
| 401 | Unauthorized - Authentication required |
| 403 | Forbidden - Insufficient permissions |
| 404 | Not Found - Resource not found |
| 409 | Conflict - Resource already exists |
| 500 | Internal Server Error - Server error |

## Rate Limiting

Currently, there is no rate limiting implemented. In production, consider implementing rate limiting to prevent abuse.

## Pagination

List endpoints support pagination with the following query parameters:

- `page`: Page number (starts from 1)
- `limit`: Number of items per page (max 100)

Pagination metadata is included in the response:

```json
{
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 100,
    "total_pages": 10,
    "has_next": true,
    "has_prev": false
  }
}
```
