# 📋 Lesson 3.2: Requirements Gathering and Management

## 🎯 Learning Objectives

By the end of this lesson, you will be able to:

- Gather and document requirements effectively for your Go microservice project
- Categorize and prioritize requirements
- Manage requirement changes throughout the project lifecycle
- Validate requirements with stakeholders

## 📝 What are Requirements?

Requirements are documented statements of what a system must do or what characteristics it must have. They form the foundation for all project work and serve as the basis for design, development, and testing.

### Types of Requirements

#### 1. Functional Requirements

**Definition**: What the system must do

**For Your Go Microservice LMS**:

- User must be able to register and login
- Instructor must be able to create courses
- Student must be able to enroll in courses
- System must track course progress
- Content must be delivered securely

#### 2. Non-Functional Requirements

**Definition**: How the system must perform

**For Your Go Microservice LMS**:

- **Performance**: API response time < 200ms
- **Scalability**: Support 10,000 concurrent users
- **Security**: JWT authentication, encrypted data
- **Availability**: 99.9% uptime
- **Reliability**: Zero data loss

#### 3. Technical Requirements

**Definition**: Technology and architecture constraints

**For Your Go Microservice LMS**:

- Built with Go programming language
- PostgreSQL for each microservice database
- Redis for event-driven communication
- Docker for containerization
- Kubernetes for orchestration

## 🔍 Requirements Gathering Techniques

### 1. Stakeholder Interviews

**Purpose**: Understand stakeholder needs and expectations

**Interview Guide for Your LMS Project**:

```markdown
## Student Interview Questions
1. What features do you need in a learning management system?
2. How do you prefer to access course content?
3. What challenges do you face with current learning platforms?
4. What would make your learning experience better?
5. How do you track your learning progress?

## Instructor Interview Questions
1. What features do you need to create and manage courses?
2. How do you organize course content?
3. What student interaction features do you need?
4. How do you assess student progress?
5. What reporting capabilities do you need?

## Administrator Interview Questions
1. What system management features do you need?
2. How do you manage users and permissions?
3. What reporting and analytics do you need?
4. What security requirements must be met?
5. What integration requirements exist?
```

### 2. Workshops and Brainstorming

**Purpose**: Collaborative requirement identification

**Workshop Structure**:

1. **Introduction** (15 minutes): Project overview and objectives
2. **Brainstorming** (30 minutes): Generate ideas and requirements
3. **Categorization** (20 minutes): Group related requirements
4. **Prioritization** (20 minutes): Rank requirements by importance
5. **Action Planning** (15 minutes): Next steps and owners

### 3. Document Analysis

**Purpose**: Review existing documentation and systems

**Documents to Review**:

- Existing system documentation
- User manuals and guides
- Business process documentation
- Compliance requirements
- Industry standards

### 4. Observation and User Research

**Purpose**: Understand how users actually work

**Observation Checklist**:

- How do users access learning materials?
- What workflows do they follow?
- What pain points do they experience?
- What workarounds do they use?
- What features do they use most?

## 📊 Requirements Documentation

### 1. User Stories

**Format**: As a [role], I want [feature] so that [benefit]

**Examples for Your LMS**:

```markdown
## Authentication Epic
- As a user, I want to register for an account so that I can access the LMS
- As a user, I want to login with my credentials so that I can use the system
- As a user, I want to reset my password so that I can regain access if I forget it
- As a user, I want to update my profile so that my information is current

## Course Management Epic
- As an instructor, I want to create courses so that I can teach students
- As an instructor, I want to add lessons to courses so that I can organize content
- As an instructor, I want to upload course materials so that students can access them
- As a student, I want to browse courses so that I can find learning opportunities
- As a student, I want to search for courses so that I can find specific topics

## Enrollment Epic
- As a student, I want to enroll in courses so that I can start learning
- As a student, I want to track my progress so that I know how I'm doing
- As a student, I want to complete lessons so that I can finish courses
- As an instructor, I want to see enrolled students so that I know my audience
```

### 2. Acceptance Criteria

**Purpose**: Define what "done" means for each requirement

**Template**:

```markdown
## User Story: User Registration

### Acceptance Criteria:
Given: I am a new user
When: I submit the registration form
Then: 
- I receive a confirmation email
- My account is created in the database
- I am redirected to the login page
- My password is securely hashed

### Technical Acceptance Criteria:
- Email validation is performed
- Password meets complexity requirements (8+ chars, uppercase, lowercase, number)
- Duplicate email addresses are rejected
- Registration API returns 201 status on success
- User data is stored in PostgreSQL
```

### 3. Requirements Specification Document

**Structure for Your Microservice LMS**:

```markdown
# Requirements Specification - Go Microservice LMS

## 1. Introduction
### 1.1 Purpose
This document specifies the requirements for the Go Microservice Learning Management System.

### 1.2 Scope
The system will provide online learning management capabilities through a microservices architecture.

### 1.3 Definitions
- LMS: Learning Management System
- Microservice: Independent, deployable service
- API: Application Programming Interface

## 2. Functional Requirements

### 2.1 Authentication Service (AUTH-001 to AUTH-010)
- AUTH-001: System shall allow user registration
- AUTH-002: System shall validate email addresses
- AUTH-003: System shall hash passwords using bcrypt
- AUTH-004: System shall generate JWT tokens
- AUTH-005: System shall validate JWT tokens

### 2.2 User Management Service (USER-001 to USER-010)
- USER-001: System shall manage user profiles
- USER-002: System shall support role-based access (student, instructor, admin)
- USER-003: System shall allow profile updates
- USER-004: System shall track user activity

### 2.3 Course Management Service (COURSE-001 to COURSE-020)
- COURSE-001: System shall allow course creation
- COURSE-002: System shall support course categories
- COURSE-003: System shall enable course search
- COURSE-004: System shall allow course updates

## 3. Non-Functional Requirements

### 3.1 Performance (PERF-001 to PERF-010)
- PERF-001: API response time shall be < 200ms (95th percentile)
- PERF-002: System shall support 10,000 concurrent users
- PERF-003: Database queries shall complete in < 100ms

### 3.2 Security (SEC-001 to SEC-010)
- SEC-001: All data in transit shall be encrypted (TLS 1.2+)
- SEC-002: Passwords shall be hashed using bcrypt
- SEC-003: JWT tokens shall expire after 24 hours
- SEC-004: API endpoints shall require authentication

### 3.3 Scalability (SCAL-001 to SCAL-010)
- SCAL-001: Microservices shall scale horizontally
- SCAL-002: Database shall support read replicas
- SCAL-003: System shall handle 1000 requests/second

## 4. Technical Requirements

### 4.1 Technology Stack (TECH-001 to TECH-010)
- TECH-001: Backend shall use Go 1.21+
- TECH-002: Database shall use PostgreSQL 15+
- TECH-003: Caching shall use Redis 7+
- TECH-004: Containerization shall use Docker
- TECH-005: Orchestration shall use Kubernetes

### 4.2 API Requirements (API-001 to API-010)
- API-001: APIs shall follow RESTful principles
- API-002: APIs shall use JSON for data exchange
- API-003: APIs shall include proper error handling
- API-004: APIs shall be versioned (v1, v2, etc.)
```

## 🎯 Requirements Prioritization

### 1. MoSCoW Method

**Categorize requirements**:

#### Must Have (Critical)

- User authentication and authorization
- Course creation and management
- Basic enrollment functionality
- API Gateway for service routing
- Database per service

#### Should Have (Important)

- Advanced search and filtering
- Progress tracking
- Email notifications
- Course categories
- Content upload

#### Could Have (Nice to have)

- Social features (comments, ratings)
- Analytics dashboard
- Mobile app integration
- Third-party integrations
- Advanced reporting

#### Won't Have (Out of scope)

- Video conferencing
- Payment processing
- Multi-language support (initially)
- Gamification features
- AI-powered recommendations

### 2. Value vs. Effort Matrix

```
High Value, Low Effort (Do First)
├── User authentication
├── Basic course management
└── Simple enrollment

High Value, High Effort (Plan Carefully)
├── Advanced search
├── Content delivery system
└── Progress tracking

Low Value, Low Effort (Do Later)
├── Profile customization
├── Email templates
└── Basic notifications

Low Value, High Effort (Avoid)
├── Complex analytics
├── Advanced gamification
└── AI features
```

## 🔄 Requirements Change Management

### 1. Change Request Process

**Steps for handling requirement changes**:

```markdown
## Change Request Form

### CR-001: Add Video Upload Feature

**Submitted By**: Product Manager
**Date**: [Date]
**Priority**: High

**Current Requirement**:
- System supports text and document uploads only

**Proposed Change**:
- Add support for video file uploads
- Support MP4, AVI, MOV formats
- Maximum file size 500MB
- Video player integration

**Business Justification**:
- 70% of instructors want video content
- Competitor analysis shows video is standard
- Increases platform value

**Impact Analysis**:
- **Scope**: Adds video upload, storage, and playback
- **Timeline**: +2 sprints (4 weeks)
- **Budget**: +$5,000 for cloud storage
- **Resources**: Requires front-end developer
- **Dependencies**: Content service must be upgraded

**Recommendation**: Approve for Sprint 5
**Decision**: [Approved/Rejected/Deferred]
**Approved By**: [Name]
**Date**: [Date]
```

### 2. Requirements Traceability

**Track requirements through project lifecycle**:

```markdown
## Requirements Traceability Matrix

| Req ID | Requirement | Source | Design | Implementation | Test | Status |
|--------|-------------|--------|--------|----------------|------|--------|
| AUTH-001 | User Registration | Stakeholder Interview | API Design Doc | auth/handler.go | test_auth.go | Complete |
| AUTH-002 | Email Validation | Stakeholder Interview | Validation Service | auth/validator.go | test_validator.go | Complete |
| COURSE-001 | Create Course | Workshop | Course API | course/handler.go | test_course.go | In Progress |
| COURSE-002 | Search Courses | User Research | Search Service | course/search.go | test_search.go | Pending |
```

## 📈 Requirements Validation

### 1. Review Techniques

**Methods to validate requirements**:

#### Peer Review

- Development team reviews requirements
- Check for completeness and clarity
- Identify technical constraints
- Validate feasibility

#### Stakeholder Validation

- Present requirements to stakeholders
- Confirm understanding and agreement
- Gather feedback and concerns
- Obtain formal approval

#### Prototyping

- Create mockups and prototypes
- Demonstrate proposed functionality
- Get early user feedback
- Refine requirements based on feedback

### 2. Validation Checklist

**Ensure requirements quality**:

```markdown
## Requirements Quality Checklist

### Completeness
- [ ] All functional requirements identified
- [ ] All non-functional requirements specified
- [ ] All acceptance criteria defined
- [ ] All dependencies documented

### Clarity
- [ ] Requirements are unambiguous
- [ ] Technical terms are defined
- [ ] Examples are provided
- [ ] Visual aids included where helpful

### Consistency
- [ ] Requirements don't contradict each other
- [ ] Terminology is consistent
- [ ] Priorities are aligned
- [ ] Standards are followed

### Testability
- [ ] Acceptance criteria are measurable
- [ ] Test scenarios can be defined
- [ ] Success criteria are clear
- [ ] Validation methods identified

### Feasibility
- [ ] Technical feasibility confirmed
- [ ] Resource requirements identified
- [ ] Timeline is realistic
- [ ] Budget is adequate
```

## 🎯 Key Takeaways

1. **Gather Comprehensively**: Use multiple techniques to gather requirements
2. **Document Clearly**: Write clear, testable requirements with acceptance criteria
3. **Prioritize Wisely**: Focus on must-have requirements first
4. **Manage Changes**: Have a formal process for requirement changes
5. **Validate Continuously**: Regular validation with stakeholders

## 🔍 Reflection Questions

1. What requirements gathering techniques will work best for your project?
2. How will you prioritize requirements for your Go microservice LMS?
3. What process will you use for managing requirement changes?
4. How will you ensure requirements are complete and clear?
5. What validation methods will you use for your requirements?

## 📚 Additional Resources

### Books

- "Software Requirements" by Karl Wiegers
- "User Stories Applied" by Mike Cohn
- "Mastering the Requirements Process" by Suzanne Robertson
- "Writing Effective Use Cases" by Alistair Cockburn

### Online Resources

- Requirements Engineering Best Practices
- User Story Writing Guidelines
- Requirements Management Tools
- Agile Requirements Methods

### Tools

- Requirements Management Software
- User Story Mapping Tools
- Prototyping Tools
- Collaboration Platforms

---

**Next Lesson**: Work Breakdown Structure (WBS) - Learning how to decompose your project into manageable tasks.

**Exercise**: Document comprehensive requirements for your Go microservice LMS project.
