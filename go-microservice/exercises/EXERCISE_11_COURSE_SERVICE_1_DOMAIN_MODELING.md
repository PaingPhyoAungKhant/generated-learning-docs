# 🏋️ Exercise 11: Course Service Domain Modeling Implementation

## 🎯 Exercise Objectives

By the end of this exercise, you will:
- **Build comprehensive domain models** using DDD principles
- **Implement value objects** with proper validation
- **Create entities** with business logic encapsulation
- **Build aggregate roots** with proper boundaries
- **Implement domain services** for complex operations
- **Create domain specifications** for business rules
- **Build domain factories** for object creation
- **Implement domain events** for business processes
- **Create comprehensive tests** for domain logic
- **Design repository interfaces** for persistence

## 🚀 **Step 1: Project Setup**

### Create Domain Structure

```bash
mkdir -p internal/course/domain/{entities,valueobjects,services,specifications,factories,events}
mkdir -p internal/course/domain/repositories
mkdir -p tests/domain/{unit,integration}
```

### Install Dependencies

```bash
# UUID generation
go get github.com/google/uuid

# Testing utilities
go get github.com/stretchr/testify/assert
go get github.com/stretchr/testify/mock
go get github.com/stretchr/testify/suite

# Validation
go get github.com/go-playground/validator/v10
```

## 🎯 **Step 2: Implement Value Objects**

### Create Course Value Objects

Create `internal/course/domain/valueobjects/course_id.go`:

```go
package valueobjects

import (
    "errors"
    "github.com/google/uuid"
)

// CourseID is a value object representing course identity
type CourseID struct {
    value string
}

func NewCourseID(id string) (CourseID, error) {
    if id == "" {
        return CourseID{}, errors.New("course ID cannot be empty")
    }
    
    // Validate UUID format if provided
    if _, err := uuid.Parse(id); err != nil {
        return CourseID{}, errors.New("course ID must be a valid UUID")
    }
    
    return CourseID{value: id}, nil
}

func NewCourseIDFromUUID() CourseID {
    return CourseID{value: uuid.New().String()}
}

func (c CourseID) String() string {
    return c.value
}

func (c CourseID) Equals(other CourseID) bool {
    return c.value == other.value
}

func (c CourseID) IsEmpty() bool {
    return c.value == ""
}
```

Create `internal/course/domain/valueobjects/course_title.go`:

```go
package valueobjects

import (
    "errors"
    "strings"
)

// CourseTitle is a value object for course titles
type CourseTitle struct {
    value string
}

func NewCourseTitle(title string) (CourseTitle, error) {
    trimmed := strings.TrimSpace(title)
    
    if len(trimmed) < 3 {
        return CourseTitle{}, errors.New("course title must be at least 3 characters")
    }
    
    if len(trimmed) > 100 {
        return CourseTitle{}, errors.New("course title cannot exceed 100 characters")
    }
    
    return CourseTitle{value: trimmed}, nil
}

func (t CourseTitle) String() string {
    return t.value
}

func (t CourseTitle) Equals(other CourseTitle) bool {
    return t.value == other.value
}

func (t CourseTitle) Length() int {
    return len(t.value)
}

func (t CourseTitle) IsEmpty() bool {
    return t.value == ""
}
```

Create `internal/course/domain/valueobjects/duration.go`:

```go
package valueobjects

import (
    "errors"
    "fmt"
    "time"
)

// Duration represents course duration
type Duration struct {
    hours   int
    minutes int
}

func NewDuration(hours, minutes int) (Duration, error) {
    if hours < 0 || minutes < 0 {
        return Duration{}, errors.New("duration cannot be negative")
    }
    
    if minutes >= 60 {
        return Duration{}, errors.New("minutes cannot exceed 59")
    }
    
    return Duration{hours: hours, minutes: minutes}, nil
}

func NewDurationFromMinutes(totalMinutes int) (Duration, error) {
    if totalMinutes < 0 {
        return Duration{}, errors.New("duration cannot be negative")
    }
    
    hours := totalMinutes / 60
    minutes := totalMinutes % 60
    
    return Duration{hours: hours, minutes: minutes}, nil
}

func (d Duration) Hours() int {
    return d.hours
}

func (d Duration) Minutes() int {
    return d.minutes
}

func (d Duration) TotalMinutes() int {
    return d.hours*60 + d.minutes
}

func (d Duration) TotalHours() float64 {
    return float64(d.TotalMinutes()) / 60.0
}

func (d Duration) String() string {
    if d.hours > 0 {
        return fmt.Sprintf("%dh %dm", d.hours, d.minutes)
    }
    return fmt.Sprintf("%dm", d.minutes)
}

func (d Duration) Add(other Duration) Duration {
    totalMinutes := d.TotalMinutes() + other.TotalMinutes()
    hours := totalMinutes / 60
    minutes := totalMinutes % 60
    
    return Duration{hours: hours, minutes: minutes}
}

func (d Duration) Equals(other Duration) bool {
    return d.TotalMinutes() == other.TotalMinutes()
}

func (d Duration) IsEmpty() bool {
    return d.TotalMinutes() == 0
}

func (d Duration) ToTimeDuration() time.Duration {
    return time.Duration(d.TotalMinutes()) * time.Minute
}
```

Create `internal/course/domain/valueobjects/difficulty.go`:

```go
package valueobjects

import (
    "errors"
    "strings"
)

// Difficulty represents course difficulty level
type Difficulty int

const (
    DifficultyBeginner Difficulty = iota
    DifficultyIntermediate
    DifficultyAdvanced
    DifficultyExpert
)

func NewDifficulty(level string) (Difficulty, error) {
    switch strings.ToLower(level) {
    case "beginner":
        return DifficultyBeginner, nil
    case "intermediate":
        return DifficultyIntermediate, nil
    case "advanced":
        return DifficultyAdvanced, nil
    case "expert":
        return DifficultyExpert, nil
    default:
        return DifficultyBeginner, errors.New("invalid difficulty level")
    }
}

func (d Difficulty) String() string {
    switch d {
    case DifficultyBeginner:
        return "beginner"
    case DifficultyIntermediate:
        return "intermediate"
    case DifficultyAdvanced:
        return "advanced"
    case DifficultyExpert:
        return "expert"
    default:
        return "unknown"
    }
}

func (d Difficulty) Int() int {
    return int(d)
}

func (d Difficulty) IsValid() bool {
    return d >= DifficultyBeginner && d <= DifficultyExpert
}

func (d Difficulty) CanAccess(required Difficulty) bool {
    return d >= required
}
```

## 🏗️ **Step 3: Implement Entities**

### Create Course Entity

Create `internal/course/domain/entities/course.go`:

```go
package entities

import (
    "errors"
    "fmt"
    "time"

    "github.com/google/uuid"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

// Course represents the main aggregate root for course management
type Course struct {
    id          valueobjects.CourseID
    title       valueobjects.CourseTitle
    description CourseDescription
    instructor  Instructor
    status      CourseStatus
    metadata    CourseMetadata
    modules     []Module
    createdAt   time.Time
    updatedAt   time.Time
    version     int
}

// CourseDescription is a value object for course descriptions
type CourseDescription struct {
    value string
}

func NewCourseDescription(description string) (CourseDescription, error) {
    if len(description) > 1000 {
        return CourseDescription{}, errors.New("course description cannot exceed 1000 characters")
    }
    return CourseDescription{value: description}, nil
}

func (d CourseDescription) String() string {
    return d.value
}

// CourseStatus represents the lifecycle state of a course
type CourseStatus int

const (
    CourseStatusDraft CourseStatus = iota
    CourseStatusPublished
    CourseStatusArchived
    CourseStatusSuspended
)

func (s CourseStatus) String() string {
    switch s {
    case CourseStatusDraft:
        return "draft"
    case CourseStatusPublished:
        return "published"
    case CourseStatusArchived:
        return "archived"
    case CourseStatusSuspended:
        return "suspended"
    default:
        return "unknown"
    }
}

func (s CourseStatus) CanTransitionTo(newStatus CourseStatus) bool {
    transitions := map[CourseStatus][]CourseStatus{
        CourseStatusDraft:     {CourseStatusPublished, CourseStatusArchived},
        CourseStatusPublished: {CourseStatusArchived, CourseStatusSuspended},
        CourseStatusSuspended: {CourseStatusPublished, CourseStatusArchived},
        CourseStatusArchived:  {}, // Terminal state
    }
    
    allowedTransitions, exists := transitions[s]
    if !exists {
        return false
    }
    
    for _, allowed := range allowedTransitions {
        if allowed == newStatus {
            return true
        }
    }
    return false
}

// Instructor represents course instructor
type Instructor struct {
    id    int
    name  string
    email string
}

func NewInstructor(id int, name, email string) (Instructor, error) {
    if id <= 0 {
        return Instructor{}, errors.New("instructor ID must be positive")
    }
    if name == "" {
        return Instructor{}, errors.New("instructor name is required")
    }
    if email == "" {
        return Instructor{}, errors.New("instructor email is required")
    }
    
    return Instructor{
        id:    id,
        name:  name,
        email: email,
    }, nil
}

func (i Instructor) ID() int { return i.id }
func (i Instructor) Name() string { return i.name }
func (i Instructor) Email() string { return i.email }
func (i Instructor) IsEmpty() bool { return i.id == 0 }

// CourseMetadata contains additional course information
type CourseMetadata struct {
    category      Category
    tags          []Tag
    difficulty    valueobjects.Difficulty
    duration      valueobjects.Duration
    language      Language
    prerequisites []Prerequisite
}

// Category represents course categorization
type Category struct {
    id     string
    name   string
    parent *Category
}

func NewCategory(id, name string, parent *Category) (Category, error) {
    if id == "" {
        return Category{}, errors.New("category ID is required")
    }
    if name == "" {
        return Category{}, errors.New("category name is required")
    }
    
    return Category{
        id:     id,
        name:   name,
        parent: parent,
    }, nil
}

// Tag represents course tags for classification
type Tag struct {
    name string
}

func NewTag(name string) (Tag, error) {
    if len(name) < 2 {
        return Tag{}, errors.New("tag name must be at least 2 characters")
    }
    return Tag{name: name}, nil
}

func (t Tag) Name() string { return t.name }

// Language represents course language
type Language struct {
    code string
    name string
}

func NewLanguage(code string) (Language, error) {
    if len(code) != 2 {
        return Language{}, errors.New("language code must be 2 characters")
    }
    return Language{code: code, name: getLanguageName(code)}, nil
}

func (l Language) Code() string { return l.code }
func (l Language) Name() string { return l.name }

// Prerequisite represents course prerequisites
type Prerequisite struct {
    courseID valueobjects.CourseID
    title    string
    required bool
}

func NewPrerequisite(courseID valueobjects.CourseID, title string, required bool) (Prerequisite, error) {
    if courseID.IsEmpty() {
        return Prerequisite{}, errors.New("prerequisite course ID is required")
    }
    if title == "" {
        return Prerequisite{}, errors.New("prerequisite title is required")
    }
    
    return Prerequisite{
        courseID: courseID,
        title:    title,
        required: required,
    }, nil
}

// NewCourse creates a new course with validation
func NewCourse(
    title valueobjects.CourseTitle,
    description CourseDescription,
    instructor Instructor,
    metadata CourseMetadata,
) (*Course, error) {
    if instructor.IsEmpty() {
        return nil, errors.New("instructor is required")
    }
    
    course := &Course{
        id:          valueobjects.NewCourseIDFromUUID(),
        title:       title,
        description: description,
        instructor:  instructor,
        status:      CourseStatusDraft,
        metadata:    metadata,
        modules:     []Module{},
        createdAt:   time.Now(),
        updatedAt:   time.Now(),
        version:     1,
    }
    
    return course, nil
}

// Business methods for Course aggregate
func (c *Course) Publish() error {
    if !c.status.CanTransitionTo(CourseStatusPublished) {
        return errors.New("cannot publish course from current status")
    }
    
    if len(c.modules) == 0 {
        return errors.New("course must have at least one module to be published")
    }
    
    if !c.hasValidContent() {
        return errors.New("course content is not valid for publishing")
    }
    
    c.status = CourseStatusPublished
    c.updatedAt = time.Now()
    c.version++
    
    return nil
}

func (c *Course) Archive() error {
    if !c.status.CanTransitionTo(CourseStatusArchived) {
        return errors.New("cannot archive course from current status")
    }
    
    c.status = CourseStatusArchived
    c.updatedAt = time.Now()
    c.version++
    
    return nil
}

func (c *Course) Suspend() error {
    if !c.status.CanTransitionTo(CourseStatusSuspended) {
        return errors.New("cannot suspend course from current status")
    }
    
    c.status = CourseStatusSuspended
    c.updatedAt = time.Now()
    c.version++
    
    return nil
}

func (c *Course) AddModule(module Module) error {
    if c.status == CourseStatusArchived {
        return errors.New("cannot add modules to archived course")
    }
    
    // Validate module
    if err := module.Validate(); err != nil {
        return fmt.Errorf("invalid module: %w", err)
    }
    
    // Check for duplicate module order
    for _, existing := range c.modules {
        if existing.Order() == module.Order() {
            return errors.New("module order must be unique")
        }
    }
    
    c.modules = append(c.modules, module)
    c.updatedAt = time.Now()
    c.version++
    
    return nil
}

func (c *Course) RemoveModule(moduleID ModuleID) error {
    if c.status == CourseStatusArchived {
        return errors.New("cannot remove modules from archived course")
    }
    
    for i, module := range c.modules {
        if module.ID().Equals(moduleID) {
            c.modules = append(c.modules[:i], c.modules[i+1:]...)
            c.updatedAt = time.Now()
            c.version++
            return nil
        }
    }
    
    return errors.New("module not found")
}

func (c *Course) hasValidContent() bool {
    if len(c.modules) == 0 {
        return false
    }
    
    for _, module := range c.modules {
        if len(module.Lessons()) == 0 {
            return false
        }
        
        for _, lesson := range module.Lessons() {
            if !lesson.IsValid() {
                return false
            }
        }
    }
    
    return true
}

// Getters
func (c *Course) ID() valueobjects.CourseID { return c.id }
func (c *Course) Title() valueobjects.CourseTitle { return c.title }
func (c *Course) Description() CourseDescription { return c.description }
func (c *Course) Instructor() Instructor { return c.instructor }
func (c *Course) Status() CourseStatus { return c.status }
func (c *Course) Metadata() CourseMetadata { return c.metadata }
func (c *Course) Modules() []Module { return c.modules }
func (c *Course) CreatedAt() time.Time { return c.createdAt }
func (c *Course) UpdatedAt() time.Time { return c.updatedAt }
func (c *Course) Version() int { return c.version }

// Helper function
func getLanguageName(code string) string {
    languages := map[string]string{
        "en": "English",
        "es": "Spanish",
        "fr": "French",
        "de": "German",
        "it": "Italian",
        "pt": "Portuguese",
        "ru": "Russian",
        "ja": "Japanese",
        "ko": "Korean",
        "zh": "Chinese",
    }
    
    if name, exists := languages[code]; exists {
        return name
    }
    return code
}
```

## 🏭 **Step 4: Implement Domain Factories**

### Create Course Factory

Create `internal/course/domain/factories/course_factory.go`:

```go
package factories

import (
    "errors"
    "fmt"

    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

// CourseFactory handles complex course creation
type CourseFactory struct {
    validator *CourseValidator
}

func NewCourseFactory() *CourseFactory {
    return &CourseFactory{
        validator: NewCourseValidator(),
    }
}

// CreateCourse creates a new course with full validation
func (f *CourseFactory) CreateCourse(req CreateCourseRequest) (*entities.Course, error) {
    // Validate request
    if err := f.validator.ValidateCreateRequest(req); err != nil {
        return nil, fmt.Errorf("invalid create request: %w", err)
    }
    
    // Create value objects
    title, err := valueobjects.NewCourseTitle(req.Title)
    if err != nil {
        return nil, fmt.Errorf("invalid title: %w", err)
    }
    
    description, err := entities.NewCourseDescription(req.Description)
    if err != nil {
        return nil, fmt.Errorf("invalid description: %w", err)
    }
    
    // Create instructor
    instructor, err := f.createInstructor(req.Instructor)
    if err != nil {
        return nil, fmt.Errorf("invalid instructor: %w", err)
    }
    
    // Create metadata
    metadata, err := f.createMetadata(req.Metadata)
    if err != nil {
        return nil, fmt.Errorf("invalid metadata: %w", err)
    }
    
    // Create course
    course, err := entities.NewCourse(title, description, instructor, metadata)
    if err != nil {
        return nil, fmt.Errorf("failed to create course: %w", err)
    }
    
    return course, nil
}

// CreateCourseWithModules creates a course with initial modules
func (f *CourseFactory) CreateCourseWithModules(req CreateCourseWithModulesRequest) (*entities.Course, error) {
    // Create base course
    course, err := f.CreateCourse(req.CreateCourseRequest)
    if err != nil {
        return nil, err
    }
    
    // Add modules
    for i, moduleReq := range req.Modules {
        module, err := f.createModule(course.ID(), moduleReq, i+1)
        if err != nil {
            return nil, fmt.Errorf("failed to create module %d: %w", i+1, err)
        }
        
        if err := course.AddModule(module); err != nil {
            return nil, fmt.Errorf("failed to add module %d: %w", err)
        }
    }
    
    return course, nil
}

func (f *CourseFactory) createInstructor(req InstructorRequest) (entities.Instructor, error) {
    return entities.NewInstructor(req.UserID, req.Name, req.Email)
}

func (f *CourseFactory) createMetadata(req MetadataRequest) (entities.CourseMetadata, error) {
    // Create category
    category, err := entities.NewCategory(req.CategoryID, req.CategoryName, nil)
    if err != nil {
        return entities.CourseMetadata{}, fmt.Errorf("invalid category: %w", err)
    }
    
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
        category:      category,
        tags:          tags,
        difficulty:    difficulty,
        duration:      duration,
        language:      language,
        prerequisites: prerequisites,
    }, nil
}

func (f *CourseFactory) createModule(courseID valueobjects.CourseID, req ModuleRequest, order int) (*entities.Module, error) {
    title, err := valueobjects.NewModuleTitle(req.Title)
    if err != nil {
        return nil, fmt.Errorf("invalid module title: %w", err)
    }
    
    description, err := entities.NewModuleDescription(req.Description)
    if err != nil {
        return nil, fmt.Errorf("invalid module description: %w", err)
    }
    
    moduleOrder, err := valueobjects.NewModuleOrder(order)
    if err != nil {
        return nil, fmt.Errorf("invalid module order: %w", err)
    }
    
    module, err := entities.NewModule(courseID, title, description, moduleOrder)
    if err != nil {
        return nil, fmt.Errorf("failed to create module: %w", err)
    }
    
    return module, nil
}

// Request DTOs
type CreateCourseRequest struct {
    Title       string
    Description string
    Instructor  InstructorRequest
    Metadata    MetadataRequest
}

type CreateCourseWithModulesRequest struct {
    CreateCourseRequest
    Modules []ModuleRequest
}

type InstructorRequest struct {
    UserID int
    Name   string
    Email  string
}

type MetadataRequest struct {
    CategoryID        string
    CategoryName      string
    Tags              []string
    Difficulty        string
    DurationHours     int
    DurationMinutes   int
    Language          string
    Prerequisites     []PrerequisiteRequest
}

type ModuleRequest struct {
    Title       string
    Description string
    Lessons     []LessonRequest
}

type LessonRequest struct {
    Title    string
    Content  string
    Duration int
    Type     string
}

type PrerequisiteRequest struct {
    CourseID string
    Title    string
    Required bool
}
```

## 🔍 **Step 5: Implement Domain Specifications**

### Create Course Specifications

Create `internal/course/domain/specifications/course_specification.go`:

```go
package specifications

import (
    "strings"
    "time"

    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

// CourseSpecification defines business rules for course queries
type CourseSpecification interface {
    IsSatisfiedBy(course *entities.Course) bool
    And(other CourseSpecification) CourseSpecification
    Or(other CourseSpecification) CourseSpecification
    Not() CourseSpecification
}

// PublishedCourseSpec checks if course is published
type PublishedCourseSpec struct{}

func (s PublishedCourseSpec) IsSatisfiedBy(course *entities.Course) bool {
    return course.Status() == entities.CourseStatusPublished
}

func (s PublishedCourseSpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s PublishedCourseSpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s PublishedCourseSpec) Not() CourseSpecification {
    return &NotSpec{spec: s}
}

// CourseByInstructorSpec checks if course belongs to instructor
type CourseByInstructorSpec struct {
    instructorID int
}

func NewCourseByInstructorSpec(instructorID int) *CourseByInstructorSpec {
    return &CourseByInstructorSpec{instructorID: instructorID}
}

func (s CourseByInstructorSpec) IsSatisfiedBy(course *entities.Course) bool {
    return course.Instructor().ID() == s.instructorID
}

func (s CourseByInstructorSpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s CourseByInstructorSpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s CourseByInstructorSpec) Not() CourseSpecification {
    return &NotSpec{spec: s}
}

// CourseByCategorySpec checks if course belongs to category
type CourseByCategorySpec struct {
    categoryID string
}

func NewCourseByCategorySpec(categoryID string) *CourseByCategorySpec {
    return &CourseByCategorySpec{categoryID: categoryID}
}

func (s CourseByCategorySpec) IsSatisfiedBy(course *entities.Course) bool {
    return course.Metadata().category.id == s.categoryID
}

func (s CourseByCategorySpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s CourseByCategorySpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s CourseByCategorySpec) Not() CourseSpecification {
    return &NotSpec{spec: s}
}

// CourseByDifficultySpec checks course difficulty
type CourseByDifficultySpec struct {
    difficulty valueobjects.Difficulty
}

func NewCourseByDifficultySpec(difficulty valueobjects.Difficulty) *CourseByDifficultySpec {
    return &CourseByDifficultySpec{difficulty: difficulty}
}

func (s CourseByDifficultySpec) IsSatisfiedBy(course *entities.Course) bool {
    return course.Metadata().difficulty == s.difficulty
}

func (s CourseByDifficultySpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s CourseByDifficultySpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s CourseByDifficultySpec) Not() CourseSpecification {
    return &NotSpec{spec: s}
}

// CourseByTitleSpec checks course title contains text
type CourseByTitleSpec struct {
    searchText string
}

func NewCourseByTitleSpec(searchText string) *CourseByTitleSpec {
    return &CourseByTitleSpec{searchText: strings.ToLower(searchText)}
}

func (s CourseByTitleSpec) IsSatisfiedBy(course *entities.Course) bool {
    return strings.Contains(strings.ToLower(course.Title().String()), s.searchText)
}

func (s CourseByTitleSpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s CourseByTitleSpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s CourseByTitleSpec) Not() CourseSpecification {
    return &NotSpec{spec: s}
}

// Composite specifications
type AndSpec struct {
    left  CourseSpecification
    right CourseSpecification
}

func (s AndSpec) IsSatisfiedBy(course *entities.Course) bool {
    return s.left.IsSatisfiedBy(course) && s.right.IsSatisfiedBy(course)
}

func (s AndSpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s AndSpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s AndSpec) Not() CourseSpecification {
    return &NotSpec{spec: s}
}

type OrSpec struct {
    left  CourseSpecification
    right CourseSpecification
}

func (s OrSpec) IsSatisfiedBy(course *entities.Course) bool {
    return s.left.IsSatisfiedBy(course) || s.right.IsSatisfiedBy(course)
}

func (s OrSpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s OrSpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s OrSpec) Not() CourseSpecification {
    return &NotSpec{spec: s}
}

type NotSpec struct {
    spec CourseSpecification
}

func (s NotSpec) IsSatisfiedBy(course *entities.Course) bool {
    return !s.spec.IsSatisfiedBy(course)
}

func (s NotSpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s NotSpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s NotSpec) Not() CourseSpecification {
    return s.spec
}
```

## 🧪 **Step 6: Write Comprehensive Tests**

### Create Value Object Tests

Create `tests/domain/unit/valueobjects/course_id_test.go`:

```go
package unit

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

func TestCourseID_NewCourseID(t *testing.T) {
    t.Run("Valid UUID", func(t *testing.T) {
        id := "550e8400-e29b-41d4-a716-446655440000"
        courseID, err := valueobjects.NewCourseID(id)
        
        assert.NoError(t, err)
        assert.Equal(t, id, courseID.String())
        assert.False(t, courseID.IsEmpty())
    })
    
    t.Run("Empty ID", func(t *testing.T) {
        courseID, err := valueobjects.NewCourseID("")
        
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "course ID cannot be empty")
        assert.True(t, courseID.IsEmpty())
    })
    
    t.Run("Invalid UUID", func(t *testing.T) {
        courseID, err := valueobjects.NewCourseID("invalid-uuid")
        
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "course ID must be a valid UUID")
        assert.True(t, courseID.IsEmpty())
    })
}

func TestCourseID_Equals(t *testing.T) {
    id1 := "550e8400-e29b-41d4-a716-446655440000"
    id2 := "550e8400-e29b-41d4-a716-446655440000"
    id3 := "550e8400-e29b-41d4-a716-446655440001"
    
    courseID1, _ := valueobjects.NewCourseID(id1)
    courseID2, _ := valueobjects.NewCourseID(id2)
    courseID3, _ := valueobjects.NewCourseID(id3)
    
    assert.True(t, courseID1.Equals(courseID2))
    assert.False(t, courseID1.Equals(courseID3))
}

func TestCourseID_NewCourseIDFromUUID(t *testing.T) {
    courseID := valueobjects.NewCourseIDFromUUID()
    
    assert.False(t, courseID.IsEmpty())
    assert.NotEmpty(t, courseID.String())
}
```

### Create Entity Tests

Create `tests/domain/unit/entities/course_test.go`:

```go
package unit

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

func TestCourse_NewCourse(t *testing.T) {
    title, _ := valueobjects.NewCourseTitle("Test Course")
    description, _ := entities.NewCourseDescription("Test Description")
    instructor, _ := entities.NewInstructor(1, "John Doe", "john@example.com")
    metadata := entities.CourseMetadata{}
    
    course, err := entities.NewCourse(title, description, instructor, metadata)
    
    assert.NoError(t, err)
    assert.NotNil(t, course)
    assert.Equal(t, title, course.Title())
    assert.Equal(t, description, course.Description())
    assert.Equal(t, instructor, course.Instructor())
    assert.Equal(t, entities.CourseStatusDraft, course.Status())
    assert.Equal(t, 1, course.Version())
}

func TestCourse_Publish(t *testing.T) {
    t.Run("Successful Publish", func(t *testing.T) {
        course := createTestCourse()
        
        // Add a module with lessons
        module := createTestModule(course.ID())
        course.AddModule(module)
        
        err := course.Publish()
        
        assert.NoError(t, err)
        assert.Equal(t, entities.CourseStatusPublished, course.Status())
        assert.Equal(t, 2, course.Version())
    })
    
    t.Run("Cannot Publish Without Modules", func(t *testing.T) {
        course := createTestCourse()
        
        err := course.Publish()
        
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "course must have at least one module")
        assert.Equal(t, entities.CourseStatusDraft, course.Status())
    })
    
    t.Run("Cannot Publish From Archived Status", func(t *testing.T) {
        course := createTestCourse()
        course.Archive()
        
        err := course.Publish()
        
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "cannot publish course from current status")
    })
}

func TestCourse_Archive(t *testing.T) {
    course := createTestCourse()
    
    err := course.Archive()
    
    assert.NoError(t, err)
    assert.Equal(t, entities.CourseStatusArchived, course.Status())
    assert.Equal(t, 2, course.Version())
}

func TestCourse_AddModule(t *testing.T) {
    course := createTestCourse()
    module := createTestModule(course.ID())
    
    err := course.AddModule(module)
    
    assert.NoError(t, err)
    assert.Len(t, course.Modules(), 1)
    assert.Equal(t, 2, course.Version())
}

func TestCourse_RemoveModule(t *testing.T) {
    course := createTestCourse()
    module := createTestModule(course.ID())
    course.AddModule(module)
    
    err := course.RemoveModule(module.ID())
    
    assert.NoError(t, err)
    assert.Len(t, course.Modules(), 0)
    assert.Equal(t, 3, course.Version())
}

func createTestCourse() *entities.Course {
    title, _ := valueobjects.NewCourseTitle("Test Course")
    description, _ := entities.NewCourseDescription("Test Description")
    instructor, _ := entities.NewInstructor(1, "John Doe", "john@example.com")
    metadata := entities.CourseMetadata{}
    
    course, _ := entities.NewCourse(title, description, instructor, metadata)
    return course
}

func createTestModule(courseID valueobjects.CourseID) entities.Module {
    title, _ := valueobjects.NewModuleTitle("Test Module")
    description, _ := entities.NewModuleDescription("Test Module Description")
    order, _ := valueobjects.NewModuleOrder(1)
    
    module, _ := entities.NewModule(courseID, title, description, order)
    return module
}
```

### Create Specification Tests

Create `tests/domain/unit/specifications/course_specification_test.go`:

```go
package unit

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "microservice-lms-learning/internal/course/domain/entities"
    "microservice-lms-learning/internal/course/domain/specifications"
    "microservice-lms-learning/internal/course/domain/valueobjects"
)

func TestPublishedCourseSpec(t *testing.T) {
    spec := specifications.PublishedCourseSpec{}
    
    t.Run("Published Course", func(t *testing.T) {
        course := createTestCourse()
        course.Publish()
        
        assert.True(t, spec.IsSatisfiedBy(course))
    })
    
    t.Run("Draft Course", func(t *testing.T) {
        course := createTestCourse()
        
        assert.False(t, spec.IsSatisfiedBy(course))
    })
}

func TestCourseByInstructorSpec(t *testing.T) {
    spec := specifications.NewCourseByInstructorSpec(1)
    
    t.Run("Matching Instructor", func(t *testing.T) {
        course := createTestCourse()
        
        assert.True(t, spec.IsSatisfiedBy(course))
    })
    
    t.Run("Different Instructor", func(t *testing.T) {
        course := createTestCourseWithInstructor(2)
        
        assert.False(t, spec.IsSatisfiedBy(course))
    })
}

func TestCourseByDifficultySpec(t *testing.T) {
    spec := specifications.NewCourseByDifficultySpec(valueobjects.DifficultyBeginner)
    
    t.Run("Matching Difficulty", func(t *testing.T) {
        course := createTestCourseWithDifficulty(valueobjects.DifficultyBeginner)
        
        assert.True(t, spec.IsSatisfiedBy(course))
    })
    
    t.Run("Different Difficulty", func(t *testing.T) {
        course := createTestCourseWithDifficulty(valueobjects.DifficultyAdvanced)
        
        assert.False(t, spec.IsSatisfiedBy(course))
    })
}

func TestCourseByTitleSpec(t *testing.T) {
    spec := specifications.NewCourseByTitleSpec("test")
    
    t.Run("Matching Title", func(t *testing.T) {
        course := createTestCourseWithTitle("Test Course")
        
        assert.True(t, spec.IsSatisfiedBy(course))
    })
    
    t.Run("Non-Matching Title", func(t *testing.T) {
        course := createTestCourseWithTitle("Advanced Programming")
        
        assert.False(t, spec.IsSatisfiedBy(course))
    })
}

func TestCompositeSpecifications(t *testing.T) {
    t.Run("And Specification", func(t *testing.T) {
        publishedSpec := specifications.PublishedCourseSpec{}
        instructorSpec := specifications.NewCourseByInstructorSpec(1)
        andSpec := publishedSpec.And(instructorSpec)
        
        course := createTestCourse()
        course.Publish()
        
        assert.True(t, andSpec.IsSatisfiedBy(course))
    })
    
    t.Run("Or Specification", func(t *testing.T) {
        publishedSpec := specifications.PublishedCourseSpec{}
        instructorSpec := specifications.NewCourseByInstructorSpec(1)
        orSpec := publishedSpec.Or(instructorSpec)
        
        course := createTestCourse()
        
        assert.True(t, orSpec.IsSatisfiedBy(course))
    })
    
    t.Run("Not Specification", func(t *testing.T) {
        publishedSpec := specifications.PublishedCourseSpec{}
        notSpec := publishedSpec.Not()
        
        course := createTestCourse()
        
        assert.True(t, notSpec.IsSatisfiedBy(course))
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

func createTestCourseWithInstructor(instructorID int) *entities.Course {
    title, _ := valueobjects.NewCourseTitle("Test Course")
    description, _ := entities.NewCourseDescription("Test Description")
    instructor, _ := entities.NewInstructor(instructorID, "Jane Doe", "jane@example.com")
    metadata := entities.CourseMetadata{}
    
    course, _ := entities.NewCourse(title, description, instructor, metadata)
    return course
}

func createTestCourseWithDifficulty(difficulty valueobjects.Difficulty) *entities.Course {
    title, _ := valueobjects.NewCourseTitle("Test Course")
    description, _ := entities.NewCourseDescription("Test Description")
    instructor, _ := entities.NewInstructor(1, "John Doe", "john@example.com")
    
    category, _ := entities.NewCategory("cat1", "Programming", nil)
    metadata := entities.CourseMetadata{
        category: category,
        difficulty: difficulty,
    }
    
    course, _ := entities.NewCourse(title, description, instructor, metadata)
    return course
}

func createTestCourseWithTitle(title string) *entities.Course {
    courseTitle, _ := valueobjects.NewCourseTitle(title)
    description, _ := entities.NewCourseDescription("Test Description")
    instructor, _ := entities.NewInstructor(1, "John Doe", "john@example.com")
    metadata := entities.CourseMetadata{}
    
    course, _ := entities.NewCourse(courseTitle, description, instructor, metadata)
    return course
}
```

## 🚀 **Step 7: Create Main Application**

### Create Course Service

Create `cmd/course/main.go`:

```go
package main

import (
    "log"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "github.com/sirupsen/logrus"
    "microservice-lms-learning/internal/course/domain/factories"
    "microservice-lms-learning/internal/course/handler"
    "microservice-lms-learning/internal/course/service"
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
    
    // Initialize domain factory
    courseFactory := factories.NewCourseFactory()
    
    // Initialize course service
    courseService := service.NewCourseService(courseFactory, logger)
    
    // Initialize course handler
    courseHandler := handler.NewCourseHandler(courseService, logger)
    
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
        
        // Module routes
        api.POST("/courses/:id/modules", courseHandler.AddModule)
        api.PUT("/courses/:id/modules/:moduleId", courseHandler.UpdateModule)
        api.DELETE("/courses/:id/modules/:moduleId", courseHandler.RemoveModule)
        
        // Health check
        api.GET("/health", courseHandler.HealthCheck)
    }
    
    // Start server
    port := getEnv("COURSE_PORT", "8083")
    logger.WithField("port", port).Info("Starting Course Service")
    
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

## 🧪 **Step 8: Run Tests and Start Service**

### Run Tests

```bash
# Run unit tests
go test ./tests/domain/unit/... -v

# Run integration tests
go test ./tests/domain/integration/... -v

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
# Create a course
curl -X POST http://localhost:8083/api/v1/courses \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Go Programming Fundamentals",
    "description": "Learn Go programming from scratch",
    "instructor": {
      "user_id": 1,
      "name": "John Doe",
      "email": "john@example.com"
    },
    "metadata": {
      "category_id": "programming",
      "category_name": "Programming",
      "tags": ["go", "programming", "backend"],
      "difficulty": "beginner",
      "duration_hours": 10,
      "duration_minutes": 30,
      "language": "en"
    }
  }'

# Get courses
curl http://localhost:8083/api/v1/courses

# Get specific course
curl http://localhost:8083/api/v1/courses/{course-id}
```

## 🎯 **Exercise Completion Checklist**

- [ ] **Value Objects implemented** with proper validation
- [ ] **Entities implemented** with business logic encapsulation
- [ ] **Aggregate Roots implemented** with proper boundaries
- [ ] **Domain Services implemented** for complex operations
- [ ] **Domain Specifications implemented** for business rules
- [ ] **Domain Factories implemented** for object creation
- [ ] **Comprehensive tests written** for all domain components
- [ ] **Main application created** with domain integration
- [ ] **Service tested** and working correctly
- [ ] **Domain-driven design principles** applied throughout

## 🚀 **Next Steps**

After completing this exercise, you'll be ready for:
- **LESSON_12_COURSE_SERVICE_2_BUSINESS_LOGIC.md** - Business logic implementation
- **EXERCISE_12_COURSE_SERVICE_2_BUSINESS_LOGIC.md** - Business logic exercise
- **LESSON_13_COURSE_SERVICE_3_EVENTS.md** - Event-driven patterns
- **EXERCISE_13_COURSE_SERVICE_3_EVENTS.md** - Event implementation exercise

This exercise provides comprehensive domain modeling implementation with DDD principles, including entities, value objects, specifications, factories, and testing!
