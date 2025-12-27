# 📚 Lesson 11: Course Service Domain Modeling - Business Logic Design

## 🎯 Learning Objectives

By the end of this lesson, you will:

- **Master domain-driven design** (DDD) principles for microservices
- **Design rich domain models** with business logic encapsulation
- **Implement value objects** and entities correctly
- **Build domain services** for complex business operations
- **Create aggregate roots** with proper boundaries
- **Design domain events** for business process modeling
- **Implement business rules** and validation
- **Build repository patterns** for domain persistence
- **Create domain specifications** for complex queries
- **Design domain factories** for object creation

## 🏗️ Domain-Driven Design Overview

### DDD Architecture Layers

```
┌─────────────────────────────────────────────────────────────────┐
│                    Domain-Driven Design Layers                  │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Domain    │ │ Application │ │  Interface  │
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
│   Entities  │ │   Value     │ │   Domain    │
│             │ │   Objects   │ │   Services  │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Aggregates│ │   Events    │ │   Factories │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

### Course Domain Model

```
┌─────────────────────────────────────────────────────────────────┐
│                    Course Domain Model                          │
└─────────────────────┬───────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Course    │ │   Lesson    │ │   Module    │
│  (Aggregate)│ │  (Entity)   │ │  (Entity)   │
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│   Content   │ │   Progress  │ │   Rating    │
│  (Value Obj)│ │  (Value Obj)│ │  (Value Obj)│
│             │ │             │ │             │
└─────────────┘ └─────────────┘ └─────────────┘
```

## 🎯 Core Domain Entities

### Course Aggregate Root

```go
package domain

import (
    "errors"
    "time"
    "github.com/google/uuid"
)

// Course represents the main aggregate root for course management
type Course struct {
    id          CourseID
    title       CourseTitle
    description CourseDescription
    instructor  Instructor
    status      CourseStatus
    metadata    CourseMetadata
    modules     []Module
    lessons     []Lesson
    createdAt   time.Time
    updatedAt   time.Time
    version     int
}

// CourseID is a value object representing course identity
type CourseID struct {
    value string
}

func NewCourseID(id string) (CourseID, error) {
    if id == "" {
        return CourseID{}, errors.New("course ID cannot be empty")
    }
    return CourseID{value: id}, nil
}

func (c CourseID) String() string {
    return c.value
}

func (c CourseID) Equals(other CourseID) bool {
    return c.value == other.value
}

// CourseTitle is a value object for course titles
type CourseTitle struct {
    value string
}

func NewCourseTitle(title string) (CourseTitle, error) {
    if len(title) < 3 {
        return CourseTitle{}, errors.New("course title must be at least 3 characters")
    }
    if len(title) > 100 {
        return CourseTitle{}, errors.New("course title cannot exceed 100 characters")
    }
    return CourseTitle{value: title}, nil
}

func (t CourseTitle) String() string {
    return t.value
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

// CourseMetadata contains additional course information
type CourseMetadata struct {
    category    Category
    tags        []Tag
    difficulty  Difficulty
    duration    Duration
    language    Language
    prerequisites []Prerequisite
}

// Category represents course categorization
type Category struct {
    id    string
    name  string
    parent *Category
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

// Difficulty represents course difficulty level
type Difficulty int

const (
    DifficultyBeginner Difficulty = iota
    DifficultyIntermediate
    DifficultyAdvanced
    DifficultyExpert
)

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

// Duration represents course duration
type Duration struct {
    hours int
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

func (d Duration) TotalMinutes() int {
    return d.hours*60 + d.minutes
}

func (d Duration) String() string {
    if d.hours > 0 {
        return fmt.Sprintf("%dh %dm", d.hours, d.minutes)
    }
    return fmt.Sprintf("%dm", d.minutes)
}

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

// Prerequisite represents course prerequisites
type Prerequisite struct {
    courseID CourseID
    title    string
    required bool
}

// NewCourse creates a new course with validation
func NewCourse(
    title CourseTitle,
    description CourseDescription,
    instructor Instructor,
    metadata CourseMetadata,
) (*Course, error) {
    if instructor.IsEmpty() {
        return nil, errors.New("instructor is required")
    }
    
    course := &Course{
        id:          CourseID{value: uuid.New().String()},
        title:       title,
        description: description,
        instructor:  instructor,
        status:      CourseStatusDraft,
        metadata:    metadata,
        modules:     []Module{},
        lessons:     []Lesson{},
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
func (c *Course) ID() CourseID { return c.id }
func (c *Course) Title() CourseTitle { return c.title }
func (c *Course) Description() CourseDescription { return c.description }
func (c *Course) Instructor() Instructor { return c.instructor }
func (c *Course) Status() CourseStatus { return c.status }
func (c *Course) Metadata() CourseMetadata { return c.metadata }
func (c *Course) Modules() []Module { return c.modules }
func (c *Course) CreatedAt() time.Time { return c.createdAt }
func (c *Course) UpdatedAt() time.Time { return c.updatedAt }
func (c *Course) Version() int { return c.version }
```

## 📚 Module and Lesson Entities

### Module Entity

```go
package domain

import (
    "errors"
    "fmt"
    "sort"
)

// Module represents a course module
type Module struct {
    id          ModuleID
    courseID    CourseID
    title       ModuleTitle
    description ModuleDescription
    order       ModuleOrder
    lessons     []Lesson
    createdAt   time.Time
    updatedAt   time.Time
}

// ModuleID is a value object for module identity
type ModuleID struct {
    value string
}

func NewModuleID(id string) (ModuleID, error) {
    if id == "" {
        return ModuleID{}, errors.New("module ID cannot be empty")
    }
    return ModuleID{value: id}, nil
}

func (m ModuleID) String() string {
    return m.value
}

func (m ModuleID) Equals(other ModuleID) bool {
    return m.value == other.value
}

// ModuleTitle is a value object for module titles
type ModuleTitle struct {
    value string
}

func NewModuleTitle(title string) (ModuleTitle, error) {
    if len(title) < 3 {
        return ModuleTitle{}, errors.New("module title must be at least 3 characters")
    }
    if len(title) > 100 {
        return ModuleTitle{}, errors.New("module title cannot exceed 100 characters")
    }
    return ModuleTitle{value: title}, nil
}

func (t ModuleTitle) String() string {
    return t.value
}

// ModuleDescription is a value object for module descriptions
type ModuleDescription struct {
    value string
}

func NewModuleDescription(description string) (ModuleDescription, error) {
    if len(description) > 500 {
        return ModuleDescription{}, errors.New("module description cannot exceed 500 characters")
    }
    return ModuleDescription{value: description}, nil
}

func (d ModuleDescription) String() string {
    return d.value
}

// ModuleOrder represents the order of modules within a course
type ModuleOrder int

func NewModuleOrder(order int) (ModuleOrder, error) {
    if order < 1 {
        return ModuleOrder(0), errors.New("module order must be positive")
    }
    return ModuleOrder(order), nil
}

func (o ModuleOrder) Int() int {
    return int(o)
}

// NewModule creates a new module
func NewModule(
    courseID CourseID,
    title ModuleTitle,
    description ModuleDescription,
    order ModuleOrder,
) (*Module, error) {
    module := &Module{
        id:          ModuleID{value: uuid.New().String()},
        courseID:    courseID,
        title:       title,
        description: description,
        order:       order,
        lessons:     []Lesson{},
        createdAt:   time.Now(),
        updatedAt:   time.Now(),
    }
    
    return module, nil
}

// AddLesson adds a lesson to the module
func (m *Module) AddLesson(lesson Lesson) error {
    // Validate lesson
    if err := lesson.Validate(); err != nil {
        return fmt.Errorf("invalid lesson: %w", err)
    }
    
    // Check for duplicate lesson order
    for _, existing := range m.lessons {
        if existing.Order() == lesson.Order() {
            return errors.New("lesson order must be unique within module")
        }
    }
    
    m.lessons = append(m.lessons, lesson)
    m.updatedAt = time.Now()
    
    return nil
}

// RemoveLesson removes a lesson from the module
func (m *Module) RemoveLesson(lessonID LessonID) error {
    for i, lesson := range m.lessons {
        if lesson.ID().Equals(lessonID) {
            m.lessons = append(m.lessons[:i], m.lessons[i+1:]...)
            m.updatedAt = time.Now()
            return nil
        }
    }
    
    return errors.New("lesson not found")
}

// ReorderLessons reorders lessons within the module
func (m *Module) ReorderLessons(lessonOrders map[LessonID]LessonOrder) error {
    for i, lesson := range m.lessons {
        if newOrder, exists := lessonOrders[lesson.ID()]; exists {
            m.lessons[i] = lesson.WithOrder(newOrder)
        }
    }
    
    // Sort lessons by order
    sort.Slice(m.lessons, func(i, j int) bool {
        return m.lessons[i].Order() < m.lessons[j].Order()
    })
    
    m.updatedAt = time.Now()
    return nil
}

// Validate validates the module
func (m *Module) Validate() error {
    if m.id.value == "" {
        return errors.New("module ID is required")
    }
    
    if m.courseID.value == "" {
        return errors.New("course ID is required")
    }
    
    if m.order < 1 {
        return errors.New("module order must be positive")
    }
    
    // Validate lessons
    for _, lesson := range m.lessons {
        if err := lesson.Validate(); err != nil {
            return fmt.Errorf("invalid lesson: %w", err)
        }
    }
    
    return nil
}

// Getters
func (m *Module) ID() ModuleID { return m.id }
func (m *Module) CourseID() CourseID { return m.courseID }
func (m *Module) Title() ModuleTitle { return m.title }
func (m *Module) Description() ModuleDescription { return m.description }
func (m *Module) Order() ModuleOrder { return m.order }
func (m *Module) Lessons() []Lesson { return m.lessons }
func (m *Module) CreatedAt() time.Time { return m.createdAt }
func (m *Module) UpdatedAt() time.Time { return m.updatedAt }
```

### Lesson Entity

```go
package domain

import (
    "errors"
    "fmt"
    "time"
)

// Lesson represents a course lesson
type Lesson struct {
    id          LessonID
    moduleID    ModuleID
    title       LessonTitle
    content     LessonContent
    order       LessonOrder
    duration    Duration
    lessonType  LessonType
    isPublished bool
    createdAt   time.Time
    updatedAt   time.Time
}

// LessonID is a value object for lesson identity
type LessonID struct {
    value string
}

func NewLessonID(id string) (LessonID, error) {
    if id == "" {
        return LessonID{}, errors.New("lesson ID cannot be empty")
    }
    return LessonID{value: id}, nil
}

func (l LessonID) String() string {
    return l.value
}

func (l LessonID) Equals(other LessonID) bool {
    return l.value == other.value
}

// LessonTitle is a value object for lesson titles
type LessonTitle struct {
    value string
}

func NewLessonTitle(title string) (LessonTitle, error) {
    if len(title) < 3 {
        return LessonTitle{}, errors.New("lesson title must be at least 3 characters")
    }
    if len(title) > 100 {
        return LessonTitle{}, errors.New("lesson title cannot exceed 100 characters")
    }
    return LessonTitle{value: title}, nil
}

func (t LessonTitle) String() string {
    return t.value
}

// LessonContent represents lesson content
type LessonContent struct {
    text      string
    media     []Media
    resources []Resource
}

func NewLessonContent(text string, media []Media, resources []Resource) (LessonContent, error) {
    if len(text) < 10 {
        return LessonContent{}, errors.New("lesson content must be at least 10 characters")
    }
    return LessonContent{
        text:      text,
        media:     media,
        resources: resources,
    }, nil
}

func (c LessonContent) Text() string { return c.text }
func (c LessonContent) Media() []Media { return c.media }
func (c LessonContent) Resources() []Resource { return c.resources }

// Media represents lesson media content
type Media struct {
    id       string
    type     MediaType
    url      string
    caption  string
    duration Duration
}

type MediaType int

const (
    MediaTypeVideo MediaType = iota
    MediaTypeAudio
    MediaTypeImage
    MediaTypeDocument
)

func (t MediaType) String() string {
    switch t {
    case MediaTypeVideo:
        return "video"
    case MediaTypeAudio:
        return "audio"
    case MediaTypeImage:
        return "image"
    case MediaTypeDocument:
        return "document"
    default:
        return "unknown"
    }
}

// Resource represents lesson resources
type Resource struct {
    id    string
    title string
    url   string
    type  ResourceType
}

type ResourceType int

const (
    ResourceTypePDF ResourceType = iota
    ResourceTypeLink
    ResourceTypeDownload
    ResourceTypeExternal
)

func (t ResourceType) String() string {
    switch t {
    case ResourceTypePDF:
        return "pdf"
    case ResourceTypeLink:
        return "link"
    case ResourceTypeDownload:
        return "download"
    case ResourceTypeExternal:
        return "external"
    default:
        return "unknown"
    }
}

// LessonOrder represents the order of lessons within a module
type LessonOrder int

func NewLessonOrder(order int) (LessonOrder, error) {
    if order < 1 {
        return LessonOrder(0), errors.New("lesson order must be positive")
    }
    return LessonOrder(order), nil
}

func (o LessonOrder) Int() int {
    return int(o)
}

// LessonType represents the type of lesson
type LessonType int

const (
    LessonTypeLecture LessonType = iota
    LessonTypePractice
    LessonTypeQuiz
    LessonTypeAssignment
    LessonTypeProject
)

func (t LessonType) String() string {
    switch t {
    case LessonTypeLecture:
        return "lecture"
    case LessonTypePractice:
        return "practice"
    case LessonTypeQuiz:
        return "quiz"
    case LessonTypeAssignment:
        return "assignment"
    case LessonTypeProject:
        return "project"
    default:
        return "unknown"
    }
}

// NewLesson creates a new lesson
func NewLesson(
    moduleID ModuleID,
    title LessonTitle,
    content LessonContent,
    order LessonOrder,
    duration Duration,
    lessonType LessonType,
) (*Lesson, error) {
    lesson := &Lesson{
        id:          LessonID{value: uuid.New().String()},
        moduleID:    moduleID,
        title:       title,
        content:     content,
        order:       order,
        duration:    duration,
        lessonType:  lessonType,
        isPublished: false,
        createdAt:   time.Now(),
        updatedAt:   time.Now(),
    }
    
    return lesson, nil
}

// Publish publishes the lesson
func (l *Lesson) Publish() error {
    if l.isPublished {
        return errors.New("lesson is already published")
    }
    
    if err := l.Validate(); err != nil {
        return fmt.Errorf("cannot publish invalid lesson: %w", err)
    }
    
    l.isPublished = true
    l.updatedAt = time.Now()
    
    return nil
}

// Unpublish unpublishes the lesson
func (l *Lesson) Unpublish() error {
    if !l.isPublished {
        return errors.New("lesson is not published")
    }
    
    l.isPublished = false
    l.updatedAt = time.Now()
    
    return nil
}

// UpdateContent updates the lesson content
func (l *Lesson) UpdateContent(content LessonContent) error {
    if err := content.Validate(); err != nil {
        return fmt.Errorf("invalid content: %w", err)
    }
    
    l.content = content
    l.updatedAt = time.Now()
    
    return nil
}

// WithOrder creates a new lesson with updated order
func (l *Lesson) WithOrder(order LessonOrder) Lesson {
    return Lesson{
        id:          l.id,
        moduleID:    l.moduleID,
        title:       l.title,
        content:     l.content,
        order:       order,
        duration:    l.duration,
        lessonType:  l.lessonType,
        isPublished: l.isPublished,
        createdAt:   l.createdAt,
        updatedAt:   time.Now(),
    }
}

// Validate validates the lesson
func (l *Lesson) Validate() error {
    if l.id.value == "" {
        return errors.New("lesson ID is required")
    }
    
    if l.moduleID.value == "" {
        return errors.New("module ID is required")
    }
    
    if l.order < 1 {
        return errors.New("lesson order must be positive")
    }
    
    if l.duration.TotalMinutes() < 1 {
        return errors.New("lesson duration must be at least 1 minute")
    }
    
    return nil
}

// IsValid checks if the lesson is valid
func (l *Lesson) IsValid() bool {
    return l.Validate() == nil
}

// Getters
func (l *Lesson) ID() LessonID { return l.id }
func (l *Lesson) ModuleID() ModuleID { return l.moduleID }
func (l *Lesson) Title() LessonTitle { return l.title }
func (l *Lesson) Content() LessonContent { return l.content }
func (l *Lesson) Order() LessonOrder { return l.order }
func (l *Lesson) Duration() Duration { return l.duration }
func (l *Lesson) Type() LessonType { return l.lessonType }
func (l *Lesson) IsPublished() bool { return l.isPublished }
func (l *Lesson) CreatedAt() time.Time { return l.createdAt }
func (l *Lesson) UpdatedAt() time.Time { return l.updatedAt }
```

## 🏭 Domain Factories

### Course Factory

```go
package domain

import (
    "errors"
    "fmt"
    "time"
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
func (f *CourseFactory) CreateCourse(req CreateCourseRequest) (*Course, error) {
    // Validate request
    if err := f.validator.ValidateCreateRequest(req); err != nil {
        return nil, fmt.Errorf("invalid create request: %w", err)
    }
    
    // Create value objects
    title, err := NewCourseTitle(req.Title)
    if err != nil {
        return nil, fmt.Errorf("invalid title: %w", err)
    }
    
    description, err := NewCourseDescription(req.Description)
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
    course, err := NewCourse(title, description, instructor, metadata)
    if err != nil {
        return nil, fmt.Errorf("failed to create course: %w", err)
    }
    
    return course, nil
}

// CreateCourseWithModules creates a course with initial modules
func (f *CourseFactory) CreateCourseWithModules(req CreateCourseWithModulesRequest) (*Course, error) {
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
            return nil, fmt.Errorf("failed to add module %d: %w", i+1, err)
        }
    }
    
    return course, nil
}

func (f *CourseFactory) createInstructor(req InstructorRequest) (Instructor, error) {
    // Implementation would create instructor from request
    return Instructor{}, nil
}

func (f *CourseFactory) createMetadata(req MetadataRequest) (CourseMetadata, error) {
    // Implementation would create metadata from request
    return CourseMetadata{}, nil
}

func (f *CourseFactory) createModule(courseID CourseID, req ModuleRequest, order int) (*Module, error) {
    title, err := NewModuleTitle(req.Title)
    if err != nil {
        return nil, fmt.Errorf("invalid module title: %w", err)
    }
    
    description, err := NewModuleDescription(req.Description)
    if err != nil {
        return nil, fmt.Errorf("invalid module description: %w", err)
    }
    
    moduleOrder, err := NewModuleOrder(order)
    if err != nil {
        return nil, fmt.Errorf("invalid module order: %w", err)
    }
    
    module, err := NewModule(courseID, title, description, moduleOrder)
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
    Category      string
    Tags          []string
    Difficulty    string
    DurationHours int
    DurationMinutes int
    Language      string
    Prerequisites []PrerequisiteRequest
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

## 🔍 Domain Specifications

### Course Specifications

```go
package domain

import (
    "fmt"
    "strings"
    "time"
)

// CourseSpecification defines business rules for course queries
type CourseSpecification interface {
    IsSatisfiedBy(course *Course) bool
    And(other CourseSpecification) CourseSpecification
    Or(other CourseSpecification) CourseSpecification
    Not() CourseSpecification
}

// PublishedCourseSpec checks if course is published
type PublishedCourseSpec struct{}

func (s PublishedCourseSpec) IsSatisfiedBy(course *Course) bool {
    return course.Status() == CourseStatusPublished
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

func (s CourseByInstructorSpec) IsSatisfiedBy(course *Course) bool {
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

func (s CourseByCategorySpec) IsSatisfiedBy(course *Course) bool {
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
    difficulty Difficulty
}

func NewCourseByDifficultySpec(difficulty Difficulty) *CourseByDifficultySpec {
    return &CourseByDifficultySpec{difficulty: difficulty}
}

func (s CourseByDifficultySpec) IsSatisfiedBy(course *Course) bool {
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

// CourseByDurationSpec checks course duration range
type CourseByDurationSpec struct {
    minDuration time.Duration
    maxDuration time.Duration
}

func NewCourseByDurationSpec(minDuration, maxDuration time.Duration) *CourseByDurationSpec {
    return &CourseByDurationSpec{
        minDuration: minDuration,
        maxDuration: maxDuration,
    }
}

func (s CourseByDurationSpec) IsSatisfiedBy(course *Course) bool {
    totalDuration := course.calculateTotalDuration()
    return totalDuration >= s.minDuration && totalDuration <= s.maxDuration
}

func (s CourseByDurationSpec) And(other CourseSpecification) CourseSpecification {
    return &AndSpec{left: s, right: other}
}

func (s CourseByDurationSpec) Or(other CourseSpecification) CourseSpecification {
    return &OrSpec{left: s, right: other}
}

func (s CourseByDurationSpec) Not() CourseSpecification {
    return &NotSpec{spec: s}
}

// CourseByTitleSpec checks course title contains text
type CourseByTitleSpec struct {
    searchText string
}

func NewCourseByTitleSpec(searchText string) *CourseByTitleSpec {
    return &CourseByTitleSpec{searchText: strings.ToLower(searchText)}
}

func (s CourseByTitleSpec) IsSatisfiedBy(course *Course) bool {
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

func (s AndSpec) IsSatisfiedBy(course *Course) bool {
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

func (s OrSpec) IsSatisfiedBy(course *Course) bool {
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

func (s NotSpec) IsSatisfiedBy(course *Course) bool {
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

// Helper method for course to calculate total duration
func (c *Course) calculateTotalDuration() time.Duration {
    totalMinutes := 0
    
    for _, module := range c.modules {
        for _, lesson := range module.Lessons() {
            totalMinutes += lesson.Duration().TotalMinutes()
        }
    }
    
    return time.Duration(totalMinutes) * time.Minute
}
```

This lesson provides comprehensive domain modeling with DDD principles, including entities, value objects, aggregates, specifications, and factories for the Course Service!
