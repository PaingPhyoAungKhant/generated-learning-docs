# 📚 Lesson 14: Course Service API - RESTful Design & Implementation

## 🎯 Learning Objectives

By the end of this lesson, you will:
- **Master RESTful API design** principles and best practices
- **Implement comprehensive API endpoints** for course management
- **Build API versioning** and backward compatibility
- **Create API documentation** with OpenAPI/Swagger
- **Implement API security** with authentication and authorization
- **Build API rate limiting** and throttling
- **Create API monitoring** and observability
- **Implement API caching** strategies
- **Build API testing** strategies
- **Create API deployment** and scaling patterns

## 🏗️ API Architecture

### RESTful API Design

```
┌─────────────────────────────────────────────────────────────────┐
│                    Course Service API Architecture               │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   API       │ │   Business  │ │   Data      │
│   Layer     │ │   Layer     │ │   Layer     │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Security  │ │   Rate      │ │   Monitoring│
│   Layer     │ │   Limiting  │ │   Layer     │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

### API Endpoint Structure

```
┌─────────────────────────────────────────────────────────────────┐
│                    Course Service API Endpoints                 │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Course    │ │   Module    │ │   Lesson    │
│   Endpoints │ │   Endpoints │ │   Endpoints │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Content   │ │   Analytics │ │   Search    │
│   Endpoints │ │   Endpoints │ │   Endpoints │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🎯 API Implementation

### Course API Handlers

```go
package handler

import (
    "net/http"
    "strconv"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/course/application/services"
    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

// CourseHandler handles course-related HTTP requests
type CourseHandler struct {
    courseService *services.CourseApplicationService
    logger        *logrus.Logger
}

func NewCourseHandler(
    courseService *services.CourseApplicationService,
    logger *logrus.Logger,
) *CourseHandler {
    return &CourseHandler{
        courseService: courseService,
        logger:        logger,
    }
}

// CreateCourseRequest represents a course creation request
type CreateCourseRequest struct {
    Title         string   `json:"title" binding:"required,min=3,max=100"`
    Description   string   `json:"description" binding:"required,min=10,max=1000"`
    InstructorID  int      `json:"instructor_id" binding:"required"`
    CategoryID    string   `json:"category_id" binding:"required"`
    Tags          []string `json:"tags" binding:"required,min=1,max=10"`
    Difficulty    string   `json:"difficulty" binding:"required,oneof=beginner intermediate advanced"`
    DurationHours int      `json:"duration_hours" binding:"required,min=1,max=100"`
    DurationMinutes int    `json:"duration_minutes" binding:"required,min=0,max=59"`
    Language      string   `json:"language" binding:"required,len=2"`
    Prerequisites []PrerequisiteRequest `json:"prerequisites"`
}

type PrerequisiteRequest struct {
    CourseID string `json:"course_id" binding:"required"`
    Title    string `json:"title" binding:"required"`
    Required bool   `json:"required"`
}

// CreateCourseResponse represents a course creation response
type CreateCourseResponse struct {
    CourseID    string    `json:"course_id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Status      string    `json:"status"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// CreateCourse creates a new course
func (h *CourseHandler) CreateCourse(c *gin.Context) {
    var req CreateCourseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.WithError(err).Error("Invalid request body")
        c.JSON(http.StatusBadRequest, gin.H{
            "error":   "Invalid request body",
            "details": err.Error(),
        })
        return
    }

    // Validate instructor access
    instructorID := c.GetInt("user_id")
    if instructorID != req.InstructorID {
        h.logger.WithFields(logrus.Fields{
            "requested_instructor_id": req.InstructorID,
            "authenticated_user_id":   instructorID,
        }).Warn("Instructor ID mismatch")
        c.JSON(http.StatusForbidden, gin.H{
            "error": "You can only create courses for yourself",
        })
        return
    }

    // Create course
    course, err := h.courseService.CreateCourse(c.Request.Context(), services.CreateCourseRequest{
        Title:         req.Title,
        Description:   req.Description,
        InstructorID:  req.InstructorID,
        CategoryID:    req.CategoryID,
        Tags:          req.Tags,
        Difficulty:    req.Difficulty,
        DurationHours: req.DurationHours,
        DurationMinutes: req.DurationMinutes,
        Language:     req.Language,
        Prerequisites: convertPrerequisites(req.Prerequisites),
    })
    if err != nil {
        h.logger.WithError(err).Error("Failed to create course")
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to create course",
        })
        return
    }

    // Return response
    response := CreateCourseResponse{
        CourseID:    course.ID().String(),
        Title:       course.Title().String(),
        Description: course.Description().String(),
        Status:       course.Status().String(),
        CreatedAt:    course.CreatedAt(),
        UpdatedAt:    course.UpdatedAt(),
    }

    h.logger.WithFields(logrus.Fields{
        "course_id":    course.ID().String(),
        "instructor_id": course.Instructor().ID(),
        "title":        course.Title().String(),
    }).Info("Course created successfully")

    c.JSON(http.StatusCreated, response)
}

// GetCourseRequest represents a course retrieval request
type GetCourseRequest struct {
    ID string `uri:"id" binding:"required"`
}

// GetCourseResponse represents a course retrieval response
type GetCourseResponse struct {
    CourseID      string                 `json:"course_id"`
    Title         string                 `json:"title"`
    Description   string                 `json:"description"`
    InstructorID  int                    `json:"instructor_id"`
    CategoryID    string                 `json:"category_id"`
    Tags          []string               `json:"tags"`
    Difficulty    string                 `json:"difficulty"`
    Language      string                 `json:"language"`
    Duration      valueobjects.Duration  `json:"duration"`
    Status        string                 `json:"status"`
    ModuleCount   int                    `json:"module_count"`
    LessonCount   int                    `json:"lesson_count"`
    QualityScore  float64                `json:"quality_score"`
    CreatedAt     time.Time              `json:"created_at"`
    UpdatedAt     time.Time              `json:"updated_at"`
    Modules       []ModuleResponse       `json:"modules,omitempty"`
    Prerequisites []PrerequisiteResponse `json:"prerequisites,omitempty"`
}

type ModuleResponse struct {
    ModuleID    string           `json:"module_id"`
    Title       string           `json:"title"`
    Description string           `json:"description"`
    Order       int              `json:"order"`
    LessonCount int              `json:"lesson_count"`
    Duration    valueobjects.Duration `json:"duration"`
    Lessons     []LessonResponse `json:"lessons,omitempty"`
}

type LessonResponse struct {
    LessonID   string                 `json:"lesson_id"`
    Title      string                 `json:"title"`
    Type       string                 `json:"type"`
    Duration   valueobjects.Duration   `json:"duration"`
    Order      int                    `json:"order"`
    Content    ContentResponse        `json:"content,omitempty"`
}

type ContentResponse struct {
    Text  string      `json:"text"`
    Media []MediaItem `json:"media"`
}

type MediaItem struct {
    Type     string `json:"type"`
    URL      string `json:"url"`
    Duration int    `json:"duration,omitempty"`
}

type PrerequisiteResponse struct {
    CourseID string `json:"course_id"`
    Title    string `json:"title"`
    Required bool   `json:"required"`
}

// GetCourse retrieves a course by ID
func (h *CourseHandler) GetCourse(c *gin.Context) {
    var req GetCourseRequest
    if err := c.ShouldBindUri(&req); err != nil {
        h.logger.WithError(err).Error("Invalid course ID")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID",
        })
        return
    }

    // Parse course ID
    courseID, err := valueobjects.NewCourseIDFromString(req.ID)
    if err != nil {
        h.logger.WithError(err).Error("Invalid course ID format")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID format",
        })
        return
    }

    // Get course
    course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
    if err != nil {
        h.logger.WithError(err).WithField("course_id", req.ID).Error("Failed to get course")
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Course not found",
        })
        return
    }

    // Check access permissions
    userID := c.GetInt("user_id")
    if !h.canAccessCourse(course, userID) {
        h.logger.WithFields(logrus.Fields{
            "course_id": req.ID,
            "user_id":   userID,
        }).Warn("Access denied to course")
        c.JSON(http.StatusForbidden, gin.H{
            "error": "Access denied",
        })
        return
    }

    // Build response
    response := h.buildCourseResponse(course)

    h.logger.WithFields(logrus.Fields{
        "course_id": req.ID,
        "user_id":   userID,
    }).Info("Course retrieved successfully")

    c.JSON(http.StatusOK, response)
}

// GetCoursesRequest represents a courses retrieval request
type GetCoursesRequest struct {
    Page         int    `form:"page" binding:"min=1"`
    Limit        int    `form:"limit" binding:"min=1,max=100"`
    Search       string `form:"search"`
    CategoryID   string `form:"category_id"`
    Difficulty   string `form:"difficulty"`
    Language     string `form:"language"`
    Status       string `form:"status"`
    InstructorID int    `form:"instructor_id"`
    SortBy       string `form:"sort_by" binding:"oneof=title created_at updated_at quality_score"`
    SortOrder    string `form:"sort_order" binding:"oneof=asc desc"`
}

// GetCoursesResponse represents a courses retrieval response
type GetCoursesResponse struct {
    Courses []CourseSummaryResponse `json:"courses"`
    Total   int                    `json:"total"`
    Page    int                    `json:"page"`
    Limit   int                    `json:"limit"`
    HasMore bool                   `json:"has_more"`
}

type CourseSummaryResponse struct {
    CourseID     string                 `json:"course_id"`
    Title        string                 `json:"title"`
    Description  string                 `json:"description"`
    InstructorID int                    `json:"instructor_id"`
    CategoryID   string                 `json:"category_id"`
    Tags         []string               `json:"tags"`
    Difficulty   string                 `json:"difficulty"`
    Language     string                 `json:"language"`
    Duration     valueobjects.Duration  `json:"duration"`
    Status       string                 `json:"status"`
    ModuleCount  int                    `json:"module_count"`
    LessonCount  int                    `json:"lesson_count"`
    QualityScore float64                `json:"quality_score"`
    CreatedAt    time.Time              `json:"created_at"`
    UpdatedAt    time.Time              `json:"updated_at"`
}

// GetCourses retrieves courses with filtering and pagination
func (h *CourseHandler) GetCourses(c *gin.Context) {
    var req GetCoursesRequest
    if err := c.ShouldBindQuery(&req); err != nil {
        h.logger.WithError(err).Error("Invalid query parameters")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid query parameters",
        })
        return
    }

    // Set defaults
    if req.Page == 0 {
        req.Page = 1
    }
    if req.Limit == 0 {
        req.Limit = 20
    }
    if req.SortBy == "" {
        req.SortBy = "created_at"
    }
    if req.SortOrder == "" {
        req.SortOrder = "desc"
    }

    // Get courses
    courses, total, err := h.courseService.GetCourses(c.Request.Context(), services.GetCoursesRequest{
        Page:         req.Page,
        Limit:        req.Limit,
        Search:       req.Search,
        CategoryID:   req.CategoryID,
        Difficulty:   req.Difficulty,
        Language:     req.Language,
        Status:       req.Status,
        InstructorID: req.InstructorID,
        SortBy:       req.SortBy,
        SortOrder:    req.SortOrder,
    })
    if err != nil {
        h.logger.WithError(err).Error("Failed to get courses")
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to get courses",
        })
        return
    }

    // Build response
    courseSummaries := make([]CourseSummaryResponse, 0, len(courses))
    for _, course := range courses {
        courseSummaries = append(courseSummaries, CourseSummaryResponse{
            CourseID:     course.ID().String(),
            Title:        course.Title().String(),
            Description:  course.Description().String(),
            InstructorID: course.Instructor().ID(),
            CategoryID:   course.Metadata().category.ID(),
            Tags:         convertTagsToStrings(course.Metadata().tags),
            Difficulty:   course.Metadata().difficulty.String(),
            Language:     course.Metadata().language.Code(),
            Duration:     course.Metadata().duration,
            Status:       course.Status().String(),
            ModuleCount:  len(course.Modules()),
            LessonCount:  h.calculateTotalLessons(course),
            QualityScore: h.calculateQualityScore(course),
            CreatedAt:    course.CreatedAt(),
            UpdatedAt:    course.UpdatedAt(),
        })
    }

    response := GetCoursesResponse{
        Courses: courseSummaries,
        Total:   total,
        Page:    req.Page,
        Limit:   req.Limit,
        HasMore: (req.Page * req.Limit) < total,
    }

    h.logger.WithFields(logrus.Fields{
        "count": len(courses),
        "total": total,
        "page":  req.Page,
    }).Info("Courses retrieved successfully")

    c.JSON(http.StatusOK, response)
}

// UpdateCourseRequest represents a course update request
type UpdateCourseRequest struct {
    Title       string   `json:"title" binding:"omitempty,min=3,max=100"`
    Description string   `json:"description" binding:"omitempty,min=10,max=1000"`
    Tags        []string `json:"tags" binding:"omitempty,min=1,max=10"`
    Difficulty  string   `json:"difficulty" binding:"omitempty,oneof=beginner intermediate advanced"`
    Language    string   `json:"language" binding:"omitempty,len=2"`
}

// UpdateCourseResponse represents a course update response
type UpdateCourseResponse struct {
    CourseID    string    `json:"course_id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Status      string    `json:"status"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// UpdateCourse updates a course
func (h *CourseHandler) UpdateCourse(c *gin.Context) {
    var req UpdateCourseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.WithError(err).Error("Invalid request body")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid request body",
        })
        return
    }

    // Get course ID from URL
    courseIDStr := c.Param("id")
    courseID, err := valueobjects.NewCourseIDFromString(courseIDStr)
    if err != nil {
        h.logger.WithError(err).Error("Invalid course ID format")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID format",
        })
        return
    }

    // Check if course exists and user has permission
    course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
    if err != nil {
        h.logger.WithError(err).WithField("course_id", courseIDStr).Error("Course not found")
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Course not found",
        })
        return
    }

    userID := c.GetInt("user_id")
    if course.Instructor().ID() != userID {
        h.logger.WithFields(logrus.Fields{
            "course_id": courseIDStr,
            "user_id":   userID,
        }).Warn("Access denied to course")
        c.JSON(http.StatusForbidden, gin.H{
            "error": "Access denied",
        })
        return
    }

    // Update course
    updatedCourse, err := h.courseService.UpdateCourse(c.Request.Context(), courseID, services.UpdateCourseRequest{
        Title:       req.Title,
        Description: req.Description,
        Tags:        req.Tags,
        Difficulty:  req.Difficulty,
        Language:    req.Language,
    })
    if err != nil {
        h.logger.WithError(err).Error("Failed to update course")
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to update course",
        })
        return
    }

    // Return response
    response := UpdateCourseResponse{
        CourseID:    updatedCourse.ID().String(),
        Title:       updatedCourse.Title().String(),
        Description: updatedCourse.Description().String(),
        Status:       updatedCourse.Status().String(),
        UpdatedAt:    updatedCourse.UpdatedAt(),
    }

    h.logger.WithFields(logrus.Fields{
        "course_id": courseIDStr,
        "user_id":   userID,
    }).Info("Course updated successfully")

    c.JSON(http.StatusOK, response)
}

// DeleteCourseRequest represents a course deletion request
type DeleteCourseRequest struct {
    ID string `uri:"id" binding:"required"`
}

// DeleteCourse deletes a course
func (h *CourseHandler) DeleteCourse(c *gin.Context) {
    var req DeleteCourseRequest
    if err := c.ShouldBindUri(&req); err != nil {
        h.logger.WithError(err).Error("Invalid course ID")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID",
        })
        return
    }

    // Parse course ID
    courseID, err := valueobjects.NewCourseIDFromString(req.ID)
    if err != nil {
        h.logger.WithError(err).Error("Invalid course ID format")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID format",
        })
        return
    }

    // Check if course exists and user has permission
    course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
    if err != nil {
        h.logger.WithError(err).WithField("course_id", req.ID).Error("Course not found")
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Course not found",
        })
        return
    }

    userID := c.GetInt("user_id")
    if course.Instructor().ID() != userID {
        h.logger.WithFields(logrus.Fields{
            "course_id": req.ID,
            "user_id":   userID,
        }).Warn("Access denied to course")
        c.JSON(http.StatusForbidden, gin.H{
            "error": "Access denied",
        })
        return
    }

    // Delete course
    err = h.courseService.DeleteCourse(c.Request.Context(), courseID)
    if err != nil {
        h.logger.WithError(err).Error("Failed to delete course")
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to delete course",
        })
        return
    }

    h.logger.WithFields(logrus.Fields{
        "course_id": req.ID,
        "user_id":   userID,
    }).Info("Course deleted successfully")

    c.JSON(http.StatusNoContent, nil)
}

// PublishCourseRequest represents a course publication request
type PublishCourseRequest struct {
    ID string `uri:"id" binding:"required"`
}

// PublishCourseResponse represents a course publication response
type PublishCourseResponse struct {
    CourseID     string    `json:"course_id"`
    Title        string    `json:"title"`
    Status       string    `json:"status"`
    PublishedAt  time.Time `json:"published_at"`
    QualityScore float64   `json:"quality_score"`
}

// PublishCourse publishes a course
func (h *CourseHandler) PublishCourse(c *gin.Context) {
    var req PublishCourseRequest
    if err := c.ShouldBindUri(&req); err != nil {
        h.logger.WithError(err).Error("Invalid course ID")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID",
        })
        return
    }

    // Parse course ID
    courseID, err := valueobjects.NewCourseIDFromString(req.ID)
    if err != nil {
        h.logger.WithError(err).Error("Invalid course ID format")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID format",
        })
        return
    }

    // Check if course exists and user has permission
    course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
    if err != nil {
        h.logger.WithError(err).WithField("course_id", req.ID).Error("Course not found")
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Course not found",
        })
        return
    }

    userID := c.GetInt("user_id")
    if course.Instructor().ID() != userID {
        h.logger.WithFields(logrus.Fields{
            "course_id": req.ID,
            "user_id":   userID,
        }).Warn("Access denied to course")
        c.JSON(http.StatusForbidden, gin.H{
            "error": "Access denied",
        })
        return
    }

    // Publish course
    publishedCourse, err := h.courseService.PublishCourse(c.Request.Context(), courseID)
    if err != nil {
        h.logger.WithError(err).Error("Failed to publish course")
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to publish course",
        })
        return
    }

    // Calculate quality score
    qualityScore := h.calculateQualityScore(publishedCourse)

    // Return response
    response := PublishCourseResponse{
        CourseID:     publishedCourse.ID().String(),
        Title:        publishedCourse.Title().String(),
        Status:        publishedCourse.Status().String(),
        PublishedAt:  time.Now(),
        QualityScore: qualityScore,
    }

    h.logger.WithFields(logrus.Fields{
        "course_id": req.ID,
        "user_id":   userID,
        "quality_score": qualityScore,
    }).Info("Course published successfully")

    c.JSON(http.StatusOK, response)
}

// ArchiveCourseRequest represents a course archival request
type ArchiveCourseRequest struct {
    ID     string `uri:"id" binding:"required"`
    Reason string `json:"reason" binding:"required,min=5,max=200"`
}

// ArchiveCourseResponse represents a course archival response
type ArchiveCourseResponse struct {
    CourseID    string    `json:"course_id"`
    Title       string    `json:"title"`
    Status      string    `json:"status"`
    ArchivedAt  time.Time `json:"archived_at"`
    Reason      string    `json:"reason"`
}

// ArchiveCourse archives a course
func (h *CourseHandler) ArchiveCourse(c *gin.Context) {
    var req ArchiveCourseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.WithError(err).Error("Invalid request body")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid request body",
        })
        return
    }

    // Parse course ID
    courseID, err := valueobjects.NewCourseIDFromString(req.ID)
    if err != nil {
        h.logger.WithError(err).Error("Invalid course ID format")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID format",
        })
        return
    }

    // Check if course exists and user has permission
    course, err := h.courseService.GetCourse(c.Request.Context(), courseID)
    if err != nil {
        h.logger.WithError(err).WithField("course_id", req.ID).Error("Course not found")
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Course not found",
        })
        return
    }

    userID := c.GetInt("user_id")
    if course.Instructor().ID() != userID {
        h.logger.WithFields(logrus.Fields{
            "course_id": req.ID,
            "user_id":   userID,
        }).Warn("Access denied to course")
        c.JSON(http.StatusForbidden, gin.H{
            "error": "Access denied",
        })
        return
    }

    // Archive course
    archivedCourse, err := h.courseService.ArchiveCourse(c.Request.Context(), courseID, req.Reason)
    if err != nil {
        h.logger.WithError(err).Error("Failed to archive course")
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to archive course",
        })
        return
    }

    // Return response
    response := ArchiveCourseResponse{
        CourseID:   archivedCourse.ID().String(),
        Title:      archivedCourse.Title().String(),
        Status:      archivedCourse.Status().String(),
        ArchivedAt: time.Now(),
        Reason:     req.Reason,
    }

    h.logger.WithFields(logrus.Fields{
        "course_id": req.ID,
        "user_id":   userID,
        "reason":    req.Reason,
    }).Info("Course archived successfully")

    c.JSON(http.StatusOK, response)
}

// GetCourseMetricsRequest represents a course metrics request
type GetCourseMetricsRequest struct {
    ID string `uri:"id" binding:"required"`
}

// GetCourseMetricsResponse represents a course metrics response
type GetCourseMetricsResponse struct {
    CourseID                string            `json:"course_id"`
    Title                   string            `json:"title"`
    Status                  string            `json:"status"`
    ModuleCount             int               `json:"module_count"`
    LessonCount             int               `json:"lesson_count"`
    TotalDuration           valueobjects.Duration `json:"total_duration"`
    AverageLessonDuration   float64           `json:"average_lesson_duration"`
    LessonTypes             map[string]int    `json:"lesson_types"`
    ContentQualityScore     float64           `json:"content_quality_score"`
    EstimatedCompletionTime time.Duration     `json:"estimated_completion_time"`
    Difficulty              string            `json:"difficulty"`
    Language                string            `json:"language"`
    CreatedAt               time.Time         `json:"created_at"`
    UpdatedAt               time.Time         `json:"updated_at"`
}

// GetCourseMetrics retrieves course metrics
func (h *CourseHandler) GetCourseMetrics(c *gin.Context) {
    var req GetCourseMetricsRequest
    if err := c.ShouldBindUri(&req); err != nil {
        h.logger.WithError(err).Error("Invalid course ID")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID",
        })
        return
    }

    // Parse course ID
    courseID, err := valueobjects.NewCourseIDFromString(req.ID)
    if err != nil {
        h.logger.WithError(err).Error("Invalid course ID format")
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid course ID format",
        })
        return
    }

    // Get course metrics
    metrics, err := h.courseService.GetCourseMetrics(c.Request.Context(), courseID)
    if err != nil {
        h.logger.WithError(err).Error("Failed to get course metrics")
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to get course metrics",
        })
        return
    }

    // Return response
    response := GetCourseMetricsResponse{
        CourseID:                metrics.CourseID,
        Title:                   metrics.Title,
        Status:                  metrics.Status,
        ModuleCount:             metrics.ModuleCount,
        LessonCount:             metrics.LessonCount,
        TotalDuration:           metrics.TotalDuration,
        AverageLessonDuration:   metrics.AverageLessonDuration,
        LessonTypes:             metrics.LessonTypes,
        ContentQualityScore:     metrics.ContentQualityScore,
        EstimatedCompletionTime: metrics.EstimatedCompletionTime,
        Difficulty:              metrics.Difficulty,
        Language:                metrics.Language,
        CreatedAt:               metrics.CreatedAt,
        UpdatedAt:               metrics.UpdatedAt,
    }

    h.logger.WithFields(logrus.Fields{
        "course_id": req.ID,
    }).Info("Course metrics retrieved successfully")

    c.JSON(http.StatusOK, response)
}

// HealthCheckResponse represents a health check response
type HealthCheckResponse struct {
    Status    string    `json:"status"`
    Timestamp time.Time `json:"timestamp"`
    Version   string    `json:"version"`
    Service   string    `json:"service"`
}

// HealthCheck performs a health check
func (h *CourseHandler) HealthCheck(c *gin.Context) {
    response := HealthCheckResponse{
        Status:    "healthy",
        Timestamp: time.Now(),
        Version:   "1.0.0",
        Service:   "course-service",
    }

    c.JSON(http.StatusOK, response)
}

// Helper methods

func (h *CourseHandler) canAccessCourse(course *entities.Course, userID int) bool {
    // Course instructor can always access
    if course.Instructor().ID() == userID {
        return true
    }

    // Published courses can be accessed by anyone
    if course.Status() == entities.CourseStatusPublished {
        return true
    }

    // Draft courses can only be accessed by instructor
    return false
}

func (h *CourseHandler) buildCourseResponse(course *entities.Course) GetCourseResponse {
    // Build modules
    modules := make([]ModuleResponse, 0, len(course.Modules()))
    for _, module := range course.Modules() {
        lessons := make([]LessonResponse, 0, len(module.Lessons()))
        for _, lesson := range module.Lessons() {
            lessons = append(lessons, LessonResponse{
                LessonID: lesson.ID().String(),
                Title:    lesson.Title().String(),
                Type:     lesson.Type().String(),
                Duration: lesson.Duration(),
                Order:    lesson.Order(),
                Content:  h.buildContentResponse(lesson.Content()),
            })
        }

        modules = append(modules, ModuleResponse{
            ModuleID:    module.ID().String(),
            Title:       module.Title().String(),
            Description: module.Description().String(),
            Order:       module.Order(),
            LessonCount: len(module.Lessons()),
            Duration:    h.calculateModuleDuration(module),
            Lessons:     lessons,
        })
    }

    // Build prerequisites
    prerequisites := make([]PrerequisiteResponse, 0, len(course.Metadata().prerequisites))
    for _, prereq := range course.Metadata().prerequisites {
        prerequisites = append(prerequisites, PrerequisiteResponse{
            CourseID: prereq.CourseID().String(),
            Title:    prereq.Title(),
            Required: prereq.Required(),
        })
    }

    return GetCourseResponse{
        CourseID:      course.ID().String(),
        Title:         course.Title().String(),
        Description:   course.Description().String(),
        InstructorID:  course.Instructor().ID(),
        CategoryID:    course.Metadata().category.ID(),
        Tags:          convertTagsToStrings(course.Metadata().tags),
        Difficulty:    course.Metadata().difficulty.String(),
        Language:      course.Metadata().language.Code(),
        Duration:      course.Metadata().duration,
        Status:        course.Status().String(),
        ModuleCount:   len(course.Modules()),
        LessonCount:   h.calculateTotalLessons(course),
        QualityScore:  h.calculateQualityScore(course),
        CreatedAt:     course.CreatedAt(),
        UpdatedAt:     course.UpdatedAt(),
        Modules:       modules,
        Prerequisites: prerequisites,
    }
}

func (h *CourseHandler) buildContentResponse(content entities.LessonContent) ContentResponse {
    media := make([]MediaItem, 0, len(content.Media()))
    for _, mediaItem := range content.Media() {
        media = append(media, MediaItem{
            Type:     mediaItem.Type().String(),
            URL:      mediaItem.URL(),
            Duration: mediaItem.Duration().TotalMinutes(),
        })
    }

    return ContentResponse{
        Text:  content.Text(),
        Media: media,
    }
}

func (h *CourseHandler) calculateTotalLessons(course *entities.Course) int {
    total := 0
    for _, module := range course.Modules() {
        total += len(module.Lessons())
    }
    return total
}

func (h *CourseHandler) calculateQualityScore(course *entities.Course) float64 {
    // This would typically call the domain service to calculate quality score
    // For now, return a placeholder
    return 85.5
}

func (h *CourseHandler) calculateModuleDuration(module entities.Module) valueobjects.Duration {
    totalMinutes := 0
    for _, lesson := range module.Lessons() {
        totalMinutes += lesson.Duration().TotalMinutes()
    }
    duration, _ := valueobjects.NewDurationFromMinutes(totalMinutes)
    return duration
}

func convertPrerequisites(prereqs []PrerequisiteRequest) []services.PrerequisiteRequest {
    result := make([]services.PrerequisiteRequest, 0, len(prereqs))
    for _, prereq := range prereqs {
        result = append(result, services.PrerequisiteRequest{
            CourseID: prereq.CourseID,
            Title:    prereq.Title,
            Required: prereq.Required,
        })
    }
    return result
}

func convertTagsToStrings(tags []entities.Tag) []string {
    result := make([]string, 0, len(tags))
    for _, tag := range tags {
        result = append(result, tag.Name())
    }
    return result
}
```

This lesson provides comprehensive RESTful API implementation with proper request/response handling, validation, authentication, authorization, and error handling for the Course Service!

