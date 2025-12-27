# Complete Jira Scrum Setup Guide for Go Microservice LMS Project

## 📚 Table of Contents

1. [Introduction](#introduction)
2. [Prerequisites](#prerequisites)
3. [Project Setup](#project-setup)
4. [Board Configuration](#board-configuration)
5. [Backlog Setup](#backlog-setup)
6. [Sprint Planning](#sprint-planning)
7. [Team Configuration](#team-configuration)
8. [Workflow Customization](#workflow-customization)
9. [Reports and Dashboards](#reports-and-dashboards)
10. [Best Practices](#best-practices)
11. [Complete Example](#complete-example)

---

## 🎯 Introduction

This guide provides step-by-step instructions for setting up a Scrum project in Jira for the **Go Microservice Learning Management System (LMS)** project. By following this guide, you'll have a fully configured Scrum board ready for agile development.

### Project Overview

**Project Name**: Go Microservice LMS  
**Project Type**: Software Development using Microservices Architecture  
**Methodology**: Scrum (2-week sprints)  
**Team Size**: Small team (PM + offshore developers)  
**Technology Stack**: Go, PostgreSQL, Redis, Docker, Kubernetes

### What You'll Build in Jira

- ✅ Scrum project with backlog and board
- ✅ Product backlog with epics and user stories
- ✅ Sprint planning and execution framework
- ✅ Custom workflows for microservice development
- ✅ Reports and dashboards for tracking
- ✅ Team roles and permissions

---

## 🔧 Prerequisites

### 1. Jira Account Setup

**Option A: Jira Cloud (Recommended for small teams)**

1. Go to <https://www.atlassian.com/software/jira>
2. Click "Get it free"
3. Sign up with your email
4. Choose "Jira Software" (free for up to 10 users)

**Option B: Jira Server (For larger organizations)**

1. Download from Atlassian
2. Install on your server
3. Configure license

### 2. Required Permissions

You need **Jira Administrator** or **Project Administrator** permissions to:

- Create new projects
- Configure boards and workflows
- Manage team members
- Set up automations

### 3. Team Information Needed

Before starting, gather:

- [ ] Team member names and email addresses
- [ ] Project start date
- [ ] Sprint duration (recommend: 2 weeks)
- [ ] Initial product backlog items

---

## 🚀 Project Setup

### Step 1: Create New Project

**1.1 Navigate to Create Project**

```
Jira Home → Projects → Create Project
```

**1.2 Select Template**

- Choose: **"Scrum"** template
- This provides:
  - Product backlog
  - Sprint planning board
  - Scrum-specific reports
  - Pre-configured workflow

**1.3 Configure Project Details**

```
Project Name: Go Microservice LMS
Project Key: GMLMS (or custom key)
Project Type: Team-managed or Company-managed

Recommended: Team-managed for small teams
```

**Fields to Fill**:

```markdown
Name: Go Microservice LMS
Key: GMLMS
Project Lead: [Your Name]
Description: Learning Management System built with Go microservices 
architecture, including Authentication, User Management, Course 
Management, Enrollment, Content Management, and API Gateway services.

Access: Private (add team members manually)
```

**1.4 Click "Create"**

Your project is now created with:

- Default backlog
- Default board
- Basic workflow

---

### Step 2: Project Settings Configuration

**2.1 Access Project Settings**

```
Project Sidebar → Project Settings (gear icon)
```

**2.2 Configure Project Details**

**Details Tab**:

```markdown
## Project Avatar
Upload: LMS logo or microservices icon

## Project Category
Category: Software Development

## Default Assignee
Set to: Project Lead (you)

## Notifications
Enable: 
- Issue created
- Issue updated
- Sprint started/completed
```

**2.3 Set Project URL**

```
URL: /GMLMS (automatically created)
```

---

## 📋 Board Configuration

### Step 3: Configure Scrum Board

**3.1 Access Board Settings**

```
Board → Board Settings (top right, three dots) → Configure
```

**3.2 Board Name and Location**

```
Board Name: GMLMS Sprint Board
Saved Filter: GMLMS Scrum Board Filter
Location: [Your Project]
```

**3.3 Configure Columns**

Set up columns to match your workflow:

```markdown
## Column Configuration

### Column 1: To Do
- **Status**: To Do
- **Max Issues**: None
- **Description**: Work not yet started

### Column 2: In Progress  
- **Status**: In Progress
- **Max Issues**: 3 (WIP limit per developer)
- **Description**: Currently being worked on

### Column 3: Code Review
- **Status**: In Review
- **Max Issues**: None
- **Description**: Awaiting code review

### Column 4: Testing
- **Status**: In Testing
- **Max Issues**: None
- **Description**:                   

### Column 5: Done
- **Status**: Done
- **Description**: Completed and deployed
```

**3.4 Configure Swimlanes**

```markdown
## Swimlane Strategy: Group by Epic

Swimlanes:
- Epic 1: Infrastructure Setup
- Epic 2: Authentication Service
- Epic 3: User Management Service
- Epic 4: Course Management Service
- Epic 5: Enrollment Service
- Epic 6: Content Management Service
- Epic 7: API Gateway
- Epic 8: Integration & Testing
- Epic 9: Deployment

Alternate: Group by Assignee or Priority
```

**3.5 Card Layout**

Configure what appears on cards:

```markdown
## Card Fields to Display

Front of Card:
✅ Issue Key (GMLMS-123)
✅ Summary
✅ Story Points
✅ Assignee (avatar)
✅ Priority icon
✅ Labels

Card Colors:
- By Issue Type (Story, Task, Bug, Spike)
- By Priority (High = Red, Medium = Yellow, Low = Green)
```

**3.6 Quick Filters**

Add quick filters for easy board filtering:

```markdown
## Quick Filters

Filter 1: My Issues
JQL: assignee = currentUser()

Filter 2: High Priority
JQL: priority in (Highest, High)

Filter 3: Bugs
JQL: issuetype = Bug

Filter 4: Current Sprint
JQL: sprint in openSprints()

Filter 5: Backend Only
JQL: labels = "backend"

Filter 6: Frontend Only  
JQL: labels = "frontend"

Filter 7: Blocked
JQL: labels = "blocked"
```

---

## 📝 Backlog Setup

### Step 4: Create Epics

Epics represent major features or work streams.

**4.1 Navigate to Backlog**

```
Board → Backlog
```

**4.2 Create Epics**

Click "Create Epic" and add:

**Epic 1: Infrastructure Setup**

```markdown
Epic Name: Infrastructure Setup
Epic Key: GMLMS-1
Summary: Set up development environment and infrastructure

Description:
Complete infrastructure setup including development environment, 
databases, Redis, Docker, Kubernetes, and CI/CD pipeline.

Epic Color: Blue
Start Date: [Sprint 0 start]
Target Date: [End of Sprint 1]

Labels: infrastructure, setup
Priority: Highest
```

**Epic 2: Authentication Service**

```markdown
Epic Name: Authentication Service
Epic Key: GMLMS-2
Summary: Build authentication and authorization service

Description:
Complete authentication service with user registration, login, 
JWT token management, and password management.

Epic Color: Green
Start Date: [Sprint 2 start]
Target Date: [End of Sprint 3]

Labels: backend, authentication, microservice
Priority: Highest
```

**Epic 3: User Management Service**

```markdown
Epic Name: User Management Service
Epic Key: GMLMS-3
Summary: Build user profile and management service

Description:
User CRUD operations, profile management, role-based access 
control, and user search functionality.

Epic Color: Orange
Start Date: [Sprint 3 start]
Target Date: [End of Sprint 4]

Labels: backend, user-management, microservice
Priority: High
```

**Epic 4: Course Management Service**

```markdown
Epic Name: Course Management Service
Epic Key: GMLMS-4
Summary: Build course creation and management service

Description:
Course CRUD operations, categories, search/filtering, and 
instructor course management.

Epic Color: Purple
Start Date: [Sprint 4 start]
Target Date: [End of Sprint 5]

Labels: backend, course-management, microservice
Priority: High
```

**Epic 5: Enrollment Service**

```markdown
Epic Name: Enrollment Service
Epic Key: GMLMS-5
Summary: Build student enrollment and progress tracking

Description:
Enrollment CRUD, progress tracking, enrollment validation, 
and event integration.

Epic Color: Red
Start Date: [Sprint 6 start]
Target Date: [End of Sprint 7]

Labels: backend, enrollment, microservice
Priority: Medium
```

**Epic 6: Content Management Service**

```markdown
Epic Name: Content Management Service
Epic Key: GMLMS-6
Summary: Build lesson and content management

Description:
Lesson management, content upload, content delivery, and 
storage integration.

Epic Color: Yellow
Start Date: [Sprint 7 start]
Target Date: [End of Sprint 8]

Labels: backend, content, microservice
Priority: Medium
```

**Epic 7: API Gateway**

```markdown
Epic Name: API Gateway
Epic Key: GMLMS-7
Summary: Build API Gateway for service orchestration

Description:
Request routing, authentication integration, load balancing, 
and rate limiting.

Epic Color: Cyan
Start Date: [Sprint 8 start]
Target Date: [End of Sprint 9]

Labels: backend, gateway, microservice
Priority: High
```

**Epic 8: Integration & Testing**

```markdown
Epic Name: Integration & Testing
Epic Key: GMLMS-8
Summary: End-to-end integration and testing

Description:
Integration testing, performance testing, security testing, 
and user acceptance testing.

Epic Color: Gray
Start Date: [Sprint 9 start]
Target Date: [End of Sprint 10]

Labels: testing, qa, integration
Priority: High
```

**Epic 9: Deployment & Operations**

```markdown
Epic Name: Deployment & Operations
Epic Key: GMLMS-9
Summary: Production deployment and operations setup

Description:
Production deployment, monitoring, logging, backup/recovery, 
and documentation.

Epic Color: Brown
Start Date: [Sprint 10 start]
Target Date: [End of Sprint 11]

Labels: devops, deployment, operations
Priority: High
```

### Step 5: Create User Stories

**5.1 Story Template**

For each epic, create detailed user stories:

**Example: Authentication Service Stories**

**Story 1: User Registration**

```markdown
Issue Type: Story
Epic Link: Authentication Service (GMLMS-2)
Summary: User can register for an account

Description:
As a new user
I want to register for an LMS account
So that I can access courses and content

Acceptance Criteria:
- [ ] User can register with email and password
- [ ] Email format is validated
- [ ] Password meets security requirements (8+ chars, mixed case, number)
- [ ] Duplicate email addresses are rejected
- [ ] User receives confirmation email
- [ ] User record is created in database
- [ ] API returns 201 status on success
- [ ] Appropriate error messages for failures

Technical Notes:
- Use bcrypt for password hashing
- Implement email validation
- Database: PostgreSQL
- API endpoint: POST /api/auth/register

Story Points: 5
Priority: High
Assignee: [Developer Name]
Labels: backend, authentication, api
Components: Auth Service
Sprint: Sprint 2
```

**Story 2: User Login**

```markdown
Issue Type: Story
Epic Link: Authentication Service (GMLMS-2)
Summary: User can login to their account

Description:
As a registered user
I want to login to the LMS
So that I can access my courses and profile

Acceptance Criteria:
- [ ] User can login with email and password
- [ ] Credentials are validated against database
- [ ] JWT token is generated on successful login
- [ ] Token includes user ID, email, and role
- [ ] Token expires after 24 hours
- [ ] Invalid credentials return 401 status
- [ ] Login attempts are logged
- [ ] Rate limiting prevents brute force (5 attempts/minute)

Technical Notes:
- Verify password with bcrypt
- Generate JWT with HS256 algorithm
- Include refresh token mechanism
- API endpoint: POST /api/auth/login

Story Points: 5
Priority: High
Assignee: [Developer Name]
Labels: backend, authentication, api, security
Components: Auth Service
Sprint: Sprint 2
```

**Story 3: JWT Token Validation**

```markdown
Issue Type: Story
Epic Link: Authentication Service (GMLMS-2)
Summary: System can validate JWT tokens

Description:
As the system
I want to validate JWT tokens
So that I can authenticate API requests

Acceptance Criteria:
- [ ] Middleware validates JWT token from Authorization header
- [ ] Token signature is verified
- [ ] Token expiration is checked
- [ ] User ID is extracted from valid token
- [ ] Invalid tokens return 401 status
- [ ] Expired tokens return 401 with specific error
- [ ] Missing tokens return 401 status

Technical Notes:
- Implement as middleware
- Use same secret key as token generation
- Extract user context for downstream services
- API: All protected endpoints use this middleware

Story Points: 3
Priority: High
Assignee: [Developer Name]
Labels: backend, authentication, middleware
Components: Auth Service
Sprint: Sprint 2
```

**5.2 Create Multiple Stories**

Repeat for all features. Here's a quick list:

**Infrastructure Setup (Epic 1)**

- GMLMS-10: Set up development environment
- GMLMS-11: Configure PostgreSQL databases
- GMLMS-12: Set up Redis
- GMLMS-13: Configure Docker
- GMLMS-14: Set up Kubernetes cluster
- GMLMS-15: Implement CI/CD pipeline

**User Management (Epic 3)**

- GMLMS-20: Get user profile
- GMLMS-21: Update user profile
- GMLMS-22: User role management
- GMLMS-23: User search functionality

**Course Management (Epic 4)**

- GMLMS-30: Create course
- GMLMS-31: Update course
- GMLMS-32: Delete course
- GMLMS-33: List courses
- GMLMS-34: Search courses
- GMLMS-35: Course categories

**5.3 Story Point Estimation**

Use Fibonacci sequence:

```markdown
## Story Point Scale

1 point: Trivial (< 2 hours)
- Simple configuration change
- Minor text updates
- Small bug fix

2 points: Small (2-4 hours)
- Simple API endpoint
- Basic CRUD operation
- Simple validation

3 points: Medium (4-8 hours)
- Standard feature with tests
- API endpoint with business logic
- Database schema changes

5 points: Large (1-2 days)
- Complex feature
- Multiple API endpoints
- Integration with other services

8 points: Very Large (2-3 days)
- Major feature
- Significant refactoring
- Complex integration

13 points: Epic-sized (3-5 days)
- Should be split into smaller stories
- Multiple components
- High complexity

21+ points: Too Large
- Must be broken down
- Create sub-tasks or split stories
```

### Step 6: Create Tasks and Sub-tasks

**6.1 Break Down Stories into Tasks**

For each story, create implementation tasks:

**Example: User Registration Story → Tasks**

**Task 1: Database Schema**

```markdown
Issue Type: Task
Parent: User Registration (GMLMS-XX)
Summary: Create users table schema

Description:
Create database migration for users table

Details:
- Fields: id, email, password_hash, created_at, updated_at
- Indexes: email (unique)
- Constraints: email format, not null fields

Estimate: 2 hours
Assignee: [Developer]
Labels: database, migration
```

**Task 2: API Endpoint**

```markdown
Issue Type: Task
Parent: User Registration (GMLMS-XX)
Summary: Implement registration API endpoint

Description:
Create POST /api/auth/register endpoint

Details:
- Request validation
- Password hashing
- Database insertion
- Response formatting

Estimate: 3 hours
Assignee: [Developer]
Labels: api, backend
```

**Task 3: Unit Tests**

```markdown
Issue Type: Task
Parent: User Registration (GMLMS-XX)
Summary: Write unit tests for registration

Description:
Unit tests for registration service

Test Cases:
- Valid registration
- Duplicate email
- Invalid email format
- Weak password
- Missing fields

Estimate: 2 hours
Assignee: [Developer]
Labels: testing, unit-test
```

**Task 4: Integration Tests**

```markdown
Issue Type: Task
Parent: User Registration (GMLMS-XX)
Summary: Write integration tests

Description:
API integration tests for registration endpoint

Test Cases:
- Full registration flow
- Database verification
- Error responses

Estimate: 2 hours
Assignee: [QA/Developer]
Labels: testing, integration-test
```

---

## 👥 Team Configuration

### Step 7: Add Team Members

**7.1 Navigate to People**

```
Project Settings → People
```

**7.2 Add Team Members**

Click "Add People" and enter:

**Team Structure for LMS Project**:

**Product Owner**

```markdown
Name: [Client Name or Proxy]
Email: [Email]
Role: Product Owner
Permissions: Can manage backlog, approve work

Jira Role: Administrator or Member (depends on trust level)
```

**Scrum Master / Project Manager**

```markdown
Name: [Your Name]
Email: [Your Email]
Role: Scrum Master & PM
Permissions: Full project access

Jira Role: Administrator
```

**Backend Developers (Offshore)**

```markdown
Name: Developer 1
Email: dev1@example.com
Role: Backend Developer
Permissions: Create/edit issues, comment

Jira Role: Member

---

Name: Developer 2
Email: dev2@example.com
Role: Backend Developer
Permissions: Create/edit issues, comment

Jira Role: Member
```

**QA Engineer**

```markdown
Name: QA Engineer
Email: qa@example.com
Role: Quality Assurance
Permissions: Create/edit bugs, comment

Jira Role: Member
```

**DevOps Engineer**

```markdown
Name: DevOps Engineer
Email: devops@example.com
Role: DevOps
Permissions: Create/edit infrastructure issues

Jira Role: Member
```

**7.3 Configure Roles and Permissions**

```markdown
## Permission Scheme

### Administrators
- Create/edit/delete any issue
- Manage sprints
- Configure board
- Add/remove team members

### Members (Developers, QA)
- Create/edit assigned issues
- Comment on issues
- Log work
- Transition issues through workflow

### Viewers (Stakeholders)
- View issues
- Add comments
- Cannot edit
```

---

## 🔄 Workflow Customization

### Step 8: Customize Workflow

**8.1 Access Workflow**

```
Project Settings → Workflows
```

**8.2 Default Scrum Workflow**

```mermaid
graph LR
    A[To Do] --> B[In Progress]
    B --> C[In Review]
    C --> D[In Testing]
    D --> E[Done]
    C --> B
    D --> B
```

**8.3 Customize for Microservices**

**Workflow States**:

**1. To Do**

```markdown
Description: Work not yet started
Entry: Backlog or sprint planning
Assignee: Not required
```

**2. In Progress**

```markdown
Description: Actively being worked on
Entry: Developer starts work
Assignee: Required
Transition: From To Do
Actions: 
- Assign to self
- Start logging time
```

**3. In Review**

```markdown
Description: Code review in progress
Entry: Pull request created
Assignee: Required (reviewer)
Transition: From In Progress
Actions:
- Create PR link
- Request reviewer
- Add review comments

Exit Conditions:
- Approved → Testing
- Changes requested → In Progress
```

**4. In Testing**

```markdown
Description: QA testing
Entry: Code review approved
Assignee: QA Engineer
Transition: From In Review
Actions:
- Deploy to test environment
- Execute test cases
- Report bugs

Exit Conditions:
- Tests pass → Done
- Tests fail → In Progress
```

**5. Done**

```markdown
Description: Completed and deployed
Entry: All tests pass
Assignee: Not required
Transition: From In Testing
Actions:
- Deploy to production
- Update documentation
- Close issue

Automation:
- Auto-calculate velocity
- Update burndown chart
```

**8.4 Add Custom Transitions**

**Transition: Start Progress**

```markdown
From: To Do
To: In Progress
Screens: Default Screen
Conditions: None
Validators: Assignee must be set
Post Functions: 
- Update issue status
- Log work starts
```

**Transition: Submit for Review**

```markdown
From: In Progress
To: In Review
Screens: Pull Request Screen
Conditions: Sub-tasks must be complete
Validators: PR link required
Post Functions:
- Assign to reviewer
- Notify reviewer
```

**Transition: Approve**

```markdown
From: In Review
To: In Testing
Screens: Default Screen
Conditions: Reviewer approval
Validators: None
Post Functions:
- Assign to QA
- Trigger test deployment
```

**Transition: Request Changes**

```markdown
From: In Review
To: In Progress
Screens: Review Comments Screen
Conditions: None
Validators: Comments required
Post Functions:
- Notify developer
- Add review label
```

---

## 📊 Reports and Dashboards

### Step 9: Configure Reports

**9.1 Sprint Reports**

Navigate to: `Reports` in sidebar

**Burndown Chart**

```markdown
Purpose: Track sprint progress
Metrics: 
- Story points remaining
- Ideal burndown line
- Actual progress

View: Daily update
Use: Daily standups, sprint health check
```

**Velocity Chart**

```markdown
Purpose: Track team velocity over time
Metrics:
- Committed story points
- Completed story points
- Average velocity

View: Per sprint
Use: Sprint planning, capacity estimation
```

**Sprint Report**

```markdown
Purpose: Sprint completion summary
Metrics:
- Completed issues
- Incomplete issues
- Added/removed during sprint
- Velocity

View: End of sprint
Use: Sprint review, retrospective
```

**9.2 Backlog Reports**

**Epic Report**

```markdown
Purpose: Track epic progress
Metrics:
- Epic completion %
- Stories complete/total
- Estimated vs actual

View: By epic
Use: Release planning, stakeholder updates
```

**Version Report**

```markdown
Purpose: Track release progress
Metrics:
- Issues by version
- Completion percentage
- Remaining work

View: By version/release
Use: Release planning
```

### Step 10: Create Dashboard

**10.1 Create New Dashboard**

```
Dashboards → Create Dashboard
Name: GMLMS Project Dashboard
```

**10.2 Add Gadgets**

**Layout: 2 columns**

**Left Column:**

**1. Sprint Health Gadget**

```markdown
Type: Sprint Health
Project: GMLMS
Sprint: Current Sprint
Shows: 
- Days remaining
- Story points remaining
- Estimated completion
```

**2. Burndown Chart**

```markdown
Type: Burndown Chart
Project: GMLMS
Sprint: Current Sprint
Shows: Daily progress
```

**3. Sprint Statistics**

```markdown
Type: Sprint Statistics
Project: GMLMS
Sprint: Current Sprint
Shows:
- Committed points
- Completed points
- Added/removed
```

**Right Column:**

**4. Created vs Resolved**

```markdown
Type: Created vs Resolved Chart
Project: GMLMS
Period: Last 30 days
Shows: Issue creation vs completion rate
```

**5. Assigned to Me**

```markdown
Type: Filter Results
Filter: assignee = currentUser() AND resolution = Unresolved
Shows: Your open issues
Columns: Key, Summary, Status, Priority
```

**6. Activity Stream**

```markdown
Type: Activity Stream
Project: GMLMS
Shows: Recent project activity
Max items: 10
```

**7. Pie Chart - Issues by Status**

```markdown
Type: Pie Chart
Project: GMLMS
Statistic: Issues
Shows: Distribution across statuses
```

**8. Average Age Chart**

```markdown
Type: Average Age Chart
Project: GMLMS
Period: Last 30 days
Shows: How long issues stay open
```

---

## ⚙️ Best Practices

### Sprint Planning Best Practices

**1. Sprint Naming Convention**

```markdown
Sprint 0: Setup & Planning (Week 1-2)
Sprint 1: Infrastructure Foundation (Week 3-4)
Sprint 2: Authentication Service (Week 5-6)
Sprint 3: User Management Service (Week 7-8)
Sprint 4: Course Management Start (Week 9-10)
...

Format: Sprint [N]: [Focus Area] ([Dates])
```

**2. Story Point Estimation**

```markdown
## Estimation Session

Who: Entire team
When: Sprint planning
Method: Planning Poker

Process:
1. Read user story
2. Discuss acceptance criteria
3. Identify tasks
4. Each person estimates independently
5. Discuss differences
6. Reach consensus
7. Record in Jira
```

**3. Sprint Capacity**

```markdown
## Capacity Calculation

Team Member 1: 8 hours/day × 10 days = 80 hours
Team Member 2: 8 hours/day × 10 days = 80 hours
QA Engineer: 6 hours/day × 10 days = 60 hours

Total: 220 hours

With meetings & overhead (20%): 176 hours

Convert to story points (assume 1 SP = 8 hours):
Capacity: 22 story points per sprint
```

**4. Definition of Done**

Add to project:

```markdown
## Definition of Done

A story is "Done" when:
✅ Code is written and follows style guide
✅ Unit tests written and passing (>80% coverage)
✅ Integration tests written and passing
✅ Code reviewed and approved by peer
✅ Documentation updated
✅ Deployed to staging environment
✅ QA testing completed
✅ Acceptance criteria met
✅ Product Owner approved
✅ No critical bugs

Add this to project description or wiki
```

### Daily Standup Best Practices

**Standup Template in Jira**:

Use Slack/Teams integration:

```markdown
## Daily Standup - [Date]

### [Developer 1]
Yesterday: Completed GMLMS-25 (User profile API)
Today: Working on GMLMS-26 (User search)
Blockers: None

### [Developer 2]
Yesterday: 80% done with GMLMS-30 (Create course)
Today: Finish GMLMS-30, start testing
Blockers: Need database schema review

### [QA Engineer]
Yesterday: Tested GMLMS-20-23
Today: Continue testing user stories
Blockers: GMLMS-22 has bug, created GMLMS-40

### Action Items:
- [PM] Review database schema for Dev 2 by EOD
- [Dev 1] Help with GMLMS-40 bug fix
```

### Backlog Grooming Best Practices

**Weekly Grooming Session**:

```markdown
## Backlog Grooming Agenda (30 min)

1. Review New Issues (10 min)
   - Triage bugs
   - Add new user stories
   - Link to epics

2. Refine Top Backlog (15 min)
   - Add acceptance criteria to top 10 stories
   - Break down large stories
   - Estimate unestimated stories

3. Prioritize (5 min)
   - Reorder based on value
   - Consider dependencies
   - Mark ready for sprint

Output: Top 10 stories ready for next sprint planning
```

---

## 🎯 Complete Example

### Example Sprint Setup

Let me walk you through setting up **Sprint 2: Authentication Service**

**Step 1: Create Sprint**

```
Backlog → Create Sprint
Sprint Name: Sprint 2: Authentication Service
Sprint Goal: Deliver user authentication functionality
Duration: 2 weeks
Start Date: [Monday]
End Date: [Friday, 2 weeks later]
```

**Step 2: Add Stories to Sprint**

Drag these stories to Sprint 2:

- GMLMS-20: User Registration (5 SP)
- GMLMS-21: User Login (5 SP)
- GMLMS-22: JWT Token Validation (3 SP)
- GMLMS-23: Password Reset Request (3 SP)
- GMLMS-24: Password Reset Completion (3 SP)
- GMLMS-25: Logout (2 SP)

**Total: 21 story points** (within 22 SP capacity)

**Step 3: Sprint Planning Meeting**

**Meeting Agenda Template**:

```markdown
# Sprint 2 Planning Meeting

Date: [Date]
Duration: 2 hours
Attendees: Full team

## Part 1: What (1 hour)

### Sprint Goal
"Enable users to register, login, and manage their authentication"

### Selected Stories (review each)
1. GMLMS-20: User Registration
   - Review acceptance criteria
   - Discuss approach
   - Estimate: 5 SP
   - Assign: Developer 1

2. GMLMS-21: User Login
   - Review acceptance criteria
   - Discuss JWT implementation
   - Estimate: 5 SP
   - Assign: Developer 1

[... review all stories ...]

### Commitment
Team commits to: 21 story points

## Part 2: How (1 hour)

### Break Down Stories into Tasks

GMLMS-20: User Registration
- GMLMS-20.1: Create users table migration (2h)
- GMLMS-20.2: Implement registration endpoint (3h)
- GMLMS-20.3: Add email validation (1h)
- GMLMS-20.4: Add password hashing (2h)
- GMLMS-20.5: Write unit tests (2h)
- GMLMS-20.6: Write integration tests (2h)
- GMLMS-20.7: API documentation (1h)

[... break down all stories ...]

### Technical Decisions
- Use bcrypt for password hashing
- JWT with HS256 algorithm
- Token expiry: 24 hours
- Database: PostgreSQL auth_db

### Sprint Backlog
All tasks added to Jira

## Action Items
- [Dev1] Set up auth service skeleton by Tuesday
- [Dev2] Review JWT library options by Monday
- [PM] Create API documentation template by Tuesday
```

**Step 4: Start Sprint**

```
Backlog → Sprint 2 → Start Sprint

Sprint Start Checklist:
✅ Sprint goal defined
✅ Stories estimated and assigned
✅ Tasks created
✅ Team commitment obtained
✅ Sprint start date set
✅ Sprint end date set

Click: Start Sprint
```

**Step 5: Daily Workflow**

**Developer Workflow**:

```markdown
1. Open Jira board
2. Filter: My Issues
3. Drag story from "To Do" to "In Progress"
4. Work on tasks
5. Update task progress
6. Log work time
7. When complete: Drag to "In Review"
8. Create pull request
9. Link PR in Jira comment
10. After approval: Drag to "In Testing"
11. After QA pass: Drag to "Done"
```

**Step 6: Sprint End**

**Sprint Review**:

```markdown
# Sprint 2 Review

Date: [Last day of sprint]
Duration: 1 hour
Attendees: Team + stakeholders

## Demo
1. User Registration (GMLMS-20)
   - Show registration flow
   - Test email validation
   - Show error handling
   
2. User Login (GMLMS-21)
   - Show login flow
   - Demonstrate JWT token
   - Show token validation

[... demo all completed stories ...]

## Sprint Metrics
- Committed: 21 SP
- Completed: 19 SP
- Incomplete: 2 SP (moved to next sprint)
- Velocity: 19 SP

## Stakeholder Feedback
- [Feedback items]

## Next Sprint Preview
- [What's coming next]
```

**Sprint Retrospective**:

```markdown
# Sprint 2 Retrospective

Date: [After sprint review]
Duration: 45 minutes
Attendees: Team only

## What Went Well
- ✅ Good collaboration on JWT implementation
- ✅ Code reviews were thorough
- ✅ All stories had clear acceptance criteria

## What Could Be Improved
- ⚠️ Two stories carried over due to underestimation
- ⚠️ Testing environment had downtime
- ⚠️ Daily standups sometimes ran long

## Action Items for Sprint 3
1. Add 20% buffer to estimates
2. Set up backup test environment
3. Set 15-minute timer for standups

## Sprint Happiness Score
Average: 8/10

## Record in Jira
Create improvement stories for action items
```

---

## 🔧 Automation and Integrations

### Slack Integration

**Setup**:

```
Project Settings → Apps → Find Slack

Connect Slack workspace
Choose channel: #gmlms-dev

Notifications to send:
✅ Sprint started
✅ Sprint completed
✅ Issue created
✅ Issue assigned
✅ Issue blocked
✅ Daily standup reminder
```

**Slack Commands**:

```
/jira create - Create new issue
/jira assign [GMLMS-XX] @user - Assign issue
/jira [GMLMS-XX] - View issue details
/jira sprint - View current sprint
```

### GitHub Integration

**Setup**:

```
Project Settings → Apps → Find GitHub

Connect GitHub account
Link repository: your-org/lms-microservice

Enable:
✅ Auto-link commits to issues
✅ Smart commits
✅ Pull request status in Jira
```

**Smart Commits**:

```bash
git commit -m "GMLMS-20 implement user registration endpoint #time 3h"
git commit -m "GMLMS-21 #comment Added JWT validation #done"
```

### Automation Rules

**Example Rules**:

**Rule 1: Auto-assign to creator**

```
Trigger: Issue created
Condition: Assignee is empty
Action: Assign to creator
```

**Rule 2: Notify on high priority**

```
Trigger: Issue created
Condition: Priority = Highest
Action: Send Slack message to #gmlms-urgent
```

**Rule 3: Auto-transition after PR merge**

```
Trigger: GitHub PR merged
Condition: Status = In Review
Action: Transition to In Testing
```

---

## 📚 Additional Resources

### Jira Keyboard Shortcuts

```markdown
g + b = Go to board
g + i = Go to backlog
c = Create issue
e = Edit issue
a = Assign issue
m = Comment
/ = Search
? = Show all shortcuts
```

### JQL (Jira Query Language) Examples

```sql
-- My open issues
assignee = currentUser() AND status != Done

-- Current sprint
sprint in openSprints()

-- Overdue
duedate < now() AND status != Done

-- High priority bugs
type = Bug AND priority in (Highest, High)

-- Stories by epic
"Epic Link" = GMLMS-2

-- Recently completed
status = Done AND resolved >= -7d

-- Blocked issues
labels = blocked

-- Ready for next sprint
labels = ready-for-sprint AND sprint is EMPTY
```

### Templates

**Bug Report Template**:

```markdown
## Environment
- Service: [Auth/User/Course/etc.]
- Environment: [Dev/Staging/Prod]
- Version: [v1.0.0]

## Steps to Reproduce
1. 
2. 
3. 

## Expected Behavior
[What should happen]

## Actual Behavior
[What actually happened]

## Screenshots/Logs
[Attach evidence]

## Impact
- Severity: [Critical/High/Medium/Low]
- Users affected: [Number or percentage]

## Suggested Fix
[If known]
```

---

## ✅ Checklist: Is Your Jira Ready?

Use this checklist to verify your setup:

```markdown
## Project Setup
- [ ] Project created with Scrum template
- [ ] Project name and key configured
- [ ] Project description added
- [ ] Team members added with correct roles

## Board Configuration
- [ ] Board columns match workflow
- [ ] Swimlanes configured (by epic/assignee)
- [ ] Card layout customized
- [ ] Quick filters added
- [ ] WIP limits set (if using)

## Backlog
- [ ] All epics created
- [ ] Initial user stories added
- [ ] Stories have acceptance criteria
- [ ] Stories estimated with story points
- [ ] Stories linked to epics
- [ ] Backlog prioritized

## Workflow
- [ ] Workflow states customized
- [ ] Transitions configured
- [ ] Validators added
- [ ] Post-functions configured

## Reports & Dashboard
- [ ] Sprint reports accessible
- [ ] Dashboard created
- [ ] Key gadgets added
- [ ] Team can access reports

## Integrations
- [ ] Slack connected (if using)
- [ ] GitHub connected (if using)
- [ ] Automation rules configured

## Documentation
- [ ] Definition of Done documented
- [ ] Sprint naming convention established
- [ ] Team onboarded to Jira
```

---

## 🎉 Conclusion

You now have a complete Jira Scrum setup for your Go Microservice LMS project!

**Next Steps**:

1. ✅ **Import your backlog** - Add all user stories from your project plan
2. ✅ **Conduct Sprint 0** - Team setup and planning
3. ✅ **Start Sprint 1** - Begin development
4. ✅ **Review and adapt** - Improve your process each sprint

**Remember**:

- Jira is a tool, not the methodology
- Adapt it to your team's needs
- Keep it simple initially, add complexity as needed
- Focus on delivering value, not managing Jira

**Happy Sprinting! 🚀**
