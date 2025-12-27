# 🏋️ Exercise 12: Course Service Business Logic Implementation

## 🎯 Exercise Objectives

By the end of this exercise, you will:
- **Build comprehensive domain services** for complex business operations
- **Implement business rules engines** with validation chains
- **Create workflow orchestration** for business processes
- **Build state machines** for complex state transitions
- **Implement business event handlers** for domain events
- **Create business rule validators** with comprehensive checks
- **Implement business calculations** and algorithms
- **Build business notifications** and alerting systems
- **Create business analytics** and reporting logic
- **Write comprehensive tests** for all business logic

## 🚀 **Step 1: Project Setup**

### Create Business Logic Structure

```bash
mkdir -p internal/course/domain/{services,workflows,calculations,notifications}
mkdir -p internal/course/application/{services,handlers}
mkdir -p tests/business/{unit,integration}
```

### Install Additional Dependencies

```bash
# Workflow and state machine
go get github.com/looplab/fsm

# Event sourcing
go get github.com/EventStore/EventStore-Client-Go

# Testing utilities
go get github.com/stretchr/testify/assert
go get github.com/stretchr/testify/mock
go get github.com/stretchr/testify/suite

# Metrics and monitoring
go get github.com/prometheus/client_golang
```

## 🎯 **Step 2: Implement Domain Services**

### Create Course Domain Service

Create `internal/course/domain/services/course_domain_service.go`:

```go
package services

import (
    "context"
    "errors"
    "fmt"
    "strings"
    "time"

    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

// CourseDomainService handles complex business operations
type CourseDomainService struct {
    courseRepo      CourseRepository
    instructorRepo  InstructorRepository
    categoryRepo    CategoryRepository
    logger          *logrus.Logger
    eventPublisher  DomainEventPublisher
}

type CourseRepository interface {
    Save(ctx context.Context, course *entities.Course) error
    FindByID(ctx context.Context, id valueobjects.CourseID) (*entities.Course, error)
    FindByInstructor(ctx context.Context, instructorID int) ([]*entities.Course, error)
    FindByCategory(ctx context.Context, categoryID string) ([]*entities.Course, error)
    FindBySpecification(ctx context.Context, spec CourseSpecification) ([]*entities.Course, error)
}

type InstructorRepository interface {
    FindByID(ctx context.Context, id int) (*entities.Instructor, error)
    FindByEmail(ctx context.Context, email string) (*entities.Instructor, error)
    Save(ctx context.Context, instructor *entities.Instructor) error
}

type CategoryRepository interface {
    FindByID(ctx context.Context, id string) (*entities.Category, error)
    FindByParent(ctx context.Context, parentID string) ([]*entities.Category, error)
    Save(ctx context.Context, category *entities.Category) error
}

type DomainEventPublisher interface {
    Publish(ctx context.Context, event DomainEvent) error
}

type DomainEvent interface {
    EventType() string
    AggregateID() string
    OccurredAt() time.Time
    Data() interface{}
}

func NewCourseDomainService(
    courseRepo CourseRepository,
    instructorRepo InstructorRepository,
    categoryRepo CategoryRepository,
    logger *logrus.Logger,
    eventPublisher DomainEventPublisher,
) *CourseDomainService {
    return &CourseDomainService{
        courseRepo:     courseRepo,
        instructorRepo: instructorRepo,
        categoryRepo:   categoryRepo,
        logger:         logger,
        eventPublisher: eventPublisher,
    }
}

// CreateCourseWithValidation creates a course with comprehensive business validation
func (s *CourseDomainService) CreateCourseWithValidation(
    ctx context.Context,
    req CreateCourseRequest,
) (*entities.Course, error) {
    // Validate instructor exists and is active
    instructor, err := s.validateInstructor(ctx, req.InstructorID)
    if err != nil {
        return nil, fmt.Errorf("instructor validation failed: %w", err)
    }
    
    // Validate category exists
    category, err := s.validateCategory(ctx, req.CategoryID)
    if err != nil {
        return nil, fmt.Errorf("category validation failed: %w", err)
    }
    
    // Check instructor course limits
    if err := s.checkInstructorCourseLimits(ctx, req.InstructorID); err != nil {
        return nil, fmt.Errorf("instructor course limits exceeded: %w", err)
    }
    
    // Create course with business rules
    course, err := s.createCourseWithBusinessRules(req, instructor, category)
    if err != nil {
        return nil, fmt.Errorf("failed to create course: %w", err)
    }
    
    // Save course
    if err := s.courseRepo.Save(ctx, course); err != nil {
        return nil, fmt.Errorf("failed to save course: %w", err)
    }
    
    // Publish domain event
    event := &CourseCreatedEvent{
        CourseID:    course.ID().String(),
        InstructorID: instructor.ID(),
        Title:       course.Title().String(),
        CategoryID:  category.ID(),
        CreatedAt:   time.Now(),
    }
    
    if err := s.eventPublisher.Publish(ctx, event); err != nil {
        s.logger.WithError(err).Warn("Failed to publish course created event")
    }
    
    s.logger.WithFields(logrus.Fields{
        "course_id":    course.ID().String(),
        "instructor_id": instructor.ID(),
        "title":        course.Title().String(),
    }).Info("Course created successfully")
    
    return course, nil
}

// PublishCourseWithBusinessRules publishes a course with comprehensive validation
func (s *CourseDomainService) PublishCourseWithBusinessRules(
    ctx context.Context,
    courseID valueobjects.CourseID,
) error {
    // Get course
    course, err := s.courseRepo.FindByID(ctx, courseID)
    if err != nil {
        return fmt.Errorf("failed to find course: %w", err)
    }
    
    // Validate course content
    if err := s.validateCourseContent(course); err != nil {
        return fmt.Errorf("course content validation failed: %w", err)
    }
    
    // Validate instructor permissions
    if err := s.validateInstructorPermissions(ctx, course); err != nil {
        return fmt.Errorf("instructor permissions validation failed: %w", err)
    }
    
    // Check business rules
    if err := s.checkPublishingBusinessRules(ctx, course); err != nil {
        return fmt.Errorf("publishing business rules failed: %w", err)
    }
    
    // Publish course
    if err := course.Publish(); err != nil {
        return fmt.Errorf("failed to publish course: %w", err)
    }
    
    // Save updated course
    if err := s.courseRepo.Save(ctx, course); err != nil {
        return fmt.Errorf("failed to save published course: %w", err)
    }
    
    // Publish domain event
    event := &CoursePublishedEvent{
        CourseID:    course.ID().String(),
        InstructorID: course.Instructor().ID(),
        Title:       course.Title().String(),
        PublishedAt: time.Now(),
    }
    
    if err := s.eventPublisher.Publish(ctx, event); err != nil {
        s.logger.WithError(err).Warn("Failed to publish course published event")
    }
    
    s.logger.WithFields(logrus.Fields{
        "course_id":    course.ID().String(),
        "instructor_id": course.Instructor().ID(),
        "title":        course.Title().String(),
    }).Info("Course published successfully")
    
    return nil
}

// CalculateCourseMetrics calculates comprehensive course metrics
func (s *CourseDomainService) CalculateCourseMetrics(
    ctx context.Context,
    courseID valueobjects.CourseID,
) (*CourseMetrics, error) {
    course, err := s.courseRepo.FindByID(ctx, courseID)
    if err != nil {
        return nil, fmt.Errorf("failed to find course: %w", err)
    }
    
    metrics := &CourseMetrics{
        CourseID:      course.ID().String(),
        Title:         course.Title().String(),
        Status:        course.Status().String(),
        ModuleCount:   len(course.Modules()),
        TotalDuration: s.calculateTotalDuration(course),
        Difficulty:    course.Metadata().difficulty.String(),
        Language:      course.Metadata().language.Code(),
        CreatedAt:     course.CreatedAt(),
        UpdatedAt:     course.UpdatedAt(),
    }
    
    // Calculate lesson metrics
    lessonMetrics := s.calculateLessonMetrics(course)
    metrics.LessonCount = lessonMetrics.TotalLessons
    metrics.AverageLessonDuration = lessonMetrics.AverageDuration
    metrics.LessonTypes = lessonMetrics.TypeDistribution
    
    // Calculate content quality score
    metrics.ContentQualityScore = s.calculateContentQualityScore(course)
    
    // Calculate completion estimate
    metrics.EstimatedCompletionTime = s.calculateCompletionEstimate(course)
    
    return metrics, nil
}

// ValidateCourseContent validates course content for publishing
func (s *CourseDomainService) validateCourseContent(course *entities.Course) error {
    // Check minimum content requirements
    if len(course.Modules()) < 1 {
        return errors.New("course must have at least one module")
    }
    
    totalLessons := 0
    for _, module := range course.Modules() {
        if len(module.Lessons()) == 0 {
            return fmt.Errorf("module '%s' must have at least one lesson", module.Title().String())
        }
        totalLessons += len(module.Lessons())
    }
    
    if totalLessons < 3 {
        return errors.New("course must have at least 3 lessons")
    }
    
    // Check lesson content quality
    for _, module := range course.Modules() {
        for _, lesson := range module.Lessons() {
            if err := s.validateLessonContent(lesson); err != nil {
                return fmt.Errorf("lesson '%s' validation failed: %w", lesson.Title().String(), err)
            }
        }
    }
    
    // Check course duration
    totalDuration := s.calculateTotalDuration(course)
    if totalDuration.TotalMinutes() < 30 {
        return errors.New("course must be at least 30 minutes long")
    }
    
    return nil
}

// ValidateLessonContent validates individual lesson content
func (s *CourseDomainService) validateLessonContent(lesson entities.Lesson) error {
    content := lesson.Content()
    
    // Check minimum content length
    if len(content.Text()) < 100 {
        return errors.New("lesson content must be at least 100 characters")
    }
    
    // Check for required media
    if len(content.Media()) == 0 && lesson.Type() == entities.LessonTypeLecture {
        return errors.New("lecture lessons must have at least one media item")
    }
    
    // Check lesson duration
    if lesson.Duration().TotalMinutes() < 5 {
        return errors.New("lesson must be at least 5 minutes long")
    }
    
    return nil
}

// CheckInstructorCourseLimits checks if instructor has reached course limits
func (s *CourseDomainService) checkInstructorCourseLimits(
    ctx context.Context,
    instructorID int,
) error {
    courses, err := s.courseRepo.FindByInstructor(ctx, instructorID)
    if err != nil {
        return fmt.Errorf("failed to get instructor courses: %w", err)
    }
    
    // Count active courses
    activeCount := 0
    for _, course := range courses {
        if course.Status() == entities.CourseStatusPublished || 
           course.Status() == entities.CourseStatusDraft {
            activeCount++
        }
    }
    
    // Check limits based on instructor tier
    instructor, err := s.instructorRepo.FindByID(ctx, instructorID)
    if err != nil {
        return fmt.Errorf("failed to get instructor: %w", err)
    }
    
    maxCourses := s.getInstructorCourseLimit(instructor)
    if activeCount >= maxCourses {
        return fmt.Errorf("instructor has reached maximum course limit of %d", maxCourses)
    }
    
    return nil
}

// GetInstructorCourseLimit gets course limit based on instructor tier
func (s *CourseDomainService) getInstructorCourseLimit(instructor *entities.Instructor) int {
    // This would typically come from instructor profile or subscription
    // For now, return default limits
    return 10 // Default limit
}

// CalculateTotalDuration calculates total course duration
func (s *CourseDomainService) calculateTotalDuration(course *entities.Course) valueobjects.Duration {
    totalMinutes := 0
    
    for _, module := range course.Modules() {
        for _, lesson := range module.Lessons() {
            totalMinutes += lesson.Duration().TotalMinutes()
        }
    }
    
    duration, _ := valueobjects.NewDurationFromMinutes(totalMinutes)
    return duration
}

// CalculateContentQualityScore calculates content quality score
func (s *CourseDomainService) calculateContentQualityScore(course *entities.Course) float64 {
    score := 0.0
    factors := 0
    
    // Title quality (0-20 points)
    titleScore := s.calculateTitleQualityScore(course.Title().String())
    score += titleScore
    factors++
    
    // Description quality (0-20 points)
    descScore := s.calculateDescriptionQualityScore(course.Description().String())
    score += descScore
    factors++
    
    // Content structure (0-30 points)
    structureScore := s.calculateStructureScore(course)
    score += structureScore
    factors++
    
    // Media quality (0-20 points)
    mediaScore := s.calculateMediaQualityScore(course)
    score += mediaScore
    factors++
    
    // Duration appropriateness (0-10 points)
    durationScore := s.calculateDurationScore(course)
    score += durationScore
    factors++
    
    return score / float64(factors)
}

// CalculateTitleQualityScore calculates title quality score
func (s *CourseDomainService) calculateTitleQualityScore(title string) float64 {
    score := 0.0
    
    // Length check (0-5 points)
    if len(title) >= 10 && len(title) <= 60 {
        score += 5.0
    } else if len(title) >= 5 && len(title) <= 80 {
        score += 3.0
    } else {
        score += 1.0
    }
    
    // Word count check (0-5 points)
    words := len(strings.Fields(title))
    if words >= 3 && words <= 8 {
        score += 5.0
    } else if words >= 2 && words <= 10 {
        score += 3.0
    } else {
        score += 1.0
    }
    
    // Keyword presence (0-5 points)
    keywords := []string{"course", "learn", "tutorial", "guide", "fundamentals"}
    for _, keyword := range keywords {
        if strings.Contains(strings.ToLower(title), keyword) {
            score += 1.0
            break
        }
    }
    
    // Special characters check (0-5 points)
    if !strings.ContainsAny(title, "!@#$%^&*()") {
        score += 5.0
    } else {
        score += 2.0
    }
    
    return score
}

// CalculateDescriptionQualityScore calculates description quality score
func (s *CourseDomainService) calculateDescriptionQualityScore(description string) float64 {
    score := 0.0
    
    // Length check (0-5 points)
    if len(description) >= 100 && len(description) <= 500 {
        score += 5.0
    } else if len(description) >= 50 && len(description) <= 800 {
        score += 3.0
    } else {
        score += 1.0
    }
    
    // Sentence structure (0-5 points)
    sentences := strings.Split(description, ".")
    if len(sentences) >= 2 && len(sentences) <= 8 {
        score += 5.0
    } else {
        score += 2.0
    }
    
    // Keyword density (0-5 points)
    words := strings.Fields(strings.ToLower(description))
    if len(words) > 0 {
        keywordCount := 0
        keywords := []string{"learn", "understand", "master", "develop", "build", "create"}
        for _, word := range words {
            for _, keyword := range keywords {
                if strings.Contains(word, keyword) {
                    keywordCount++
                    break
                }
            }
        }
        density := float64(keywordCount) / float64(len(words))
        if density >= 0.05 && density <= 0.15 {
            score += 5.0
        } else {
            score += 2.0
        }
    }
    
    // Readability (0-5 points)
    if !strings.ContainsAny(description, "!@#$%^&*()") {
        score += 5.0
    } else {
        score += 2.0
    }
    
    return score
}

// CalculateStructureScore calculates course structure score
func (s *CourseDomainService) calculateStructureScore(course *entities.Course) float64 {
    score := 0.0
    
    // Module count (0-10 points)
    moduleCount := len(course.Modules())
    if moduleCount >= 3 && moduleCount <= 10 {
        score += 10.0
    } else if moduleCount >= 2 && moduleCount <= 15 {
        score += 7.0
    } else {
        score += 3.0
    }
    
    // Lesson distribution (0-10 points)
    totalLessons := 0
    for _, module := range course.Modules() {
        totalLessons += len(module.Lessons())
    }
    
    if totalLessons >= 5 && totalLessons <= 20 {
        score += 10.0
    } else if totalLessons >= 3 && totalLessons <= 30 {
        score += 7.0
    } else {
        score += 3.0
    }
    
    // Module balance (0-10 points)
    if moduleCount > 0 {
        avgLessonsPerModule := float64(totalLessons) / float64(moduleCount)
        if avgLessonsPerModule >= 2.0 && avgLessonsPerModule <= 5.0 {
            score += 10.0
        } else if avgLessonsPerModule >= 1.0 && avgLessonsPerModule <= 8.0 {
            score += 7.0
        } else {
            score += 3.0
        }
    }
    
    return score
}

// CalculateMediaQualityScore calculates media quality score
func (s *CourseDomainService) calculateMediaQualityScore(course *entities.Course) float64 {
    score := 0.0
    totalMedia := 0
    
    for _, module := range course.Modules() {
        for _, lesson := range module.Lessons() {
            totalMedia += len(lesson.Content().Media())
        }
    }
    
    // Media presence (0-10 points)
    if totalMedia > 0 {
        score += 10.0
    } else {
        score += 2.0
    }
    
    // Media distribution (0-10 points)
    totalLessons := 0
    for _, module := range course.Modules() {
        totalLessons += len(module.Lessons())
    }
    
    if totalLessons > 0 {
        mediaRatio := float64(totalMedia) / float64(totalLessons)
        if mediaRatio >= 0.5 {
            score += 10.0
        } else if mediaRatio >= 0.2 {
            score += 7.0
        } else {
            score += 3.0
        }
    }
    
    return score
}

// CalculateDurationScore calculates duration appropriateness score
func (s *CourseDomainService) calculateDurationScore(course *entities.Course) float64 {
    totalDuration := s.calculateTotalDuration(course)
    totalMinutes := totalDuration.TotalMinutes()
    
    score := 0.0
    
    // Duration appropriateness (0-10 points)
    if totalMinutes >= 60 && totalMinutes <= 300 { // 1-5 hours
        score += 10.0
    } else if totalMinutes >= 30 && totalMinutes <= 600 { // 30 minutes - 10 hours
        score += 7.0
    } else if totalMinutes >= 15 && totalMinutes <= 1200 { // 15 minutes - 20 hours
        score += 5.0
    } else {
        score += 2.0
    }
    
    return score
}

// CalculateLessonMetrics calculates lesson-specific metrics
func (s *CourseDomainService) calculateLessonMetrics(course *entities.Course) *LessonMetrics {
    totalLessons := 0
    totalDuration := 0
    typeDistribution := make(map[string]int)
    
    for _, module := range course.Modules() {
        for _, lesson := range module.Lessons() {
            totalLessons++
            totalDuration += lesson.Duration().TotalMinutes()
            typeDistribution[lesson.Type().String()]++
        }
    }
    
    averageDuration := 0.0
    if totalLessons > 0 {
        averageDuration = float64(totalDuration) / float64(totalLessons)
    }
    
    return &LessonMetrics{
        TotalLessons:    totalLessons,
        AverageDuration: averageDuration,
        TypeDistribution: typeDistribution,
    }
}

// CalculateCompletionEstimate calculates estimated completion time
func (s *CourseDomainService) calculateCompletionEstimate(course *entities.Course) time.Duration {
    totalDuration := s.calculateTotalDuration(course)
    
    // Add buffer time for comprehension and practice
    bufferMultiplier := 1.5
    estimatedMinutes := int(float64(totalDuration.TotalMinutes()) * bufferMultiplier)
    
    return time.Duration(estimatedMinutes) * time.Minute
}

// ValidateInstructorPermissions validates instructor permissions
func (s *CourseDomainService) validateInstructorPermissions(
    ctx context.Context,
    course *entities.Course,
) error {
    instructor := course.Instructor()
    
    // Check if instructor is active
    if instructor.IsEmpty() {
        return errors.New("instructor is required")
    }
    
    // Check instructor subscription status
    // This would typically check against a subscription service
    // For now, assume all instructors are valid
    
    return nil
}

// CheckPublishingBusinessRules checks business rules for publishing
func (s *CourseDomainService) checkPublishingBusinessRules(
    ctx context.Context,
    course *entities.Course,
) error {
    // Check if course has been reviewed
    // This would typically check against a review system
    
    // Check if instructor has publishing permissions
    // This would check instructor subscription level
    
    // Check if course meets quality standards
    qualityScore := s.calculateContentQualityScore(course)
    if qualityScore < 60.0 {
        return fmt.Errorf("course quality score %.1f is below minimum threshold of 60", qualityScore)
    }
    
    return nil
}

// ValidateInstructor validates instructor exists and is active
func (s *CourseDomainService) validateInstructor(
    ctx context.Context,
    instructorID int,
) (*entities.Instructor, error) {
    instructor, err := s.instructorRepo.FindByID(ctx, instructorID)
    if err != nil {
        return nil, fmt.Errorf("instructor not found: %w", err)
    }
    
    if instructor.IsEmpty() {
        return nil, errors.New("instructor is inactive")
    }
    
    return instructor, nil
}

// ValidateCategory validates category exists
func (s *CourseDomainService) validateCategory(
    ctx context.Context,
    categoryID string,
) (*entities.Category, error) {
    category, err := s.categoryRepo.FindByID(ctx, categoryID)
    if err != nil {
        return nil, fmt.Errorf("category not found: %w", err)
    }
    
    return category, nil
}

// CreateCourseWithBusinessRules creates course with business rules
func (s *CourseDomainService) createCourseWithBusinessRules(
    req CreateCourseRequest,
    instructor *entities.Instructor,
    category *entities.Category,
) (*entities.Course, error) {
    // Create value objects
    title, err := valueobjects.NewCourseTitle(req.Title)
    if err != nil {
        return nil, fmt.Errorf("invalid title: %w", err)
    }
    
    description, err := entities.NewCourseDescription(req.Description)
    if err != nil {
        return nil, fmt.Errorf("invalid description: %w", err)
    }
    
    // Create metadata
    metadata, err := s.createCourseMetadata(req, category)
    if err != nil {
        return nil, fmt.Errorf("invalid metadata: %w", err)
    }
    
    // Create course
    course, err := entities.NewCourse(title, description, *instructor, metadata)
    if err != nil {
        return nil, fmt.Errorf("failed to create course: %w", err)
    }
    
    return course, nil
}

// CreateCourseMetadata creates course metadata
func (s *CourseDomainService) createCourseMetadata(
    req CreateCourseRequest,
    category *entities.Category,
) (entities.CourseMetadata, error) {
    // Create tags
    tags := make([]entities.Tag, 0, len(req.Tags))
    for _, tagName := range req.Tags {
        tag, err := entities.NewTag(tagName)
        if err != nil {
            return entities.CourseMetadata{}, fmt.Errorf("invalid tag: %w", err)
        }
        tags = append(tags, tag)
    }
    
    // Create difficulty
    difficulty, err := valueobjects.NewDifficulty(req.Difficulty)
    if err != nil {
        return entities.CourseMetadata{}, fmt.Errorf("invalid difficulty: %w", err)
    }
    
    // Create duration
    duration, err := valueobjects.NewDuration(req.DurationHours, req.DurationMinutes)
    if err != nil {
        return entities.CourseMetadata{}, fmt.Errorf("invalid duration: %w", err)
    }
    
    // Create language
    language, err := entities.NewLanguage(req.Language)
    if err != nil {
        return entities.CourseMetadata{}, fmt.Errorf("invalid language: %w", err)
    }
    
    // Create prerequisites
    prerequisites := make([]entities.Prerequisite, 0, len(req.Prerequisites))
    for _, prereqReq := range req.Prerequisites {
        courseID, err := valueobjects.NewCourseID(prereqReq.CourseID)
        if err != nil {
            return entities.CourseMetadata{}, fmt.Errorf("invalid prerequisite course ID: %w", err)
        }
        
        prereq, err := entities.NewPrerequisite(courseID, prereqReq.Title, prereqReq.Required)
        if err != nil {
            return entities.CourseMetadata{}, fmt.Errorf("invalid prerequisite: %w", err)
        }
        prerequisites = append(prerequisites, prereq)
    }
    
    return entities.CourseMetadata{
        category:      *category,
        tags:          tags,
        difficulty:    difficulty,
        duration:      duration,
        language:      language,
        prerequisites: prerequisites,
    }, nil
}

// Request DTOs
type CreateCourseRequest struct {
    Title         string
    Description   string
    InstructorID  int
    CategoryID    string
    Tags          []string
    Difficulty    string
    DurationHours int
    DurationMinutes int
    Language      string
    Prerequisites []PrerequisiteRequest
}

type PrerequisiteRequest struct {
    CourseID string
    Title    string
    Required bool
}

// Metrics DTOs
type CourseMetrics struct {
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

type LessonMetrics struct {
    TotalLessons    int            `json:"total_lessons"`
    AverageDuration float64        `json:"average_duration"`
    TypeDistribution map[string]int `json:"type_distribution"`
}

// Domain Events
type CourseCreatedEvent struct {
    CourseID     string
    InstructorID int
    Title        string
    CategoryID   string
    CreatedAt    time.Time
}

func (e *CourseCreatedEvent) EventType() string {
    return "course.created"
}

func (e *CourseCreatedEvent) AggregateID() string {
    return e.CourseID
}

func (e *CourseCreatedEvent) OccurredAt() time.Time {
    return e.CreatedAt
}

func (e *CourseCreatedEvent) Data() interface{} {
    return e
}

type CoursePublishedEvent struct {
    CourseID     string
    InstructorID int
    Title        string
    PublishedAt  time.Time
}

func (e *CoursePublishedEvent) EventType() string {
    return "course.published"
}

func (e *CoursePublishedEvent) AggregateID() string {
    return e.CourseID
}

func (e *CoursePublishedEvent) OccurredAt() time.Time {
    return e.PublishedAt
}

func (e *CoursePublishedEvent) Data() interface{} {
    return e
}
```

## 🔄 **Step 3: Implement Workflow Orchestration**

### Create Course Publishing Workflow

Create `internal/course/domain/workflows/course_publishing_workflow.go`:

```go
package workflows

import (
    "context"
    "fmt"
    "time"

    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/services"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

// CoursePublishingWorkflow orchestrates the course publishing process
type CoursePublishingWorkflow struct {
    domainService *services.CourseDomainService
    logger        *logrus.Logger
    eventPublisher services.DomainEventPublisher
}

type WorkflowStep interface {
    Execute(ctx context.Context, data WorkflowData) error
    CanRetry() bool
    MaxRetries() int
    Timeout() time.Duration
}

type WorkflowData struct {
    CourseID     valueobjects.CourseID
    InstructorID int
    Title        string
    Metadata     map[string]interface{}
}

func NewCoursePublishingWorkflow(
    domainService *services.CourseDomainService,
    logger *logrus.Logger,
    eventPublisher services.DomainEventPublisher,
) *CoursePublishingWorkflow {
    return &CoursePublishingWorkflow{
        domainService: domainService,
        logger:        logger,
        eventPublisher: eventPublisher,
    }
}

// ExecutePublishingWorkflow executes the complete publishing workflow
func (w *CoursePublishingWorkflow) ExecutePublishingWorkflow(
    ctx context.Context,
    courseID valueobjects.CourseID,
) error {
    // Get course
    course, err := w.domainService.courseRepo.FindByID(ctx, courseID)
    if err != nil {
        return fmt.Errorf("failed to find course: %w", err)
    }
    
    workflowData := WorkflowData{
        CourseID:     courseID,
        InstructorID: course.Instructor().ID(),
        Title:        course.Title().String(),
        Metadata:     make(map[string]interface{}),
    }
    
    // Define workflow steps
    steps := []WorkflowStep{
        &ContentValidationStep{domainService: w.domainService},
        &QualityCheckStep{domainService: w.domainService},
        &InstructorPermissionStep{domainService: w.domainService},
        &BusinessRulesStep{domainService: w.domainService},
        &PublishingStep{domainService: w.domainService},
        &NotificationStep{domainService: w.domainService, eventPublisher: w.eventPublisher},
    }
    
    // Execute steps
    for i, step := range steps {
        w.logger.WithFields(logrus.Fields{
            "step":      i + 1,
            "total":     len(steps),
            "course_id": courseID.String(),
        }).Info("Executing workflow step")
        
        if err := w.executeStep(ctx, step, workflowData); err != nil {
            w.logger.WithError(err).WithFields(logrus.Fields{
                "step":      i + 1,
                "course_id": courseID.String(),
            }).Error("Workflow step failed")
            return fmt.Errorf("workflow step %d failed: %w", i+1, err)
        }
    }
    
    w.logger.WithFields(logrus.Fields{
        "course_id": courseID.String(),
        "steps":     len(steps),
    }).Info("Course publishing workflow completed successfully")
    
    return nil
}

// ExecuteStep executes a single workflow step with retry logic
func (w *CoursePublishingWorkflow) executeStep(
    ctx context.Context,
    step WorkflowStep,
    data WorkflowData,
) error {
    maxRetries := step.MaxRetries()
    timeout := step.Timeout()
    
    for attempt := 0; attempt <= maxRetries; attempt++ {
        if attempt > 0 {
            w.logger.WithFields(logrus.Fields{
                "attempt": attempt,
                "max_retries": maxRetries,
            }).Info("Retrying workflow step")
        }
        
        // Create timeout context
        stepCtx, cancel := context.WithTimeout(ctx, timeout)
        defer cancel()
        
        // Execute step
        err := step.Execute(stepCtx, data)
        if err == nil {
            return nil
        }
        
        w.logger.WithError(err).WithFields(logrus.Fields{
            "attempt": attempt,
            "max_retries": maxRetries,
        }).Warn("Workflow step failed")
        
        // Check if we can retry
        if !step.CanRetry() || attempt >= maxRetries {
            return err
        }
        
        // Wait before retry
        time.Sleep(time.Duration(attempt+1) * time.Second)
    }
    
    return fmt.Errorf("workflow step failed after %d attempts", maxRetries+1)
}

// ContentValidationStep validates course content
type ContentValidationStep struct {
    domainService *services.CourseDomainService
}

func (s *ContentValidationStep) Execute(ctx context.Context, data WorkflowData) error {
    course, err := s.domainService.courseRepo.FindByID(ctx, data.CourseID)
    if err != nil {
        return fmt.Errorf("failed to find course: %w", err)
    }
    
    return s.domainService.validateCourseContent(course)
}

func (s *ContentValidationStep) CanRetry() bool { return false }
func (s *ContentValidationStep) MaxRetries() int { return 0 }
func (s *ContentValidationStep) Timeout() time.Duration { return 30 * time.Second }

// QualityCheckStep performs quality checks
type QualityCheckStep struct {
    domainService *services.CourseDomainService
}

func (s *QualityCheckStep) Execute(ctx context.Context, data WorkflowData) error {
    course, err := s.domainService.courseRepo.FindByID(ctx, data.CourseID)
    if err != nil {
        return fmt.Errorf("failed to find course: %w", err)
    }
    
    qualityScore := s.domainService.calculateContentQualityScore(course)
    if qualityScore < 60.0 {
        return fmt.Errorf("course quality score %.1f is below minimum threshold", qualityScore)
    }
    
    data.Metadata["quality_score"] = qualityScore
    return nil
}

func (s *QualityCheckStep) CanRetry() bool { return false }
func (s *QualityCheckStep) MaxRetries() int { return 0 }
func (s *QualityCheckStep) Timeout() time.Duration { return 60 * time.Second }

// InstructorPermissionStep checks instructor permissions
type InstructorPermissionStep struct {
    domainService *services.CourseDomainService
}

func (s *InstructorPermissionStep) Execute(ctx context.Context, data WorkflowData) error {
    course, err := s.domainService.courseRepo.FindByID(ctx, data.CourseID)
    if err != nil {
        return fmt.Errorf("failed to find course: %w", err)
    }
    
    return s.domainService.validateInstructorPermissions(ctx, course)
}

func (s *InstructorPermissionStep) CanRetry() bool { return true }
func (s *InstructorPermissionStep) MaxRetries() int { return 3 }
func (s *InstructorPermissionStep) Timeout() time.Duration { return 30 * time.Second }

// BusinessRulesStep checks business rules
type BusinessRulesStep struct {
    domainService *services.CourseDomainService
}

func (s *BusinessRulesStep) Execute(ctx context.Context, data WorkflowData) error {
    course, err := s.domainService.courseRepo.FindByID(ctx, data.CourseID)
    if err != nil {
        return fmt.Errorf("failed to find course: %w", err)
    }
    
    return s.domainService.checkPublishingBusinessRules(ctx, course)
}

func (s *BusinessRulesStep) CanRetry() bool { return true }
func (s *BusinessRulesStep) MaxRetries() int { return 2 }
func (s *BusinessRulesStep) Timeout() time.Duration { return 45 * time.Second }

// PublishingStep publishes the course
type PublishingStep struct {
    domainService *services.CourseDomainService
}

func (s *PublishingStep) Execute(ctx context.Context, data WorkflowData) error {
    return s.domainService.PublishCourseWithBusinessRules(ctx, data.CourseID)
}

func (s *PublishingStep) CanRetry() bool { return true }
func (s *PublishingStep) MaxRetries() int { return 3 }
func (s *PublishingStep) Timeout() time.Duration { return 30 * time.Second }

// NotificationStep sends notifications
type NotificationStep struct {
    domainService *services.CourseDomainService
    eventPublisher services.DomainEventPublisher
}

func (s *NotificationStep) Execute(ctx context.Context, data WorkflowData) error {
    // Send instructor notification
    instructorEvent := &InstructorNotificationEvent{
        InstructorID: data.InstructorID,
        CourseID:     data.CourseID.String(),
        Title:        data.Title,
        Message:      "Your course has been published successfully",
        SentAt:       time.Now(),
    }
    
    if err := s.eventPublisher.Publish(ctx, instructorEvent); err != nil {
        return fmt.Errorf("failed to send instructor notification: %w", err)
    }
    
    // Send system notification
    systemEvent := &SystemNotificationEvent{
        Type:        "course_published",
        CourseID:    data.CourseID.String(),
        Title:       data.Title,
        Message:     fmt.Sprintf("Course '%s' has been published", data.Title),
        SentAt:      time.Now(),
    }
    
    if err := s.eventPublisher.Publish(ctx, systemEvent); err != nil {
        return fmt.Errorf("failed to send system notification: %w", err)
    }
    
    return nil
}

func (s *NotificationStep) CanRetry() bool { return true }
func (s *NotificationStep) MaxRetries() int { return 2 }
func (s *NotificationStep) Timeout() time.Duration { return 15 * time.Second }

// Notification Events
type InstructorNotificationEvent struct {
    InstructorID int
    CourseID     string
    Title        string
    Message      string
    SentAt       time.Time
}

func (e *InstructorNotificationEvent) EventType() string {
    return "instructor.notification"
}

func (e *InstructorNotificationEvent) AggregateID() string {
    return fmt.Sprintf("instructor_%d", e.InstructorID)
}

func (e *InstructorNotificationEvent) OccurredAt() time.Time {
    return e.SentAt
}

func (e *InstructorNotificationEvent) Data() interface{} {
    return e
}

type SystemNotificationEvent struct {
    Type     string
    CourseID string
    Title    string
    Message  string
    SentAt   time.Time
}

func (e *SystemNotificationEvent) EventType() string {
    return "system.notification"
}

func (e *SystemNotificationEvent) AggregateID() string {
    return e.CourseID
}

func (e *SystemNotificationEvent) OccurredAt() time.Time {
    return e.SentAt
}

func (e *SystemNotificationEvent) Data() interface{} {
    return e
}
```

## 🧪 **Step 4: Write Comprehensive Tests**

### Create Domain Service Tests

Create `tests/business/unit/services/course_domain_service_test.go`:

```go
package unit

import (
    "context"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/services"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

// Mock repositories
type MockCourseRepository struct {
    mock.Mock
}

func (m *MockCourseRepository) Save(ctx context.Context, course *entities.Course) error {
    args := m.Called(ctx, course)
    return args.Error(0)
}

func (m *MockCourseRepository) FindByID(ctx context.Context, id valueobjects.CourseID) (*entities.Course, error) {
    args := m.Called(ctx, id)
    return args.Get(0).(*entities.Course), args.Error(1)
}

func (m *MockCourseRepository) FindByInstructor(ctx context.Context, instructorID int) ([]*entities.Course, error) {
    args := m.Called(ctx, instructorID)
    return args.Get(0).([]*entities.Course), args.Error(1)
}

func (m *MockCourseRepository) FindByCategory(ctx context.Context, categoryID string) ([]*entities.Course, error) {
    args := m.Called(ctx, categoryID)
    return args.Get(0).([]*entities.Course), args.Error(1)
}

func (m *MockCourseRepository) FindBySpecification(ctx context.Context, spec services.CourseSpecification) ([]*entities.Course, error) {
    args := m.Called(ctx, spec)
    return args.Get(0).([]*entities.Course), args.Error(1)
}

type MockInstructorRepository struct {
    mock.Mock
}

func (m *MockInstructorRepository) FindByID(ctx context.Context, id int) (*entities.Instructor, error) {
    args := m.Called(ctx, id)
    return args.Get(0).(*entities.Instructor), args.Error(1)
}

func (m *MockInstructorRepository) FindByEmail(ctx context.Context, email string) (*entities.Instructor, error) {
    args := m.Called(ctx, email)
    return args.Get(0).(*entities.Instructor), args.Error(1)
}

func (m *MockInstructorRepository) Save(ctx context.Context, instructor *entities.Instructor) error {
    args := m.Called(ctx, instructor)
    return args.Error(0)
}

type MockCategoryRepository struct {
    mock.Mock
}

func (m *MockCategoryRepository) FindByID(ctx context.Context, id string) (*entities.Category, error) {
    args := m.Called(ctx, id)
    return args.Get(0).(*entities.Category), args.Error(1)
}

func (m *MockCategoryRepository) FindByParent(ctx context.Context, parentID string) ([]*entities.Category, error) {
    args := m.Called(ctx, parentID)
    return args.Get(0).([]*entities.Category), args.Error(1)
}

func (m *MockCategoryRepository) Save(ctx context.Context, category *entities.Category) error {
    args := m.Called(ctx, category)
    return args.Error(0)
}

type MockEventPublisher struct {
    mock.Mock
}

func (m *MockEventPublisher) Publish(ctx context.Context, event services.DomainEvent) error {
    args := m.Called(ctx, event)
    return args.Error(0)
}

func TestCourseDomainService_CreateCourseWithValidation(t *testing.T) {
    // Setup
    mockCourseRepo := &MockCourseRepository{}
    mockInstructorRepo := &MockInstructorRepository{}
    mockCategoryRepo := &MockCategoryRepository{}
    mockEventPublisher := &MockEventPublisher{}
    mockLogger := &MockLogger{}
    
    service := services.NewCourseDomainService(
        mockCourseRepo,
        mockInstructorRepo,
        mockCategoryRepo,
        mockLogger,
        mockEventPublisher,
    )
    
    t.Run("Successful Course Creation", func(t *testing.T) {
        // Mock instructor
        instructor := &entities.Instructor{
            ID:    1,
            Name:  "John Doe",
            Email: "john@example.com",
        }
        mockInstructorRepo.On("FindByID", mock.Anything, 1).Return(instructor, nil)
        
        // Mock category
        category := &entities.Category{
            ID:   "programming",
            Name: "Programming",
        }
        mockCategoryRepo.On("FindByID", mock.Anything, "programming").Return(category, nil)
        
        // Mock course limits check
        mockCourseRepo.On("FindByInstructor", mock.Anything, 1).Return([]*entities.Course{}, nil)
        
        // Mock course save
        mockCourseRepo.On("Save", mock.Anything, mock.Anything).Return(nil)
        
        // Mock event publishing
        mockEventPublisher.On("Publish", mock.Anything, mock.Anything).Return(nil)
        
        // Create request
        req := services.CreateCourseRequest{
            Title:        "Go Programming Fundamentals",
            Description: "Learn Go programming from scratch",
            InstructorID: 1,
            CategoryID:   "programming",
            Tags:         []string{"go", "programming"},
            Difficulty:   "beginner",
            DurationHours: 10,
            DurationMinutes: 30,
            Language:     "en",
        }
        
        // Execute
        course, err := service.CreateCourseWithValidation(context.Background(), req)
        
        // Assertions
        assert.NoError(t, err)
        assert.NotNil(t, course)
        assert.Equal(t, "Go Programming Fundamentals", course.Title().String())
        assert.Equal(t, entities.CourseStatusDraft, course.Status())
        
        // Verify mocks
        mockInstructorRepo.AssertExpectations(t)
        mockCategoryRepo.AssertExpectations(t)
        mockCourseRepo.AssertExpectations(t)
        mockEventPublisher.AssertExpectations(t)
    })
    
    t.Run("Instructor Not Found", func(t *testing.T) {
        // Mock instructor not found
        mockInstructorRepo.On("FindByID", mock.Anything, 1).Return(nil, assert.AnError)
        
        // Create request
        req := services.CreateCourseRequest{
            Title:        "Go Programming Fundamentals",
            Description: "Learn Go programming from scratch",
            InstructorID: 1,
            CategoryID:   "programming",
        }
        
        // Execute
        course, err := service.CreateCourseWithValidation(context.Background(), req)
        
        // Assertions
        assert.Error(t, err)
        assert.Nil(t, course)
        assert.Contains(t, err.Error(), "instructor validation failed")
        
        // Verify mocks
        mockInstructorRepo.AssertExpectations(t)
    })
    
    t.Run("Category Not Found", func(t *testing.T) {
        // Mock instructor
        instructor := &entities.Instructor{
            ID:    1,
            Name:  "John Doe",
            Email: "john@example.com",
        }
        mockInstructorRepo.On("FindByID", mock.Anything, 1).Return(instructor, nil)
        
        // Mock category not found
        mockCategoryRepo.On("FindByID", mock.Anything, "programming").Return(nil, assert.AnError)
        
        // Create request
        req := services.CreateCourseRequest{
            Title:        "Go Programming Fundamentals",
            Description: "Learn Go programming from scratch",
            InstructorID: 1,
            CategoryID:   "programming",
        }
        
        // Execute
        course, err := service.CreateCourseWithValidation(context.Background(), req)
        
        // Assertions
        assert.Error(t, err)
        assert.Nil(t, course)
        assert.Contains(t, err.Error(), "category validation failed")
        
        // Verify mocks
        mockInstructorRepo.AssertExpectations(t)
        mockCategoryRepo.AssertExpectations(t)
    })
}

func TestCourseDomainService_PublishCourseWithBusinessRules(t *testing.T) {
    // Setup
    mockCourseRepo := &MockCourseRepository{}
    mockInstructorRepo := &MockInstructorRepository{}
    mockCategoryRepo := &MockCategoryRepository{}
    mockEventPublisher := &MockEventPublisher{}
    mockLogger := &MockLogger{}
    
    service := services.NewCourseDomainService(
        mockCourseRepo,
        mockInstructorRepo,
        mockCategoryRepo,
        mockLogger,
        mockEventPublisher,
    )
    
    t.Run("Successful Course Publishing", func(t *testing.T) {
        // Create test course
        course := createTestCourse()
        
        // Mock course find
        mockCourseRepo.On("FindByID", mock.Anything, course.ID()).Return(course, nil)
        
        // Mock course save
        mockCourseRepo.On("Save", mock.Anything, mock.Anything).Return(nil)
        
        // Mock event publishing
        mockEventPublisher.On("Publish", mock.Anything, mock.Anything).Return(nil)
        
        // Execute
        err := service.PublishCourseWithBusinessRules(context.Background(), course.ID())
        
        // Assertions
        assert.NoError(t, err)
        assert.Equal(t, entities.CourseStatusPublished, course.Status())
        
        // Verify mocks
        mockCourseRepo.AssertExpectations(t)
        mockEventPublisher.AssertExpectations(t)
    })
    
    t.Run("Course Not Found", func(t *testing.T) {
        courseID := valueobjects.NewCourseIDFromUUID()
        
        // Mock course not found
        mockCourseRepo.On("FindByID", mock.Anything, courseID).Return(nil, assert.AnError)
        
        // Execute
        err := service.PublishCourseWithBusinessRules(context.Background(), courseID)
        
        // Assertions
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "failed to find course")
        
        // Verify mocks
        mockCourseRepo.AssertExpectations(t)
    })
}

func TestCourseDomainService_CalculateCourseMetrics(t *testing.T) {
    // Setup
    mockCourseRepo := &MockCourseRepository{}
    mockInstructorRepo := &MockInstructorRepository{}
    mockCategoryRepo := &MockCategoryRepository{}
    mockEventPublisher := &MockEventPublisher{}
    mockLogger := &MockLogger{}
    
    service := services.NewCourseDomainService(
        mockCourseRepo,
        mockInstructorRepo,
        mockCategoryRepo,
        mockLogger,
        mockEventPublisher,
    )
    
    t.Run("Calculate Metrics Successfully", func(t *testing.T) {
        // Create test course with modules and lessons
        course := createTestCourseWithContent()
        
        // Mock course find
        mockCourseRepo.On("FindByID", mock.Anything, course.ID()).Return(course, nil)
        
        // Execute
        metrics, err := service.CalculateCourseMetrics(context.Background(), course.ID())
        
        // Assertions
        assert.NoError(t, err)
        assert.NotNil(t, metrics)
        assert.Equal(t, course.ID().String(), metrics.CourseID)
        assert.Equal(t, course.Title().String(), metrics.Title)
        assert.Greater(t, metrics.ContentQualityScore, 0.0)
        assert.Greater(t, metrics.LessonCount, 0)
        
        // Verify mocks
        mockCourseRepo.AssertExpectations(t)
    })
}

func createTestCourse() *entities.Course {
    title, _ := valueobjects.NewCourseTitle("Test Course")
    description, _ := entities.NewCourseDescription("Test Description")
    instructor, _ := entities.NewInstructor(1, "John Doe", "john@example.com")
    metadata := entities.CourseMetadata{}
    
    course, _ := entities.NewCourse(title, description, instructor, metadata)
    return course
}

func createTestCourseWithContent() *entities.Course {
    course := createTestCourse()
    
    // Add modules and lessons
    // Implementation would add test modules and lessons
    
    return course
}
```

## 🚀 **Step 5: Create Main Application**

### Update Course Service

Create `cmd/course/main.go`:

```go
package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/course/application/services"
    "microservice-lms-learning/internal/course/domain/services"
    "microservice-lms-learning/internal/course/handler"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Printf("Warning: .env file not found: %v", err)
    }
    
    // Setup logger
    logger := logrus.New()
    logger.SetFormatter(&logrus.JSONFormatter{})
    logger.SetLevel(logrus.InfoLevel)
    
    // Initialize repositories
    courseRepo := repositories.NewCourseRepository()
    instructorRepo := repositories.NewInstructorRepository()
    categoryRepo := repositories.NewCategoryRepository()
    
    // Initialize event publisher
    eventPublisher := events.NewEventPublisher()
    
    // Initialize domain service
    domainService := services.NewCourseDomainService(
        courseRepo,
        instructorRepo,
        categoryRepo,
        logger,
        eventPublisher,
    )
    
    // Initialize application service
    appService := services.NewCourseApplicationService(domainService, logger)
    
    // Initialize course handler
    courseHandler := handler.NewCourseHandler(appService, logger)
    
    // Setup Gin
    gin.SetMode(getEnv("GIN_MODE", "debug"))
    router := gin.New()
    
    // Global middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    
    // API routes
    api := router.Group("/api/v1")
    {
        // Course routes
        api.POST("/courses", courseHandler.CreateCourse)
        api.GET("/courses", courseHandler.GetCourses)
        api.GET("/courses/:id", courseHandler.GetCourse)
        api.PUT("/courses/:id", courseHandler.UpdateCourse)
        api.DELETE("/courses/:id", courseHandler.DeleteCourse)
        api.POST("/courses/:id/publish", courseHandler.PublishCourse)
        api.POST("/courses/:id/archive", courseHandler.ArchiveCourse)
        api.GET("/courses/:id/metrics", courseHandler.GetCourseMetrics)
        
        // Module routes
        api.POST("/courses/:id/modules", courseHandler.AddModule)
        api.PUT("/courses/:id/modules/:moduleId", courseHandler.UpdateModule)
        api.DELETE("/courses/:id/modules/:moduleId", courseHandler.RemoveModule)
        
        // Health check
        api.GET("/health", courseHandler.HealthCheck)
    }
    
    // Start server
    port := getEnv("COURSE_PORT", "8083")
    logger.WithField("port", port).Info("Starting Course Service with Business Logic")
    
    if err := router.Run(":" + port); err != nil {
        logger.Fatal("Failed to start server:", err)
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

## 🧪 **Step 6: Run Tests and Start Service**

### Run Tests

```bash
# Run unit tests
go test ./tests/business/unit/... -v

# Run integration tests
go test ./tests/business/integration/... -v

# Run all tests with coverage
go test ./... -v -cover
```

### Start Service

```bash
# Start the course service
go run cmd/course/main.go
```

### Test the API

```bash
# Create a course with business validation
curl -X POST http://localhost:8083/api/v1/courses \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Go Programming Fundamentals",
    "description": "Learn Go programming from scratch with comprehensive examples and hands-on projects",
    "instructor_id": 1,
    "category_id": "programming",
    "tags": ["go", "programming", "backend"],
    "difficulty": "beginner",
    "duration_hours": 10,
    "duration_minutes": 30,
    "language": "en"
  }'

# Publish course with business rules
curl -X POST http://localhost:8083/api/v1/courses/{course-id}/publish

# Get course metrics
curl http://localhost:8083/api/v1/courses/{course-id}/metrics
```

## 🎯 **Exercise Completion Checklist**

- [ ] **Domain Services implemented** for complex business operations
- [ ] **Business Rules Engine implemented** with validation chains
- [ ] **Workflow Orchestration implemented** for business processes
- [ ] **Quality Scoring implemented** with comprehensive algorithms
- [ ] **Business Event Handlers implemented** for domain events
- [ ] **Business Rule Validators implemented** with comprehensive checks
- [ ] **Business Calculations implemented** and algorithms
- [ ] **Business Notifications implemented** and alerting systems
- [ ] **Comprehensive tests written** for all business logic
- [ ] **Main application updated** with business logic integration

## 🚀 **Next Steps**

After completing this exercise, you'll be ready for:
- **LESSON_13_COURSE_SERVICE_3_EVENTS.md** - Event-driven patterns
- **EXERCISE_13_COURSE_SERVICE_3_EVENTS.md** - Event implementation exercise
- **LESSON_14_COURSE_SERVICE_4_API.md** - API implementation
- **EXERCISE_14_COURSE_SERVICE_4_API.md** - API implementation exercise

This exercise provides comprehensive business logic implementation with domain services, workflow orchestration, quality scoring, and complex validation patterns for the Course Service!
